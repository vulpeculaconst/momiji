package collections

import (
	"errors"
	"time"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
	"github.com/vulpeculaconst/momiji/internal/server"
	"github.com/vulpeculaconst/momiji/pkg/richtext"
	"github.com/vulpeculaconst/momiji/pkg/richtext/humarichtext"
)

// CollectionOwnerDTO summarizes a collection owner without exposing PII or admin flags.
type CollectionOwnerDTO struct {
	ID          string `json:"id" doc:"Opaque owner user public ID"`
	Username    string `json:"username" doc:"Owner username"`
	DisplayName string `json:"displayName" doc:"Owner display name"`
}

// CollectionPermissionsDTO surfaces effective ReBAC action flags for the current caller.
type CollectionPermissionsDTO struct {
	CanEdit             bool `json:"canEdit" doc:"Caller can edit metadata, child collections, or items"`
	CanDelete           bool `json:"canDelete" doc:"Caller can delete this collection"`
	CanManageMembers    bool `json:"canManageMembers" doc:"Caller can view and manage sharing members"`
	CanChangeVisibility bool `json:"canChangeVisibility" doc:"Caller can toggle root collection visibility"`
	CanSubscribe        bool `json:"canSubscribe" doc:"Caller can subscribe to this root collection"`
	CanClone            bool `json:"canClone" doc:"Caller can clone this collection subtree"`
}

// CollectionSettingsDTO captures explicit per-node settings (null fields inherit from parent;
// enabledLocales and primaryLocale are root-only and inherited by the entire tree).
type CollectionSettingsDTO struct {
	DefaultIncludeComponents *string  `json:"defaultIncludeComponents" nullable:"true" enum:"none,direct,recursive" doc:"Explicit override for default component expansion (null inherits parent)"`
	DefaultSkipEarlierItems  *bool    `json:"defaultSkipEarlierItems" nullable:"true" doc:"Explicit override for skipping earlier items (null inherits parent)"`
	EnabledLocales           []string `json:"enabledLocales,omitempty" doc:"Enabled content locales on a root collection (omitted on child collections)"`
	PrimaryLocale            *string  `json:"primaryLocale,omitempty" nullable:"true" doc:"Primary content locale on a root collection (null on child collections)"`
}

// EffectiveCollectionSettingsDTO holds effective settings inherited from root down to the target node.
type EffectiveCollectionSettingsDTO struct {
	DefaultIncludeComponents string   `json:"defaultIncludeComponents" enum:"none,direct,recursive" doc:"Effective default component expansion mode"`
	DefaultSkipEarlierItems  bool     `json:"defaultSkipEarlierItems" doc:"Effective default for skipping earlier items in the tree"`
	EnabledLocales           []string `json:"enabledLocales" nullable:"false" doc:"Effective enabled content locales inherited from the root collection"`
	PrimaryLocale            string   `json:"primaryLocale" doc:"Effective primary content locale inherited from the root collection"`
}

// CollectionAncestorRefDTO summarizes an ancestor node along the path from root to a collection.
type CollectionAncestorRefDTO struct {
	ID    string `json:"id" doc:"Opaque ancestor collection public ID"`
	Title string `json:"title" doc:"Ancestor collection title"`
	Depth int    `json:"depth" doc:"Zero-based depth from root (root is 0)"`
}

// CollectionNavRefDTO identifies a sibling or earlier-tree collection.
type CollectionNavRefDTO struct {
	ID       string `json:"id" doc:"Opaque collection public ID"`
	Title    string `json:"title" doc:"Collection title"`
	Depth    int    `json:"depth" doc:"Zero-based tree depth from root"`
	Position *int   `json:"position,omitempty" nullable:"true" doc:"Zero-based sibling position (null on root)"`
}

// ChildCollectionSummaryDTO summarizes an ordered direct child collection.
type ChildCollectionSummaryDTO struct {
	ID                string                         `json:"id" doc:"Opaque child collection public ID"`
	Title             string                         `json:"title" doc:"Child collection title"`
	Description       humarichtext.NullableDocDTO    `json:"description" doc:"Child collection description (RichDoc v1 or null)"`
	Position          int                            `json:"position" doc:"Zero-based position within parent"`
	ItemCount         int                            `json:"itemCount" doc:"Number of direct items in this child"`
	TotalItemCount    int                            `json:"totalItemCount" doc:"Recursive item count across this child's subtree"`
	ChildCount        int                            `json:"childCount" doc:"Number of direct children under this node"`
	Settings          CollectionSettingsDTO          `json:"settings" doc:"Explicit setting overrides on this child"`
	EffectiveSettings EffectiveCollectionSettingsDTO `json:"effectiveSettings" doc:"Resolved effective settings"`
	UpdatedAt         time.Time                      `json:"updatedAt" doc:"Last update timestamp in UTC ISO-8601 format"`
}

// CollectionSummaryDTO is the HTTP JSON representation of a root collection in list responses.
type CollectionSummaryDTO struct {
	ID                string                         `json:"id" doc:"Opaque collection public ID"`
	Title             string                         `json:"title" doc:"Collection title"`
	Description       humarichtext.NullableDocDTO    `json:"description" doc:"Collection description (RichDoc v1 or null)"`
	Visibility        string                         `json:"visibility" enum:"private,published" doc:"Collection visibility"`
	PublishedAt       *time.Time                     `json:"publishedAt,omitempty" nullable:"true" doc:"Timestamp when published"`
	Owner             CollectionOwnerDTO             `json:"owner" doc:"Collection owner"`
	MyRole            string                         `json:"myRole" enum:",viewer,editor" doc:"Caller's explicit membership role if any"`
	IsSubscribed      bool                           `json:"isSubscribed" doc:"Whether the caller is subscribed"`
	ItemCount         int                            `json:"itemCount" doc:"Recursive total items across the collection subtree"`
	ChildCount        int                            `json:"childCount" doc:"Number of direct child collections"`
	SubscriberCount   int                            `json:"subscriberCount" doc:"Total subscribers"`
	ContainsEntry     *bool                          `json:"containsEntry,omitempty" nullable:"true" doc:"Whether this collection subtree contains the queried entry"`
	Settings          CollectionSettingsDTO          `json:"settings" doc:"Explicit settings on this root collection"`
	EffectiveSettings EffectiveCollectionSettingsDTO `json:"effectiveSettings" doc:"Effective settings"`
	Permissions       CollectionPermissionsDTO       `json:"permissions" doc:"Effective ReBAC permissions for the caller"`
	CreatedAt         time.Time                      `json:"createdAt" doc:"Creation timestamp in UTC ISO-8601 format"`
	UpdatedAt         time.Time                      `json:"updatedAt" doc:"Last update timestamp in UTC ISO-8601 format"`
}

// CollectionDetailDTO is the full HTTP JSON representation of any collection node in the tree.
type CollectionDetailDTO struct {
	ID                     string                         `json:"id" doc:"Opaque collection public ID"`
	ParentID               *string                        `json:"parentId,omitempty" nullable:"true" doc:"Opaque parent collection public ID (null on root)"`
	Title                  string                         `json:"title" doc:"Title"`
	Description            humarichtext.NullableDocDTO    `json:"description" doc:"Description (RichDoc v1 or null)"`
	Visibility             string                         `json:"visibility" enum:"private,published" doc:"Effective visibility (inherited from root)"`
	PublishedAt            *time.Time                     `json:"publishedAt,omitempty" nullable:"true" doc:"Publish timestamp of effective root"`
	Owner                  CollectionOwnerDTO             `json:"owner" doc:"Owner of effective root"`
	MyRole                 string                         `json:"myRole" enum:",viewer,editor" doc:"Caller's explicit role on effective root"`
	IsSubscribed           bool                           `json:"isSubscribed" doc:"Whether the caller is subscribed to effective root"`
	Depth                  int                            `json:"depth" doc:"Zero-based tree depth (0 for root)"`
	Position               *int                           `json:"position,omitempty" nullable:"true" doc:"Zero-based slot inside parent (null on root)"`
	ItemCount              int                            `json:"itemCount" doc:"Number of direct items in this collection"`
	TotalItemCount         int                            `json:"totalItemCount" doc:"Recursive item count across this collection's subtree"`
	ChildCount             int                            `json:"childCount" doc:"Number of direct child collections"`
	TotalChildCount        int                            `json:"totalChildCount" doc:"Recursive descendant collection count"`
	SubscriberCount        int                            `json:"subscriberCount" doc:"Subscriber count (for root collections)"`
	EarlierCollectionCount int                            `json:"earlierCollectionCount" doc:"Number of collections strictly before this node in pre-order traversal"`
	Ancestors              []CollectionAncestorRefDTO     `json:"ancestors" nullable:"false" doc:"Ancestors ordered from root down to immediate parent"`
	Children               []ChildCollectionSummaryDTO    `json:"children" nullable:"false" doc:"Ordered direct child collections"`
	PrevSibling            *CollectionNavRefDTO           `json:"prevSibling,omitempty" doc:"Previous sibling collection"`
	NextSibling            *CollectionNavRefDTO           `json:"nextSibling,omitempty" doc:"Next sibling collection"`
	Settings               CollectionSettingsDTO          `json:"settings" doc:"Explicit setting overrides on this node"`
	EffectiveSettings      EffectiveCollectionSettingsDTO `json:"effectiveSettings" doc:"Resolved effective settings walked from root"`
	Permissions            CollectionPermissionsDTO       `json:"permissions" doc:"Effective ReBAC permissions for the caller"`
	CreatedAt              time.Time                      `json:"createdAt" doc:"Creation timestamp in UTC ISO-8601 format"`
	UpdatedAt              time.Time                      `json:"updatedAt" doc:"Last update timestamp in UTC ISO-8601 format"`
}

// CollectionListDTO wraps a cursor-paginated page of root collections.
type CollectionListDTO struct {
	Items      []CollectionSummaryDTO `json:"items" nullable:"false" doc:"Matching root collections"`
	Total      int                    `json:"total" doc:"Total matching root collections across all pages"`
	NextCursor string                 `json:"nextCursor,omitempty" doc:"Opaque cursor for fetching the next page"`
}

// ListCollectionsInput is the Huma request wrapper for GET /api/v1/collections.
type ListCollectionsInput struct {
	Scope            string `query:"scope" default:"accessible" enum:"mine,shared,subscribed,published,accessible" doc:"Listing scope"`
	Query            string `query:"q" maxLength:"128" doc:"Search across title and description"`
	ContainsEntryID  string `query:"containsEntryId" doc:"Optional lexicon entry public ID to annotate containsEntry"`
	ExcludeSubtreeOf string `query:"excludeSubtreeOf" doc:"Optional collection public ID whose subtree root should be excluded"`
	EditableOnly     bool   `query:"editableOnly" default:"false" doc:"Restrict to collections the caller can edit"`
	Cursor           string `query:"cursor" maxLength:"128" doc:"Opaque keyset pagination cursor"`
	Limit            int    `query:"limit" default:"24" minimum:"1" maximum:"100" doc:"Page size (1-100)"`
}

// ListCollectionsOutput is the Huma response for GET /api/v1/collections.
type ListCollectionsOutput struct {
	Body CollectionListDTO
}

// CreateCollectionSettingsBody carries optional settings on collection creation.
type CreateCollectionSettingsBody struct {
	DefaultIncludeComponents *string  `json:"defaultIncludeComponents,omitempty" enum:"none,direct,recursive" doc:"Default component expansion mode"`
	DefaultSkipEarlierItems  *bool    `json:"defaultSkipEarlierItems,omitempty" doc:"Default skip-earlier-items setting"`
	EnabledLocales           []string `json:"enabledLocales,omitempty" maxItems:"32" doc:"Enabled content locales (root collections only; defaults to primaryLocale or en)"`
	PrimaryLocale            *string  `json:"primaryLocale,omitempty" maxLength:"16" doc:"Primary content locale (root collections only; must be in enabledLocales)"`
}

