package vocab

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

// Handler exposes HTTP JSON endpoints for the vocabulary vertical slice.
type Handler struct {
	service *Service
	logger  *slog.Logger
}

// NewHandler constructs a vocab Handler with the given domain service and logger.
func NewHandler(service *Service, logger *slog.Logger) *Handler {
	return &Handler{
		service: service,
		logger:  server.EnsureContextLogger(logger),
	}
}

// Register mounts the /api/v1/vocab operations onto api.
func (h *Handler) Register(api huma.API) {
	grp := huma.NewGroup(api, "/api/v1/vocab")
	sec := []map[string][]string{{"sessionCookie": {}}, {"bearerAuth": {}}}

	huma.Register(grp, huma.Operation{
		OperationID:   "listVocab",
		Method:        http.MethodGet,
		Path:          "",
		Summary:       "List vocabulary",
		Description:   "Returns a filtered, sorted, cursor-paginated list of vocabulary entries.",
		Tags:          []string{"vocab"},
		DefaultStatus: http.StatusOK,
		Errors: []int{
			http.StatusBadRequest,
			http.StatusUnauthorized,
			http.StatusForbidden,
			http.StatusUnprocessableEntity,
			http.StatusInternalServerError,
		},
	}, h.listVocab)

	huma.Register(grp, huma.Operation{
		OperationID:   "createVocab",
		Method:        http.MethodPost,
		Path:          "",
		Summary:       "Create vocabulary entry",
		Description:   "Validates and stores a new canonical vocabulary entry with forms, readings, senses, glosses, and auto-linked constituent kanji.",
		Tags:          []string{"vocab"},
		DefaultStatus: http.StatusCreated,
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
	}, h.createVocab)

	huma.Register(grp, huma.Operation{
		OperationID:   "getVocab",
		Method:        http.MethodGet,
		Path:          "/{vocabId}",
		Summary:       "Get vocabulary detail",
		Description:   "Returns the full monograph detail for a vocabulary entry including forms, readings, senses, constituent kanji, and translations.",
		Tags:          []string{"vocab"},
		DefaultStatus: http.StatusOK,
		Errors: []int{
			http.StatusBadRequest,
			http.StatusUnauthorized,
			http.StatusForbidden,
			http.StatusNotFound,
			http.StatusUnprocessableEntity,
			http.StatusInternalServerError,
		},
	}, h.getVocab)

	huma.Register(grp, huma.Operation{
		OperationID:   "patchVocab",
		Method:        http.MethodPatch,
		Path:          "/{vocabId}",
		Summary:       "Update vocabulary entry",
		Description:   "Partially updates scalar fields and/or atomically replaces provided nested collections.",
		Tags:          []string{"vocab"},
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
			http.StatusInternalServerError,
		},
	}, h.patchVocab)

	huma.Register(grp, huma.Operation{
		OperationID:   "deleteVocab",
		Method:        http.MethodDelete,
		Path:          "/{vocabId}",
		Summary:       "Delete vocabulary entry",
		Description:   "Deletes a vocabulary entry by its public identifier.",
		Tags:          []string{"vocab"},
		DefaultStatus: http.StatusNoContent,
		Security:      sec,
		Errors: []int{
			http.StatusBadRequest,
			http.StatusUnauthorized,
			http.StatusForbidden,
			http.StatusNotFound,
			http.StatusInternalServerError,
		},
	}, h.deleteVocab)
}

func (h *Handler) listVocab(ctx context.Context, input *ListVocabInput) (*ListVocabOutput, error) {
	res, err := h.service.List(ctx, authz.PrincipalFromContext(ctx), toListFilter(input))
	if err != nil {
		return nil, h.mapError(ctx, "listVocab", err)
	}
	return &ListVocabOutput{Body: toVocabListDTO(res)}, nil
}

func (h *Handler) createVocab(ctx context.Context, input *CreateVocabInput) (*CreateVocabOutput, error) {
	actor := authz.PrincipalFromContext(ctx)
	if err := authz.CanWriteCanonicalLexicon(actor); err != nil {
		return nil, h.mapError(ctx, "createVocab", err)
	}
	createIn, issues := toCreateInput(input.Body)
	if len(issues) > 0 {
		return nil, h.mapError(ctx, "createVocab", &ValidationError{Issues: issues})
	}
	created, err := h.service.Create(ctx, actor, createIn)
	if err != nil {
		return nil, h.mapError(ctx, "createVocab", err)
	}
	h.logger.InfoContext(ctx, "vocab created", slog.String("vocab_id", created.ID))
	return &CreateVocabOutput{
		Location: fmt.Sprintf("/api/v1/vocab/%s", created.ID),
		Body:     toVocabDetailDTO(created),
	}, nil
}

