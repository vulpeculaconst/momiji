package fsrs_test

import (
	"errors"
	"math"
	"testing"
	"time"

	"github.com/vulpeculaconst/momiji/internal/fsrs"
)

var baseTime = time.Date(2026, 3, 15, 10, 0, 0, 0, time.UTC)

func mustEngine(t *testing.T, cfg fsrs.Config) *fsrs.Engine {
	t.Helper()
	eng, err := fsrs.New(cfg)
	if err != nil {
		t.Fatalf("fsrs.New() error = %v", err)
	}
	return eng
}

func TestDefaultWeightsReturnsIndependentCopy(t *testing.T) {
	w1 := fsrs.DefaultWeights()
	if len(w1) != 21 {
		t.Fatalf("len(DefaultWeights()) = %d, want 21", len(w1))
	}
	orig := w1[0]
	w1[0] = 99.0

	w2 := fsrs.DefaultWeights()
	if w2[0] != orig {
		t.Fatalf("DefaultWeights()[0] mutated: got %v, want %v", w2[0], orig)
	}
	if err := fsrs.ValidateWeights(w2); err != nil {
		t.Fatalf("ValidateWeights(DefaultWeights()) error = %v", err)
	}
}

func TestValidateWeights(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*fsrs.Weights)
		wantOK bool
	}{
		{name: "defaults valid", mutate: func(*fsrs.Weights) {}, wantOK: true},
		{name: "v5 migrated w19 zero allowed", mutate: func(w *fsrs.Weights) { w[19] = 0.0 }, wantOK: true},
		{name: "NaN rejected", mutate: func(w *fsrs.Weights) { w[0] = math.NaN() }},
		{name: "positive Inf rejected", mutate: func(w *fsrs.Weights) { w[3] = math.Inf(1) }},
		{name: "negative Inf rejected", mutate: func(w *fsrs.Weights) { w[20] = math.Inf(-1) }},
		{name: "negative initial stability rejected", mutate: func(w *fsrs.Weights) { w[0] = -0.1 }},
		{name: "initial stability above ceiling rejected", mutate: func(w *fsrs.Weights) { w[2] = 100.1 }},
		{name: "difficulty anchor below 1 rejected", mutate: func(w *fsrs.Weights) { w[4] = 0.99 }},
		{name: "hard penalty above 1 rejected", mutate: func(w *fsrs.Weights) { w[15] = 1.01 }},
		{name: "easy bonus below 1 rejected", mutate: func(w *fsrs.Weights) { w[16] = 0.99 }},
		{name: "decay below 0.1 rejected", mutate: func(w *fsrs.Weights) { w[20] = 0.05 }},
		{name: "decay above 0.8 rejected", mutate: func(w *fsrs.Weights) { w[20] = 0.85 }},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := fsrs.DefaultWeights()
			tc.mutate(&w)
			err := fsrs.ValidateWeights(w)
			if tc.wantOK && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !tc.wantOK {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if !errors.Is(err, fsrs.ErrInvalidWeights) {
					t.Fatalf("error = %v, want errors.Is(ErrInvalidWeights)", err)
				}
			}
		})
	}
}

