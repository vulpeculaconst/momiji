package study

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/binary"
	"errors"
	"fmt"
	"log/slog"
	mathrand "math/rand/v2"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/db"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
	"github.com/vulpeculaconst/momiji/internal/server"
	"github.com/vulpeculaconst/momiji/pkg/publicid"
	"github.com/vulpeculaconst/momiji/pkg/richtext"
)

// Option configures optional dependencies for Service (primarily for deterministic testing).
type Option func(*Service)

// WithClock overrides the wall-clock source used for timestamps, TTLs, and cleanup.
func WithClock(nowFn func() time.Time) Option {
	return func(s *Service) {
		if nowFn != nil {
			s.nowFn = nowFn
		}
	}
}

// WithRand overrides the pseudo-random generator used to seed per-request shuffles.
func WithRand(rng *mathrand.Rand) Option {
	return func(s *Service) {
		if rng != nil {
			s.rng = rng
		}
	}
}

// WithSourceRegistry overrides the default CardSource registry.
func WithSourceRegistry(reg *SourceRegistry) Option {
	return func(s *Service) {
		if reg != nil {
			s.sources = reg
		}
	}
}

// Service manages persisted ad-hoc study sessions, card queues, concurrency caps, and TTL cleanup.
type Service struct {
	db      *db.DB
	logger  *slog.Logger
	sources *SourceRegistry
	nowFn   func() time.Time
	rngMu   sync.Mutex
	rng     *mathrand.Rand
}

