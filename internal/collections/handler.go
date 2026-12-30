package collections

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"strconv"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
	"github.com/vulpeculaconst/momiji/internal/server"
	"github.com/vulpeculaconst/momiji/pkg/apierr"
	"github.com/vulpeculaconst/momiji/pkg/richtext"
)

// RateLimiter enforces per-user write and collection-share rate limits and resolves normalized client IPs.
// Check methods return (0, true) when allowed or (retryAfter, false) when throttled.
type RateLimiter interface {
	ClientIP(remoteAddr, xForwardedFor string) string
	CheckUserWrite(userPublicID string) (retryAfter time.Duration, allowed bool)
	CheckCollectionShare(clientIP, userPublicID string) (retryAfter time.Duration, allowed bool)
}

var errHandlerRateLimited = errors.New("collections: rate limited")

// Handler exposes HTTP JSON endpoints for /api/v1/collections*.
type Handler struct {
	service *Service
	limiter RateLimiter
	logger  *slog.Logger
}

// NewHandler constructs a collections Handler (nil-service and nil-limiter safe for OpenAPI export).
func NewHandler(service *Service, limiter RateLimiter, logger *slog.Logger) *Handler {
	return &Handler{
		service: service,
		limiter: limiter,
		logger:  server.EnsureContextLogger(logger),
	}
}

