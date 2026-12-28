package fsrs

import (
	"fmt"
	"math"
	"time"

	fsrslib "github.com/open-spaced-repetition/go-fsrs/v4"
)

const secondsPerDay = 86400.0

// Scheduler computes FSRS-6 scheduling transitions, deterministic previews,
// and retrievability values without I/O or implicit wall-clock reads.
type Scheduler interface {
	GraduateNew(now time.Time) (CardState, error)
	Next(card CardState, now time.Time, rating Rating) (ScheduleResult, error)
	Preview(card CardState, now time.Time) (PreviewSet, error)
	Retrievability(card CardState, now time.Time) float64
}

// Engine adapts github.com/open-spaced-repetition/go-fsrs/v4 behind Scheduler.
// It is safe for concurrent use across goroutines because go-fsrs/v4 clones
// Parameters per scheduling call.
type Engine struct {
	cfg           Config
	engine        *fsrslib.FSRS
	previewEngine *fsrslib.FSRS
}

var _ Scheduler = (*Engine)(nil)

// New validates cfg and constructs an Engine. Preview always runs against an
// identical non-fuzzed copy of the parameters so interval hints remain stable.
func New(cfg Config) (*Engine, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	params := buildParameters(cfg, cfg.EnableFuzz)
	if err := params.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidConfig, err)
	}
	previewParams := buildParameters(cfg, false)
	if err := previewParams.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidConfig, err)
	}

	storedCfg := cfg
	if cfg.FuzzSeed != nil {
		seed := *cfg.FuzzSeed
		storedCfg.FuzzSeed = &seed
	}

	return &Engine{
		cfg:           storedCfg,
		engine:        fsrslib.NewFSRS(params),
		previewEngine: fsrslib.NewFSRS(previewParams),
	}, nil
}

func buildParameters(cfg Config, enableFuzz bool) fsrslib.Parameters {
	var learningSteps []float64
	var relearningSteps []float64
	if cfg.LearningStepMinutes > 0 {
		learningSteps = []float64{float64(cfg.LearningStepMinutes)}
		relearningSteps = []float64{float64(cfg.LearningStepMinutes)}
	}
	return fsrslib.Parameters{
		RequestRetention: cfg.DesiredRetention,
		MaximumInterval:  float64(cfg.MaxIntervalDays),
		W:                fsrslib.Weights(cfg.Weights),
		EnableShortTerm:  true,
		EnableFuzz:       enableFuzz,
		LearningSteps:    learningSteps,
		RelearningSteps:  relearningSteps,
	}
}

func (e *Engine) stepCount() int {
	if e.cfg.LearningStepMinutes > 0 {
		return 1
	}
	return 0
}

// GraduateNew initializes a freshly passed Learn-Check card using FSRS-6's Good
// initialization parameters (S0, D0). go-fsrs/v4 sets Reps = 1 on that initial
// Good call; callers must not insert a synthetic srs_review_logs row for it.
//
// When LearningStepMinutes == 0, the card graduates directly to StateReview at
// go-fsrs/v4's first inter-day interval.
//
// When LearningStepMinutes > 0, go-fsrs/v4's 1-step LearningSteps logic treats
// Good on a New card as advancing past the single step directly to Review. To
// honor the configured intraday confirmation step while preserving valid Good
// (S0, D0), GraduateNew places the card in StateLearning with Step = 0 and
// DueAt = now + LearningStepMinutes; the subsequent Next(card, due, RatingGood)
// call maps Step = 0 to RemainingSteps = 1 and transitions cleanly to StateReview
// using FSRS-6 short-term parameters (w17..w19).
func (e *Engine) GraduateNew(now time.Time) (CardState, error) {
	if now.IsZero() {
		return CardState{}, fmt.Errorf("%w: now must be non-zero", ErrInvalidTime)
	}
	nowUTC := now.UTC()

	info, err := e.engine.Next(fsrslib.NewCard(nowUTC), nowUTC, fsrslib.Good)
	if err != nil {
		return CardState{}, fmt.Errorf("fsrs: graduate new card: %w", err)
	}

	if e.cfg.LearningStepMinutes == 0 {
		return fromFSCard(info.Card, nowUTC, 0, 0)
	}

	stepDuration := time.Duration(e.cfg.LearningStepMinutes) * time.Minute
	lastReview := nowUTC
	reps, err := uint64ToInt(info.Card.Reps, "reps")
	if err != nil {
		return CardState{}, err
	}
	lapses, err := uint64ToInt(info.Card.Lapses, "lapses")
	if err != nil {
		return CardState{}, err
	}
	return CardState{
		State:         StateLearning,
		Stability:     info.Card.Stability,
		Difficulty:    info.Card.Difficulty,
		ElapsedDays:   0,
		ScheduledDays: durationDays(stepDuration),
		Reps:          reps,
		Lapses:        lapses,
		Step:          0,
		DueAt:         nowUTC.Add(stepDuration),
		LastReviewAt:  &lastReview,
	}, nil
}