func NewService(database *db.DB, logger *slog.Logger, opts ...Option) *Service {
	s := &Service{
		db:      database,
		logger:  server.EnsureContextLogger(logger),
		sources: NewSourceRegistry(NewCollectionCardSource(DefaultBuilderRegistry())),
		nowFn:   time.Now,
		rng:     newCryptoSeededRand(),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s
}

func newCryptoSeededRand() *mathrand.Rand {
	var seed [16]byte
	_, _ = rand.Read(seed[:])
	s1 := binary.LittleEndian.Uint64(seed[:8])
	s2 := binary.LittleEndian.Uint64(seed[8:])
	//nolint:gosec // Non-security study queue shuffling seeded from crypto/rand.
	return mathrand.New(mathrand.NewPCG(s1, s2))
}

func (s *Service) now() time.Time {
	return s.nowFn().UTC()
}

// nextLocalRand derives an uncontended per-request PRNG under s.rngMu so callers never
// hold the mutex across SQLite reads or queue planning.
func (s *Service) nextLocalRand() *mathrand.Rand {
	s.rngMu.Lock()
	s1 := s.rng.Uint64()
	s2 := s.rng.Uint64()
	s.rngMu.Unlock()
	//nolint:gosec // Non-security study queue shuffling derived from service RNG.
	return mathrand.New(mathrand.NewPCG(s1, s2))
}

func (s *Service) log(ctx context.Context, level slog.Level, msg string, attrs ...slog.Attr) {
	if s.logger == nil {
		return
	}
	s.logger.LogAttrs(ctx, level, msg, attrs...)
}

// activeExpiresAt computes the sliding active expiry clamped by MaxSessionLifetime.
func activeExpiresAt(createdUnix int64, nowTime time.Time) int64 {
	sliding := nowTime.Add(ActiveIdleTTL).Unix()
	ceiling := time.Unix(createdUnix, 0).UTC().Add(MaxSessionLifetime).Unix()
	return min(sliding, ceiling)
}

// CreateSession validates input, builds cards inside a consistent ReadTx snapshot,
// plans the queue, and atomically persists the session + cards + active-cap pruning inside WriteTx.
func (s *Service) CreateSession(ctx context.Context, actor authz.Principal, input CreateSessionInput) (SessionDetail, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return SessionDetail{}, err
	}

	normalized, err := validateCreateInput(input)
	if err != nil {
		return SessionDetail{}, err
	}

	source, ok := s.sources.Get(normalized.SourceKind)
	if !ok {
		return SessionDetail{}, newValidationError(ValidationIssue{
			Field:  "source.kind",
			Code:   "study.source.unsupported",
			Params: map[string]any{"kind": string(normalized.SourceKind)},
		})
	}

	localRNG := s.nextLocalRand()

	var batch ResolvedCardBatch
	if err := s.db.ReadTx(ctx, func(q *sqlcgen.Queries) error {
		var buildErr error
		batch, buildErr = source.BuildCards(ctx, q, actor, normalized, localRNG)
		return buildErr
	}); err != nil {
		return SessionDetail{}, err
	}

	if len(batch.Cards) == 0 {
		return SessionDetail{}, newValidationError(ValidationIssue{
			Field: "source",
			Code:  "study.session.empty_cards",
			Params: map[string]any{
				"totalEntries":                  batch.Stats.TotalEntries,
				"skippedUnsupportedEntries":     batch.Stats.SkippedUnsupportedEntries,
				"skippedNoMatchingFacetEntries": batch.Stats.SkippedNoMatchingFacetEntries,
			},
		})
	}
	if len(batch.Cards) > MaxSessionCards {
		return SessionDetail{}, newValidationError(ValidationIssue{
			Field: "source",
			Code:  "study.session.too_large",
			Params: map[string]any{
				"cardCount": len(batch.Cards),
				"maxCards":  MaxSessionCards,
			},
		})
	}

	planned := PlanQueue(batch.Cards, normalized.Order, localRNG)

	settings := DefaultSessionSettings()
	if normalized.Settings != nil {
		applySettingsPatch(&settings, *normalized.Settings)
	}
	cfg := SessionConfig{
		Order:       normalized.Order,
		RetryMissed: *normalized.RetryMissed,
		CardTypes:   normalized.CardTypes,
		Locale:      normalized.Locale,
		MaxEntries:  cloneIntPtr(normalized.MaxEntries),
		Settings:    settings,
	}
	sourceMetaJSON, err := encodeSourceMeta(batch.SourceMeta)
	if err != nil {
		return SessionDetail{}, err
	}
	configJSON, err := encodeSessionConfig(cfg)
	if err != nil {
		return SessionDetail{}, err
	}

	sessionPub, err := publicid.New()
	if err != nil {
		return SessionDetail{}, fmt.Errorf("study: generate session public id: %w", err)
	}

	cardPubs := make([]string, len(planned))
	cardPayloads := make([]string, len(planned))
	for i, c := range planned {
		pub, err := publicid.New()
		if err != nil {
			return SessionDetail{}, fmt.Errorf("study: generate card public id: %w", err)
		}
		raw, err := encodeCardPayload(c.CardType, c.Payload)
		if err != nil {
			return SessionDetail{}, err
		}
		cardPubs[i] = pub
		cardPayloads[i] = raw
	}

	nowTime := s.now()
	nowUnix := nowTime.Unix()
	expiresUnix := activeExpiresAt(nowUnix, nowTime)

	var (
		createdSess sqlcgen.StudySession
		prunedCount int64
		detail      SessionDetail
	)
	if err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		var srcColID sql.NullInt64
		if batch.SourceCollectionID != nil {
			srcColID = sql.NullInt64{Int64: *batch.SourceCollectionID, Valid: true}
		}
		sess, err := q.CreateStudySession(ctx, sqlcgen.CreateStudySessionParams{
			PublicID:           sessionPub,
			UserID:             actor.UserID.Int64(),
			Kind:               string(KindAdHoc),
			Status:             string(StatusActive),
			SourceKind:         string(batch.SourceMeta.Kind),
			SourceCollectionID: srcColID,
			SourceMetaJson:     sourceMetaJSON,
			ConfigJson:         configJSON,
			TotalCards:         int64(len(planned)),
			CreatedAt:          nowUnix,
			UpdatedAt:          nowUnix,
			LastActivityAt:     nowUnix,
			ExpiresAt:          expiresUnix,
		})
		if err != nil {
			return fmt.Errorf("study: create session: %w", err)
		}
		createdSess = sess

		for i, c := range planned {
			var cardSrcColID sql.NullInt64
			if c.SourceCollectionID != nil {
				cardSrcColID = sql.NullInt64{Int64: *c.SourceCollectionID, Valid: true}
			}
			var cardSrcColPub sql.NullString
			if c.SourceCollectionPublicID != "" {
				cardSrcColPub = sql.NullString{String: c.SourceCollectionPublicID, Valid: true}
			}
			if err := q.CreateStudySessionCard(ctx, sqlcgen.CreateStudySessionCardParams{
				PublicID:                 cardPubs[i],
				SessionID:                sess.ID,
				UserID:                   actor.UserID.Int64(),
				QueuePosition:            int64(i),
				CardType:                 string(c.CardType),
				FacetKey:                 c.FacetKey,
				EntryID:                  sql.NullInt64{Int64: c.EntryID, Valid: c.EntryID > 0},
				EntryPublicID:            c.EntryPublicID,
				EntryKind:                string(c.EntryKind),
				SourceCollectionID:       cardSrcColID,
				SourceCollectionPublicID: cardSrcColPub,
				PayloadVersion:           int64(c.PayloadVersion),
				PayloadJson:              cardPayloads[i],
			}); err != nil {
				return fmt.Errorf("study: create session card: %w", err)
			}
		}

		pruned, err := q.PruneExcessActiveStudySessionsForUser(ctx, sqlcgen.PruneExcessActiveStudySessionsForUserParams{
			UserID: actor.UserID.Int64(),
			KeepID: sess.ID,
			Keep:   MaxActiveSessionsPerUser,
		})
		if err != nil {
			return fmt.Errorf("study: prune excess active sessions: %w", err)
		}
		prunedCount = pruned

		detail, err = loadSessionDetail(ctx, q, actor.UserID.Int64(), createdSess)
		return err
	}); err != nil {
		return SessionDetail{}, err
	}

	s.log(ctx, slog.LevelInfo, "study session created",
		slog.String("session_id", createdSess.PublicID),
		slog.String("source_kind", string(batch.SourceMeta.Kind)),
		slog.Int("card_count", len(planned)),
		slog.Int64("pruned_sessions", prunedCount),
	)
	return detail, nil
}

