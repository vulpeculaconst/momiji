// Package vocab implements the Vocabulary vertical slice (domain models,
// service, DTOs, and Huma HTTP handlers for /api/v1/vocab).
// The model and API are intentionally vendor-agnostic (no external dictionary IDs).
package vocab

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/vulpeculaconst/momiji/pkg/richtext"
)

const (
	DefaultLocale = "en"
	DefaultLimit  = 50
	MinLimit      = 1
	MaxLimit      = 100

	MinJLPTLevel = 1
	MaxJLPTLevel = 5

	MaxQueryRunes    = 128
	MaxCursorLength  = 128
	MaxTagKeyRunes   = 64
	MaxTagValueRunes = 128

	MaxForms        = 20
	MaxReadings     = 20
	MaxSenses       = 40
	MaxGlosses      = 30
	MaxTags         = 50
	MaxLocales      = 16
	MaxTagCodes     = 20
	MaxFormRunes    = 128
	MaxReadingRunes = 128
	MaxGlossRunes   = 512
	MaxTagCodeRunes = 32
	MaxMnemonicLen  = 4000
	MaxUsageNoteLen = 8000
)

var (
	ErrNotFound      = errors.New("vocab: not found")
	ErrInvalidID     = errors.New("vocab: invalid public id")
	ErrInvalidCursor = errors.New("vocab: invalid pagination cursor")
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
		return "vocab: validation failed"
	}
	parts := make([]string, 0, len(e.Issues))
	for _, iss := range e.Issues {
		if iss.Field != "" {
			parts = append(parts, fmt.Sprintf("%s: %s", iss.Field, iss.Code))
		} else {
			parts = append(parts, iss.Code)
		}
	}
	return "vocab: validation failed: " + strings.Join(parts, "; ")
}

// SortBy defines ordering for vocabulary list queries.
type SortBy string

const (
	SortByRelevance SortBy = "relevance"
	SortByFrequency SortBy = "frequency"
	SortByJLPT      SortBy = "jlpt"
	SortByID        SortBy = "id"
)

func (s SortBy) IsValid() bool {
	switch s {
	case SortByRelevance, SortByFrequency, SortByJLPT, SortByID:
		return true
	default:
		return false
	}
}

func (s SortBy) DefaultOrder() SortOrder {
	switch s {
	case SortByJLPT:
		return SortOrderDesc
	case SortByFrequency, SortByID:
		return SortOrderAsc
	default:
		return ""
	}
}

// SortOrder defines direction for sortable vocab list queries.
type SortOrder string

const (
	SortOrderAsc  SortOrder = "asc"
	SortOrderDesc SortOrder = "desc"
)

func (o SortOrder) IsValid() bool {
	return o == SortOrderAsc || o == SortOrderDesc
}

// Form represents a written kanji/kana surface form of a vocabulary word.
type Form struct {
	Text         string
	IsPrimary    bool
	IsCommon     bool
	IsSearchOnly bool
	InfoTags     []string
	PriorityTags []string
	SortOrder    int
}

// Reading represents a kana reading of a vocabulary word.
type Reading struct {
	Text           string
	IsPrimary      bool
	IsCommon       bool
	IsSearchOnly   bool
	NoKanji        bool
	InfoTags       []string
	PriorityTags   []string
	AppliesToForms []string
	SortOrder      int
}

// Gloss represents a single localized meaning within a sense.
type Gloss struct {
	Text      string
	IsExpl    bool
	SortOrder int
}

// Sense represents an ordered semantic sense with grammar metadata and localized glosses.
type Sense struct {
	SortOrder         int
	POS               []string
	Misc              []string
	Field             []string
	Dialect           []string
	AppliesToForms    []string
	AppliesToReadings []string
	ResolvedLocale    string
	Glosses           []Gloss
	GlossesByLocale   map[string][]Gloss
}

// Translation holds locale-specific mnemonics and usage notes for a vocabulary word.
type Translation struct {
	Locale          string
	MeaningMnemonic *richtext.Document
	ReadingMnemonic *richtext.Document
	UsageNote       *richtext.Document
}

