// Package kanji implements the Kanji vertical slice (domain models, service,
// DTOs, and Huma HTTP handlers).
package kanji

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/vulpeculaconst/momiji/pkg/richtext"
)

const (
	// DefaultLocale is the fallback locale when none is requested.
	DefaultLocale = "en"

	// MinStrokeCount is the minimum allowed stroke count for a kanji.
	MinStrokeCount = 1
	// MaxStrokeCount is the maximum allowed stroke count for a kanji.
	MaxStrokeCount = 64

	// MinJLPTLevel is the hardest JLPT level (N1 = 1).
	MinJLPTLevel = 1
	// MaxJLPTLevel is the easiest JLPT level (N5 = 5).
	MaxJLPTLevel = 5

	// MinJoyoGrade is the lowest Joyo school grade (grade 1).
	MinJoyoGrade = 1
	// MaxJoyoGrade is the highest Joyo school grade (secondary = 8).
	MaxJoyoGrade = 8

	// MinFrequencyRank is the minimum valid frequency rank (1 = most frequent).
	MinFrequencyRank = 1

	// DefaultLimit is the default page size for kanji listing.
	DefaultLimit = 50
	// MinLimit is the minimum allowed page size for kanji listing.
	MinLimit = 1
	// MaxLimit is the maximum allowed page size for kanji listing.
	MaxLimit = 100

	// MaxTagKeyRunes is the maximum rune length of a tag key.
	MaxTagKeyRunes = 64
	// MaxTagValueRunes is the maximum rune length of a tag value.
	MaxTagValueRunes = 128
)

var (
	// ErrNotFound indicates the requested kanji does not exist.
	ErrNotFound = errors.New("kanji: not found")
	// ErrInvalidID indicates a provided kanji public ID is syntactically invalid.
	ErrInvalidID = errors.New("kanji: invalid public id")
	// ErrCharacterConflict indicates a kanji with the same character already exists.
	ErrCharacterConflict = errors.New("kanji: character already exists")
	// ErrKangxiRadicalNotFound indicates the referenced Kangxi radical does not exist.
	ErrKangxiRadicalNotFound = errors.New("kanji: kangxi radical not found")
	// ErrComponentNotFound indicates a referenced component lexicon entry does not exist.
	ErrComponentNotFound = errors.New("kanji: component not found")
	// ErrSelfComponent indicates a kanji attempted to reference itself as a component.
	ErrSelfComponent = errors.New("kanji: cannot reference itself as a component")
	// ErrComponentCycle indicates a component update would introduce a cycle in the kanji DAG.
	ErrComponentCycle = errors.New("kanji: component cycle detected")
	// ErrInUse indicates the kanji cannot be deleted because another lexicon entry references it.
	ErrInUse = errors.New("kanji: in use by another lexicon entry")
	// ErrInvalidCursor indicates a pagination cursor is malformed or mismatched with the sort order.
	ErrInvalidCursor = errors.New("kanji: invalid pagination cursor")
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
		return "kanji: validation failed"
	}
	parts := make([]string, 0, len(e.Issues))
	for _, iss := range e.Issues {
		if iss.Field != "" {
			parts = append(parts, fmt.Sprintf("%s: %s", iss.Field, iss.Code))
		} else {
			parts = append(parts, iss.Code)
		}
	}
	return "kanji: validation failed: " + strings.Join(parts, "; ")
}

// EntryKind classifies a polymorphic lexicon_entries record.
type EntryKind string

const (
	EntryKindRadical EntryKind = "radical"
	EntryKindKanji   EntryKind = "kanji"
)

// CompositionType classifies a kanji under the Rikusho (六書) typology.
type CompositionType string

const (
	CompositionPictograph        CompositionType = "pictograph"
	CompositionIdeograph         CompositionType = "ideograph"
	CompositionCompoundIdeograph CompositionType = "compound_ideograph"
	CompositionPhonoSemantic     CompositionType = "phono_semantic"
	CompositionDerivative        CompositionType = "derivative"
	CompositionBorrowing         CompositionType = "borrowing"
)