// ListSessions returns non-expired study session summaries owned by actor.
func (s *Service) ListSessions(ctx context.Context, actor authz.Principal, input ListSessionsInput) ([]SessionSummary, int, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return nil, 0, err
	}

	statusFilter := input.Status
	switch statusFilter {
	case "":
		statusFilter = string(StatusActive)
	case "all":
		statusFilter = ""
	case string(StatusActive), string(StatusCompleted), string(StatusAbandoned):
	default:
		return nil, 0, newValidationError(ValidationIssue{
			Field: "status",
			Code:  "validation.invalid",
		})
	}

	limit := input.Limit
	if limit <= 0 {
		limit = DefaultListLimit
	}
	if limit > MaxListLimit {
		return nil, 0, newValidationError(ValidationIssue{
			Field:  "limit",
			Code:   "validation.out_of_range",
			Params: map[string]any{"min": 1, "max": MaxListLimit},
		})
	}

	rq := s.db.ReadQueries()
	var sourceColFilter sql.NullInt64
	if input.SourceCollectionID != "" {
		if !publicid.IsValid(input.SourceCollectionID) {
			return make([]SessionSummary, 0), 0, nil
		}
		colCtx, err := resolveAccessibleCollection(ctx, rq, actor, input.SourceCollectionID)
		if err != nil {
			if errors.Is(err, authz.ErrNotFound) {
				// Return empty list rather than leaking private collection existence.
				return make([]SessionSummary, 0), 0, nil
			}
			return nil, 0, err
		}
		sourceColFilter = sql.NullInt64{Int64: colCtx.targetID, Valid: true}
	}

	nowUnix := s.now().Unix()
	rows, err := rq.ListOwnStudySessions(ctx, sqlcgen.ListOwnStudySessionsParams{
		UserID:             actor.UserID.Int64(),
		Now:                nowUnix,
		Status:             statusFilter,
		SourceCollectionID: sourceColFilter,
		Limit:              int64(limit),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("study: list sessions: %w", err)
	}
	total, err := rq.CountOwnStudySessions(ctx, sqlcgen.CountOwnStudySessionsParams{
		UserID:             actor.UserID.Int64(),
		Now:                nowUnix,
		Status:             statusFilter,
		SourceCollectionID: sourceColFilter,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("study: count sessions: %w", err)
	}

	items := make([]SessionSummary, 0, len(rows))
	for _, row := range rows {
		summary, err := mapSessionSummary(row)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, summary)
	}
	return items, int(total), nil
}

// GetSession returns an active or terminal non-expired study session with its lookahead window.
// If the source collection still exists, access is re-verified so revoked decks are concealed.
func (s *Service) GetSession(ctx context.Context, actor authz.Principal, sessionPublicID string) (SessionDetail, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return SessionDetail{}, err
	}
	if !publicid.IsValid(sessionPublicID) {
		return SessionDetail{}, ErrSessionNotFound
	}

	rq := s.db.ReadQueries()
	row, err := rq.GetOwnStudySessionByPublicID(ctx, sqlcgen.GetOwnStudySessionByPublicIDParams{
		UserID:   actor.UserID.Int64(),
		PublicID: sessionPublicID,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return SessionDetail{}, ErrSessionNotFound
		}
		return SessionDetail{}, fmt.Errorf("study: get session: %w", err)
	}
	if row.ExpiresAt <= s.now().Unix() {
		return SessionDetail{}, ErrSessionNotFound
	}
	if err := verifySourceCollectionAccess(ctx, rq, actor, row.SourceCollectionID); err != nil {
		return SessionDetail{}, err
	}

	return loadSessionDetail(ctx, rq, actor.UserID.Int64(), row)
}

// UpdateSessionSettings patches mutable study UI settings on an active non-expired session.
func (s *Service) UpdateSessionSettings(ctx context.Context, actor authz.Principal, sessionPublicID string, patch UpdateSettingsInput) (SessionDetail, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return SessionDetail{}, err
	}
	if !publicid.IsValid(sessionPublicID) {
		return SessionDetail{}, ErrSessionNotFound
	}
	if err := validateSettingsPatch(patch); err != nil {
		return SessionDetail{}, err
	}

	var detail SessionDetail
	nowTime := s.now()
	nowUnix := nowTime.Unix()

	if err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		row, err := q.GetOwnStudySessionByPublicID(ctx, sqlcgen.GetOwnStudySessionByPublicIDParams{
			UserID:   actor.UserID.Int64(),
			PublicID: sessionPublicID,
		})
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrSessionNotFound
			}
			return fmt.Errorf("study: get session for update: %w", err)
		}
		if row.ExpiresAt <= nowUnix {
			return ErrSessionNotFound
		}
		if err := verifySourceCollectionAccess(ctx, q, actor, row.SourceCollectionID); err != nil {
			return err
		}
		if row.Status != string(StatusActive) {
			return ErrSessionNotActive
		}

		cfg, err := decodeSessionConfig(row.ConfigJson)
		if err != nil {
			return err
		}
		applySettingsPatch(&cfg.Settings, patch)
		cfgRaw, err := encodeSessionConfig(cfg)
		if err != nil {
			return err
		}

		expiresUnix := activeExpiresAt(row.CreatedAt, nowTime)
		updated, err := q.UpdateOwnStudySessionConfig(ctx, sqlcgen.UpdateOwnStudySessionConfigParams{
			ConfigJson:     cfgRaw,
			UpdatedAt:      nowUnix,
			LastActivityAt: nowUnix,
			ExpiresAt:      expiresUnix,
			ID:             row.ID,
			UserID:         actor.UserID.Int64(),
			Now:            nowUnix,
		})
		if err != nil {
			return fmt.Errorf("study: update session config: %w", err)
		}
		if updated == 0 {
			return ErrSessionNotActive
		}
		row.ConfigJson = cfgRaw
		row.UpdatedAt = nowUnix
		row.LastActivityAt = nowUnix
		row.ExpiresAt = expiresUnix

		detail, err = loadSessionDetail(ctx, q, actor.UserID.Int64(), row)
		return err
	}); err != nil {
		return SessionDetail{}, err
	}

	s.log(ctx, slog.LevelDebug, "study session settings updated",
		slog.String("session_id", sessionPublicID),
	)
	return detail, nil
}

