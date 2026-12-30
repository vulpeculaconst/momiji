package srs

import (
	"database/sql"
	"errors"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/vulpeculaconst/momiji/internal/fsrs"
	"github.com/vulpeculaconst/momiji/internal/studycard"
)

func TestSettingsGetReadOnlyDefaultsAndUpdateRoundTrip(t *testing.T) {
	t.Parallel()
	f := newSRSFixture(t)
	ctx := t.Context()
	now := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)
	svc := NewService(f.database, nil, WithClock(func() time.Time { return now }))

	// GetSettings must return defaults without creating a DB row.
	defaults, err := svc.GetSettings(ctx, f.alice)
	if err != nil {
		t.Fatalf("GetSettings(default): %v", err)
	}
	if !defaults.IsDefault {
		t.Fatal("expected IsDefault=true before any write")
	}
	if defaults.FSRSVersion != DefaultFSRSVersion || defaults.Timezone != DefaultTimezone || defaults.RolloverHour != DefaultRolloverHour {
		t.Fatalf("unexpected defaults: %+v", defaults)
	}
	if defaults.CreatedAt != nil || defaults.UpdatedAt != nil {
		t.Fatalf("expected nil timestamps on default settings, got created=%v updated=%v", defaults.CreatedAt, defaults.UpdatedAt)
	}

	_, err = f.database.ReadQueries().GetOwnSRSSettings(ctx, f.alice.UserID.Int64())
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected no row in srs_user_settings after GetSettings, got err=%v", err)
	}

	// Partial update persists defaults for unspecified fields.
	retention := 0.92
	maxInterval := 365
	step := 10
	budget := 12
	prereq := 2.5
	bury := true
	tuning := true
	flipFour := true
	enableFuzz := false
	rollover := 5
	tz := "Europe/Berlin"
	cardTypes := []studycard.CardType{studycard.CardKanjiReading, studycard.CardKanjiMeaning, studycard.CardKanjiMeaning}

	updated, err := svc.UpdateSettings(ctx, f.alice, UpdateSettingsInput{
		DesiredRetention:         &retention,
		MaxIntervalDays:          &maxInterval,
		EnableFuzz:               &enableFuzz,
		LearningStepMinutes:      &step,
		DefaultLessonFacetBudget: &budget,
		PrereqThresholdDays:      &prereq,
		EnabledCardTypes:         cardTypes,
		HasEnabledCardTypes:      true,
		BurySiblings:             &bury,
		ShowGradeTuning:          &tuning,
		FlipFourButtons:          &flipFour,
		RolloverHour:             &rollover,
		Timezone:                 &tz,
	})
	if err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	if updated.IsDefault {
		t.Fatal("expected IsDefault=false after write")
	}
	if updated.DesiredRetention != 0.92 || updated.MaxIntervalDays != 365 || updated.EnableFuzz ||
		updated.LearningStepMinutes != 10 || updated.DefaultLessonFacetBudget != 12 ||
		updated.PrereqThresholdDays != 2.5 || !updated.BurySiblings || !updated.ShowGradeTuning ||
		!updated.FlipFourButtons || updated.RolloverHour != 5 || updated.Timezone != "Europe/Berlin" {
		t.Fatalf("unexpected updated settings: %+v", updated)
	}
	wantTypes := []studycard.CardType{studycard.CardKanjiMeaning, studycard.CardKanjiReading}
	if !slices.Equal(updated.EnabledCardTypes, wantTypes) {
		t.Fatalf("EnabledCardTypes = %v, want %v", updated.EnabledCardTypes, wantTypes)
	}

	// Subsequent partial update preserves previously stored fields.
	later := now.Add(time.Hour)
	now = later
	newBudget := 16
	patched, err := svc.UpdateSettings(ctx, f.alice, UpdateSettingsInput{
		DefaultLessonFacetBudget: &newBudget,
	})
	if err != nil {
		t.Fatalf("UpdateSettings(partial): %v", err)
	}
	if patched.DefaultLessonFacetBudget != 16 || patched.DesiredRetention != 0.92 || patched.Timezone != "Europe/Berlin" {
		t.Fatalf("partial update did not preserve fields: %+v", patched)
	}
	if !slices.Equal(patched.EnabledCardTypes, wantTypes) {
		t.Fatalf("partial update altered EnabledCardTypes: %v", patched.EnabledCardTypes)
	}
	if patched.CreatedAt == nil || patched.UpdatedAt == nil || !patched.UpdatedAt.Equal(later) {
		t.Fatalf("unexpected timestamps: created=%v updated=%v", patched.CreatedAt, patched.UpdatedAt)
	}
}

