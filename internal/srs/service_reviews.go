package srs

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
	"github.com/vulpeculaconst/momiji/internal/fsrs"
	"github.com/vulpeculaconst/momiji/internal/studycard"
	"github.com/vulpeculaconst/momiji/pkg/publicid"
)

type dueCardRow struct {
	id                       int64
	publicID                 string
	entryID                  int64
	entryPublicID            string
	entryKind                entryoverlay.EntryKind
	cardType                 studycard.CardType
	facetKey                 string
	fsrsState                fsrs.State
	stability                float64
	difficulty               float64
	elapsedDays              float64
	scheduledDays            float64
	reps                     int
	lapses                   int
	step                     int
	dueAtUnix                int64
	lastReviewAt             *time.Time
	buriedUntil              *time.Time
	version                  int
	originCollectionID       sql.NullInt64
	originCollectionPublicID sql.NullString
	originLocale             string
}

type deckOverlayTree struct {
	colCtx         studycard.ResolvedCollectionContext
	colByID        map[int64]studycard.CollectionNodeInfo
	rawItems       []sqlcgen.ListCollectionItemsByCollectionIDsRow
	winItemByEntry map[int64]sqlcgen.ListCollectionItemsByCollectionIDsRow
}

type activeEnrolledDeckRef struct {
	rootID         int64
	localeOverride string
	tree           *deckOverlayTree
	loaded         bool
}

type resolvedReviewAssignment struct {
	index        int
	card         dueCardRow
	deckID       int64
	deckPublicID string
	activeLocale string
}

// GetReviewQueue returns up to input.Limit due, active, graduated, unburied SRS
// cards ordered with intraday learning/relearning cards first, spaced apart with
// sibling separation, hydrated via 3-tier overlay resolution (Origin -> Enrolled
// -> Canonical) plus live user_overlays, and annotated with 4-rating FSRS-6 previews.
// Unauthorized private deck filters return authz.ErrNotFound.
func (s *Service) GetReviewQueue(
	ctx context.Context,
	actor authz.Principal,
	input GetReviewQueueInput,
) (ReviewQueueResult, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return ReviewQueueResult{}, err
	}

	var issues []ValidationIssue
	limit := input.Limit
	if limit == 0 {
		limit = DefaultReviewQueueLimit
	} else if limit < 0 || limit > MaxReviewQueueLimit {
		issues = append(issues, ValidationIssue{
			Field:  "limit",
			Code:   "srs.review.out_of_range",
			Params: map[string]any{"min": 1, "max": MaxReviewQueueLimit},
		})
	}

	localeOverride, locIssue := normalizeOptionalReviewLocale(input.Locale)
	if locIssue != nil {
		issues = append(issues, *locIssue)
	}
	if len(issues) > 0 {
		return ReviewQueueResult{}, newValidationError(issues...)
	}

	colPub := strings.TrimSpace(input.CollectionID)
	userID := actor.UserID.Int64()
	now := s.now()
	nowUnix := now.Unix()

	result := ReviewQueueResult{
		Items: make([]ReviewCard, 0),
		AsOf:  now,
	}

	err := s.db.ReadTx(ctx, func(q *sqlcgen.Queries) error {
		var filterEntryIDs []int64
		if colPub != "" {
			if !publicid.IsValid(colPub) {
				return authz.ErrNotFound
			}
			colCtx, err := studycard.ResolveAccessibleCollection(ctx, q, actor, colPub)
			if err != nil {
				return err
			}
			orderedCols, err := studycard.CollectOrderedCollections(ctx, q, colCtx, true)
			if err != nil {
				return err
			}
			if len(orderedCols) > MaxSubtreeCollections {
				return newValidationError(ValidationIssue{
					Field: "collectionId",
					Code:  "srs.deck.too_large",
					Params: map[string]any{
						"collections": len(orderedCols),
						"max":         MaxSubtreeCollections,
					},
				})
			}
			colIDs := make([]int64, len(orderedCols))
			for _, c := range orderedCols {
				colIDs[c.DFSIndex] = c.ID
			}
			seen := make(map[int64]struct{})
			for chunk := range slices.Chunk(colIDs, sqlBatchChunkSize) {
				items, err := q.ListCollectionItemsByCollectionIDs(ctx, chunk)
				if err != nil {
					return fmt.Errorf("srs: list review filter collection items: %w", err)
				}
				for _, item := range items {
					if _, dup := seen[item.EntryID]; dup {
						continue
					}
					seen[item.EntryID] = struct{}{}
					filterEntryIDs = append(filterEntryIDs, item.EntryID)
				}
			}
			if len(filterEntryIDs) == 0 {
				return nil
			}
			slices.Sort(filterEntryIDs)
		}

		settings, err := s.loadUserSettings(ctx, q, userID)
		if err != nil {
			return err
		}
		sched, err := s.newScheduler(settings)
		if err != nil {
			return fmt.Errorf("srs: build fsrs scheduler for review queue: %w", err)
		}

		var (
			candidates  []dueCardRow
			total       int
			buriedCount int
			nextDueAt   *time.Time
		)

		if colPub == "" {
			cnt, err := q.CountOwnDueSRSCards(ctx, sqlcgen.CountOwnDueSRSCardsParams{
				UserID: userID,
				Now:    nowUnix,
			})
			if err != nil {
				return fmt.Errorf("srs: count due review cards: %w", err)
			}
			total = int(cnt)

			buried, err := q.CountOwnBuriedDueSRSCards(ctx, sqlcgen.CountOwnBuriedDueSRSCardsParams{
				UserID: userID,
				Now:    nowUnix,
			})
			if err != nil {
				return fmt.Errorf("srs: count buried due review cards: %w", err)
			}
			buriedCount = int(buried)

			nextDueNull, err := q.GetOwnNextDueSRSCardAt(ctx, sqlcgen.GetOwnNextDueSRSCardAtParams{
				UserID: userID,
				Now:    nowUnix,
			})
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return fmt.Errorf("srs: get next due review card at: %w", err)
			}
			nextDueAt = nullUnixToTimePtr(nextDueNull)

			if total > 0 {
				fetchWindow := int64(max(limit*4, 100))
				rows, err := q.ListOwnDueSRSCards(ctx, sqlcgen.ListOwnDueSRSCardsParams{
					UserID: userID,
					Now:    nowUnix,
					Limit:  fetchWindow,
				})
				if err != nil {
					return fmt.Errorf("srs: list due review cards: %w", err)
				}
				candidates = make([]dueCardRow, 0, len(rows))
				for _, r := range rows {
					candidates = append(candidates, mapGlobalDueRow(r))
				}
			}
		} else {
			for chunk := range slices.Chunk(filterEntryIDs, sqlBatchChunkSize) {
				buried, err := q.CountOwnBuriedDueSRSCardsByEntryIDs(ctx, sqlcgen.CountOwnBuriedDueSRSCardsByEntryIDsParams{
					UserID:   userID,
					Now:      nowUnix,
					EntryIds: chunk,
				})
				if err != nil {
					return fmt.Errorf("srs: count buried due review cards by deck: %w", err)
				}
				buriedCount += int(buried)

				nextDueNull, err := q.GetOwnNextDueSRSCardAtByEntryIDs(ctx, sqlcgen.GetOwnNextDueSRSCardAtByEntryIDsParams{
					UserID:   userID,
					Now:      nowUnix,
					EntryIds: chunk,
				})
				if err != nil && !errors.Is(err, sql.ErrNoRows) {
					return fmt.Errorf("srs: get next due review card by deck: %w", err)
				}
				if nextDueNull.Valid {
					cand := time.Unix(nextDueNull.Int64, 0).UTC()
					if nextDueAt == nil || cand.Before(*nextDueAt) {
						nextDueAt = &cand
					}
				}

				rows, err := q.ListOwnDueSRSCardsByEntryIDs(ctx, sqlcgen.ListOwnDueSRSCardsByEntryIDsParams{
					UserID:   userID,
					Now:      nowUnix,
					EntryIds: chunk,
				})
				if err != nil {
					return fmt.Errorf("srs: list due review cards by deck: %w", err)
				}
				for _, r := range rows {
					candidates = append(candidates, mapDeckDueRow(r))
				}
			}
			slices.SortFunc(candidates, compareDueCards)
			total = len(candidates)
		}

		result.Total = total
		result.BuriedCount = buriedCount
		result.NextDueAt = nextDueAt
		if len(candidates) == 0 {
			return nil
		}

		separated := studycard.SeparateSiblings(candidates, func(c dueCardRow) string {
			return c.entryPublicID
		})
		window := separated[:min(len(separated), limit)]

		resolvedCards, err := s.resolveReviewWindowCards(ctx, q, actor, window, localeOverride, sched, now)
		if err != nil {
			return err
		}
		result.Items = resolvedCards
		return nil
	})
	if err != nil {
		return ReviewQueueResult{}, err
	}
	return result, nil
}