func TestConfigValidate(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(*fsrs.Config)
		wantErr error
	}{
		{name: "default config valid", mutate: func(*fsrs.Config) {}},
		{name: "learning step 0 valid", mutate: func(c *fsrs.Config) { c.LearningStepMinutes = 0 }},
		{name: "learning step 30 valid", mutate: func(c *fsrs.Config) { c.LearningStepMinutes = 30 }},
		{name: "retention too low", mutate: func(c *fsrs.Config) { c.DesiredRetention = 0.69 }, wantErr: fsrs.ErrInvalidConfig},
		{name: "retention too high", mutate: func(c *fsrs.Config) { c.DesiredRetention = 0.98 }, wantErr: fsrs.ErrInvalidConfig},
		{name: "retention NaN", mutate: func(c *fsrs.Config) { c.DesiredRetention = math.NaN() }, wantErr: fsrs.ErrInvalidConfig},
		{name: "max interval zero", mutate: func(c *fsrs.Config) { c.MaxIntervalDays = 0 }, wantErr: fsrs.ErrInvalidConfig},
		{name: "max interval too high", mutate: func(c *fsrs.Config) { c.MaxIntervalDays = 36501 }, wantErr: fsrs.ErrInvalidConfig},
		{name: "learning step negative", mutate: func(c *fsrs.Config) { c.LearningStepMinutes = -1 }, wantErr: fsrs.ErrInvalidConfig},
		{name: "learning step over 30", mutate: func(c *fsrs.Config) { c.LearningStepMinutes = 31 }, wantErr: fsrs.ErrInvalidConfig},
		{name: "invalid weights", mutate: func(c *fsrs.Config) { c.Weights[20] = 0 }, wantErr: fsrs.ErrInvalidWeights},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cfg := fsrs.DefaultConfig()
			tc.mutate(&cfg)
			err := cfg.Validate()
			if tc.wantErr == nil {
				if err != nil {
					t.Fatalf("Validate() error = %v", err)
				}
				return
			}
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Validate() error = %v, want errors.Is(%v)", err, tc.wantErr)
			}
			if _, newErr := fsrs.New(cfg); !errors.Is(newErr, tc.wantErr) {
				t.Fatalf("New() error = %v, want errors.Is(%v)", newErr, tc.wantErr)
			}
		})
	}
}