// RecordCardResult commits a settled card outcome on the current head card, handling idempotent
// replay via last_attempt_key, retry-until-cleared re-insertion, and auto-completion.
func (s *Service) RecordCardResult(
	ctx context.Context,
	actor authz.Principal,
	sessionPublicID string,
	cardPublicID string,
	input RecordResultInput,
) (SessionDetail, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return SessionDetail{}, err
	}
	if !publicid.IsValid(sessionPublicID) {
		return SessionDetail{}, ErrSessionNotFound
	}
	if !publicid.IsValid(cardPublicID) {
		return SessionDetail{}, ErrCardNotFound
	}
	attemptKey, err := validateRecordResultInput(input)
	if err != nil {
		return SessionDetail{}, err
	}

	nowTime := s.now()
	nowUnix := nowTime.Unix()

	var (
		detail        SessionDetail
		replayed      bool
		loggedOutcome string
		completed     bool
		requeued      bool
	)
	if err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		sess, err := q.GetOwnStudySessionByPublicID(ctx, sqlcgen.GetOwnStudySessionByPublicIDParams{
			UserID:   actor.UserID.Int64(),
			PublicID: sessionPublicID,
		})
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrSessionNotFound
			}
			return fmt.Errorf("study: get session for result: %w", err)
		}
		if sess.ExpiresAt <= nowUnix {
			return ErrSessionNotFound
		}
		if err := verifySourceCollectionAccess(ctx, q, actor, sess.SourceCollectionID); err != nil {
			return err
		}

		card, err := q.GetOwnStudySessionCardByPublicID(ctx, sqlcgen.GetOwnStudySessionCardByPublicIDParams{
			SessionID: sess.ID,
			UserID:    actor.UserID.Int64(),
			PublicID:  cardPublicID,
		})
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrCardNotFound
			}
			return fmt.Errorf("study: get card for result: %w", err)
		}

		// Idempotency check BEFORE status/head checks so retrying a lost response on the
		// session-completing card cleanly returns 200 instead of 409. Only last_attempt_key
		// is retained per card.
		if attemptKey != "" && card.LastAttemptKey.Valid && card.LastAttemptKey.String == attemptKey {
			replayed = true
			loggedOutcome = card.LastOutcome.String
			detail, err = loadSessionDetail(ctx, q, actor.UserID.Int64(), sess)
			return err
		}

		if sess.Status != string(StatusActive) {
			return ErrSessionNotActive
		}
		if card.Status != string(CardPending) {
			return ErrCardAlreadyResolved
		}

		positions, err := q.ListOwnPendingStudySessionCardPositions(ctx, sqlcgen.ListOwnPendingStudySessionCardPositionsParams{
			SessionID: sess.ID,
			UserID:    actor.UserID.Int64(),
		})
		if err != nil {
			return fmt.Errorf("study: list pending positions: %w", err)
		}
		if len(positions) == 0 || positions[0].ID != card.ID {
			return ErrCardNotCurrent
		}

		cfg, err := decodeSessionConfig(sess.ConfigJson)
		if err != nil {
			return err
		}

		newCardStatus := CardPending
		newAttemptCount := card.AttemptCount + 1
		newWrongCount := card.WrongCount
		newClearedAt := card.ClearedAt

		newClearedCards := sess.ClearedCards
		newFailedCards := sess.FailedCards
		newFirstTryCorrect := sess.FirstTryCorrectCards
		newTotalAttempts := sess.TotalAttempts + 1

		switch input.Outcome {
		case OutcomeCorrect:
			newCardStatus = CardCleared
			newClearedAt = sql.NullInt64{Int64: nowUnix, Valid: true}
			newClearedCards++
			if card.AttemptCount == 0 {
				newFirstTryCorrect++
			}
		case OutcomeIncorrect, OutcomeDontKnow:
			newWrongCount++
			if cfg.RetryMissed {
				requeued = true
				pendingIDs := make([]int64, len(positions))
				for i, p := range positions {
					pendingIDs[i] = p.ID
				}
				updates := ComputeReinsertUpdates(pendingIDs, card.ID, RetryReinsertOffset)
				for _, u := range updates {
					n, err := q.UpdateOwnStudySessionCardQueuePosition(ctx, sqlcgen.UpdateOwnStudySessionCardQueuePositionParams{
						QueuePosition: int64(u.QueuePosition),
						ID:            u.CardID,
						SessionID:     sess.ID,
						UserID:        actor.UserID.Int64(),
					})
					if err != nil {
						return fmt.Errorf("study: update card queue position: %w", err)
					}
					if n != 1 {
						return fmt.Errorf("study: update card queue position affected %d rows, want 1", n)
					}
				}
			} else {
				newCardStatus = CardFailed
				newFailedCards++
			}
		}

		var lastOverridden int64
		if input.Overridden {
			lastOverridden = 1
		}
		var lastAttemptKey sql.NullString
		if attemptKey != "" {
			lastAttemptKey = sql.NullString{String: attemptKey, Valid: true}
		}
		cardRows, err := q.UpdateOwnStudySessionCardResult(ctx, sqlcgen.UpdateOwnStudySessionCardResultParams{
			Status:         string(newCardStatus),
			AttemptCount:   newAttemptCount,
			WrongCount:     newWrongCount,
			LastOutcome:    sql.NullString{String: string(input.Outcome), Valid: true},
			LastOverridden: lastOverridden,
			LastAttemptKey: lastAttemptKey,
			LastAnsweredAt: sql.NullInt64{Int64: nowUnix, Valid: true},
			ClearedAt:      newClearedAt,
			ID:             card.ID,
			SessionID:      sess.ID,
			UserID:         actor.UserID.Int64(),
		})
		if err != nil {
			return fmt.Errorf("study: update card result: %w", err)
		}
		if cardRows != 1 {
			return fmt.Errorf("study: update card result affected %d rows, want 1", cardRows)
		}
		loggedOutcome = string(input.Outcome)

		newSessStatus := StatusActive
		newCompletedAt := sess.CompletedAt
		newExpiresAt := activeExpiresAt(sess.CreatedAt, nowTime)
		if newClearedCards+newFailedCards >= sess.TotalCards {
			completed = true
			newSessStatus = StatusCompleted
			newCompletedAt = sql.NullInt64{Int64: nowUnix, Valid: true}
			newExpiresAt = nowTime.Add(TerminalRetentionTTL).Unix()
		}

		sessRows, err := q.UpdateOwnStudySessionProgress(ctx, sqlcgen.UpdateOwnStudySessionProgressParams{
			Status:               string(newSessStatus),
			ClearedCards:         newClearedCards,
			FailedCards:          newFailedCards,
			FirstTryCorrectCards: newFirstTryCorrect,
			TotalAttempts:        newTotalAttempts,
			UpdatedAt:            nowUnix,
			LastActivityAt:       nowUnix,
			CompletedAt:          newCompletedAt,
			ExpiresAt:            newExpiresAt,
			ID:                   sess.ID,
			UserID:               actor.UserID.Int64(),
			Now:                  nowUnix,
		})
		if err != nil {
			return fmt.Errorf("study: update session progress: %w", err)
		}
		if sessRows != 1 {
			return ErrSessionNotActive
		}

		if completed {
			if _, err := q.PruneExcessTerminalStudySessionsForUser(ctx, sqlcgen.PruneExcessTerminalStudySessionsForUserParams{
				UserID: actor.UserID.Int64(),
				KeepID: sess.ID,
				Keep:   MaxTerminalSessionsPerUser,
			}); err != nil {
				return fmt.Errorf("study: prune excess terminal sessions: %w", err)
			}
		}

		sess.Status = string(newSessStatus)
		sess.ClearedCards = newClearedCards
		sess.FailedCards = newFailedCards
		sess.FirstTryCorrectCards = newFirstTryCorrect
		sess.TotalAttempts = newTotalAttempts
		sess.UpdatedAt = nowUnix
		sess.LastActivityAt = nowUnix
		sess.CompletedAt = newCompletedAt
		sess.ExpiresAt = newExpiresAt

		detail, err = loadSessionDetail(ctx, q, actor.UserID.Int64(), sess)
		return err
	}); err != nil {
		return SessionDetail{}, err
	}

	if completed {
		s.log(ctx, slog.LevelInfo, "study session completed",
			slog.String("session_id", sessionPublicID),
			slog.Int("cleared_cards", detail.Progress.ClearedCards),
			slog.Int("failed_cards", detail.Progress.FailedCards),
			slog.Int("total_attempts", detail.Progress.TotalAttempts),
		)
	} else {
		s.log(ctx, slog.LevelDebug, "study card result recorded",
			slog.String("session_id", sessionPublicID),
			slog.String("card_id", cardPublicID),
			slog.String("outcome", loggedOutcome),
			slog.Bool("requeued", requeued),
			slog.Bool("replayed", replayed),
		)
	}

	return detail, nil
}

