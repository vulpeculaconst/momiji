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
	"github.com/vulpeculaconst/momiji/internal/server"
	"github.com/vulpeculaconst/momiji/pkg/apierr"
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
		Description:   "Creates a new root deck or course owned by the authenticated user.",
		Tags:          []string{"collections"},
		DefaultStatus: http.StatusCreated,
		Security:      sec,
		Errors:        writeErrors,
	}, h.createCollection)

	huma.Register(grp, huma.Operation{
		OperationID:   "getCollection",
		Method:        http.MethodGet,
		Path:          "/{collectionId}",
		Summary:       "Get collection detail",
		Description:   "Returns details for a deck, course, or child course unit.",
		Tags:          []string{"collections"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        readErrors,
	}, h.getCollection)

	huma.Register(grp, huma.Operation{
		OperationID:   "patchCollection",
		Method:        http.MethodPatch,
		Path:          "/{collectionId}",
		Summary:       "Update collection or unit",
		Description:   "Partially updates metadata, visibility (root only), or position (child unit only).",
		Tags:          []string{"collections"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        writeErrors,
	}, h.patchCollection)

	huma.Register(grp, huma.Operation{
		OperationID:   "deleteCollection",
		Method:        http.MethodDelete,
		Path:          "/{collectionId}",
		Summary:       "Delete collection or unit",
		Description:   "Deletes a root collection (cascading units/items/members/subscriptions) or a child unit.",
		Tags:          []string{"collections"},
		DefaultStatus: http.StatusNoContent,
		Security:      sec,
		Errors:        writeErrors,
	}, h.deleteCollection)

	huma.Register(grp, huma.Operation{
		OperationID:   "createCourseUnit",
		Method:        http.MethodPost,
		Path:          "/{courseId}/units",
		Summary:       "Create course unit",
		Description:   "Appends a new ordered unit deck inside a root course.",
		Tags:          []string{"collections"},
		DefaultStatus: http.StatusCreated,
		Security:      sec,
		Errors:        writeErrors,
	}, h.createCourseUnit)

	huma.Register(grp, huma.Operation{
		OperationID:   "reorderCourseUnits",
		Method:        http.MethodPut,
		Path:          "/{courseId}/units/order",
		Summary:       "Reorder course units",
		Description:   "Atomically reorders all units of a course to match the supplied permutation.",
		Tags:          []string{"collections"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        writeErrors,
	}, h.reorderCourseUnits)

	huma.Register(grp, huma.Operation{
		OperationID:   "listCollectionItems",
		Method:        http.MethodGet,
		Path:          "/{collectionId}/items",
		Summary:       "List collection items",
		Description:   "Returns a filtered, cursor-paginated page of items inside a deck or course unit.",
		Tags:          []string{"collections"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        readErrors,
	}, h.listCollectionItems)

	huma.Register(grp, huma.Operation{
		OperationID:   "addCollectionItems",
		Method:        http.MethodPost,
		Path:          "/{collectionId}/items",
		Summary:       "Add items to deck or unit",
		Description:   "Batch-adds entries with optional direct or recursive component pre-insertion and earlier-unit deduplication.",
		Tags:          []string{"collections"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        writeErrors,
	}, h.addCollectionItems)

	huma.Register(grp, huma.Operation{
		OperationID:   "patchCollectionItem",
		Method:        http.MethodPatch,
		Path:          "/{collectionId}/items/{entryId}",
		Summary:       "Update collection item",
		Description:   "Updates the shared note and/or position of an item in a deck or course unit.",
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
		Description:   "Removes an entry from a deck or course unit and compacts item positions.",
		Tags:          []string{"collections"},
		DefaultStatus: http.StatusNoContent,
		Security:      sec,
		Errors:        writeErrors,
	}, h.removeCollectionItem)

	huma.Register(grp, huma.Operation{
		OperationID:   "reorderCollectionItems",
		Method:        http.MethodPut,
		Path:          "/{collectionId}/items/order",
		Summary:       "Reorder collection items",
		Description:   "Atomically reorders all items in a deck or course unit to match the supplied permutation.",
		Tags:          []string{"collections"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        writeErrors,
	}, h.reorderCollectionItems)

	huma.Register(grp, huma.Operation{
		OperationID:   "cloneCollection",
		Method:        http.MethodPost,
		Path:          "/{collectionId}/clone",
		Summary:       "Clone collection or unit",
		Description:   "Deep-clones a deck, course, or single child unit into a new private root collection.",
		Tags:          []string{"collections"},
		DefaultStatus: http.StatusCreated,
		Security:      sec,
		Errors:        writeErrors,
	}, h.cloneCollection)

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
	var kindPtr *authz.CollectionKind
	if input.Kind != "" {
		k := authz.CollectionKind(input.Kind)
		kindPtr = &k
	}
	res, err := h.service.List(ctx, authz.PrincipalFromContext(ctx), ListFilter{
		Scope:           ListScope(input.Scope),
		Kind:            kindPtr,
		Query:           input.Query,
		ContainsEntryID: input.ContainsEntryID,
		EditableOnly:    input.EditableOnly,
		IncludeUnits:    input.IncludeUnits,
		Cursor:          input.Cursor,
		Limit:           input.Limit,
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
	created, err := h.service.Create(ctx, actor, CreateInput{
		Kind:        authz.CollectionKind(input.Body.Kind),
		Title:       input.Body.Title,
		Description: input.Body.Description,
		Visibility:  authz.CollectionVisibility(input.Body.Visibility),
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
	updated, err := h.service.Patch(ctx, actor, input.CollectionID, PatchInput{
		HasTitle:        input.Body.Title.Set,
		TitleNull:       input.Body.Title.Null,
		Title:           input.Body.Title.Value,
		HasDescription:  input.Body.Description.Set,
		DescriptionNull: input.Body.Description.Null,
		Description:     input.Body.Description.Value,
		HasVisibility:   input.Body.Visibility.Set,
		VisibilityNull:  input.Body.Visibility.Null,
		Visibility:      input.Body.Visibility.Value,
		HasPosition:     input.Body.Position.Set,
		PositionNull:    input.Body.Position.Null,
		Position:        input.Body.Position.Value,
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

func (h *Handler) createCourseUnit(ctx context.Context, input *CreateCourseUnitInput) (*CreateCourseUnitOutput, error) {
	actor := authz.PrincipalFromContext(ctx)
	if err := h.authorizeAndRateLimitWrite(ctx, "createCourseUnit", actor); err != nil {
		return nil, err
	}
	created, err := h.service.CreateUnit(ctx, actor, input.CourseID, CreateUnitInput{
		Title:       input.Body.Title,
		Description: input.Body.Description,
	})
	if err != nil {
		return nil, h.mapError(ctx, "createCourseUnit", err)
	}
	return &CreateCourseUnitOutput{
		Location: fmt.Sprintf("/api/v1/collections/%s", created.ID),
		Body:     toCollectionDetailDTO(created),
	}, nil
}

func (h *Handler) reorderCourseUnits(ctx context.Context, input *ReorderCourseUnitsInput) (*ReorderOutput, error) {
	actor := authz.PrincipalFromContext(ctx)
	if err := h.authorizeAndRateLimitWrite(ctx, "reorderCourseUnits", actor); err != nil {
		return nil, err
	}
	total, err := h.service.ReorderUnits(ctx, actor, input.CourseID, input.Body.UnitIDs)
	if err != nil {
		return nil, h.mapError(ctx, "reorderCourseUnits", err)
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
	skipEarlier := true
	if input.Body.SkipEarlierUnits != nil {
		skipEarlier = *input.Body.SkipEarlierUnits
	}
	entries := make([]AddItemEntryInput, 0, len(input.Body.Entries))
	for _, e := range input.Body.Entries {
		entries = append(entries, AddItemEntryInput(e))
	}
	res, err := h.service.AddItems(ctx, actor, input.CollectionID, AddItemsInput{
		Locale:            input.Locale,
		Entries:           entries,
		IncludeComponents: IncludeComponentsMode(input.Body.IncludeComponents),
		SkipEarlierUnits:  skipEarlier,
	})
	if err != nil {
		return nil, h.mapError(ctx, "addCollectionItems", err)
	}
	return &AddCollectionItemsOutput{
		Body: toAddCollectionItemsResultDTO(res),
	}, nil
}

func (h *Handler) patchCollectionItem(ctx context.Context, input *PatchCollectionItemInput) (*PatchCollectionItemOutput, error) {
	actor := authz.PrincipalFromContext(ctx)
	if err := h.authorizeAndRateLimitWrite(ctx, "patchCollectionItem", actor); err != nil {
		return nil, err
	}
	updated, err := h.service.PatchItem(ctx, actor, input.CollectionID, input.EntryID, PatchItemInput{
		Locale:       input.Locale,
		HasNote:      input.Body.Note.Set,
		NoteNull:     input.Body.Note.Null,
		Note:         input.Body.Note.Value,
		HasPosition:  input.Body.Position.Set,
		PositionNull: input.Body.Position.Null,
		Position:     input.Body.Position.Value,
	})
	if err != nil {
		return nil, h.mapError(ctx, "patchCollectionItem", err)
	}
	return &PatchCollectionItemOutput{
		Body: toCollectionItemDTO(updated),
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
	cloned, err := h.service.Clone(ctx, actor, input.CollectionID, CloneInput{
		Title:        input.Body.Title,
		Description:  input.Body.Description,
		IncludeNotes: includeNotes,
	})
	if err != nil {
		return nil, h.mapError(ctx, "cloneCollection", err)
	}
	return &CloneCollectionOutput{
		Location: fmt.Sprintf("/api/v1/collections/%s", cloned.ID),
		Body:     toCollectionDetailDTO(cloned),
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
	case errors.Is(err, ErrUnitsCourseOnly):
		apiErr = apierr.New(http.StatusUnprocessableEntity, "collection.units.course_only", "Units can only be managed on a root course.")
	case errors.Is(err, ErrUnitsLimitReached):
		apiErr = apierr.New(http.StatusUnprocessableEntity, "collection.units.limit_reached", "Maximum number of units per course reached.")
	case errors.Is(err, ErrItemsDeckOnly):
		apiErr = apierr.New(http.StatusUnprocessableEntity, "collection.items.deck_only", "Items can only belong to a deck or course unit.")
	case errors.Is(err, ErrItemsLimitReached):
		apiErr = apierr.New(http.StatusUnprocessableEntity, "collection.items.limit_reached", "Maximum number of items in collection reached.")
	case errors.Is(err, ErrCourseItemsLimitReached):
		apiErr = apierr.New(http.StatusUnprocessableEntity, "collection.course.items_limit_reached", "Maximum total number of items in course reached.")
	case errors.Is(err, ErrExpansionLimitExceeded):
		apiErr = apierr.New(http.StatusUnprocessableEntity, "collection.items.expansion_limit_exceeded", "Component expansion exceeded the per-request limit.")
	case errors.Is(err, ErrMembersLimitReached):
		apiErr = apierr.New(http.StatusUnprocessableEntity, "collection.members.limit_reached", "Maximum number of members reached.")
	case errors.Is(err, ErrPositionUnitOnly):
		apiErr = apierr.Validation(apierr.ValidationIssue{
			Field: "position",
			Code:  "collection.position.unit_only",
		})
	case errors.Is(err, ErrUnitsReorderMismatch):
		apiErr = apierr.Validation(apierr.ValidationIssue{
			Field: "unitIds",
			Code:  "collection.units.reorder_mismatch",
		})
	case errors.Is(err, ErrReorderMismatch):
		apiErr = apierr.Validation(apierr.ValidationIssue{
			Field: "entryIds",
			Code:  "collection.reorder.mismatch",
		})
	case errors.Is(err, ErrUnitPositionInvalid):
		apiErr = apierr.Validation(apierr.ValidationIssue{
			Field: "position",
			Code:  "collection.unit.position_invalid",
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