// GradeReviewCard grades an active graduated SRS card with FSRS-6, records an
// immutable srs_review_logs entry, optionally buries same-entry due review
// siblings until the next local rollover boundary, and supports AttemptKey
// idempotent replay and ExpectedVersion optimistic concurrency.
func (s *Service) GradeReviewCard(
	ctx context.Context,
	actor authz.Principal,
	cardPublicID string,
	input GradeReviewInput,
) (GradeReviewResult, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return GradeReviewResult{}, err
	}

	cardPub := strings.TrimSpace(cardPublicID)
	if !publicid.IsValid(cardPub) {
		return GradeReviewResult{}, ErrCardNotFound
	}

	var issues []ValidationIssue
	if !input.Rating.Valid() {
		issues = append(issues, ValidationIssue{
			Field:  "rating",
			Code:   "srs.review.invalid_rating",
			Params: map[string]any{"value": string(input.Rating)},
		})
	}
	if !input.Modality.Valid() {
		issues = append(issues, ValidationIssue{
			Field:  "modality",
			Code:   "srs.review.invalid_modality",
			Params: map[string]any{"value": string(input.Modality)},
		})
	}
	if input.DurationMs != nil && (*input.DurationMs < 0 || *input.DurationMs > MaxDurationMs) {
		issues = append(issues, ValidationIssue{
			Field:  "durationMs",
			Code:   "srs.review.out_of_range",
			Params: map[string]any{"min": 0, "max": MaxDurationMs},
		})
	}
	attemptKey := strings.TrimSpace(input.AttemptKey)
	if input.AttemptKey != "" && attemptKey == "" {
		issues = append(issues, ValidationIssue{
			Field: "attemptKey",
			Code:  "srs.review.invalid_attempt_key",
		})
	} else if len(attemptKey) > MaxAttemptKeyLength {
		issues = append(issues, ValidationIssue{
			Field:  "attemptKey",
			Code:   "srs.review.attempt_key_too_long",
			Params: map[string]any{"max": MaxAttemptKeyLength},
		})
	}
	if input.ExpectedVersion != nil && *input.ExpectedVersion < 1 {
		issues = append(issues, ValidationIssue{
			Field:  "expectedVersion",
			Code:   "srs.review.out_of_range",
			Params: map[string]any{"min": 1},
		})
	}
	if len(issues) > 0 {
		return GradeReviewResult{}, newValidationError(issues...)
	}

	sourceColPub := strings.TrimSpace(input.SourceCollectionID)
	if sourceColPub != "" && !publicid.IsValid(sourceColPub) {
		return GradeReviewResult{}, authz.ErrNotFound
	}

	userID := actor.UserID.Int64()
	now := s.now()
	nowUnix := now.Unix()
	var result GradeReviewResult

	err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		card, err := q.GetOwnSRSCardByPublicID(ctx, sqlcgen.GetOwnSRSCardByPublicIDParams{
			UserID:   userID,
			PublicID: cardPub,
		})
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrCardNotFound
			}
			return fmt.Errorf("srs: get card for grading: %w", err)
		}

		// Idempotency check runs before status, graduation, and expectedVersion guards
		// so network retries always replay the original result cleanly.
		if attemptKey != "" {
			logRow, err := q.GetOwnSRSReviewLogByAttemptKey(ctx, sqlcgen.GetOwnSRSReviewLogByAttemptKeyParams{
				UserID:     userID,
				SrsCardID:  card.ID,
				AttemptKey: sql.NullString{String: attemptKey, Valid: true},
			})
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return fmt.Errorf("srs: check review attempt key: %w", err)
			}
			if err == nil {
				nextDueNull, err := q.GetOwnNextDueSRSCardAt(ctx, sqlcgen.GetOwnNextDueSRSCardAtParams{
					UserID: userID,
					Now:    nowUnix,
				})
				if err != nil && !errors.Is(err, sql.ErrNoRows) {
					return fmt.Errorf("srs: get next due after replay: %w", err)
				}
				reviewedAt := time.Unix(logRow.ReviewedAt, 0).UTC()
				dueAt := reviewedAt.Add(time.Duration(math.Round(logRow.ScheduledDays*86400)) * time.Second)
				result = GradeReviewResult{
					CardID:             card.PublicID,
					ReviewLogID:        logRow.PublicID,
					FSRSState:          fsrs.State(logRow.PostState),
					Stability:          logRow.PostStability,
					Difficulty:         logRow.PostDifficulty,
					ElapsedDays:        logRow.ElapsedDays,
					ScheduledDays:      logRow.ScheduledDays,
					Reps:               int(card.Reps),
					Lapses:             int(card.Lapses),
					Step:               int(logRow.PostStep),
					DueAt:              dueAt,
					LastReviewAt:       reviewedAt,
					Version:            int(card.Version),
					BuriedSiblingCount: 0,
					NextDueAt:          nullUnixToTimePtr(nextDueNull),
					Replayed:           true,
				}
				return nil
			}
		}

		if CardStatus(card.Status) != CardActive || !card.GraduatedAt.Valid || !card.DueAt.Valid {
			return ErrCardNotReviewable
		}
		if input.ExpectedVersion != nil && int(card.Version) != *input.ExpectedVersion {
			return ErrCardStale
		}

		var sourceColID sql.NullInt64
		if sourceColPub != "" {
			colCtx, err := studycard.ResolveAccessibleCollection(ctx, q, actor, sourceColPub)
			if err != nil {
				return err
			}
			sourceColID = sql.NullInt64{Int64: colCtx.TargetID, Valid: true}
		}

		settings, err := s.loadUserSettings(ctx, q, userID)
		if err != nil {
			return err
		}
		loc, err := ValidateTimezone(settings.Timezone)
		if err != nil {
			loc = time.UTC
		}
		sched, err := s.newScheduler(settings)
		if err != nil {
			return fmt.Errorf("srs: build fsrs scheduler for grading: %w", err)
		}

		cardState := fsrs.CardState{
			State:         fsrs.State(card.FsrsState),
			Stability:     card.Stability,
			Difficulty:    card.Difficulty,
			ElapsedDays:   card.ElapsedDays,
			ScheduledDays: card.ScheduledDays,
			Reps:          int(card.Reps),
			Lapses:        int(card.Lapses),
			Step:          int(card.Step),
			DueAt:         time.Unix(card.DueAt.Int64, 0).UTC(),
			LastReviewAt:  nullUnixToTimePtr(card.LastReviewAt),
		}

		schedRes, err := sched.Next(cardState, now, input.Rating)
		if err != nil {
			return fmt.Errorf("srs: schedule review grade: %w", err)
		}

		dueUnix := schedRes.Card.DueAt.UTC().Unix()
		rows, err := q.UpdateOwnSRSCardAfterGrade(ctx, sqlcgen.UpdateOwnSRSCardAfterGradeParams{
			FsrsState:       string(schedRes.Card.State),
			Stability:       schedRes.Card.Stability,
			Difficulty:      schedRes.Card.Difficulty,
			ElapsedDays:     schedRes.Delta.ElapsedDays,
			ScheduledDays:   schedRes.Delta.ScheduledDays,
			Reps:            int64(schedRes.Card.Reps),
			Lapses:          int64(schedRes.Card.Lapses),
			Step:            int64(schedRes.Card.Step),
			DueAt:           sql.NullInt64{Int64: dueUnix, Valid: true},
			LastReviewAt:    sql.NullInt64{Int64: nowUnix, Valid: true},
			BuriedUntil:     sql.NullInt64{},
			UpdatedAt:       nowUnix,
			ID:              card.ID,
			UserID:          userID,
			ExpectedVersion: card.Version,
		})
		if err != nil {
			return fmt.Errorf("srs: update card after grade: %w", err)
		}
		if rows != 1 {
			return ErrCardStale
		}

		logPub, err := publicid.New()
		if err != nil {
			return fmt.Errorf("srs: generate review log public id: %w", err)
		}
		logRow, err := q.InsertOwnSRSReviewLog(ctx, sqlcgen.InsertOwnSRSReviewLogParams{
			PublicID:           logPub,
			SrsCardID:          card.ID,
			UserID:             userID,
			CardGeneration:     card.CardGeneration,
			Rating:             string(input.Rating),
			ElapsedDays:        schedRes.Delta.ElapsedDays,
			ScheduledDays:      schedRes.Delta.ScheduledDays,
			PreState:           string(schedRes.Delta.PreState),
			PreStability:       schedRes.Delta.PreStability,
			PreDifficulty:      schedRes.Delta.PreDifficulty,
			PreStep:            int64(schedRes.Delta.PreStep),
			PostState:          string(schedRes.Delta.PostState),
			PostStability:      schedRes.Delta.PostStability,
			PostDifficulty:     schedRes.Delta.PostDifficulty,
			PostStep:           int64(schedRes.Delta.PostStep),
			Overridden:         boolToInt64(input.Overridden),
			Modality:           string(input.Modality),
			DurationMs:         ptrIntToNullInt64(input.DurationMs),
			SourceCollectionID: sourceColID,
			AttemptKey:         sql.NullString{String: attemptKey, Valid: attemptKey != ""},
			ReviewedAt:         nowUnix,
		})
		if err != nil {
			return fmt.Errorf("srs: insert review log: %w", err)
		}

		buriedCount := 0
		if settings.BurySiblings {
			nextRollover := NextRolloverBoundary(now, settings.RolloverHour, loc)
			// Strictly before nextRollover so future-day review siblings due at or after
			// rollover keep updated_at untouched and are never unnecessarily buried.
			buried, err := q.BuryOwnSiblingSRSCards(ctx, sqlcgen.BuryOwnSiblingSRSCardsParams{
				BuriedUntil:   sql.NullInt64{Int64: nextRollover.Unix(), Valid: true},
				UpdatedAt:     nowUnix,
				UserID:        userID,
				EntryID:       card.EntryID,
				ExcludeCardID: card.ID,
				DueBefore:     nextRollover.Unix() - 1,
			})
			if err != nil {
				return fmt.Errorf("srs: bury sibling cards: %w", err)
			}
			buriedCount = int(buried)
		}

		nextDueNull, err := q.GetOwnNextDueSRSCardAt(ctx, sqlcgen.GetOwnNextDueSRSCardAtParams{
			UserID: userID,
			Now:    nowUnix,
		})
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("srs: get next due after grade: %w", err)
		}

		result = GradeReviewResult{
			CardID:             card.PublicID,
			ReviewLogID:        logRow.PublicID,
			FSRSState:          schedRes.Card.State,
			Stability:          schedRes.Card.Stability,
			Difficulty:         schedRes.Card.Difficulty,
			ElapsedDays:        schedRes.Delta.ElapsedDays,
			ScheduledDays:      schedRes.Delta.ScheduledDays,
			Reps:               schedRes.Card.Reps,
			Lapses:             schedRes.Card.Lapses,
			Step:               schedRes.Card.Step,
			DueAt:              time.Unix(dueUnix, 0).UTC(),
			LastReviewAt:       now,
			Version:            int(card.Version) + 1,
			BuriedSiblingCount: buriedCount,
			NextDueAt:          nullUnixToTimePtr(nextDueNull),
			Replayed:           false,
		}
		return nil
	})
	if err != nil {
		return GradeReviewResult{}, err
	}

	s.log(ctx, slog.LevelDebug, "srs review card graded",
		slog.String("card_id", cardPub),
		slog.String("rating", string(input.Rating)),
		slog.String("post_state", string(result.FSRSState)),
		slog.Int("buried_siblings", result.BuriedSiblingCount),
		slog.Bool("replayed", result.Replayed),
	)
	return result, nil
}

