// Package radicals implements the 3-layer vertical slice for kanji radicals
// and structural components.
package radicals

import (
	"errors"
	"fmt"
	"time"

	"github.com/vulpeculaconst/momiji/pkg/richtext"
)

const (
	// DefaultLocale is the default content locale when none is requested.
	DefaultLocale = "en"

	// DefaultListLimit is the default page size for radical listing.
	DefaultListLimit = 50
	// MinListLimit is the minimum allowed page size for radical listing.
	MinListLimit = 1
	// MaxListLimit is the maximum allowed page size for radical listing.
	MaxListLimit = 100

	// MinSlugLength is the minimum allowed byte length for an ASCII kebab-case slug.
	MinSlugLength = 1
	// MaxSlugLength is the maximum allowed byte length for an ASCII kebab-case slug.
	MaxSlugLength = 64

	// MinKangxiNumber is the lowest valid Kangxi radical number.
	MinKangxiNumber = 1
	// MaxKangxiNumber is the highest valid Kangxi radical number.
	MaxKangxiNumber = 214

	// MinStrokeCount is the lowest valid radical stroke count.
	MinStrokeCount = 1
	// MaxStrokeCount is the highest valid radical stroke count.
	MaxStrokeCount = 32

	// MaxJapaneseNameRunes is the maximum allowed rune length for japaneseName.
	MaxJapaneseNameRunes = 128
	// MaxTranslationNameRunes is the maximum allowed rune length for a localized name.
	MaxTranslationNameRunes = 128
	// MaxMnemonicRunes is the maximum allowed rune length for a localized mnemonic.
	MaxMnemonicRunes = 4000

	// MinTagKeyRunes is the minimum allowed rune length for a trimmed tag key.
	MinTagKeyRunes = 1
	// MaxTagKeyRunes is the maximum allowed rune length for a trimmed tag key.
	MaxTagKeyRunes = 64
	// MaxTagValueRunes is the maximum allowed rune length for a trimmed tag value.
	MaxTagValueRunes = 128
)

// Position identifies a structural position where a radical commonly appears in kanji.
type Position string

const (
	PositionHen        Position = "hen"
	PositionTsukuri    Position = "tsukuri"
	PositionKanmuri    Position = "kanmuri"
	PositionAshi       Position = "ashi"
	PositionTare       Position = "tare"
	PositionNyou       Position = "nyou"
	PositionKamae      Position = "kamae"
	PositionStandalone Position = "standalone"
)

// IsValid reports whether p is one of the canonical radical positions.
func (p Position) IsValid() bool {
	switch p {
	case PositionHen, PositionTsukuri, PositionKanmuri, PositionAshi,
		PositionTare, PositionNyou, PositionKamae, PositionStandalone:
		return true
	default:
		return false
	}
}

// SortBy defines the ordering for radical list queries.
type SortBy string

const (
	SortByRelevance SortBy = "relevance"
	SortByKangxi    SortBy = "kangxi"
	SortByStrokes   SortBy = "strokes"
	SortByID        SortBy = "id"
)

// IsValid reports whether s is a supported radical list sort order.
func (s SortBy) IsValid() bool {
	switch s {
	case SortByRelevance, SortByKangxi, SortByStrokes, SortByID:
		return true
	default:
		return false
	}
}

// SortOrder defines the sort direction for radical list queries.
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
	case SortByKangxi, SortByStrokes, SortByID:
		return SortOrderAsc
	default:
		return ""
	}
}

var (
	// ErrNotFound indicates the target radical does not exist.
	ErrNotFound = errors.New("radicals: radical not found")
	// ErrSlugConflict indicates another radical already uses the requested slug.
	ErrSlugConflict = errors.New("radicals: slug already exists")
	// ErrCharacterConflict indicates another radical already uses the requested character.
	ErrCharacterConflict = errors.New("radicals: character already exists")
	// ErrCanonicalRadicalNotFound indicates the referenced canonical radical does not exist.
	ErrCanonicalRadicalNotFound = errors.New("radicals: canonical radical not found")
	// ErrOriginKanjiNotFound indicates the referenced origin kanji does not exist.
	ErrOriginKanjiNotFound = errors.New("radicals: origin kanji not found")
	// ErrCanonicalCycle indicates setting canonicalRadicalId would create a self-reference or cycle.
	ErrCanonicalCycle = errors.New("radicals: canonical radical reference creates a cycle")
	// ErrInUse indicates the radical cannot be deleted because other entries still reference it.
	ErrInUse = errors.New("radicals: radical is referenced by another entry")
	// ErrInvalidCursor indicates a pagination cursor is malformed.
	ErrInvalidCursor = errors.New("radicals: invalid pagination cursor")
	// ErrInvalidID indicates a radical public ID has invalid syntax.
	ErrInvalidID = errors.New("radicals: invalid radical id")
)

