package srs

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/binary"
	"errors"
	"fmt"
	"log/slog"
	mathrand "math/rand/v2"
	"slices"
	"sync"
	"time"

	"github.com/vulpeculaconst/momiji/internal/db"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/fsrs"
	"github.com/vulpeculaconst/momiji/internal/server"
	"github.com/vulpeculaconst/momiji/internal/studycard"
)

// SchedulerFactory constructs an fsrs.Scheduler from a validated fsrs.Config.
type SchedulerFactory func(cfg fsrs.Config) (fsrs.Scheduler, error)

// Option configures optional dependencies for Service (primarily for deterministic testing).
type Option func(*Service)

// WithClock overrides the wall-clock source used for rollover, TTLs, and timestamps.
func WithClock(nowFn func() time.Time) Option {
	return func(s *Service) {
		if nowFn != nil {
			s.nowFn = nowFn
		}
	}
}

// WithRand overrides the pseudo-random generator used for deterministic shuffling.
func WithRand(rng *mathrand.Rand) Option {
	return func(s *Service) {
		if rng != nil {
			s.rng = rng
		}
	}
}

// WithSchedulerFactory overrides how FSRS schedulers are constructed.
func WithSchedulerFactory(factory SchedulerFactory) Option {
	return func(s *Service) {
		if factory != nil {
			s.schedFactory = factory
		}
	}
}

// Service manages SRS user settings, deck enrollments, coverage summaries,
// lesson sessions, and FSRS-6 review scheduling.
type Service struct {
	db           *db.DB
	logger       *slog.Logger
	nowFn        func() time.Time
	rngMu        sync.Mutex
	rng          *mathrand.Rand
	schedFactory SchedulerFactory
	builders     *studycard.BuilderRegistry
}

func NewService(database *db.DB, logger *slog.Logger, opts ...Option) *Service {
	s := &Service{
		db:     database,
		logger: server.EnsureContextLogger(logger),
		nowFn:  time.Now,
		rng:    newCryptoSeededRand(),
		schedFactory: func(cfg fsrs.Config) (fsrs.Scheduler, error) {
			return fsrs.New(cfg)
		},
		builders: studycard.DefaultBuilderRegistry(),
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
	//nolint:gosec // Non-security SRS queue shuffling seeded from crypto/rand.
	return mathrand.New(mathrand.NewPCG(s1, s2))
}

func (s *Service) now() time.Time {
	return s.nowFn().UTC()
}

// nextLocalRand derives an uncontended per-request PRNG under s.rngMu.
func (s *Service) nextLocalRand() *mathrand.Rand {
	s.rngMu.Lock()
	s1 := s.rng.Uint64()
	s2 := s.rng.Uint64()
	s.rngMu.Unlock()
	//nolint:gosec // Non-security SRS queue shuffling derived from service RNG.
	return mathrand.New(mathrand.NewPCG(s1, s2))
}

func (s *Service) log(ctx context.Context, level slog.Level, msg string, attrs ...slog.Attr) {
	if s.logger == nil {
		return
	}
	s.logger.LogAttrs(ctx, level, msg, attrs...)
}

// PruneExpiredLessonSessions deletes all SRS lesson sessions whose expires_at <= now.
func (s *Service) PruneExpiredLessonSessions(ctx context.Context) (int64, error) {
	var pruned int64
	err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		n, err := q.DeleteExpiredSRSLessonSessions(ctx, s.now().Unix())
		if err != nil {
			return fmt.Errorf("srs: prune expired lesson sessions: %w", err)
		}
		pruned = n
		return nil
	})
	return pruned, err
}

// StartCleanupLoop periodically prunes expired SRS lesson sessions until ctx ends,
// returning a wait function that blocks until the goroutine exits.
func (s *Service) StartCleanupLoop(ctx context.Context) func() {
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(LessonCleanupInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				pruned, err := s.PruneExpiredLessonSessions(ctx)
				if err != nil {
					if !errors.Is(err, context.Canceled) {
						s.log(ctx, slog.LevelWarn, "prune expired srs lesson sessions failed", slog.Any("error", err))
					}
					continue
				}
				if pruned > 0 {
					s.log(ctx, slog.LevelDebug, "pruned expired srs lesson sessions", slog.Int64("count", pruned))
				}
			}
		}
	}()
	return func() { <-done }
}