func (s *Service) resolveReviewWindowCards(
	ctx context.Context,
	q *sqlcgen.Queries,
	actor authz.Principal,
	window []dueCardRow,
	localeOverride string,
	sched fsrs.Scheduler,
	now time.Time,
) ([]ReviewCard, error) {
	userID := actor.UserID.Int64()

	enrollments, err := q.ListOwnSRSEnrollments(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("srs: list enrollments for review resolution: %w", err)
	}
	enrollmentLocaleByRoot := make(map[int64]string, len(enrollments))
	activeEnrolled := make([]*activeEnrolledDeckRef, 0, len(enrollments))
	for _, enr := range enrollments {
		enrollmentLocaleByRoot[enr.RootCollectionID] = enr.LocaleOverride.String
		if EnrollmentStatus(enr.Status) == EnrollmentActive {
			activeEnrolled = append(activeEnrolled, &activeEnrolledDeckRef{
				rootID:         enr.RootCollectionID,
				localeOverride: enr.LocaleOverride.String,
			})
		}
	}

	// Cache loaded overlay trees (nil marks an inaccessible or deleted deck).
	treeCache := make(map[int64]*deckOverlayTree)
	loadTree := func(colID int64) (*deckOverlayTree, error) {
		if tree, cached := treeCache[colID]; cached {
			return tree, nil
		}
		tree, err := loadAccessibleDeckOverlayTree(ctx, q, actor, colID)
		if err != nil {
			return nil, err
		}
		treeCache[colID] = tree
		return tree, nil
	}

	type deckGroupKey struct {
		deckID int64
		locale string
	}
	deckGroups := make(map[deckGroupKey][]resolvedReviewAssignment)
	deckGroupOrder := make([]deckGroupKey, 0)
	canonicalFallback := make([]resolvedReviewAssignment, 0)

	for i, card := range window {
		var (
			winTree *deckOverlayTree
			winLoc  string
			checked int64
		)

		// Tier 1: origin_collection_id if accessible and still containing entry_id.
		if card.originCollectionID.Valid {
			checked = card.originCollectionID.Int64
			tree, err := loadTree(checked)
			if err != nil {
				return nil, err
			}
			if tree != nil {
				if _, ok := tree.winItemByEntry[card.entryID]; ok {
					winTree = tree
					winLoc = resolveReviewDeckLocale(
						localeOverride,
						enrollmentLocaleByRoot[checked],
						card.originLocale,
						tree.colCtx,
					)
				}
			}
		}

		// Tier 2: highest-priority active accessible enrolled deck containing entry_id.
		if winTree == nil {
			for _, ref := range activeEnrolled {
				if ref.rootID == checked {
					continue
				}
				if !ref.loaded {
					tree, err := loadTree(ref.rootID)
					if err != nil {
						return nil, err
					}
					ref.tree = tree
					ref.loaded = true
				}
				if ref.tree == nil {
					continue
				}
				if _, ok := ref.tree.winItemByEntry[card.entryID]; ok {
					winTree = ref.tree
					winLoc = resolveReviewDeckLocale(
						localeOverride,
						ref.localeOverride,
						card.originLocale,
						ref.tree.colCtx,
					)
					break
				}
			}
		}

		if winTree != nil {
			k := deckGroupKey{deckID: winTree.colCtx.TargetID, locale: winLoc}
			if _, exists := deckGroups[k]; !exists {
				deckGroupOrder = append(deckGroupOrder, k)
			}
			deckGroups[k] = append(deckGroups[k], resolvedReviewAssignment{
				index:        i,
				card:         card,
				deckID:       winTree.colCtx.TargetID,
				deckPublicID: winTree.colCtx.TargetPublicID,
				activeLocale: winLoc,
			})
			continue
		}

		// Tier 3: canonical fallback.
		canonicalFallback = append(canonicalFallback, resolvedReviewAssignment{
			index:        i,
			card:         card,
			activeLocale: resolveCanonicalReviewLocale(localeOverride, card.originLocale),
		})
	}

	payloadByIdx := make([]any, len(window))
	hasPayload := make([]bool, len(window))
	resolvedFromByIdx := make([]*string, len(window))

	builders := s.builders
	if builders == nil {
		builders = studycard.DefaultBuilderRegistry()
	}

	for _, k := range deckGroupOrder {
		group := deckGroups[k]
		tree := treeCache[k.deckID]
		builtMap, err := buildDeckReviewPayloads(ctx, q, builders, tree, k.locale, group)
		if err != nil {
			return nil, err
		}
		for _, item := range group {
			p, ok := builtMap[item.index]
			if !ok {
				// Winning deck overlay no longer emits this facet (e.g., hidden reading
				// or removed stroke); fall back to canonical so the card is never dropped.
				canonicalFallback = append(canonicalFallback, resolvedReviewAssignment{
					index:        item.index,
					card:         item.card,
					activeLocale: resolveCanonicalReviewLocale(localeOverride, item.card.originLocale),
				})
				continue
			}
			fromPub := item.deckPublicID
			payloadByIdx[item.index] = p
			hasPayload[item.index] = true
			resolvedFromByIdx[item.index] = &fromPub
		}
	}

	if len(canonicalFallback) > 0 {
		byLocale := make(map[string][]resolvedReviewAssignment)
		localeOrder := make([]string, 0)
		for _, item := range canonicalFallback {
			if _, exists := byLocale[item.activeLocale]; !exists {
				localeOrder = append(localeOrder, item.activeLocale)
			}
			byLocale[item.activeLocale] = append(byLocale[item.activeLocale], item)
		}
		for _, loc := range localeOrder {
			group := byLocale[loc]
			entryIDs := make([]int64, 0, len(group))
			seen := make(map[int64]struct{}, len(group))
			needStrokes := false
			for _, item := range group {
				if item.card.cardType == studycard.CardKanjiWriting {
					needStrokes = true
				}
				if _, dup := seen[item.card.entryID]; !dup {
					seen[item.card.entryID] = struct{}{}
					entryIDs = append(entryIDs, item.card.entryID)
				}
			}
			subjects, err := studycard.ResolveCanonicalSubjects(ctx, q, entryIDs, loc, needStrokes)
			if err != nil {
				return nil, err
			}
			for _, item := range group {
				subj, ok := subjects[item.card.entryID]
				if !ok {
					continue
				}
				p, found := buildSingleMatchingPayload(builders, subj, item.card.cardType, item.card.facetKey)
				if !found {
					continue
				}
				payloadByIdx[item.index] = p
				hasPayload[item.index] = true
				resolvedFromByIdx[item.index] = nil
			}
		}
	}

	hydrateEntryIDs := make([]int64, 0, len(window))
	hydratePayloads := make([]any, 0, len(window))
	hydrateIndexes := make([]int, 0, len(window))
	for i, card := range window {
		if !hasPayload[i] {
			s.log(ctx, slog.LevelWarn, "srs review card payload unavailable in deck and canonical sources",
				slog.String("card_id", card.publicID),
				slog.String("entry_id", card.entryPublicID),
				slog.String("card_type", string(card.cardType)),
				slog.String("facet_key", card.facetKey),
			)
			continue
		}
		hydrateEntryIDs = append(hydrateEntryIDs, card.entryID)
		hydratePayloads = append(hydratePayloads, payloadByIdx[i])
		hydrateIndexes = append(hydrateIndexes, i)
	}

	if len(hydratePayloads) > 0 {
		hydrated, err := studycard.HydrateCardUserOverlays(ctx, q, userID, hydrateEntryIDs, hydratePayloads)
		if err != nil {
			return nil, err
		}
		for pos, idx := range hydrateIndexes {
			payloadByIdx[idx] = hydrated[pos]
		}
	}

	out := make([]ReviewCard, 0, len(hydrateIndexes))
	for _, idx := range hydrateIndexes {
		card := window[idx]
		state := fsrs.CardState{
			State:         card.fsrsState,
			Stability:     card.stability,
			Difficulty:    card.difficulty,
			ElapsedDays:   card.elapsedDays,
			ScheduledDays: card.scheduledDays,
			Reps:          card.reps,
			Lapses:        card.lapses,
			Step:          card.step,
			DueAt:         time.Unix(card.dueAtUnix, 0).UTC(),
			LastReviewAt:  card.lastReviewAt,
		}
		previews, err := sched.Preview(state, now)
		if err != nil {
			return nil, fmt.Errorf("srs: preview review intervals for card %s: %w", card.publicID, err)
		}
		out = append(out, ReviewCard{
			CardID:                   card.publicID,
			EntryID:                  card.entryPublicID,
			EntryKind:                card.entryKind,
			CardType:                 card.cardType,
			FacetKey:                 card.facetKey,
			PayloadVersion:           PayloadVersionV1,
			Payload:                  payloadByIdx[idx],
			FSRSState:                card.fsrsState,
			Stability:                card.stability,
			Difficulty:               card.difficulty,
			Reps:                     card.reps,
			Lapses:                   card.lapses,
			Step:                     card.step,
			DueAt:                    state.DueAt,
			LastReviewAt:             card.lastReviewAt,
			BuriedUntil:              card.buriedUntil,
			Version:                  card.version,
			OriginCollectionID:       studycard.NullStringToPtr(card.originCollectionPublicID),
			OriginLocale:             card.originLocale,
			ResolvedFromCollectionID: resolvedFromByIdx[idx],
			IntervalPreviews:         previews,
		})
	}
	return out, nil
}