func TestGraduateNewWithLearningStep(t *testing.T) {
	cfg := fsrs.DefaultConfig()
	cfg.EnableFuzz = false
	cfg.LearningStepMinutes = 15
	eng := mustEngine(t, cfg)

	loc := time.FixedZone("UTC+9", 9*3600)
	card, err := eng.GraduateNew(baseTime.In(loc))
	if err != nil {
		t.Fatalf("GraduateNew() error = %v", err)
	}

	if card.State != fsrs.StateLearning {
		t.Fatalf("State = %q, want %q", card.State, fsrs.StateLearning)
	}
	if card.Step != 0 {
		t.Fatalf("Step = %d, want 0", card.Step)
	}
	wantDue := baseTime.Add(15 * time.Minute)
	if !card.DueAt.Equal(wantDue) || card.DueAt.Location() != time.UTC {
		t.Fatalf("DueAt = %v (%s), want %v (UTC)", card.DueAt, card.DueAt.Location(), wantDue)
	}
	if card.LastReviewAt == nil || !card.LastReviewAt.Equal(baseTime) || card.LastReviewAt.Location() != time.UTC {
		t.Fatalf("LastReviewAt = %v, want %v (UTC)", card.LastReviewAt, baseTime)
	}
	if card.Stability <= 0 {
		t.Fatalf("Stability = %v, want > 0", card.Stability)
	}
	if card.Difficulty < 1.0 || card.Difficulty > 10.0 {
		t.Fatalf("Difficulty = %v, want in [1, 10]", card.Difficulty)
	}
	wantSchedDays := 15.0 / 1440.0
	if math.Abs(card.ScheduledDays-wantSchedDays) > 1e-12 {
		t.Fatalf("ScheduledDays = %.15f, want %.15f", card.ScheduledDays, wantSchedDays)
	}
	if card.ElapsedDays != 0 {
		t.Fatalf("ElapsedDays = %v, want 0", card.ElapsedDays)
	}
	if card.Reps != 1 {
		t.Fatalf("Reps = %d, want 1", card.Reps)
	}
	if card.Lapses != 0 {
		t.Fatalf("Lapses = %d, want 0", card.Lapses)
	}

	// Follow-up ratings on the 15m learning card.
	t.Run("Again stays learning at 15m", func(t *testing.T) {
		res, err := eng.Next(card, card.DueAt, fsrs.RatingAgain)
		if err != nil {
			t.Fatalf("Next(Again) error = %v", err)
		}
		if res.Card.State != fsrs.StateLearning {
			t.Fatalf("State = %q, want %q", res.Card.State, fsrs.StateLearning)
		}
		if res.Card.Step != 0 {
			t.Fatalf("Step = %d, want 0", res.Card.Step)
		}
		if got := res.Card.DueAt.Sub(card.DueAt); got != 15*time.Minute {
			t.Fatalf("interval = %v, want 15m", got)
		}
		if math.Abs(res.Delta.ElapsedDays-wantSchedDays) > 1e-12 {
			t.Fatalf("Delta.ElapsedDays = %.15f, want %.15f", res.Delta.ElapsedDays, wantSchedDays)
		}
		if math.Abs(res.Delta.ScheduledDays-wantSchedDays) > 1e-12 {
			t.Fatalf("Delta.ScheduledDays = %.15f, want %.15f", res.Delta.ScheduledDays, wantSchedDays)
		}
	})

	t.Run("Hard stays learning at 23m", func(t *testing.T) {
		res, err := eng.Next(card, card.DueAt, fsrs.RatingHard)
		if err != nil {
			t.Fatalf("Next(Hard) error = %v", err)
		}
		if res.Card.State != fsrs.StateLearning {
			t.Fatalf("State = %q, want %q", res.Card.State, fsrs.StateLearning)
		}
		if got := res.Card.DueAt.Sub(card.DueAt); got != 23*time.Minute {
			t.Fatalf("interval = %v, want 23m (round(15*1.5))", got)
		}
	})

	t.Run("Good graduates to review", func(t *testing.T) {
		res, err := eng.Next(card, card.DueAt, fsrs.RatingGood)
		if err != nil {
			t.Fatalf("Next(Good) error = %v", err)
		}
		if res.Card.State != fsrs.StateReview {
			t.Fatalf("State = %q, want %q", res.Card.State, fsrs.StateReview)
		}
		if res.Card.Step != 0 {
			t.Fatalf("Step = %d, want 0", res.Card.Step)
		}
		if res.Card.ScheduledDays < 1.0 {
			t.Fatalf("ScheduledDays = %v, want >= 1", res.Card.ScheduledDays)
		}
		if math.Abs(res.Delta.ElapsedDays-wantSchedDays) > 1e-12 {
			t.Fatalf("Delta.ElapsedDays = %.15f, want %.15f", res.Delta.ElapsedDays, wantSchedDays)
		}
		if res.Delta.PreState != fsrs.StateLearning || res.Delta.PostState != fsrs.StateReview {
			t.Fatalf("Delta state transition = %q -> %q, want learning -> review", res.Delta.PreState, res.Delta.PostState)
		}
	})

	t.Run("Easy graduates to review", func(t *testing.T) {
		res, err := eng.Next(card, card.DueAt, fsrs.RatingEasy)
		if err != nil {
			t.Fatalf("Next(Easy) error = %v", err)
		}
		if res.Card.State != fsrs.StateReview {
			t.Fatalf("State = %q, want %q", res.Card.State, fsrs.StateReview)
		}
		if res.Card.ScheduledDays < 1.0 {
			t.Fatalf("ScheduledDays = %v, want >= 1", res.Card.ScheduledDays)
		}
	})
}

