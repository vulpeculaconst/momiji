package collections

import (
	"time"

	"github.com/vulpeculaconst/momiji/internal/authz"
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
	CanEdit             bool `json:"canEdit" doc:"Caller can edit metadata, units, or items"`
	CanDelete           bool `json:"canDelete" doc:"Caller can delete this collection or unit"`
	CanManageMembers    bool `json:"canManageMembers" doc:"Caller can view and manage sharing members"`
	CanChangeVisibility bool `json:"canChangeVisibility" doc:"Caller can toggle collection visibility"`
	CanSubscribe        bool `json:"canSubscribe" doc:"Caller can subscribe to this root collection"`
	CanClone            bool `json:"canClone" doc:"Caller can clone this collection or unit"`
}

// CourseUnitSummaryDTO summarizes an ordered child unit inside a course.
type CourseUnitSummaryDTO struct {
	ID            string    `json:"id" doc:"Opaque unit public ID"`
	Title         string    `json:"title" doc:"Unit title"`
	Description   string    `json:"description,omitempty" doc:"Unit description (omitted in collection list)"`
	Position      int       `json:"position" doc:"Zero-based unit position inside the course"`
	ItemCount     int       `json:"itemCount" doc:"Number of items in this unit"`
	ContainsEntry *bool     `json:"containsEntry,omitempty" doc:"Whether this unit contains the queried entry"`
	UpdatedAt     time.Time `json:"updatedAt" doc:"Last update timestamp in UTC ISO-8601 format"`
}

// CollectionParentRefDTO summarizes the parent course of a child unit.
type CollectionParentRefDTO struct {
	ID         string `json:"id" doc:"Opaque parent course public ID"`
	Title      string `json:"title" doc:"Parent course title"`
	Visibility string `json:"visibility" enum:"private,published" doc:"Effective parent course visibility"`
	UnitCount  int    `json:"unitCount" doc:"Total number of units in the parent course"`
}

// CourseUnitNavRefDTO identifies an adjacent or covering sibling unit inside a course.
type CourseUnitNavRefDTO struct {
	ID       string `json:"id" doc:"Opaque unit public ID"`
	Title    string `json:"title" doc:"Unit title"`
	Position int    `json:"position" doc:"Zero-based unit position inside the course"`
}

// CollectionSummaryDTO is the HTTP JSON representation of a root collection in list responses.
type CollectionSummaryDTO struct {
	ID              string                   `json:"id" doc:"Opaque collection public ID"`
	Kind            string                   `json:"kind" enum:"deck,course" doc:"Collection kind (deck or course)"`
	Title           string                   `json:"title" doc:"Collection title"`
	Description     string                   `json:"description" doc:"Collection description"`
	Visibility      string                   `json:"visibility" enum:"private,published" doc:"Collection visibility"`
	PublishedAt     *time.Time               `json:"publishedAt,omitempty" nullable:"true" doc:"Timestamp when first/last published"`
	Owner           CollectionOwnerDTO       `json:"owner" doc:"Collection owner"`
	MyRole          string                   `json:"myRole" enum:",viewer,editor" doc:"Caller's explicit membership role if any"`
	IsSubscribed    bool                     `json:"isSubscribed" doc:"Whether the caller is subscribed"`
	ItemCount       int                      `json:"itemCount" doc:"Total items (across all units for courses)"`
	UnitCount       int                      `json:"unitCount" doc:"Number of ordered units (0 for standalone decks)"`
	SubscriberCount int                      `json:"subscriberCount" doc:"Total subscribers"`
	ContainsEntry   *bool                    `json:"containsEntry,omitempty" nullable:"true" doc:"Whether this collection contains the queried entry"`
	Units           []CourseUnitSummaryDTO   `json:"units" nullable:"false" doc:"Ordered course units when includeUnits=true"`
	Permissions     CollectionPermissionsDTO `json:"permissions" doc:"Effective ReBAC permissions for the caller"`
	CreatedAt       time.Time                `json:"createdAt" doc:"Creation timestamp in UTC ISO-8601 format"`
	UpdatedAt       time.Time                `json:"updatedAt" doc:"Last update timestamp in UTC ISO-8601 format"`
}

