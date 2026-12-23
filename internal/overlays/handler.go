package overlays

import (
	"context"
	"errors"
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

// WriteRateLimiter enforces per-user mutation rate limits.
// It returns (0, true) when allowed or (retryAfter, false) when throttled.
type WriteRateLimiter interface {
	CheckUserWrite(userPublicID string) (retryAfter time.Duration, allowed bool)
}

// Handler exposes HTTP JSON endpoints for the private per-user overlays vertical slice.
type Handler struct {
	service *Service
	limiter WriteRateLimiter
	logger  *slog.Logger
}

// NewHandler constructs an overlays Handler (nil-service and nil-limiter safe for OpenAPI export).
func NewHandler(service *Service, limiter WriteRateLimiter, logger *slog.Logger) *Handler {
	return &Handler{
		service: service,
		limiter: limiter,
		logger:  server.EnsureContextLogger(logger),
	}
}

// Register mounts /api/v1/me/overlays* and /api/v1/me/overlay-tags operations onto api.
func (h *Handler) Register(api huma.API) {
	sec := []map[string][]string{{"sessionCookie": {}}, {"bearerAuth": {}}}
	grp := huma.NewGroup(api, "/api/v1/me/overlays")

	huma.Register(grp, huma.Operation{
		OperationID:   "listMyOverlays",
		Method:        http.MethodGet,
		Path:          "",
		Summary:       "List personal lexicon overlays",
		Description:   "Returns a filtered, cursor-paginated list of the caller's private lexicon overlays paired with canonical entry previews.",
		Tags:          []string{"overlays"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors: []int{
			http.StatusBadRequest,
			http.StatusUnauthorized,
			http.StatusForbidden,
			http.StatusUnprocessableEntity,
			http.StatusInternalServerError,
		},
	}, h.listMyOverlays)

	huma.Register(grp, huma.Operation{
		OperationID:   "lookupMyOverlayBadges",
		Method:        http.MethodPost,
		Path:          "/lookup",
		Summary:       "Lookup overlay badges",
		Description:   "Returns lightweight overlay status badges for up to 100 canonical lexicon entry IDs that currently have an overlay for the caller.",
		Tags:          []string{"overlays"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors: []int{
			http.StatusBadRequest,
			http.StatusUnauthorized,
			http.StatusForbidden,
			http.StatusRequestEntityTooLarge,
			http.StatusUnsupportedMediaType,
			http.StatusUnprocessableEntity,
			http.StatusInternalServerError,
		},
	}, h.lookupMyOverlayBadges)

	huma.Register(grp, huma.Operation{
		OperationID:   "getMyOverlay",
		Method:        http.MethodGet,
		Path:          "/{entryId}",
		Summary:       "Get personal lexicon overlay",
		Description:   "Returns the caller's private overlay for the specified canonical lexicon entry, or an empty zero-state overlay if none has been saved yet.",
		Tags:          []string{"overlays"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors: []int{
			http.StatusBadRequest,
			http.StatusUnauthorized,
			http.StatusForbidden,
			http.StatusNotFound,
			http.StatusInternalServerError,
		},
	}, h.getMyOverlay)

	huma.Register(grp, huma.Operation{
		OperationID:   "putMyOverlay",
		Method:        http.MethodPut,
		Path:          "/{entryId}",
		Summary:       "Replace personal lexicon overlay",
		Description:   "Idempotently replaces the caller's private overlay for a canonical lexicon entry, auto-pruning the row if all fields become empty.",
		Tags:          []string{"overlays"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors: []int{
			http.StatusBadRequest,
			http.StatusUnauthorized,
			http.StatusForbidden,
			http.StatusNotFound,
			http.StatusRequestEntityTooLarge,
			http.StatusUnsupportedMediaType,
			http.StatusUnprocessableEntity,
			http.StatusTooManyRequests,
			http.StatusInternalServerError,
		},
	}, h.putMyOverlay)

	huma.Register(grp, huma.Operation{
		OperationID:   "patchMyOverlay",
		Method:        http.MethodPatch,
		Path:          "/{entryId}",
		Summary:       "Partially update personal lexicon overlay",
		Description:   "Partially updates the caller's private overlay for a canonical lexicon entry, auto-pruning the row if the resulting state is completely empty.",
		Tags:          []string{"overlays"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors: []int{
			http.StatusBadRequest,
			http.StatusUnauthorized,
			http.StatusForbidden,
			http.StatusNotFound,
			http.StatusRequestEntityTooLarge,
			http.StatusUnsupportedMediaType,
			http.StatusUnprocessableEntity,
			http.StatusTooManyRequests,
			http.StatusInternalServerError,
		},
	}, h.patchMyOverlay)

	huma.Register(grp, huma.Operation{
		OperationID:   "deleteMyOverlay",
		Method:        http.MethodDelete,
		Path:          "/{entryId}",
		Summary:       "Delete personal lexicon overlay",
		Description:   "Idempotently deletes the caller's private overlay for a canonical lexicon entry.",
		Tags:          []string{"overlays"},
		DefaultStatus: http.StatusNoContent,
		Security:      sec,
		Errors: []int{
			http.StatusBadRequest,
			http.StatusUnauthorized,
			http.StatusForbidden,
			http.StatusNotFound,
			http.StatusTooManyRequests,
			http.StatusInternalServerError,
		},
	}, h.deleteMyOverlay)

	meGrp := huma.NewGroup(api, "/api/v1/me")
	huma.Register(meGrp, huma.Operation{
		OperationID:   "listMyOverlayTags",
		Method:        http.MethodGet,
		Path:          "/overlay-tags",
		Summary:       "List personal overlay tags",
		Description:   "Returns the caller's distinct personal overlay tags and entry counts ordered by count descending.",
		Tags:          []string{"overlays"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors: []int{
			http.StatusUnauthorized,
			http.StatusForbidden,
			http.StatusInternalServerError,
		},
	}, h.listMyOverlayTags)
}

func (h *Handler) listMyOverlays(ctx context.Context, input *ListOverlaysInput) (*ListOverlaysOutput, error) {
	res, err := h.service.List(ctx, authz.PrincipalFromContext(ctx), toListFilter(input))
	if err != nil {
		return nil, h.mapError(ctx, "listMyOverlays", err)
	}
	return &ListOverlaysOutput{
		Body: toOverlayListDTO(res),
	}, nil
}

func (h *Handler) lookupMyOverlayBadges(ctx context.Context, input *LookupOverlayBadgesInput) (*LookupOverlayBadgesOutput, error) {
	badges, err := h.service.LookupBadges(ctx, authz.PrincipalFromContext(ctx), input.Body.EntryIDs)
	if err != nil {
		return nil, h.mapError(ctx, "lookupMyOverlayBadges", err)
	}
	return &LookupOverlayBadgesOutput{
		Body: toOverlayBadgeListDTO(badges),
	}, nil
}

func (h *Handler) getMyOverlay(ctx context.Context, input *GetOverlayInput) (*OverlayOutput, error) {
	overlay, err := h.service.Get(ctx, authz.PrincipalFromContext(ctx), input.EntryID)
	if err != nil {
		return nil, h.mapError(ctx, "getMyOverlay", err)
	}
	return &OverlayOutput{
		Body: toOverlayDTO(overlay),
	}, nil
}

func (h *Handler) putMyOverlay(ctx context.Context, input *PutOverlayInput) (*OverlayOutput, error) {
	actor := authz.PrincipalFromContext(ctx)
	if err := h.authorizeAndRateLimitWrite(ctx, "putMyOverlay", actor); err != nil {
		return nil, err
	}
	putIn, issues := toPutInput(input.Body)
	if len(issues) > 0 {
		apiErr := apierr.Validation(issues...).WithRequestID(server.RequestIDFromContext(ctx))
		h.logRejection(ctx, "putMyOverlay", apiErr)
		return nil, apiErr
	}
	updated, err := h.service.Put(ctx, actor, input.EntryID, putIn)
	if err != nil {
		return nil, h.mapError(ctx, "putMyOverlay", err)
	}
	h.logOverlayWrite(ctx, "putMyOverlay", updated)
	return &OverlayOutput{
		Body: toOverlayDTO(updated),
	}, nil
}

func (h *Handler) patchMyOverlay(ctx context.Context, input *PatchOverlayInput) (*OverlayOutput, error) {
	actor := authz.PrincipalFromContext(ctx)
	if err := h.authorizeAndRateLimitWrite(ctx, "patchMyOverlay", actor); err != nil {
		return nil, err
	}

	issues := validatePatchNonNullFields(input.Body)
	patchIn, rtIssues := toPatchInput(input.Body)
	issues = append(issues, rtIssues...)
	if len(issues) > 0 {
		apiErr := apierr.Validation(issues...).WithRequestID(server.RequestIDFromContext(ctx))
		h.logRejection(ctx, "patchMyOverlay", apiErr)
		return nil, apiErr
	}

	updated, err := h.service.Patch(ctx, actor, input.EntryID, patchIn)
	if err != nil {
		return nil, h.mapError(ctx, "patchMyOverlay", err)
	}
	h.logOverlayWrite(ctx, "patchMyOverlay", updated)
	return &OverlayOutput{
		Body: toOverlayDTO(updated),
	}, nil
}

func (h *Handler) deleteMyOverlay(ctx context.Context, input *DeleteOverlayInput) (*DeleteOverlayOutput, error) {
	actor := authz.PrincipalFromContext(ctx)
	if err := h.authorizeAndRateLimitWrite(ctx, "deleteMyOverlay", actor); err != nil {
		return nil, err
	}
	if err := h.service.Delete(ctx, actor, input.EntryID); err != nil {
		return nil, h.mapError(ctx, "deleteMyOverlay", err)
	}
	h.logger.InfoContext(ctx, "overlay deleted",
		slog.String("entry_id", input.EntryID),
	)
	return &DeleteOverlayOutput{}, nil
}

func (h *Handler) listMyOverlayTags(ctx context.Context, _ *struct{}) (*ListOverlayTagsOutput, error) {
	tags, err := h.service.ListTags(ctx, authz.PrincipalFromContext(ctx))
	if err != nil {
		return nil, h.mapError(ctx, "listMyOverlayTags", err)
	}
	return &ListOverlayTagsOutput{
		Body: toOverlayTagListDTO(tags),
	}, nil
}

func (h *Handler) authorizeAndRateLimitWrite(ctx context.Context, op string, actor authz.Principal) error {
	if err := authz.CanAccessOwnOverlays(actor); err != nil {
		return h.mapError(ctx, op, err)
	}
	if h.limiter != nil {
		if retryAfter, ok := h.limiter.CheckUserWrite(actor.PublicID); !ok {
			return h.rateLimitedError(ctx, op, retryAfter)
		}
	}
	return nil
}

func (h *Handler) rateLimitedError(ctx context.Context, op string, retryAfter time.Duration) error {
	retrySec := max(1, int(math.Ceil(retryAfter.Seconds())))
	h.logger.WarnContext(ctx, "overlay write rate limited",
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

func (h *Handler) logOverlayWrite(ctx context.Context, op string, updated Overlay) {
	h.logger.InfoContext(ctx, "overlay updated",
		slog.String("operation", op),
		slog.String("entry_id", updated.EntryID),
		slog.String("entry_kind", string(updated.EntryKind)),
		slog.Bool("exists", updated.Exists),
		slog.Bool("bookmarked", updated.Bookmarked),
		slog.Int("synonym_count", len(updated.Content.Synonyms)),
		slog.Int("tag_count", len(updated.Tags)),
		slog.Int("reading_rule_count", len(updated.Content.ReadingRules)),
		slog.Int("custom_reading_count", len(updated.Content.CustomReadings)),
		slog.Int("meaning_rule_count", len(updated.Content.MeaningRules)),
	)
}

func validatePatchNonNullFields(b PatchOverlayBody) []apierr.ValidationIssue {
	checks := []struct {
		field  string
		isNull bool
	}{
		{"readingSelectionMode", b.ReadingSelectionMode.Set && b.ReadingSelectionMode.Null},
		{"readingRules", b.ReadingRules.Set && b.ReadingRules.Null},
		{"customReadings", b.CustomReadings.Set && b.CustomReadings.Null},
		{"meaningSelectionMode", b.MeaningSelectionMode.Set && b.MeaningSelectionMode.Null},
		{"meaningRules", b.MeaningRules.Set && b.MeaningRules.Null},
		{"synonyms", b.Synonyms.Set && b.Synonyms.Null},
		{"bookmarked", b.Bookmarked.Set && b.Bookmarked.Null},
		{"tags", b.Tags.Set && b.Tags.Null},
	}
	var issues []apierr.ValidationIssue
	for _, c := range checks {
		if c.isNull {
			issues = append(issues, apierr.ValidationIssue{
				Field: c.field,
				Code:  "validation.invalid",
			})
		}
	}
	return issues
}

func (h *Handler) mapError(ctx context.Context, op string, err error) error {
	reqID := server.RequestIDFromContext(ctx)

	var apiErr *apierr.APIError
	if valErr, ok := errors.AsType[*ValidationError](err); ok {
		issues := make([]apierr.ValidationIssue, 0, len(valErr.Issues))
		for _, iss := range valErr.Issues {
			issues = append(issues, apierr.ValidationIssue{
				Field:  iss.Field,
				Code:   iss.Code,
				Params: iss.Params,
			})
		}
		apiErr = apierr.Validation(issues...).WithRequestID(reqID)
	} else {
		switch {
		case errors.Is(err, authz.ErrUnauthenticated):
			apiErr = apierr.New(
				http.StatusUnauthorized,
				"auth.unauthorized",
				"Authentication required.",
			).WithRequestID(reqID)
		case errors.Is(err, authz.ErrPasswordChangeRequired):
			apiErr = apierr.New(
				http.StatusForbidden,
				"auth.password_change_required",
				"Password change required.",
			).WithRequestID(reqID)
		case errors.Is(err, authz.ErrForbidden):
			apiErr = apierr.New(
				http.StatusForbidden,
				"auth.forbidden",
				"Insufficient permissions.",
			).WithRequestID(reqID)
		case errors.Is(err, ErrInvalidEntryID):
			apiErr = apierr.New(
				http.StatusBadRequest,
				"overlay.invalid_entry_id",
				"Invalid lexicon entry ID.",
			).WithRequestID(reqID)
		case errors.Is(err, ErrInvalidCursor):
			apiErr = apierr.New(
				http.StatusBadRequest,
				"pagination.invalid_cursor",
				"Invalid pagination cursor.",
			).WithRequestID(reqID)
		case errors.Is(err, ErrEntryNotFound):
			apiErr = apierr.New(
				http.StatusNotFound,
				"lexicon.entry.not_found",
				"Lexicon entry not found.",
			).WithRequestID(reqID)
		default:
			return h.internalError(ctx, op, err)
		}
	}

	h.logRejection(ctx, op, apiErr)
	return apiErr
}

func (h *Handler) logRejection(ctx context.Context, op string, apiErr *apierr.APIError) {
	attrs := []slog.Attr{
		slog.String("operation", op),
		slog.String("code", apiErr.Code),
		slog.Int("status", apiErr.GetStatus()),
	}
	if len(apiErr.Issues) > 0 {
		attrs = append(attrs, slog.Int("issue_count", len(apiErr.Issues)))
	}
	h.logger.LogAttrs(ctx, slog.LevelDebug, "overlay request rejected", attrs...)
}

func (h *Handler) internalError(ctx context.Context, op string, err error) error {
	reqID := server.RequestIDFromContext(ctx)
	if errors.Is(err, context.Canceled) {
		h.logger.DebugContext(ctx, "overlay request canceled",
			slog.String("operation", op),
		)
	} else {
		h.logger.ErrorContext(ctx, "overlay handler failed",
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
