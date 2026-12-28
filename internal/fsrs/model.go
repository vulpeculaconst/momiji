package fsrs

import (
	"errors"
	"fmt"
	"math"
	"time"

	fsrslib "github.com/open-spaced-repetition/go-fsrs/v4"
)

const (
	// WeightsLen is the number of FSRS-6 model parameters.
	WeightsLen = 21

	DefaultDesiredRetention    = 0.90
	MinDesiredRetention        = 0.70
	MaxDesiredRetention        = 0.97
	DefaultMaxIntervalDays     = 36500
	MinIntervalDays            = 1
	MaxIntervalDays            = 36500
	DefaultLearningStepMinutes = 15
	MinLearningStepMinutes     = 0
	MaxLearningStepMinutes     = 30
)

var (
	ErrInvalidWeights = errors.New("fsrs: invalid weights")
	ErrInvalidConfig  = errors.New("fsrs: invalid config")
	ErrInvalidCard    = errors.New("fsrs: invalid card state")
	ErrInvalidRating  = errors.New("fsrs: invalid rating")
	ErrInvalidTime    = errors.New("fsrs: invalid timestamp")
)

// State represents a card's scheduling stage in the FSRS-6 state machine.
type State string

const (
	StateNew        State = "new"
	StateLearning   State = "learning"
	StateReview     State = "review"
	StateRelearning State = "relearning"
)

// Valid reports whether s is a recognized FSRS card state.
func (s State) Valid() bool {
	switch s {
	case StateNew, StateLearning, StateReview, StateRelearning:
		return true
	default:
		return false
	}
}

// Rating represents the learner's recall grade for a review.
type Rating string

const (
	RatingAgain Rating = "again"
	RatingHard  Rating = "hard"
	RatingGood  Rating = "good"
	RatingEasy  Rating = "easy"
)

// Valid reports whether r is a recognized review rating.
func (r Rating) Valid() bool {
	switch r {
	case RatingAgain, RatingHard, RatingGood, RatingEasy:
		return true
	default:
		return false
	}
}

// Weights holds the 21 FSRS-6 parameter values (w0..w20).
type Weights [WeightsLen]float64

// weightBounds mirrors the FSRS-6 parameter clipping bounds enforced by
// go-fsrs/v4 (parameters.go:clipParameters). Rejecting out-of-range values
// up front prevents NewFSRS from silently clipping weights or resetting the
// entire configuration to DefaultParam().
//
// Note: go-fsrs/v4 additionally clamps w19 >= 0.01 when EnableShortTerm is
// true; [0.0, 0.8] is kept here so migrated FSRS-5 vectors (w19 = 0.0) pass
// ValidateWeights.
var weightBounds = [WeightsLen][2]float64{
	{0.001, 100.0}, // w0: initial stability (Again)
	{0.001, 100.0}, // w1: initial stability (Hard)
	{0.001, 100.0}, // w2: initial stability (Good)
	{0.001, 100.0}, // w3: initial stability (Easy)
	{1.0, 10.0},    // w4: initial difficulty anchor
	{0.001, 4.0},   // w5: initial difficulty growth factor
	{0.001, 4.0},   // w6: difficulty update delta
	{0.001, 0.75},  // w7: difficulty mean reversion weight
	{0.0, 4.5},     // w8: recall stability exponential scale
	{0.0, 0.8},     // w9: recall stability decay exponent
	{0.001, 3.5},   // w10: recall stability retrievability factor
	{0.001, 5.0},   // w11: forget stability scale
	{0.001, 0.25},  // w12: forget stability difficulty exponent
	{0.001, 0.9},   // w13: forget stability stability exponent
	{0.0, 4.0},     // w14: forget stability retrievability factor
	{0.0, 1.0},     // w15: hard penalty
	{1.0, 6.0},     // w16: easy bonus
	{0.0, 2.0},     // w17: short-term stability scale
	{0.0, 2.0},     // w18: short-term stability offset
	{0.0, 0.8},     // w19: short-term stability decay
	{0.1, 0.8},     // w20: forgetting curve decay
}

// DefaultWeights returns a fresh value copy of go-fsrs/v4's default FSRS-6 weights.
func DefaultWeights() Weights {
	return Weights(fsrslib.DefaultWeights())
}

// ValidateWeights rejects non-finite (NaN, Inf) values and weights outside
// go-fsrs/v4's FSRS-6 bounds (see weightBounds).
func ValidateWeights(w Weights) error {
	for i, val := range w {
		if math.IsNaN(val) || math.IsInf(val, 0) {
			return fmt.Errorf("%w: w[%d] must be finite", ErrInvalidWeights, i)
		}
		lo, hi := weightBounds[i][0], weightBounds[i][1]
		if val < lo || val > hi {
			return fmt.Errorf("%w: w[%d]=%g outside [%g, %g]", ErrInvalidWeights, i, val, lo, hi)
		}
	}
	return nil
}

