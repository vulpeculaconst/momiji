// Package collections implements unified tree-structured decks/collections,
// effective-root ReBAC sharing, inherited settings, layered entry overlays,
// subscriptions, attach (move/clone), deep cloning, and component expansion.
package collections

import (
	"time"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
)

const (
	DefaultLocale = "en"

	MaxOwnedRootCollectionsPerUser = 200
	// MaxCollectionDepth is the maximum tree depth below a root collection (root is depth 0).
	MaxCollectionDepth           = 5
	MaxChildrenPerCollection     = 100
	MaxCollectionItems           = 2500
	MaxBatchAddEntries           = 100
	MaxPresenceEntryIDs          = 500
	MaxExpandedEntriesPerRequest = 500
	MaxComponentDepth            = 10
	MaxCollectionMembers         = 100

	MaxTitleRunes       = 120
	MaxDescriptionRunes = 2000
	MaxItemNoteRunes    = 8000
	MaxQueryRunes       = 128

	DefaultCollectionsLimit = 24
	MinLimit                = 1
	MaxCollectionsLimit     = 100
	DefaultItemsLimit       = 50
	MaxItemsLimit           = 200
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

// AttachMode controls how an existing collection is attached as a child.
type AttachMode string

const (
	AttachModeMove  AttachMode = "move"
	AttachModeClone AttachMode = "clone"
)

// Valid reports whether m is a supported attach mode.
func (m AttachMode) Valid() bool {
	return m == AttachModeMove || m == AttachModeClone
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

// LearnerOverlayPolicyOverride captures nullable per-node overrides for learner overlay policy.
type LearnerOverlayPolicyOverride struct {
	AllowOverlays  *bool
	AllowReadings  *bool
	AllowMeanings  *bool
	AllowMnemonics *bool
}

// CollectionSettings captures explicit per-node settings (nil means inherit on child nodes).
type CollectionSettings struct {
	DefaultIncludeComponents *IncludeComponentsMode
	DefaultSkipEarlierItems  *bool
	LearnerOverlayPolicy     LearnerOverlayPolicyOverride
}

// EffectiveCollectionSettings holds resolved settings walked from root down to the target node.
type EffectiveCollectionSettings struct {
	DefaultIncludeComponents IncludeComponentsMode
	DefaultSkipEarlierItems  bool
	LearnerOverlayPolicy     entryoverlay.LearnerOverlayPolicy
}

// CollectionAncestorRef identifies an ancestor along the path from root to a node.
type CollectionAncestorRef struct {
	ID    string
	Title string
	Depth int
}

// CollectionNavRef identifies a sibling or earlier-tree collection.
type CollectionNavRef struct {
	ID       string
	Title    string
	Depth    int
	Position *int
}

// ChildCollectionSummary summarizes an ordered direct child collection.
type ChildCollectionSummary struct {
	ID                string
	Title             string
	Description       string
	Position          int
	ItemCount         int
	TotalItemCount    int
	ChildCount        int
	Settings          CollectionSettings
	EffectiveSettings EffectiveCollectionSettings
	UpdatedAt         time.Time
}

// CollectionSummary is the list representation of a root collection.
type CollectionSummary struct {
	ID                string
	Title             string
	Description       string
	Visibility        authz.CollectionVisibility
	PublishedAt       *time.Time
	Owner             OwnerSummary
	MyRole            authz.CollectionMemberRole
	IsSubscribed      bool
	ItemCount         int
	ChildCount        int
	SubscriberCount   int
	ContainsEntry     *bool
	Settings          CollectionSettings
	EffectiveSettings EffectiveCollectionSettings
	Permissions       authz.CollectionPermissions
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

// CollectionDetail is the full detail representation of any collection node in the tree.
type CollectionDetail struct {
	ID                     string
	ParentID               *string
	Title                  string
	Description            string
	Visibility             authz.CollectionVisibility
	PublishedAt            *time.Time
	Owner                  OwnerSummary
	MyRole                 authz.CollectionMemberRole
	IsSubscribed           bool
	Depth                  int
	Position               *int
	ItemCount              int
	TotalItemCount         int
	ChildCount             int
	TotalChildCount        int
	SubscriberCount        int
	EarlierCollectionCount int
	Ancestors              []CollectionAncestorRef
	Children               []ChildCollectionSummary
	PrevSibling            *CollectionNavRef
	NextSibling            *CollectionNavRef
	Settings               CollectionSettings
	EffectiveSettings      EffectiveCollectionSettings
	ApplyPersonalOverlays  bool
	Permissions            authz.CollectionPermissions
	CreatedAt              time.Time
	UpdatedAt              time.Time
}

// ListFilter filters and paginates root collections.
type ListFilter struct {
	Scope            ListScope
	Query            string
	ContainsEntryID  string
	ExcludeSubtreeOf string
	EditableOnly     bool
	Cursor           string
	Limit            int
}

// ListResult holds a page of root collections.
type ListResult struct {
	Items      []CollectionSummary
	Total      int
	NextCursor string
}

// CreateSettingsInput carries optional settings provided on collection creation.
type CreateSettingsInput struct {
	DefaultIncludeComponents *IncludeComponentsMode
	DefaultSkipEarlierItems  *bool
	AllowLearnerOverlays     *bool
	AllowLearnerReadings     *bool
	AllowLearnerMeanings     *bool
	AllowLearnerMnemonics    *bool
}

// CreateInput holds parameters to create a root or child collection.
type CreateInput struct {
	ParentID    *string
	Title       string
	Description string
	Visibility  authz.CollectionVisibility
	Settings    *CreateSettingsInput
}

// CreateChildInput holds parameters to create a direct child collection under a parent.
type CreateChildInput struct {
	Title       string
	Description string
	Settings    *CreateSettingsInput
}

// AttachChildInput holds parameters to attach an existing collection under a parent.
type AttachChildInput struct {
	SourceCollectionID string
	Mode               AttachMode
}

// PatchSettingsInput holds partial updates to a collection's settings (null clears to inherit on children).
type PatchSettingsInput struct {
	HasDefaultIncludeComponents  bool
	DefaultIncludeComponentsNull bool
	DefaultIncludeComponents     IncludeComponentsMode

	HasDefaultSkipEarlierItems  bool
	DefaultSkipEarlierItemsNull bool
	DefaultSkipEarlierItems     bool

	HasAllowOverlays  bool
	AllowOverlaysNull bool
	AllowOverlays     bool

	HasAllowReadings  bool
	AllowReadingsNull bool
	AllowReadings     bool

	HasAllowMeanings  bool
	AllowMeaningsNull bool
	AllowMeanings     bool

	HasAllowMnemonics  bool
	AllowMnemonicsNull bool
	AllowMnemonics     bool
}

// PatchInput holds partial updates for a collection node.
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
	Settings        *PatchSettingsInput
}

// KanjiReading summarizes a canonical kanji reading inside collection items.
type KanjiReading struct {
	Type      string
	Reading   string
	Okurigana string
	IsPrimary bool
	IsJoyo    bool
	SortOrder int
}

// KanjiMeaning summarizes a localized kanji meaning inside collection items.
type KanjiMeaning struct {
	Text      string
	IsPrimary bool
	SortOrder int
}

// LexiconEntrySummary summarizes a canonical radical or kanji entry inside collection items.
type LexiconEntrySummary struct {
	ID           string
	Kind         EntryKind
	Character    *string
	Slug         *string
	DisplayName  string
	StrokeCount  int
	JLPTLevel    *int
	JoyoGrade    *int
	Meanings     []KanjiMeaning
	Readings     []KanjiReading
	JapaneseName *string
	KangxiNumber *int
	Positions    []string
}

// ItemOverlaySummary summarizes deck-item overlay state for compact list/grid display.
type ItemOverlaySummary struct {
	HasOverlay         bool
	ActiveReadingCount int
	TotalReadingCount  int
	ActiveReadings     []entryoverlay.EffectiveReading
	CustomReadings     []entryoverlay.CustomReading
	HasNote            bool
	HasMnemonic        bool
}

// CollectionItem represents a single entry inside a collection.
type CollectionItem struct {
	Entry          LexiconEntrySummary
	Note           string
	Position       int
	OverlaySummary ItemOverlaySummary
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// ListItemsFilter filters and paginates items inside a collection.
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

// AddItemEntryInput specifies a single entry, optional note, and optional per-entry expansion override.
type AddItemEntryInput struct {
	EntryID           string
	Note              string
	IncludeComponents *IncludeComponentsMode
}

// AddItemsInput specifies batch item addition options.
type AddItemsInput struct {
	Locale            string
	Entries           []AddItemEntryInput
	IncludeComponents *IncludeComponentsMode
	SkipEarlierItems  *bool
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

// CoveredCollectionItem describes an item skipped because an earlier collection in the tree covers it.
type CoveredCollectionItem struct {
	EntryID             string
	Kind                EntryKind
	Character           *string
	Slug                *string
	DisplayName         string
	CoveredByCollection CollectionNavRef
}

// AddItemsResult summarizes the outcome of AddItems.
type AddItemsResult struct {
	Added                        []AddedCollectionItem
	SkippedAlreadyPresent        []SkippedCollectionItem
	SkippedCoveredByEarlierItems []CoveredCollectionItem
	TotalItems                   int
}

// ItemPresenceResult summarizes batch presence & earlier-tree coverage for a collection.
type ItemPresenceResult struct {
	PresentIDs       []string
	CoveredByEarlier map[string]CollectionNavRef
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

// EffectiveCollectionItem carries the 3-layer resolved view for a collection item.
type EffectiveCollectionItem struct {
	Entry                 LexiconEntrySummary
	Resolved              entryoverlay.EffectiveOverlayResult
	DeckOverlay           entryoverlay.ContentOverlay
	UserOverlay           *entryoverlay.ContentOverlay
	ApplyPersonalOverlays bool
	EffectivePolicy       entryoverlay.LearnerOverlayPolicy
	LockedByDeckTitle     string
}

// CollectionPreference represents a user's personal preference on a collection.
type CollectionPreference struct {
	CollectionID          string
	ApplyPersonalOverlays bool
	UpdatedAt             time.Time
}

// CloneInput holds options for cloning a collection subtree into a new private root collection.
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