// AbandonSession transitions an active session to abandoned with 24h terminal retention.
func (s *Service) AbandonSession(ctx context.Context, actor authz.Principal, sessionPublicID string) (SessionDetail, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return SessionDetail{}, err
	}
	if !publicid.IsValid(sessionPublicID) {
		return SessionDetail{}, ErrSessionNotFound
	}

	nowTime := s.now()
	nowUnix := nowTime.Unix()
	expiresUnix := nowTime.Add(TerminalRetentionTTL).Unix()

	var detail SessionDetail
	if err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		sess, err := q.GetOwnStudySessionByPublicID(ctx, sqlcgen.GetOwnStudySessionByPublicIDParams{
			UserID:   actor.UserID.Int64(),
			PublicID: sessionPublicID,
		})
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrSessionNotFound
			}
			return fmt.Errorf("study: get session for abandon: %w", err)
		}
		if sess.ExpiresAt <= nowUnix {
			return ErrSessionNotFound
		}
		if err := verifySourceCollectionAccess(ctx, q, actor, sess.SourceCollectionID); err != nil {
			return err
		}
		if sess.Status != string(StatusActive) {
			return ErrSessionNotActive
		}

		updated, err := q.AbandonOwnStudySession(ctx, sqlcgen.AbandonOwnStudySessionParams{
			UpdatedAt:      nowUnix,
			LastActivityAt: nowUnix,
			CompletedAt:    sql.NullInt64{Int64: nowUnix, Valid: true},
			ExpiresAt:      expiresUnix,
			ID:             sess.ID,
			UserID:         actor.UserID.Int64(),
			Now:            nowUnix,
		})
		if err != nil {
			return fmt.Errorf("study: abandon session: %w", err)
		}
		if updated == 0 {
			return ErrSessionNotActive
		}

		if _, err := q.PruneExcessTerminalStudySessionsForUser(ctx, sqlcgen.PruneExcessTerminalStudySessionsForUserParams{
			UserID: actor.UserID.Int64(),
			KeepID: sess.ID,
			Keep:   MaxTerminalSessionsPerUser,
		}); err != nil {
			return fmt.Errorf("study: prune excess terminal sessions: %w", err)
		}

		sess.Status = string(StatusAbandoned)
		sess.UpdatedAt = nowUnix
		sess.LastActivityAt = nowUnix
		sess.CompletedAt = sql.NullInt64{Int64: nowUnix, Valid: true}
		sess.ExpiresAt = expiresUnix

		detail, err = loadSessionDetail(ctx, q, actor.UserID.Int64(), sess)
		return err
	}); err != nil {
		return SessionDetail{}, err
	}

	s.log(ctx, slog.LevelInfo, "study session abandoned",
		slog.String("session_id", sessionPublicID),
	)
	return detail, nil
}