func loadAccessibleDeckOverlayTree(
	ctx context.Context,
	q *sqlcgen.Queries,
	actor authz.Principal,
	colID int64,
) (*deckOverlayTree, error) {
	colRow, err := q.GetCollectionByID(ctx, colID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("srs: get collection for review overlay: %w", err)
	}
	colCtx, err := studycard.ResolveAccessibleCollection(ctx, q, actor, colRow.PublicID)
	if err != nil {
		if errors.Is(err, authz.ErrNotFound) {
			return nil, nil
		}
		return nil, err
	}
	orderedCols, err := studycard.CollectOrderedCollections(ctx, q, colCtx, true)
	if err != nil {
		return nil, err
	}
	if len(orderedCols) > MaxSubtreeCollections {
		return nil, newValidationError(ValidationIssue{
			Field: "collectionId",
			Code:  "srs.deck.too_large",
			Params: map[string]any{
				"collections": len(orderedCols),
				"max":         MaxSubtreeCollections,
			},
		})
	}
	colIDs := make([]int64, len(orderedCols))
	colByID := make(map[int64]studycard.CollectionNodeInfo, len(orderedCols))
	for _, c := range orderedCols {
		colIDs[c.DFSIndex] = c.ID
		colByID[c.ID] = c
	}
	var rawItems []sqlcgen.ListCollectionItemsByCollectionIDsRow
	for chunk := range slices.Chunk(colIDs, sqlBatchChunkSize) {
		part, err := q.ListCollectionItemsByCollectionIDs(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("srs: list collection items for review overlay: %w", err)
		}
		rawItems = append(rawItems, part...)
	}
	slices.SortFunc(rawItems, func(a, b sqlcgen.ListCollectionItemsByCollectionIDsRow) int {
		if c := cmp.Compare(colByID[a.CollectionID].DFSIndex, colByID[b.CollectionID].DFSIndex); c != 0 {
			return c
		}
		if c := cmp.Compare(a.SortOrder, b.SortOrder); c != 0 {
			return c
		}
		return cmp.Compare(a.EntryPublicID, b.EntryPublicID)
	})
	rawItems = studycard.GroupCollectionItemsParentFirst(rawItems)

	winItemByEntry := make(map[int64]sqlcgen.ListCollectionItemsByCollectionIDsRow, len(rawItems))
	for _, item := range rawItems {
		if _, exists := winItemByEntry[item.EntryID]; !exists {
			winItemByEntry[item.EntryID] = item
		}
	}
	return &deckOverlayTree{
		colCtx:         colCtx,
		colByID:        colByID,
		rawItems:       rawItems,
		winItemByEntry: winItemByEntry,
	}, nil
}

