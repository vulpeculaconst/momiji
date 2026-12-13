// Package buildinfo exposes compile-time and VCS build metadata for Momiji.
package buildinfo

import (
	"fmt"
	"log/slog"
	"runtime"
	"runtime/debug"
	"strings"
	"sync"
)

const (
	defaultVersion = "dev"
	defaultUnknown = "unknown"
	shortCommitLen = 7
)

// Overridden at link time via -ldflags "-X github.com/vulpeculaconst/momiji/internal/buildinfo.<var>=...".
var (
	version   = ""
	commit    = ""
	buildDate = ""
	dirty     = ""
)

// Info holds immutable build and VCS metadata for the running binary.
type Info struct {
	Version   string
	Commit    string
	BuildDate string
	Dirty     bool
	GoVersion string
}

var _ slog.LogValuer = Info{}

type overrides struct {
	version   string
	commit    string
	buildDate string
	dirty     string
}

var (
	currentOnce sync.Once
	currentInfo Info
)

// Current returns the resolved build metadata for the running binary.
func Current() Info {
	currentOnce.Do(func() {
		bi, _ := debug.ReadBuildInfo()
		currentInfo = resolve(overrides{
			version:   version,
			commit:    commit,
			buildDate: buildDate,
			dirty:     dirty,
		}, bi, runtime.Version())
	})
	return currentInfo
}

// ShortCommit returns an abbreviated commit hash (up to 7 characters),
// or "unknown" when commit metadata is unavailable.
func (i Info) ShortCommit() string {
	c := strings.TrimSpace(i.Commit)
	if c == "" || c == defaultUnknown {
		return defaultUnknown
	}
	if len(c) > shortCommitLen {
		return c[:shortCommitLen]
	}
	return c
}

// String formats build metadata for CLI -version output.
func (i Info) String() string {
	commitPart := i.ShortCommit()
	if i.Dirty {
		commitPart += "+dirty"
	}
	return fmt.Sprintf("momiji %s (commit %s, built %s, %s)", i.Version, commitPart, i.BuildDate, i.GoVersion)
}

// LogValue implements slog.LogValuer for structured logging.
func (i Info) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("version", i.Version),
		slog.String("commit", i.ShortCommit()),
		slog.String("build_date", i.BuildDate),
		slog.Bool("dirty", i.Dirty),
		slog.String("go_version", i.GoVersion),
	)
}

func resolve(ov overrides, bi *debug.BuildInfo, runtimeGoVersion string) Info {
	var vcsRevision, vcsTime, vcsModified string
	if bi != nil {
		for _, setting := range bi.Settings {
			switch setting.Key {
			case "vcs.revision":
				vcsRevision = strings.TrimSpace(setting.Value)
			case "vcs.time":
				vcsTime = strings.TrimSpace(setting.Value)
			case "vcs.modified":
				vcsModified = strings.TrimSpace(setting.Value)
			}
		}
	}

	resolvedVersion := defaultVersion
	if v := strings.TrimSpace(ov.version); v != "" {
		resolvedVersion = normalizeVersion(v)
	} else if bi != nil {
		if mv := strings.TrimSpace(bi.Main.Version); mv != "" && mv != "(devel)" {
			resolvedVersion = normalizeVersion(mv)
		}
	}

	resolvedCommit := defaultUnknown
	if c := strings.TrimSpace(ov.commit); c != "" {
		resolvedCommit = c
	} else if vcsRevision != "" {
		resolvedCommit = vcsRevision
	}

	resolvedBuildDate := defaultUnknown
	if d := strings.TrimSpace(ov.buildDate); d != "" {
		resolvedBuildDate = d
	} else if vcsTime != "" {
		resolvedBuildDate = vcsTime
	}

	resolvedDirty := false
	switch strings.ToLower(strings.TrimSpace(ov.dirty)) {
	case "true":
		resolvedDirty = true
	case "false":
		resolvedDirty = false
	default:
		resolvedDirty = strings.EqualFold(vcsModified, "true")
	}

	resolvedGoVersion := defaultUnknown
	if bi != nil && strings.TrimSpace(bi.GoVersion) != "" {
		resolvedGoVersion = strings.TrimSpace(bi.GoVersion)
	} else if gv := strings.TrimSpace(runtimeGoVersion); gv != "" {
		resolvedGoVersion = gv
	}

	return Info{
		Version:   resolvedVersion,
		Commit:    resolvedCommit,
		BuildDate: resolvedBuildDate,
		Dirty:     resolvedDirty,
		GoVersion: resolvedGoVersion,
	}
}

func normalizeVersion(raw string) string {
	v := strings.TrimSpace(raw)
	if len(v) > 1 && v[0] == 'v' && v[1] >= '0' && v[1] <= '9' {
		return v[1:]
	}
	return v
}