// ValidationIssue describes a single domain validation failure.
type ValidationIssue struct {
	Field  string
	Code   string
	Params map[string]any
}

// ValidationError aggregates one or more field-level validation failures.
type ValidationError struct {
	Issues []ValidationIssue
}

func (e *ValidationError) Error() string {
	if e == nil || len(e.Issues) == 0 {
		return "radicals: validation failed"
	}
	return fmt.Sprintf("radicals: validation failed (%d issues)", len(e.Issues))
}

// Translation holds localized content for a radical in one supported locale.
type Translation struct {
	Locale   string
	Name     string
	Mnemonic *richtext.Document
}

// Tag holds a key/value metadata tag attached to a lexicon entry.
type Tag struct {
	Key   string
	Value string
}

// OriginKanjiRef summarizes the kanji from which a radical derives.
type OriginKanjiRef struct {
	ID          string
	Character   string
	StrokeCount int
}

// RadicalVariant summarizes a variant radical pointing to a canonical radical.
type RadicalVariant struct {
	ID             string
	Slug           string
	Character      *string
	StrokeCount    int
	JapaneseName   string
	ResolvedLocale string
	Name           string
	Positions      []Position
}

// RadicalSummary is the list-view domain representation of a radical.
type RadicalSummary struct {
	ID                 string
	Slug               string
	Character          *string
	KangxiNumber       *int
	CanonicalRadicalID *string
	StrokeCount        int
	JapaneseName       string
	Positions          []Position
	ResolvedLocale     string
	Name               string
	Mnemonic           *richtext.Document
	Tags               []Tag
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

// Radical is the full detail domain representation of a radical.
type Radical struct {
	ID                 string
	Slug               string
	Character          *string
	KangxiNumber       *int
	CanonicalRadicalID *string
	StrokeCount        int
	JapaneseName       string
	Positions          []Position
	ResolvedLocale     string
	Name               string
	Mnemonic           *richtext.Document
	Translations       map[string]Translation
	OriginKanji        *OriginKanjiRef
	Variants           []RadicalVariant
	Tags               []Tag
	UsedInKanjiCount   int
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

// ListFilter specifies query filters and cursor pagination for listing radicals.
type ListFilter struct {
	Locale             string
	Q                  string
	KangxiNumber       *int
	KangxiOnly         bool
	Strokes            *int
	Position           *Position
	CanonicalRadicalID *string
	TagKey             *string
	TagValue           *string
	Sort               SortBy
	Order              SortOrder
	Limit              int
	Cursor             string
}

// ListResult holds a page of radicals plus total count and optional continuation cursor.
type ListResult struct {
	Items      []RadicalSummary
	Total      int
	NextCursor string
}

// CreateInput carries validated domain inputs for creating a radical.
type CreateInput struct {
	Slug               string
	Character          *string
	KangxiNumber       *int
	CanonicalRadicalID *string
	OriginKanjiID      *string
	StrokeCount        int
	JapaneseName       string
	Positions          []Position
	Translations       map[string]Translation
	Tags               []Tag
}

// PatchField distinguishes an omitted field from an explicit null or concrete value.
type PatchField[T any] struct {
	Set   bool
	Null  bool
	Value T
}

// PatchInput carries partial-update domain inputs for patching a radical.
type PatchInput struct {
	Slug               PatchField[string]
	Character          PatchField[string]
	KangxiNumber       PatchField[int]
	CanonicalRadicalID PatchField[string]
	OriginKanjiID      PatchField[string]
	StrokeCount        PatchField[int]
	JapaneseName       PatchField[string]
	Positions          PatchField[[]Position]
	Translations       PatchField[map[string]Translation]
	Tags               PatchField[[]Tag]
}
