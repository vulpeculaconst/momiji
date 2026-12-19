package collections

import (
	"time"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
	"github.com/vulpeculaconst/momiji/internal/server"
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

// LearnerOverlayPolicyDTO holds resolved boolean flags for learner overlay customization.
type LearnerOverlayPolicyDTO struct {
	AllowOverlays  bool `json:"allowOverlays" doc:"Master toggle allowing learners to apply personal overlays"`
	AllowReadings  bool `json:"allowReadings" doc:"Allow learners to customize readings"`
	AllowMeanings  bool `json:"allowMeanings" doc:"Allow learners to customize meanings and synonyms"`
	AllowMnemonics bool `json:"allowMnemonics" doc:"Allow learners to customize mnemonics"`
}

// LearnerOverlayPolicyOverrideDTO holds nullable per-node overrides for learner overlay policy.
type LearnerOverlayPolicyOverrideDTO struct {
	AllowOverlays  *bool `json:"allowOverlays" nullable:"true" doc:"Explicit master overlay override (null inherits parent)"`
	AllowReadings  *bool `json:"allowReadings" nullable:"true" doc:"Explicit reading overlay override (null inherits parent)"`
	AllowMeanings  *bool `json:"allowMeanings" nullable:"true" doc:"Explicit meaning overlay override (null inherits parent)"`
	AllowMnemonics *bool `json:"allowMnemonics" nullable:"true" doc:"Explicit mnemonic overlay override (null inherits parent)"`
}

// CollectionSettingsDTO captures explicit per-node settings (null fields inherit from parent).
type CollectionSettingsDTO struct {
	DefaultIncludeComponents *string                         `json:"defaultIncludeComponents" nullable:"true" enum:"none,direct,recursive" doc:"Explicit override for default component expansion (null inherits parent)"`
	DefaultSkipEarlierItems  *bool                           `json:"defaultSkipEarlierItems" nullable:"true" doc:"Explicit override for skipping earlier items (null inherits parent)"`
	LearnerOverlayPolicy     LearnerOverlayPolicyOverrideDTO `json:"learnerOverlayPolicy" doc:"Explicit learner overlay policy overrides"`
}

// EffectiveCollectionSettingsDTO holds effective settings inherited from root down to the target node.
type EffectiveCollectionSettingsDTO struct {
	DefaultIncludeComponents string                  `json:"defaultIncludeComponents" enum:"none,direct,recursive" doc:"Effective default component expansion mode"`
	DefaultSkipEarlierItems  bool                    `json:"defaultSkipEarlierItems" doc:"Effective default for skipping earlier items in the tree"`
	LearnerOverlayPolicy     LearnerOverlayPolicyDTO `json:"learnerOverlayPolicy" doc:"Effective learner overlay policy"`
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
	Description       string                         `json:"description" doc:"Child collection description"`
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
	Description       string                         `json:"description" doc:"Collection description"`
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
	Description            string                         `json:"description" doc:"Description"`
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
	ApplyPersonalOverlays  bool                           `json:"applyPersonalOverlays" doc:"Caller's personal overlay preference for this collection"`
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

// CreateLearnerOverlayPolicyBody carries optional learner overlay policy fields on create.
type CreateLearnerOverlayPolicyBody struct {
	AllowOverlays  *bool `json:"allowOverlays,omitempty" doc:"Master toggle allowing learners to apply personal overlays"`
	AllowReadings  *bool `json:"allowReadings,omitempty" doc:"Allow learners to customize readings"`
	AllowMeanings  *bool `json:"allowMeanings,omitempty" doc:"Allow learners to customize meanings and synonyms"`
	AllowMnemonics *bool `json:"allowMnemonics,omitempty" doc:"Allow learners to customize mnemonics"`
}

// CreateCollectionSettingsBody carries optional settings on collection creation.
type CreateCollectionSettingsBody struct {
	DefaultIncludeComponents *string                         `json:"defaultIncludeComponents,omitempty" enum:"none,direct,recursive" doc:"Default component expansion mode"`
	DefaultSkipEarlierItems  *bool                           `json:"defaultSkipEarlierItems,omitempty" doc:"Default skip-earlier-items setting"`
	LearnerOverlayPolicy     *CreateLearnerOverlayPolicyBody `json:"learnerOverlayPolicy,omitempty" doc:"Learner overlay policy"`
}

// CreateCollectionBody is the JSON request body for POST /api/v1/collections.
type CreateCollectionBody struct {
	ParentID    *string                       `json:"parentId,omitempty" doc:"Optional parent collection public ID to create a child collection"`
	Title       string                        `json:"title" minLength:"1" maxLength:"120" doc:"Collection title (1-120 characters)"`
	Description string                        `json:"description,omitempty" maxLength:"2000" doc:"Optional description (0-2000 characters)"`
	Visibility  string                        `json:"visibility,omitempty" enum:"private,published" doc:"Initial visibility for root collections (defaults to private; publishing requires curator/admin)"`
	Settings    *CreateCollectionSettingsBody `json:"settings,omitempty" doc:"Optional default and overlay policy settings"`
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
	Locale       string `query:"locale" default:"en" enum:"en,de" doc:"Display locale"`
}

// GetCollectionOutput is the Huma response for GET /api/v1/collections/{collectionId}.
type GetCollectionOutput struct {
	Body CollectionDetailDTO
}

// PatchLearnerOverlayPolicyBody carries partial updates (including null to clear on children) for overlay policy.
type PatchLearnerOverlayPolicyBody struct {
	AllowOverlays  server.Optional[bool] `json:"allowOverlays,omitzero" doc:"Set or clear (null) master personal overlay toggle"`
	AllowReadings  server.Optional[bool] `json:"allowReadings,omitzero" doc:"Set or clear (null) reading customization toggle"`
	AllowMeanings  server.Optional[bool] `json:"allowMeanings,omitzero" doc:"Set or clear (null) meaning customization toggle"`
	AllowMnemonics server.Optional[bool] `json:"allowMnemonics,omitzero" doc:"Set or clear (null) mnemonic customization toggle"`
}

// PatchCollectionSettingsBody carries partial updates (including null to clear on children) for collection settings.
type PatchCollectionSettingsBody struct {
	DefaultIncludeComponents server.Optional[string]        `json:"defaultIncludeComponents,omitzero" enum:"none,direct,recursive" doc:"Set or clear (null) default component expansion mode"`
	DefaultSkipEarlierItems  server.Optional[bool]          `json:"defaultSkipEarlierItems,omitzero" doc:"Set or clear (null) default skip-earlier-items toggle"`
	LearnerOverlayPolicy     *PatchLearnerOverlayPolicyBody `json:"learnerOverlayPolicy,omitempty" doc:"Partial learner overlay policy overrides"`
}

// PatchCollectionBody is the JSON request body for PATCH /api/v1/collections/{collectionId}.
type PatchCollectionBody struct {
	Title       server.PatchValue[string]    `json:"title,omitzero" maxLength:"120" doc:"Updated title (1-120 characters)"`
	Description server.PatchValue[string]    `json:"description,omitzero" maxLength:"2000" doc:"Updated description (0-2000 characters)"`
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
	Description string                        `json:"description,omitempty" maxLength:"2000" doc:"Optional description (0-2000 characters)"`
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

// PatchCollectionPreferencesBody is the JSON request body for PATCH /api/v1/collections/{collectionId}/preferences.
type PatchCollectionPreferencesBody struct {
	ApplyPersonalOverlays bool `json:"applyPersonalOverlays" doc:"Whether to layer personal lexicon overlays onto items in this collection"`
}

// PatchCollectionPreferencesInput is the Huma request wrapper for PATCH /api/v1/collections/{collectionId}/preferences.
type PatchCollectionPreferencesInput struct {
	CollectionID string `path:"collectionId" doc:"Opaque collection public ID"`
	Body         PatchCollectionPreferencesBody
}

// CollectionPreferencesDTO represents the user's preferences on a collection.
type CollectionPreferencesDTO struct {
	CollectionID          string    `json:"collectionId" doc:"Opaque collection public ID"`
	ApplyPersonalOverlays bool      `json:"applyPersonalOverlays" doc:"Whether personal overlays are applied"`
	UpdatedAt             time.Time `json:"updatedAt" doc:"Last update timestamp in UTC ISO-8601 format"`
}

// CollectionPreferencesOutput is the Huma response for PATCH /api/v1/collections/{collectionId}/preferences.
type CollectionPreferencesOutput struct {
	Body CollectionPreferencesDTO
}

// CollectionKanjiReadingDTO represents a canonical reading on a kanji item summary.
type CollectionKanjiReadingDTO struct {
	Type      string `json:"type" enum:"on,kun,nanori" doc:"Reading classification (on, kun, or nanori)"`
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

// CollectionEntrySummaryDTO summarizes an enriched radical or kanji inside collection items.
type CollectionEntrySummaryDTO struct {
	ID           string                      `json:"id" doc:"Opaque lexicon entry public ID"`
	Kind         string                      `json:"kind" enum:"radical,kanji" doc:"Entry kind"`
	Character    *string                     `json:"character,omitempty" nullable:"true" doc:"Unicode character if present"`
	Slug         *string                     `json:"slug,omitempty" nullable:"true" doc:"Radical ASCII slug if radical"`
	DisplayName  string                      `json:"displayName" doc:"Locale-resolved display name or primary meaning"`
	StrokeCount  int                         `json:"strokeCount" doc:"Stroke count"`
	JLPTLevel    *int                        `json:"jlptLevel,omitempty" nullable:"true" doc:"Optional JLPT level (1-5, kanji only)"`
	JoyoGrade    *int                        `json:"joyoGrade,omitempty" nullable:"true" doc:"Optional Joyo grade (1-8, kanji only)"`
	Meanings     []CollectionKanjiMeaningDTO `json:"meanings" nullable:"false" doc:"Locale-resolved kanji meanings (empty for radicals)"`
	Readings     []CollectionKanjiReadingDTO `json:"readings" nullable:"false" doc:"Canonical kanji readings (empty for radicals)"`
	JapaneseName *string                     `json:"japaneseName,omitempty" nullable:"true" doc:"Japanese radical name (radicals only)"`
	KangxiNumber *int                        `json:"kangxiNumber,omitempty" nullable:"true" doc:"Kangxi radical number (radicals only)"`
	Positions    []string                    `json:"positions" nullable:"false" doc:"Radical structural positions (empty for kanji)"`
}

// CollectionReadingRuleDTO identifies a canonical kanji reading rule by its natural key.
type CollectionReadingRuleDTO struct {
	ReadingType string `json:"readingType" enum:"on,kun,nanori" doc:"Reading classification (on, kun, or nanori)"`
	Reading     string `json:"reading" doc:"Kana reading stem"`
	Okurigana   string `json:"okurigana" doc:"Okurigana suffix (empty if none)"`
}

// CollectionCustomReadingDTO represents an overlay-added custom reading.
type CollectionCustomReadingDTO struct {
	ReadingType string `json:"readingType" enum:"on,kun,nanori" doc:"Reading classification (on, kun, or nanori)"`
	Reading     string `json:"reading" doc:"Kana reading stem"`
	Okurigana   string `json:"okurigana" doc:"Okurigana suffix (empty if none)"`
	IsPrimary   bool   `json:"isPrimary" doc:"Whether this reading is highlighted as primary"`
	SortOrder   int    `json:"sortOrder" minimum:"0" doc:"Display sort order"`
}

// CollectionMeaningRuleDTO identifies a canonical meaning rule by locale and normalized text.
type CollectionMeaningRuleDTO struct {
	Locale      string `json:"locale" enum:"en,de" doc:"Meaning locale (en or de)"`
	MeaningNorm string `json:"meaningNorm" doc:"Normalized lowercase meaning text"`
}

// CollectionContentOverlayDTO is the deck-item content overlay payload.
type CollectionContentOverlayDTO struct {
	ReadingSelectionMode string                       `json:"readingSelectionMode" enum:"all_except_hidden,selected_only" doc:"How canonical readings are selected"`
	ReadingRules         []CollectionReadingRuleDTO   `json:"readingRules" nullable:"false" doc:"Canonical reading rules (kanji only)"`
	CustomReadings       []CollectionCustomReadingDTO `json:"customReadings" nullable:"false" doc:"Overlay-added custom readings (kanji only)"`
	MeaningSelectionMode string                       `json:"meaningSelectionMode" enum:"all_except_hidden,selected_only" doc:"How canonical meanings are selected"`
	MeaningRules         []CollectionMeaningRuleDTO   `json:"meaningRules" nullable:"false" doc:"Canonical meaning rules"`
	Synonyms             []string                     `json:"synonyms" nullable:"false" doc:"Custom synonyms"`
	MeaningMnemonic      string                       `json:"meaningMnemonic" doc:"Meaning mnemonic"`
	ReadingMnemonic      string                       `json:"readingMnemonic" doc:"Reading mnemonic (kanji only)"`
	Note                 string                       `json:"note" doc:"Study note"`
}

// CollectionItemOverlaySummaryDTO summarizes a collection item's deck overlay state.
type CollectionItemOverlaySummaryDTO struct {
	HasOverlay         bool                         `json:"hasOverlay" doc:"Whether the item carries any non-default deck overlay customizations"`
	ActiveReadingCount int                          `json:"activeReadingCount" doc:"Number of active readings after applying the deck overlay"`
	TotalReadingCount  int                          `json:"totalReadingCount" doc:"Total non-nanori canonical readings plus active nanori and custom readings"`
	ActiveReadings     []EffectiveReadingDTO        `json:"activeReadings" nullable:"false" doc:"Active readings after applying the deck overlay"`
	CustomReadings     []CollectionCustomReadingDTO `json:"customReadings" nullable:"false" doc:"Overlay-added custom readings"`
	HasNote            bool                         `json:"hasNote" doc:"Whether the item has a deck note"`
	HasMnemonic        bool                         `json:"hasMnemonic" doc:"Whether the item has a deck meaning or reading mnemonic"`
}

// CollectionItemDTO represents a single ordered entry inside a collection.
type CollectionItemDTO struct {
	Entry          CollectionEntrySummaryDTO       `json:"entry" doc:"Resolved canonical lexicon entry summary"`
	Note           string                          `json:"note" doc:"Shared collection-specific study note"`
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
	Locale       string `query:"locale" default:"en" enum:"en,de" doc:"Display locale"`
	Kind         string `query:"kind" enum:"kanji,radical" doc:"Optional lexicon entry kind filter"`
	Query        string `query:"q" maxLength:"128" doc:"Search across notes, characters, slugs, and meanings"`
	Cursor       string `query:"cursor" maxLength:"128" doc:"Opaque keyset pagination cursor"`
	Limit        int    `query:"limit" default:"50" minimum:"1" maximum:"200" doc:"Page size (1-200)"`
}

// ListCollectionItemsOutput is the Huma response for GET /api/v1/collections/{collectionId}/items.
type ListCollectionItemsOutput struct {
	Body CollectionItemListDTO
}

// AddCollectionItemEntryDTO specifies a single entry, optional note, and optional expansion override.
type AddCollectionItemEntryDTO struct {
	EntryID           string  `json:"entryId" doc:"Opaque lexicon entry public ID"`
	Note              string  `json:"note,omitempty" maxLength:"8000" doc:"Optional shared note (0-8000 characters)"`
	IncludeComponents *string `json:"includeComponents,omitempty" enum:"none,direct,recursive" doc:"Optional per-entry override for component expansion"`
}

// AddCollectionItemsBody is the JSON request body for POST /api/v1/collections/{collectionId}/items.
type AddCollectionItemsBody struct {
	Entries           []AddCollectionItemEntryDTO `json:"entries" nullable:"false" minItems:"1" maxItems:"100" doc:"Target entries to add"`
	IncludeComponents *string                     `json:"includeComponents,omitempty" enum:"none,direct,recursive" doc:"Optional request-level component expansion override (defaults to effectiveSettings.defaultIncludeComponents)"`
	SkipEarlierItems  *bool                       `json:"skipEarlierItems,omitempty" doc:"Optional override to skip entries already covered earlier in the tree (defaults to effectiveSettings.defaultSkipEarlierItems)"`
}

// AddCollectionItemsInput is the Huma request wrapper for POST /api/v1/collections/{collectionId}/items.
type AddCollectionItemsInput struct {
	CollectionID string `path:"collectionId" doc:"Opaque collection public ID"`
	Locale       string `query:"locale" default:"en" enum:"en,de" doc:"Display locale"`
	Body         AddCollectionItemsBody
}

// AddedCollectionItemDTO describes a newly inserted item.
type AddedCollectionItemDTO struct {
	EntryID          string  `json:"entryId" doc:"Opaque lexicon entry public ID"`
	Kind             string  `json:"kind" enum:"radical,kanji" doc:"Entry kind"`
	Character        *string `json:"character,omitempty" nullable:"true" doc:"Unicode character if present"`
	Slug             *string `json:"slug,omitempty" nullable:"true" doc:"Radical slug if radical"`
	DisplayName      string  `json:"displayName" doc:"Locale-resolved display name or primary meaning"`
	Position         int     `json:"position" doc:"Assigned zero-based position"`
	AddedAsComponent bool    `json:"addedAsComponent" doc:"True when auto-added as a component dependency"`
}

// SkippedCollectionItemDTO describes an item skipped because it was already present.
type SkippedCollectionItemDTO struct {
	EntryID     string  `json:"entryId" doc:"Opaque lexicon entry public ID"`
	Kind        string  `json:"kind" enum:"radical,kanji" doc:"Entry kind"`
	Character   *string `json:"character,omitempty" nullable:"true" doc:"Unicode character if present"`
	Slug        *string `json:"slug,omitempty" nullable:"true" doc:"Radical slug if radical"`
	DisplayName string  `json:"displayName" doc:"Locale-resolved display name or primary meaning"`
}

// CoveredCollectionItemDTO describes an item skipped because an earlier collection in the tree covers it.
type CoveredCollectionItemDTO struct {
	EntryID             string              `json:"entryId" doc:"Opaque lexicon entry public ID"`
	Kind                string              `json:"kind" enum:"radical,kanji" doc:"Entry kind"`
	Character           *string             `json:"character,omitempty" nullable:"true" doc:"Unicode character if present"`
	Slug                *string             `json:"slug,omitempty" nullable:"true" doc:"Radical slug if radical"`
	DisplayName         string              `json:"displayName" doc:"Locale-resolved display name or primary meaning"`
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
	Locale       string `query:"locale" default:"en" enum:"en,de" doc:"Display locale"`
	Body         MoveCollectionItemBody
}

// MoveCollectionItemOutput is the Huma response for POST /api/v1/collections/{collectionId}/items/{entryId}/move.
type MoveCollectionItemOutput struct {
	Body CollectionItemDTO
}

// PatchCollectionItemBody is the JSON request body for PATCH /api/v1/collections/{collectionId}/items/{entryId}.
type PatchCollectionItemBody struct {
	Note     server.PatchValue[string] `json:"note,omitzero" maxLength:"8000" doc:"Updated shared note"`
	Position server.PatchValue[int]    `json:"position,omitzero" minimum:"0" doc:"Updated zero-based position"`
}

// PatchCollectionItemInput is the Huma request wrapper for PATCH /api/v1/collections/{collectionId}/items/{entryId}.
type PatchCollectionItemInput struct {
	CollectionID string `path:"collectionId" doc:"Opaque collection public ID"`
	EntryID      string `path:"entryId" doc:"Opaque lexicon entry public ID"`
	Locale       string `query:"locale" default:"en" enum:"en,de" doc:"Display locale"`
	Body         PatchCollectionItemBody
}

// PatchCollectionItemOutput is the Huma response for PATCH /api/v1/collections/{collectionId}/items/{entryId}.
type PatchCollectionItemOutput struct {
	Body CollectionItemDTO
}

// PutCollectionItemOverlayBody is the JSON request body for PUT /api/v1/collections/{collectionId}/items/{entryId}/overlay.
type PutCollectionItemOverlayBody struct {
	ReadingSelectionMode string                       `json:"readingSelectionMode,omitempty" default:"all_except_hidden" enum:"all_except_hidden,selected_only" doc:"How canonical readings are selected"`
	ReadingRules         []CollectionReadingRuleDTO   `json:"readingRules,omitempty" nullable:"false" maxItems:"50" doc:"Canonical reading rules (kanji only, max 50)"`
	CustomReadings       []CollectionCustomReadingDTO `json:"customReadings,omitempty" nullable:"false" maxItems:"20" doc:"Custom readings (kanji only, max 20)"`
	MeaningSelectionMode string                       `json:"meaningSelectionMode,omitempty" default:"all_except_hidden" enum:"all_except_hidden,selected_only" doc:"How canonical meanings are selected"`
	MeaningRules         []CollectionMeaningRuleDTO   `json:"meaningRules,omitempty" nullable:"false" maxItems:"50" doc:"Canonical meaning rules (max 50)"`
	Synonyms             []string                     `json:"synonyms,omitempty" nullable:"false" maxItems:"20" doc:"Custom synonyms (max 20)"`
	MeaningMnemonic      string                       `json:"meaningMnemonic,omitempty" maxLength:"4000" doc:"Meaning mnemonic (max 4000 characters)"`
	ReadingMnemonic      string                       `json:"readingMnemonic,omitempty" maxLength:"4000" doc:"Reading mnemonic (kanji only, max 4000 characters)"`
	Note                 string                       `json:"note,omitempty" maxLength:"8000" doc:"Deck-item study note (max 8000 characters)"`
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

// GetCollectionItemEffectiveInput is the Huma request wrapper for GET /api/v1/collections/{collectionId}/items/{entryId}/effective.
type GetCollectionItemEffectiveInput struct {
	CollectionID string `path:"collectionId" doc:"Opaque collection public ID"`
	EntryID      string `path:"entryId" doc:"Opaque lexicon entry public ID"`
	Locale       string `query:"locale" default:"en" enum:"en,de" doc:"Display locale"`
}

// EffectiveReadingDTO represents a resolved reading with originating layer attribution.
type EffectiveReadingDTO struct {
	ReadingType string `json:"readingType" enum:"on,kun,nanori" doc:"Reading classification"`
	Reading     string `json:"reading" doc:"Kana reading stem"`
	Okurigana   string `json:"okurigana" doc:"Okurigana suffix"`
	IsPrimary   bool   `json:"isPrimary" doc:"Whether this reading is primary"`
	IsJoyo      bool   `json:"isJoyo" doc:"Whether this is a canonical Joyo reading"`
	SortOrder   int    `json:"sortOrder" doc:"Display sort order"`
	Source      string `json:"source" enum:"base,collection,user" doc:"Originating overlay layer"`
}

// CanonicalReadingDTO represents a hidden canonical reading.
type CanonicalReadingDTO struct {
	ReadingType string `json:"readingType" enum:"on,kun,nanori" doc:"Reading classification"`
	Reading     string `json:"reading" doc:"Kana reading stem"`
	Okurigana   string `json:"okurigana" doc:"Okurigana suffix"`
	IsPrimary   bool   `json:"isPrimary" doc:"Whether this reading is primary"`
	IsJoyo      bool   `json:"isJoyo" doc:"Whether this is an official Joyo reading"`
	SortOrder   int    `json:"sortOrder" doc:"Display sort order"`
}

// EffectiveMeaningDTO represents a resolved meaning or synonym with originating layer attribution.
type EffectiveMeaningDTO struct {
	Locale    string `json:"locale" doc:"Meaning locale (empty string for custom synonyms)"`
	Meaning   string `json:"meaning" doc:"Meaning or synonym text"`
	IsPrimary bool   `json:"isPrimary" doc:"Whether this is a primary meaning"`
	SortOrder int    `json:"sortOrder" doc:"Display sort order"`
	Source    string `json:"source" enum:"base,collection,user" doc:"Originating overlay layer"`
}

// CanonicalMeaningDTO represents a hidden canonical meaning.
type CanonicalMeaningDTO struct {
	Locale    string `json:"locale" doc:"Meaning locale"`
	Meaning   string `json:"meaning" doc:"Meaning text"`
	IsPrimary bool   `json:"isPrimary" doc:"Whether this is a primary meaning"`
	SortOrder int    `json:"sortOrder" doc:"Display sort order"`
}

// EffectiveCollectionItemDTO holds the 3-layer resolved view plus raw deck/user overlays and lock metadata.
type EffectiveCollectionItemDTO struct {
	Entry                   CollectionEntrySummaryDTO    `json:"entry" doc:"Canonical lexicon entry summary"`
	Readings                []EffectiveReadingDTO        `json:"readings" nullable:"false" doc:"Resolved visible readings"`
	HiddenCanonicalReadings []CanonicalReadingDTO        `json:"hiddenCanonicalReadings" nullable:"false" doc:"Canonical readings hidden by active overlays"`
	Meanings                []EffectiveMeaningDTO        `json:"meanings" nullable:"false" doc:"Resolved visible meanings and synonyms"`
	HiddenCanonicalMeanings []CanonicalMeaningDTO        `json:"hiddenCanonicalMeanings" nullable:"false" doc:"Canonical meanings hidden by active overlays"`
	MeaningMnemonic         string                       `json:"meaningMnemonic" doc:"Resolved meaning mnemonic"`
	MeaningMnemonicSource   string                       `json:"meaningMnemonicSource" enum:"base,collection,user" doc:"Originating layer of meaningMnemonic"`
	ReadingMnemonic         string                       `json:"readingMnemonic" doc:"Resolved reading mnemonic"`
	ReadingMnemonicSource   string                       `json:"readingMnemonicSource" enum:"base,collection,user" doc:"Originating layer of readingMnemonic"`
	CourseMeaningMnemonic   string                       `json:"courseMeaningMnemonic" doc:"Deck-layer meaning mnemonic"`
	CourseReadingMnemonic   string                       `json:"courseReadingMnemonic" doc:"Deck-layer reading mnemonic"`
	DeckNote                string                       `json:"deckNote" doc:"Deck-item study note"`
	PersonalNote            string                       `json:"personalNote" doc:"Active personal note"`
	DeckOverlay             CollectionContentOverlayDTO  `json:"deckOverlay" doc:"Raw deck-item overlay"`
	UserOverlay             *CollectionContentOverlayDTO `json:"userOverlay,omitempty" doc:"Raw personal user overlay (omitted when none exists)"`
	ApplyPersonalOverlays   bool                         `json:"applyPersonalOverlays" doc:"Caller's applyPersonalOverlays preference for this deck"`
	EffectivePolicy         LearnerOverlayPolicyDTO      `json:"effectivePolicy" doc:"Effective learner overlay policy clamped from root to deck"`
	LockedCategories        []string                     `json:"lockedCategories" nullable:"false" doc:"Learner overlay categories locked by deck policy"`
	LockedByDeckTitle       string                       `json:"lockedByDeckTitle,omitempty" doc:"Title of the deck in the ancestor chain that locked categories"`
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
	Title        *string `json:"title,omitempty" maxLength:"120" doc:"Optional replacement title"`
	Description  *string `json:"description,omitempty" maxLength:"2000" doc:"Optional replacement description"`
	IncludeNotes *bool   `json:"includeNotes,omitempty" doc:"Copy shared item notes (defaults to true)"`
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
	}
	if b.DefaultIncludeComponents != nil {
		m := IncludeComponentsMode(*b.DefaultIncludeComponents)
		out.DefaultIncludeComponents = &m
	}
	if b.LearnerOverlayPolicy != nil {
		out.AllowLearnerOverlays = b.LearnerOverlayPolicy.AllowOverlays
		out.AllowLearnerReadings = b.LearnerOverlayPolicy.AllowReadings
		out.AllowLearnerMeanings = b.LearnerOverlayPolicy.AllowMeanings
		out.AllowLearnerMnemonics = b.LearnerOverlayPolicy.AllowMnemonics
	}
	return out
}

func toPatchSettingsInput(b *PatchCollectionSettingsBody) *PatchSettingsInput {
	if b == nil {
		return nil
	}
	out := &PatchSettingsInput{
		HasDefaultIncludeComponents:  b.DefaultIncludeComponents.Set,
		DefaultIncludeComponentsNull: b.DefaultIncludeComponents.Null,
		DefaultIncludeComponents:     IncludeComponentsMode(b.DefaultIncludeComponents.Value),
		HasDefaultSkipEarlierItems:   b.DefaultSkipEarlierItems.Set,
		DefaultSkipEarlierItemsNull:  b.DefaultSkipEarlierItems.Null,
		DefaultSkipEarlierItems:      b.DefaultSkipEarlierItems.Value,
	}
	if b.LearnerOverlayPolicy != nil {
		out.HasAllowOverlays = b.LearnerOverlayPolicy.AllowOverlays.Set
		out.AllowOverlaysNull = b.LearnerOverlayPolicy.AllowOverlays.Null
		out.AllowOverlays = b.LearnerOverlayPolicy.AllowOverlays.Value
		out.HasAllowReadings = b.LearnerOverlayPolicy.AllowReadings.Set
		out.AllowReadingsNull = b.LearnerOverlayPolicy.AllowReadings.Null
		out.AllowReadings = b.LearnerOverlayPolicy.AllowReadings.Value
		out.HasAllowMeanings = b.LearnerOverlayPolicy.AllowMeanings.Set
		out.AllowMeaningsNull = b.LearnerOverlayPolicy.AllowMeanings.Null
		out.AllowMeanings = b.LearnerOverlayPolicy.AllowMeanings.Value
		out.HasAllowMnemonics = b.LearnerOverlayPolicy.AllowMnemonics.Set
		out.AllowMnemonicsNull = b.LearnerOverlayPolicy.AllowMnemonics.Null
		out.AllowMnemonics = b.LearnerOverlayPolicy.AllowMnemonics.Value
	}
	return out
}

func toPermissionsDTO(p authz.CollectionPermissions) CollectionPermissionsDTO {
	return CollectionPermissionsDTO(p)
}

func toLearnerOverlayPolicyDTO(p entryoverlay.LearnerOverlayPolicy) LearnerOverlayPolicyDTO {
	return LearnerOverlayPolicyDTO(p)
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
		LearnerOverlayPolicy:     LearnerOverlayPolicyOverrideDTO(s.LearnerOverlayPolicy),
	}
}

func toEffectiveSettingsDTO(e EffectiveCollectionSettings) EffectiveCollectionSettingsDTO {
	return EffectiveCollectionSettingsDTO{
		DefaultIncludeComponents: string(e.DefaultIncludeComponents),
		DefaultSkipEarlierItems:  e.DefaultSkipEarlierItems,
		LearnerOverlayPolicy:     toLearnerOverlayPolicyDTO(e.LearnerOverlayPolicy),
	}
}

func toCollectionNavRefDTO(r CollectionNavRef) CollectionNavRefDTO {
	return CollectionNavRefDTO(r)
}

func toCollectionSummaryDTO(s CollectionSummary) CollectionSummaryDTO {
	return CollectionSummaryDTO{
		ID:                s.ID,
		Title:             s.Title,
		Description:       s.Description,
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
			Description:       ch.Description,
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
		Description:            d.Description,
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
		ApplyPersonalOverlays:  d.ApplyPersonalOverlays,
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

func toContentOverlayDTO(c entryoverlay.ContentOverlay) CollectionContentOverlayDTO {
	rMode := c.ReadingSelectionMode
	if rMode == "" {
		rMode = entryoverlay.SelectionAllExceptHidden
	}
	mMode := c.MeaningSelectionMode
	if mMode == "" {
		mMode = entryoverlay.SelectionAllExceptHidden
	}
	readingRules := make([]CollectionReadingRuleDTO, 0, len(c.ReadingRules))
	for _, rr := range c.ReadingRules {
		readingRules = append(readingRules, CollectionReadingRuleDTO{
			ReadingType: string(rr.ReadingType),
			Reading:     rr.Reading,
			Okurigana:   rr.Okurigana,
		})
	}
	meaningRules := make([]CollectionMeaningRuleDTO, 0, len(c.MeaningRules))
	for _, mr := range c.MeaningRules {
		meaningRules = append(meaningRules, CollectionMeaningRuleDTO{
			Locale:      mr.Locale,
			MeaningNorm: mr.MeaningNorm,
		})
	}
	syns := make([]string, 0, len(c.Synonyms))
	syns = append(syns, c.Synonyms...)
	return CollectionContentOverlayDTO{
		ReadingSelectionMode: string(rMode),
		ReadingRules:         readingRules,
		CustomReadings:       toCustomReadingDTOs(c.CustomReadings),
		MeaningSelectionMode: string(mMode),
		MeaningRules:         meaningRules,
		Synonyms:             syns,
		MeaningMnemonic:      c.MeaningMnemonic,
		ReadingMnemonic:      c.ReadingMnemonic,
		Note:                 c.Note,
	}
}

func toDomainContentOverlay(b PutCollectionItemOverlayBody) entryoverlay.ContentOverlay {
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
	meaningRules := make([]entryoverlay.MeaningRule, 0, len(b.MeaningRules))
	for _, mr := range b.MeaningRules {
		meaningRules = append(meaningRules, entryoverlay.MeaningRule{
			Locale:      mr.Locale,
			MeaningNorm: mr.MeaningNorm,
		})
	}
	return entryoverlay.ContentOverlay{
		ReadingSelectionMode: entryoverlay.SelectionMode(b.ReadingSelectionMode),
		ReadingRules:         readingRules,
		CustomReadings:       customReadings,
		MeaningSelectionMode: entryoverlay.SelectionMode(b.MeaningSelectionMode),
		MeaningRules:         meaningRules,
		Synonyms:             b.Synonyms,
		MeaningMnemonic:      b.MeaningMnemonic,
		ReadingMnemonic:      b.ReadingMnemonic,
		Note:                 b.Note,
	}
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

func toCollectionItemDTO(it CollectionItem) CollectionItemDTO {
	return CollectionItemDTO{
		Entry:    toCollectionEntrySummaryDTO(it.Entry),
		Note:     it.Note,
		Position: it.Position,
		OverlaySummary: CollectionItemOverlaySummaryDTO{
			HasOverlay:         it.OverlaySummary.HasOverlay,
			ActiveReadingCount: it.OverlaySummary.ActiveReadingCount,
			TotalReadingCount:  it.OverlaySummary.TotalReadingCount,
			ActiveReadings:     toEffectiveReadingDTOs(it.OverlaySummary.ActiveReadings),
			CustomReadings:     toCustomReadingDTOs(it.OverlaySummary.CustomReadings),
			HasNote:            it.OverlaySummary.HasNote,
			HasMnemonic:        it.OverlaySummary.HasMnemonic,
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
			DisplayName:      a.DisplayName,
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
	locked := make([]string, 0, len(e.Resolved.LockedCategories))
	for _, c := range e.Resolved.LockedCategories {
		locked = append(locked, string(c))
	}
	var userOverlayDTO *CollectionContentOverlayDTO
	if e.UserOverlay != nil {
		dto := toContentOverlayDTO(*e.UserOverlay)
		userOverlayDTO = &dto
	}
	var lockedBy string
	if len(locked) > 0 {
		lockedBy = e.LockedByDeckTitle
	}
	return EffectiveCollectionItemDTO{
		Entry:                   toCollectionEntrySummaryDTO(e.Entry),
		Readings:                readings,
		HiddenCanonicalReadings: hiddenReadings,
		Meanings:                meanings,
		HiddenCanonicalMeanings: hiddenMeanings,
		MeaningMnemonic:         e.Resolved.MeaningMnemonic,
		MeaningMnemonicSource:   string(e.Resolved.MeaningMnemonicSource),
		ReadingMnemonic:         e.Resolved.ReadingMnemonic,
		ReadingMnemonicSource:   string(e.Resolved.ReadingMnemonicSource),
		CourseMeaningMnemonic:   e.Resolved.CourseMeaningMnemonic,
		CourseReadingMnemonic:   e.Resolved.CourseReadingMnemonic,
		DeckNote:                e.Resolved.DeckNote,
		PersonalNote:            e.Resolved.PersonalNote,
		DeckOverlay:             toContentOverlayDTO(e.DeckOverlay),
		UserOverlay:             userOverlayDTO,
		ApplyPersonalOverlays:   e.ApplyPersonalOverlays,
		EffectivePolicy:         toLearnerOverlayPolicyDTO(e.EffectivePolicy),
		LockedCategories:        locked,
		LockedByDeckTitle:       lockedBy,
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