func buildDeckReviewPayloads(
	ctx context.Context,
	q *sqlcgen.Queries,
	builders *studycard.BuilderRegistry,
	tree *deckOverlayTree,
	activeLocale string,
	group []resolvedReviewAssignment,
) (map[int]any, error) {
	allEntrySet := make(map[int64]struct{}, len(group))
	allEntryIDs := make([]int64, 0, len(group))
	var radicalIDs, kanjiIDs, vocabIDs []int64
	usedColSet := make(map[int64]struct{})
	needStrokes := false

	for _, item := range group {
		if item.card.cardType == studycard.CardKanjiWriting {
			needStrokes = true
		}
		if _, dup := allEntrySet[item.card.entryID]; dup {
			continue
		}
		winItem, ok := tree.winItemByEntry[item.card.entryID]
		if !ok {
			continue
		}
		allEntrySet[item.card.entryID] = struct{}{}
		allEntryIDs = append(allEntryIDs, item.card.entryID)
		usedColSet[winItem.CollectionID] = struct{}{}
		switch item.card.entryKind {
		case entryoverlay.EntryKindRadical:
			radicalIDs = append(radicalIDs, item.card.entryID)
		case entryoverlay.EntryKindKanji:
			kanjiIDs = append(kanjiIDs, item.card.entryID)
		case entryoverlay.EntryKindVocab:
			vocabIDs = append(vocabIDs, item.card.entryID)
		}
	}
	if len(allEntryIDs) == 0 {
		return nil, nil
	}

	usedColIDs := make([]int64, 0, len(usedColSet))
	for cid := range usedColSet {
		usedColIDs = append(usedColIDs, cid)
	}

	var (
		radicalBundles map[int64]*studycard.RadicalBundle
		kanjiBundles   map[int64]*studycard.KanjiBundle
		vocabBundles   map[int64]*studycard.VocabBundle
		overlays       map[studycard.ColEntryKey]*studycard.DeckOverlayBundle
		err            error
	)
	if len(radicalIDs) > 0 {
		radicalBundles, err = studycard.LoadRadicalBundles(ctx, q, radicalIDs, activeLocale)
		if err != nil {
			return nil, err
		}
	}
	if len(kanjiIDs) > 0 {
		kanjiBundles, err = studycard.LoadKanjiBundles(ctx, q, kanjiIDs, needStrokes)
		if err != nil {
			return nil, err
		}
	}
	if len(vocabIDs) > 0 {
		vocabBundles, err = studycard.LoadVocabBundles(ctx, q, vocabIDs, activeLocale)
		if err != nil {
			return nil, err
		}
	}
	overlays, err = studycard.LoadDeckOverlaysByCollectionIDs(ctx, q, usedColIDs, allEntryIDs, tree.colCtx.EnabledLocales)
	if err != nil {
		return nil, err
	}
	chipMeanings, err := studycard.ResolveChipDisplayMeanings(
		ctx,
		q,
		tree.colCtx,
		activeLocale,
		tree.rawItems,
		radicalBundles,
		kanjiBundles,
		vocabBundles,
		usedColSet,
		allEntrySet,
		overlays,
	)
	if err != nil {
		return nil, err
	}

	subjects := make(map[int64]studycard.SubjectContext, len(allEntryIDs))
	for _, entryID := range allEntryIDs {
		winItem := tree.winItemByEntry[entryID]
		colInfo := tree.colByID[winItem.CollectionID]
		srcColID := colInfo.ID
		deckOv, err := studycard.BuildDeckOverlayForItem(
			winItem,
			overlays[studycard.ColEntryKey{CollectionID: winItem.CollectionID, EntryID: entryID}],
			tree.colCtx.EnabledLocales,
		)
		if err != nil {
			return nil, err
		}

		switch entryoverlay.EntryKind(winItem.EntryKind) {
		case entryoverlay.EntryKindRadical:
			rb, ok := radicalBundles[entryID]
			if !ok {
				continue
			}
			canonical, err := studycard.BuildCanonicalRadicalEntry(rb)
			if err != nil {
				return nil, err
			}
			resolved := entryoverlay.ResolveDeck(canonical, deckOv, activeLocale, tree.colCtx.PrimaryLocale, tree.colCtx.EnabledLocales)
			positions := make([]string, 0, len(rb.Positions))
			for _, pos := range rb.Positions {
				positions = append(positions, pos.Position)
			}
			var originKanji *studycard.RadicalOriginKanjiRef
			if rb.OriginKanji != nil {
				primaryMeaning := rb.OriginKanji.PrimaryMeaning
				if rm, ok := chipMeanings[rb.OriginKanji.KanjiID]; ok && rm != "" {
					primaryMeaning = rm
				}
				originKanji = &studycard.RadicalOriginKanjiRef{
					EntryID:        rb.OriginKanji.KanjiPublicID,
					Character:      rb.OriginKanji.Character,
					PrimaryMeaning: primaryMeaning,
				}
			}
			subjects[rb.Row.ID] = studycard.SubjectContext{
				EntryID:                  rb.Row.ID,
				EntryPublicID:            rb.Row.PublicID,
				EntryKind:                entryoverlay.EntryKindRadical,
				Character:                rb.Row.Character.String,
				Slug:                     rb.Row.Slug,
				JapaneseName:             rb.Row.JapaneseName,
				StrokeCount:              int(rb.Row.StrokeCount),
				KangxiNumber:             studycard.NullInt64ToPtr(rb.Row.KangxiNumber),
				Positions:                positions,
				OriginKanji:              originKanji,
				SourceCollectionID:       &srcColID,
				SourceCollectionPublicID: colInfo.PublicID,
				SourceCollectionTitle:    colInfo.Title,
				Effective:                resolved,
			}

		case entryoverlay.EntryKindKanji:
			kb, ok := kanjiBundles[entryID]
			if !ok {
				continue
			}
			canonical, err := studycard.BuildCanonicalKanjiEntry(kb)
			if err != nil {
				return nil, err
			}
			resolved := entryoverlay.ResolveDeck(canonical, deckOv, activeLocale, tree.colCtx.PrimaryLocale, tree.colCtx.EnabledLocales)
			subjects[kb.Row.ID] = studycard.SubjectContext{
				EntryID:                  kb.Row.ID,
				EntryPublicID:            kb.Row.PublicID,
				EntryKind:                entryoverlay.EntryKindKanji,
				Character:                kb.Row.Character,
				StrokeCount:              int(kb.Row.StrokeCount),
				StrokePaths:              kb.Strokes,
				JLPTLevel:                studycard.NullInt64ToPtr(kb.Row.JlptLevel),
				JoyoGrade:                studycard.NullInt64ToPtr(kb.Row.JoyoGrade),
				SourceCollectionID:       &srcColID,
				SourceCollectionPublicID: colInfo.PublicID,
				SourceCollectionTitle:    colInfo.Title,
				Effective:                resolved,
				Components:               studycard.MapCardComponents(kb.Components, activeLocale, tree.colCtx.PrimaryLocale, chipMeanings),
			}

		case entryoverlay.EntryKindVocab:
			vb, ok := vocabBundles[entryID]
			if !ok {
				continue
			}
			canonical, err := studycard.BuildCanonicalVocabEntry(vb)
			if err != nil {
				return nil, err
			}
			resolved := entryoverlay.ResolveDeck(canonical, deckOv, activeLocale, tree.colCtx.PrimaryLocale, tree.colCtx.EnabledLocales)
			if !studycard.HasExplicitVocabReadingOverlay(deckOv) {
				resolved.Readings = studycard.SelectVocabAnchorReading(vb, resolved.Readings)
			}
			var parentKanjiID *string
			if winItem.ParentRole.String == "vocab" {
				parentKanjiID = studycard.NullStringToPtr(winItem.ParentEntryPublicID)
			}
			subjects[vb.Row.ID] = studycard.SubjectContext{
				EntryID:                  vb.Row.ID,
				EntryPublicID:            vb.Row.PublicID,
				EntryKind:                entryoverlay.EntryKindVocab,
				DisplayForm:              vb.Row.DisplayForm,
				PrimaryReading:           vb.Row.PrimaryReading,
				UsuallyKana:              vb.Row.UsuallyKana != 0,
				FuriganaSegments:         studycard.PickVocabFuriganaSegments(vb),
				VocabSenses:              studycard.MapVocabSenseRefs(vb, resolved),
				VocabKanji:               studycard.MapVocabKanjiChipRefs(vb.Kanji, chipMeanings),
				ParentKanjiID:            parentKanjiID,
				SourceCollectionID:       &srcColID,
				SourceCollectionPublicID: colInfo.PublicID,
				SourceCollectionTitle:    colInfo.Title,
				Effective:                resolved,
			}
		}
	}

	out := make(map[int]any, len(group))
	for _, item := range group {
		subj, ok := subjects[item.card.entryID]
		if !ok {
			continue
		}
		p, found := buildSingleMatchingPayload(builders, subj, item.card.cardType, item.card.facetKey)
		if found {
			out[item.index] = p
		}
	}
	return out, nil
}

