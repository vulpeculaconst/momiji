package srs

import (
	"strings"
	"testing"
	"time"
)

func TestValidateTimezone(t *testing.T) {
	t.Parallel()
	for _, valid := range []string{"UTC", "Europe/Berlin", "Asia/Tokyo", "America/New_York"} {
		loc, err := ValidateTimezone(valid)
		if err != nil {
			t.Fatalf("ValidateTimezone(%q) unexpected error: %v", valid, err)
		}
		if loc == nil {
			t.Fatalf("ValidateTimezone(%q) returned nil location", valid)
		}
	}

	invalid := []string{
		"",
		"   ",
		" UTC",
		"UTC ",
		"Local",
		"local",
		"Not/A_Zone",
		strings.Repeat("A", MaxTimezoneLength+1),
	}
	for _, tz := range invalid {
		if _, err := ValidateTimezone(tz); err == nil {
			t.Fatalf("ValidateTimezone(%q) expected error, got nil", tz)
		}
	}
}

func TestRolloverUTCAndAsiaTokyo(t *testing.T) {
	t.Parallel()
	// UTC rollover at 04:00
	nowBefore := time.Date(2026, 6, 15, 3, 59, 59, 0, time.UTC)
	start := CurrentRolloverStart(nowBefore, 4, time.UTC)
	next := NextRolloverBoundary(nowBefore, 4, time.UTC)
	wantStart := time.Date(2026, 6, 14, 4, 0, 0, 0, time.UTC)
	wantNext := time.Date(2026, 6, 15, 4, 0, 0, 0, time.UTC)
	if !start.Equal(wantStart) {
		t.Fatalf("UTC before rollover start = %v, want %v", start, wantStart)
	}
	if !next.Equal(wantNext) {
		t.Fatalf("UTC before rollover next = %v, want %v", next, wantNext)
	}

	// Exact boundary belongs to the new day.
	nowExact := time.Date(2026, 6, 15, 4, 0, 0, 0, time.UTC)
	if got := CurrentRolloverStart(nowExact, 4, time.UTC); !got.Equal(nowExact) {
		t.Fatalf("UTC exact boundary start = %v, want %v", got, nowExact)
	}
	wantAfterNext := time.Date(2026, 6, 16, 4, 0, 0, 0, time.UTC)
	if got := NextRolloverBoundary(nowExact, 4, time.UTC); !got.Equal(wantAfterNext) {
		t.Fatalf("UTC exact boundary next = %v, want %v", got, wantAfterNext)
	}

	// Asia/Tokyo (UTC+9, no DST): 04:00 JST = 19:00 UTC previous day.
	tokyo, err := ValidateTimezone("Asia/Tokyo")
	if err != nil {
		t.Fatalf("ValidateTimezone(Asia/Tokyo): %v", err)
	}
	jstNow := time.Date(2026, 6, 15, 19, 30, 0, 0, time.UTC) // 2026-06-16 04:30 JST
	wantTokyoStart := time.Date(2026, 6, 15, 19, 0, 0, 0, time.UTC)
	wantTokyoNext := time.Date(2026, 6, 16, 19, 0, 0, 0, time.UTC)
	if got := CurrentRolloverStart(jstNow, 4, tokyo); !got.Equal(wantTokyoStart) {
		t.Fatalf("Tokyo start = %v, want %v", got, wantTokyoStart)
	}
	if got := NextRolloverBoundary(jstNow, 4, tokyo); !got.Equal(wantTokyoNext) {
		t.Fatalf("Tokyo next = %v, want %v", got, wantTokyoNext)
	}
}