func TestGraduateNewDirectToReview(t *testing.T) {
	cfg := fsrs.DefaultConfig()
	cfg.EnableFuzz = false
	cfg.LearningStepMinutes = 0
	eng := mustEngine(t, cfg)

	card, err := eng.GraduateNew(baseTime)
	if err != nil {
		t.Fatalf("GraduateNew() error = %v", err)
	}
	if card.State != fsrs.StateReview {
		t.Fatalf("State = %q, want %q", card.State, fsrs.StateReview)
	}
	if card.Stability <= 0 {
		t.Fatalf("Stability = %v, want > 0", card.Stability)
	}
	if card.Difficulty < 1.0 || card.Difficulty > 10.0 {
		t.Fatalf("Difficulty = %v, want in [1, 10]", card.Difficulty)
	}
	if card.ScheduledDays < 1.0 || !card.DueAt.After(baseTime.Add(23*time.Hour)) {
		t.Fatalf("DueAt=%v ScheduledDays=%v, want inter-day review interval", card.DueAt, card.ScheduledDays)
	}
	if card.LastReviewAt == nil || !card.LastReviewAt.Equal(baseTime) {
		t.Fatalf("LastReviewAt = %v, want %v", card.LastReviewAt, baseTime)
	}
	if card.Reps != 1 {
		t.Fatalf("Reps = %d, want 1", card.Reps)
	}

	for _, rating := range []fsrs.Rating{fsrs.RatingAgain, fsrs.RatingHard, fsrs.RatingGood, fsrs.RatingEasy} {
		res, err := eng.Next(card, card.DueAt, rating)
		if err != nil {
			t.Fatalf("Next(%q) error = %v", rating, err)
		}
		if res.Card.State != fsrs.StateReview {
			t.Fatalf("Next(%q) State = %q, want %q (no relearning step when LearningStepMinutes=0)", rating, res.Card.State, fsrs.StateReview)
		}
		if rating == fsrs.RatingAgain && res.Card.Lapses != 1 {
			t.Fatalf("Next(Again) Lapses = %d, want 1", res.Card.Lapses)
		}
	}
}

func TestFullLifecycle(t *testing.T) {
	cfg := fsrs.DefaultConfig()
	cfg.EnableFuzz = false
	cfg.LearningStepMinutes = 15
	eng := mustEngine(t, cfg)

	// Learning
	card, err := eng.GraduateNew(baseTime)
	if err != nil {
		t.Fatalf("GraduateNew() error = %v", err)
	}
	if card.State != fsrs.StateLearning {
		t.Fatalf("step 1 State = %q, want learning", card.State)
	}

	// Learning -> Good -> Review
	r1, err := eng.Next(card, card.DueAt, fsrs.RatingGood)
	if err != nil {
		t.Fatalf("Learning->Good error = %v", err)
	}
	if r1.Card.State != fsrs.StateReview {
		t.Fatalf("step 2 State = %q, want review", r1.Card.State)
	}
	if r1.Card.Lapses != 0 {
		t.Fatalf("step 2 Lapses = %d, want 0", r1.Card.Lapses)
	}

	// Review -> Again -> Relearning
	r2, err := eng.Next(r1.Card, r1.Card.DueAt, fsrs.RatingAgain)
	if err != nil {
		t.Fatalf("Review->Again error = %v", err)
	}
	if r2.Card.State != fsrs.StateRelearning {
		t.Fatalf("step 3 State = %q, want relearning", r2.Card.State)
	}
	if r2.Card.Lapses != 1 {
		t.Fatalf("step 3 Lapses = %d, want 1", r2.Card.Lapses)
	}
	if got := r2.Card.DueAt.Sub(r1.Card.DueAt); got != 15*time.Minute {
		t.Fatalf("step 3 relearning interval = %v, want 15m", got)
	}
	if r2.Card.Step != 0 {
		t.Fatalf("step 3 Step = %d, want 0", r2.Card.Step)
	}

	// Relearning -> Good -> Review
	r3, err := eng.Next(r2.Card, r2.Card.DueAt, fsrs.RatingGood)
	if err != nil {
		t.Fatalf("Relearning->Good error = %v", err)
	}
	if r3.Card.State != fsrs.StateReview {
		t.Fatalf("step 4 State = %q, want review", r3.Card.State)
	}
	if r3.Card.Lapses != 1 {
		t.Fatalf("step 4 Lapses = %d, want 1", r3.Card.Lapses)
	}
	if r3.Card.ScheduledDays < 1.0 {
		t.Fatalf("step 4 ScheduledDays = %v, want >= 1", r3.Card.ScheduledDays)
	}
	if r3.Card.Reps != 4 {
		t.Fatalf("step 4 Reps = %d, want 4", r3.Card.Reps)
	}
}

