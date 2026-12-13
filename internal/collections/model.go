// Package collections implements unified decks, 2-level courses with ordered units,
// effective-root ReBAC sharing, subscriptions, deep cloning, and component expansion.
package collections

import (
	"time"

	"github.com/vulpeculaconst/momiji/internal/authz"
)

const (
	DefaultLocale = "en"

	MaxOwnedRootCollectionsPerUser = 200
	MaxUnitsPerCourse              = 50
	MaxCollectionItems             = 2500
	MaxTotalItemsPerCourse         = 5000
	MaxBatchAddEntries             = 100
	MaxExpandedEntriesPerRequest   = 500
	MaxComponentDepth              = 10
	MaxCollectionMembers           = 100

	MaxTitleRunes       = 120
	MaxDescriptionRunes = 2000
	MaxItemNoteRunes    = 2000
	MaxQueryRunes       = 128

	DefaultCollectionsLimit      = 24
	MinLimit                     = 1
	MaxCollectionsLimit          = 100
	MaxCollectionsLimitWithUnits = 50
	DefaultItemsLimit            = 50
	MaxItemsLimit                = 200
)

// ListScope selects which collections to list.
type ListScope string

const (
	ScopeMine       ListScope = "mine"
	ScopeShared     ListScope = "shared"
	ScopeSubscribed ListScope = "subscribed"
	ScopePublished  ListScope = "published"
	ScopeAccessible ListScope = "accessible"
)

// Valid reports whether s is a supported list scope.
func (s ListScope) Valid() bool {
	switch s {
	case ScopeMine, ScopeShared, ScopeSubscribed, ScopePublished, ScopeAccessible:
		return true
	default:
		return false
	}
}

// IncludeComponentsMode controls whether adding kanji expands their components.
type IncludeComponentsMode string

const (
	IncludeComponentsNone      IncludeComponentsMode = "none"
	IncludeComponentsDirect    IncludeComponentsMode = "direct"
	IncludeComponentsRecursive IncludeComponentsMode = "recursive"
)

// Valid reports whether m is a supported component expansion mode.
func (m IncludeComponentsMode) Valid() bool {
	switch m {
	case IncludeComponentsNone, IncludeComponentsDirect, IncludeComponentsRecursive:
		return true
	default:
		return false
	}
}

// EntryKind classifies a polymorphic lexicon entry.
type EntryKind string

const (
	EntryKindRadical EntryKind = "radical"
	EntryKindKanji   EntryKind = "kanji"
)

// Valid reports whether k is a supported lexicon entry kind.
func (k EntryKind) Valid() bool {
	return k == EntryKindRadical || k == EntryKindKanji
}

// OwnerSummary identifies a collection owner without exposing PII or admin attributes.
type OwnerSummary struct {
	ID          string
	Username    string
	DisplayName string
}

// CourseUnitSummary represents an ordered child unit within a course.
type CourseUnitSummary struct {
	ID            string
	Title         string
	Description   string
	Position      int
	ItemCount     int
	ContainsEntry *bool
	UpdatedAt     time.Time
}

// ParentCourseRef summarizes the parent course of a child unit.
type ParentCourseRef struct {
	ID         string
	Title      string
	Visibility authz.CollectionVisibility
	UnitCount  int
}

// UnitNavRef identifies an adjacent or covering sibling unit within a course.
type UnitNavRef struct {
	ID       string
	Title    string
	Position int
}

