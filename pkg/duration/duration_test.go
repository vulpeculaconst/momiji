package duration_test

import (
	"bytes"
	"flag"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/vulpeculaconst/momiji/pkg/duration"
)

func TestParseValid(t *testing.T) {
	tests := []struct {
		in   string
		want time.Duration
	}{
		{"0", 0},
		{"+0", 0},
		{"-0", 0},
		{"0s", 0},
		{"10ns", 10 * time.Nanosecond},
		{"250us", 250 * time.Microsecond},
		{"250µs", 250 * time.Microsecond},
		{"250μs", 250 * time.Microsecond},
		{"500ms", 500 * time.Millisecond},
		{"45s", 45 * time.Second},
		{"30m", 30 * time.Minute},
		{"24h", 24 * time.Hour},
		{"1d", 24 * time.Hour},
		{"5d", 5 * 24 * time.Hour},
		{"7d", 7 * 24 * time.Hour},
		{"1w", 7 * 24 * time.Hour},
		{"2w", 14 * 24 * time.Hour},
		{"1w2d", 9 * 24 * time.Hour},
		{"2d12h", 60 * time.Hour},
		{"1d2h3m4s5ms6us7ns", 26*time.Hour + 3*time.Minute + 4*time.Second + 5*time.Millisecond + 6*time.Microsecond + 7*time.Nanosecond},
		{"1.5d", 36 * time.Hour},
		{"0.5w", 84 * time.Hour},
		{".5h", 30 * time.Minute},
		{"1.h", time.Hour},
		{"+2d", 48 * time.Hour},
		{"-5d", -5 * 24 * time.Hour},
		{"-1w2d12h", -(9*24*time.Hour + 12*time.Hour)},
		{" 5d ", 5 * 24 * time.Hour},
		{"0.123456789012345678901s", 123456789 * time.Nanosecond},
	}

	for _, tc := range tests {
		got, err := duration.Parse(tc.in)
		if err != nil {
			t.Errorf("Parse(%q) returned unexpected error: %v", tc.in, err)
			continue
		}
		if got != tc.want {
			t.Errorf("Parse(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

func TestParseErrors(t *testing.T) {
	tests := []struct {
		in          string
		wantContain string
	}{
		{"", "empty"},
		{"   ", "empty"},
		{"-", "invalid"},
		{"+", "invalid"},
		{".s", "invalid"},
		{"5", "missing unit"},
		{"1d12", "missing unit"},
		{"1mo", "calendar-ambiguous"},
		{"6mo", "calendar-ambiguous"},
		{"1y", "calendar-ambiguous"},
		{"2d1y", "calendar-ambiguous"},
		{"1x", "unknown unit"},
		{"1w 2d", "unknown unit"},
		{"999999999w", "overflow"},
		{"106752d", "overflow"},
		{"106751d23h47m16s854ms775us808ns", "overflow"},
		{"-106752d", "overflow"},
		{"9223372036854775808ns", "overflow"},
		{"9223372036854775807ns1ns", "overflow"},
	}

	for _, tc := range tests {
		got, err := duration.Parse(tc.in)
		if err == nil {
			t.Errorf("Parse(%q) = %v, want error containing %q", tc.in, got, tc.wantContain)
			continue
		}
		if !strings.Contains(err.Error(), tc.wantContain) {
			t.Errorf("Parse(%q) error = %q, want substring %q", tc.in, err.Error(), tc.wantContain)
		}
	}
}

func TestFormatAndRoundTrip(t *testing.T) {
	tests := []struct {
		in   time.Duration
		want string
	}{
		{0, "0s"},
		{42 * time.Nanosecond, "42ns"},
		{500 * time.Microsecond, "500us"},
		{1500 * time.Millisecond, "1s500ms"},
		{30 * time.Minute, "30m"},
		{2*time.Hour + 5*time.Second, "2h5s"},
		{24 * time.Hour, "1d"},
		{36 * time.Hour, "1d12h"},
		{7 * 24 * time.Hour, "7d"},
		{14 * 24 * time.Hour, "14d"},
		{30 * 24 * time.Hour, "30d"},
		{365 * 24 * time.Hour, "365d"},
		{-5 * 24 * time.Hour, "-5d"},
		{time.Duration(math.MaxInt64), "106751d23h47m16s854ms775us807ns"},
	}

	for _, tc := range tests {
		got := duration.Format(tc.in)
		if got != tc.want {
			t.Errorf("Format(%v) = %q, want %q", tc.in, got, tc.want)
			continue
		}
		parsed, err := duration.Parse(got)
		if err != nil {
			t.Errorf("Parse(Format(%v)=%q) error: %v", tc.in, got, err)
			continue
		}
		if parsed != tc.in {
			t.Errorf("Parse(Format(%v)=%q) = %v, want %v", tc.in, got, parsed, tc.in)
		}
	}

	// Ensure math.MinInt64 does not panic or wrap signs.
	minFormatted := duration.Format(math.MinInt64)
	if !strings.HasPrefix(minFormatted, "-") {
		t.Errorf("Format(math.MinInt64) = %q, want '-' prefix", minFormatted)
	}
}

func TestFlagAdapter(t *testing.T) {
	ttl := 7 * 24 * time.Hour
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	var helpBuf bytes.Buffer
	fs.SetOutput(&helpBuf)
	fs.Var(duration.Flag(&ttl), "ttl", "invite lifetime")

	fs.PrintDefaults()
	if !strings.Contains(helpBuf.String(), "(default 7d)") {
		t.Errorf("PrintDefaults() = %q, want (default 7d)", helpBuf.String())
	}

	if err := fs.Parse([]string{"--ttl", "2w1d"}); err != nil {
		t.Fatalf("fs.Parse(2w1d): %v", err)
	}
	if ttl != 15*24*time.Hour {
		t.Errorf("ttl = %v, want 15d", ttl)
	}

	if err := fs.Parse([]string{"--ttl", "1mo"}); err == nil {
		t.Fatal("expected error for 1mo flag value")
	}

	getter, ok := duration.Flag(&ttl).(flag.Getter)
	if !ok {
		t.Fatal("duration.Flag does not implement flag.Getter")
	}
	if got := getter.Get(); got != ttl {
		t.Errorf("Get() = %v, want %v", got, ttl)
	}

	nilFlag := duration.Flag(nil)
	if nilFlag.String() != "0s" {
		t.Errorf("nilFlag.String() = %q, want 0s", nilFlag.String())
	}
	if err := nilFlag.Set("1d"); err == nil {
		t.Fatal("expected error for nilFlag.Set")
	}
}