// CreateCollectionBody is the JSON request body for POST /api/v1/collections.
type CreateCollectionBody struct {
	ParentID    *string                       `json:"parentId,omitempty" doc:"Optional parent collection public ID to create a child collection"`
	Title       string                        `json:"title" minLength:"1" maxLength:"120" doc:"Collection title (1-120 characters)"`
	Description humarichtext.OptionalInput    `json:"description,omitzero" doc:"Optional description (RichDoc v1, plain string, or null; max 2000 visible characters)"`
	Visibility  string                        `json:"visibility,omitempty" enum:"private,published" doc:"Initial visibility for root collections (defaults to private; publishing requires curator/admin)"`
	Settings    *CreateCollectionSettingsBody `json:"settings,omitempty" doc:"Optional study defaults and language settings"`
}

// CreateCollectionInput is the Huma request wrapper for POST /api/v1/collections.
type CreateCollectionInput struct {
	Body CreateCollectionBody
}

// CreateCollectionOutput is the Huma 201 Created response for POST /api/v1/collections.
type CreateCollectionOutput struct {
	Location string `header:"Location" doc:"Canonical URI of the created collection"`
	Body     CollectionDetailDTO
}

// GetCollectionInput is the Huma request wrapper for GET /api/v1/collections/{collectionId}.
type GetCollectionInput struct {
	CollectionID string `path:"collectionId" doc:"Opaque collection public ID"`
	Locale       string `query:"locale" default:"en" maxLength:"16" doc:"Display locale"`
}

// GetCollectionOutput is the Huma response for GET /api/v1/collections/{collectionId}.
type GetCollectionOutput struct {
	Body CollectionDetailDTO
}

// PatchCollectionSettingsBody carries partial updates (including null to clear on children) for collection settings.
type PatchCollectionSettingsBody struct {
	DefaultIncludeComponents server.Optional[string]   `json:"defaultIncludeComponents,omitzero" enum:"none,direct,recursive" doc:"Set or clear (null) default component expansion mode"`
	DefaultSkipEarlierItems  server.Optional[bool]     `json:"defaultSkipEarlierItems,omitzero" doc:"Set or clear (null) default skip-earlier-items toggle"`
	EnabledLocales           server.Optional[[]string] `json:"enabledLocales,omitzero" maxItems:"32" doc:"Updated enabled content locales (root collections only; at least 1 required)"`
	PrimaryLocale            server.Optional[string]   `json:"primaryLocale,omitzero" maxLength:"16" doc:"Updated primary content locale (root collections only; must be in enabledLocales)"`
}

// PatchCollectionBody is the JSON request body for PATCH /api/v1/collections/{collectionId}.
type PatchCollectionBody struct {
	Title       server.PatchValue[string]    `json:"title,omitzero" maxLength:"120" doc:"Updated title (1-120 characters)"`
	Description humarichtext.OptionalInput   `json:"description,omitzero" doc:"Updated description (RichDoc v1, plain string, or null; max 2000 visible characters)"`
	Visibility  server.PatchValue[string]    `json:"visibility,omitzero" enum:"private,published" doc:"Updated visibility (root collections only)"`
	Position    server.PatchValue[int]       `json:"position,omitzero" minimum:"0" doc:"Updated zero-based sibling position (child collections only)"`
	Settings    *PatchCollectionSettingsBody `json:"settings,omitempty" doc:"Partial updates to settings overrides"`
}

// PatchCollectionInput is the Huma request wrapper for PATCH /api/v1/collections/{collectionId}.
type PatchCollectionInput struct {
	CollectionID string `path:"collectionId" doc:"Opaque collection public ID"`
	Body         PatchCollectionBody
}

// PatchCollectionOutput is the Huma response for PATCH /api/v1/collections/{collectionId}.
type PatchCollectionOutput struct {
	Body CollectionDetailDTO
}

// DeleteCollectionInput is the Huma request wrapper for DELETE /api/v1/collections/{collectionId}.
type DeleteCollectionInput struct {
	CollectionID string `path:"collectionId" doc:"Opaque collection public ID"`
}

// DeleteCollectionOutput is the Huma 204 No Content response.
type DeleteCollectionOutput struct{}

// CreateChildCollectionBody is the JSON request body for POST /api/v1/collections/{collectionId}/children.
type CreateChildCollectionBody struct {
	Title       string                        `json:"title" minLength:"1" maxLength:"120" doc:"Child collection title (1-120 characters)"`
	Description humarichtext.OptionalInput    `json:"description,omitzero" doc:"Optional description (RichDoc v1, plain string, or null; max 2000 visible characters)"`
	Settings    *CreateCollectionSettingsBody `json:"settings,omitempty" doc:"Optional setting overrides (omitted fields inherit from parent)"`
}

// CreateChildCollectionInput is the Huma request wrapper for POST /api/v1/collections/{collectionId}/children.
type CreateChildCollectionInput struct {
	CollectionID string `path:"collectionId" doc:"Opaque parent collection public ID"`
	Body         CreateChildCollectionBody
}

// CreateChildCollectionOutput is the Huma 201 Created response for POST /api/v1/collections/{collectionId}/children.
type CreateChildCollectionOutput struct {
	Location string `header:"Location" doc:"Canonical URI of the created child collection"`
	Body     CollectionDetailDTO
}

// AttachChildCollectionBody is the JSON request body for POST /api/v1/collections/{collectionId}/children/attach.
type AttachChildCollectionBody struct {
	SourceCollectionID string `json:"sourceCollectionId" doc:"Opaque public ID of the source collection subtree to move or clone"`
	Mode               string `json:"mode" enum:"move,clone" doc:"Attachment mode (move or clone)"`
}

// AttachChildCollectionInput is the Huma request wrapper for POST /api/v1/collections/{collectionId}/children/attach.
type AttachChildCollectionInput struct {
	CollectionID string `path:"collectionId" doc:"Opaque target parent collection public ID"`
	Body         AttachChildCollectionBody
}

// AttachChildCollectionOutput is the Huma response for POST /api/v1/collections/{collectionId}/children/attach
// (200 OK for move, 201 Created with Location for clone).
type AttachChildCollectionOutput struct {
	Status   int
	Location string `header:"Location" hidden:"true" doc:"Canonical URI of the cloned child collection"`
	Body     CollectionDetailDTO
}

// ReorderChildCollectionsBody is the JSON request body for PUT /api/v1/collections/{collectionId}/children/order.
type ReorderChildCollectionsBody struct {
	ChildIDs []string `json:"childIds" nullable:"false" maxItems:"100" doc:"Exact permutation of all direct child public IDs"`
}

// ReorderChildCollectionsInput is the Huma request wrapper for PUT /api/v1/collections/{collectionId}/children/order.
type ReorderChildCollectionsInput struct {
	CollectionID string `path:"collectionId" doc:"Opaque parent collection public ID"`
	Body         ReorderChildCollectionsBody
}

// ReorderResultDTO reports the total count after a full reorder.
type ReorderResultDTO struct {
	Total int `json:"total" doc:"Total reordered items or child collections"`
}

// ReorderOutput is the Huma response for reorder endpoints.
type ReorderOutput struct {
	Body ReorderResultDTO
}

// CollectionKanjiReadingDTO represents a canonical reading on a kanji item summary.
type CollectionKanjiReadingDTO struct {
	Type      string `json:"type" enum:"on,kun,nanori,vocab" doc:"Reading classification (on, kun, nanori, or vocab)"`
	Reading   string `json:"reading" doc:"Kana reading stem"`
	Okurigana string `json:"okurigana" doc:"Okurigana suffix (empty if none)"`
	IsPrimary bool   `json:"isPrimary" doc:"Whether this is a primary reading"`
	IsJoyo    bool   `json:"isJoyo" doc:"Whether this is an official Joyo reading"`
	SortOrder int    `json:"sortOrder" doc:"Display sort order"`
}

// CollectionKanjiMeaningDTO represents a localized meaning on a kanji item summary.
type CollectionKanjiMeaningDTO struct {
	Text      string `json:"text" doc:"Localized kanji meaning"`
	IsPrimary bool   `json:"isPrimary" doc:"Whether this is a primary meaning"`
	SortOrder int    `json:"sortOrder" doc:"Display sort order"`
}

// CollectionVocabSummaryDTO holds vocabulary-specific summary fields on a collection item.
type CollectionVocabSummaryDTO struct {
	DisplayForm    string   `json:"displayForm" doc:"Display headword"`
	PrimaryReading string   `json:"primaryReading" doc:"Primary kana reading"`
	IsCommon       bool     `json:"isCommon" doc:"Whether this is a common word"`
	UsuallyKana    bool     `json:"usuallyKana" doc:"Whether this word is usually written in kana"`
	FrequencyRank  *int     `json:"frequencyRank,omitempty" nullable:"true" doc:"Optional frequency rank"`
	JLPTLevel      *int     `json:"jlptLevel,omitempty" nullable:"true" doc:"JLPT level (1-5)"`
	PrimaryGlosses []string `json:"primaryGlosses" nullable:"false" doc:"Locale-resolved primary sense glosses"`
	POS            []string `json:"pos" nullable:"false" doc:"Canonical part-of-speech codes"`
	KanjiIDs       []string `json:"kanjiIds" nullable:"false" doc:"Public IDs of kanji appearing in this word"`
}

// CollectionVocabSenseDTO is a compact ordered sense summary attached to effective vocab deck items.
type CollectionVocabSenseDTO struct {
	SortOrder int      `json:"sortOrder" doc:"Ordered sense index"`
	POS       []string `json:"pos" nullable:"false" doc:"Canonical part-of-speech codes"`
	Glosses   []string `json:"glosses" nullable:"false" doc:"Locale-resolved glosses"`
}

// CollectionEntrySummaryDTO summarizes an enriched radical, kanji, or vocab inside collection items.
type CollectionEntrySummaryDTO struct {
	ID           string                      `json:"id" doc:"Opaque lexicon entry public ID"`
	Kind         string                      `json:"kind" enum:"radical,kanji,vocab" doc:"Entry kind"`
	Character    *string                     `json:"character,omitempty" nullable:"true" doc:"Unicode character if present"`
	Slug         *string                     `json:"slug,omitempty" nullable:"true" doc:"Radical ASCII slug if radical"`
	DisplayName  string                      `json:"displayName" doc:"Locale-resolved display name, primary meaning, or headword"`
	StrokeCount  *int                        `json:"strokeCount,omitempty" nullable:"true" doc:"Stroke count (kanji and radicals only)"`
	JLPTLevel    *int                        `json:"jlptLevel,omitempty" nullable:"true" doc:"Optional JLPT level (1-5, kanji and vocab)"`
	JoyoGrade    *int                        `json:"joyoGrade,omitempty" nullable:"true" doc:"Optional Joyo grade (1-8, kanji only)"`
	Meanings     []CollectionKanjiMeaningDTO `json:"meanings" nullable:"false" doc:"Locale-resolved canonical meanings (kanji meanings and radical names; empty for vocab)"`
	Readings     []CollectionKanjiReadingDTO `json:"readings" nullable:"false" doc:"Canonical readings (empty for radicals)"`
	JapaneseName *string                     `json:"japaneseName,omitempty" nullable:"true" doc:"Japanese radical name (radicals only)"`
	KangxiNumber *int                        `json:"kangxiNumber,omitempty" nullable:"true" doc:"Kangxi radical number (radicals only)"`
	Positions    []string                    `json:"positions" nullable:"false" doc:"Radical structural positions (empty for non-radicals)"`
	Vocab        *CollectionVocabSummaryDTO  `json:"vocab,omitempty" doc:"Vocabulary summary payload (vocab only)"`
}

// CollectionReadingRuleDTO identifies a canonical kanji or vocab reading rule by its natural key.
type CollectionReadingRuleDTO struct {
	ReadingType string `json:"readingType" enum:"on,kun,nanori,vocab" doc:"Reading classification (on, kun, nanori, or vocab)"`
	Reading     string `json:"reading" doc:"Kana reading stem"`
	Okurigana   string `json:"okurigana" doc:"Okurigana suffix (empty if none)"`
}

// CollectionCustomReadingDTO represents an overlay-added custom reading.
type CollectionCustomReadingDTO struct {
	ReadingType string `json:"readingType" enum:"on,kun,nanori,vocab" doc:"Reading classification (on, kun, nanori, or vocab)"`
	Reading     string `json:"reading" doc:"Kana reading stem"`
	Okurigana   string `json:"okurigana" doc:"Okurigana suffix (empty if none)"`
	IsPrimary   bool   `json:"isPrimary" doc:"Whether this reading is highlighted as primary"`
	SortOrder   int    `json:"sortOrder" minimum:"0" doc:"Display sort order"`
}

