// Package lexiconsync implements source fetching, parsing, and synchronization
// for Momiji's canonical radical and kanji lexicon.
package lexiconsync

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	pkgjobs "github.com/vulpeculaconst/momiji/pkg/jobs"
)

const (
	// JobTypeLexiconSync is the job type identifier for lexicon synchronization runs.
	JobTypeLexiconSync = "lexicon.sync"

	// SourceKeyKanjidic2 identifies the KANJIDIC2 dictionary source.
	SourceKeyKanjidic2 = "kanjidic2"
	// SourceKeyKradfile identifies the KRADFILE decomposition source.
	SourceKeyKradfile = "kradfile"
	// SourceKeyRadicalsBuiltin identifies the embedded curated radical catalog.
	SourceKeyRadicalsBuiltin = "radicals_builtin"
	// SourceKeyJMdict identifies the optional EDRDG JMdict German gloss source.
	SourceKeyJMdict = "jmdict"
	// SourceKeyJMdictVocab identifies JMdict vocabulary sync state & scope metadata.
	SourceKeyJMdictVocab = "jmdict_vocab"
	// SourceKeyJMdictFurigana identifies the optional JmdictFurigana alignment dataset.
	SourceKeyJMdictFurigana = "jmdict_furigana"
	// SourceKeyKanjiDEOverlay identifies an optional curated German kanji gloss overlay.
	SourceKeyKanjiDEOverlay = "kanji_de_overlay"
	// SourceKeyKanjiVG identifies the KanjiVG stroke order SVG dataset.
	SourceKeyKanjiVG = "kanjivg"
	// SourceKeyWaDoku identifies the optional WaDoku Japanese-German dictionary dataset.
	SourceKeyWaDoku = "wadoku"
)

// Scope selects which subset of kanji entries to import during synchronization.
type Scope string

const (
	ScopeJoyo     Scope = "joyo"
	ScopeStandard Scope = "standard"
	ScopeAll      Scope = "all"
)

// IsValid reports whether s is a supported sync scope.
func (s Scope) IsValid() bool {
	switch s {
	case ScopeJoyo, ScopeStandard, ScopeAll:
		return true
	default:
		return false
	}
}

// VocabScope selects which subset of JMdict vocabulary entries to import.
type VocabScope string

const (
	VocabScopeNone   VocabScope = "none"
	VocabScopeCommon VocabScope = "common"
	VocabScopeAll    VocabScope = "all"
)

// IsValid reports whether s is a supported vocabulary sync scope.
func (s VocabScope) IsValid() bool {
	switch s {
	case VocabScopeNone, VocabScopeCommon, VocabScopeAll:
		return true
	default:
		return false
	}
}

// MergeMode selects how synced lexicon data interacts with existing entries.
type MergeMode string

const (
	MergeModeMerge     MergeMode = "merge"
	MergeModeOverwrite MergeMode = "overwrite"
)

// IsValid reports whether m is a supported merge mode.
func (m MergeMode) IsValid() bool {
	switch m {
	case MergeModeMerge, MergeModeOverwrite:
		return true
	default:
		return false
	}
}

// SourceMode identifies whether sources were loaded remotely or from a local directory.
type SourceMode string

const (
	SourceModeRemote SourceMode = "remote"
	SourceModeLocal  SourceMode = "local"
)

// IsValid reports whether m is a supported source mode.
func (m SourceMode) IsValid() bool {
	switch m {
	case SourceModeRemote, SourceModeLocal:
		return true
	default:
		return false
	}
}

// SyncRun represents a persisted lexicon sync job execution.
type SyncRun = pkgjobs.Run

// SyncOptions configures a lexicon sync invocation.
type SyncOptions struct {
	Scope      Scope
	VocabScope VocabScope
	MergeMode  MergeMode
	Force      bool
}

// SyncParams captures normalized, non-sensitive sync parameters stored with a job run.
type SyncParams struct {
	SourceMode SourceMode
	Scope      Scope
	VocabScope VocabScope
	MergeMode  MergeMode
	Force      bool
}

// SyncResult summarizes the outcome and mutations performed during a lexicon sync run.
type SyncResult struct {
	RadicalsCreated        int
	RadicalsUpdated        int
	KanjiCreated           int
	KanjiUpdated           int
	ComponentsLinked       int
	GermanMeaningsLinked   int
	KanjiStrokesLinked     int
	VocabCreated           int
	VocabUpdated           int
	VocabKanjiLinked       int
	VocabFuriganaAligned   int
	VocabFuriganaHeuristic int
	SkippedUnchanged       bool
}

// SourceConfig specifies where external lexicon files are loaded from.
type SourceConfig struct {
	SourceDir              string
	KanjidicURL            string
	KradfileURL            string
	JMdictURL              string
	JMdictFuriganaURL      string
	KanjiDEURL             string
	KanjiVGURL             string
	WaDokuURL              string
	AllowUnverifiedGlosses bool
	UserAgent              string
}