func TestRolloverEuropeBerlinDSTSpringForwardAndFallBack(t *testing.T) {
	t.Parallel()
	berlin, err := ValidateTimezone("Europe/Berlin")
	if err != nil {
		t.Fatalf("ValidateTimezone(Europe/Berlin): %v", err)
	}

	// 2026-03-29: Europe/Berlin springs forward at 02:00 CET -> 03:00 CEST.
	// With rolloverHour = 2, the 2026-03-29 rollover resolves to 03:00 CEST (01:00 UTC),
	// and the 2026-03-30 rollover is 02:00 CEST (00:00 UTC) — a 23-hour day.
	springMorning := time.Date(2026, 3, 29, 0, 30, 0, 0, time.UTC) // 01:30 CET
	prevStart := CurrentRolloverStart(springMorning, 2, berlin)
	springBoundary := NextRolloverBoundary(springMorning, 2, berlin)
	nextDayBoundary := NextRolloverBoundary(springBoundary, 2, berlin)

	wantPrevStart := time.Date(2026, 3, 28, 1, 0, 0, 0, time.UTC)      // 2026-03-28 02:00 CET
	wantSpringBoundary := time.Date(2026, 3, 29, 1, 0, 0, 0, time.UTC) // 2026-03-29 03:00 CEST
	wantNextDay := time.Date(2026, 3, 30, 0, 0, 0, 0, time.UTC)        // 2026-03-30 02:00 CEST
	if !prevStart.Equal(wantPrevStart) {
		t.Fatalf("spring prevStart = %v, want %v", prevStart, wantPrevStart)
	}
	if !springBoundary.Equal(wantSpringBoundary) {
		t.Fatalf("springBoundary = %v, want %v", springBoundary, wantSpringBoundary)
	}
	if !nextDayBoundary.Equal(wantNextDay) {
		t.Fatalf("nextDayBoundary = %v, want %v", nextDayBoundary, wantNextDay)
	}
	if dur := nextDayBoundary.Sub(springBoundary); dur != 23*time.Hour {
		t.Fatalf("spring-forward day length = %v, want 23h", dur)
	}
	if !springBoundary.After(springMorning) || prevStart.After(springMorning) {
		t.Fatalf("expected prevStart <= now < next: prev=%v now=%v next=%v", prevStart, springMorning, springBoundary)
	}

	// 2026-10-25: Europe/Berlin falls back at 03:00 CEST -> 02:00 CET.
	// With rolloverHour = 2, Go's time.Date picks the second (standard-time CET)
	// occurrence (2026-10-25 02:00 CET = 01:00 UTC), so the transition day from
	// 2026-10-24 02:00 CEST (00:00 UTC) to 2026-10-25 02:00 CET (01:00 UTC) is 25h.
	fallPrevBefore := time.Date(2026, 10, 24, 0, 30, 0, 0, time.UTC) // 2026-10-24 02:30 CEST
	fallPrevStart := CurrentRolloverStart(fallPrevBefore, 2, berlin)
	fallOverlap := time.Date(2026, 10, 25, 0, 30, 0, 0, time.UTC) // 2026-10-25 02:30 CEST (first 2am)
	curDuringOverlap := CurrentRolloverStart(fallOverlap, 2, berlin)
	fallBoundary := NextRolloverBoundary(fallOverlap, 2, berlin)
	fallNextDay := NextRolloverBoundary(fallBoundary, 2, berlin)

	wantFallPrevStart := time.Date(2026, 10, 24, 0, 0, 0, 0, time.UTC) // 2026-10-24 02:00 CEST
	wantFallBoundary := time.Date(2026, 10, 25, 1, 0, 0, 0, time.UTC)  // 2026-10-25 02:00 CET
	wantFallNextDay := time.Date(2026, 10, 26, 1, 0, 0, 0, time.UTC)   // 2026-10-26 02:00 CET
	if !fallPrevStart.Equal(wantFallPrevStart) {
		t.Fatalf("fallPrevStart = %v, want %v", fallPrevStart, wantFallPrevStart)
	}
	if !curDuringOverlap.Equal(wantFallPrevStart) {
		t.Fatalf("curDuringOverlap = %v, want %v", curDuringOverlap, wantFallPrevStart)
	}
	if !fallBoundary.Equal(wantFallBoundary) {
		t.Fatalf("fallBoundary = %v, want %v", fallBoundary, wantFallBoundary)
	}
	if !fallNextDay.Equal(wantFallNextDay) {
		t.Fatalf("fallNextDay = %v, want %v", fallNextDay, wantFallNextDay)
	}
	if dur := fallBoundary.Sub(fallPrevStart); dur != 25*time.Hour {
		t.Fatalf("fall-back day length = %v, want 25h", dur)
	}
	if dur := fallNextDay.Sub(fallBoundary); dur != 24*time.Hour {
		t.Fatalf("post fall-back day length = %v, want 24h", dur)
	}

	// Second fall-back hour (2026-10-25 02:30 CET = 01:30 UTC): CurrentRolloverStart is 01:00 UTC.
	secondFallHour := time.Date(2026, 10, 25, 1, 30, 0, 0, time.UTC)
	if got := CurrentRolloverStart(secondFallHour, 2, berlin); !got.Equal(wantFallBoundary) {
		t.Fatalf("second fall-back hour start = %v, want %v", got, wantFallBoundary)
	}
	if got := NextRolloverBoundary(secondFallHour, 2, berlin); !got.Equal(wantFallNextDay) {
		t.Fatalf("second fall-back hour next = %v, want %v", got, wantFallNextDay)
	}
}