// Register mounts /api/v1/collections* operations onto api.
func (h *Handler) Register(api huma.API) {
	grp := huma.NewGroup(api, "/api/v1/collections")
	sec := []map[string][]string{{"sessionCookie": {}}, {"bearerAuth": {}}}

	readErrors := []int{
		http.StatusBadRequest,
		http.StatusUnauthorized,
		http.StatusForbidden,
		http.StatusNotFound,
		http.StatusUnprocessableEntity,
		http.StatusInternalServerError,
	}
	jsonReadErrors := []int{
		http.StatusBadRequest,
		http.StatusUnauthorized,
		http.StatusForbidden,
		http.StatusNotFound,
		http.StatusRequestEntityTooLarge,
		http.StatusUnsupportedMediaType,
		http.StatusUnprocessableEntity,
		http.StatusInternalServerError,
	}
	writeErrors := []int{
		http.StatusBadRequest,
		http.StatusUnauthorized,
		http.StatusForbidden,
		http.StatusNotFound,
		http.StatusConflict,
		http.StatusRequestEntityTooLarge,
		http.StatusUnsupportedMediaType,
		http.StatusUnprocessableEntity,
		http.StatusTooManyRequests,
		http.StatusInternalServerError,
	}

	huma.Register(grp, huma.Operation{
		OperationID:   "listCollections",
		Method:        http.MethodGet,
		Path:          "",
		Summary:       "List collections",
		Description:   "Returns a filtered, cursor-paginated list of root collections visible to the authenticated user.",
		Tags:          []string{"collections"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors: []int{
			http.StatusBadRequest,
			http.StatusUnauthorized,
			http.StatusForbidden,
			http.StatusUnprocessableEntity,
			http.StatusInternalServerError,
		},
	}, h.listCollections)

	huma.Register(grp, huma.Operation{
		OperationID:   "createCollection",
		Method:        http.MethodPost,
		Path:          "",
		Summary:       "Create collection",
		Description:   "Creates a new root collection or, when parentId is supplied, a child collection.",
		Tags:          []string{"collections"},
		DefaultStatus: http.StatusCreated,
		Security:      sec,
		Errors:        writeErrors,
	}, h.createCollection)

	huma.Register(grp, huma.Operation{
		OperationID:   "importCollection",
		Method:        http.MethodPost,
		Path:          "/import",
		Summary:       "Import collection subtree",
		Description:   "Imports a portable momiji.deck.v1 JSON payload into a new root collection or as a child sub-deck under parentId.",
		Tags:          []string{"collections"},
		DefaultStatus: http.StatusCreated,
		MaxBodyBytes:  MaxImportBodyBytes,
		Middlewares:   huma.Middlewares{h.writePreBodyAuthAndRateLimit(api, "importCollection")},
		Security:      sec,
		Errors:        writeErrors,
	}, h.importCollection)

	huma.Register(grp, huma.Operation{
		OperationID:   "getCollection",
		Method:        http.MethodGet,
		Path:          "/{collectionId}",
		Summary:       "Get collection detail",
		Description:   "Returns full tree context, children, settings, effectiveSettings, permissions, and counts for a collection.",
		Tags:          []string{"collections"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        readErrors,
	}, h.getCollection)

	huma.Register(grp, huma.Operation{
		OperationID:   "patchCollection",
		Method:        http.MethodPatch,
		Path:          "/{collectionId}",
		Summary:       "Update collection",
		Description:   "Partially updates metadata, visibility (root only), position (child only), or settings overrides.",
		Tags:          []string{"collections"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        writeErrors,
	}, h.patchCollection)

	huma.Register(grp, huma.Operation{
		OperationID:   "deleteCollection",
		Method:        http.MethodDelete,
		Path:          "/{collectionId}",
		Summary:       "Delete collection",
		Description:   "Deletes a collection and cascades its descendant subtree, items, overlays, members, and subscriptions.",
		Tags:          []string{"collections"},
		DefaultStatus: http.StatusNoContent,
		Security:      sec,
		Errors:        writeErrors,
	}, h.deleteCollection)

	huma.Register(grp, huma.Operation{
		OperationID:   "createChildCollection",
		Method:        http.MethodPost,
		Path:          "/{collectionId}/children",
		Summary:       "Create child collection",
		Description:   "Appends a new ordered child collection under the target collection.",
		Tags:          []string{"collections"},
		DefaultStatus: http.StatusCreated,
		Security:      sec,
		Errors:        writeErrors,
	}, h.createChildCollection)

	huma.Register(grp, huma.Operation{
		OperationID:   "attachChildCollection",
		Method:        http.MethodPost,
		Path:          "/{collectionId}/children/attach",
		Summary:       "Attach child collection",
		Description:   "Moves or clones an existing collection subtree as a child of the target collection.",
		Tags:          []string{"collections"},
		DefaultStatus: http.StatusOK,
		Responses: map[string]*huma.Response{
			"201": {
				Description: http.StatusText(http.StatusCreated),
				Headers: map[string]*huma.Param{
					"Location": {
						Schema: &huma.Schema{
							Type:        huma.TypeString,
							Description: "Canonical URI of the cloned child collection",
						},
					},
				},
				Content: map[string]*huma.MediaType{
					"application/json": {
						Schema: &huma.Schema{
							Ref: "#/components/schemas/CollectionDetailDTO",
						},
					},
				},
			},
		},
		Security: sec,
		Errors:   writeErrors,
	}, h.attachChildCollection)

	huma.Register(grp, huma.Operation{
		OperationID:   "reorderChildCollections",
		Method:        http.MethodPut,
		Path:          "/{collectionId}/children/order",
		Summary:       "Reorder child collections",
		Description:   "Atomically reorders all direct children of a collection to match the supplied permutation.",
		Tags:          []string{"collections"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        writeErrors,
	}, h.reorderChildCollections)

	huma.Register(grp, huma.Operation{
		OperationID:   "listCollectionItems",
		Method:        http.MethodGet,
		Path:          "/{collectionId}/items",
		Summary:       "List collection items",
		Description:   "Returns a filtered, cursor-paginated page of enriched items inside a collection.",
		Tags:          []string{"collections"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        readErrors,
	}, h.listCollectionItems)

	huma.Register(grp, huma.Operation{
		OperationID:   "addCollectionItems",
		Method:        http.MethodPost,
		Path:          "/{collectionId}/items",
		Summary:       "Add items to collection",
		Description:   "Batch-adds entries using effectiveSettings defaults with optional component expansion overrides and pre-order tree deduplication.",
		Tags:          []string{"collections"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        writeErrors,
	}, h.addCollectionItems)

	huma.Register(grp, huma.Operation{
		OperationID:   "previewCollectionComponents",
		Method:        http.MethodPost,
		Path:          "/{collectionId}/items/preview-components",
		Summary:       "Preview auto-expanded components for batch add",
		Description:   "Read-only dry-run preview of which component dependencies would be auto-added, already present, or covered by earlier collections.",
		Tags:          []string{"collections"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        jsonReadErrors,
	}, h.previewCollectionComponents)

	huma.Register(grp, huma.Operation{
		OperationID:   "checkCollectionItemPresence",
		Method:        http.MethodPost,
		Path:          "/{collectionId}/items/presence",
		Summary:       "Check item presence in deck and earlier tree",
		Description:   "Batch-checks up to 500 entry IDs for presence in the target collection and coverage by earlier tree collections.",
		Tags:          []string{"collections"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        jsonReadErrors,
	}, h.checkCollectionItemPresence)

	huma.Register(grp, huma.Operation{
		OperationID:   "reorderCollectionItems",
		Method:        http.MethodPut,
		Path:          "/{collectionId}/items/order",
		Summary:       "Reorder collection items",
		Description:   "Atomically reorders all items in a collection to match the supplied permutation.",
		Tags:          []string{"collections"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        writeErrors,
	}, h.reorderCollectionItems)

	huma.Register(grp, huma.Operation{
		OperationID:   "patchCollectionItem",
		Method:        http.MethodPatch,
		Path:          "/{collectionId}/items/{entryId}",
		Summary:       "Update collection item",
		Description:   "Updates the shared note and/or position of an item in a collection.",
		Tags:          []string{"collections"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        writeErrors,
	}, h.patchCollectionItem)

	huma.Register(grp, huma.Operation{
		OperationID:   "removeCollectionItem",
		Method:        http.MethodDelete,
		Path:          "/{collectionId}/items/{entryId}",
		Summary:       "Remove collection item",
		Description:   "Removes an entry from a collection and compacts item positions.",
		Tags:          []string{"collections"},
		DefaultStatus: http.StatusNoContent,
		Security:      sec,
		Errors:        writeErrors,
	}, h.removeCollectionItem)

	huma.Register(grp, huma.Operation{
		OperationID:   "moveCollectionItem",
		Method:        http.MethodPost,
		Path:          "/{collectionId}/items/{entryId}/move",
		Summary:       "Move collection item",
		Description:   "Atomically moves a collection item and its deck-item overlay to another editable collection.",
		Tags:          []string{"collections"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        writeErrors,
	}, h.moveCollectionItem)

	huma.Register(grp, huma.Operation{
		OperationID:   "putCollectionItemOverlay",
		Method:        http.MethodPut,
		Path:          "/{collectionId}/items/{entryId}/overlay",
		Summary:       "Replace deck-item overlay",
		Description:   "Validates and replaces the deck-item overlay for an entry in a collection.",
		Tags:          []string{"collections"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        writeErrors,
	}, h.putCollectionItemOverlay)

	huma.Register(grp, huma.Operation{
		OperationID:   "patchCollectionItemOverlay",
		Method:        http.MethodPatch,
		Path:          "/{collectionId}/items/{entryId}/overlay",
		Summary:       "Partially update deck-item overlay",
		Description:   "Updates only supplied reading overlay fields or note on a collection item, preserving omitted fields and all translations untouched.",
		Tags:          []string{"collections"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        writeErrors,
	}, h.patchCollectionItemOverlay)

	huma.Register(grp, huma.Operation{
		OperationID:   "listVocabSuggestions",
		Method:        http.MethodGet,
		Path:          "/{collectionId}/kanji/{kanjiId}/vocab-suggestions",
		Summary:       "List smart vocab suggestions for a kanji",
		Description:   "Returns frequency-ranked vocabulary suggestions containing the target kanji filtered by deck/learned/all kanji scope, reading facets, and optional search.",
		Tags:          []string{"collections"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        readErrors,
	}, h.listVocabSuggestions)

	huma.Register(grp, huma.Operation{
		OperationID:   "getCollectionExternalKanji",
		Method:        http.MethodGet,
		Path:          "/{collectionId}/external-kanji",
		Summary:       "Report external kanji dependencies",
		Description:   "Reports primary-form kanji required by non-usually-kana vocabulary inside a collection or subtree that are absent from the tree.",
		Tags:          []string{"collections"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        readErrors,
	}, h.getCollectionExternalKanji)

	huma.Register(grp, huma.Operation{
		OperationID:   "getCollectionItemEffective",
		Method:        http.MethodGet,
		Path:          "/{collectionId}/items/{entryId}/effective",
		Summary:       "Get effective resolved collection item",
		Description:   "Returns the Base -> Deck resolved view alongside deck language and raw deck overlay metadata.",
		Tags:          []string{"collections"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        readErrors,
	}, h.getCollectionItemEffective)

	huma.Register(grp, huma.Operation{
		OperationID:   "cloneCollection",
		Method:        http.MethodPost,
		Path:          "/{collectionId}/clone",
		Summary:       "Clone collection subtree",
		Description:   "Deep-clones a collection subtree (items and item overlays) into a new private root collection.",
		Tags:          []string{"collections"},
		DefaultStatus: http.StatusCreated,
		Security:      sec,
		Errors:        writeErrors,
	}, h.cloneCollection)

	huma.Register(grp, huma.Operation{
		OperationID:   "exportCollection",
		Method:        http.MethodGet,
		Path:          "/{collectionId}/export",
		Summary:       "Export collection subtree",
		Description:   "Exports a collection subtree (items, attachments, enabled-locale overlays, and settings) as a portable momiji.deck.v1 JSON document.",
		Tags:          []string{"collections"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        readErrors,
	}, h.exportCollection)

	huma.Register(grp, huma.Operation{
		OperationID:   "subscribeCollection",
		Method:        http.MethodPut,
		Path:          "/{collectionId}/subscription",
		Summary:       "Subscribe to collection",
		Description:   "Idempotently subscribes the caller to a visible root collection.",
		Tags:          []string{"collections"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        writeErrors,
	}, h.subscribeCollection)

	huma.Register(grp, huma.Operation{
		OperationID:   "unsubscribeCollection",
		Method:        http.MethodDelete,
		Path:          "/{collectionId}/subscription",
		Summary:       "Unsubscribe from collection",
		Description:   "Removes the caller's subscription from a root collection.",
		Tags:          []string{"collections"},
		DefaultStatus: http.StatusNoContent,
		Security:      sec,
		Errors:        writeErrors,
	}, h.unsubscribeCollection)

	huma.Register(grp, huma.Operation{
		OperationID:   "listCollectionMembers",
		Method:        http.MethodGet,
		Path:          "/{collectionId}/members",
		Summary:       "List collection members",
		Description:   "Lists explicit viewer and editor members on a root collection (manager-only).",
		Tags:          []string{"collections"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        readErrors,
	}, h.listCollectionMembers)

	huma.Register(grp, huma.Operation{
		OperationID:   "addCollectionMember",
		Method:        http.MethodPost,
		Path:          "/{collectionId}/members",
		Summary:       "Add collection member",
		Description:   "Grants viewer or editor access on a root collection by exact username.",
		Tags:          []string{"collections"},
		DefaultStatus: http.StatusCreated,
		Security:      sec,
		Errors:        writeErrors,
	}, h.addCollectionMember)

	huma.Register(grp, huma.Operation{
		OperationID:   "patchCollectionMember",
		Method:        http.MethodPatch,
		Path:          "/{collectionId}/members/{userId}",
		Summary:       "Update member role",
		Description:   "Updates an existing member's role on a root collection.",
		Tags:          []string{"collections"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        writeErrors,
	}, h.patchCollectionMember)

	huma.Register(grp, huma.Operation{
		OperationID:   "removeCollectionMember",
		Method:        http.MethodDelete,
		Path:          "/{collectionId}/members/{userId}",
		Summary:       "Remove or leave collection",
		Description:   "Removes a member from a root collection (manager action or self-leave).",
		Tags:          []string{"collections"},
		DefaultStatus: http.StatusNoContent,
		Security:      sec,
		Errors:        writeErrors,
	}, h.removeCollectionMember)
}

func (h *Handler) listCollections(ctx context.Context, input *ListCollectionsInput) (*ListCollectionsOutput, error) {
	res, err := h.service.List(ctx, authz.PrincipalFromContext(ctx), ListFilter{
		Scope:            ListScope(input.Scope),
		Query:            input.Query,
		ContainsEntryID:  input.ContainsEntryID,
		ExcludeSubtreeOf: input.ExcludeSubtreeOf,
		EditableOnly:     input.EditableOnly,
		Cursor:           input.Cursor,
		Limit:            input.Limit,
	})
	if err != nil {
		return nil, h.mapError(ctx, "listCollections", err)
	}
	items := make([]CollectionSummaryDTO, 0, len(res.Items))
	for _, it := range res.Items {
		items = append(items, toCollectionSummaryDTO(it))
	}
	return &ListCollectionsOutput{
		Body: CollectionListDTO{
			Items:      items,
			Total:      res.Total,
			NextCursor: res.NextCursor,
		},
	}, nil
}

func (h *Handler) createCollection(ctx context.Context, input *CreateCollectionInput) (*CreateCollectionOutput, error) {
	actor := authz.PrincipalFromContext(ctx)
	if err := h.authorizeAndRateLimitWrite(ctx, "createCollection", actor); err != nil {
		return nil, err
	}
	desc, descIssues := parseOptionalRichDoc("description", input.Body.Description, richtext.LimitsDescription)
	if len(descIssues) > 0 {
		return nil, h.mapError(ctx, "createCollection", &ValidationError{Issues: descIssues})
	}
	created, err := h.service.Create(ctx, actor, CreateInput{
		ParentID:    input.Body.ParentID,
		Title:       input.Body.Title,
		Description: desc,
		Visibility:  authz.CollectionVisibility(input.Body.Visibility),
		Settings:    toCreateSettingsInput(input.Body.Settings),
	})
	if err != nil {
		return nil, h.mapError(ctx, "createCollection", err)
	}
	return &CreateCollectionOutput{
		Location: fmt.Sprintf("/api/v1/collections/%s", created.ID),
		Body:     toCollectionDetailDTO(created),
	}, nil
}

func (h *Handler) getCollection(ctx context.Context, input *GetCollectionInput) (*GetCollectionOutput, error) {
	detail, err := h.service.Get(ctx, authz.PrincipalFromContext(ctx), input.CollectionID, input.Locale)
	if err != nil {
		return nil, h.mapError(ctx, "getCollection", err)
	}
	return &GetCollectionOutput{
		Body: toCollectionDetailDTO(detail),
	}, nil
}

func (h *Handler) patchCollection(ctx context.Context, input *PatchCollectionInput) (*PatchCollectionOutput, error) {
	actor := authz.PrincipalFromContext(ctx)
	if err := h.authorizeAndRateLimitWrite(ctx, "patchCollection", actor); err != nil {
		return nil, err
	}
	desc, descIssues := parseOptionalRichDoc("description", input.Body.Description, richtext.LimitsDescription)
	if len(descIssues) > 0 {
		return nil, h.mapError(ctx, "patchCollection", &ValidationError{Issues: descIssues})
	}
	updated, err := h.service.Patch(ctx, actor, input.CollectionID, PatchInput{
		HasTitle:        input.Body.Title.Set,
		TitleNull:       input.Body.Title.Null,
		Title:           input.Body.Title.Value,
		HasDescription:  input.Body.Description.Set,
		DescriptionNull: input.Body.Description.Null,
		Description:     desc,
		HasVisibility:   input.Body.Visibility.Set,
		VisibilityNull:  input.Body.Visibility.Null,
		Visibility:      input.Body.Visibility.Value,
		HasPosition:     input.Body.Position.Set,
		PositionNull:    input.Body.Position.Null,
		Position:        input.Body.Position.Value,
		Settings:        toPatchSettingsInput(input.Body.Settings),
	})
	if err != nil {
		return nil, h.mapError(ctx, "patchCollection", err)
	}
	return &PatchCollectionOutput{
		Body: toCollectionDetailDTO(updated),
	}, nil
}

func (h *Handler) deleteCollection(ctx context.Context, input *DeleteCollectionInput) (*DeleteCollectionOutput, error) {
	actor := authz.PrincipalFromContext(ctx)
	if err := h.authorizeAndRateLimitWrite(ctx, "deleteCollection", actor); err != nil {
		return nil, err
	}
	if err := h.service.Delete(ctx, actor, input.CollectionID); err != nil {
		return nil, h.mapError(ctx, "deleteCollection", err)
	}
	return &DeleteCollectionOutput{}, nil
}

func (h *Handler) createChildCollection(ctx context.Context, input *CreateChildCollectionInput) (*CreateChildCollectionOutput, error) {
	actor := authz.PrincipalFromContext(ctx)
	if err := h.authorizeAndRateLimitWrite(ctx, "createChildCollection", actor); err != nil {
		return nil, err
	}
	desc, descIssues := parseOptionalRichDoc("description", input.Body.Description, richtext.LimitsDescription)
	if len(descIssues) > 0 {
		return nil, h.mapError(ctx, "createChildCollection", &ValidationError{Issues: descIssues})
	}
	created, err := h.service.CreateChild(ctx, actor, input.CollectionID, CreateChildInput{
		Title:       input.Body.Title,
		Description: desc,
		Settings:    toCreateSettingsInput(input.Body.Settings),
	})
	if err != nil {
		return nil, h.mapError(ctx, "createChildCollection", err)
	}
	return &CreateChildCollectionOutput{
		Location: fmt.Sprintf("/api/v1/collections/%s", created.ID),
		Body:     toCollectionDetailDTO(created),
	}, nil
}

func (h *Handler) attachChildCollection(ctx context.Context, input *AttachChildCollectionInput) (*AttachChildCollectionOutput, error) {
	actor := authz.PrincipalFromContext(ctx)
	if err := h.authorizeAndRateLimitWrite(ctx, "attachChildCollection", actor); err != nil {
		return nil, err
	}
	mode := AttachMode(input.Body.Mode)
	attached, err := h.service.AttachChild(ctx, actor, input.CollectionID, AttachChildInput{
		SourceCollectionID: input.Body.SourceCollectionID,
		Mode:               mode,
	})
	if err != nil {
		return nil, h.mapError(ctx, "attachChildCollection", err)
	}
	out := &AttachChildCollectionOutput{
		Status: http.StatusOK,
		Body:   toCollectionDetailDTO(attached),
	}
	if mode == AttachModeClone {
		out.Status = http.StatusCreated
		out.Location = fmt.Sprintf("/api/v1/collections/%s", attached.ID)
	}
	return out, nil
}

func (h *Handler) reorderChildCollections(ctx context.Context, input *ReorderChildCollectionsInput) (*ReorderOutput, error) {
	actor := authz.PrincipalFromContext(ctx)
	if err := h.authorizeAndRateLimitWrite(ctx, "reorderChildCollections", actor); err != nil {
		return nil, err
	}
	total, err := h.service.ReorderChildren(ctx, actor, input.CollectionID, input.Body.ChildIDs)
	if err != nil {
		return nil, h.mapError(ctx, "reorderChildCollections", err)
	}
	return &ReorderOutput{
		Body: ReorderResultDTO{Total: total},
	}, nil
}

func (h *Handler) listCollectionItems(ctx context.Context, input *ListCollectionItemsInput) (*ListCollectionItemsOutput, error) {
	var kindPtr *EntryKind
	if input.Kind != "" {
		k := EntryKind(input.Kind)
		kindPtr = &k
	}
	res, err := h.service.ListItems(ctx, authz.PrincipalFromContext(ctx), input.CollectionID, ListItemsFilter{
		Locale: input.Locale,
		Kind:   kindPtr,
		Query:  input.Query,
		Cursor: input.Cursor,
		Limit:  input.Limit,
	})
	if err != nil {
		return nil, h.mapError(ctx, "listCollectionItems", err)
	}
	items := make([]CollectionItemDTO, 0, len(res.Items))
	for _, it := range res.Items {
		items = append(items, toCollectionItemDTO(it))
	}
	return &ListCollectionItemsOutput{
		Body: CollectionItemListDTO{
			Items:      items,
			Total:      res.Total,
			NextCursor: res.NextCursor,
		},
	}, nil
}

func (h *Handler) addCollectionItems(ctx context.Context, input *AddCollectionItemsInput) (*AddCollectionItemsOutput, error) {
	actor := authz.PrincipalFromContext(ctx)
	if err := h.authorizeAndRateLimitWrite(ctx, "addCollectionItems", actor); err != nil {
		return nil, err
	}
	var reqInclude *IncludeComponentsMode
	if input.Body.IncludeComponents != nil {
		m := IncludeComponentsMode(*input.Body.IncludeComponents)
		reqInclude = &m
	}
	var noteIssues []ValidationIssue
	entries := make([]AddItemEntryInput, 0, len(input.Body.Entries))
	for i, e := range input.Body.Entries {
		noteDoc, nIssues := parseOptionalRichDoc(fmt.Sprintf("entries[%d].note", i), e.Note, richtext.LimitsNote)
		noteIssues = append(noteIssues, nIssues...)
		var entryInc *IncludeComponentsMode
		if e.IncludeComponents != nil {
			m := IncludeComponentsMode(*e.IncludeComponents)
			entryInc = &m
		}
		var readingMode *entryoverlay.SelectionMode
		if e.ReadingSelectionMode != nil {
			m := entryoverlay.SelectionMode(*e.ReadingSelectionMode)
			readingMode = &m
		}
		var readingRules []entryoverlay.ReadingKey
		if e.ReadingRules != nil {
			readingRules = make([]entryoverlay.ReadingKey, 0, len(e.ReadingRules))
			for _, rr := range e.ReadingRules {
				readingRules = append(readingRules, entryoverlay.ReadingKey{
					ReadingType: entryoverlay.ReadingType(rr.ReadingType),
					Reading:     rr.Reading,
					Okurigana:   rr.Okurigana,
				})
			}
		}
		var entryParentRole *ParentRole
		if e.ParentRole != nil {
			r := ParentRole(*e.ParentRole)
			entryParentRole = &r
		}
		entries = append(entries, AddItemEntryInput{
			EntryID:              e.EntryID,
			Note:                 noteDoc,
			IncludeComponents:    entryInc,
			ParentEntryID:        e.ParentEntryID,
			ParentRole:           entryParentRole,
			InsertBeforeEntryID:  e.InsertBeforeEntryID,
			ReadingSelectionMode: readingMode,
			ReadingRules:         readingRules,
		})
	}
	if len(noteIssues) > 0 {
		return nil, h.mapError(ctx, "addCollectionItems", &ValidationError{Issues: noteIssues})
	}
	res, err := h.service.AddItems(ctx, actor, input.CollectionID, AddItemsInput{
		Locale:              input.Locale,
		Entries:             entries,
		IncludeComponents:   reqInclude,
		SkipEarlierItems:    input.Body.SkipEarlierItems,
		ExcludeComponentIDs: input.Body.ExcludeComponentIDs,
	})
	if err != nil {
		return nil, h.mapError(ctx, "addCollectionItems", err)
	}
	return &AddCollectionItemsOutput{
		Body: toAddCollectionItemsResultDTO(res),
	}, nil
}

func (h *Handler) previewCollectionComponents(ctx context.Context, input *PreviewCollectionComponentsInput) (*PreviewCollectionComponentsOutput, error) {
	var reqInclude *IncludeComponentsMode
	if input.Body.IncludeComponents != nil {
		m := IncludeComponentsMode(*input.Body.IncludeComponents)
		reqInclude = &m
	}
	entries := make([]PreviewComponentsEntryInput, 0, len(input.Body.Entries))
	for _, e := range input.Body.Entries {
		var entryInc *IncludeComponentsMode
		if e.IncludeComponents != nil {
			m := IncludeComponentsMode(*e.IncludeComponents)
			entryInc = &m
		}
		entries = append(entries, PreviewComponentsEntryInput{
			EntryID:           e.EntryID,
			IncludeComponents: entryInc,
		})
	}
	res, err := h.service.PreviewComponents(ctx, authz.PrincipalFromContext(ctx), input.CollectionID, PreviewComponentsInput{
		Locale:            input.Locale,
		Entries:           entries,
		IncludeComponents: reqInclude,
		SkipEarlierItems:  input.Body.SkipEarlierItems,
	})
	if err != nil {
		return nil, h.mapError(ctx, "previewCollectionComponents", err)
	}
	return &PreviewCollectionComponentsOutput{
		Body: toPreviewCollectionComponentsResultDTO(res),
	}, nil
}

func (h *Handler) checkCollectionItemPresence(ctx context.Context, input *CheckCollectionItemPresenceInput) (*CheckCollectionItemPresenceOutput, error) {
	res, err := h.service.CheckItemPresence(ctx, authz.PrincipalFromContext(ctx), input.CollectionID, input.Body.EntryIDs)
	if err != nil {
		return nil, h.mapError(ctx, "checkCollectionItemPresence", err)
	}
	present := make([]string, 0, len(res.PresentIDs))
	present = append(present, res.PresentIDs...)
	covered := make(map[string]CollectionNavRefDTO, len(res.CoveredByEarlier))
	for id, ref := range res.CoveredByEarlier {
		covered[id] = toCollectionNavRefDTO(ref)
	}
	return &CheckCollectionItemPresenceOutput{
		Body: CollectionItemPresenceDTO{
			PresentIDs:       present,
			CoveredByEarlier: covered,
		},
	}, nil
}

func (h *Handler) moveCollectionItem(ctx context.Context, input *MoveCollectionItemInput) (*MoveCollectionItemOutput, error) {
	actor := authz.PrincipalFromContext(ctx)
	if err := h.authorizeAndRateLimitWrite(ctx, "moveCollectionItem", actor); err != nil {
		return nil, err
	}
	moved, err := h.service.MoveItem(ctx, actor, input.CollectionID, input.EntryID, input.Body.TargetCollectionID, input.Locale)
	if err != nil {
		return nil, h.mapError(ctx, "moveCollectionItem", err)
	}
	return &MoveCollectionItemOutput{
		Body: toCollectionItemDTO(moved),
	}, nil
}

func (h *Handler) patchCollectionItem(ctx context.Context, input *PatchCollectionItemInput) (*PatchCollectionItemOutput, error) {
	actor := authz.PrincipalFromContext(ctx)
	if err := h.authorizeAndRateLimitWrite(ctx, "patchCollectionItem", actor); err != nil {
		return nil, err
	}
	noteDoc, noteIssues := parseOptionalRichDoc("note", input.Body.Note, richtext.LimitsNote)
	if len(noteIssues) > 0 {
		return nil, h.mapError(ctx, "patchCollectionItem", &ValidationError{Issues: noteIssues})
	}
	updated, err := h.service.PatchItem(ctx, actor, input.CollectionID, input.EntryID, PatchItemInput{
		Locale:            input.Locale,
		HasNote:           input.Body.Note.Set,
		NoteNull:          input.Body.Note.Null,
		Note:              noteDoc,
		HasPosition:       input.Body.Position.Set,
		PositionNull:      input.Body.Position.Null,
		Position:          input.Body.Position.Value,
		HasParentEntryID:  input.Body.ParentEntryID.Set,
		ParentEntryIDNull: input.Body.ParentEntryID.Null,
		ParentEntryID:     input.Body.ParentEntryID.Value,
		HasParentRole:     input.Body.ParentRole.Set,
		ParentRoleNull:    input.Body.ParentRole.Null,
		ParentRole:        ParentRole(input.Body.ParentRole.Value),
	})
	if err != nil {
		return nil, h.mapError(ctx, "patchCollectionItem", err)
	}
	return &PatchCollectionItemOutput{
		Body: toCollectionItemDTO(updated),
	}, nil
}

func (h *Handler) putCollectionItemOverlay(ctx context.Context, input *PutCollectionItemOverlayInput) (*PutCollectionItemOverlayOutput, error) {
	actor := authz.PrincipalFromContext(ctx)
	if err := h.authorizeAndRateLimitWrite(ctx, "putCollectionItemOverlay", actor); err != nil {
		return nil, err
	}
	overlayIn, ovIssues := toDomainContentOverlay(input.Body)
	if len(ovIssues) > 0 {
		return nil, h.mapError(ctx, "putCollectionItemOverlay", &ValidationError{Issues: ovIssues})
	}
	updated, err := h.service.PutItemOverlay(ctx, actor, input.CollectionID, input.EntryID, overlayIn)
	if err != nil {
		return nil, h.mapError(ctx, "putCollectionItemOverlay", err)
	}
	return &PutCollectionItemOverlayOutput{
		Body: toContentOverlayDTO(updated),
	}, nil
}

func (h *Handler) patchCollectionItemOverlay(ctx context.Context, input *PatchCollectionItemOverlayInput) (*PatchCollectionItemOverlayOutput, error) {
	actor := authz.PrincipalFromContext(ctx)
	if err := h.authorizeAndRateLimitWrite(ctx, "patchCollectionItemOverlay", actor); err != nil {
		return nil, err
	}
	noteDoc, noteIssues := parseOptionalRichDoc("note", input.Body.Note, richtext.LimitsNote)
	if len(noteIssues) > 0 {
		return nil, h.mapError(ctx, "patchCollectionItemOverlay", &ValidationError{Issues: noteIssues})
	}
	patch := PatchItemOverlayInput{
		HasReadingSelectionMode:  input.Body.ReadingSelectionMode.Set,
		ReadingSelectionModeNull: input.Body.ReadingSelectionMode.Null,
		ReadingSelectionMode:     entryoverlay.SelectionMode(input.Body.ReadingSelectionMode.Value),
		HasReadingRules:          input.Body.ReadingRules.Set,
		ReadingRulesNull:         input.Body.ReadingRules.Null,
		HasCustomReadings:        input.Body.CustomReadings.Set,
		CustomReadingsNull:       input.Body.CustomReadings.Null,
		HasNote:                  input.Body.Note.Set,
		NoteNull:                 input.Body.Note.Null,
		Note:                     noteDoc,
	}
	if input.Body.ReadingRules.Set && !input.Body.ReadingRules.Null {
		rules := make([]entryoverlay.ReadingKey, 0, len(input.Body.ReadingRules.Value))
		for _, rr := range input.Body.ReadingRules.Value {
			rules = append(rules, entryoverlay.ReadingKey{
				ReadingType: entryoverlay.ReadingType(rr.ReadingType),
				Reading:     rr.Reading,
				Okurigana:   rr.Okurigana,
			})
		}
		patch.ReadingRules = rules
	}
	if input.Body.CustomReadings.Set && !input.Body.CustomReadings.Null {
		crs := make([]entryoverlay.CustomReading, 0, len(input.Body.CustomReadings.Value))
		for _, cr := range input.Body.CustomReadings.Value {
			crs = append(crs, entryoverlay.CustomReading{
				ReadingType: entryoverlay.ReadingType(cr.ReadingType),
				Reading:     cr.Reading,
				Okurigana:   cr.Okurigana,
				IsPrimary:   cr.IsPrimary,
				SortOrder:   cr.SortOrder,
			})
		}
		patch.CustomReadings = crs
	}
	updated, err := h.service.PatchItemOverlay(ctx, actor, input.CollectionID, input.EntryID, patch)
	if err != nil {
		return nil, h.mapError(ctx, "patchCollectionItemOverlay", err)
	}
	return &PatchCollectionItemOverlayOutput{
		Body: toContentOverlayDTO(updated),
	}, nil
}

func (h *Handler) listVocabSuggestions(ctx context.Context, input *ListVocabSuggestionsInput) (*ListVocabSuggestionsOutput, error) {
	res, err := h.service.ListVocabSuggestions(ctx, authz.PrincipalFromContext(ctx), input.CollectionID, input.KanjiID, VocabSuggestionsFilter{
		Scope:              VocabSuggestionScope(input.Scope),
		Reading:            input.Reading,
		IncludeUsuallyKana: input.IncludeUsuallyKana,
		Query:              input.Query,
		Locale:             input.Locale,
		Cursor:             input.Cursor,
		Limit:              input.Limit,
	})
	if err != nil {
		return nil, h.mapError(ctx, "listVocabSuggestions", err)
	}
	return &ListVocabSuggestionsOutput{
		Body: toVocabSuggestionsDTO(res),
	}, nil
}

func (h *Handler) getCollectionExternalKanji(ctx context.Context, input *GetExternalKanjiInput) (*GetExternalKanjiOutput, error) {
	report, err := h.service.GetExternalKanji(ctx, authz.PrincipalFromContext(ctx), input.CollectionID, input.Locale, input.IncludeSubcollections)
	if err != nil {
		return nil, h.mapError(ctx, "getCollectionExternalKanji", err)
	}
	return &GetExternalKanjiOutput{
		Body: toExternalKanjiReportDTO(report),
	}, nil
}

func (h *Handler) getCollectionItemEffective(ctx context.Context, input *GetCollectionItemEffectiveInput) (*GetCollectionItemEffectiveOutput, error) {
	res, err := h.service.GetItemEffective(ctx, authz.PrincipalFromContext(ctx), input.CollectionID, input.EntryID, input.Locale)
	if err != nil {
		return nil, h.mapError(ctx, "getCollectionItemEffective", err)
	}
	return &GetCollectionItemEffectiveOutput{
		Body: toEffectiveCollectionItemDTO(res),
	}, nil
}

func (h *Handler) removeCollectionItem(ctx context.Context, input *RemoveCollectionItemInput) (*struct{}, error) {
	actor := authz.PrincipalFromContext(ctx)
	if err := h.authorizeAndRateLimitWrite(ctx, "removeCollectionItem", actor); err != nil {
		return nil, err
	}
	if err := h.service.RemoveItem(ctx, actor, input.CollectionID, input.EntryID); err != nil {
		return nil, h.mapError(ctx, "removeCollectionItem", err)
	}
	return &struct{}{}, nil
}

func (h *Handler) reorderCollectionItems(ctx context.Context, input *ReorderCollectionItemsInput) (*ReorderOutput, error) {
	actor := authz.PrincipalFromContext(ctx)
	if err := h.authorizeAndRateLimitWrite(ctx, "reorderCollectionItems", actor); err != nil {
		return nil, err
	}
	total, err := h.service.ReorderItems(ctx, actor, input.CollectionID, input.Body.EntryIDs)
	if err != nil {
		return nil, h.mapError(ctx, "reorderCollectionItems", err)
	}
	return &ReorderOutput{
		Body: ReorderResultDTO{Total: total},
	}, nil
}

func (h *Handler) cloneCollection(ctx context.Context, input *CloneCollectionInput) (*CloneCollectionOutput, error) {
	actor := authz.PrincipalFromContext(ctx)
	if err := h.authorizeAndRateLimitWrite(ctx, "cloneCollection", actor); err != nil {
		return nil, err
	}
	includeNotes := true
	if input.Body.IncludeNotes != nil {
		includeNotes = *input.Body.IncludeNotes
	}
	descDoc, descIssues := parseOptionalRichDoc("description", input.Body.Description, richtext.LimitsDescription)
	if len(descIssues) > 0 {
		return nil, h.mapError(ctx, "cloneCollection", &ValidationError{Issues: descIssues})
	}
	cloned, err := h.service.Clone(ctx, actor, input.CollectionID, CloneInput{
		Title:          input.Body.Title,
		HasDescription: input.Body.Description.Set,
		Description:    descDoc,
		IncludeNotes:   includeNotes,
	})
	if err != nil {
		return nil, h.mapError(ctx, "cloneCollection", err)
	}
	return &CloneCollectionOutput{
		Location: fmt.Sprintf("/api/v1/collections/%s", cloned.ID),
		Body:     toCollectionDetailDTO(cloned),
	}, nil
}

func (h *Handler) exportCollection(ctx context.Context, input *ExportCollectionInput) (*ExportCollectionOutput, error) {
	exported, err := h.service.Export(ctx, authz.PrincipalFromContext(ctx), input.CollectionID, input.IncludeNotes)
	if err != nil {
		return nil, h.mapError(ctx, "exportCollection", err)
	}
	return &ExportCollectionOutput{
		ContentDisposition: buildExportContentDisposition(exported.Deck.Title),
		Body:               toDeckExportDTO(exported),
	}, nil
}

func (h *Handler) importCollection(ctx context.Context, input *ImportCollectionInput) (*ImportCollectionOutput, error) {
	// Authentication and per-user write rate limiting run pre-body in
	// writePreBodyAuthAndRateLimit so unauthorized/throttled callers fail
	// before Huma reads up to MaxImportBodyBytes (5 MiB).
	actor := authz.PrincipalFromContext(ctx)
	domainInput, err := toDomainImportInput(input.Body)
	if err != nil {
		return nil, h.mapError(ctx, "importCollection", err)
	}
	res, err := h.service.Import(ctx, actor, domainInput)
	if err != nil {
		return nil, h.mapError(ctx, "importCollection", err)
	}
	return &ImportCollectionOutput{
		Location: fmt.Sprintf("/api/v1/collections/%s", res.Collection.ID),
		Body:     toDeckImportResultDTO(res),
	}, nil
}

func (h *Handler) subscribeCollection(ctx context.Context, input *CollectionPathInput) (*SubscribeCollectionOutput, error) {
	actor := authz.PrincipalFromContext(ctx)
	if err := h.authorizeAndRateLimitWrite(ctx, "subscribeCollection", actor); err != nil {
		return nil, err
	}
	sub, err := h.service.Subscribe(ctx, actor, input.CollectionID)
	if err != nil {
		return nil, h.mapError(ctx, "subscribeCollection", err)
	}
	return &SubscribeCollectionOutput{
		Body: CollectionSubscriptionDTO{
			CollectionID: sub.CollectionID,
			SubscribedAt: sub.SubscribedAt.UTC(),
		},
	}, nil
}

func (h *Handler) unsubscribeCollection(ctx context.Context, input *CollectionPathInput) (*struct{}, error) {
	actor := authz.PrincipalFromContext(ctx)
	if err := h.authorizeAndRateLimitWrite(ctx, "unsubscribeCollection", actor); err != nil {
		return nil, err
	}
	if err := h.service.Unsubscribe(ctx, actor, input.CollectionID); err != nil {
		return nil, h.mapError(ctx, "unsubscribeCollection", err)
	}
	return &struct{}{}, nil
}

func (h *Handler) listCollectionMembers(ctx context.Context, input *CollectionPathInput) (*ListCollectionMembersOutput, error) {
	members, err := h.service.ListMembers(ctx, authz.PrincipalFromContext(ctx), input.CollectionID)
	if err != nil {
		return nil, h.mapError(ctx, "listCollectionMembers", err)
	}
	items := make([]CollectionMemberDTO, 0, len(members))
	for _, m := range members {
		items = append(items, toCollectionMemberDTO(m))
	}
	return &ListCollectionMembersOutput{
		Body: CollectionMemberListDTO{
			Items: items,
			Total: len(items),
		},
	}, nil
}

func (h *Handler) addCollectionMember(ctx context.Context, input *AddCollectionMemberInput) (*AddCollectionMemberOutput, error) {
	actor := authz.PrincipalFromContext(ctx)
	if err := authz.RequireAuthenticated(actor); err != nil {
		return nil, h.mapError(ctx, "addCollectionMember", err)
	}

	clientIP := h.clientIP(ctx)
	var rateLimited bool
	var retryAfter time.Duration
	added, err := h.service.AddMember(ctx, actor, input.CollectionID, AddMemberInput{
		Username: input.Body.Username,
		Role:     input.Body.Role,
		ShareRateLimitFn: func() error {
			if d, ok := h.checkShareAndWriteLimit(clientIP, actor.PublicID); !ok {
				rateLimited = true
				retryAfter = d
				return errHandlerRateLimited
			}
			return nil
		},
	})
	if rateLimited {
		return nil, h.rateLimitedError(ctx, "addCollectionMember", retryAfter)
	}
	if err != nil {
		return nil, h.mapError(ctx, "addCollectionMember", err)
	}
	return &AddCollectionMemberOutput{
		Location: fmt.Sprintf("/api/v1/collections/%s/members/%s", input.CollectionID, added.UserID),
		Body:     toCollectionMemberDTO(added),
	}, nil
}

func (h *Handler) patchCollectionMember(ctx context.Context, input *PatchCollectionMemberInput) (*PatchCollectionMemberOutput, error) {
	actor := authz.PrincipalFromContext(ctx)
	if err := h.authorizeAndRateLimitWrite(ctx, "patchCollectionMember", actor); err != nil {
		return nil, err
	}
	updated, err := h.service.PatchMemberRole(ctx, actor, input.CollectionID, input.UserID, input.Body.Role)
	if err != nil {
		return nil, h.mapError(ctx, "patchCollectionMember", err)
	}
	return &PatchCollectionMemberOutput{
		Body: toCollectionMemberDTO(updated),
	}, nil
}

func (h *Handler) removeCollectionMember(ctx context.Context, input *RemoveCollectionMemberInput) (*struct{}, error) {
	actor := authz.PrincipalFromContext(ctx)
	if err := h.authorizeAndRateLimitWrite(ctx, "removeCollectionMember", actor); err != nil {
		return nil, err
	}
	if err := h.service.RemoveMember(ctx, actor, input.CollectionID, input.UserID); err != nil {
		return nil, h.mapError(ctx, "removeCollectionMember", err)
	}
	return &struct{}{}, nil
}

func (h *Handler) clientIP(ctx context.Context) string {
	if h.limiter == nil {
		return ""
	}
	return h.limiter.ClientIP(server.RemoteAddrFromContext(ctx), server.ForwardedForFromContext(ctx))
}

func (h *Handler) authorizeAndRateLimitWrite(ctx context.Context, op string, actor authz.Principal) error {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return h.mapError(ctx, op, err)
	}
	if h.limiter != nil {
		if retryAfter, ok := h.limiter.CheckUserWrite(actor.PublicID); !ok {
			return h.rateLimitedError(ctx, op, retryAfter)
		}
	}
	return nil
}

func (h *Handler) writePreBodyAuthAndRateLimit(api huma.API, op string) func(ctx huma.Context, next func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		reqCtx := ctx.Context()
		actor := authz.PrincipalFromContext(reqCtx)
		if err := h.authorizeAndRateLimitWrite(reqCtx, op, actor); err != nil {
			if headersErr, ok := errors.AsType[huma.HeadersError](err); ok {
				for k, vals := range headersErr.GetHeaders() {
					for _, v := range vals {
						ctx.AppendHeader(k, v)
					}
				}
			}
			status := http.StatusInternalServerError
			if statusErr, ok := errors.AsType[huma.StatusError](err); ok {
				status = statusErr.GetStatus()
			}
			_ = huma.WriteErr(api, ctx, status, "", err)
			return
		}
		next(ctx)
	}
}

func (h *Handler) checkShareAndWriteLimit(clientIP, userPublicID string) (time.Duration, bool) {
	if h.limiter == nil {
		return 0, true
	}
	if retryAfter, ok := h.limiter.CheckUserWrite(userPublicID); !ok {
		return retryAfter, false
	}
	return h.limiter.CheckCollectionShare(clientIP, userPublicID)
}

func (h *Handler) rateLimitedError(ctx context.Context, op string, retryAfter time.Duration) error {
	retrySec := max(1, int(math.Ceil(retryAfter.Seconds())))
	h.logger.WarnContext(ctx, "collections request rate limited",
		slog.String("operation", op),
		slog.Int("retry_after_seconds", retrySec),
	)
	apiErr := apierr.New(
		http.StatusTooManyRequests,
		"rate_limited",
		"Too many requests. Please try again later.",
	).WithRequestID(server.RequestIDFromContext(ctx))
	return huma.ErrorWithHeaders(apiErr, http.Header{
		"Retry-After": {strconv.Itoa(retrySec)},
	})
}

func (h *Handler) mapError(ctx context.Context, op string, err error) error {
	reqID := server.RequestIDFromContext(ctx)

	if valErr, ok := errors.AsType[*ValidationError](err); ok {
		issues := make([]apierr.ValidationIssue, 0, len(valErr.Issues))
		for _, iss := range valErr.Issues {
			issues = append(issues, apierr.ValidationIssue(iss))
		}
		return h.logRejection(ctx, op, apierr.Validation(issues...).WithRequestID(reqID))
	}

	var apiErr *apierr.APIError
	switch {
	case errors.Is(err, authz.ErrUnauthenticated):
		apiErr = apierr.New(http.StatusUnauthorized, "auth.unauthorized", "Authentication required.")
	case errors.Is(err, authz.ErrPasswordChangeRequired):
		apiErr = apierr.New(http.StatusForbidden, "auth.password_change_required", "Password change required before accessing this resource.")
	case errors.Is(err, authz.ErrForbidden):
		apiErr = apierr.New(http.StatusForbidden, "auth.forbidden", "Insufficient permissions.")
	case errors.Is(err, authz.ErrNotFound):
		apiErr = apierr.New(http.StatusNotFound, "collection.not_found", "Collection not found.")
	case errors.Is(err, authz.ErrNotRootCollection):
		apiErr = apierr.New(http.StatusUnprocessableEntity, "collection.root_only_operation", "This operation is only valid on root collections.")
	case errors.Is(err, ErrInvalidID):
		apiErr = apierr.New(http.StatusBadRequest, "collection.invalid_id", "Invalid identifier.")
	case errors.Is(err, ErrInvalidCursor):
		apiErr = apierr.New(http.StatusBadRequest, "pagination.invalid_cursor", "Invalid pagination cursor.")
	case errors.Is(err, ErrItemNotFound):
		apiErr = apierr.New(http.StatusNotFound, "collection.item.not_found", "Collection item not found.")
	case errors.Is(err, ErrKanjiNotFound):
		apiErr = apierr.New(http.StatusNotFound, "kanji.not_found", "Kanji not found.")
	case errors.Is(err, ErrItemAlreadyPresent):
		apiErr = apierr.New(http.StatusConflict, "collection.item.already_present", "Item is already present in the target collection.")
	case errors.Is(err, ErrMemberNotFound):
		apiErr = apierr.New(http.StatusNotFound, "collection.member.not_found", "Collection member not found.")
	case errors.Is(err, ErrSubscriptionNotFound):
		apiErr = apierr.New(http.StatusNotFound, "collection.subscription.not_found", "Subscription not found.")
	case errors.Is(err, ErrCannotSubscribeOwn):
		apiErr = apierr.New(http.StatusConflict, "collection.cannot_subscribe_own", "Owners cannot subscribe to their own collection.")
	case errors.Is(err, ErrMemberAlreadyExists):
		apiErr = apierr.New(http.StatusConflict, "collection.member.already_exists", "User is already a member of this collection.")
	case errors.Is(err, ErrCollectionLimitReached):
		apiErr = apierr.New(http.StatusUnprocessableEntity, "collection.limit_reached", "Maximum number of owned collections reached.")
	case errors.Is(err, ErrChildrenLimitReached):
		apiErr = apierr.New(http.StatusUnprocessableEntity, "collection.children.limit_reached", "Maximum number of child collections reached.")
	case errors.Is(err, ErrMaxDepthExceeded):
		apiErr = apierr.New(http.StatusUnprocessableEntity, "collection.tree.max_depth_exceeded", "Maximum collection tree depth exceeded.")
	case errors.Is(err, ErrCycleDetected):
		apiErr = apierr.New(http.StatusUnprocessableEntity, "collection.tree.cycle_detected", "Cannot attach a collection under itself or its descendant.")
	case errors.Is(err, ErrMoveRequiresSameOwner):
		apiErr = apierr.New(http.StatusUnprocessableEntity, "collection.tree.different_owner", "Moving a collection requires the same owner.")
	case errors.Is(err, ErrItemsLimitReached):
		apiErr = apierr.New(http.StatusUnprocessableEntity, "collection.items.limit_reached", "Maximum number of items in collection reached.")
	case errors.Is(err, ErrExpansionLimitExceeded):
		apiErr = apierr.New(http.StatusUnprocessableEntity, "collection.items.expansion_limit_exceeded", "Component expansion exceeded the per-request limit.")
	case errors.Is(err, ErrMembersLimitReached):
		apiErr = apierr.New(http.StatusUnprocessableEntity, "collection.members.limit_reached", "Maximum number of members reached.")
	case errors.Is(err, ErrImportLimitExceeded):
		apiErr = apierr.New(http.StatusUnprocessableEntity, "collection.import.limit_exceeded", "Imported deck exceeds maximum collection or item limits.")
	case errors.Is(err, ErrPositionChildOnly):
		apiErr = apierr.Validation(apierr.ValidationIssue{
			Field: "position",
			Code:  "collection.position.child_only",
		})
	case errors.Is(err, ErrChildrenReorderMismatch):
		apiErr = apierr.Validation(apierr.ValidationIssue{
			Field: "childIds",
			Code:  "collection.children.reorder_mismatch",
		})
	case errors.Is(err, ErrReorderMismatch):
		apiErr = apierr.Validation(apierr.ValidationIssue{
			Field: "entryIds",
			Code:  "collection.reorder.mismatch",
		})
	case errors.Is(err, ErrInvalidGroupOrder):
		apiErr = apierr.Validation(apierr.ValidationIssue{
			Field: "entryIds",
			Code:  "collection.reorder.invalid_group_order",
		})
	case errors.Is(err, ErrItemPositionInvalid):
		apiErr = apierr.Validation(apierr.ValidationIssue{
			Field: "position",
			Code:  "collection.item.position_invalid",
		})
	case errors.Is(err, ErrCannotAddOwnerAsMember):
		apiErr = apierr.Validation(apierr.ValidationIssue{
			Field: "username",
			Code:  "collection.member.cannot_add_owner",
		})
	case errors.Is(err, ErrMemberUserUnavailable):
		apiErr = apierr.Validation(apierr.ValidationIssue{
			Field: "username",
			Code:  "collection.member.user_unavailable",
		})
	default:
		return h.internalError(ctx, op, err)
	}

	return h.logRejection(ctx, op, apiErr.WithRequestID(reqID))
}

func (h *Handler) logRejection(ctx context.Context, op string, apiErr *apierr.APIError) *apierr.APIError {
	attrs := []slog.Attr{
		slog.String("operation", op),
		slog.String("code", apiErr.Code),
		slog.Int("status", apiErr.GetStatus()),
	}
	if len(apiErr.Issues) > 0 {
		attrs = append(attrs, slog.Int("issue_count", len(apiErr.Issues)))
	}
	h.logger.LogAttrs(ctx, slog.LevelDebug, "collections request rejected", attrs...)
	return apiErr
}

func (h *Handler) internalError(ctx context.Context, op string, err error) error {
	reqID := server.RequestIDFromContext(ctx)
	if errors.Is(err, context.Canceled) {
		h.logger.DebugContext(ctx, "collections request canceled",
			slog.String("operation", op),
		)
	} else {
		h.logger.ErrorContext(ctx, "collections handler failed",
			slog.String("operation", op),
			slog.Any("error", err),
		)
	}
	return apierr.New(
		http.StatusInternalServerError,
		"internal_error",
		http.StatusText(http.StatusInternalServerError),
	).WithRequestID(reqID)
}