// CollectionLocaleOverlayDTO holds per-locale deck-item overlay customizations in responses.
type CollectionLocaleOverlayDTO struct {
	MeaningSelectionMode string                      `json:"meaningSelectionMode" enum:"all_except_hidden,selected_only" doc:"How canonical meanings are selected for this locale"`
	MeaningRules         []string                    `json:"meaningRules" nullable:"false" maxItems:"200" doc:"Normalized lowercase canonical meaning rules for this locale (max 200)"`
	Synonyms             []string                    `json:"synonyms" nullable:"false" maxItems:"20" doc:"Custom deck synonyms for this locale (max 20)"`
	MeaningMnemonic      humarichtext.NullableDocDTO `json:"meaningMnemonic" doc:"Deck meaning mnemonic for this locale (RichDoc v1 or null)"`
	ReadingMnemonic      humarichtext.NullableDocDTO `json:"readingMnemonic" doc:"Deck reading mnemonic for this locale (kanji and vocab; RichDoc v1 or null)"`
}

// PutCollectionLocaleOverlayDTO holds per-locale deck-item overlay fields in PUT requests.
type PutCollectionLocaleOverlayDTO struct {
	MeaningSelectionMode string                     `json:"meaningSelectionMode,omitempty" default:"all_except_hidden" enum:"all_except_hidden,selected_only" doc:"How canonical meanings are selected for this locale"`
	MeaningRules         []string                   `json:"meaningRules,omitempty" nullable:"false" maxItems:"200" doc:"Normalized lowercase canonical meaning rules for this locale (max 200)"`
	Synonyms             []string                   `json:"synonyms,omitempty" nullable:"false" maxItems:"20" doc:"Custom deck synonyms for this locale (max 20)"`
	MeaningMnemonic      humarichtext.OptionalInput `json:"meaningMnemonic,omitzero" doc:"Deck meaning mnemonic for this locale (RichDoc v1, plain string, or null; max 4000 visible characters)"`
	ReadingMnemonic      humarichtext.OptionalInput `json:"readingMnemonic,omitzero" doc:"Deck reading mnemonic for this locale (kanji and vocab; RichDoc v1, plain string, or null; max 4000 visible characters)"`
}

// CollectionContentOverlayDTO is the deck-item content overlay payload.
type CollectionContentOverlayDTO struct {
	ReadingSelectionMode string                                `json:"readingSelectionMode" enum:"all_except_hidden,selected_only" doc:"How canonical readings are selected"`
	ReadingRules         []CollectionReadingRuleDTO            `json:"readingRules" nullable:"false" doc:"Canonical reading rules (kanji and vocab only)"`
	CustomReadings       []CollectionCustomReadingDTO          `json:"customReadings" nullable:"false" doc:"Overlay-added custom readings (kanji and vocab only)"`
	Note                 humarichtext.NullableDocDTO           `json:"note" doc:"Study note (RichDoc v1 or null)"`
	Translations         map[string]CollectionLocaleOverlayDTO `json:"translations" nullable:"false" doc:"Per-locale meaning, synonym, and mnemonic overlays keyed by locale tag"`
}

// CollectionItemOverlaySummaryDTO summarizes a collection item's deck overlay state.
type CollectionItemOverlaySummaryDTO struct {
	HasOverlay           bool                         `json:"hasOverlay" doc:"Whether the item carries any non-default deck overlay customizations"`
	EffectiveDisplayName string                       `json:"effectiveDisplayName,omitempty" doc:"Primary deck-resolved meaning or gloss after applying the deck overlay"`
	EffectiveMeanings    []string                     `json:"effectiveMeanings" nullable:"false" doc:"Concise deck-resolved active meanings or glosses for display"`
	ReadingSelectionMode string                       `json:"readingSelectionMode" enum:"all_except_hidden,selected_only" doc:"How canonical readings are selected"`
	ActiveReadingCount   int                          `json:"activeReadingCount" doc:"Number of active readings after applying the deck overlay"`
	TotalReadingCount    int                          `json:"totalReadingCount" doc:"Total non-nanori canonical readings plus active nanori and custom readings"`
	ActiveReadings       []EffectiveReadingDTO        `json:"activeReadings" nullable:"false" doc:"Active readings after applying the deck overlay"`
	CustomReadings       []CollectionCustomReadingDTO `json:"customReadings" nullable:"false" doc:"Overlay-added custom readings"`
	HasNote              bool                         `json:"hasNote" doc:"Whether the item has a deck note"`
	HasMnemonic          bool                         `json:"hasMnemonic" doc:"Whether the item has a deck meaning or reading mnemonic"`
}

// CollectionItemDTO represents a single ordered entry inside a collection.
type CollectionItemDTO struct {
	Entry          CollectionEntrySummaryDTO       `json:"entry" doc:"Resolved canonical lexicon entry summary"`
	ParentEntryID  *string                         `json:"parentEntryId" nullable:"true" doc:"Opaque parent kanji entry public ID when this item is attached under a kanji"`
	ParentRole     *string                         `json:"parentRole" nullable:"true" enum:"vocab,component" doc:"Relationship role under parentEntryId (vocab or component)"`
	Note           humarichtext.NullableDocDTO     `json:"note" doc:"Shared collection-specific study note (RichDoc v1 or null)"`
	Position       int                             `json:"position" doc:"Zero-based position in the collection"`
	OverlaySummary CollectionItemOverlaySummaryDTO `json:"overlaySummary" doc:"Compact deck-item overlay summary"`
	CreatedAt      time.Time                       `json:"createdAt" doc:"Creation timestamp in UTC ISO-8601 format"`
	UpdatedAt      time.Time                       `json:"updatedAt" doc:"Last update timestamp in UTC ISO-8601 format"`
}

// CollectionItemListDTO wraps a cursor-paginated page of collection items.
type CollectionItemListDTO struct {
	Items      []CollectionItemDTO `json:"items" nullable:"false" doc:"Matching collection items"`
	Total      int                 `json:"total" doc:"Total matching items"`
	NextCursor string              `json:"nextCursor,omitempty" doc:"Opaque cursor for fetching the next page"`
}

// ListCollectionItemsInput is the Huma request wrapper for GET /api/v1/collections/{collectionId}/items.
type ListCollectionItemsInput struct {
	CollectionID string `path:"collectionId" doc:"Opaque collection public ID"`
	Locale       string `query:"locale" default:"en" maxLength:"16" doc:"Display locale"`
	Kind         string `query:"kind" enum:"kanji,radical,vocab" doc:"Optional lexicon entry kind filter"`
	Query        string `query:"q" maxLength:"128" doc:"Search across notes, characters, slugs, and meanings"`
	Cursor       string `query:"cursor" maxLength:"128" doc:"Opaque keyset pagination cursor"`
	Limit        int    `query:"limit" default:"50" minimum:"1" maximum:"200" doc:"Page size (1-200)"`
}

// ListCollectionItemsOutput is the Huma response for GET /api/v1/collections/{collectionId}/items.
type ListCollectionItemsOutput struct {
	Body CollectionItemListDTO
}

// AddCollectionItemEntryDTO specifies a single entry, optional note, placement, expansion, and reading overlay override.
type AddCollectionItemEntryDTO struct {
	EntryID              string                     `json:"entryId" doc:"Opaque lexicon entry public ID"`
	Note                 humarichtext.OptionalInput `json:"note,omitzero" doc:"Optional shared note (RichDoc v1, plain string, or null; max 8000 visible characters)"`
	IncludeComponents    *string                    `json:"includeComponents,omitempty" enum:"none,direct,recursive" doc:"Optional per-entry override for component expansion"`
	ParentEntryID        *string                    `json:"parentEntryId,omitempty" maxLength:"32" doc:"Optional parent kanji public ID to attach this item under"`
	ParentRole           *string                    `json:"parentRole,omitempty" enum:"vocab,component" doc:"Optional relationship role under parentEntryId (auto-inferred from entry kind when omitted)"`
	InsertBeforeEntryID  *string                    `json:"insertBeforeEntryId,omitempty" maxLength:"32" doc:"Optional existing item public ID before which to insert this top-level entry"`
	ReadingSelectionMode *string                    `json:"readingSelectionMode,omitempty" enum:"all_except_hidden,selected_only" doc:"Optional override for initial reading selection mode"`
	ReadingRules         []CollectionReadingRuleDTO `json:"readingRules,omitempty" nullable:"false" maxItems:"50" doc:"Optional initial reading rules (kanji and vocab only, max 50)"`
}

// AddCollectionItemsBody is the JSON request body for POST /api/v1/collections/{collectionId}/items.
type AddCollectionItemsBody struct {
	Entries             []AddCollectionItemEntryDTO `json:"entries" nullable:"false" minItems:"1" maxItems:"100" doc:"Target entries to add"`
	IncludeComponents   *string                     `json:"includeComponents,omitempty" enum:"none,direct,recursive" doc:"Optional request-level component expansion override (defaults to effectiveSettings.defaultIncludeComponents)"`
	SkipEarlierItems    *bool                       `json:"skipEarlierItems,omitempty" doc:"Optional override to skip entries already covered earlier in the tree (defaults to effectiveSettings.defaultSkipEarlierItems)"`
	ExcludeComponentIDs []string                    `json:"excludeComponentIds,omitempty" nullable:"false" maxItems:"100" doc:"Optional auto-expanded component entry public IDs to exclude from insertion (never excludes explicitly submitted entries)"`
}

// AddCollectionItemsInput is the Huma request wrapper for POST /api/v1/collections/{collectionId}/items.
type AddCollectionItemsInput struct {
	CollectionID string `path:"collectionId" doc:"Opaque collection public ID"`
	Locale       string `query:"locale" default:"en" maxLength:"16" doc:"Display locale"`
	Body         AddCollectionItemsBody
}

// AddedCollectionItemDTO describes a newly inserted item.
type AddedCollectionItemDTO struct {
	EntryID          string  `json:"entryId" doc:"Opaque lexicon entry public ID"`
	Kind             string  `json:"kind" enum:"radical,kanji,vocab" doc:"Entry kind"`
	Character        *string `json:"character,omitempty" nullable:"true" doc:"Unicode character if present"`
	Slug             *string `json:"slug,omitempty" nullable:"true" doc:"Radical slug if radical"`
	DisplayForm      string  `json:"displayForm,omitempty" doc:"Vocab display headword (vocab only)"`
	DisplayName      string  `json:"displayName" doc:"Locale-resolved display name, primary meaning, or headword"`
	ParentEntryID    *string `json:"parentEntryId,omitempty" nullable:"true" doc:"Parent kanji entry public ID when attached"`
	ParentRole       *string `json:"parentRole" nullable:"true" enum:"vocab,component" doc:"Relationship role under parentEntryId (vocab or component)"`
	Position         int     `json:"position" doc:"Assigned zero-based position"`
	AddedAsComponent bool    `json:"addedAsComponent" doc:"True when auto-added as a component dependency"`
}

// SkippedCollectionItemDTO describes an item skipped because it was already present.
type SkippedCollectionItemDTO struct {
	EntryID     string  `json:"entryId" doc:"Opaque lexicon entry public ID"`
	Kind        string  `json:"kind" enum:"radical,kanji,vocab" doc:"Entry kind"`
	Character   *string `json:"character,omitempty" nullable:"true" doc:"Unicode character if present"`
	Slug        *string `json:"slug,omitempty" nullable:"true" doc:"Radical slug if radical"`
	DisplayForm string  `json:"displayForm,omitempty" doc:"Vocab display headword (vocab only)"`
	DisplayName string  `json:"displayName" doc:"Locale-resolved display name, primary meaning, or headword"`
}

// CoveredCollectionItemDTO describes an item skipped because an earlier collection in the tree covers it.
type CoveredCollectionItemDTO struct {
	EntryID             string              `json:"entryId" doc:"Opaque lexicon entry public ID"`
	Kind                string              `json:"kind" enum:"radical,kanji,vocab" doc:"Entry kind"`
	Character           *string             `json:"character,omitempty" nullable:"true" doc:"Unicode character if present"`
	Slug                *string             `json:"slug,omitempty" nullable:"true" doc:"Radical slug if radical"`
	DisplayForm         string              `json:"displayForm,omitempty" doc:"Vocab display headword (vocab only)"`
	DisplayName         string              `json:"displayName" doc:"Locale-resolved display name, primary meaning, or headword"`
	CoveredByCollection CollectionNavRefDTO `json:"coveredByCollection" doc:"Earliest covering collection in tree pre-order"`
}

