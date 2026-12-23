// Package overlays implements the private per-user lexicon overlay vertical
// slice (domain models, service, DTOs, and Huma HTTP handlers).
package overlays

import (
	"time"

	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
	"github.com/vulpeculaconst/momiji/pkg/richtext"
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

	// MaxTags is the maximum number of personal tags per entry overlay.
	MaxTags = 20
	// MaxTagRunes is the maximum rune length of a single personal tag.
	MaxTagRunes = 48

	// MaxLookupEntryIDs is the maximum number of entry IDs accepted in a badge lookup batch.
	MaxLookupEntryIDs = 100
)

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

// Overlay is the pure domain representation of a user's private overlay for a lexicon entry.
type Overlay struct {
	EntryID    string
	EntryKind  entryoverlay.EntryKind
	Exists     bool
	Content    entryoverlay.ContentOverlay
	Bookmarked bool
	Tags       []string
	CreatedAt  *time.Time
	UpdatedAt  *time.Time
}

// VocabSummary holds vocabulary-specific preview fields attached to an overlay entry summary.
type VocabSummary struct {
	DisplayForm    string
	PrimaryReading string
	IsCommon       bool
	UsuallyKana    bool
	FrequencyRank  *int
	JLPTLevel      *int
}

// EntrySummary is a concise canonical preview of a kanji, radical, or vocab attached to an overlay list item.
type EntrySummary struct {
	EntryID        string
	Kind           entryoverlay.EntryKind
	Character      *string
	Slug           *string
	DisplayName    string
	PrimaryMeaning string
	StrokeCount    *int
	KangxiNumber   *int
	JLPTLevel      *int
	JoyoGrade      *int
	JapaneseName   *string
	Vocab          *VocabSummary
}

// OverlayListItem pairs a user's overlay with its canonical lexicon entry summary.
type OverlayListItem struct {
	Entry      EntrySummary
	Content    entryoverlay.ContentOverlay
	Bookmarked bool
	Tags       []string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// ListFilter specifies filter, sort, locale, and pagination options for listing overlays.
type ListFilter struct {
	Locale     string
	EntryKind  *entryoverlay.EntryKind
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
	EntryID              string
	Bookmarked           bool
	HasNote              bool
	HasMnemonic          bool
	ReadingSelectionMode entryoverlay.SelectionMode
	MeaningSelectionMode entryoverlay.SelectionMode
	SynonymCount         int
	ReadingRuleCount     int
	CustomReadingCount   int
	MeaningRuleCount     int
	Tags                 []string
}

// PutInput carries the full replacement state for PUT /api/v1/me/overlays/{entryId}.
type PutInput struct {
	Content    entryoverlay.ContentOverlay
	Bookmarked bool
	Tags       []string
}

// PatchInput carries optional partial updates for PATCH /api/v1/me/overlays/{entryId}.
type PatchInput struct {
	HasReadingSelectionMode bool
	ReadingSelectionMode    entryoverlay.SelectionMode
	HasReadingRules         bool
	ReadingRules            []entryoverlay.ReadingKey
	HasCustomReadings       bool
	CustomReadings          []entryoverlay.CustomReading
	HasMeaningSelectionMode bool
	MeaningSelectionMode    entryoverlay.SelectionMode
	HasMeaningRules         bool
	MeaningRules            []entryoverlay.MeaningRule
	HasSynonyms             bool
	Synonyms                []string
	HasMeaningMnemonic      bool
	MeaningMnemonic         *richtext.Document
	HasReadingMnemonic      bool
	ReadingMnemonic         *richtext.Document
	HasNote                 bool
	Note                    *richtext.Document
	HasBookmarked           bool
	Bookmarked              bool
	HasTags                 bool
	Tags                    []string
}