// IsValid reports whether c is a supported composition type.
func (c CompositionType) IsValid() bool {
	switch c {
	case CompositionPictograph,
		CompositionIdeograph,
		CompositionCompoundIdeograph,
		CompositionPhonoSemantic,
		CompositionDerivative,
		CompositionBorrowing:
		return true
	default:
		return false
	}
}

// ComponentRole classifies how a component participates in a kanji's structure.
type ComponentRole string

const (
	ComponentRoleSemantic  ComponentRole = "semantic"
	ComponentRolePhonetic  ComponentRole = "phonetic"
	ComponentRoleComponent ComponentRole = "component"
)

// IsValid reports whether r is a supported component role.
func (r ComponentRole) IsValid() bool {
	switch r {
	case ComponentRoleSemantic, ComponentRolePhonetic, ComponentRoleComponent:
		return true
	default:
		return false
	}
}

// ComponentPosition classifies the structural position of a component within a kanji.
type ComponentPosition string

const (
	PositionHen     ComponentPosition = "hen"
	PositionTsukuri ComponentPosition = "tsukuri"
	PositionKanmuri ComponentPosition = "kanmuri"
	PositionAshi    ComponentPosition = "ashi"
	PositionTare    ComponentPosition = "tare"
	PositionNyou    ComponentPosition = "nyou"
	PositionKamae   ComponentPosition = "kamae"
	PositionInside  ComponentPosition = "inside"
)

// IsValid reports whether p is a supported component position.
func (p ComponentPosition) IsValid() bool {
	switch p {
	case PositionHen,
		PositionTsukuri,
		PositionKanmuri,
		PositionAshi,
		PositionTare,
		PositionNyou,
		PositionKamae,
		PositionInside:
		return true
	default:
		return false
	}
}

// ReadingType classifies a kanji reading.
type ReadingType string

const (
	ReadingTypeOn     ReadingType = "on"
	ReadingTypeKun    ReadingType = "kun"
	ReadingTypeNanori ReadingType = "nanori"
)

// IsValid reports whether rt is a supported reading type.
func (rt ReadingType) IsValid() bool {
	switch rt {
	case ReadingTypeOn, ReadingTypeKun, ReadingTypeNanori:
		return true
	default:
		return false
	}
}

// SortBy defines the ordering for kanji list queries.
type SortBy string

const (
	SortByRelevance SortBy = "relevance"
	SortByFrequency SortBy = "frequency"
	SortByStrokes   SortBy = "strokes"
	SortByJLPT      SortBy = "jlpt"
	SortByID        SortBy = "id"
)

// IsValid reports whether s is a supported kanji list sort order.
func (s SortBy) IsValid() bool {
	switch s {
	case SortByRelevance, SortByFrequency, SortByStrokes, SortByJLPT, SortByID:
		return true
	default:
		return false
	}
}

// SortOrder defines the sort direction for kanji list queries.
type SortOrder string

const (
	SortOrderAsc  SortOrder = "asc"
	SortOrderDesc SortOrder = "desc"
)

// IsValid reports whether o is a supported sort direction.
func (o SortOrder) IsValid() bool {
	return o == SortOrderAsc || o == SortOrderDesc
}

// DefaultOrder returns the natural default sort direction for s.
// Relevance always ranks best-first and returns an empty SortOrder.
func (s SortBy) DefaultOrder() SortOrder {
	switch s {
	case SortByJLPT:
		return SortOrderDesc
	case SortByFrequency, SortByStrokes, SortByID:
		return SortOrderAsc
	default:
		return ""
	}
}

// Reading represents a single on'yomi, kun'yomi, or nanori reading of a kanji.
type Reading struct {
	Type      ReadingType
	Reading   string
	Okurigana string
	IsPrimary bool
	IsJoyo    bool
	SortOrder int
}

// Meaning represents a localized meaning of a kanji.
type Meaning struct {
	Text      string
	IsPrimary bool
	SortOrder int
}

// Translation bundles a kanji's meanings and study notes for a single locale.
type Translation struct {
	Locale          string
	Meanings        []Meaning
	MeaningMnemonic *richtext.Document
	ReadingMnemonic *richtext.Document
	EtymologyNote   *richtext.Document
}

// Tag is a key-value metadata tag attached to a lexicon entry.
type Tag struct {
	Key   string
	Value string
}