// Next applies rating to card at now (converted to UTC) and returns the updated
// state alongside its pre/post ReviewDelta. ElapsedDays and ScheduledDays are
// exact fractional float64 days derived from timestamps.
func (e *Engine) Next(card CardState, now time.Time, rating Rating) (ScheduleResult, error) {
	if now.IsZero() {
		return ScheduleResult{}, fmt.Errorf("%w: now must be non-zero", ErrInvalidTime)
	}
	if !rating.Valid() {
		return ScheduleResult{}, fmt.Errorf("%w: %q", ErrInvalidRating, rating)
	}
	nowUTC := now.UTC()
	if err := validateCardState(card, nowUTC); err != nil {
		return ScheduleResult{}, err
	}

	stepCount := e.stepCount()
	fsCard, err := toFSCard(card, stepCount)
	if err != nil {
		return ScheduleResult{}, err
	}
	fsRating, err := toFSRating(rating)
	if err != nil {
		return ScheduleResult{}, err
	}

	elapsedDays := elapsedDaysBetween(card, nowUTC)
	info, err := e.engine.Next(fsCard, nowUTC, fsRating)
	if err != nil {
		return ScheduleResult{}, fmt.Errorf("fsrs: schedule next state: %w", err)
	}

	post, err := fromFSCard(info.Card, nowUTC, elapsedDays, stepCount)
	if err != nil {
		return ScheduleResult{}, err
	}

	return ScheduleResult{
		Card: post,
		Delta: ReviewDelta{
			PreState:       card.State,
			PreStability:   card.Stability,
			PreDifficulty:  card.Difficulty,
			PreStep:        card.Step,
			PostState:      post.State,
			PostStability:  post.Stability,
			PostDifficulty: post.Difficulty,
			PostStep:       post.Step,
			ElapsedDays:    elapsedDays,
			ScheduledDays:  post.ScheduledDays,
			Rating:         rating,
		},
	}, nil
}

// Preview computes deterministic scheduling outcomes for all four ratings using
// a non-fuzzed copy of the engine configuration without mutating card.
func (e *Engine) Preview(card CardState, now time.Time) (PreviewSet, error) {
	if now.IsZero() {
		return PreviewSet{}, fmt.Errorf("%w: now must be non-zero", ErrInvalidTime)
	}
	nowUTC := now.UTC()
	if err := validateCardState(card, nowUTC); err != nil {
		return PreviewSet{}, err
	}

	fsCard, err := toFSCard(card, e.stepCount())
	if err != nil {
		return PreviewSet{}, err
	}

	recordLog, err := e.previewEngine.Repeat(fsCard, nowUTC)
	if err != nil {
		return PreviewSet{}, fmt.Errorf("fsrs: preview outcomes: %w", err)
	}

	again, err := toIntervalPreview(RatingAgain, recordLog[fsrslib.Again].Card, nowUTC)
	if err != nil {
		return PreviewSet{}, err
	}
	hard, err := toIntervalPreview(RatingHard, recordLog[fsrslib.Hard].Card, nowUTC)
	if err != nil {
		return PreviewSet{}, err
	}
	good, err := toIntervalPreview(RatingGood, recordLog[fsrslib.Good].Card, nowUTC)
	if err != nil {
		return PreviewSet{}, err
	}
	easy, err := toIntervalPreview(RatingEasy, recordLog[fsrslib.Easy].Card, nowUTC)
	if err != nil {
		return PreviewSet{}, err
	}

	return PreviewSet{
		Again: again,
		Hard:  hard,
		Good:  good,
		Easy:  easy,
	}, nil
}