// Config configures an FSRS-6 Engine.
type Config struct {
	Weights             Weights
	DesiredRetention    float64
	MaxIntervalDays     int
	EnableFuzz          bool
	LearningStepMinutes int
	// FuzzSeed is reserved for deterministic fuzz seeding. go-fsrs/v4 v4.1.0
	// derives its internal Alea seed from (now.UnixMilli(), reps, difficulty*stability)
	// and does not expose an API to override it, so FuzzSeed is currently ignored.
	// Set EnableFuzz to false for fuzz-free deterministic scheduling.
	FuzzSeed *int64
}

// DefaultConfig returns Momiji's default FSRS-6 configuration.
func DefaultConfig() Config {
	return Config{
		Weights:             DefaultWeights(),
		DesiredRetention:    DefaultDesiredRetention,
		MaxIntervalDays:     DefaultMaxIntervalDays,
		EnableFuzz:          true,
		LearningStepMinutes: DefaultLearningStepMinutes,
	}
}

// Validate verifies all configuration fields lie within supported bounds.
func (c Config) Validate() error {
	if err := ValidateWeights(c.Weights); err != nil {
		return err
	}
	if math.IsNaN(c.DesiredRetention) || math.IsInf(c.DesiredRetention, 0) ||
		c.DesiredRetention < MinDesiredRetention || c.DesiredRetention > MaxDesiredRetention {
		return fmt.Errorf(
			"%w: desired retention %g outside [%g, %g]",
			ErrInvalidConfig, c.DesiredRetention, MinDesiredRetention, MaxDesiredRetention,
		)
	}
	if c.MaxIntervalDays < MinIntervalDays || c.MaxIntervalDays > MaxIntervalDays {
		return fmt.Errorf(
			"%w: max interval days %d outside [%d, %d]",
			ErrInvalidConfig, c.MaxIntervalDays, MinIntervalDays, MaxIntervalDays,
		)
	}
	if c.LearningStepMinutes < MinLearningStepMinutes || c.LearningStepMinutes > MaxLearningStepMinutes {
		return fmt.Errorf(
			"%w: learning step minutes %d outside [%d, %d]",
			ErrInvalidConfig, c.LearningStepMinutes, MinLearningStepMinutes, MaxLearningStepMinutes,
		)
	}
	return nil
}

// CardState holds a card's scheduling snapshot independent of persistence or HTTP layers.
// ElapsedDays and ScheduledDays preserve fractional days (e.g., 15m = 15.0/1440.0).
type CardState struct {
	State         State
	Stability     float64
	Difficulty    float64
	ElapsedDays   float64
	ScheduledDays float64
	Reps          int
	Lapses        int
	Step          int
	DueAt         time.Time
	LastReviewAt  *time.Time
}

// ReviewDelta captures the pre- and post-review transition values for audit/history logging.
type ReviewDelta struct {
	PreState       State
	PreStability   float64
	PreDifficulty  float64
	PreStep        int
	PostState      State
	PostStability  float64
	PostDifficulty float64
	PostStep       int
	ElapsedDays    float64
	ScheduledDays  float64
	Rating         Rating
}

// ScheduleResult pairs the updated CardState with its ReviewDelta.
type ScheduleResult struct {
	Card  CardState
	Delta ReviewDelta
}

// IntervalPreview describes the deterministic scheduling outcome for a single rating.
type IntervalPreview struct {
	Rating          Rating
	NextState       State
	DueAt           time.Time
	IntervalSeconds int64
}

// PreviewSet holds deterministic previews for all four ratings.
type PreviewSet struct {
	Again IntervalPreview
	Hard  IntervalPreview
	Good  IntervalPreview
	Easy  IntervalPreview
}

// ByRating returns the preview entry matching r, or the zero value if r is invalid.
func (p PreviewSet) ByRating(r Rating) IntervalPreview {
	switch r {
	case RatingAgain:
		return p.Again
	case RatingHard:
		return p.Hard
	case RatingGood:
		return p.Good
	case RatingEasy:
		return p.Easy
	default:
		return IntervalPreview{}
	}
}

// Slice returns the four previews in rating order: Again, Hard, Good, Easy.
func (p PreviewSet) Slice() []IntervalPreview {
	return []IntervalPreview{p.Again, p.Hard, p.Good, p.Easy}
}