// AddCollectionItemsResultDTO summarizes the outcome of batch adding items.
type AddCollectionItemsResultDTO struct {
	Added                        []AddedCollectionItemDTO   `json:"added" nullable:"false" doc:"Newly inserted items"`
	SkippedAlreadyPresent        []SkippedCollectionItemDTO `json:"skippedAlreadyPresent" nullable:"false" doc:"Items already present in this collection"`
	SkippedCoveredByEarlierItems []CoveredCollectionItemDTO `json:"skippedCoveredByEarlierItems" nullable:"false" doc:"Items skipped because an earlier collection in the tree covers them"`
	TotalItems                   int                        `json:"totalItems" doc:"Total items in the collection after insertion"`
}

// AddCollectionItemsOutput is the Huma response for POST /api/v1/collections/{collectionId}/items.
type AddCollectionItemsOutput struct {
	Body AddCollectionItemsResultDTO
}

// PreviewCollectionComponentEntryDTO specifies a single entry for dry-run component preview.
type PreviewCollectionComponentEntryDTO struct {
	EntryID           string  `json:"entryId" doc:"Opaque lexicon entry public ID"`
	IncludeComponents *string `json:"includeComponents,omitempty" enum:"none,direct,recursive" doc:"Optional per-entry override for component expansion"`
}

// PreviewCollectionComponentsBody is the JSON request body for POST /api/v1/collections/{collectionId}/items/preview-components.
type PreviewCollectionComponentsBody struct {
	Entries           []PreviewCollectionComponentEntryDTO `json:"entries" nullable:"false" minItems:"1" maxItems:"100" doc:"Target entries to preview component expansion for"`
	IncludeComponents *string                              `json:"includeComponents,omitempty" enum:"none,direct,recursive" doc:"Optional request-level component expansion override (defaults to effectiveSettings.defaultIncludeComponents)"`
	SkipEarlierItems  *bool                                `json:"skipEarlierItems,omitempty" doc:"Optional override to skip entries already covered earlier in the tree (defaults to effectiveSettings.defaultSkipEarlierItems)"`
}

// PreviewCollectionComponentsInput is the Huma request wrapper for POST /api/v1/collections/{collectionId}/items/preview-components.
type PreviewCollectionComponentsInput struct {
	CollectionID string `path:"collectionId" doc:"Opaque collection public ID"`
	Locale       string `query:"locale" default:"en" maxLength:"16" doc:"Display locale"`
	Body         PreviewCollectionComponentsBody
}

// PreviewComponentItemDTO describes an auto-expanded component entry that would be newly added.
type PreviewComponentItemDTO struct {
	EntryID       string  `json:"entryId" doc:"Opaque lexicon entry public ID"`
	Kind          string  `json:"kind" enum:"radical,kanji,vocab" doc:"Entry kind"`
	Character     *string `json:"character,omitempty" nullable:"true" doc:"Unicode character if present"`
	Slug          *string `json:"slug,omitempty" nullable:"true" doc:"Radical slug if radical"`
	DisplayName   string  `json:"displayName" doc:"Locale-resolved display name, primary meaning, or headword"`
	ParentEntryID *string `json:"parentEntryId" nullable:"true" doc:"Opaque public ID of the introducing top-level kanji when this component will auto-nest"`
}

// PreviewCollectionComponentsResultDTO summarizes a dry-run component expansion preview.
type PreviewCollectionComponentsResultDTO struct {
	Components                   []PreviewComponentItemDTO  `json:"components" nullable:"false" doc:"Auto-expanded component entries that would be newly added"`
	SkippedAlreadyPresentCount   int                        `json:"skippedAlreadyPresentCount" doc:"Count of expanded component candidates already present in this collection"`
	SkippedCoveredByEarlierItems []CoveredCollectionItemDTO `json:"skippedCoveredByEarlierItems" nullable:"false" doc:"Expanded component candidates skipped because an earlier collection in the tree covers them"`
}

// PreviewCollectionComponentsOutput is the Huma response for POST /api/v1/collections/{collectionId}/items/preview-components.
type PreviewCollectionComponentsOutput struct {
	Body PreviewCollectionComponentsResultDTO
}

// CheckCollectionItemPresenceBody is the JSON request body for POST /api/v1/collections/{collectionId}/items/presence.
type CheckCollectionItemPresenceBody struct {
	EntryIDs []string `json:"entryIds" nullable:"false" minItems:"1" maxItems:"500" doc:"Lexicon entry public IDs to check (1-500)"`
}

// CheckCollectionItemPresenceInput is the Huma request wrapper for POST /api/v1/collections/{collectionId}/items/presence.
type CheckCollectionItemPresenceInput struct {
	CollectionID string `path:"collectionId" doc:"Opaque collection public ID"`
	Body         CheckCollectionItemPresenceBody
}

// CollectionItemPresenceDTO summarizes which entries exist in the deck or earlier tree collections.
type CollectionItemPresenceDTO struct {
	PresentIDs       []string                       `json:"presentIds" nullable:"false" doc:"Entry public IDs already present in this collection"`
	CoveredByEarlier map[string]CollectionNavRefDTO `json:"coveredByEarlier" nullable:"false" doc:"Map from entry public ID to earliest covering collection in the tree"`
}

// CheckCollectionItemPresenceOutput is the Huma response for POST /api/v1/collections/{collectionId}/items/presence.
type CheckCollectionItemPresenceOutput struct {
	Body CollectionItemPresenceDTO
}

// MoveCollectionItemBody is the JSON request body for POST /api/v1/collections/{collectionId}/items/{entryId}/move.
type MoveCollectionItemBody struct {
	TargetCollectionID string `json:"targetCollectionId" doc:"Opaque public ID of the destination editable collection"`
}

// MoveCollectionItemInput is the Huma request wrapper for POST /api/v1/collections/{collectionId}/items/{entryId}/move.
type MoveCollectionItemInput struct {
	CollectionID string `path:"collectionId" doc:"Opaque source collection public ID"`
	EntryID      string `path:"entryId" doc:"Opaque lexicon entry public ID"`
	Locale       string `query:"locale" default:"en" maxLength:"16" doc:"Display locale"`
	Body         MoveCollectionItemBody
}

// MoveCollectionItemOutput is the Huma response for POST /api/v1/collections/{collectionId}/items/{entryId}/move.
type MoveCollectionItemOutput struct {
	Body CollectionItemDTO
}

// PatchCollectionItemBody is the JSON request body for PATCH /api/v1/collections/{collectionId}/items/{entryId}.
type PatchCollectionItemBody struct {
	Note          humarichtext.OptionalInput `json:"note,omitzero" doc:"Updated shared note (RichDoc v1, plain string, or null; max 8000 visible characters)"`
	Position      server.PatchValue[int]     `json:"position,omitzero" minimum:"0" doc:"Updated zero-based position"`
	ParentEntryID server.Optional[string]    `json:"parentEntryId,omitzero" maxLength:"32" doc:"Attach to a kanji public ID, re-parent, or set null to detach"`
	ParentRole    server.Optional[string]    `json:"parentRole,omitzero" enum:"vocab,component" doc:"Optional relationship role under parentEntryId (auto-inferred when omitted; cleared when detaching)"`
}

// PatchCollectionItemInput is the Huma request wrapper for PATCH /api/v1/collections/{collectionId}/items/{entryId}.
type PatchCollectionItemInput struct {
	CollectionID string `path:"collectionId" doc:"Opaque collection public ID"`
	EntryID      string `path:"entryId" doc:"Opaque lexicon entry public ID"`
	Locale       string `query:"locale" default:"en" maxLength:"16" doc:"Display locale"`
	Body         PatchCollectionItemBody
}

// PatchCollectionItemOutput is the Huma response for PATCH /api/v1/collections/{collectionId}/items/{entryId}.
type PatchCollectionItemOutput struct {
	Body CollectionItemDTO
}

// PutCollectionItemOverlayBody is the JSON request body for PUT /api/v1/collections/{collectionId}/items/{entryId}/overlay.
type PutCollectionItemOverlayBody struct {
	ReadingSelectionMode string                                   `json:"readingSelectionMode,omitempty" default:"all_except_hidden" enum:"all_except_hidden,selected_only" doc:"How canonical readings are selected"`
	ReadingRules         []CollectionReadingRuleDTO               `json:"readingRules,omitempty" nullable:"false" maxItems:"50" doc:"Canonical reading rules (kanji and vocab only, max 50)"`
	CustomReadings       []CollectionCustomReadingDTO             `json:"customReadings,omitempty" nullable:"false" maxItems:"20" doc:"Custom readings (kanji and vocab only, max 20)"`
	Note                 humarichtext.OptionalInput               `json:"note,omitzero" doc:"Deck-item study note (RichDoc v1, plain string, or null; max 8000 visible characters)"`
	Translations         map[string]PutCollectionLocaleOverlayDTO `json:"translations,omitempty" maxProperties:"32" doc:"Per-locale meaning, synonym, and mnemonic overlays for enabled deck locales"`
}

// PutCollectionItemOverlayInput is the Huma request wrapper for PUT /api/v1/collections/{collectionId}/items/{entryId}/overlay.
type PutCollectionItemOverlayInput struct {
	CollectionID string `path:"collectionId" doc:"Opaque collection public ID"`
	EntryID      string `path:"entryId" doc:"Opaque lexicon entry public ID"`
	Body         PutCollectionItemOverlayBody
}

// PutCollectionItemOverlayOutput is the Huma response for PUT /api/v1/collections/{collectionId}/items/{entryId}/overlay.
type PutCollectionItemOverlayOutput struct {
	Body CollectionContentOverlayDTO
}

// PatchCollectionItemOverlayBody is the JSON request body for PATCH /api/v1/collections/{collectionId}/items/{entryId}/overlay.
type PatchCollectionItemOverlayBody struct {
	ReadingSelectionMode server.PatchValue[string]                       `json:"readingSelectionMode,omitzero" enum:"all_except_hidden,selected_only" doc:"Updated reading selection mode"`
	ReadingRules         server.PatchValue[[]CollectionReadingRuleDTO]   `json:"readingRules,omitzero" maxItems:"50" doc:"Replacement canonical reading rules (kanji and vocab only, max 50)"`
	CustomReadings       server.PatchValue[[]CollectionCustomReadingDTO] `json:"customReadings,omitzero" maxItems:"20" doc:"Replacement custom readings (kanji and vocab only, max 20)"`
	Note                 humarichtext.OptionalInput                      `json:"note,omitzero" doc:"Updated deck-item study note (RichDoc v1, plain string, or null; max 8000 visible characters)"`
}

// PatchCollectionItemOverlayInput is the Huma request wrapper for PATCH /api/v1/collections/{collectionId}/items/{entryId}/overlay.
type PatchCollectionItemOverlayInput struct {
	CollectionID string `path:"collectionId" doc:"Opaque collection public ID"`
	EntryID      string `path:"entryId" doc:"Opaque lexicon entry public ID"`
	Body         PatchCollectionItemOverlayBody
}

// PatchCollectionItemOverlayOutput is the Huma response for PATCH /api/v1/collections/{collectionId}/items/{entryId}/overlay.
type PatchCollectionItemOverlayOutput struct {
	Body CollectionContentOverlayDTO
}

// FuriganaSegmentDTO represents a surface text run and optional ruby reading.
type FuriganaSegmentDTO struct {
	Text string `json:"text" doc:"Surface text segment"`
	Ruby string `json:"ruby,omitempty" doc:"Optional kana ruby reading"`
}

// VocabSuggestionMatchedReadingDTO records how the target kanji is read in a suggested word.
type VocabSuggestionMatchedReadingDTO struct {
	Reading     string `json:"reading" doc:"Surface kana matched to the target kanji"`
	IsIrregular bool   `json:"isIrregular" doc:"True when the reading is irregular or jukujikun"`
}