func TestSettingsValidationRejectsInvalidInputs(t *testing.T) {
	t.Parallel()
	f := newSRSFixture(t)
	ctx := t.Context()
	svc := NewService(f.database, nil)

	nanWeights := fsrs.DefaultWeights()
	nanWeights[0] = math.NaN()
	infWeights := fsrs.DefaultWeights()
	infWeights[3] = math.Inf(1)

	badRetention := 0.99
	nanRetention := math.NaN()
	badInterval := 0
	badStep := 31
	badBudget := 3
	badPrereq := -1.0
	badRollover := 24
	localTZ := "Local"
	invalidTZ := "Mars/Olympus"

	cases := []struct {
		name  string
		input UpdateSettingsInput
	}{
		{name: "empty card types", input: UpdateSettingsInput{HasEnabledCardTypes: true, EnabledCardTypes: nil}},
		{name: "invalid card type", input: UpdateSettingsInput{HasEnabledCardTypes: true, EnabledCardTypes: []studycard.CardType{"bogus"}}},
		{name: "NaN weights", input: UpdateSettingsInput{FSRSWeights: &nanWeights}},
		{name: "Inf weights", input: UpdateSettingsInput{FSRSWeights: &infWeights}},
		{name: "retention too high", input: UpdateSettingsInput{DesiredRetention: &badRetention}},
		{name: "retention NaN", input: UpdateSettingsInput{DesiredRetention: &nanRetention}},
		{name: "max interval too low", input: UpdateSettingsInput{MaxIntervalDays: &badInterval}},
		{name: "learning step too high", input: UpdateSettingsInput{LearningStepMinutes: &badStep}},
		{name: "lesson budget too low", input: UpdateSettingsInput{DefaultLessonFacetBudget: &badBudget}},
		{name: "prereq threshold negative", input: UpdateSettingsInput{PrereqThresholdDays: &badPrereq}},
		{name: "rollover hour out of range", input: UpdateSettingsInput{RolloverHour: &badRollover}},
		{name: "Local timezone rejected", input: UpdateSettingsInput{Timezone: &localTZ}},
		{name: "unknown timezone rejected", input: UpdateSettingsInput{Timezone: &invalidTZ}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := svc.UpdateSettings(ctx, f.alice, tc.input)
			if _, ok := errors.AsType[*ValidationError](err); !ok {
				t.Fatalf("expected *ValidationError, got %v", err)
			}
		})
	}
}

func TestServiceOptionsWireRandAndScheduler(t *testing.T) {
	t.Parallel()
	f := newSRSFixture(t)
	var called bool
	svc := NewService(f.database, nil,
		WithRand(newCryptoSeededRand()),
		WithSchedulerFactory(func(cfg fsrs.Config) (fsrs.Scheduler, error) {
			called = true
			return fsrs.New(cfg)
		}),
	)
	if rng := svc.nextLocalRand(); rng == nil {
		t.Fatal("nextLocalRand returned nil")
	}
	if _, err := svc.newScheduler(DefaultUserSettings()); err != nil {
		t.Fatalf("newScheduler: %v", err)
	}
	if !called {
		t.Fatal("expected custom SchedulerFactory to be invoked")
	}
}