// CollectionDetailDTO is the full HTTP JSON representation of a deck, course, or child unit.
type CollectionDetailDTO struct {
	ID               string                   `json:"id" doc:"Opaque collection or unit public ID"`
	Kind             string                   `json:"kind" enum:"deck,course" doc:"Collection kind"`
	Title            string                   `json:"title" doc:"Title"`
	Description      string                   `json:"description" doc:"Description"`
	Visibility       string                   `json:"visibility" enum:"private,published" doc:"Effective visibility (inherited from parent course for units)"`
	PublishedAt      *time.Time               `json:"publishedAt,omitempty" nullable:"true" doc:"Publish timestamp of effective root"`
	Owner            CollectionOwnerDTO       `json:"owner" doc:"Owner of effective root"`
	MyRole           string                   `json:"myRole" enum:",viewer,editor" doc:"Caller's explicit role on effective root"`
	IsSubscribed     bool                     `json:"isSubscribed" doc:"Whether the caller is subscribed to effective root"`
	ItemCount        int                      `json:"itemCount" doc:"Number of items (across all units for a course)"`
	UnitCount        int                      `json:"unitCount" doc:"Number of units (for a root course)"`
	SubscriberCount  int                      `json:"subscriberCount" doc:"Subscriber count (for root collections)"`
	Units            []CourseUnitSummaryDTO   `json:"units" nullable:"false" doc:"Ordered course units (for root courses)"`
	Parent           *CollectionParentRefDTO  `json:"parent,omitempty" doc:"Parent course summary (present for child units)"`
	Position         *int                     `json:"position,omitempty" nullable:"true" doc:"Zero-based unit slot inside parent course"`
	PrevUnit         *CourseUnitNavRefDTO     `json:"prevUnit,omitempty" doc:"Previous unit in parent course"`
	NextUnit         *CourseUnitNavRefDTO     `json:"nextUnit,omitempty" doc:"Next unit in parent course"`
	EarlierUnitCount int                      `json:"earlierUnitCount" doc:"Number of earlier units in parent course"`
	Permissions      CollectionPermissionsDTO `json:"permissions" doc:"Effective ReBAC permissions for the caller"`
	CreatedAt        time.Time                `json:"createdAt" doc:"Creation timestamp in UTC ISO-8601 format"`
	UpdatedAt        time.Time                `json:"updatedAt" doc:"Last update timestamp in UTC ISO-8601 format"`
}

// CollectionListDTO wraps a cursor-paginated page of root collections.
type CollectionListDTO struct {
	Items      []CollectionSummaryDTO `json:"items" nullable:"false" doc:"Matching collections"`
	Total      int                    `json:"total" doc:"Total matching collections across all pages"`
	NextCursor string                 `json:"nextCursor,omitempty" doc:"Opaque cursor for fetching the next page"`
}

// ListCollectionsInput is the Huma request wrapper for GET /api/v1/collections.
type ListCollectionsInput struct {
	Scope           string `query:"scope" default:"accessible" enum:"mine,shared,subscribed,published,accessible" doc:"Listing scope"`
	Kind            string `query:"kind" enum:"deck,course," doc:"Optional root collection kind filter"`
	Query           string `query:"q" maxLength:"128" doc:"Search across title and description"`
	ContainsEntryID string `query:"containsEntryId" doc:"Optional lexicon entry public ID to annotate containsEntry"`
	EditableOnly    bool   `query:"editableOnly" default:"false" doc:"Restrict to collections the caller can edit"`
	IncludeUnits    bool   `query:"includeUnits" default:"false" doc:"Include ordered units for courses (caps limit at 50)"`
	Cursor          string `query:"cursor" doc:"Opaque keyset pagination cursor"`
	Limit           int    `query:"limit" default:"24" minimum:"1" maximum:"100" doc:"Page size (1-100, capped at 50 when includeUnits=true)"`
}

// ListCollectionsOutput is the Huma response for GET /api/v1/collections.
type ListCollectionsOutput struct {
	Body CollectionListDTO
}