func (h *Handler) getVocab(ctx context.Context, input *GetVocabInput) (*GetVocabOutput, error) {
	v, err := h.service.Get(ctx, authz.PrincipalFromContext(ctx), input.VocabID, input.Locale)
	if err != nil {
		return nil, h.mapError(ctx, "getVocab", err)
	}
	return &GetVocabOutput{Body: toVocabDetailDTO(v)}, nil
}

func (h *Handler) patchVocab(ctx context.Context, input *PatchVocabInput) (*PatchVocabOutput, error) {
	actor := authz.PrincipalFromContext(ctx)
	if err := authz.CanWriteCanonicalLexicon(actor); err != nil {
		return nil, h.mapError(ctx, "patchVocab", err)
	}
	patch, issues := toPatchInput(input.Body)
	if len(issues) > 0 {
		return nil, h.mapError(ctx, "patchVocab", &ValidationError{Issues: issues})
	}
	updated, err := h.service.Patch(ctx, actor, input.VocabID, patch)
	if err != nil {
		return nil, h.mapError(ctx, "patchVocab", err)
	}
	h.logger.InfoContext(ctx, "vocab updated", slog.String("vocab_id", updated.ID))
	return &PatchVocabOutput{Body: toVocabDetailDTO(updated)}, nil
}

func (h *Handler) deleteVocab(ctx context.Context, input *DeleteVocabInput) (*DeleteVocabOutput, error) {
	if err := h.service.Delete(ctx, authz.PrincipalFromContext(ctx), input.VocabID); err != nil {
		return nil, h.mapError(ctx, "deleteVocab", err)
	}
	h.logger.InfoContext(ctx, "vocab deleted", slog.String("vocab_id", input.VocabID))
	return &DeleteVocabOutput{}, nil
}

func (h *Handler) mapError(ctx context.Context, op string, err error) error {
	reqID := server.RequestIDFromContext(ctx)

	var apiErr *apierr.APIError
	if valErr, ok := errors.AsType[*ValidationError](err); ok {
		issues := make([]apierr.ValidationIssue, 0, len(valErr.Issues))
		for _, iss := range valErr.Issues {
			issues = append(issues, apierr.ValidationIssue{
				Field: iss.Field, Code: iss.Code, Params: iss.Params,
			})
		}
		apiErr = apierr.Validation(issues...).WithRequestID(reqID)
	} else {
		switch {
		case errors.Is(err, authz.ErrUnauthenticated):
			apiErr = apierr.New(http.StatusUnauthorized, "auth.unauthorized", "Authentication required.").WithRequestID(reqID)
		case errors.Is(err, authz.ErrPasswordChangeRequired):
			apiErr = apierr.New(http.StatusForbidden, "auth.password_change_required", "Password change required.").WithRequestID(reqID)
		case errors.Is(err, authz.ErrForbidden):
			apiErr = apierr.New(http.StatusForbidden, "auth.forbidden", "Insufficient permissions.").WithRequestID(reqID)
		case errors.Is(err, ErrInvalidID):
			apiErr = apierr.New(http.StatusBadRequest, "vocab.invalid_id", "Invalid vocabulary ID.").WithRequestID(reqID)
		case errors.Is(err, ErrInvalidCursor):
			apiErr = apierr.New(http.StatusBadRequest, "pagination.invalid_cursor", "Invalid pagination cursor.").WithRequestID(reqID)
		case errors.Is(err, ErrNotFound):
			apiErr = apierr.New(http.StatusNotFound, "vocab.not_found", "Vocabulary entry not found.").WithRequestID(reqID)
		default:
			if errors.Is(err, context.Canceled) {
				h.logger.DebugContext(ctx, "request canceled", slog.String("operation", op))
			} else {
				h.logger.ErrorContext(ctx, op, slog.Any("error", err))
			}
			return apierr.New(http.StatusInternalServerError, "internal_error", http.StatusText(http.StatusInternalServerError)).WithRequestID(reqID)
		}
	}

	h.logger.DebugContext(ctx, "vocab request rejected",
		slog.String("operation", op),
		slog.String("code", apiErr.Code),
		slog.Int("status", apiErr.GetStatus()),
	)
	return apiErr
}