// DeleteSession hard-deletes a study session (and cascades its cards).
func (s *Service) DeleteSession(ctx context.Context, actor authz.Principal, sessionPublicID string) error {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return err
	}
	if !publicid.IsValid(sessionPublicID) {
		return ErrSessionNotFound
	}

	var deleted int64
	if err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		n, err := q.DeleteOwnStudySessionByPublicID(ctx, sqlcgen.DeleteOwnStudySessionByPublicIDParams{
			PublicID: sessionPublicID,
			UserID:   actor.UserID.Int64(),
		})
		if err != nil {
			return fmt.Errorf("study: delete session: %w", err)
		}
		deleted = n
		return nil
	}); err != nil {
		return err
	}
	if deleted == 0 {
		return ErrSessionNotFound
	}

	s.log(ctx, slog.LevelInfo, "study session deleted",
		slog.String("session_id", sessionPublicID),
	)
	return nil
}

// PruneExpired deletes all study sessions whose expires_at <= now.
func (s *Service) PruneExpired(ctx context.Context) (int64, error) {
	var pruned int64
	err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		n, err := q.DeleteExpiredStudySessions(ctx, s.now().Unix())
		if err != nil {
			return fmt.Errorf("study: prune expired sessions: %w", err)
		}
		pruned = n
		return nil
	})
	return pruned, err
}

// StartCleanupLoop periodically prunes expired study sessions until ctx ends,
// returning a wait function that blocks until the goroutine exits.
func (s *Service) StartCleanupLoop(ctx context.Context) func() {
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(CleanupInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				pruned, err := s.PruneExpired(ctx)
				if err != nil {
					if !errors.Is(err, context.Canceled) {
						s.log(ctx, slog.LevelWarn, "prune expired study sessions failed", slog.Any("error", err))
					}
					continue
				}
				if pruned > 0 {
					s.log(ctx, slog.LevelDebug, "pruned expired study sessions", slog.Int64("count", pruned))
				}
			}
		}
	}()
	return func() { <-done }
}

// verifySourceCollectionAccess re-checks CanViewCollection if the session's source collection
// still exists, concealing revoked private decks with ErrSessionNotFound. Deleted collections
// (source_collection_id IS NULL via ON DELETE SET NULL) keep their snapshots readable.
func verifySourceCollectionAccess(ctx context.Context, q *sqlcgen.Queries, actor authz.Principal, sourceColID sql.NullInt64) error {
	if !sourceColID.Valid {
		return nil
	}
	colRow, err := q.GetCollectionByID(ctx, sourceColID.Int64)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		return fmt.Errorf("study: verify source collection: %w", err)
	}
	if _, err := resolveAccessibleCollection(ctx, q, actor, colRow.PublicID); err != nil {
		if errors.Is(err, authz.ErrNotFound) {
			return ErrSessionNotFound
		}
		return err
	}
	return nil
}

func loadSessionDetail(ctx context.Context, q *sqlcgen.Queries, userID int64, row sqlcgen.StudySession) (SessionDetail, error) {
	summary, err := mapSessionSummary(row)
	if err != nil {
		return SessionDetail{}, err
	}
	detail := SessionDetail{
		SessionSummary: summary,
		UpcomingCards:  make([]Card, 0),
	}
	if summary.Status != StatusActive {
		return detail, nil
	}

	windowRows, err := q.ListOwnPendingStudySessionCardsWindow(ctx, sqlcgen.ListOwnPendingStudySessionCardsWindowParams{
		SessionID: row.ID,
		UserID:    userID,
		Limit:     DefaultLookahead + 1,
	})
	if err != nil {
		return SessionDetail{}, fmt.Errorf("study: list pending window: %w", err)
	}
	if len(windowRows) == 0 {
		return detail, nil
	}

	cards := make([]Card, 0, len(windowRows))
	for _, r := range windowRows {
		c, err := mapSessionCard(r)
		if err != nil {
			return SessionDetail{}, err
		}
		cards = append(cards, c)
	}
	if err := hydrateCardUserOverlays(ctx, q, userID, windowRows, cards); err != nil {
		return SessionDetail{}, err
	}
	head := cards[0]
	detail.CurrentCard = &head
	if len(cards) > 1 {
		detail.UpcomingCards = cards[1:]
	}
	return detail, nil
}

