package srs

import (
	"fmt"
	"strings"
	"time"
	_ "time/tzdata" // Embed IANA timezone database for distroless container deployments.
)

// ValidateTimezone validates an explicit IANA timezone name (rejecting empty,
// overlong, "Local", and unknown values) and returns its loaded *time.Location.
func ValidateTimezone(tz string) (*time.Location, error) {
	if tz == "" || tz != strings.TrimSpace(tz) {
		return nil, fmt.Errorf("srs: timezone must be a non-empty trimmed IANA name")
	}
	if len(tz) > MaxTimezoneLength {
		return nil, fmt.Errorf("srs: timezone exceeds %d characters", MaxTimezoneLength)
	}
	if strings.EqualFold(tz, "Local") {
		return nil, fmt.Errorf("srs: timezone %q is not allowed", tz)
	}
	loc, err := time.LoadLocation(tz)
	if err != nil {
		return nil, fmt.Errorf("srs: invalid timezone %q: %w", tz, err)
	}
	return loc, nil
}

// CurrentRolloverStart returns the UTC instant of the most recent local rollover
// boundary <= now for the given rollover hour (0..23) and location.
func CurrentRolloverStart(now time.Time, rolloverHour int, loc *time.Location) time.Time {
	if loc == nil {
		loc = time.UTC
	}
	localNow := now.In(loc)
	y, m, d := localNow.Date()
	candidate := localRolloverTime(y, m, d, rolloverHour, loc)
	if candidate.After(localNow) {
		prev := time.Date(y, m, d, 12, 0, 0, 0, loc).AddDate(0, 0, -1)
		py, pm, pd := prev.Date()
		candidate = localRolloverTime(py, pm, pd, rolloverHour, loc)
	}
	return candidate.UTC()
}

// NextRolloverBoundary returns the UTC instant of the strictly next local rollover
// boundary > now for the given rollover hour (0..23) and location.
func NextRolloverBoundary(now time.Time, rolloverHour int, loc *time.Location) time.Time {
	if loc == nil {
		loc = time.UTC
	}
	localNow := now.In(loc)
	y, m, d := localNow.Date()
	candidate := localRolloverTime(y, m, d, rolloverHour, loc)
	if !candidate.After(localNow) {
		next := time.Date(y, m, d, 12, 0, 0, 0, loc).AddDate(0, 0, 1)
		ny, nm, nd := next.Date()
		candidate = localRolloverTime(ny, nm, nd, rolloverHour, loc)
	}
	return candidate.UTC()
}

// localRolloverTime constructs the local wall-clock rollover boundary for (year, month, day, hour).
// During a DST spring-forward gap where hour does not exist locally, Go's time.Date adjusts the
// instant backward; advancing to the first valid instant after the gap guarantees a single,
// forward-moving boundary per calendar day.
// During a DST fall-back overlap where hour occurs twice, Go's time.Date picks the
// standard-time (later) occurrence, yielding a single 25-hour local day ending at
// that boundary (e.g. Oct 24 02:00 CEST -> Oct 25 02:00 CET in Europe/Berlin).
func localRolloverTime(year int, month time.Month, day, hour int, loc *time.Location) time.Time {
	t := time.Date(year, month, day, hour, 0, 0, 0, loc)
	if t.Hour() < hour {
		t = t.Add(time.Duration(hour-t.Hour()) * time.Hour)
	}
	return t
}
