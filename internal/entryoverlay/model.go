// Package entryoverlay defines pure-Go domain models, validation, and
// deterministic Base -> Deck overlay resolution for kanji, radical, and vocab entries.
package entryoverlay

import (
	"fmt"
	"strings"

	"github.com/vulpeculaconst/momiji/pkg/richtext"
)

const (
	// MaxSynonyms is the maximum number of custom synonyms per overlay.
	MaxSynonyms = 20
	// MaxSynonymRunes is the maximum rune length of a single custom synonym.
	MaxSynonymRunes = 80

	// MaxReadingRules is the maximum number of reading rules per overlay.
	MaxReadingRules = 50
	// MaxCustomReadings is the maximum number of custom readings per overlay.
	MaxCustomReadings = 20
	// MaxReadingRunes is the maximum rune length of a reading stem.
	MaxReadingRunes = 64
	// MaxOkuriganaRunes is the maximum rune length of an okurigana suffix.
	MaxOkuriganaRunes = 64

	// MaxMeaningRules is the maximum number of meaning rules per overlay.
	MaxMeaningRules = 200
	// MaxMeaningNormRunes is the maximum rune length of a normalized meaning rule key.
	MaxMeaningNormRunes = 256

	// MaxMeaningMnemonicRunes is the maximum rune length of a meaning mnemonic.
	MaxMeaningMnemonicRunes = 4000
	// MaxReadingMnemonicRunes is the maximum rune length of a reading mnemonic.
	MaxReadingMnemonicRunes = 4000
	// MaxNoteRunes is the maximum rune length of a deck or personal study note.
	MaxNoteRunes = 8000
)

// SelectionMode controls whether rule keys act as a denylist or an allowlist.
type SelectionMode string

const (
	SelectionAllExceptHidden SelectionMode = "all_except_hidden"
	SelectionSelectedOnly    SelectionMode = "selected_only"
)

// Valid reports whether m is a supported selection mode.
func (m SelectionMode) Valid() bool {
	return m == SelectionAllExceptHidden || m == SelectionSelectedOnly
}

// ReadingType classifies a kanji or vocabulary reading.
type ReadingType string

const (
	ReadingTypeOn     ReadingType = "on"
	ReadingTypeKun    ReadingType = "kun"
	ReadingTypeNanori ReadingType = "nanori"
	ReadingTypeVocab  ReadingType = "vocab"
)

// Valid reports whether rt is a supported reading type.
func (rt ReadingType) Valid() bool {
	switch rt {
	case ReadingTypeOn, ReadingTypeKun, ReadingTypeNanori, ReadingTypeVocab:
		return true
	default:
		return false
	}
}

// EntryKind classifies a canonical lexicon entry.
type EntryKind string

const (
	EntryKindKanji   EntryKind = "kanji"
	EntryKindRadical EntryKind = "radical"
	EntryKindVocab   EntryKind = "vocab"
)

// Valid reports whether k is a supported entry kind.
func (k EntryKind) Valid() bool {
	return k == EntryKindKanji || k == EntryKindRadical || k == EntryKindVocab
}

// OverlaySource identifies which layer contributed an effective reading, meaning, or mnemonic.
type OverlaySource string

const (
	SourceBase       OverlaySource = "base"
	SourceCollection OverlaySource = "collection"
)

// ReadingKey identifies a canonical reading by its natural identity.
type ReadingKey struct {
	ReadingType ReadingType
	Reading     string
	Okurigana   string
}

// CustomReading defines an overlay-added reading (for example, a -masu stem with okurigana).
type CustomReading struct {
	ReadingType ReadingType
	Reading     string
	Okurigana   string
	IsPrimary   bool
	SortOrder   int
}

// MeaningRule identifies a canonical meaning by locale and normalized lowercase text.
type MeaningRule struct {
	Locale      string
	MeaningNorm string
}

// ContentOverlay captures either a collection item's overlay or a user's personal overlay.
type ContentOverlay struct {
	ReadingSelectionMode SelectionMode
	ReadingRules         []ReadingKey
	CustomReadings       []CustomReading
	MeaningSelectionMode SelectionMode
	MeaningRules         []MeaningRule
	Synonyms             []string
	MeaningMnemonic      *richtext.Document
	ReadingMnemonic      *richtext.Document
	Note                 *richtext.Document
}

// IsEmpty reports whether overlay carries no customizations beyond defaults.
func (o ContentOverlay) IsEmpty() bool {
	rMode := o.ReadingSelectionMode
	if rMode == "" {
		rMode = SelectionAllExceptHidden
	}
	mMode := o.MeaningSelectionMode
	if mMode == "" {
		mMode = SelectionAllExceptHidden
	}
	return rMode == SelectionAllExceptHidden &&
		mMode == SelectionAllExceptHidden &&
		len(o.ReadingRules) == 0 &&
		len(o.CustomReadings) == 0 &&
		len(o.MeaningRules) == 0 &&
		len(o.Synonyms) == 0 &&
		o.MeaningMnemonic == nil &&
		o.ReadingMnemonic == nil &&
		o.Note == nil
}

// CanonicalReading represents a base lexicon reading on a kanji entry.
type CanonicalReading struct {
	ReadingType ReadingType
	Reading     string
	Okurigana   string
	IsPrimary   bool
	IsJoyo      bool
	SortOrder   int
}

// CanonicalMeaning represents a base lexicon meaning on a kanji or radical entry.
type CanonicalMeaning struct {
	Locale    string
	Meaning   string
	IsPrimary bool
	SortOrder int
}

// CanonicalEntry carries the canonical lexicon baseline for validation and overlay merging.
type CanonicalEntry struct {
	Kind             EntryKind
	Readings         []CanonicalReading
	Meanings         []CanonicalMeaning
	MeaningMnemonic  *richtext.Document
	ReadingMnemonic  *richtext.Document
	MeaningMnemonics map[string]*richtext.Document
	ReadingMnemonics map[string]*richtext.Document
}

// EffectiveReading represents a resolved reading with attribution of its originating layer.
type EffectiveReading struct {
	ReadingType ReadingType
	Reading     string
	Okurigana   string
	IsPrimary   bool
	IsJoyo      bool
	SortOrder   int
	Source      OverlaySource
}

// EffectiveMeaning represents a resolved meaning or synonym with layer attribution.
type EffectiveMeaning struct {
	Locale    string
	Meaning   string
	IsPrimary bool
	SortOrder int
	Source    OverlaySource
}

// ValidationIssue describes a single field-level validation failure with machine-readable code.
type ValidationIssue struct {
	Field  string
	Code   string
	Params map[string]any
}

// ValidationError collects one or more ValidationIssues from NormalizeAndValidate.
type ValidationError struct {
	Issues []ValidationIssue
}

// Error implements error.
func (e *ValidationError) Error() string {
	if e == nil || len(e.Issues) == 0 {
		return "entryoverlay: validation failed"
	}
	parts := make([]string, 0, len(e.Issues))
	for _, iss := range e.Issues {
		if iss.Field != "" {
			parts = append(parts, fmt.Sprintf("%s: %s", iss.Field, iss.Code))
		} else {
			parts = append(parts, iss.Code)
		}
	}
	return "entryoverlay: validation failed (" + strings.Join(parts, "; ") + ")"
}