// Retrievability returns the FSRS-6 recall probability for card at now in [0, 1].
// It calls go-fsrs/v4's ForgettingCurve with fractional elapsed days instead of
// FSRS.Retrievability, which floors elapsed hours to whole days via dateDiffRaw.
// Returns 0 for New, invalid, or unreviewed cards.
func (e *Engine) Retrievability(card CardState, now time.Time) float64 {
	if card.State == StateNew || !card.State.Valid() || card.LastReviewAt == nil || card.LastReviewAt.IsZero() || now.IsZero() {
		return 0
	}
	if math.IsNaN(card.Stability) || math.IsInf(card.Stability, 0) || card.Stability < fsrslib.SMin {
		return 0
	}
	elapsedDays := elapsedDaysBetween(card, now.UTC())
	return e.engine.ForgettingCurve(elapsedDays, card.Stability)
}

func validateCardState(card CardState, nowUTC time.Time) error {
	if !card.State.Valid() {
		return fmt.Errorf("%w: unknown state %q", ErrInvalidCard, card.State)
	}
	if card.Reps < 0 {
		return fmt.Errorf("%w: reps must be >= 0, got %d", ErrInvalidCard, card.Reps)
	}
	if card.Lapses < 0 {
		return fmt.Errorf("%w: lapses must be >= 0, got %d", ErrInvalidCard, card.Lapses)
	}
	if card.Step < 0 {
		return fmt.Errorf("%w: step must be >= 0, got %d", ErrInvalidCard, card.Step)
	}
	if card.State != StateNew {
		if math.IsNaN(card.Stability) || math.IsInf(card.Stability, 0) || card.Stability < fsrslib.SMin {
			return fmt.Errorf("%w: stability %g must be finite and >= %g", ErrInvalidCard, card.Stability, fsrslib.SMin)
		}
		if math.IsNaN(card.Difficulty) || math.IsInf(card.Difficulty, 0) || card.Difficulty < fsrslib.DMin {
			return fmt.Errorf("%w: difficulty %g must be finite and >= %g", ErrInvalidCard, card.Difficulty, fsrslib.DMin)
		}
	}
	if card.LastReviewAt != nil && !card.LastReviewAt.IsZero() && card.LastReviewAt.UTC().After(nowUTC) {
		return fmt.Errorf("%w: last review %s is after now %s", ErrInvalidCard, card.LastReviewAt.UTC(), nowUTC)
	}
	return nil
}

func toFSCard(card CardState, stepCount int) (fsrslib.Card, error) {
	fsState, err := toFSState(card.State)
	if err != nil {
		return fsrslib.Card{}, err
	}

	var lastReview time.Time
	if card.LastReviewAt != nil && !card.LastReviewAt.IsZero() {
		lastReview = card.LastReviewAt.UTC()
	}

	var scheduledDays uint64
	if card.ScheduledDays > 0 && !math.IsNaN(card.ScheduledDays) && !math.IsInf(card.ScheduledDays, 0) {
		scheduledDays = uint64(math.Floor(card.ScheduledDays))
	}

	remainingSteps := 0
	if (card.State == StateLearning || card.State == StateRelearning) && stepCount > 0 {
		remainingSteps = max(stepCount-card.Step, 1)
	}

	reps, err := intToUint64(card.Reps, "reps")
	if err != nil {
		return fsrslib.Card{}, err
	}
	lapses, err := intToUint64(card.Lapses, "lapses")
	if err != nil {
		return fsrslib.Card{}, err
	}

	return fsrslib.Card{
		Due:            card.DueAt.UTC(),
		Stability:      card.Stability,
		Difficulty:     card.Difficulty,
		ScheduledDays:  scheduledDays,
		Reps:           reps,
		Lapses:         lapses,
		State:          fsState,
		LastReview:     lastReview,
		RemainingSteps: remainingSteps,
	}, nil
}