// VocabSuggestionMissingKanjiDTO describes a primary-form kanji absent from the current deck tree.
type VocabSuggestionMissingKanjiDTO struct {
	EntryID        string `json:"entryId" doc:"Opaque kanji entry public ID"`
	Literal        string `json:"literal" doc:"Kanji character"`
	PrimaryMeaning string `json:"primaryMeaning" doc:"Locale-resolved primary meaning"`
	InLearnedSet   bool   `json:"inLearnedSet" doc:"Whether this kanji is in the learner's known/learned set"`
}

// VocabSuggestionDTO represents one suggested vocabulary word for a kanji inside a collection.
type VocabSuggestionDTO struct {
	EntryID              string                             `json:"entryId" doc:"Opaque vocab entry public ID"`
	DisplayForm          string                             `json:"displayForm" doc:"Primary display headword"`
	PrimaryReading       string                             `json:"primaryReading" doc:"Primary kana reading"`
	FuriganaSegments     []FuriganaSegmentDTO               `json:"furiganaSegments" nullable:"false" doc:"Furigana ruby segments for the headword"`
	MatchedKanjiReadings []VocabSuggestionMatchedReadingDTO `json:"matchedKanjiReadings" nullable:"false" doc:"How the target kanji is read inside this word"`
	Glosses              []string                           `json:"glosses" nullable:"false" doc:"Locale-resolved primary sense glosses"`
	POS                  []string                           `json:"pos" nullable:"false" doc:"Canonical part-of-speech codes"`
	IsCommon             bool                               `json:"isCommon" doc:"Whether this is a common word"`
	UsuallyKana          bool                               `json:"usuallyKana" doc:"Whether this word is usually written in kana"`
	FrequencyRank        *int                               `json:"frequencyRank,omitempty" nullable:"true" doc:"Optional frequency rank"`
	FrequencySortKey     int                                `json:"frequencySortKey" doc:"Numeric sort key used for frequency ordering"`
	AlreadyInDeck        bool                               `json:"alreadyInDeck" doc:"Whether this word is already in the target collection"`
	AttachedUnderKanjiID *string                            `json:"attachedUnderKanjiId" nullable:"true" doc:"Parent kanji public ID if already attached in this collection"`
	CoveredByEarlier     *CollectionNavRefDTO               `json:"coveredByEarlier,omitempty" doc:"Earliest covering collection if already present earlier in the tree"`
	MissingKanji         []VocabSuggestionMissingKanjiDTO   `json:"missingKanji" nullable:"false" doc:"Primary-form kanji missing from the deck tree"`
}

// VocabSuggestionReadingFacetDTO summarizes a reading filter chip for the target kanji.
type VocabSuggestionReadingFacetDTO struct {
	FilterValue    string `json:"filterValue" doc:"Value to pass as the reading query parameter"`
	Label          string `json:"label" doc:"Display label for the reading chip"`
	ReadingType    string `json:"readingType" doc:"Reading classification (on, kun, other, irregular)"`
	Reading        string `json:"reading" doc:"Kana reading stem"`
	Okurigana      string `json:"okurigana" doc:"Okurigana suffix if any"`
	IsActiveInDeck bool   `json:"isActiveInDeck" doc:"Whether this reading is currently active on the kanji in this deck"`
	MatchCount     int    `json:"matchCount" doc:"Matching vocab count in the effective scope before reading filtering"`
}

// VocabSuggestionScopeMetaDTO reports how the suggestion scope resolved.
type VocabSuggestionScopeMetaDTO struct {
	RequestedScope            string `json:"requestedScope" enum:"deck,learned,all" doc:"Caller-requested kanji scope"`
	EffectiveScope            string `json:"effectiveScope" enum:"deck,learned,all" doc:"Applied kanji scope after fallback checks"`
	DeckKanjiCount            int    `json:"deckKanjiCount" doc:"Distinct kanji covered by this collection and earlier tree collections"`
	EarlierCollectionCount    int    `json:"earlierCollectionCount" doc:"Number of earlier collections in pre-order tree traversal"`
	ExternalLearnedKanjiCount int    `json:"externalLearnedKanjiCount" doc:"Number of learned kanji outside the deck tree"`
	LearnedScopeAvailable     bool   `json:"learnedScopeAvailable" doc:"Whether learned-kanji filtering is available for this instance"`
}

// VocabSuggestionsDTO is the paginated smart vocab discovery response.
type VocabSuggestionsDTO struct {
	Items         []VocabSuggestionDTO             `json:"items" nullable:"false" doc:"Ranked vocabulary suggestions"`
	Total         int                              `json:"total" doc:"Total matching suggestions across all pages"`
	NextCursor    string                           `json:"nextCursor,omitempty" doc:"Opaque cursor for fetching the next page"`
	ReadingFacets []VocabSuggestionReadingFacetDTO `json:"readingFacets" nullable:"false" doc:"Reading filter chips computed before applying the reading filter"`
	ScopeMeta     VocabSuggestionScopeMetaDTO      `json:"scopeMeta" doc:"Effective scope resolution metadata"`
}

// ListVocabSuggestionsInput is the Huma request wrapper for GET /api/v1/collections/{collectionId}/kanji/{kanjiId}/vocab-suggestions.
type ListVocabSuggestionsInput struct {
	CollectionID       string `path:"collectionId" doc:"Opaque collection public ID"`
	KanjiID            string `path:"kanjiId" doc:"Opaque target kanji entry public ID"`
	Scope              string `query:"scope" default:"deck" enum:"deck,learned,all" doc:"Known-kanji restriction scope"`
	Reading            string `query:"reading" maxLength:"64" doc:"Filter by kanji reading (exact reading, reading.okurigana, all, or irregular)"`
	IncludeUsuallyKana bool   `query:"includeUsuallyKana" default:"false" doc:"Include words usually written in kana"`
	Query              string `query:"q" maxLength:"128" doc:"Optional vocab search query"`
	Locale             string `query:"locale" default:"en" maxLength:"16" doc:"Display locale"`
	Cursor             string `query:"cursor" maxLength:"128" doc:"Opaque keyset pagination cursor"`
	Limit              int    `query:"limit" default:"25" minimum:"1" maximum:"100" doc:"Page size (1-100)"`
}

// ListVocabSuggestionsOutput is the Huma response for smart vocab discovery.
type ListVocabSuggestionsOutput struct {
	Body VocabSuggestionsDTO
}

// ExternalKanjiVocabRefDTO identifies a vocab item referencing an external kanji.
type ExternalKanjiVocabRefDTO struct {
	EntryID         string `json:"entryId" doc:"Opaque vocab entry public ID"`
	DisplayForm     string `json:"displayForm" doc:"Vocab display headword"`
	CollectionID    string `json:"collectionId" doc:"Opaque collection public ID containing this vocab"`
	CollectionTitle string `json:"collectionTitle" doc:"Title of the collection containing this vocab"`
}

// ExternalKanjiItemDTO describes an external kanji dependency inside a deck or subtree.
type ExternalKanjiItemDTO struct {
	EntryID           string                     `json:"entryId" doc:"Opaque kanji entry public ID"`
	Character         string                     `json:"character" doc:"Kanji character"`
	PrimaryMeaning    string                     `json:"primaryMeaning" doc:"Locale-resolved primary meaning"`
	ReferencedByVocab []ExternalKanjiVocabRefDTO `json:"referencedByVocab" nullable:"false" doc:"Vocab entries requiring this kanji"`
}

// ExternalKanjiReportDTO summarizes external kanji dependencies for share/publish warnings.
type ExternalKanjiReportDTO struct {
	ExternalKanjiCount int                    `json:"externalKanjiCount" doc:"Number of distinct external kanji dependencies"`
	AffectedVocabCount int                    `json:"affectedVocabCount" doc:"Number of distinct vocab items relying on external kanji"`
	Items              []ExternalKanjiItemDTO `json:"items" nullable:"false" doc:"External kanji dependencies sorted by character"`
}

// GetExternalKanjiInput is the Huma request wrapper for GET /api/v1/collections/{collectionId}/external-kanji.
type GetExternalKanjiInput struct {
	CollectionID          string `path:"collectionId" doc:"Opaque collection public ID"`
	Locale                string `query:"locale" default:"en" maxLength:"16" doc:"Display locale"`
	IncludeSubcollections bool   `query:"includeSubcollections" default:"true" doc:"Inspect descendant collections in addition to the target collection"`
}

// GetExternalKanjiOutput is the Huma response for GET /api/v1/collections/{collectionId}/external-kanji.
type GetExternalKanjiOutput struct {
	Body ExternalKanjiReportDTO
}

// GetCollectionItemEffectiveInput is the Huma request wrapper for GET /api/v1/collections/{collectionId}/items/{entryId}/effective.
type GetCollectionItemEffectiveInput struct {
	CollectionID string `path:"collectionId" doc:"Opaque collection public ID"`
	EntryID      string `path:"entryId" doc:"Opaque lexicon entry public ID"`
	Locale       string `query:"locale" default:"en" maxLength:"16" doc:"Display locale"`
}

// EffectiveReadingDTO represents a resolved reading with originating layer attribution.
type EffectiveReadingDTO struct {
	ReadingType string `json:"readingType" enum:"on,kun,nanori,vocab" doc:"Reading classification"`
	Reading     string `json:"reading" doc:"Kana reading stem"`
	Okurigana   string `json:"okurigana" doc:"Okurigana suffix"`
	IsPrimary   bool   `json:"isPrimary" doc:"Whether this reading is primary"`
	IsJoyo      bool   `json:"isJoyo" doc:"Whether this is a canonical Joyo reading"`
	SortOrder   int    `json:"sortOrder" doc:"Display sort order"`
	Source      string `json:"source" enum:"base,collection" doc:"Originating overlay layer"`
}

// CanonicalReadingDTO represents a hidden canonical reading.
type CanonicalReadingDTO struct {
	ReadingType string `json:"readingType" enum:"on,kun,nanori,vocab" doc:"Reading classification"`
	Reading     string `json:"reading" doc:"Kana reading stem"`
	Okurigana   string `json:"okurigana" doc:"Okurigana suffix"`
	IsPrimary   bool   `json:"isPrimary" doc:"Whether this reading is primary"`
	IsJoyo      bool   `json:"isJoyo" doc:"Whether this is an official Joyo reading"`
	SortOrder   int    `json:"sortOrder" doc:"Display sort order"`
}

// EffectiveMeaningDTO represents a resolved meaning or synonym with originating layer attribution.
type EffectiveMeaningDTO struct {
	Locale    string `json:"locale" doc:"Meaning or synonym locale"`
	Meaning   string `json:"meaning" doc:"Meaning or synonym text"`
	IsPrimary bool   `json:"isPrimary" doc:"Whether this is a primary meaning"`
	SortOrder int    `json:"sortOrder" doc:"Display sort order"`
	Source    string `json:"source" enum:"base,collection" doc:"Originating overlay layer"`
}

// CanonicalMeaningDTO represents a hidden canonical meaning.
type CanonicalMeaningDTO struct {
	Locale    string `json:"locale" doc:"Meaning locale"`
	Meaning   string `json:"meaning" doc:"Meaning text"`
	IsPrimary bool   `json:"isPrimary" doc:"Whether this is a primary meaning"`
	SortOrder int    `json:"sortOrder" doc:"Display sort order"`
}