// CachedSource holds previously recorded source cache metadata from the database.
type CachedSource struct {
	Key          string
	SourceURL    string
	ETag         string
	LastModified string
	SHA256       string
	MetadataJSON string
	SyncedAt     time.Time
}

// FetchedSource holds the result of loading one external lexicon source.
type FetchedSource struct {
	Key          string
	URL          string
	ETag         string
	LastModified string
	SHA256       string
	NotModified  bool
	Data         []byte
}

// SourceLoader loads KANJIDIC2 and KRADFILE payloads from local disk or remote HTTPS.
type SourceLoader interface {
	Load(ctx context.Context, cfg SourceConfig, prev map[string]CachedSource, force bool) (map[string]FetchedSource, error)
}

// Attribution describes licensing and provenance metadata for a lexicon data source.
type Attribution struct {
	Key         string
	Name        string
	Holder      string
	License     string
	LicenseURL  string
	SourceURL   string
	Notice      string
	Adaptations []string
	Active      bool
	SyncedAt    *time.Time
}

// ParsedRadical represents one curated Kangxi radical or positional variant from the embedded catalog.
type ParsedRadical struct {
	Slug          string
	Character     string
	KangxiNumber  *int
	CanonicalSlug string
	StrokeCount   int
	Names         map[string]string
	Positions     []string
	OriginKanji   string
}

// ParsedKanji represents a single kanji entry parsed from KANJIDIC2.
type ParsedKanji struct {
	Character     string
	StrokeCount   int
	KangxiNumber  *int
	JLPTLevel     *int
	JoyoGrade     *int
	IsJinmeiyo    bool
	FrequencyRank *int
	Readings      []ParsedReading
	Meanings      []ParsedMeaning
}

// ParsedReading represents a normalized reading extracted from KANJIDIC2.
type ParsedReading struct {
	Type      string
	Reading   string
	Okurigana string
	IsPrimary bool
	IsJoyo    bool
	SortOrder int
}

// ParsedMeaning represents a normalized localized meaning extracted from KANJIDIC2.
type ParsedMeaning struct {
	Locale    string
	Text      string
	IsPrimary bool
	SortOrder int
}

// ParsedVocabForm represents a single kanji/written form extracted from JMdict.
type ParsedVocabForm struct {
	Form         string
	IsPrimary    bool
	IsCommon     bool
	IsSearchOnly bool
	InfoTags     []string
	PriorityTags []string
	SortOrder    int
}

// ParsedVocabReading represents a single kana reading extracted from JMdict.
type ParsedVocabReading struct {
	Reading        string
	IsPrimary      bool
	IsCommon       bool
	IsSearchOnly   bool
	NoKanji        bool
	InfoTags       []string
	PriorityTags   []string
	AppliesToForms []string
	SortOrder      int
}

// ParsedVocabGloss represents a single localized gloss within a JMdict sense.
type ParsedVocabGloss struct {
	Locale    string
	Gloss     string
	GlossNorm string
	IsExpl    bool
	SortOrder int
}

// ParsedVocabTag represents a sense-level POS/misc/field/dialect code.
type ParsedVocabTag struct {
	Kind      string
	Code      string
	SortOrder int
}

// ParsedVocabSense represents an ordered sense extracted from JMdict.
type ParsedVocabSense struct {
	SortOrder         int
	Glosses           []ParsedVocabGloss
	Tags              []ParsedVocabTag
	AppliesToForms    []string
	AppliesToReadings []string
}

// ParsedVocab represents a single vocabulary entry streamed from JMdict.
type ParsedVocab struct {
	ExternalID     string
	DisplayForm    string
	PrimaryReading string
	IsCommon       bool
	UsuallyKana    bool
	FrequencyRank  *int
	POSMask        int64
	Forms          []ParsedVocabForm
	Readings       []ParsedVocabReading
	Senses         []ParsedVocabSense
}

var (
	// ErrAlreadyRunning indicates a lexicon sync job is already active.
	ErrAlreadyRunning = errors.New("lexiconsync: sync job already running")
	// ErrJobsAPIDisabled indicates the jobs/sync HTTP endpoints are disabled by configuration.
	ErrJobsAPIDisabled = errors.New("lexiconsync: jobs api is disabled")
)

// ValidationIssue describes a single domain validation failure.
type ValidationIssue struct {
	Field  string
	Code   string
	Params map[string]any
}

// ValidationError carries one or more domain validation issues.
type ValidationError struct {
	Issues []ValidationIssue
}

func (e *ValidationError) Error() string {
	if e == nil || len(e.Issues) == 0 {
		return "lexiconsync: validation failed"
	}
	parts := make([]string, 0, len(e.Issues))
	for _, iss := range e.Issues {
		if iss.Field != "" {
			parts = append(parts, fmt.Sprintf("%s: %s", iss.Field, iss.Code))
		} else {
			parts = append(parts, iss.Code)
		}
	}
	return "lexiconsync: validation failed: " + strings.Join(parts, "; ")
}
