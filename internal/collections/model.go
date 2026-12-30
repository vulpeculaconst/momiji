// Package collections implements unified tree-structured decks/collections,
// effective-root ReBAC sharing, inherited settings, layered entry overlays,
// subscriptions, attach (move/clone), deep cloning, and component expansion.
package collections

import (
	"time"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
	"github.com/vulpeculaconst/momiji/pkg/richtext"
)

const (
	DefaultLocale      = "en"
	DeckExportFormatV1 = "momiji.deck.v1"

	MaxImportBodyBytes   int64 = 5 << 20 // 5 MiB
	MaxImportCollections       = 200
	MaxImportTotalItems        = 10000

	MaxOwnedRootCollectionsPerUser = 200
	// MaxCollectionDepth is the maximum tree depth below a root collection (root is depth 0).
	MaxCollectionDepth           = 5
	MaxChildrenPerCollection     = 100
	MaxCollectionItems           = 2500
	MaxBatchAddEntries           = 100
	MaxExcludeComponentIDs       = 100
	MaxPresenceEntryIDs          = 500
	MaxExpandedEntriesPerRequest = 1500
	MaxComponentDepth            = 10
	MaxCollectionMembers         = 100

	MaxTitleRunes       = 120
	MaxDescriptionRunes = 2000
	MaxItemNoteRunes    = 8000
	MaxQueryRunes       = 128

	DefaultCollectionsLimit       = 24
	MinLimit                      = 1
	MaxCollectionsLimit           = 100
	DefaultItemsLimit             = 50
	MaxItemsLimit                 = 200
	DefaultVocabSuggestionsLimit  = 25
	MaxVocabSuggestionsLimit      = 100
	MaxVocabSuggestionReadingRune = 64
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
	EntryKindVocab   EntryKind = "vocab"
)

// Valid reports whether k is a supported lexicon entry kind.
func (k EntryKind) Valid() bool {
	return k == EntryKindRadical || k == EntryKindKanji || k == EntryKindVocab
}

// ParentRole classifies how an attached collection item relates to its parent kanji.
type ParentRole string

const (
	ParentRoleVocab     ParentRole = "vocab"
	ParentRoleComponent ParentRole = "component"
)

// Valid reports whether r is a supported collection item parent role.
func (r ParentRole) Valid() bool {
	return r == ParentRoleVocab || r == ParentRoleComponent
}

// OwnerSummary identifies a collection owner without exposing PII or admin attributes.
type OwnerSummary struct {
	ID          string
	Username    string
	DisplayName string
}

// CollectionSettings captures explicit per-node settings (nil means inherit on child nodes;
// enabled/primary locales are root-only and inherited by the entire tree).
type CollectionSettings struct {
	DefaultIncludeComponents *IncludeComponentsMode
	DefaultSkipEarlierItems  *bool
	EnabledLocales           []string
	PrimaryLocale            *string
}

// EffectiveCollectionSettings holds resolved settings walked from root down to the target node.
type EffectiveCollectionSettings struct {
	DefaultIncludeComponents IncludeComponentsMode
	DefaultSkipEarlierItems  bool
	EnabledLocales           []string
	PrimaryLocale            string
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
	Description       *richtext.Document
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
	Description       *richtext.Document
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
	Description            *richtext.Document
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
	EnabledLocales           []string
	PrimaryLocale            *string
}

// CreateInput holds parameters to create a root or child collection.
type CreateInput struct {
	ParentID    *string
	Title       string
	Description *richtext.Document
	Visibility  authz.CollectionVisibility
	Settings    *CreateSettingsInput
}

// CreateChildInput holds parameters to create a direct child collection under a parent.
type CreateChildInput struct {
	Title       string
	Description *richtext.Document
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

	HasEnabledLocales  bool
	EnabledLocalesNull bool
	EnabledLocales     []string

	HasPrimaryLocale  bool
	PrimaryLocaleNull bool
	PrimaryLocale     string
}