// CreateCollectionBody is the JSON request body for POST /api/v1/collections.
type CreateCollectionBody struct {
	Kind        string `json:"kind,omitempty" default:"deck" enum:"deck,course" doc:"Collection kind (deck or course, immutable)"`
	Title       string `json:"title" minLength:"1" maxLength:"120" doc:"Collection title (1-120 characters)"`
	Description string `json:"description,omitempty" maxLength:"2000" doc:"Optional description (0-2000 characters)"`
	Visibility  string `json:"visibility,omitempty" default:"private" enum:"private,published" doc:"Initial visibility (publishing requires curator/admin)"`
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
	CollectionID string `path:"collectionId" doc:"Opaque collection or unit public ID"`
	Locale       string `query:"locale" default:"en" enum:"en,de" doc:"Display locale"`
}

// GetCollectionOutput is the Huma response for GET /api/v1/collections/{collectionId}.
type GetCollectionOutput struct {
	Body CollectionDetailDTO
}

// PatchCollectionBody is the JSON request body for PATCH /api/v1/collections/{collectionId}.
type PatchCollectionBody struct {
	Title       server.PatchValue[string] `json:"title,omitzero" maxLength:"120" doc:"Updated title (1-120 characters)"`
	Description server.PatchValue[string] `json:"description,omitzero" maxLength:"2000" doc:"Updated description (0-2000 characters)"`
	Visibility  server.PatchValue[string] `json:"visibility,omitzero" enum:"private,published" doc:"Updated visibility (root collections only)"`
	Position    server.PatchValue[int]    `json:"position,omitzero" minimum:"0" doc:"Updated zero-based unit position (child units only)"`
}

// PatchCollectionInput is the Huma request wrapper for PATCH /api/v1/collections/{collectionId}.
type PatchCollectionInput struct {
	CollectionID string `path:"collectionId" doc:"Opaque collection or unit public ID"`
	Body         PatchCollectionBody
}

// PatchCollectionOutput is the Huma response for PATCH /api/v1/collections/{collectionId}.
type PatchCollectionOutput struct {
	Body CollectionDetailDTO
}

// DeleteCollectionInput is the Huma request wrapper for DELETE /api/v1/collections/{collectionId}.
type DeleteCollectionInput struct {
	CollectionID string `path:"collectionId" doc:"Opaque collection or unit public ID"`
}

// DeleteCollectionOutput is the Huma 204 No Content response.
type DeleteCollectionOutput struct{}

// CreateCourseUnitBody is the JSON request body for POST /api/v1/collections/{courseId}/units.
type CreateCourseUnitBody struct {
	Title       string `json:"title" minLength:"1" maxLength:"120" doc:"Unit title (1-120 characters)"`
	Description string `json:"description,omitempty" maxLength:"2000" doc:"Optional unit description (0-2000 characters)"`
}

// CreateCourseUnitInput is the Huma request wrapper for POST /api/v1/collections/{courseId}/units.
type CreateCourseUnitInput struct {
	CourseID string `path:"courseId" doc:"Opaque parent course public ID"`
	Body     CreateCourseUnitBody
}

// CreateCourseUnitOutput is the Huma 201 Created response for POST /api/v1/collections/{courseId}/units.
type CreateCourseUnitOutput struct {
	Location string `header:"Location" doc:"Canonical URI of the created unit"`
	Body     CollectionDetailDTO
}

// ReorderCourseUnitsBody is the JSON request body for PUT /api/v1/collections/{courseId}/units/order.
type ReorderCourseUnitsBody struct {
	UnitIDs []string `json:"unitIds" nullable:"false" maxItems:"50" doc:"Exact permutation of all unit public IDs in the course"`
}

// ReorderCourseUnitsInput is the Huma request wrapper for PUT /api/v1/collections/{courseId}/units/order.
type ReorderCourseUnitsInput struct {
	CourseID string `path:"courseId" doc:"Opaque parent course public ID"`
	Body     ReorderCourseUnitsBody
}

// ReorderResultDTO reports the total count after a full reorder.
type ReorderResultDTO struct {
	Total int `json:"total" doc:"Total reordered items or units"`
}

// ReorderOutput is the Huma response for reorder endpoints.
type ReorderOutput struct {
	Body ReorderResultDTO
}

