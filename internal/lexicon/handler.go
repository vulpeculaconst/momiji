package lexicon

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/server"
	"github.com/vulpeculaconst/momiji/pkg/apierr"
)

// Handler exposes unified lexicon HTTP JSON endpoints.
type Handler struct {
	service *Service
	logger  *slog.Logger
}

// NewHandler constructs a lexicon Handler with the given domain service and logger.
func NewHandler(service *Service, logger *slog.Logger) *Handler {
	return &Handler{
		service: service,
		logger:  server.EnsureContextLogger(logger),
	}
}

// Register mounts the /api/v1/lexicon/entries operation onto api.
func (h *Handler) Register(api huma.API) {
	grp := huma.NewGroup(api, "/api/v1/lexicon")

	huma.Register(grp, huma.Operation{
		OperationID:   "listLexiconEntries",
		Method:        http.MethodGet,
		Path:          "/entries",
		Summary:       "List unified lexicon entries",
		Description:   "Returns a unified, filtered, sorted, cursor-paginated list of kanji, radicals, and vocabulary.",
		Tags:          []string{"lexicon"},
		DefaultStatus: http.StatusOK,
		Errors: []int{
			http.StatusBadRequest,
			http.StatusUnauthorized,
			http.StatusForbidden,
			http.StatusUnprocessableEntity,
			http.StatusInternalServerError,
		},
	}, h.listEntries)
}

func (h *Handler) listEntries(ctx context.Context, input *ListLexiconEntriesInput) (*ListLexiconEntriesOutput, error) {
	res, err := h.service.List(ctx, authz.PrincipalFromContext(ctx), toListFilter(input))
	if err != nil {
		return nil, h.mapError(ctx, "listLexiconEntries", err)
	}
	return &ListLexiconEntriesOutput{
		Body: toLexiconEntryListDTO(res),
	}, nil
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
		case errors.Is(err, ErrInvalidCursor):
			apiErr = apierr.New(
				http.StatusBadRequest,
				"pagination.invalid_cursor",
				"Invalid pagination cursor.",
			).WithRequestID(reqID)
		default:
			return h.internalError(ctx, op, err)
		}
	}

	if len(apiErr.Issues) > 0 {
		h.logger.DebugContext(ctx, "lexicon request rejected",
			slog.String("operation", op),
			slog.String("code", apiErr.Code),
			slog.Int("status", apiErr.GetStatus()),
			slog.Int("issue_count", len(apiErr.Issues)),
		)
	} else {
		h.logger.DebugContext(ctx, "lexicon request rejected",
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