// CollectionSummary is the list representation of a root deck or course.
type CollectionSummary struct {
	ID              string
	Kind            authz.CollectionKind
	Title           string
	Description     string
	Visibility      authz.CollectionVisibility
	PublishedAt     *time.Time
	Owner           OwnerSummary
	MyRole          authz.CollectionMemberRole
	IsSubscribed    bool
	ItemCount       int
	UnitCount       int
	SubscriberCount int
	ContainsEntry   *bool
	Units           []CourseUnitSummary
	Permissions     authz.CollectionPermissions
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// CollectionDetail is the full detail representation of a deck, course, or child course unit.
type CollectionDetail struct {
	ID               string
	Kind             authz.CollectionKind
	Title            string
	Description      string
	Visibility       authz.CollectionVisibility
	PublishedAt      *time.Time
	Owner            OwnerSummary
	MyRole           authz.CollectionMemberRole
	IsSubscribed     bool
	ItemCount        int
	UnitCount        int
	SubscriberCount  int
	Units            []CourseUnitSummary
	Parent           *ParentCourseRef
	Position         *int
	PrevUnit         *UnitNavRef
	NextUnit         *UnitNavRef
	EarlierUnitCount int
	Permissions      authz.CollectionPermissions
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// ListFilter filters and paginates root collections.
type ListFilter struct {
	Scope           ListScope
	Kind            *authz.CollectionKind
	Query           string
	ContainsEntryID string
	EditableOnly    bool
	IncludeUnits    bool
	Cursor          string
	Limit           int
}

// ListResult holds a page of root collections.
type ListResult struct {
	Items      []CollectionSummary
	Total      int
	NextCursor string
}

// CreateInput holds parameters to create a root deck or course.
type CreateInput struct {
	Kind        authz.CollectionKind
	Title       string
	Description string
	Visibility  authz.CollectionVisibility
}

// CreateUnitInput holds parameters to create a unit inside a course.
type CreateUnitInput struct {
	Title       string
	Description string
}

// PatchInput holds partial updates for a root collection or child course unit.
type PatchInput struct {
	HasTitle        bool
	TitleNull       bool
	Title           string
	HasDescription  bool
	DescriptionNull bool
	Description     string
	HasVisibility   bool
	VisibilityNull  bool
	Visibility      string
	HasPosition     bool
	PositionNull    bool
	Position        int
}

// LexiconEntrySummary summarizes a canonical radical or kanji entry inside collection items.
type LexiconEntrySummary struct {
	ID          string
	Kind        EntryKind
	Character   *string
	Slug        *string
	DisplayName string
	StrokeCount int
	JLPTLevel   *int
	JoyoGrade   *int
}

// CollectionItem represents a single entry inside a deck or course unit.
type CollectionItem struct {
	Entry     LexiconEntrySummary
	Note      string
	Position  int
	CreatedAt time.Time
	UpdatedAt time.Time
}

// ListItemsFilter filters and paginates items inside a deck or course unit.
type ListItemsFilter struct {
	Locale string
	Kind   *EntryKind
	Query  string
	Cursor string
	Limit  int
}

// ListItemsResult holds a page of collection items.
type ListItemsResult struct {
	Items      []CollectionItem
	Total      int
	NextCursor string
}

// AddItemEntryInput specifies a single entry and optional note to add to a deck/unit.
type AddItemEntryInput struct {
	EntryID string
	Note    string
}

// AddItemsInput specifies batch item addition options.
type AddItemsInput struct {
	Locale            string
	Entries           []AddItemEntryInput
	IncludeComponents IncludeComponentsMode
	SkipEarlierUnits  bool
}

// AddedCollectionItem describes a newly inserted item in AddItemsResult.
type AddedCollectionItem struct {
	EntryID          string
	Kind             EntryKind
	Character        *string
	Slug             *string
	DisplayName      string
	Position         int
	AddedAsComponent bool
}

// SkippedCollectionItem describes an item skipped because it was already in the collection.
type SkippedCollectionItem struct {
	EntryID     string
	Kind        EntryKind
	Character   *string
	Slug        *string
	DisplayName string
}

// CoveredCollectionItem describes an item skipped because an earlier unit in the same course already covers it.
type CoveredCollectionItem struct {
	EntryID       string
	Kind          EntryKind
	Character     *string
	Slug          *string
	DisplayName   string
	CoveredByUnit UnitNavRef
}

// AddItemsResult summarizes the outcome of AddItems.
type AddItemsResult struct {
	Added                        []AddedCollectionItem
	SkippedAlreadyPresent        []SkippedCollectionItem
	SkippedCoveredByEarlierUnits []CoveredCollectionItem
	TotalItems                   int
}

// PatchItemInput holds partial updates for a collection item.
type PatchItemInput struct {
	Locale       string
	HasNote      bool
	NoteNull     bool
	Note         string
	HasPosition  bool
	PositionNull bool
	Position     int
}

// CloneInput holds options for cloning a deck, course, or single child unit.
type CloneInput struct {
	Title        *string
	Description  *string
	IncludeNotes bool
}

// Subscription represents a user's subscription to a root collection.
type Subscription struct {
	CollectionID string
	SubscribedAt time.Time
}

// CollectionMember represents a user's ReBAC role on a root collection.
type CollectionMember struct {
	UserID      string
	Username    string
	DisplayName string
	Role        authz.CollectionMemberRole
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// AddMemberInput holds parameters for adding a member by exact username.
type AddMemberInput struct {
	Username         string
	Role             string
	ShareRateLimitFn func() error
}