// KangxiRadicalRef is a resolved summary of a kanji's traditional Kangxi radical.
type KangxiRadicalRef struct {
	ID           string
	Slug         string
	Character    *string
	KangxiNumber *int
	Name         string
}

// DerivedRadicalRef is a resolved summary of a radical whose origin is this kanji.
type DerivedRadicalRef struct {
	ID        string
	Slug      string
	Character *string
	Name      string
}

// ComponentRef is a resolved component (radical or kanji) in a kanji's decomposition.
type ComponentRef struct {
	ComponentID string
	Kind        EntryKind
	Character   *string
	Slug        *string
	DisplayName string
	Role        ComponentRole
	Position    *ComponentPosition
	SortOrder   int
}

// KanjiListItem is the pure domain representation of a kanji in list responses.
type KanjiListItem struct {
	ID              string
	Character       string
	Codepoint       string
	StrokeCount     int
	KangxiRadicalID *string
	JLPTLevel       *int
	JoyoGrade       *int
	FrequencyRank   *int
	CompositionType *CompositionType
	ResolvedLocale  string
	Meanings        []Meaning
	Readings        []Reading
	Tags            []Tag
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// Kanji is the full pure domain representation of a kanji detail record.
type Kanji struct {
	ID               string
	Character        string
	Codepoint        string
	StrokeCount      int
	KangxiRadical    *KangxiRadicalRef
	DerivedRadicals  []DerivedRadicalRef
	JLPTLevel        *int
	JoyoGrade        *int
	FrequencyRank    *int
	CompositionType  *CompositionType
	Readings         []Reading
	Components       []ComponentRef
	ResolvedLocale   string
	Meanings         []Meaning
	MeaningMnemonic  *richtext.Document
	ReadingMnemonic  *richtext.Document
	EtymologyNote    *richtext.Document
	Translations     map[string]Translation
	Tags             []Tag
	StrokePaths      []string
	UsedInKanjiCount int
	UsedInVocabCount int
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// ListFilter specifies filter, sort, locale, and pagination options for listing kanji.
type ListFilter struct {
	Locale          string
	Query           string
	Character       string
	RadicalID       string
	ComponentID     string
	PhoneticID      string
	JLPTLevels      []int
	JoyoGrade       *int
	MinStrokes      *int
	MaxStrokes      *int
	CompositionType *CompositionType
	TagKey          *string
	TagValue        *string
	Sort            SortBy
	Order           SortOrder
	Limit           int
	Cursor          string
}

// ListResult holds a page of kanji list items along with the total count and next cursor.
type ListResult struct {
	Items      []KanjiListItem
	Total      int
	NextCursor string
}

// ComponentInput specifies a component edge when creating or patching a kanji.
type ComponentInput struct {
	ComponentID string
	Role        ComponentRole
	Position    *ComponentPosition
	SortOrder   int
}

// TranslationInput specifies a locale's meanings and mnemonics when creating or patching a kanji.
type TranslationInput struct {
	Meanings        []Meaning
	MeaningMnemonic *richtext.Document
	ReadingMnemonic *richtext.Document
	EtymologyNote   *richtext.Document
}

// CreateInput holds all domain inputs required to create a new kanji.
type CreateInput struct {
	Character       string
	StrokeCount     int
	KangxiRadicalID *string
	JLPTLevel       *int
	JoyoGrade       *int
	FrequencyRank   *int
	CompositionType *CompositionType
	Readings        []Reading
	Components      []ComponentInput
	Translations    map[string]TranslationInput
	Tags            []Tag
}

// PatchField distinguishes an omitted field from an explicit null or concrete value in partial updates.
type PatchField[T any] struct {
	Set   bool
	Null  bool
	Value T
}

// PatchInput holds optional partial updates for an existing kanji.
type PatchInput struct {
	Character       *string
	StrokeCount     *int
	KangxiRadicalID PatchField[string]
	JLPTLevel       PatchField[int]
	JoyoGrade       PatchField[int]
	FrequencyRank   PatchField[int]
	CompositionType PatchField[CompositionType]
	Readings        *[]Reading
	Components      *[]ComponentInput
	Translations    *map[string]TranslationInput
	Tags            *[]Tag
}