// loadUserSettings reads a user's SRS settings without writing defaults to the database.
func (s *Service) loadUserSettings(ctx context.Context, q *sqlcgen.Queries, userID int64) (UserSettings, error) {
	row, err := q.GetOwnSRSSettings(ctx, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return DefaultUserSettings(), nil
		}
		return UserSettings{}, fmt.Errorf("srs: get user settings: %w", err)
	}
	return mapUserSettingsRow(ctx, q, row)
}

func mapUserSettingsRow(ctx context.Context, q *sqlcgen.Queries, row sqlcgen.SrsUserSetting) (UserSettings, error) {
	weights, err := decodeFSRSWeights(row.FsrsWeightsJson)
	if err != nil {
		return UserSettings{}, err
	}
	rawTypes, err := q.ListOwnSRSUserCardTypes(ctx, row.UserID)
	if err != nil {
		return UserSettings{}, fmt.Errorf("srs: list user card types: %w", err)
	}
	cardTypes := make([]studycard.CardType, 0, len(rawTypes))
	for _, ct := range rawTypes {
		cardTypes = append(cardTypes, studycard.CardType(ct))
	}
	if len(cardTypes) == 0 {
		cardTypes = studycard.CloneDefaultCardTypes()
	}

	var optAt *time.Time
	if row.WeightsOptimizedAt.Valid {
		t := time.Unix(row.WeightsOptimizedAt.Int64, 0).UTC()
		optAt = &t
	}
	createdAt := time.Unix(row.CreatedAt, 0).UTC()
	updatedAt := time.Unix(row.UpdatedAt, 0).UTC()

	return UserSettings{
		FSRSVersion:              int(row.FsrsVersion),
		FSRSWeights:              weights,
		WeightsOptimizedAt:       optAt,
		DesiredRetention:         row.DesiredRetention,
		MaxIntervalDays:          int(row.MaxIntervalDays),
		EnableFuzz:               row.EnableFuzz != 0,
		LearningStepMinutes:      int(row.LearningStepMinutes),
		DefaultLessonFacetBudget: int(row.DefaultLessonFacetBudget),
		PrereqThresholdDays:      row.PrereqThresholdDays,
		EnabledCardTypes:         cardTypes,
		BurySiblings:             row.BurySiblings != 0,
		ShowGradeTuning:          row.ShowGradeTuning != 0,
		FlipFourButtons:          row.FlipFourButtons != 0,
		RolloverHour:             int(row.RolloverHour),
		Timezone:                 row.Timezone,
		CreatedAt:                &createdAt,
		UpdatedAt:                &updatedAt,
		IsDefault:                false,
	}, nil
}

func (s *Service) newScheduler(settings UserSettings) (fsrs.Scheduler, error) {
	return s.schedFactory(fsrs.Config{
		Weights:             settings.FSRSWeights,
		DesiredRetention:    settings.DesiredRetention,
		MaxIntervalDays:     settings.MaxIntervalDays,
		EnableFuzz:          settings.EnableFuzz,
		LearningStepMinutes: settings.LearningStepMinutes,
	})
}

func resolveEffectiveCardTypes(settings UserSettings, override bool, enrollmentTypes []studycard.CardType) []studycard.CardType {
	if override && len(enrollmentTypes) > 0 {
		return slices.Clone(enrollmentTypes)
	}
	if len(settings.EnabledCardTypes) > 0 {
		return slices.Clone(settings.EnabledCardTypes)
	}
	return studycard.CloneDefaultCardTypes()
}

func normalizeAndValidateCardTypes(raw []studycard.CardType, field string) ([]studycard.CardType, []ValidationIssue) {
	if len(raw) == 0 {
		return nil, []ValidationIssue{{
			Field: field,
			Code:  "srs.card_types.empty",
		}}
	}
	seen := make(map[studycard.CardType]struct{}, len(raw))
	out := make([]studycard.CardType, 0, len(raw))
	var issues []ValidationIssue
	for i, ct := range raw {
		if !ct.Valid() {
			issues = append(issues, ValidationIssue{
				Field:  fmt.Sprintf("%s[%d]", field, i),
				Code:   "srs.card_type.invalid",
				Params: map[string]any{"value": string(ct)},
			})
			continue
		}
		if _, dup := seen[ct]; dup {
			continue
		}
		seen[ct] = struct{}{}
		out = append(out, ct)
	}
	if len(issues) == 0 && len(out) == 0 {
		issues = append(issues, ValidationIssue{
			Field: field,
			Code:  "srs.card_types.empty",
		})
	}
	return out, issues
}

func boolToInt64(b bool) int64 {
	if b {
		return 1
	}
	return 0
}
