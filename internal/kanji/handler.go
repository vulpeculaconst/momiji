package kanji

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

// Handler exposes HTTP JSON endpoints for the kanji vertical slice.
type Handler struct {
	service *Service
	logger  *slog.Logger
}

// NewHandler constructs a kanji Handler with the given domain service and logger.
func NewHandler(service *Service, logger *slog.Logger) *Handler {
	return &Handler{
		service: service,
		logger:  server.EnsureContextLogger(logger),
	}
}

// Register mounts the /api/v1/kanji operations onto api.
func (h *Handler) Register(api huma.API) {
	grp := huma.NewGroup(api, "/api/v1/kanji")

	sec := []map[string][]string{{"sessionCookie": {}}, {"bearerAuth": {}}}

	huma.Register(grp, huma.Operation{
		OperationID:   "listKanji",
		Method:        http.MethodGet,
		Path:          "",
		Summary:       "List kanji",
		Description:   "Returns a filtered, sorted, cursor-paginated list of kanji.",
		Tags:          []string{"kanji"},
		DefaultStatus: http.StatusOK,
		Errors: []int{
			http.StatusBadRequest,
			http.StatusUnauthorized,
			http.StatusForbidden,
			http.StatusUnprocessableEntity,
			http.StatusInternalServerError,
		},
	}, h.listKanji)

	huma.Register(grp, huma.Operation{
		OperationID:   "createKanji",
		Method:        http.MethodPost,
		Path:          "",
		Summary:       "Create kanji",
		Description:   "Validates and stores a new kanji with readings, components, localized meanings/mnemonics, and tags.",
		Tags:          []string{"kanji"},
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
	}, h.createKanji)

	huma.Register(grp, huma.Operation{
		OperationID:   "getKanji",
		Method:        http.MethodGet,
		Path:          "/{kanjiId}",
		Summary:       "Get kanji detail",
		Description:   "Returns full detail for a kanji including resolved components, Kangxi radical, derived radicals, and all translations.",
		Tags:          []string{"kanji"},
		DefaultStatus: http.StatusOK,
		Errors: []int{
			http.StatusBadRequest,
			http.StatusUnauthorized,
			http.StatusForbidden,
			http.StatusNotFound,
			http.StatusUnprocessableEntity,
			http.StatusInternalServerError,
		},
	}, h.getKanji)

	huma.Register(grp, huma.Operation{
		OperationID:   "patchKanji",
		Method:        http.MethodPatch,
		Path:          "/{kanjiId}",
		Summary:       "Update kanji",
		Description:   "Partially updates a kanji's scalar fields and/or atomically replaces provided nested collections.",
		Tags:          []string{"kanji"},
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
	}, h.patchKanji)

	huma.Register(grp, huma.Operation{
		OperationID:   "deleteKanji",
		Method:        http.MethodDelete,
		Path:          "/{kanjiId}",
		Summary:       "Delete kanji",
		Description:   "Deletes a kanji by its public identifier if it is not referenced by another lexicon entry.",
		Tags:          []string{"kanji"},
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
	}, h.deleteKanji)
}

func (h *Handler) listKanji(ctx context.Context, input *ListKanjiInput) (*ListKanjiOutput, error) {
	res, err := h.service.List(ctx, authz.PrincipalFromContext(ctx), toListFilter(input))
	if err != nil {
		return nil, h.mapError(ctx, "listKanji", err)
	}
	return &ListKanjiOutput{
		Body: toKanjiListDTO(res),
	}, nil
}

func (h *Handler) createKanji(ctx context.Context, input *CreateKanjiInput) (*CreateKanjiOutput, error) {
	actor := authz.PrincipalFromContext(ctx)
	if err := authz.CanWriteCanonicalLexicon(actor); err != nil {
		return nil, h.mapError(ctx, "createKanji", err)
	}
	createIn, issues := toCreateInput(input.Body)
	if len(issues) > 0 {
		return nil, h.mapError(ctx, "createKanji", &ValidationError{Issues: issues})
	}
	created, err := h.service.Create(ctx, actor, createIn)
	if err != nil {
		return nil, h.mapError(ctx, "createKanji", err)
	}
	h.logger.InfoContext(ctx, "kanji created",
		slog.String("kanji_id", created.ID),
	)
	return &CreateKanjiOutput{
		Location: fmt.Sprintf("/api/v1/kanji/%s", created.ID),
		Body:     toKanjiDetailDTO(created),
	}, nil
}