// EffectiveCollectionItemDTO holds the Base -> Deck resolved view plus deck language and raw deck overlay metadata.
type EffectiveCollectionItemDTO struct {
	Entry                    CollectionEntrySummaryDTO   `json:"entry" doc:"Canonical lexicon entry summary"`
	ParentEntryID            *string                     `json:"parentEntryId" nullable:"true" doc:"Opaque parent kanji entry public ID when this item is attached under a kanji"`
	ParentRole               *string                     `json:"parentRole" nullable:"true" enum:"vocab,component" doc:"Relationship role under parentEntryId (vocab or component)"`
	EnabledLocales           []string                    `json:"enabledLocales" nullable:"false" doc:"Enabled content locales inherited from the root deck"`
	PrimaryLocale            string                      `json:"primaryLocale" doc:"Primary content locale inherited from the root deck"`
	ActiveLocale             string                      `json:"activeLocale" doc:"Resolved deck locale used for this request"`
	ResolvedMeaningLocale    string                      `json:"resolvedMeaningLocale" doc:"Locale that supplied the resolved meanings (may fall back if activeLocale has no meanings)"`
	Readings                 []EffectiveReadingDTO       `json:"readings" nullable:"false" doc:"Resolved visible readings"`
	HiddenCanonicalReadings  []CanonicalReadingDTO       `json:"hiddenCanonicalReadings" nullable:"false" doc:"Canonical readings hidden by the deck overlay"`
	Meanings                 []EffectiveMeaningDTO       `json:"meanings" nullable:"false" doc:"Resolved visible meanings and deck synonyms"`
	HiddenCanonicalMeanings  []CanonicalMeaningDTO       `json:"hiddenCanonicalMeanings" nullable:"false" doc:"Canonical meanings hidden by the deck overlay"`
	MeaningMnemonic          humarichtext.NullableDocDTO `json:"meaningMnemonic" doc:"Resolved meaning mnemonic (RichDoc v1 or null)"`
	MeaningMnemonicSource    string                      `json:"meaningMnemonicSource" enum:"base,collection" doc:"Originating layer of meaningMnemonic"`
	MeaningMnemonicLocale    string                      `json:"meaningMnemonicLocale" doc:"Locale of resolved meaningMnemonic (empty when no mnemonic exists)"`
	ReadingMnemonic          humarichtext.NullableDocDTO `json:"readingMnemonic" doc:"Resolved reading mnemonic (RichDoc v1 or null)"`
	ReadingMnemonicSource    string                      `json:"readingMnemonicSource" enum:"base,collection" doc:"Originating layer of readingMnemonic"`
	ReadingMnemonicLocale    string                      `json:"readingMnemonicLocale" doc:"Locale of resolved readingMnemonic (empty when no mnemonic exists)"`
	CanonicalMeaningMnemonic humarichtext.NullableDocDTO `json:"canonicalMeaningMnemonic" doc:"Canonical lexicon meaning mnemonic for optional peek (RichDoc v1 or null)"`
	CanonicalReadingMnemonic humarichtext.NullableDocDTO `json:"canonicalReadingMnemonic" doc:"Canonical lexicon reading mnemonic for optional peek (RichDoc v1 or null)"`
	DeckNote                 humarichtext.NullableDocDTO `json:"deckNote" doc:"Deck-item study note (RichDoc v1 or null)"`
	DeckOverlay              CollectionContentOverlayDTO `json:"deckOverlay" doc:"Raw deck-item overlay"`
	VocabSenses              []CollectionVocabSenseDTO   `json:"vocabSenses,omitempty" nullable:"false" doc:"Compact ordered vocab senses with POS and locale-resolved glosses (vocab only)"`
}

// GetCollectionItemEffectiveOutput is the Huma response for GET /api/v1/collections/{collectionId}/items/{entryId}/effective.
type GetCollectionItemEffectiveOutput struct {
	Body EffectiveCollectionItemDTO
}

// RemoveCollectionItemInput is the Huma request wrapper for DELETE /api/v1/collections/{collectionId}/items/{entryId}.
type RemoveCollectionItemInput struct {
	CollectionID string `path:"collectionId" doc:"Opaque collection public ID"`
	EntryID      string `path:"entryId" doc:"Opaque lexicon entry public ID"`
}

// ReorderCollectionItemsBody is the JSON request body for PUT /api/v1/collections/{collectionId}/items/order.
type ReorderCollectionItemsBody struct {
	EntryIDs []string `json:"entryIds" nullable:"false" maxItems:"2500" doc:"Exact permutation of all entry public IDs in the collection"`
}

// ReorderCollectionItemsInput is the Huma request wrapper for PUT /api/v1/collections/{collectionId}/items/order.
type ReorderCollectionItemsInput struct {
	CollectionID string `path:"collectionId" doc:"Opaque collection public ID"`
	Body         ReorderCollectionItemsBody
}

// CloneCollectionBody is the JSON request body for POST /api/v1/collections/{collectionId}/clone.
type CloneCollectionBody struct {
	Title        *string                    `json:"title,omitempty" maxLength:"120" doc:"Optional replacement title"`
	Description  humarichtext.OptionalInput `json:"description,omitzero" doc:"Optional replacement description (RichDoc v1, plain string, or null; max 2000 visible characters)"`
	IncludeNotes *bool                      `json:"includeNotes,omitempty" doc:"Copy shared item notes (defaults to true)"`
}

// CloneCollectionInput is the Huma request wrapper for POST /api/v1/collections/{collectionId}/clone.
type CloneCollectionInput struct {
	CollectionID string `path:"collectionId" doc:"Opaque collection public ID"`
	Body         CloneCollectionBody
}

// CloneCollectionOutput is the Huma 201 Created response for POST /api/v1/collections/{collectionId}/clone.
type CloneCollectionOutput struct {
	Location string `header:"Location" doc:"Canonical URI of the cloned root collection"`
	Body     CollectionDetailDTO
}

// CollectionPathInput identifies a collection by public ID.
type CollectionPathInput struct {
	CollectionID string `path:"collectionId" doc:"Opaque collection public ID"`
}

// CollectionSubscriptionDTO describes a user's subscription to a root collection.
type CollectionSubscriptionDTO struct {
	CollectionID string    `json:"collectionId" doc:"Opaque collection public ID"`
	SubscribedAt time.Time `json:"subscribedAt" doc:"Subscription timestamp in UTC ISO-8601 format"`
}

// SubscribeCollectionOutput is the Huma response for PUT /api/v1/collections/{collectionId}/subscription.
type SubscribeCollectionOutput struct {
	Body CollectionSubscriptionDTO
}

// CollectionMemberDTO represents a user's explicit ReBAC role on a root collection.
type CollectionMemberDTO struct {
	UserID      string    `json:"userId" doc:"Opaque user public ID"`
	Username    string    `json:"username" doc:"Username"`
	DisplayName string    `json:"displayName" doc:"Display name"`
	Role        string    `json:"role" enum:"viewer,editor" doc:"Membership role"`
	CreatedAt   time.Time `json:"createdAt" doc:"Creation timestamp in UTC ISO-8601 format"`
	UpdatedAt   time.Time `json:"updatedAt" doc:"Last update timestamp in UTC ISO-8601 format"`
}

// CollectionMemberListDTO wraps the member list for a root collection.
type CollectionMemberListDTO struct {
	Items []CollectionMemberDTO `json:"items" nullable:"false" doc:"Collection members"`
	Total int                   `json:"total" doc:"Total number of members"`
}

// ListCollectionMembersOutput is the Huma response for GET /api/v1/collections/{collectionId}/members.
type ListCollectionMembersOutput struct {
	Body CollectionMemberListDTO
}

// AddCollectionMemberBody is the JSON request body for POST /api/v1/collections/{collectionId}/members.
type AddCollectionMemberBody struct {
	Username string `json:"username" minLength:"1" maxLength:"64" doc:"Exact target username"`
	Role     string `json:"role" enum:"viewer,editor" doc:"Role to grant"`
}

// AddCollectionMemberInput is the Huma request wrapper for POST /api/v1/collections/{collectionId}/members.
type AddCollectionMemberInput struct {
	CollectionID string `path:"collectionId" doc:"Opaque root collection public ID"`
	Body         AddCollectionMemberBody
}

// AddCollectionMemberOutput is the Huma 201 Created response for POST /api/v1/collections/{collectionId}/members.
type AddCollectionMemberOutput struct {
	Location string `header:"Location" doc:"Canonical URI of the created member"`
	Body     CollectionMemberDTO
}

// PatchCollectionMemberBody is the JSON request body for PATCH /api/v1/collections/{collectionId}/members/{userId}.
type PatchCollectionMemberBody struct {
	Role string `json:"role" enum:"viewer,editor" doc:"Updated role"`
}

// PatchCollectionMemberInput is the Huma request wrapper for PATCH /api/v1/collections/{collectionId}/members/{userId}.
type PatchCollectionMemberInput struct {
	CollectionID string `path:"collectionId" doc:"Opaque root collection public ID"`
	UserID       string `path:"userId" doc:"Opaque member user public ID"`
	Body         PatchCollectionMemberBody
}

// PatchCollectionMemberOutput is the Huma response for PATCH /api/v1/collections/{collectionId}/members/{userId}.
type PatchCollectionMemberOutput struct {
	Body CollectionMemberDTO
}

// RemoveCollectionMemberInput is the Huma request wrapper for DELETE /api/v1/collections/{collectionId}/members/{userId}.
type RemoveCollectionMemberInput struct {
	CollectionID string `path:"collectionId" doc:"Opaque root collection public ID"`
	UserID       string `path:"userId" doc:"Opaque member user public ID"`
}

// --- Input & Domain <-> DTO Mappers ---

func toCreateSettingsInput(b *CreateCollectionSettingsBody) *CreateSettingsInput {
	if b == nil {
		return nil
	}
	out := &CreateSettingsInput{
		DefaultSkipEarlierItems: b.DefaultSkipEarlierItems,
		EnabledLocales:          b.EnabledLocales,
		PrimaryLocale:           b.PrimaryLocale,
	}
	if b.DefaultIncludeComponents != nil {
		m := IncludeComponentsMode(*b.DefaultIncludeComponents)
		out.DefaultIncludeComponents = &m
	}
	return out
}

func toPatchSettingsInput(b *PatchCollectionSettingsBody) *PatchSettingsInput {
	if b == nil {
		return nil
	}
	return &PatchSettingsInput{
		HasDefaultIncludeComponents:  b.DefaultIncludeComponents.Set,
		DefaultIncludeComponentsNull: b.DefaultIncludeComponents.Null,
		DefaultIncludeComponents:     IncludeComponentsMode(b.DefaultIncludeComponents.Value),
		HasDefaultSkipEarlierItems:   b.DefaultSkipEarlierItems.Set,
		DefaultSkipEarlierItemsNull:  b.DefaultSkipEarlierItems.Null,
		DefaultSkipEarlierItems:      b.DefaultSkipEarlierItems.Value,
		HasEnabledLocales:            b.EnabledLocales.Set,
		EnabledLocalesNull:           b.EnabledLocales.Null,
		EnabledLocales:               b.EnabledLocales.Value,
		HasPrimaryLocale:             b.PrimaryLocale.Set,
		PrimaryLocaleNull:            b.PrimaryLocale.Null,
		PrimaryLocale:                b.PrimaryLocale.Value,
	}
}

func toPermissionsDTO(p authz.CollectionPermissions) CollectionPermissionsDTO {
	return CollectionPermissionsDTO(p)
}

func toCollectionSettingsDTO(s CollectionSettings) CollectionSettingsDTO {
	var incPtr *string
	if s.DefaultIncludeComponents != nil {
		str := string(*s.DefaultIncludeComponents)
		incPtr = &str
	}
	return CollectionSettingsDTO{
		DefaultIncludeComponents: incPtr,
		DefaultSkipEarlierItems:  s.DefaultSkipEarlierItems,
		EnabledLocales:           s.EnabledLocales,
		PrimaryLocale:            s.PrimaryLocale,
	}
}

func toEffectiveSettingsDTO(e EffectiveCollectionSettings) EffectiveCollectionSettingsDTO {
	locs := make([]string, 0, len(e.EnabledLocales))
	locs = append(locs, e.EnabledLocales...)
	return EffectiveCollectionSettingsDTO{
		DefaultIncludeComponents: string(e.DefaultIncludeComponents),
		DefaultSkipEarlierItems:  e.DefaultSkipEarlierItems,
		EnabledLocales:           locs,
		PrimaryLocale:            e.PrimaryLocale,
	}
}

func toCollectionNavRefDTO(r CollectionNavRef) CollectionNavRefDTO {
	return CollectionNavRefDTO(r)
}

func toCollectionSummaryDTO(s CollectionSummary) CollectionSummaryDTO {
	return CollectionSummaryDTO{
		ID:                s.ID,
		Title:             s.Title,
		Description:       humarichtext.NewNullableDocDTO(s.Description),
		Visibility:        string(s.Visibility),
		PublishedAt:       s.PublishedAt,
		Owner:             CollectionOwnerDTO(s.Owner),
		MyRole:            string(s.MyRole),
		IsSubscribed:      s.IsSubscribed,
		ItemCount:         s.ItemCount,
		ChildCount:        s.ChildCount,
		SubscriberCount:   s.SubscriberCount,
		ContainsEntry:     s.ContainsEntry,
		Settings:          toCollectionSettingsDTO(s.Settings),
		EffectiveSettings: toEffectiveSettingsDTO(s.EffectiveSettings),
		Permissions:       toPermissionsDTO(s.Permissions),
		CreatedAt:         s.CreatedAt.UTC(),
		UpdatedAt:         s.UpdatedAt.UTC(),
	}
}