func fromFSCard(fc fsrslib.Card, nowUTC time.Time, elapsedDays float64, stepCount int) (CardState, error) {
	state, err := fromFSState(fc.State)
	if err != nil {
		return CardState{}, err
	}
	reps, err := uint64ToInt(fc.Reps, "reps")
	if err != nil {
		return CardState{}, err
	}
	lapses, err := uint64ToInt(fc.Lapses, "lapses")
	if err != nil {
		return CardState{}, err
	}

	dueAt := fc.Due.UTC()
	scheduledDays := max(0, durationDays(dueAt.Sub(nowUTC)))

	step := 0
	if (state == StateLearning || state == StateRelearning) && stepCount > 0 {
		step = max(stepCount-fc.RemainingSteps, 0)
	}

	var lastReview *time.Time
	if !fc.LastReview.IsZero() {
		lr := fc.LastReview.UTC()
		lastReview = &lr
	}

	return CardState{
		State:         state,
		Stability:     fc.Stability,
		Difficulty:    fc.Difficulty,
		ElapsedDays:   elapsedDays,
		ScheduledDays: scheduledDays,
		Reps:          reps,
		Lapses:        lapses,
		Step:          step,
		DueAt:         dueAt,
		LastReviewAt:  lastReview,
	}, nil
}

func toIntervalPreview(rating Rating, fc fsrslib.Card, nowUTC time.Time) (IntervalPreview, error) {
	nextState, err := fromFSState(fc.State)
	if err != nil {
		return IntervalPreview{}, err
	}
	dueAt := fc.Due.UTC()
	intervalSeconds := max(int64(0), int64(math.Round(dueAt.Sub(nowUTC).Seconds())))
	return IntervalPreview{
		Rating:          rating,
		NextState:       nextState,
		DueAt:           dueAt,
		IntervalSeconds: intervalSeconds,
	}, nil
}

func toFSState(s State) (fsrslib.State, error) {
	switch s {
	case StateNew:
		return fsrslib.New, nil
	case StateLearning:
		return fsrslib.Learning, nil
	case StateReview:
		return fsrslib.Review, nil
	case StateRelearning:
		return fsrslib.Relearning, nil
	default:
		return 0, fmt.Errorf("%w: unknown state %q", ErrInvalidCard, s)
	}
}

func fromFSState(s fsrslib.State) (State, error) {
	switch s {
	case fsrslib.New:
		return StateNew, nil
	case fsrslib.Learning:
		return StateLearning, nil
	case fsrslib.Review:
		return StateReview, nil
	case fsrslib.Relearning:
		return StateRelearning, nil
	default:
		return "", fmt.Errorf("%w: unknown go-fsrs state %d", ErrInvalidCard, s)
	}
}

func toFSRating(r Rating) (fsrslib.Rating, error) {
	switch r {
	case RatingAgain:
		return fsrslib.Again, nil
	case RatingHard:
		return fsrslib.Hard, nil
	case RatingGood:
		return fsrslib.Good, nil
	case RatingEasy:
		return fsrslib.Easy, nil
	default:
		return 0, fmt.Errorf("%w: %q", ErrInvalidRating, r)
	}
}

func elapsedDaysBetween(card CardState, nowUTC time.Time) float64 {
	if card.State == StateNew || card.LastReviewAt == nil || card.LastReviewAt.IsZero() {
		return 0
	}
	return max(0, durationDays(nowUTC.Sub(card.LastReviewAt.UTC())))
}

func durationDays(d time.Duration) float64 {
	return d.Seconds() / secondsPerDay
}

func intToUint64(v int, field string) (uint64, error) {
	if v < 0 {
		return 0, fmt.Errorf("%w: %s must be >= 0, got %d", ErrInvalidCard, field, v)
	}
	return uint64(v), nil
}

func uint64ToInt(v uint64, field string) (int, error) {
	if v > math.MaxInt {
		return 0, fmt.Errorf("%w: %s overflows int: %d", ErrInvalidCard, field, v)
	}
	return int(v), nil
}