func (h *Handler) getKanji(ctx context.Context, input *GetKanjiInput) (*GetKanjiOutput, error) {
	k, err := h.service.Get(ctx, authz.PrincipalFromContext(ctx), input.KanjiID, input.Locale)
	if err != nil {
		return nil, h.mapError(ctx, "getKanji", err)
	}
	return &GetKanjiOutput{
		Body: toKanjiDetailDTO(k),
	}, nil
}

func (h *Handler) patchKanji(ctx context.Context, input *PatchKanjiInput) (*PatchKanjiOutput, error) {
	actor := authz.PrincipalFromContext(ctx)
	if err := authz.CanWriteCanonicalLexicon(actor); err != nil {
		return nil, h.mapError(ctx, "patchKanji", err)
	}
	patchIn, issues := toPatchInput(input.Body)
	if len(issues) > 0 {
		return nil, h.mapError(ctx, "patchKanji", &ValidationError{Issues: issues})
	}
	updated, err := h.service.Patch(ctx, actor, input.KanjiID, patchIn)
	if err != nil {
		return nil, h.mapError(ctx, "patchKanji", err)
	}
	h.logger.InfoContext(ctx, "kanji updated",
		slog.String("kanji_id", updated.ID),
	)
	return &PatchKanjiOutput{
		Body: toKanjiDetailDTO(updated),
	}, nil
}

func (h *Handler) deleteKanji(ctx context.Context, input *DeleteKanjiInput) (*DeleteKanjiOutput, error) {
	if err := h.service.Delete(ctx, authz.PrincipalFromContext(ctx), input.KanjiID); err != nil {
		return nil, h.mapError(ctx, "deleteKanji", err)
	}
	h.logger.InfoContext(ctx, "kanji deleted",
		slog.String("kanji_id", input.KanjiID),
	)
	return &DeleteKanjiOutput{}, nil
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
		case errors.Is(err, ErrInvalidID):
			apiErr = apierr.New(
				http.StatusBadRequest,
				"kanji.invalid_id",
				"Invalid kanji ID.",
			).WithRequestID(reqID)
		case errors.Is(err, ErrInvalidCursor):
			apiErr = apierr.New(
				http.StatusBadRequest,
				"pagination.invalid_cursor",
				"Invalid pagination cursor.",
			).WithRequestID(reqID)
		case errors.Is(err, ErrNotFound):
			apiErr = apierr.New(
				http.StatusNotFound,
				"kanji.not_found",
				"Kanji not found.",
			).WithRequestID(reqID)
		case errors.Is(err, ErrCharacterConflict):
			apiErr = apierr.New(
				http.StatusConflict,
				"kanji.character_conflict",
				"A kanji with this character already exists.",
			).WithRequestID(reqID)
		case errors.Is(err, ErrInUse):
			apiErr = apierr.New(
				http.StatusConflict,
				"kanji.in_use",
				"Kanji is referenced by another lexicon entry.",
			).WithRequestID(reqID)
		case errors.Is(err, ErrSelfComponent):
			apiErr = apierr.New(
				http.StatusConflict,
				"kanji.component_cycle",
				"Kanji cannot reference itself as a component.",
			).WithRequestID(reqID)
		case errors.Is(err, ErrComponentCycle):
			apiErr = apierr.New(
				http.StatusConflict,
				"kanji.component_cycle",
				"Component relationship would create a cycle.",
			).WithRequestID(reqID)
		case errors.Is(err, ErrKangxiRadicalNotFound):
			apiErr = apierr.Validation(apierr.ValidationIssue{
				Field: "kangxiRadicalId",
				Code:  "kanji.kangxi_radical_not_found",
			}).WithRequestID(reqID)
		case errors.Is(err, ErrComponentNotFound):
			apiErr = apierr.Validation(apierr.ValidationIssue{
				Field: "components",
				Code:  "kanji.component_not_found",
			}).WithRequestID(reqID)
		default:
			return h.internalError(ctx, op, err)
		}
	}

	if len(apiErr.Issues) > 0 {
		h.logger.DebugContext(ctx, "kanji request rejected",
			slog.String("operation", op),
			slog.String("code", apiErr.Code),
			slog.Int("status", apiErr.GetStatus()),
			slog.Int("issue_count", len(apiErr.Issues)),
		)
	} else {
		h.logger.DebugContext(ctx, "kanji request rejected",
			slog.String("operation", op),
			slog.String("code", apiErr.Code),
			slog.Int("status", apiErr.GetStatus()),
		)
	}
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
