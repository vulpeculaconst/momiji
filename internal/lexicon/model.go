// Package lexicon implements the unified lexicon read vertical slice
// (domain models, service, DTOs, and Huma HTTP handlers for /api/v1/lexicon/entries).
package lexicon

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

const (
	// DefaultLocale is the fallback locale when none is requested.
	DefaultLocale = "en"

	// DefaultLimit is the default page size for unified lexicon listing.
	DefaultLimit = 50
	// MinLimit is the minimum allowed page size.
	MinLimit = 1
	// MaxLimit is the maximum allowed page size.
	MaxLimit = 100

	// MinStrokeCount is the minimum allowed stroke count filter.
	MinStrokeCount = 1
	// MaxStrokeCount is the maximum allowed stroke count filter (kanji upper bound).
	MaxStrokeCount = 64
	// MaxRadicalStrokeCount is the maximum stroke count supported for radicals.
	MaxRadicalStrokeCount = 32

	// MaxQueryRunes is the maximum rune length accepted for unified search queries.
	MaxQueryRunes = 128

	// MaxCursorLength is the maximum byte length accepted for an opaque pagination cursor.
	MaxCursorLength = 128
)

// ErrInvalidCursor indicates a pagination cursor is malformed or mismatched with the sort order.
var ErrInvalidCursor = errors.New("lexicon: invalid pagination cursor")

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
		return "lexicon: validation failed"
	}
	parts := make([]string, 0, len(e.Issues))
	for _, iss := range e.Issues {
		if iss.Field != "" {
			parts = append(parts, fmt.Sprintf("%s: %s", iss.Field, iss.Code))
		} else {
			parts = append(parts, iss.Code)
		}
	}
	return "lexicon: validation failed: " + strings.Join(parts, "; ")
}

// EntryKind classifies a polymorphic lexicon_entries record.
type EntryKind string

const (
	EntryKindKanji   EntryKind = "kanji"
	EntryKindRadical EntryKind = "radical"
	EntryKindVocab   EntryKind = "vocab"
)

// IsValid reports whether k is a supported lexicon entry kind.
func (k EntryKind) IsValid() bool {
	return k == EntryKindKanji || k == EntryKindRadical || k == EntryKindVocab
}

// SortBy defines ordering for unified lexicon list queries.
type SortBy string

const (
	SortByRelevance SortBy = "relevance"
	SortByStrokes   SortBy = "strokes"
	SortByID        SortBy = "id"
)

// IsValid reports whether s is a supported unified lexicon sort order.
func (s SortBy) IsValid() bool {
	switch s {
	case SortByRelevance, SortByStrokes, SortByID:
		return true
	default:
		return false
	}
}

// DefaultOrder returns the natural default sort direction for s.
// Relevance always ranks best-first and returns an empty SortOrder.
func (s SortBy) DefaultOrder() SortOrder {
	switch s {
	case SortByStrokes, SortByID:
		return SortOrderAsc
	default:
		return ""
	}
}

// SortOrder defines the sort direction for unified lexicon list queries.
type SortOrder string

const (
	SortOrderAsc  SortOrder = "asc"
	SortOrderDesc SortOrder = "desc"
)

// IsValid reports whether o is a supported sort direction.
func (o SortOrder) IsValid() bool {
	return o == SortOrderAsc || o == SortOrderDesc
}

// ListFilter configures unified kanji + radical listing and search.
type ListFilter struct {
	Locale     string
	Kind       EntryKind
	Query      string
	MinStrokes *int
	MaxStrokes *int
	Sort       SortBy
	Order      SortOrder
	Limit      int
	Cursor     string
}

// Tag represents a key-value metadata tag attached to a lexicon entry.
type Tag struct {
	Key   string
	Value string
}

// KanjiReading represents a single on, kun, or nanori reading on a kanji entry.
type KanjiReading struct {
	Type      string
	Reading   string
	Okurigana string
	IsPrimary bool
	IsJoyo    bool
	SortOrder int
}

// KanjiMeaning represents a localized meaning on a kanji entry.
type KanjiMeaning struct {
	Text      string
	IsPrimary bool
	SortOrder int
}

// KanjiEntry holds the kanji-specific summary payload on a unified lexicon list item.
type KanjiEntry struct {
	Codepoint       string
	KangxiRadicalID *string
	JLPTLevel       *int
	JoyoGrade       *int
	FrequencyRank   *int
	CompositionType *string
	Meanings        []KanjiMeaning
	Readings        []KanjiReading
}

// RadicalEntry holds the radical-specific summary payload on a unified lexicon list item.
type RadicalEntry struct {
	Slug               string
	KangxiNumber       *int
	CanonicalRadicalID *string
	JapaneseName       string
	Positions          []string
	Name               string
	Mnemonic           string
}

// VocabEntry holds the vocab-specific summary payload on a unified lexicon list item.
type VocabEntry struct {
	DisplayForm    string
	PrimaryReading string
	IsCommon       bool
	UsuallyKana    bool
	FrequencyRank  *int
	JLPTLevel      *int
	PrimaryGlosses []string
	POS            []string
	KanjiForms     []string
}

// EntryListItem is a single kanji, radical, or vocab entry in a unified lexicon list response.
type EntryListItem struct {
	ID             string
	Kind           EntryKind
	Character      *string
	StrokeCount    int
	ResolvedLocale string
	Tags           []Tag
	Kanji          *KanjiEntry
	Radical        *RadicalEntry
	Vocab          *VocabEntry
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// ListResult holds a paginated page of unified lexicon entries plus kind counts.
type ListResult struct {
	Items        []EntryListItem
	Total        int
	KanjiTotal   int
	RadicalTotal int
	VocabTotal   int
	NextCursor   string
}
