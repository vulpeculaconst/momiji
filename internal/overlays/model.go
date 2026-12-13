// Package overlays implements the private per-user lexicon overlay vertical
// slice (domain models, service, DTOs, and Huma HTTP handlers).
package overlays

import (
	"time"
)

const (
	// DefaultLocale is the fallback locale when none is requested for entry previews.
	DefaultLocale = "en"

	// DefaultLimit is the default page size for overlay listing.
	DefaultLimit = 24
	// MinLimit is the minimum allowed page size for overlay listing.
	MinLimit = 1
	// MaxLimit is the maximum allowed page size for overlay listing.
	MaxLimit = 100

	// MaxQueryRunes is the maximum rune length of a search query.
	MaxQueryRunes = 128

	// MaxMeaningMnemonicRunes is the maximum rune length of a personal meaning mnemonic.
	MaxMeaningMnemonicRunes = 4000
	// MaxReadingMnemonicRunes is the maximum rune length of a personal reading mnemonic.
	MaxReadingMnemonicRunes = 4000
	// MaxPersonalNoteRunes is the maximum rune length of a personal study note.
	MaxPersonalNoteRunes = 8000

	// MaxSynonyms is the maximum number of custom synonyms per entry overlay.
	MaxSynonyms = 20
	// MaxSynonymRunes is the maximum rune length of a single custom synonym.
	MaxSynonymRunes = 80

	// MaxTags is the maximum number of personal tags per entry overlay.
	MaxTags = 20
	// MaxTagRunes is the maximum rune length of a single personal tag.
	MaxTagRunes = 48

	// MaxHiddenReadings is the maximum number of hidden readings per kanji overlay.
	MaxHiddenReadings = 50
	// MaxReadingRunes is the maximum rune length of a hidden reading stem.
	MaxReadingRunes = 64
	// MaxOkuriganaRunes is the maximum rune length of a hidden reading okurigana suffix.
	MaxOkuriganaRunes = 64

	// MaxLookupEntryIDs is the maximum number of entry IDs accepted in a badge lookup batch.
	MaxLookupEntryIDs = 100
)

// EntryKind classifies a canonical lexicon_entries record.
type EntryKind string

const (
	EntryKindKanji   EntryKind = "kanji"
	EntryKindRadical EntryKind = "radical"
)

// IsValid reports whether k is a supported lexicon entry kind.
func (k EntryKind) IsValid() bool {
	return k == EntryKindKanji || k == EntryKindRadical
}

// ReadingType classifies a kanji reading.
type ReadingType string

const (
	ReadingTypeOn     ReadingType = "on"
	ReadingTypeKun    ReadingType = "kun"
	ReadingTypeNanori ReadingType = "nanori"
)

// IsValid reports whether rt is a supported kanji reading type.
func (rt ReadingType) IsValid() bool {
	switch rt {
	case ReadingTypeOn, ReadingTypeKun, ReadingTypeNanori:
		return true
	default:
		return false
	}
}

// SortBy defines the ordering for overlay list queries.
type SortBy string

const (
	SortByUpdatedDesc SortBy = "updated_desc"
	SortByUpdatedAsc  SortBy = "updated_asc"
)

// IsValid reports whether s is a supported overlay list sort order.
func (s SortBy) IsValid() bool {
	return s == SortByUpdatedDesc || s == SortByUpdatedAsc
}

// HiddenReading identifies a hidden canonical reading on a kanji using its natural key.
type HiddenReading struct {
	Type      ReadingType
	Reading   string
	Okurigana string
}

// Overlay is the pure domain representation of a user's private overlay for a lexicon entry.
type Overlay struct {
	EntryID         string
	EntryKind       EntryKind
	Exists          bool
	MeaningMnemonic string
	ReadingMnemonic string
	PersonalNote    string
	Bookmarked      bool
	Synonyms        []string
	Tags            []string
	HiddenReadings  []HiddenReading
	CreatedAt       *time.Time
	UpdatedAt       *time.Time
}

// EntrySummary is a concise canonical preview of a kanji or radical attached to an overlay list item.
type EntrySummary struct {
	EntryID        string
	Kind           EntryKind
	Character      *string
	Slug           *string
	DisplayName    string
	PrimaryMeaning string
	StrokeCount    *int
	KangxiNumber   *int
	JLPTLevel      *int
	JoyoGrade      *int
	JapaneseName   *string
}

// OverlayListItem pairs a user's overlay with its canonical lexicon entry summary.
type OverlayListItem struct {
	Entry           EntrySummary
	MeaningMnemonic string
	ReadingMnemonic string
	PersonalNote    string
	Bookmarked      bool
	Synonyms        []string
	Tags            []string
	HiddenReadings  []HiddenReading
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// ListFilter specifies filter, sort, locale, and pagination options for listing overlays.
type ListFilter struct {
	Locale     string
	EntryKind  *EntryKind
	Bookmarked *bool
	Tag        string
	Query      string
	Sort       SortBy
	Limit      int
	Cursor     string
}

// ListResult holds a page of overlay list items along with the total count and next cursor.
type ListResult struct {
	Items      []OverlayListItem
	Total      int
	NextCursor string
}

// TagCount summarizes a distinct personal tag and how many entries carry it.
type TagCount struct {
	Tag   string
	Count int
}

// OverlayBadge summarizes lightweight overlay state for lexicon grid/index badges.
type OverlayBadge struct {
	EntryID            string
	Bookmarked         bool
	HasNote            bool
	HasMnemonic        bool
	SynonymCount       int
	HiddenReadingCount int
	Tags               []string
}

// PutInput carries the full replacement state for PUT /api/v1/me/overlays/{entryId}.
type PutInput struct {
	MeaningMnemonic string
	ReadingMnemonic string
	PersonalNote    string
	Bookmarked      bool
	Synonyms        []string
	Tags            []string
	HiddenReadings  []HiddenReading
}

// PatchInput carries optional partial updates for PATCH /api/v1/me/overlays/{entryId}.
type PatchInput struct {
	HasMeaningMnemonic bool
	MeaningMnemonic    string
	HasReadingMnemonic bool
	ReadingMnemonic    string
	HasPersonalNote    bool
	PersonalNote       string
	HasBookmarked      bool
	Bookmarked         bool
	HasCustomSynonyms  bool
	CustomSynonyms     []string
	HasTags            bool
	Tags               []string
	HasHiddenReadings  bool
	HiddenReadings     []HiddenReading
}