func TestReviewOrderingInvariant(t *testing.T) {
	cfg := fsrs.DefaultConfig()
	cfg.EnableFuzz = false
	cfg.LearningStepMinutes = 0
	eng := mustEngine(t, cfg)

	reviewCard, err := eng.GraduateNew(baseTime)
	if err != nil {
		t.Fatalf("GraduateNew() error = %v", err)
	}
	reviewCard.Stability = 10.0
	reviewCard.Difficulty = 5.0
	reviewAt := baseTime.Add(10 * 24 * time.Hour)

	hard, err := eng.Next(reviewCard, reviewAt, fsrs.RatingHard)
	if err != nil {
		t.Fatalf("Next(Hard) error = %v", err)
	}
	good, err := eng.Next(reviewCard, reviewAt, fsrs.RatingGood)
	if err != nil {
		t.Fatalf("Next(Good) error = %v", err)
	}
	easy, err := eng.Next(reviewCard, reviewAt, fsrs.RatingEasy)
	if err != nil {
		t.Fatalf("Next(Easy) error = %v", err)
	}

	if !(hard.Card.ScheduledDays <= good.Card.ScheduledDays && good.Card.ScheduledDays <= easy.Card.ScheduledDays) {
		t.Fatalf("interval ordering violated: Hard=%v Good=%v Easy=%v",
			hard.Card.ScheduledDays, good.Card.ScheduledDays, easy.Card.ScheduledDays)
	}
}

func TestDesiredRetentionMonotonicity(t *testing.T) {
	lowCfg := fsrs.DefaultConfig()
	lowCfg.EnableFuzz = false
	lowCfg.DesiredRetention = 0.80

	highCfg := fsrs.DefaultConfig()
	highCfg.EnableFuzz = false
	highCfg.DesiredRetention = 0.95

	lowEng := mustEngine(t, lowCfg)
	highEng := mustEngine(t, highCfg)

	last := baseTime
	card := fsrs.CardState{
		State:        fsrs.StateReview,
		Stability:    30.0,
		Difficulty:   5.0,
		Reps:         5,
		DueAt:        baseTime.Add(30 * 24 * time.Hour),
		LastReviewAt: &last,
	}
	now := baseTime.Add(30 * 24 * time.Hour)

	lowRes, err := lowEng.Next(card, now, fsrs.RatingGood)
	if err != nil {
		t.Fatalf("lowEng.Next() error = %v", err)
	}
	highRes, err := highEng.Next(card, now, fsrs.RatingGood)
	if err != nil {
		t.Fatalf("highEng.Next() error = %v", err)
	}
	if highRes.Card.ScheduledDays >= lowRes.Card.ScheduledDays {
		t.Fatalf("expected shorter interval for higher retention: r=0.95 -> %v, r=0.80 -> %v",
			highRes.Card.ScheduledDays, lowRes.Card.ScheduledDays)
	}
}

func TestMaxIntervalCap(t *testing.T) {
	cfg := fsrs.DefaultConfig()
	cfg.EnableFuzz = false
	cfg.MaxIntervalDays = 10
	eng := mustEngine(t, cfg)

	last := baseTime
	card := fsrs.CardState{
		State:        fsrs.StateReview,
		Stability:    200.0,
		Difficulty:   3.0,
		Reps:         10,
		DueAt:        baseTime.Add(200 * 24 * time.Hour),
		LastReviewAt: &last,
	}
	now := baseTime.Add(200 * 24 * time.Hour)

	for _, rating := range []fsrs.Rating{fsrs.RatingHard, fsrs.RatingGood, fsrs.RatingEasy} {
		res, err := eng.Next(card, now, rating)
		if err != nil {
			t.Fatalf("Next(%q) error = %v", rating, err)
		}
		if res.Card.ScheduledDays > 10.0 {
			t.Fatalf("Next(%q) ScheduledDays = %v, want <= 10", rating, res.Card.ScheduledDays)
		}
	}
}