func TestRolloverMidnightAndSubHourDSTSpringForward(t *testing.T) {
	t.Parallel()
	t.Run("America/Havana midnight spring-forward", func(t *testing.T) {
		havana, err := ValidateTimezone("America/Havana")
		if err != nil {
			t.Fatalf("ValidateTimezone(America/Havana): %v", err)
		}
		// 2026-03-08 00:00 CST (-05:00) jumps to 01:00 CDT (-04:00) = 05:00 UTC.
		before := time.Date(2026, 3, 8, 4, 30, 0, 0, time.UTC) // 2026-03-07 23:30 CST
		wantPrev := time.Date(2026, 3, 7, 5, 0, 0, 0, time.UTC)
		wantNext := time.Date(2026, 3, 8, 5, 0, 0, 0, time.UTC)
		if got := CurrentRolloverStart(before, 0, havana); !got.Equal(wantPrev) {
			t.Fatalf("Havana start = %v, want %v", got, wantPrev)
		}
		if got := NextRolloverBoundary(before, 0, havana); !got.Equal(wantNext) {
			t.Fatalf("Havana next = %v, want %v", got, wantNext)
		}
		if got := CurrentRolloverStart(wantNext, 0, havana); !got.Equal(wantNext) {
			t.Fatalf("Havana at exact spring boundary = %v, want %v", got, wantNext)
		}
		if dur := NextRolloverBoundary(wantNext, 0, havana).Sub(wantNext); dur != 23*time.Hour {
			t.Fatalf("Havana spring-forward day length = %v, want 23h", dur)
		}
	})

	t.Run("America/Santiago midnight spring-forward", func(t *testing.T) {
		santiago, err := ValidateTimezone("America/Santiago")
		if err != nil {
			t.Fatalf("ValidateTimezone(America/Santiago): %v", err)
		}
		// 2026-09-06 00:00 CLT (-04:00) jumps to 01:00 CLST (-03:00) = 04:00 UTC.
		before := time.Date(2026, 9, 6, 3, 30, 0, 0, time.UTC) // 2026-09-05 23:30 CLT
		wantPrev := time.Date(2026, 9, 5, 4, 0, 0, 0, time.UTC)
		wantNext := time.Date(2026, 9, 6, 4, 0, 0, 0, time.UTC)
		if got := CurrentRolloverStart(before, 0, santiago); !got.Equal(wantPrev) {
			t.Fatalf("Santiago start = %v, want %v", got, wantPrev)
		}
		if got := NextRolloverBoundary(before, 0, santiago); !got.Equal(wantNext) {
			t.Fatalf("Santiago next = %v, want %v", got, wantNext)
		}
		if got := CurrentRolloverStart(wantNext, 0, santiago); !got.Equal(wantNext) {
			t.Fatalf("Santiago at exact spring boundary = %v, want %v", got, wantNext)
		}
		if dur := NextRolloverBoundary(wantNext, 0, santiago).Sub(wantNext); dur != 23*time.Hour {
			t.Fatalf("Santiago spring-forward day length = %v, want 23h", dur)
		}
	})

	t.Run("Australia/Lord_Howe 30-minute spring-forward", func(t *testing.T) {
		lordHowe, err := ValidateTimezone("Australia/Lord_Howe")
		if err != nil {
			t.Fatalf("ValidateTimezone(Australia/Lord_Howe): %v", err)
		}
		// 2026-10-04 02:00 LHST (+10:30) jumps to 02:30 LHDT (+11:00) = 2026-10-03 15:30 UTC.
		before := time.Date(2026, 10, 3, 15, 0, 0, 0, time.UTC) // 2026-10-04 01:30 LHST
		wantNext := time.Date(2026, 10, 3, 15, 30, 0, 0, time.UTC)
		gotNext := NextRolloverBoundary(before, 2, lordHowe)
		if !gotNext.Equal(wantNext) {
			t.Fatalf("Lord Howe next = %v (%s), want %v (02:30+11:00)", gotNext, gotNext.In(lordHowe), wantNext)
		}
		if got := CurrentRolloverStart(wantNext, 2, lordHowe); !got.Equal(wantNext) {
			t.Fatalf("Lord Howe at exact 02:30 boundary = %v, want %v", got, wantNext)
		}
		if dur := NextRolloverBoundary(wantNext, 2, lordHowe).Sub(wantNext); dur != 23*time.Hour+30*time.Minute {
			t.Fatalf("Lord Howe spring-forward day length = %v, want 23h30m", dur)
		}
	})
}