func buildSingleMatchingPayload(
	builders *studycard.BuilderRegistry,
	subj studycard.SubjectContext,
	cardType studycard.CardType,
	facetKey string,
) (any, bool) {
	built := builders.BuildForSubject(subj, []studycard.CardType{cardType})
	for _, card := range built {
		if card.CardType == cardType && card.FacetKey == facetKey {
			return card.Payload, true
		}
	}
	return nil, false
}

func resolveReviewDeckLocale(
	requestOverride string,
	enrollmentOverride string,
	originLocale string,
	colCtx studycard.ResolvedCollectionContext,
) string {
	preferred := requestOverride
	if preferred == "" {
		preferred = enrollmentOverride
	}
	if preferred == "" {
		preferred = originLocale
	}
	return entryoverlay.ResolveActiveDeckLocale(preferred, colCtx.EnabledLocales, colCtx.PrimaryLocale)
}

func resolveCanonicalReviewLocale(requestOverride, originLocale string) string {
	preferred := requestOverride
	if preferred == "" {
		preferred = originLocale
	}
	return entryoverlay.ResolveActiveDeckLocale(preferred, entryoverlay.SupportedLocales, "en")
}

func normalizeOptionalReviewLocale(raw string) (string, *ValidationIssue) {
	trimmed := strings.ToLower(strings.TrimSpace(raw))
	if trimmed == "" {
		return "", nil
	}
	if len(trimmed) < 2 || len(trimmed) > MaxLocaleOverrideLength || !entryoverlay.SupportedLocale(trimmed) {
		return "", &ValidationIssue{
			Field:  "locale",
			Code:   "srs.review.invalid_locale",
			Params: map[string]any{"value": raw},
		}
	}
	return trimmed, nil
}

