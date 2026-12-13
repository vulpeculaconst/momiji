// Package duration parses and formats human-readable durations with support
// for day ("d") and week ("w") units in addition to standard Go duration units.
package duration

import (
	"errors"
	"flag"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

const (
	day  = 24 * time.Hour
	week = 7 * day
)

var unitMap = map[string]uint64{
	"ns": uint64(time.Nanosecond),
	"us": uint64(time.Microsecond),
	"µs": uint64(time.Microsecond), // U+00B5 micro sign
	"μs": uint64(time.Microsecond), // U+03BC Greek small letter mu
	"ms": uint64(time.Millisecond),
	"s":  uint64(time.Second),
	"m":  uint64(time.Minute),
	"h":  uint64(time.Hour),
	"d":  uint64(day),
	"w":  uint64(week),
}

// Parse parses a duration string such as "30m", "24h", "5d", "2w", or "1w2d12h".
// It supports all standard Go time.ParseDuration units plus "d" (24h) and "w" (7*24h),
// and explicitly rejects calendar-ambiguous units ("mo", "y").
func Parse(raw string) (time.Duration, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return 0, fmt.Errorf("duration: invalid empty duration %q", raw)
	}

	neg := false
	if s[0] == '-' || s[0] == '+' {
		neg = s[0] == '-'
		s = s[1:]
	}
	if s == "" {
		return 0, fmt.Errorf("duration: invalid duration %q", raw)
	}
	if s == "0" {
		return 0, nil
	}

	var total uint64
	for s != "" {
		v, f, scale, hasDigits, rest, err := parseNumber(s, raw)
		if err != nil {
			return 0, err
		}
		if !hasDigits {
			return 0, fmt.Errorf("duration: invalid duration %q", raw)
		}
		s = rest

		unitStr, afterUnit := scanUnit(s)
		if unitStr == "" {
			return 0, fmt.Errorf("duration: missing unit in duration %q", raw)
		}
		s = afterUnit

		if unitStr == "mo" || unitStr == "y" {
			return 0, fmt.Errorf("duration: calendar-ambiguous unit %q in duration %q (use d or w)", unitStr, raw)
		}
		unit, ok := unitMap[unitStr]
		if !ok {
			return 0, fmt.Errorf("duration: unknown unit %q in duration %q", unitStr, raw)
		}

		if v > uint64(math.MaxInt64)/unit {
			return 0, fmt.Errorf("duration: overflow in duration %q", raw)
		}
		v *= unit
		if f > 0 {
			add := uint64(float64(f) * (float64(unit) / scale))
			if v > uint64(math.MaxInt64)-add {
				return 0, fmt.Errorf("duration: overflow in duration %q", raw)
			}
			v += add
		}
		if total > uint64(math.MaxInt64)-v {
			return 0, fmt.Errorf("duration: overflow in duration %q", raw)
		}
		total += v
	}

	if neg {
		return -time.Duration(total), nil
	}
	return time.Duration(total), nil
}

func parseNumber(s, orig string) (v, f uint64, scale float64, hasDigits bool, rest string, err error) {
	scale = 1
	if len(s) > 0 && '0' <= s[0] && s[0] <= '9' {
		hasDigits = true
		var ok bool
		v, s, ok = leadingInt(s)
		if !ok {
			return 0, 0, 0, false, "", fmt.Errorf("duration: overflow in duration %q", orig)
		}
	}
	if len(s) > 0 && s[0] == '.' {
		s = s[1:]
		fracOverflow := false
		for len(s) > 0 && '0' <= s[0] && s[0] <= '9' {
			hasDigits = true
			if !fracOverflow {
				if f > uint64(math.MaxInt64)/10 {
					fracOverflow = true
				} else {
					y := f*10 + uint64(s[0]-'0')
					if y > uint64(math.MaxInt64) {
						fracOverflow = true
					} else {
						f = y
						scale *= 10
					}
				}
			}
			s = s[1:]
		}
	}
	return v, f, scale, hasDigits, s, nil
}

func leadingInt(s string) (x uint64, rem string, ok bool) {
	i := 0
	for ; i < len(s); i++ {
		c := s[i]
		if c < '0' || c > '9' {
			break
		}
		if x > uint64(math.MaxInt64)/10 {
			return 0, "", false
		}
		x = x*10 + uint64(c-'0')
		if x > uint64(math.MaxInt64) {
			return 0, "", false
		}
	}
	return x, s[i:], true
}

func scanUnit(s string) (unit, rem string) {
	i := 0
	for i < len(s) {
		c := s[i]
		if c == '.' || ('0' <= c && c <= '9') {
			break
		}
		i++
	}
	return s[:i], s[i:]
}

// Format formats d into a compact human-readable duration string without
// trailing zero components (e.g. "30m", "1d", "7d", "30d", "365d", "1d12h").
func Format(d time.Duration) string {
	if d == 0 {
		return "0s"
	}

	var b strings.Builder
	var u uint64
	if d < 0 {
		b.WriteByte('-')
		//nolint:gosec // G115: d < 0 guarantees -(d + 1) is in [0, math.MaxInt64] so conversion to uint64 cannot overflow.
		u = uint64(-(d + 1)) + 1
	} else {
		u = uint64(d)
	}

	units := [...]struct {
		size uint64
		name string
	}{
		{uint64(day), "d"},
		{uint64(time.Hour), "h"},
		{uint64(time.Minute), "m"},
		{uint64(time.Second), "s"},
		{uint64(time.Millisecond), "ms"},
		{uint64(time.Microsecond), "us"},
		{1, "ns"},
	}

	for _, unit := range units {
		if u >= unit.size {
			q := u / unit.size
			u %= unit.size
			b.WriteString(strconv.FormatUint(q, 10))
			b.WriteString(unit.name)
		}
	}
	return b.String()
}

type durationFlag struct {
	target *time.Duration
}

// Flag returns a flag.Value adapter that parses values with Parse and formats defaults with Format.
func Flag(target *time.Duration) flag.Value {
	return durationFlag{target: target}
}

func (f durationFlag) String() string {
	if f.target == nil {
		return "0s"
	}
	return Format(*f.target)
}

func (f durationFlag) Set(raw string) error {
	if f.target == nil {
		return errors.New("duration: nil flag target")
	}
	d, err := Parse(raw)
	if err != nil {
		return err
	}
	*f.target = d
	return nil
}

func (f durationFlag) Get() any {
	if f.target == nil {
		return time.Duration(0)
	}
	return *f.target
}