// PatchInput holds partial updates for a collection node.
type PatchInput struct {
	HasTitle        bool
	TitleNull       bool
	Title           string
	HasDescription  bool
	DescriptionNull bool
	Description     *richtext.Document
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

// VocabSuggestionScope selects which known-kanji set restricts smart vocab discovery.
type VocabSuggestionScope string

const (
	VocabScopeDeck    VocabSuggestionScope = "deck"
	VocabScopeLearned VocabSuggestionScope = "learned"
	VocabScopeAll     VocabSuggestionScope = "all"
)

// Valid reports whether s is a supported smart vocab discovery scope.
func (s VocabSuggestionScope) Valid() bool {
	switch s {
	case VocabScopeDeck, VocabScopeLearned, VocabScopeAll:
		return true
	default:
		return false
	}
}

// FuriganaSegment represents a surface text run and optional ruby reading.
type FuriganaSegment struct {
	Text string
	Ruby string
}

// VocabSummary holds vocabulary-specific summary fields inside collection items.
type VocabSummary struct {
	DisplayForm    string
	PrimaryReading string
	IsCommon       bool
	UsuallyKana    bool
	FrequencyRank  *int
	JLPTLevel      *int
	PrimaryGlosses []string
	POS            []string
	KanjiIDs       []string
}

// VocabSenseSummary is a compact ordered sense preview attached to effective vocab deck items.
type VocabSenseSummary struct {
	SortOrder int
	POS       []string
	Glosses   []string
}

// LexiconEntrySummary summarizes a canonical radical, kanji, or vocab entry inside collection items.
type LexiconEntrySummary struct {
	ID           string
	Kind         EntryKind
	Character    *string
	Slug         *string
	DisplayName  string
	StrokeCount  *int
	JLPTLevel    *int
	JoyoGrade    *int
	Meanings     []KanjiMeaning
	Readings     []KanjiReading
	JapaneseName *string
	KangxiNumber *int
	Positions    []string
	Vocab        *VocabSummary
}

// ItemOverlaySummary summarizes deck-item overlay state for compact list/grid display.
type ItemOverlaySummary struct {
	HasOverlay           bool
	EffectiveDisplayName string
	EffectiveMeanings    []string
	ReadingSelectionMode entryoverlay.SelectionMode
	ActiveReadingCount   int
	TotalReadingCount    int
	ActiveReadings       []entryoverlay.EffectiveReading
	CustomReadings       []entryoverlay.CustomReading
	HasNote              bool
	HasMnemonic          bool
}

// CollectionItem represents a single entry inside a collection.
type CollectionItem struct {
	Entry          LexiconEntrySummary
	ParentEntryID  *string
	ParentRole     *ParentRole
	Note           *richtext.Document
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

// AddItemEntryInput specifies a single entry, optional note, placement, expansion, and reading overlay override.
type AddItemEntryInput struct {
	EntryID              string
	Note                 *richtext.Document
	IncludeComponents    *IncludeComponentsMode
	ParentEntryID        *string
	ParentRole           *ParentRole
	InsertBeforeEntryID  *string
	ReadingSelectionMode *entryoverlay.SelectionMode
	ReadingRules         []entryoverlay.ReadingKey
}

// AddItemsInput specifies batch item addition options.
type AddItemsInput struct {
	Locale              string
	Entries             []AddItemEntryInput
	IncludeComponents   *IncludeComponentsMode
	SkipEarlierItems    *bool
	ExcludeComponentIDs []string
}

// PreviewComponentsEntryInput specifies a single target entry for dry-run component preview.
type PreviewComponentsEntryInput struct {
	EntryID           string
	IncludeComponents *IncludeComponentsMode
}

// PreviewComponentsInput specifies dry-run component expansion preview options.
type PreviewComponentsInput struct {
	Locale            string
	Entries           []PreviewComponentsEntryInput
	IncludeComponents *IncludeComponentsMode
	SkipEarlierItems  *bool
}

// PreviewComponentItem describes an auto-expanded component that would be newly added.
type PreviewComponentItem struct {
	EntryID       string
	Kind          EntryKind
	Character     *string
	Slug          *string
	DisplayName   string
	ParentEntryID *string
}

// PreviewComponentsResult summarizes the dry-run component expansion preview.
type PreviewComponentsResult struct {
	Components                   []PreviewComponentItem
	SkippedAlreadyPresentCount   int
	SkippedCoveredByEarlierItems []CoveredCollectionItem
}

// AddedCollectionItem describes a newly inserted item in AddItemsResult.
type AddedCollectionItem struct {
	EntryID          string
	Kind             EntryKind
	Character        *string
	Slug             *string
	DisplayForm      string
	DisplayName      string
	ParentEntryID    *string
	ParentRole       *ParentRole
	Position         int
	AddedAsComponent bool
}

// SkippedCollectionItem describes an item skipped because it was already in the collection.
type SkippedCollectionItem struct {
	EntryID     string
	Kind        EntryKind
	Character   *string
	Slug        *string
	DisplayForm string
	DisplayName string
}

// CoveredCollectionItem describes an item skipped because an earlier collection in the tree covers it.
type CoveredCollectionItem struct {
	EntryID             string
	Kind                EntryKind
	Character           *string
	Slug                *string
	DisplayForm         string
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
	Locale            string
	HasNote           bool
	NoteNull          bool
	Note              *richtext.Document
	HasPosition       bool
	PositionNull      bool
	Position          int
	HasParentEntryID  bool
	ParentEntryIDNull bool
	ParentEntryID     string
	HasParentRole     bool
	ParentRoleNull    bool
	ParentRole        ParentRole
}

// PatchItemOverlayInput holds partial updates for a collection item's deck overlay.
type PatchItemOverlayInput struct {
	HasReadingSelectionMode  bool
	ReadingSelectionModeNull bool
	ReadingSelectionMode     entryoverlay.SelectionMode

	HasReadingRules  bool
	ReadingRulesNull bool
	ReadingRules     []entryoverlay.ReadingKey

	HasCustomReadings  bool
	CustomReadingsNull bool
	CustomReadings     []entryoverlay.CustomReading

	HasNote  bool
	NoteNull bool
	Note     *richtext.Document
}

// EffectiveCollectionItem carries the Base -> Deck resolved view for a collection item.
type EffectiveCollectionItem struct {
	Entry          LexiconEntrySummary
	ParentEntryID  *string
	ParentRole     *ParentRole
	EnabledLocales []string
	PrimaryLocale  string
	Resolved       entryoverlay.EffectiveDeckResult
	DeckOverlay    entryoverlay.DeckOverlay
	VocabSenses    []VocabSenseSummary
}

// VocabSuggestionsFilter configures smart vocabulary discovery for a kanji inside a collection.
type VocabSuggestionsFilter struct {
	Scope              VocabSuggestionScope
	Reading            string
	IncludeUsuallyKana bool
	Query              string
	Locale             string
	Cursor             string
	Limit              int
}

// VocabSuggestionMatchedReading records how the target kanji is read inside a suggested word.
type VocabSuggestionMatchedReading struct {
	Reading     string
	IsIrregular bool
}

// VocabSuggestionMissingKanji describes a primary-form kanji absent from the current deck tree.
type VocabSuggestionMissingKanji struct {
	EntryID        string
	Literal        string
	PrimaryMeaning string
	InLearnedSet   bool
}

// VocabSuggestion describes a single word returned by smart vocab discovery.
type VocabSuggestion struct {
	EntryID              string
	DisplayForm          string
	PrimaryReading       string
	FuriganaSegments     []FuriganaSegment
	MatchedKanjiReadings []VocabSuggestionMatchedReading
	Glosses              []string
	POS                  []string
	IsCommon             bool
	UsuallyKana          bool
	FrequencyRank        *int
	FrequencySortKey     int
	AlreadyInDeck        bool
	AttachedUnderKanjiID *string
	CoveredByEarlier     *CollectionNavRef
	MissingKanji         []VocabSuggestionMissingKanji
}

// VocabSuggestionReadingFacet summarizes a selectable reading filter chip for the target kanji.
type VocabSuggestionReadingFacet struct {
	FilterValue    string
	Label          string
	ReadingType    string
	Reading        string
	Okurigana      string
	IsActiveInDeck bool
	MatchCount     int
}

// VocabSuggestionScopeMeta reports effective scope resolution for smart vocab discovery.
type VocabSuggestionScopeMeta struct {
	RequestedScope            VocabSuggestionScope
	EffectiveScope            VocabSuggestionScope
	DeckKanjiCount            int
	EarlierCollectionCount    int
	ExternalLearnedKanjiCount int
	LearnedScopeAvailable     bool
}

// VocabSuggestionsResult holds a paginated page of smart vocab suggestions plus facet metadata.
type VocabSuggestionsResult struct {
	Items         []VocabSuggestion
	Total         int
	NextCursor    string
	ReadingFacets []VocabSuggestionReadingFacet
	ScopeMeta     VocabSuggestionScopeMeta
}

// ExternalKanjiVocabRef identifies a vocab entry referencing an external kanji.
type ExternalKanjiVocabRef struct {
	EntryID         string
	DisplayForm     string
	CollectionID    string
	CollectionTitle string
}

// ExternalKanjiItem describes a kanji required by vocab in a deck tree but absent from the tree itself.
type ExternalKanjiItem struct {
	EntryID           string
	Character         string
	PrimaryMeaning    string
	ReferencedByVocab []ExternalKanjiVocabRef
}

// ExternalKanjiReport summarizes external kanji dependencies for share/publish warnings.
type ExternalKanjiReport struct {
	ExternalKanjiCount int
	AffectedVocabCount int
	Items              []ExternalKanjiItem
}

// CloneInput holds options for cloning a collection subtree into a new private root collection.
type CloneInput struct {
	Title          *string
	HasDescription bool
	Description    *richtext.Document
	IncludeNotes   bool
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

// DeckExportEntryRef identifies a canonical lexicon entry portably across Momiji instances
// without exposing instance-local public or internal IDs.
type DeckExportEntryRef struct {
	Kind           EntryKind
	Slug           string
	Character      string
	DisplayForm    string
	PrimaryReading string
	Sources        map[string]string
}

// DeckExportAttachedItem represents a depth-1 component or vocab item attached under a parent kanji.
type DeckExportAttachedItem struct {
	Role    ParentRole
	Entry   DeckExportEntryRef
	Overlay *entryoverlay.DeckOverlay
}

// DeckExportItem represents an ordered top-level item in an exported deck node, together with
// any non-empty deck overlay and ordered depth-1 attached items.
type DeckExportItem struct {
	Entry         DeckExportEntryRef
	Overlay       *entryoverlay.DeckOverlay
	AttachedItems []DeckExportAttachedItem
}

// DeckExportNode represents a deck (or nested sub-deck) in a portable deck export tree.
type DeckExportNode struct {
	Title       string
	Description *richtext.Document
	Settings    *CollectionSettings
	Items       []DeckExportItem
	Children    []DeckExportNode
}

// DeckExport is the top-level portable export envelope for a deck subtree.
type DeckExport struct {
	Format     string
	ExportedAt time.Time
	Deck       DeckExportNode
}

// UnresolvedEntryPolicy controls how deck import reacts when an entry reference
// cannot be uniquely resolved in the local lexicon.
type UnresolvedEntryPolicy string

const (
	UnresolvedEntryPolicySkip UnresolvedEntryPolicy = "skip"
	UnresolvedEntryPolicyFail UnresolvedEntryPolicy = "fail"
)

// Valid reports whether p is a supported unresolved-entry import policy.
func (p UnresolvedEntryPolicy) Valid() bool {
	return p == UnresolvedEntryPolicySkip || p == UnresolvedEntryPolicyFail
}

// UnresolvedEntryReason classifies why an imported entry reference could not be resolved.
type UnresolvedEntryReason string

const (
	UnresolvedReasonNotFound        UnresolvedEntryReason = "not_found"
	UnresolvedReasonAmbiguous       UnresolvedEntryReason = "ambiguous"
	UnresolvedReasonUnsupportedKind UnresolvedEntryReason = "unsupported_kind"
)

// ImportWarningCode identifies a non-fatal adjustment made during deck import.
type ImportWarningCode string

const (
	ImportWarningDetachedChildrenPromoted ImportWarningCode = "detached_children_promoted"
	ImportWarningOverlayLocaleDropped     ImportWarningCode = "overlay_locale_dropped"
	ImportWarningOverlayRulePruned        ImportWarningCode = "overlay_rule_pruned"
)

// DeckImportInput holds parameters for importing a portable momiji.deck.v1 payload.
type DeckImportInput struct {
	ParentID              *string
	Visibility            authz.CollectionVisibility
	TitleOverride         *string
	IncludeNotes          bool
	UnresolvedEntryPolicy UnresolvedEntryPolicy
	Payload               DeckExport
}

// DeckImportUnresolvedItem reports an entry reference that could not be matched in the local lexicon.
type DeckImportUnresolvedItem struct {
	DeckPath string
	Kind     EntryKind
	Key      string
	Label    string
	Reason   UnresolvedEntryReason
}

// DeckImportWarning reports a non-fatal normalization or fallback applied during import.
type DeckImportWarning struct {
	Code     ImportWarningCode
	DeckPath string
	Detail   string
}

// DeckImportResult summarizes the outcome of Service.Import.
type DeckImportResult struct {
	Collection            CollectionDetail
	DeckCount             int
	ImportedItemCount     int
	SkippedDuplicateCount int
	UnresolvedItems       []DeckImportUnresolvedItem
	Warnings              []DeckImportWarning
}
