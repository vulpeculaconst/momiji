package buildinfo

import (
	"log/slog"
	"runtime/debug"
	"testing"
)

func TestResolvePrecedenceAndFallbacks(t *testing.T) {
	t.Parallel()

	t.Run("ldflags take precedence over debug.BuildInfo", func(t *testing.T) {
		t.Parallel()
		bi := &debug.BuildInfo{
			GoVersion: "go1.27.5",
			Main:      debug.Module{Version: "v0.0.9"},
			Settings: []debug.BuildSetting{
				{Key: "vcs.revision", Value: "11111112222222"},
				{Key: "vcs.time", Value: "2026-01-01T00:00:00Z"},
				{Key: "vcs.modified", Value: "true"},
			},
		}
		got := resolve(overrides{
			version:   "v0.2.0",
			commit:    "39b84b1abcdef",
			buildDate: "2026-12-13T01:00:00Z",
			dirty:     "false",
		}, bi, "go1.27.0")

		if got.Version != "0.2.0" {
			t.Errorf("Version = %q, want 0.2.0", got.Version)
		}
		if got.Commit != "39b84b1abcdef" {
			t.Errorf("Commit = %q, want 39b84b1abcdef", got.Commit)
		}
		if got.ShortCommit() != "39b84b1" {
			t.Errorf("ShortCommit() = %q, want 39b84b1", got.ShortCommit())
		}
		if got.BuildDate != "2026-12-13T01:00:00Z" {
			t.Errorf("BuildDate = %q, want 2026-12-13T01:00:00Z", got.BuildDate)
		}
		if got.Dirty {
			t.Error("Dirty = true, want false")
		}
		if got.GoVersion != "go1.27.5" {
			t.Errorf("GoVersion = %q, want go1.27.5", got.GoVersion)
		}
		wantStr := "momiji 0.2.0 (commit 39b84b1, built 2026-12-13T01:00:00Z, go1.27.5)"
		if got.String() != wantStr {
			t.Errorf("String() = %q, want %q", got.String(), wantStr)
		}
	})

	t.Run("falls back to debug.BuildInfo VCS settings and main version", func(t *testing.T) {
		t.Parallel()
		bi := &debug.BuildInfo{
			GoVersion: "go1.27.5",
			Main:      debug.Module{Version: "v0.1.0"},
			Settings: []debug.BuildSetting{
				{Key: "vcs.revision", Value: "abcdef1234567890"},
				{Key: "vcs.time", Value: "2026-12-13T00:30:00Z"},
				{Key: "vcs.modified", Value: "true"},
			},
		}
		got := resolve(overrides{}, bi, "go1.27.0")

		if got.Version != "0.1.0" {
			t.Errorf("Version = %q, want 0.1.0", got.Version)
		}
		if got.Commit != "abcdef1234567890" {
			t.Errorf("Commit = %q, want abcdef1234567890", got.Commit)
		}
		if got.BuildDate != "2026-12-13T00:30:00Z" {
			t.Errorf("BuildDate = %q, want 2026-12-13T00:30:00Z", got.BuildDate)
		}
		if !got.Dirty {
			t.Error("Dirty = false, want true")
		}
		wantStr := "momiji 0.1.0 (commit abcdef1+dirty, built 2026-12-13T00:30:00Z, go1.27.5)"
		if got.String() != wantStr {
			t.Errorf("String() = %q, want %q", got.String(), wantStr)
		}
	})

	t.Run("ignores (devel) main version and handles nil BuildInfo", func(t *testing.T) {
		t.Parallel()
		bi := &debug.BuildInfo{
			Main: debug.Module{Version: "(devel)"},
		}
		got := resolve(overrides{}, bi, "go1.27.5")
		if got.Version != "dev" || got.Commit != "unknown" || got.BuildDate != "unknown" || got.Dirty || got.GoVersion != "go1.27.5" {
			t.Errorf("unexpected fallback info: %+v", got)
		}

		gotNil := resolve(overrides{}, nil, "go1.27.5")
		if gotNil.Version != "dev" || gotNil.Commit != "unknown" || gotNil.BuildDate != "unknown" || gotNil.Dirty || gotNil.GoVersion != "go1.27.5" {
			t.Errorf("unexpected nil BuildInfo fallback: %+v", gotNil)
		}
	})

	t.Run("does not strip v from non-semver versions", func(t *testing.T) {
		t.Parallel()
		got := resolve(overrides{version: "vnext", commit: "abc", dirty: "true"}, nil, "go1.27.5")
		if got.Version != "vnext" {
			t.Errorf("Version = %q, want vnext", got.Version)
		}
		if got.ShortCommit() != "abc" {
			t.Errorf("ShortCommit() = %q, want abc", got.ShortCommit())
		}
	})
}

func TestLogValue(t *testing.T) {
	t.Parallel()

	info := Info{
		Version:   "0.1.0",
		Commit:    "39b84b1deadbeef",
		BuildDate: "2026-12-13T01:00:00Z",
		Dirty:     true,
		GoVersion: "go1.27.5",
	}
	val := info.LogValue()
	if val.Kind() != slog.KindGroup {
		t.Fatalf("LogValue().Kind() = %v, want Group", val.Kind())
	}
	attrs := val.Group()
	if len(attrs) != 5 {
		t.Fatalf("len(LogValue().Group()) = %d, want 5", len(attrs))
	}
	if attrs[0].Key != "version" || attrs[0].Value.String() != "0.1.0" {
		t.Errorf("attrs[0] = %v, want version=0.1.0", attrs[0])
	}
	if attrs[1].Key != "commit" || attrs[1].Value.String() != "39b84b1" {
		t.Errorf("attrs[1] = %v, want commit=39b84b1", attrs[1])
	}
}

func TestCurrentReturnsPopulatedInfo(t *testing.T) {
	t.Parallel()

	info := Current()
	if info.Version == "" || info.GoVersion == "" {
		t.Errorf("Current() returned empty fields: %+v", info)
	}
}