// hydrateCardUserOverlays attaches live personal synonyms and personal mnemonics from
// user_overlays onto the 1..4 pending window cards without mutating study_session_cards snapshots
// or deck author content.
func hydrateCardUserOverlays(
	ctx context.Context,
	q *sqlcgen.Queries,
	userID int64,
	windowRows []sqlcgen.StudySessionCard,
	cards []Card,
) error {
	seen := make(map[int64]struct{}, len(windowRows))
	entryIDs := make([]int64, 0, len(windowRows))
	for _, r := range windowRows {
		if !r.EntryID.Valid || r.EntryID.Int64 <= 0 {
			continue
		}
		if _, dup := seen[r.EntryID.Int64]; dup {
			continue
		}
		seen[r.EntryID.Int64] = struct{}{}
		entryIDs = append(entryIDs, r.EntryID.Int64)
	}

	meaningMnemonicByEntry := make(map[int64]*richtext.Document, len(entryIDs))
	readingMnemonicByEntry := make(map[int64]*richtext.Document, len(entryIDs))
	synonymsByEntry := make(map[int64][]string, len(entryIDs))

	if len(entryIDs) > 0 {
		overlays, err := q.ListOwnOverlaysByEntryIDs(ctx, sqlcgen.ListOwnOverlaysByEntryIDsParams{
			UserID:   userID,
			EntryIds: entryIDs,
		})
		if err != nil {
			return fmt.Errorf("study: list own overlays: %w", err)
		}
		for _, ov := range overlays {
			mm, err := richtext.ParseStored(ov.MeaningMnemonic)
			if err != nil {
				return fmt.Errorf("study: parse own overlay meaning mnemonic: %w", err)
			}
			rm, err := richtext.ParseStored(ov.ReadingMnemonic)
			if err != nil {
				return fmt.Errorf("study: parse own overlay reading mnemonic: %w", err)
			}
			meaningMnemonicByEntry[ov.EntryID] = mm
			readingMnemonicByEntry[ov.EntryID] = rm
		}

		// user_overlay_synonyms cascades from user_overlays, so skip the query when no rows exist.
		if len(overlays) > 0 {
			synonyms, err := q.ListOwnOverlaySynonymsByEntryIDs(ctx, sqlcgen.ListOwnOverlaySynonymsByEntryIDsParams{
				UserID:   userID,
				EntryIds: entryIDs,
			})
			if err != nil {
				return fmt.Errorf("study: list own overlay synonyms: %w", err)
			}
			for _, syn := range synonyms {
				synonymsByEntry[syn.EntryID] = append(synonymsByEntry[syn.EntryID], syn.Synonym)
			}
		}
	}

	if len(cards) != len(windowRows) {
		return fmt.Errorf("study: hydrate overlay length mismatch: %d cards vs %d rows", len(cards), len(windowRows))
	}
	for i := range cards {
		entryID := int64(0)
		if windowRows[i].EntryID.Valid {
			entryID = windowRows[i].EntryID.Int64
		}
		switch p := cards[i].Payload.(type) {
		case RadicalNamingPayload:
			p.UserSynonyms = nonNilStrings(synonymsByEntry[entryID])
			p.UserMeaningMnemonic = meaningMnemonicByEntry[entryID]
			cards[i].Payload = p
		case KanjiMeaningPayload:
			p.UserSynonyms = nonNilStrings(synonymsByEntry[entryID])
			p.UserMeaningMnemonic = meaningMnemonicByEntry[entryID]
			cards[i].Payload = p
		case KanjiReadingPayload:
			p.UserReadingMnemonic = readingMnemonicByEntry[entryID]
			cards[i].Payload = p
		case KanjiWritingPayload:
			p.UserMeaningMnemonic = meaningMnemonicByEntry[entryID]
			cards[i].Payload = p
		case VocabMeaningPayload:
			p.UserSynonyms = nonNilStrings(synonymsByEntry[entryID])
			p.UserMeaningMnemonic = meaningMnemonicByEntry[entryID]
			cards[i].Payload = p
		case VocabReadingPayload:
			p.UserReadingMnemonic = readingMnemonicByEntry[entryID]
			cards[i].Payload = p
		}
	}
	return nil
}

func mapSessionSummary(row sqlcgen.StudySession) (SessionSummary, error) {
	src, err := decodeSourceMeta(row.SourceMetaJson)
	if err != nil {
		return SessionSummary{}, err
	}
	cfg, err := decodeSessionConfig(row.ConfigJson)
	if err != nil {
		return SessionSummary{}, err
	}
	var completedAt *time.Time
	if row.CompletedAt.Valid {
		t := time.Unix(row.CompletedAt.Int64, 0).UTC()
		completedAt = &t
	}
	cardTypes := cfg.CardTypes
	if cardTypes == nil {
		cardTypes = make([]CardType, 0)
	}
	return SessionSummary{
		ID:          row.PublicID,
		Kind:        SessionKind(row.Kind),
		Status:      SessionStatus(row.Status),
		Source:      src,
		Order:       cfg.Order,
		RetryMissed: cfg.RetryMissed,
		CardTypes:   cardTypes,
		Settings:    cfg.Settings,
		Progress: computeProgress(
			int(row.TotalCards),
			int(row.ClearedCards),
			int(row.FailedCards),
			int(row.FirstTryCorrectCards),
			int(row.TotalAttempts),
		),
		CreatedAt:      time.Unix(row.CreatedAt, 0).UTC(),
		UpdatedAt:      time.Unix(row.UpdatedAt, 0).UTC(),
		LastActivityAt: time.Unix(row.LastActivityAt, 0).UTC(),
		CompletedAt:    completedAt,
		ExpiresAt:      time.Unix(row.ExpiresAt, 0).UTC(),
	}, nil
}

func mapSessionCard(row sqlcgen.StudySessionCard) (Card, error) {
	ct := CardType(row.CardType)
	payload, err := DecodeCardPayload(ct, int(row.PayloadVersion), []byte(row.PayloadJson))
	if err != nil {
		return Card{}, err
	}
	var lastOutcome *Outcome
	if row.LastOutcome.Valid {
		o := Outcome(row.LastOutcome.String)
		lastOutcome = &o
	}
	return Card{
		ID:                 row.PublicID,
		CardType:           ct,
		FacetKey:           row.FacetKey,
		EntryID:            row.EntryPublicID,
		EntryKind:          entryoverlay.EntryKind(row.EntryKind),
		SourceCollectionID: nullStringToPtr(row.SourceCollectionPublicID),
		PayloadVersion:     int(row.PayloadVersion),
		Payload:            payload,
		Status:             CardStatus(row.Status),
		AttemptCount:       int(row.AttemptCount),
		WrongCount:         int(row.WrongCount),
		LastOutcome:        lastOutcome,
		LastOverridden:     row.LastOverridden != 0,
	}, nil
}