// CollectionEntrySummaryDTO summarizes a radical or kanji inside collection items.
type CollectionEntrySummaryDTO struct {
	ID          string  `json:"id" doc:"Opaque lexicon entry public ID"`
	Kind        string  `json:"kind" enum:"radical,kanji" doc:"Entry kind"`
	Character   *string `json:"character,omitempty" nullable:"true" doc:"Unicode character if present"`
	Slug        *string `json:"slug,omitempty" nullable:"true" doc:"Radical ASCII slug if radical"`
	DisplayName string  `json:"displayName" doc:"Locale-resolved display name or primary meaning"`
	StrokeCount int     `json:"strokeCount" doc:"Stroke count"`
	JLPTLevel   *int    `json:"jlptLevel,omitempty" nullable:"true" doc:"Optional JLPT level (1-5)"`
	JoyoGrade   *int    `json:"joyoGrade,omitempty" nullable:"true" doc:"Optional Joyo grade (1-8)"`
}

// CollectionItemDTO represents a single ordered entry inside a deck or course unit.
type CollectionItemDTO struct {
	Entry     CollectionEntrySummaryDTO `json:"entry" doc:"Resolved canonical lexicon entry summary"`
	Note      string                    `json:"note" doc:"Shared collection-specific study note"`
	Position  int                       `json:"position" doc:"Zero-based position in the deck or unit"`
	CreatedAt time.Time                 `json:"createdAt" doc:"Creation timestamp in UTC ISO-8601 format"`
	UpdatedAt time.Time                 `json:"updatedAt" doc:"Last update timestamp in UTC ISO-8601 format"`
}

// CollectionItemListDTO wraps a cursor-paginated page of collection items.
type CollectionItemListDTO struct {
	Items      []CollectionItemDTO `json:"items" nullable:"false" doc:"Matching collection items"`
	Total      int                 `json:"total" doc:"Total matching items"`
	NextCursor string              `json:"nextCursor,omitempty" doc:"Opaque cursor for fetching the next page"`
}

// ListCollectionItemsInput is the Huma request wrapper for GET /api/v1/collections/{collectionId}/items.
type ListCollectionItemsInput struct {
	CollectionID string `path:"collectionId" doc:"Opaque deck or unit public ID"`
	Locale       string `query:"locale" default:"en" enum:"en,de" doc:"Display locale"`
	Kind         string `query:"kind" enum:"kanji,radical," doc:"Optional lexicon entry kind filter"`
	Query        string `query:"q" maxLength:"128" doc:"Search across notes, characters, slugs, and meanings"`
	Cursor       string `query:"cursor" doc:"Opaque keyset pagination cursor"`
	Limit        int    `query:"limit" default:"50" minimum:"1" maximum:"200" doc:"Page size (1-200)"`
}

// ListCollectionItemsOutput is the Huma response for GET /api/v1/collections/{collectionId}/items.
type ListCollectionItemsOutput struct {
	Body CollectionItemListDTO
}

// AddCollectionItemEntryDTO specifies a single entry and optional note to add.
type AddCollectionItemEntryDTO struct {
	EntryID string `json:"entryId" doc:"Opaque lexicon entry public ID"`
	Note    string `json:"note,omitempty" maxLength:"2000" doc:"Optional shared note (0-2000 characters)"`
}

// AddCollectionItemsBody is the JSON request body for POST /api/v1/collections/{collectionId}/items.
type AddCollectionItemsBody struct {
	Entries           []AddCollectionItemEntryDTO `json:"entries" nullable:"false" minItems:"1" maxItems:"100" doc:"Target entries to add"`
	IncludeComponents string                      `json:"includeComponents,omitempty" default:"none" enum:"none,direct,recursive" doc:"Component expansion mode"`
	SkipEarlierUnits  *bool                       `json:"skipEarlierUnits,omitempty" doc:"Skip entries already covered by earlier units in the same course (defaults to true)"`
}