func TestDeterminismWhenFuzzDisabled(t *testing.T) {
	cfg := fsrs.DefaultConfig()
	cfg.EnableFuzz = false
	eng := mustEngine(t, cfg)

	last := baseTime
	card := fsrs.CardState{
		State:        fsrs.StateReview,
		Stability:    25.0,
		Difficulty:   4.5,
		Reps:         4,
		DueAt:        baseTime.Add(25 * 24 * time.Hour),
		LastReviewAt: &last,
	}
	now := baseTime.Add(25 * 24 * time.Hour)

	first, err := eng.Next(card, now, fsrs.RatingGood)
	if err != nil {
		t.Fatalf("first Next() error = %v", err)
	}
	for range 20 {
		again, err := eng.Next(card, now, fsrs.RatingGood)
		if err != nil {
			t.Fatalf("repeat Next() error = %v", err)
		}
		if !again.Card.DueAt.Equal(first.Card.DueAt) || again.Card.Stability != first.Card.Stability || again.Card.Difficulty != first.Card.Difficulty {
			t.Fatalf("non-deterministic result: got %+v, want %+v", again.Card, first.Card)
		}
	}
}

func TestPreviewParityAndNonMutation(t *testing.T) {
	cfg := fsrs.DefaultConfig()
	cfg.EnableFuzz = false
	eng := mustEngine(t, cfg)

	last := baseTime
	card := fsrs.CardState{
		State:        fsrs.StateReview,
		Stability:    12.0,
		Difficulty:   5.0,
		Reps:         3,
		Lapses:       0,
		DueAt:        baseTime.Add(12 * 24 * time.Hour),
		LastReviewAt: &last,
	}
	snapshot := card
	now := baseTime.Add(12 * 24 * time.Hour)

	previews, err := eng.Preview(card, now)
	if err != nil {
		t.Fatalf("Preview() error = %v", err)
	}

	if card.State != snapshot.State || card.Stability != snapshot.Stability || card.Difficulty != snapshot.Difficulty ||
		card.Reps != snapshot.Reps || card.Lapses != snapshot.Lapses || !card.DueAt.Equal(snapshot.DueAt) ||
		!card.LastReviewAt.Equal(*snapshot.LastReviewAt) {
		t.Fatalf("Preview() mutated caller card: got %+v, want %+v", card, snapshot)
	}

	all := previews.Slice()
	if len(all) != 4 {
		t.Fatalf("len(PreviewSet.Slice()) = %d, want 4", len(all))
	}
	for _, p := range all {
		if byRating := previews.ByRating(p.Rating); byRating != p {
			t.Fatalf("ByRating(%q) = %+v, want %+v", p.Rating, byRating, p)
		}
		res, err := eng.Next(card, now, p.Rating)
		if err != nil {
			t.Fatalf("Next(%q) error = %v", p.Rating, err)
		}
		if p.NextState != res.Card.State {
			t.Fatalf("Preview(%q) NextState = %q, Next State = %q", p.Rating, p.NextState, res.Card.State)
		}
		if !p.DueAt.Equal(res.Card.DueAt) {
			t.Fatalf("Preview(%q) DueAt = %v, Next DueAt = %v", p.Rating, p.DueAt, res.Card.DueAt)
		}
		wantSecs := int64(math.Round(res.Card.DueAt.Sub(now).Seconds()))
		if p.IntervalSeconds != wantSecs {
			t.Fatalf("Preview(%q) IntervalSeconds = %d, want %d", p.Rating, p.IntervalSeconds, wantSecs)
		}
	}
}