func validateCreateInput(input CreateSessionInput) (CreateSessionInput, error) {
	out := input
	var issues []ValidationIssue

	if !out.SourceKind.Valid() {
		issues = append(issues, ValidationIssue{
			Field: "source.kind",
			Code:  "study.source.unsupported",
		})
	} else if out.SourceKind == SourceCollection {
		if out.Collection == nil || !publicid.IsValid(out.Collection.CollectionID) {
			issues = append(issues, ValidationIssue{
				Field: "source.collectionId",
				Code:  "validation.invalid",
			})
		}
	}

	if out.Order == "" {
		out.Order = OrderDeckInterleaved
	} else if !out.Order.Valid() {
		issues = append(issues, ValidationIssue{
			Field: "options.order",
			Code:  "validation.invalid",
		})
	}

	if out.RetryMissed == nil {
		v := true
		out.RetryMissed = &v
	}

	if len(out.CardTypes) == 0 {
		out.CardTypes = append([]CardType(nil), DefaultCardTypes...)
	} else {
		seen := make(map[CardType]struct{}, len(out.CardTypes))
		deduped := make([]CardType, 0, len(out.CardTypes))
		for _, ct := range out.CardTypes {
			if !ct.Valid() {
				issues = append(issues, ValidationIssue{
					Field: "options.cardTypes",
					Code:  "validation.invalid",
				})
				continue
			}
			if _, dup := seen[ct]; dup {
				issues = append(issues, ValidationIssue{
					Field: "options.cardTypes",
					Code:  "validation.invalid",
				})
				continue
			}
			seen[ct] = struct{}{}
			deduped = append(deduped, ct)
		}
		out.CardTypes = deduped
	}

	if out.Locale != "" && !entryoverlay.SupportedLocale(out.Locale) {
		issues = append(issues, ValidationIssue{
			Field: "options.locale",
			Code:  "validation.invalid",
		})
	}

	if out.MaxEntries != nil {
		if *out.MaxEntries < 1 || *out.MaxEntries > MaxEntriesOption {
			issues = append(issues, ValidationIssue{
				Field:  "options.maxEntries",
				Code:   "validation.out_of_range",
				Params: map[string]any{"min": 1, "max": MaxEntriesOption},
			})
		}
	}

	if out.Settings != nil {
		issues = append(issues, collectSettingsIssues(*out.Settings)...)
	}

	if len(issues) > 0 {
		return CreateSessionInput{}, newValidationError(issues...)
	}
	return out, nil
}

func validateSettingsPatch(patch UpdateSettingsInput) error {
	issues := collectSettingsIssues(patch)
	if len(issues) > 0 {
		return newValidationError(issues...)
	}
	return nil
}

func collectSettingsIssues(patch UpdateSettingsInput) []ValidationIssue {
	var issues []ValidationIssue
	if patch.Modality != nil && !patch.Modality.Valid() {
		issues = append(issues, ValidationIssue{Field: "settings.modality", Code: "validation.invalid"})
	}
	if patch.MeaningStrictness != nil && !patch.MeaningStrictness.Valid() {
		issues = append(issues, ValidationIssue{Field: "settings.meaningStrictness", Code: "validation.invalid"})
	}
	if patch.ReadingStrictness != nil && !patch.ReadingStrictness.Valid() {
		issues = append(issues, ValidationIssue{Field: "settings.readingStrictness", Code: "validation.invalid"})
	}
	if patch.OkuriganaMode != nil && !patch.OkuriganaMode.Valid() {
		issues = append(issues, ValidationIssue{Field: "settings.okuriganaMode", Code: "validation.invalid"})
	}
	return issues
}

func applySettingsPatch(dst *SessionSettings, patch UpdateSettingsInput) {
	if patch.Modality != nil {
		dst.Modality = *patch.Modality
	}
	if patch.MeaningStrictness != nil {
		dst.MeaningStrictness = *patch.MeaningStrictness
	}
	if patch.ReadingStrictness != nil {
		dst.ReadingStrictness = *patch.ReadingStrictness
	}
	if patch.OkuriganaMode != nil {
		dst.OkuriganaMode = *patch.OkuriganaMode
	}
}

func validateRecordResultInput(input RecordResultInput) (string, error) {
	var issues []ValidationIssue
	if !input.Outcome.Valid() {
		issues = append(issues, ValidationIssue{Field: "outcome", Code: "validation.invalid"})
	}
	if input.DurationMs != nil && (*input.DurationMs < 0 || *input.DurationMs > MaxDurationMs) {
		issues = append(issues, ValidationIssue{
			Field:  "durationMs",
			Code:   "validation.out_of_range",
			Params: map[string]any{"min": 0, "max": MaxDurationMs},
		})
	}
	trimmedKey := strings.TrimSpace(input.AttemptKey)
	if input.AttemptKey != "" && trimmedKey == "" {
		issues = append(issues, ValidationIssue{
			Field: "attemptKey",
			Code:  "validation.invalid",
		})
	} else if utf8.RuneCountInString(trimmedKey) > MaxAttemptKeyLength {
		issues = append(issues, ValidationIssue{
			Field:  "attemptKey",
			Code:   "validation.too_long",
			Params: map[string]any{"max": MaxAttemptKeyLength},
		})
	}
	if len(issues) > 0 {
		return "", newValidationError(issues...)
	}
	return trimmedKey, nil
}