func toCollectionDetailDTO(d CollectionDetail) CollectionDetailDTO {
	ancestors := make([]CollectionAncestorRefDTO, 0, len(d.Ancestors))
	for _, a := range d.Ancestors {
		ancestors = append(ancestors, CollectionAncestorRefDTO(a))
	}
	children := make([]ChildCollectionSummaryDTO, 0, len(d.Children))
	for _, ch := range d.Children {
		children = append(children, ChildCollectionSummaryDTO{
			ID:                ch.ID,
			Title:             ch.Title,
			Description:       humarichtext.NewNullableDocDTO(ch.Description),
			Position:          ch.Position,
			ItemCount:         ch.ItemCount,
			TotalItemCount:    ch.TotalItemCount,
			ChildCount:        ch.ChildCount,
			Settings:          toCollectionSettingsDTO(ch.Settings),
			EffectiveSettings: toEffectiveSettingsDTO(ch.EffectiveSettings),
			UpdatedAt:         ch.UpdatedAt.UTC(),
		})
	}
	var prevSib, nextSib *CollectionNavRefDTO
	if d.PrevSibling != nil {
		p := toCollectionNavRefDTO(*d.PrevSibling)
		prevSib = &p
	}
	if d.NextSibling != nil {
		n := toCollectionNavRefDTO(*d.NextSibling)
		nextSib = &n
	}
	return CollectionDetailDTO{
		ID:                     d.ID,
		ParentID:               d.ParentID,
		Title:                  d.Title,
		Description:            humarichtext.NewNullableDocDTO(d.Description),
		Visibility:             string(d.Visibility),
		PublishedAt:            d.PublishedAt,
		Owner:                  CollectionOwnerDTO(d.Owner),
		MyRole:                 string(d.MyRole),
		IsSubscribed:           d.IsSubscribed,
		Depth:                  d.Depth,
		Position:               d.Position,
		ItemCount:              d.ItemCount,
		TotalItemCount:         d.TotalItemCount,
		ChildCount:             d.ChildCount,
		TotalChildCount:        d.TotalChildCount,
		SubscriberCount:        d.SubscriberCount,
		EarlierCollectionCount: d.EarlierCollectionCount,
		Ancestors:              ancestors,
		Children:               children,
		PrevSibling:            prevSib,
		NextSibling:            nextSib,
		Settings:               toCollectionSettingsDTO(d.Settings),
		EffectiveSettings:      toEffectiveSettingsDTO(d.EffectiveSettings),
		Permissions:            toPermissionsDTO(d.Permissions),
		CreatedAt:              d.CreatedAt.UTC(),
		UpdatedAt:              d.UpdatedAt.UTC(),
	}
}

func toCollectionEntrySummaryDTO(e LexiconEntrySummary) CollectionEntrySummaryDTO {
	meanings := make([]CollectionKanjiMeaningDTO, 0, len(e.Meanings))
	for _, m := range e.Meanings {
		meanings = append(meanings, CollectionKanjiMeaningDTO(m))
	}
	readings := make([]CollectionKanjiReadingDTO, 0, len(e.Readings))
	for _, r := range e.Readings {
		readings = append(readings, CollectionKanjiReadingDTO(r))
	}
	positions := make([]string, 0, len(e.Positions))
	positions = append(positions, e.Positions...)
	var vocabDTO *CollectionVocabSummaryDTO
	if e.Vocab != nil {
		glosses := make([]string, len(e.Vocab.PrimaryGlosses))
		copy(glosses, e.Vocab.PrimaryGlosses)
		pos := make([]string, len(e.Vocab.POS))
		copy(pos, e.Vocab.POS)
		kanjiIDs := make([]string, len(e.Vocab.KanjiIDs))
		copy(kanjiIDs, e.Vocab.KanjiIDs)
		vocabDTO = &CollectionVocabSummaryDTO{
			DisplayForm:    e.Vocab.DisplayForm,
			PrimaryReading: e.Vocab.PrimaryReading,
			IsCommon:       e.Vocab.IsCommon,
			UsuallyKana:    e.Vocab.UsuallyKana,
			FrequencyRank:  e.Vocab.FrequencyRank,
			JLPTLevel:      e.Vocab.JLPTLevel,
			PrimaryGlosses: glosses,
			POS:            pos,
			KanjiIDs:       kanjiIDs,
		}
	}
	return CollectionEntrySummaryDTO{
		ID:           e.ID,
		Kind:         string(e.Kind),
		Character:    e.Character,
		Slug:         e.Slug,
		DisplayName:  e.DisplayName,
		StrokeCount:  e.StrokeCount,
		JLPTLevel:    e.JLPTLevel,
		JoyoGrade:    e.JoyoGrade,
		Meanings:     meanings,
		Readings:     readings,
		JapaneseName: e.JapaneseName,
		KangxiNumber: e.KangxiNumber,
		Positions:    positions,
		Vocab:        vocabDTO,
	}
}

func toCustomReadingDTOs(crs []entryoverlay.CustomReading) []CollectionCustomReadingDTO {
	out := make([]CollectionCustomReadingDTO, 0, len(crs))
	for _, cr := range crs {
		out = append(out, CollectionCustomReadingDTO{
			ReadingType: string(cr.ReadingType),
			Reading:     cr.Reading,
			Okurigana:   cr.Okurigana,
			IsPrimary:   cr.IsPrimary,
			SortOrder:   cr.SortOrder,
		})
	}
	return out
}

func toContentOverlayDTO(c entryoverlay.DeckOverlay) CollectionContentOverlayDTO {
	rMode := c.ReadingSelectionMode
	if rMode == "" {
		rMode = entryoverlay.SelectionAllExceptHidden
	}
	readingRules := make([]CollectionReadingRuleDTO, 0, len(c.ReadingRules))
	for _, rr := range c.ReadingRules {
		readingRules = append(readingRules, CollectionReadingRuleDTO{
			ReadingType: string(rr.ReadingType),
			Reading:     rr.Reading,
			Okurigana:   rr.Okurigana,
		})
	}
	translations := make(map[string]CollectionLocaleOverlayDTO, len(c.Translations))
	for loc, tr := range c.Translations {
		mMode := tr.MeaningSelectionMode
		if mMode == "" {
			mMode = entryoverlay.SelectionAllExceptHidden
		}
		mRules := make([]string, 0, len(tr.MeaningRules))
		mRules = append(mRules, tr.MeaningRules...)
		syns := make([]string, 0, len(tr.Synonyms))
		syns = append(syns, tr.Synonyms...)
		translations[loc] = CollectionLocaleOverlayDTO{
			MeaningSelectionMode: string(mMode),
			MeaningRules:         mRules,
			Synonyms:             syns,
			MeaningMnemonic:      humarichtext.NewNullableDocDTO(tr.MeaningMnemonic),
			ReadingMnemonic:      humarichtext.NewNullableDocDTO(tr.ReadingMnemonic),
		}
	}
	return CollectionContentOverlayDTO{
		ReadingSelectionMode: string(rMode),
		ReadingRules:         readingRules,
		CustomReadings:       toCustomReadingDTOs(c.CustomReadings),
		Note:                 humarichtext.NewNullableDocDTO(c.Note),
		Translations:         translations,
	}
}

func parseOptionalRichDoc(field string, in humarichtext.OptionalInput, limits richtext.Limits) (*richtext.Document, []ValidationIssue) {
	if !in.Set || in.Null {
		return nil, nil
	}
	doc, err := in.Parse(limits)
	if err == nil {
		return doc, nil
	}
	if ve, ok := errors.AsType[*richtext.ValidationError](err); ok {
		issues := make([]ValidationIssue, 0, len(ve.Issues))
		for _, iss := range ve.Issues {
			issues = append(issues, ValidationIssue{
				Field:  field,
				Code:   iss.Code,
				Params: iss.Params,
			})
		}
		return nil, issues
	}
	return nil, []ValidationIssue{{Field: field, Code: richtext.CodeInvalidJSON}}
}

func toDomainContentOverlay(b PutCollectionItemOverlayBody) (entryoverlay.DeckOverlay, []ValidationIssue) {
	var issues []ValidationIssue
	note, noteIssues := parseOptionalRichDoc("note", b.Note, richtext.LimitsNote)
	issues = append(issues, noteIssues...)

	readingRules := make([]entryoverlay.ReadingKey, 0, len(b.ReadingRules))
	for _, rr := range b.ReadingRules {
		readingRules = append(readingRules, entryoverlay.ReadingKey{
			ReadingType: entryoverlay.ReadingType(rr.ReadingType),
			Reading:     rr.Reading,
			Okurigana:   rr.Okurigana,
		})
	}
	customReadings := make([]entryoverlay.CustomReading, 0, len(b.CustomReadings))
	for _, cr := range b.CustomReadings {
		customReadings = append(customReadings, entryoverlay.CustomReading{
			ReadingType: entryoverlay.ReadingType(cr.ReadingType),
			Reading:     cr.Reading,
			Okurigana:   cr.Okurigana,
			IsPrimary:   cr.IsPrimary,
			SortOrder:   cr.SortOrder,
		})
	}
	translations := make(map[string]entryoverlay.DeckLocaleOverlay, len(b.Translations))
	for loc, tr := range b.Translations {
		mm, mmIssues := parseOptionalRichDoc("translations."+loc+".meaningMnemonic", tr.MeaningMnemonic, richtext.LimitsMnemonic)
		issues = append(issues, mmIssues...)
		rm, rmIssues := parseOptionalRichDoc("translations."+loc+".readingMnemonic", tr.ReadingMnemonic, richtext.LimitsMnemonic)
		issues = append(issues, rmIssues...)
		translations[loc] = entryoverlay.DeckLocaleOverlay{
			MeaningSelectionMode: entryoverlay.SelectionMode(tr.MeaningSelectionMode),
			MeaningRules:         tr.MeaningRules,
			Synonyms:             tr.Synonyms,
			MeaningMnemonic:      mm,
			ReadingMnemonic:      rm,
		}
	}
	return entryoverlay.DeckOverlay{
		ReadingSelectionMode: entryoverlay.SelectionMode(b.ReadingSelectionMode),
		ReadingRules:         readingRules,
		CustomReadings:       customReadings,
		Note:                 note,
		Translations:         translations,
	}, issues
}

func toEffectiveReadingDTOs(in []entryoverlay.EffectiveReading) []EffectiveReadingDTO {
	out := make([]EffectiveReadingDTO, 0, len(in))
	for _, r := range in {
		out = append(out, EffectiveReadingDTO{
			ReadingType: string(r.ReadingType),
			Reading:     r.Reading,
			Okurigana:   r.Okurigana,
			IsPrimary:   r.IsPrimary,
			IsJoyo:      r.IsJoyo,
			SortOrder:   r.SortOrder,
			Source:      string(r.Source),
		})
	}
	return out
}

func parentRoleToStringPtr(r *ParentRole) *string {
	if r == nil || *r == "" {
		return nil
	}
	s := string(*r)
	return &s
}

func toCollectionItemDTO(it CollectionItem) CollectionItemDTO {
	rMode := it.OverlaySummary.ReadingSelectionMode
	if rMode == "" {
		rMode = entryoverlay.SelectionAllExceptHidden
	}
	effectiveMeanings := it.OverlaySummary.EffectiveMeanings
	if effectiveMeanings == nil {
		effectiveMeanings = make([]string, 0)
	}
	return CollectionItemDTO{
		Entry:         toCollectionEntrySummaryDTO(it.Entry),
		ParentEntryID: it.ParentEntryID,
		ParentRole:    parentRoleToStringPtr(it.ParentRole),
		Note:          humarichtext.NewNullableDocDTO(it.Note),
		Position:      it.Position,
		OverlaySummary: CollectionItemOverlaySummaryDTO{
			HasOverlay:           it.OverlaySummary.HasOverlay,
			EffectiveDisplayName: it.OverlaySummary.EffectiveDisplayName,
			EffectiveMeanings:    effectiveMeanings,
			ReadingSelectionMode: string(rMode),
			ActiveReadingCount:   it.OverlaySummary.ActiveReadingCount,
			TotalReadingCount:    it.OverlaySummary.TotalReadingCount,
			ActiveReadings:       toEffectiveReadingDTOs(it.OverlaySummary.ActiveReadings),
			CustomReadings:       toCustomReadingDTOs(it.OverlaySummary.CustomReadings),
			HasNote:              it.OverlaySummary.HasNote,
			HasMnemonic:          it.OverlaySummary.HasMnemonic,
		},
		CreatedAt: it.CreatedAt.UTC(),
		UpdatedAt: it.UpdatedAt.UTC(),
	}
}

