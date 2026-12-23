package radicals

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/server"
	"github.com/vulpeculaconst/momiji/pkg/apierr"
)

// Handler exposes HTTP JSON endpoints for the radicals vertical slice.
type Handler struct {
	service *Service
	logger  *slog.Logger
}

// NewHandler constructs a radicals Handler with the given domain service and logger.
func NewHandler(service *Service, logger *slog.Logger) *Handler {
	return &Handler{
		service: service,
		logger:  server.EnsureContextLogger(logger),
	}
}

// Register mounts the /api/v1/radicals operations onto api.
func (h *Handler) Register(api huma.API) {
	grp := huma.NewGroup(api, "/api/v1/radicals")

	sec := []map[string][]string{{"sessionCookie": {}}, {"bearerAuth": {}}}

	huma.Register(grp, huma.Operation{
		OperationID:   "listRadicals",
		Method:        http.MethodGet,
		Path:          "",
		Summary:       "List radicals",
		Description:   "Returns a cursor-paginated list of radicals matching optional filters with locale fallback.",
		Tags:          []string{"radicals"},
		DefaultStatus: http.StatusOK,
		Errors: []int{
			http.StatusBadRequest,
			http.StatusUnauthorized,
			http.StatusForbidden,
			http.StatusUnprocessableEntity,
			http.StatusInternalServerError,
		},
	}, h.listRadicals)

	huma.Register(grp, huma.Operation{
		OperationID:   "createRadical",
		Method:        http.MethodPost,
		Path:          "",
		Summary:       "Create radical",
		Description:   "Validates and creates a new radical along with its positions, translations, tags, and optional origin kanji link.",
		Tags:          []string{"radicals"},
		DefaultStatus: http.StatusCreated,
		Security:      sec,
		Errors: []int{
			http.StatusBadRequest,
			http.StatusUnauthorized,
			http.StatusForbidden,
			http.StatusConflict,
			http.StatusRequestEntityTooLarge,
			http.StatusUnsupportedMediaType,
			http.StatusUnprocessableEntity,
			http.StatusInternalServerError,
		},
	}, h.createRadical)

	huma.Register(grp, huma.Operation{
		OperationID:   "getRadical",
		Method:        http.MethodGet,
		Path:          "/{radicalId}",
		Summary:       "Get radical",
		Description:   "Returns full detail for a single radical including translations, variants, origin kanji, tags, and usage count.",
		Tags:          []string{"radicals"},
		DefaultStatus: http.StatusOK,
		Errors: []int{
			http.StatusBadRequest,
			http.StatusUnauthorized,
			http.StatusForbidden,
			http.StatusNotFound,
			http.StatusUnprocessableEntity,
			http.StatusInternalServerError,
		},
	}, h.getRadical)

	huma.Register(grp, huma.Operation{
		OperationID:   "patchRadical",
		Method:        http.MethodPatch,
		Path:          "/{radicalId}",
		Summary:       "Update radical",
		Description:   "Partially updates a radical. Omitted fields remain unchanged; explicit null clears nullable scalar fields.",
		Tags:          []string{"radicals"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors: []int{
			http.StatusBadRequest,
			http.StatusUnauthorized,
			http.StatusForbidden,
			http.StatusNotFound,
			http.StatusConflict,
			http.StatusRequestEntityTooLarge,
			http.StatusUnsupportedMediaType,
			http.StatusUnprocessableEntity,
			http.StatusInternalServerError,
		},
	}, h.patchRadical)

	huma.Register(grp, huma.Operation{
		OperationID:   "deleteRadical",
		Method:        http.MethodDelete,
		Path:          "/{radicalId}",
		Summary:       "Delete radical",
		Description:   "Deletes a radical if no variants or kanji entries reference it.",
		Tags:          []string{"radicals"},
		DefaultStatus: http.StatusNoContent,
		Security:      sec,
		Errors: []int{
			http.StatusBadRequest,
			http.StatusUnauthorized,
			http.StatusForbidden,
			http.StatusNotFound,
			http.StatusConflict,
			http.StatusInternalServerError,
		},
	}, h.deleteRadical)
}

func (h *Handler) listRadicals(ctx context.Context, input *ListRadicalsInput) (*ListRadicalsOutput, error) {
	res, err := h.service.List(ctx, authz.PrincipalFromContext(ctx), toListFilter(input))
	if err != nil {
		return nil, h.mapError(ctx, "listRadicals", err)
	}
	return &ListRadicalsOutput{
		Body: toRadicalListDTO(res),
	}, nil
}

func (h *Handler) createRadical(ctx context.Context, input *CreateRadicalInput) (*CreateRadicalOutput, error) {
	actor := authz.PrincipalFromContext(ctx)
	if err := authz.CanWriteCanonicalLexicon(actor); err != nil {
		return nil, h.mapError(ctx, "createRadical", err)
	}
	createIn, issues := toCreateInput(input.Body)
	if len(issues) > 0 {
		return nil, h.mapError(ctx, "createRadical", &ValidationError{Issues: issues})
	}
	created, err := h.service.Create(ctx, actor, createIn)
	if err != nil {
		return nil, h.mapError(ctx, "createRadical", err)
	}
	h.logger.InfoContext(ctx, "radical created",
		slog.String("radical_id", created.ID),
		slog.String("slug", created.Slug),
	)
	return &CreateRadicalOutput{
		Location: fmt.Sprintf("/api/v1/radicals/%s", created.ID),
		Body:     toRadicalDetailDTO(created),
	}, nil
}

func (h *Handler) getRadical(ctx context.Context, input *GetRadicalInput) (*GetRadicalOutput, error) {
	rad, err := h.service.Get(ctx, authz.PrincipalFromContext(ctx), input.RadicalID, input.Locale)
	if err != nil {
		return nil, h.mapError(ctx, "getRadical", err)
	}
	return &GetRadicalOutput{
		Body: toRadicalDetailDTO(rad),
	}, nil
}

func (h *Handler) patchRadical(ctx context.Context, input *PatchRadicalInput) (*PatchRadicalOutput, error) {
	actor := authz.PrincipalFromContext(ctx)
	if err := authz.CanWriteCanonicalLexicon(actor); err != nil {
		return nil, h.mapError(ctx, "patchRadical", err)
	}
	patchIn, issues := toPatchInput(input.Body)
	if len(issues) > 0 {
		return nil, h.mapError(ctx, "patchRadical", &ValidationError{Issues: issues})
	}
	updated, err := h.service.Patch(ctx, actor, input.RadicalID, patchIn)
	if err != nil {
		return nil, h.mapError(ctx, "patchRadical", err)
	}
	h.logger.InfoContext(ctx, "radical updated",
		slog.String("radical_id", updated.ID),
	)
	return &PatchRadicalOutput{
		Body: toRadicalDetailDTO(updated),
	}, nil
}

func (h *Handler) deleteRadical(ctx context.Context, input *DeleteRadicalInput) (*DeleteRadicalOutput, error) {
	if err := h.service.Delete(ctx, authz.PrincipalFromContext(ctx), input.RadicalID); err != nil {
		return nil, h.mapError(ctx, "deleteRadical", err)
	}
	h.logger.InfoContext(ctx, "radical deleted",
		slog.String("radical_id", input.RadicalID),
	)
	return &DeleteRadicalOutput{}, nil
}

func (h *Handler) mapError(ctx context.Context, operation string, err error) error {
	reqID := server.RequestIDFromContext(ctx)

	if valErr, ok := errors.AsType[*ValidationError](err); ok {
		issues := make([]apierr.ValidationIssue, 0, len(valErr.Issues))
		for _, iss := range valErr.Issues {
			issues = append(issues, apierr.ValidationIssue{
				Field:  iss.Field,
				Code:   iss.Code,
				Params: iss.Params,
			})
		}
		return h.logRejection(ctx, operation, apierr.Validation(issues...).WithRequestID(reqID))
	}

	switch {
	case errors.Is(err, authz.ErrUnauthenticated):
		return h.logRejection(ctx, operation, apierr.New(
			http.StatusUnauthorized,
			"auth.unauthorized",
			"Authentication required.",
		).WithRequestID(reqID))
	case errors.Is(err, authz.ErrPasswordChangeRequired):
		return h.logRejection(ctx, operation, apierr.New(
			http.StatusForbidden,
			"auth.password_change_required",
			"Password change required.",
		).WithRequestID(reqID))
	case errors.Is(err, authz.ErrForbidden):
		return h.logRejection(ctx, operation, apierr.New(
			http.StatusForbidden,
			"auth.forbidden",
			"Insufficient permissions.",
		).WithRequestID(reqID))
	case errors.Is(err, ErrInvalidID):
		return h.logRejection(ctx, operation, apierr.New(
			http.StatusBadRequest,
			"radical.invalid_id",
			"Invalid radical ID.",
		).WithRequestID(reqID))
	case errors.Is(err, ErrInvalidCursor):
		return h.logRejection(ctx, operation, apierr.New(
			http.StatusBadRequest,
			"pagination.invalid_cursor",
			"Invalid pagination cursor.",
		).WithRequestID(reqID))
	case errors.Is(err, ErrNotFound):
		return h.logRejection(ctx, operation, apierr.New(
			http.StatusNotFound,
			"radical.not_found",
			"Radical not found.",
		).WithRequestID(reqID))
	case errors.Is(err, ErrSlugConflict):
		return h.logRejection(ctx, operation, apierr.New(
			http.StatusConflict,
			"radical.slug_conflict",
			"A radical with this slug already exists.",
		).WithRequestID(reqID))
	case errors.Is(err, ErrCharacterConflict):
		return h.logRejection(ctx, operation, apierr.New(
			http.StatusConflict,
			"radical.character_conflict",
			"A radical with this character already exists.",
		).WithRequestID(reqID))
	case errors.Is(err, ErrInUse):
		return h.logRejection(ctx, operation, apierr.New(
			http.StatusConflict,
			"radical.in_use",
			"Radical cannot be deleted while referenced by other lexicon entries.",
		).WithRequestID(reqID))
	case errors.Is(err, ErrCanonicalCycle):
		return h.logRejection(ctx, operation, apierr.New(
			http.StatusConflict,
			"radical.canonical_cycle",
			"Canonical radical reference would create a cycle.",
		).WithRequestID(reqID))
	case errors.Is(err, ErrCanonicalRadicalNotFound):
		return h.logRejection(ctx, operation, apierr.Validation(apierr.ValidationIssue{
			Field: "canonicalRadicalId",
			Code:  "radical.canonical_not_found",
		}).WithRequestID(reqID))
	case errors.Is(err, ErrOriginKanjiNotFound):
		return h.logRejection(ctx, operation, apierr.Validation(apierr.ValidationIssue{
			Field: "originKanjiId",
			Code:  "radical.origin_kanji_not_found",
		}).WithRequestID(reqID))
	default:
		return h.internalError(ctx, operation, err)
	}
}

func (h *Handler) logRejection(ctx context.Context, operation string, apiErr *apierr.APIError) *apierr.APIError {
	if len(apiErr.Issues) > 0 {
		h.logger.DebugContext(ctx, "radical request rejected",
			slog.String("operation", operation),
			slog.String("code", apiErr.Code),
			slog.Int("status", apiErr.GetStatus()),
			slog.Int("issue_count", len(apiErr.Issues)),
		)
		return apiErr
	}
	h.logger.DebugContext(ctx, "radical request rejected",
		slog.String("operation", operation),
		slog.String("code", apiErr.Code),
		slog.Int("status", apiErr.GetStatus()),
	)
	return apiErr
}

func (h *Handler) internalError(ctx context.Context, msg string, err error) error {
	reqID := server.RequestIDFromContext(ctx)
	if errors.Is(err, context.Canceled) {
		h.logger.DebugContext(ctx, "request canceled",
			slog.String("operation", msg),
		)
	} else {
		h.logger.ErrorContext(ctx, msg,
			slog.Any("error", err),
		)
	}
	return apierr.New(
		http.StatusInternalServerError,
		"internal_error",
		http.StatusText(http.StatusInternalServerError),
	).WithRequestID(reqID)
}