func TestPreviewUsesNonFuzzedEngine(t *testing.T) {
	fuzzedCfg := fsrs.DefaultConfig()
	fuzzedCfg.EnableFuzz = true
	cleanCfg := fuzzedCfg
	cleanCfg.EnableFuzz = false

	fuzzedEng := mustEngine(t, fuzzedCfg)
	cleanEng := mustEngine(t, cleanCfg)

	last := baseTime
	card := fsrs.CardState{
		State:        fsrs.StateReview,
		Stability:    30.0,
		Difficulty:   4.0,
		Reps:         5,
		DueAt:        baseTime.Add(30 * 24 * time.Hour),
		LastReviewAt: &last,
	}
	now := baseTime.Add(30 * 24 * time.Hour)

	pFuzzed, err := fuzzedEng.Preview(card, now)
	if err != nil {
		t.Fatalf("fuzzedEng.Preview() error = %v", err)
	}
	pClean, err := cleanEng.Preview(card, now)
	if err != nil {
		t.Fatalf("cleanEng.Preview() error = %v", err)
	}
	if pFuzzed != pClean {
		t.Fatalf("Preview with EnableFuzz=true diverged from non-fuzzed preview: got %+v, want %+v", pFuzzed, pClean)
	}
}

func TestRetrievability(t *testing.T) {
	eng := mustEngine(t, fsrs.DefaultConfig())

	if got := eng.Retrievability(fsrs.CardState{State: fsrs.StateNew}, baseTime); got != 0 {
		t.Fatalf("Retrievability(New) = %v, want 0", got)
	}

	last := baseTime
	card := fsrs.CardState{
		State:        fsrs.StateReview,
		Stability:    10.0,
		Difficulty:   5.0,
		LastReviewAt: &last,
	}

	atZero := eng.Retrievability(card, baseTime)
	if math.Abs(atZero-1.0) > 1e-12 {
		t.Fatalf("Retrievability(t=0) = %.15f, want 1.0", atZero)
	}

	atS := eng.Retrievability(card, baseTime.Add(10*24*time.Hour))
	if math.Abs(atS-0.90) > 1e-9 {
		t.Fatalf("Retrievability(t=S) = %.12f, want 0.90", atS)
	}

	prev := atZero
	for _, hours := range []int{1, 6, 24, 5 * 24, 10 * 24, 30 * 24, 100 * 24} {
		curr := eng.Retrievability(card, baseTime.Add(time.Duration(hours)*time.Hour))
		if curr >= prev {
			t.Fatalf("Retrievability not strictly decreasing at %vh: curr=%v prev=%v", hours, curr, prev)
		}
		prev = curr
	}
}

func TestValidationErrors(t *testing.T) {
	eng := mustEngine(t, fsrs.DefaultConfig())

	if _, err := eng.GraduateNew(time.Time{}); !errors.Is(err, fsrs.ErrInvalidTime) {
		t.Fatalf("GraduateNew(zero) error = %v, want ErrInvalidTime", err)
	}
	if _, err := eng.Next(fsrs.CardState{State: fsrs.StateNew}, baseTime, fsrs.Rating("bogus")); !errors.Is(err, fsrs.ErrInvalidRating) {
		t.Fatalf("Next(bad rating) error = %v, want ErrInvalidRating", err)
	}
	if _, err := eng.Next(fsrs.CardState{State: fsrs.State("bogus")}, baseTime, fsrs.RatingGood); !errors.Is(err, fsrs.ErrInvalidCard) {
		t.Fatalf("Next(bad state) error = %v, want ErrInvalidCard", err)
	}
	future := baseTime.Add(time.Hour)
	if _, err := eng.Next(fsrs.CardState{
		State:        fsrs.StateReview,
		Stability:    2.0,
		Difficulty:   5.0,
		LastReviewAt: &future,
	}, baseTime, fsrs.RatingGood); !errors.Is(err, fsrs.ErrInvalidCard) {
		t.Fatalf("Next(future lastReview) error = %v, want ErrInvalidCard", err)
	}
}