// KanjiRef summarizes a constituent canonical kanji linked to a vocabulary word.
type KanjiRef struct {
	ID             string
	Character      string
	StrokeCount    int
	JLPTLevel      *int
	JoyoGrade      *int
	PrimaryMeaning string
	InPrimaryForm  bool
	SortOrder      int
}

// Tag is a key-value metadata tag attached to a lexicon entry.
type Tag struct {
	Key   string
	Value string
}

// ListItem is the pure domain summary of a vocabulary entry in list responses.
type ListItem struct {
	ID             string
	DisplayForm    string
	PrimaryReading string
	IsCommon       bool
	UsuallyKana    bool
	FrequencyRank  *int
	JLPTLevel      *int
	ResolvedLocale string
	PrimaryGlosses []string
	POS            []string
	KanjiForms     []string
	Tags           []Tag
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// Vocab is the full pure domain monograph of a vocabulary entry.
type Vocab struct {
	ID              string
	DisplayForm     string
	PrimaryReading  string
	IsCommon        bool
	UsuallyKana     bool
	FrequencyRank   *int
	JLPTLevel       *int
	Forms           []Form
	Readings        []Reading
	Senses          []Sense
	Kanji           []KanjiRef
	ResolvedLocale  string
	MeaningMnemonic *richtext.Document
	ReadingMnemonic *richtext.Document
	UsageNote       *richtext.Document
	Translations    map[string]Translation
	Tags            []Tag
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// ListFilter configures filtered vocabulary listing and search.
type ListFilter struct {
	Locale     string
	Query      string
	CommonOnly bool
	POS        []string
	JLPTLevels []int
	KanjiID    string
	TagKey     *string
	TagValue   *string
	Sort       SortBy
	Order      SortOrder
	Limit      int
	Cursor     string
}

// ListResult holds a page of vocabulary list items.
type ListResult struct {
	Items      []ListItem
	Total      int
	NextCursor string
}

// FormInput is the write payload for a written form.
type FormInput struct {
	Text         string
	IsPrimary    bool
	IsCommon     bool
	IsSearchOnly bool
	InfoTags     []string
	PriorityTags []string
}

// ReadingInput is the write payload for a kana reading.
type ReadingInput struct {
	Text           string
	IsPrimary      bool
	IsCommon       bool
	IsSearchOnly   bool
	NoKanji        bool
	InfoTags       []string
	PriorityTags   []string
	AppliesToForms []string
}

// GlossInput is the write payload for a localized gloss.
type GlossInput struct {
	Text   string
	IsExpl bool
}

// SenseInput is the write payload for a sense.
type SenseInput struct {
	POS               []string
	Misc              []string
	Field             []string
	Dialect           []string
	AppliesToForms    []string
	AppliesToReadings []string
	Glosses           map[string][]GlossInput
}

// TranslationInput is the write payload for a locale's mnemonics and usage note.
type TranslationInput struct {
	MeaningMnemonic *richtext.Document
	ReadingMnemonic *richtext.Document
	UsageNote       *richtext.Document
}

// CreateInput holds all inputs for creating a canonical vocabulary entry.
type CreateInput struct {
	Forms         []FormInput
	Readings      []ReadingInput
	Senses        []SenseInput
	Translations  map[string]TranslationInput
	Tags          []Tag
	IsCommon      bool
	UsuallyKana   *bool
	FrequencyRank *int
	JLPTLevel     *int
}

// PatchField distinguishes omitted vs explicit null vs concrete value.
type PatchField[T any] struct {
	Set   bool
	Null  bool
	Value T
}

// PatchInput holds partial updates for an existing vocabulary entry.
type PatchInput struct {
	Forms         *[]FormInput
	Readings      *[]ReadingInput
	Senses        *[]SenseInput
	Translations  *map[string]TranslationInput
	Tags          *[]Tag
	IsCommon      *bool
	UsuallyKana   *bool
	FrequencyRank PatchField[int]
	JLPTLevel     PatchField[int]
}