func mapGlobalDueRow(r sqlcgen.ListOwnDueSRSCardsRow) dueCardRow {
	return dueCardRow{
		id:                       r.ID,
		publicID:                 r.PublicID,
		entryID:                  r.EntryID,
		entryPublicID:            r.EntryPublicID,
		entryKind:                entryoverlay.EntryKind(r.EntryKind),
		cardType:                 studycard.CardType(r.CardType),
		facetKey:                 r.FacetKey,
		fsrsState:                fsrs.State(r.FsrsState),
		stability:                r.Stability,
		difficulty:               r.Difficulty,
		elapsedDays:              r.ElapsedDays,
		scheduledDays:            r.ScheduledDays,
		reps:                     int(r.Reps),
		lapses:                   int(r.Lapses),
		step:                     int(r.Step),
		dueAtUnix:                r.DueAt.Int64,
		lastReviewAt:             nullUnixToTimePtr(r.LastReviewAt),
		buriedUntil:              nullUnixToTimePtr(r.BuriedUntil),
		version:                  int(r.Version),
		originCollectionID:       r.OriginCollectionID,
		originCollectionPublicID: r.OriginCollectionPublicID,
		originLocale:             r.OriginLocale,
	}
}

func mapDeckDueRow(r sqlcgen.ListOwnDueSRSCardsByEntryIDsRow) dueCardRow {
	return dueCardRow{
		id:                       r.ID,
		publicID:                 r.PublicID,
		entryID:                  r.EntryID,
		entryPublicID:            r.EntryPublicID,
		entryKind:                entryoverlay.EntryKind(r.EntryKind),
		cardType:                 studycard.CardType(r.CardType),
		facetKey:                 r.FacetKey,
		fsrsState:                fsrs.State(r.FsrsState),
		stability:                r.Stability,
		difficulty:               r.Difficulty,
		elapsedDays:              r.ElapsedDays,
		scheduledDays:            r.ScheduledDays,
		reps:                     int(r.Reps),
		lapses:                   int(r.Lapses),
		step:                     int(r.Step),
		dueAtUnix:                r.DueAt.Int64,
		lastReviewAt:             nullUnixToTimePtr(r.LastReviewAt),
		buriedUntil:              nullUnixToTimePtr(r.BuriedUntil),
		version:                  int(r.Version),
		originCollectionID:       r.OriginCollectionID,
		originCollectionPublicID: r.OriginCollectionPublicID,
		originLocale:             r.OriginLocale,
	}
}

func compareDueCards(a, b dueCardRow) int {
	aIntra := a.fsrsState == fsrs.StateLearning || a.fsrsState == fsrs.StateRelearning
	bIntra := b.fsrsState == fsrs.StateLearning || b.fsrsState == fsrs.StateRelearning
	if aIntra != bIntra {
		if aIntra {
			return -1
		}
		return 1
	}
	if c := cmp.Compare(a.dueAtUnix, b.dueAtUnix); c != 0 {
		return c
	}
	return cmp.Compare(a.id, b.id)
}

func nullUnixToTimePtr(n sql.NullInt64) *time.Time {
	if !n.Valid {
		return nil
	}
	t := time.Unix(n.Int64, 0).UTC()
	return &t
}