func toAddCollectionItemsResultDTO(r AddItemsResult) AddCollectionItemsResultDTO {
	added := make([]AddedCollectionItemDTO, 0, len(r.Added))
	for _, a := range r.Added {
		added = append(added, AddedCollectionItemDTO{
			EntryID:          a.EntryID,
			Kind:             string(a.Kind),
			Character:        a.Character,
			Slug:             a.Slug,
			DisplayForm:      a.DisplayForm,
			DisplayName:      a.DisplayName,
			ParentEntryID:    a.ParentEntryID,
			ParentRole:       parentRoleToStringPtr(a.ParentRole),
			Position:         a.Position,
			AddedAsComponent: a.AddedAsComponent,
		})
	}
	present := make([]SkippedCollectionItemDTO, 0, len(r.SkippedAlreadyPresent))
	for _, s := range r.SkippedAlreadyPresent {
		present = append(present, SkippedCollectionItemDTO{
			EntryID:     s.EntryID,
			Kind:        string(s.Kind),
			Character:   s.Character,
			Slug:        s.Slug,
			DisplayForm: s.DisplayForm,
			DisplayName: s.DisplayName,
		})
	}
	covered := make([]CoveredCollectionItemDTO, 0, len(r.SkippedCoveredByEarlierItems))
	for _, c := range r.SkippedCoveredByEarlierItems {
		covered = append(covered, CoveredCollectionItemDTO{
			EntryID:             c.EntryID,
			Kind:                string(c.Kind),
			Character:           c.Character,
			Slug:                c.Slug,
			DisplayForm:         c.DisplayForm,
			DisplayName:         c.DisplayName,
			CoveredByCollection: toCollectionNavRefDTO(c.CoveredByCollection),
		})
	}
	return AddCollectionItemsResultDTO{
		Added:                        added,
		SkippedAlreadyPresent:        present,
		SkippedCoveredByEarlierItems: covered,
		TotalItems:                   r.TotalItems,
	}
}

func toPreviewCollectionComponentsResultDTO(r PreviewComponentsResult) PreviewCollectionComponentsResultDTO {
	comps := make([]PreviewComponentItemDTO, 0, len(r.Components))
	for _, c := range r.Components {
		comps = append(comps, PreviewComponentItemDTO{
			EntryID:       c.EntryID,
			Kind:          string(c.Kind),
			Character:     c.Character,
			Slug:          c.Slug,
			DisplayName:   c.DisplayName,
			ParentEntryID: c.ParentEntryID,
		})
	}
	covered := make([]CoveredCollectionItemDTO, 0, len(r.SkippedCoveredByEarlierItems))
	for _, c := range r.SkippedCoveredByEarlierItems {
		covered = append(covered, CoveredCollectionItemDTO{
			EntryID:             c.EntryID,
			Kind:                string(c.Kind),
			Character:           c.Character,
			Slug:                c.Slug,
			DisplayForm:         c.DisplayForm,
			DisplayName:         c.DisplayName,
			CoveredByCollection: toCollectionNavRefDTO(c.CoveredByCollection),
		})
	}
	return PreviewCollectionComponentsResultDTO{
		Components:                   comps,
		SkippedAlreadyPresentCount:   r.SkippedAlreadyPresentCount,
		SkippedCoveredByEarlierItems: covered,
	}
}

func toEffectiveCollectionItemDTO(e EffectiveCollectionItem) EffectiveCollectionItemDTO {
	readings := toEffectiveReadingDTOs(e.Resolved.Readings)
	hiddenReadings := make([]CanonicalReadingDTO, 0, len(e.Resolved.HiddenCanonicalReadings))
	for _, r := range e.Resolved.HiddenCanonicalReadings {
		hiddenReadings = append(hiddenReadings, CanonicalReadingDTO{
			ReadingType: string(r.ReadingType),
			Reading:     r.Reading,
			Okurigana:   r.Okurigana,
			IsPrimary:   r.IsPrimary,
			IsJoyo:      r.IsJoyo,
			SortOrder:   r.SortOrder,
		})
	}
	meanings := make([]EffectiveMeaningDTO, 0, len(e.Resolved.Meanings))
	for _, m := range e.Resolved.Meanings {
		meanings = append(meanings, EffectiveMeaningDTO{
			Locale:    m.Locale,
			Meaning:   m.Meaning,
			IsPrimary: m.IsPrimary,
			SortOrder: m.SortOrder,
			Source:    string(m.Source),
		})
	}
	hiddenMeanings := make([]CanonicalMeaningDTO, 0, len(e.Resolved.HiddenCanonicalMeanings))
	for _, m := range e.Resolved.HiddenCanonicalMeanings {
		hiddenMeanings = append(hiddenMeanings, CanonicalMeaningDTO{
			Locale:    m.Locale,
			Meaning:   m.Meaning,
			IsPrimary: m.IsPrimary,
			SortOrder: m.SortOrder,
		})
	}
	var vocabSenses []CollectionVocabSenseDTO
	if len(e.VocabSenses) > 0 {
		vocabSenses = make([]CollectionVocabSenseDTO, 0, len(e.VocabSenses))
		for _, vs := range e.VocabSenses {
			pos := make([]string, len(vs.POS))
			copy(pos, vs.POS)
			gl := make([]string, len(vs.Glosses))
			copy(gl, vs.Glosses)
			vocabSenses = append(vocabSenses, CollectionVocabSenseDTO{
				SortOrder: vs.SortOrder,
				POS:       pos,
				Glosses:   gl,
			})
		}
	}
	enabledLocales := make([]string, 0, len(e.EnabledLocales))
	enabledLocales = append(enabledLocales, e.EnabledLocales...)
	return EffectiveCollectionItemDTO{
		Entry:                    toCollectionEntrySummaryDTO(e.Entry),
		ParentEntryID:            e.ParentEntryID,
		ParentRole:               parentRoleToStringPtr(e.ParentRole),
		EnabledLocales:           enabledLocales,
		PrimaryLocale:            e.PrimaryLocale,
		ActiveLocale:             e.Resolved.ActiveLocale,
		ResolvedMeaningLocale:    e.Resolved.ResolvedMeaningLocale,
		Readings:                 readings,
		HiddenCanonicalReadings:  hiddenReadings,
		Meanings:                 meanings,
		HiddenCanonicalMeanings:  hiddenMeanings,
		MeaningMnemonic:          humarichtext.NewNullableDocDTO(e.Resolved.MeaningMnemonic),
		MeaningMnemonicSource:    string(e.Resolved.MeaningMnemonicSource),
		MeaningMnemonicLocale:    e.Resolved.MeaningMnemonicLocale,
		ReadingMnemonic:          humarichtext.NewNullableDocDTO(e.Resolved.ReadingMnemonic),
		ReadingMnemonicSource:    string(e.Resolved.ReadingMnemonicSource),
		ReadingMnemonicLocale:    e.Resolved.ReadingMnemonicLocale,
		CanonicalMeaningMnemonic: humarichtext.NewNullableDocDTO(e.Resolved.CanonicalMeaningMnemonic),
		CanonicalReadingMnemonic: humarichtext.NewNullableDocDTO(e.Resolved.CanonicalReadingMnemonic),
		DeckNote:                 humarichtext.NewNullableDocDTO(e.Resolved.DeckNote),
		DeckOverlay:              toContentOverlayDTO(e.DeckOverlay),
		VocabSenses:              vocabSenses,
	}
}

func toCollectionMemberDTO(m CollectionMember) CollectionMemberDTO {
	return CollectionMemberDTO{
		UserID:      m.UserID,
		Username:    m.Username,
		DisplayName: m.DisplayName,
		Role:        string(m.Role),
		CreatedAt:   m.CreatedAt.UTC(),
		UpdatedAt:   m.UpdatedAt.UTC(),
	}
}

func toVocabSuggestionsDTO(r VocabSuggestionsResult) VocabSuggestionsDTO {
	items := make([]VocabSuggestionDTO, 0, len(r.Items))
	for _, it := range r.Items {
		segs := make([]FuriganaSegmentDTO, 0, len(it.FuriganaSegments))
		for _, s := range it.FuriganaSegments {
			segs = append(segs, FuriganaSegmentDTO(s))
		}
		matched := make([]VocabSuggestionMatchedReadingDTO, 0, len(it.MatchedKanjiReadings))
		for _, m := range it.MatchedKanjiReadings {
			matched = append(matched, VocabSuggestionMatchedReadingDTO(m))
		}
		glosses := make([]string, len(it.Glosses))
		copy(glosses, it.Glosses)
		pos := make([]string, len(it.POS))
		copy(pos, it.POS)
		missing := make([]VocabSuggestionMissingKanjiDTO, 0, len(it.MissingKanji))
		for _, mk := range it.MissingKanji {
			missing = append(missing, VocabSuggestionMissingKanjiDTO(mk))
		}
		var covDTO *CollectionNavRefDTO
		if it.CoveredByEarlier != nil {
			c := toCollectionNavRefDTO(*it.CoveredByEarlier)
			covDTO = &c
		}
		items = append(items, VocabSuggestionDTO{
			EntryID:              it.EntryID,
			DisplayForm:          it.DisplayForm,
			PrimaryReading:       it.PrimaryReading,
			FuriganaSegments:     segs,
			MatchedKanjiReadings: matched,
			Glosses:              glosses,
			POS:                  pos,
			IsCommon:             it.IsCommon,
			UsuallyKana:          it.UsuallyKana,
			FrequencyRank:        it.FrequencyRank,
			FrequencySortKey:     it.FrequencySortKey,
			AlreadyInDeck:        it.AlreadyInDeck,
			AttachedUnderKanjiID: it.AttachedUnderKanjiID,
			CoveredByEarlier:     covDTO,
			MissingKanji:         missing,
		})
	}
	facets := make([]VocabSuggestionReadingFacetDTO, 0, len(r.ReadingFacets))
	for _, f := range r.ReadingFacets {
		facets = append(facets, VocabSuggestionReadingFacetDTO(f))
	}
	return VocabSuggestionsDTO{
		Items:         items,
		Total:         r.Total,
		NextCursor:    r.NextCursor,
		ReadingFacets: facets,
		ScopeMeta: VocabSuggestionScopeMetaDTO{
			RequestedScope:            string(r.ScopeMeta.RequestedScope),
			EffectiveScope:            string(r.ScopeMeta.EffectiveScope),
			DeckKanjiCount:            r.ScopeMeta.DeckKanjiCount,
			EarlierCollectionCount:    r.ScopeMeta.EarlierCollectionCount,
			ExternalLearnedKanjiCount: r.ScopeMeta.ExternalLearnedKanjiCount,
			LearnedScopeAvailable:     r.ScopeMeta.LearnedScopeAvailable,
		},
	}
}

func toExternalKanjiReportDTO(r ExternalKanjiReport) ExternalKanjiReportDTO {
	items := make([]ExternalKanjiItemDTO, 0, len(r.Items))
	for _, it := range r.Items {
		refs := make([]ExternalKanjiVocabRefDTO, 0, len(it.ReferencedByVocab))
		for _, vr := range it.ReferencedByVocab {
			refs = append(refs, ExternalKanjiVocabRefDTO(vr))
		}
		items = append(items, ExternalKanjiItemDTO{
			EntryID:           it.EntryID,
			Character:         it.Character,
			PrimaryMeaning:    it.PrimaryMeaning,
			ReferencedByVocab: refs,
		})
	}
	return ExternalKanjiReportDTO{
		ExternalKanjiCount: r.ExternalKanjiCount,
		AffectedVocabCount: r.AffectedVocabCount,
		Items:              items,
	}
}