// AddCollectionItemsInput is the Huma request wrapper for POST /api/v1/collections/{collectionId}/items.
type AddCollectionItemsInput struct {
	CollectionID string `path:"collectionId" doc:"Opaque deck or unit public ID"`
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

// CoveredCollectionItemDTO describes an item skipped because an earlier unit covers it.
type CoveredCollectionItemDTO struct {
	EntryID       string              `json:"entryId" doc:"Opaque lexicon entry public ID"`
	Kind          string              `json:"kind" enum:"radical,kanji" doc:"Entry kind"`
	Character     *string             `json:"character,omitempty" nullable:"true" doc:"Unicode character if present"`
	Slug          *string             `json:"slug,omitempty" nullable:"true" doc:"Radical slug if radical"`
	DisplayName   string              `json:"displayName" doc:"Locale-resolved display name or primary meaning"`
	CoveredByUnit CourseUnitNavRefDTO `json:"coveredByUnit" doc:"Earliest covering sibling unit"`
}

// AddCollectionItemsResultDTO summarizes the outcome of batch adding items.
type AddCollectionItemsResultDTO struct {
	Added                        []AddedCollectionItemDTO   `json:"added" nullable:"false" doc:"Newly inserted items"`
	SkippedAlreadyPresent        []SkippedCollectionItemDTO `json:"skippedAlreadyPresent" nullable:"false" doc:"Items already present in this deck/unit"`
	SkippedCoveredByEarlierUnits []CoveredCollectionItemDTO `json:"skippedCoveredByEarlierUnits" nullable:"false" doc:"Items skipped because an earlier unit in the course covers them"`
	TotalItems                   int                        `json:"totalItems" doc:"Total items in the deck/unit after insertion"`
}

// AddCollectionItemsOutput is the Huma response for POST /api/v1/collections/{collectionId}/items.
type AddCollectionItemsOutput struct {
	Body AddCollectionItemsResultDTO
}

// PatchCollectionItemBody is the JSON request body for PATCH /api/v1/collections/{collectionId}/items/{entryId}.
type PatchCollectionItemBody struct {
	Note     server.PatchValue[string] `json:"note,omitzero" maxLength:"2000" doc:"Updated shared note"`
	Position server.PatchValue[int]    `json:"position,omitzero" minimum:"0" doc:"Updated zero-based position"`
}

// PatchCollectionItemInput is the Huma request wrapper for PATCH /api/v1/collections/{collectionId}/items/{entryId}.
type PatchCollectionItemInput struct {
	CollectionID string `path:"collectionId" doc:"Opaque deck or unit public ID"`
	EntryID      string `path:"entryId" doc:"Opaque lexicon entry public ID"`
	Locale       string `query:"locale" default:"en" enum:"en,de" doc:"Display locale"`
	Body         PatchCollectionItemBody
}

// PatchCollectionItemOutput is the Huma response for PATCH /api/v1/collections/{collectionId}/items/{entryId}.
type PatchCollectionItemOutput struct {
	Body CollectionItemDTO
}

// RemoveCollectionItemInput is the Huma request wrapper for DELETE /api/v1/collections/{collectionId}/items/{entryId}.
type RemoveCollectionItemInput struct {
	CollectionID string `path:"collectionId" doc:"Opaque deck or unit public ID"`
	EntryID      string `path:"entryId" doc:"Opaque lexicon entry public ID"`
}

// ReorderCollectionItemsBody is the JSON request body for PUT /api/v1/collections/{collectionId}/items/order.
type ReorderCollectionItemsBody struct {
	EntryIDs []string `json:"entryIds" nullable:"false" maxItems:"2500" doc:"Exact permutation of all entry public IDs in the deck or unit"`
}

// ReorderCollectionItemsInput is the Huma request wrapper for PUT /api/v1/collections/{collectionId}/items/order.
type ReorderCollectionItemsInput struct {
	CollectionID string `path:"collectionId" doc:"Opaque deck or unit public ID"`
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
	CollectionID string `path:"collectionId" doc:"Opaque collection or unit public ID"`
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

// --- Domain -> DTO Mappers ---

func toPermissionsDTO(p authz.CollectionPermissions) CollectionPermissionsDTO {
	return CollectionPermissionsDTO(p)
}

func toCourseUnitSummaryDTOs(units []CourseUnitSummary) []CourseUnitSummaryDTO {
	out := make([]CourseUnitSummaryDTO, 0, len(units))
	for _, u := range units {
		out = append(out, CourseUnitSummaryDTO{
			ID:            u.ID,
			Title:         u.Title,
			Description:   u.Description,
			Position:      u.Position,
			ItemCount:     u.ItemCount,
			ContainsEntry: u.ContainsEntry,
			UpdatedAt:     u.UpdatedAt.UTC(),
		})
	}
	return out
}

func toCollectionSummaryDTO(s CollectionSummary) CollectionSummaryDTO {
	return CollectionSummaryDTO{
		ID:              s.ID,
		Kind:            string(s.Kind),
		Title:           s.Title,
		Description:     s.Description,
		Visibility:      string(s.Visibility),
		PublishedAt:     s.PublishedAt,
		Owner:           CollectionOwnerDTO(s.Owner),
		MyRole:          string(s.MyRole),
		IsSubscribed:    s.IsSubscribed,
		ItemCount:       s.ItemCount,
		UnitCount:       s.UnitCount,
		SubscriberCount: s.SubscriberCount,
		ContainsEntry:   s.ContainsEntry,
		Units:           toCourseUnitSummaryDTOs(s.Units),
		Permissions:     toPermissionsDTO(s.Permissions),
		CreatedAt:       s.CreatedAt.UTC(),
		UpdatedAt:       s.UpdatedAt.UTC(),
	}
}

func toCollectionDetailDTO(d CollectionDetail) CollectionDetailDTO {
	var parent *CollectionParentRefDTO
	if d.Parent != nil {
		parent = &CollectionParentRefDTO{
			ID:         d.Parent.ID,
			Title:      d.Parent.Title,
			Visibility: string(d.Parent.Visibility),
			UnitCount:  d.Parent.UnitCount,
		}
	}
	var prevUnit *CourseUnitNavRefDTO
	if d.PrevUnit != nil {
		u := CourseUnitNavRefDTO(*d.PrevUnit)
		prevUnit = &u
	}
	var nextUnit *CourseUnitNavRefDTO
	if d.NextUnit != nil {
		u := CourseUnitNavRefDTO(*d.NextUnit)
		nextUnit = &u
	}
	return CollectionDetailDTO{
		ID:               d.ID,
		Kind:             string(d.Kind),
		Title:            d.Title,
		Description:      d.Description,
		Visibility:       string(d.Visibility),
		PublishedAt:      d.PublishedAt,
		Owner:            CollectionOwnerDTO(d.Owner),
		MyRole:           string(d.MyRole),
		IsSubscribed:     d.IsSubscribed,
		ItemCount:        d.ItemCount,
		UnitCount:        d.UnitCount,
		SubscriberCount:  d.SubscriberCount,
		Units:            toCourseUnitSummaryDTOs(d.Units),
		Parent:           parent,
		Position:         d.Position,
		PrevUnit:         prevUnit,
		NextUnit:         nextUnit,
		EarlierUnitCount: d.EarlierUnitCount,
		Permissions:      toPermissionsDTO(d.Permissions),
		CreatedAt:        d.CreatedAt.UTC(),
		UpdatedAt:        d.UpdatedAt.UTC(),
	}
}

func toCollectionEntrySummaryDTO(e LexiconEntrySummary) CollectionEntrySummaryDTO {
	return CollectionEntrySummaryDTO{
		ID:          e.ID,
		Kind:        string(e.Kind),
		Character:   e.Character,
		Slug:        e.Slug,
		DisplayName: e.DisplayName,
		StrokeCount: e.StrokeCount,
		JLPTLevel:   e.JLPTLevel,
		JoyoGrade:   e.JoyoGrade,
	}
}

func toCollectionItemDTO(it CollectionItem) CollectionItemDTO {
	return CollectionItemDTO{
		Entry:     toCollectionEntrySummaryDTO(it.Entry),
		Note:      it.Note,
		Position:  it.Position,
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
	covered := make([]CoveredCollectionItemDTO, 0, len(r.SkippedCoveredByEarlierUnits))
	for _, c := range r.SkippedCoveredByEarlierUnits {
		covered = append(covered, CoveredCollectionItemDTO{
			EntryID:       c.EntryID,
			Kind:          string(c.Kind),
			Character:     c.Character,
			Slug:          c.Slug,
			DisplayName:   c.DisplayName,
			CoveredByUnit: CourseUnitNavRefDTO(c.CoveredByUnit),
		})
	}
	return AddCollectionItemsResultDTO{
		Added:                        added,
		SkippedAlreadyPresent:        present,
		SkippedCoveredByEarlierUnits: covered,
		TotalItems:                   r.TotalItems,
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
