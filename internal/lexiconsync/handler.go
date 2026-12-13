package lexiconsync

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
	pkgjobs "github.com/vulpeculaconst/momiji/pkg/jobs"
)

// Handler exposes HTTP JSON endpoints for lexicon synchronization and source attributions.
type Handler struct {
	service       *Service
	logger        *slog.Logger
	enableJobsAPI bool
}

// NewHandler constructs a lexiconsync Handler wrapping logger with request_id context propagation.
func NewHandler(service *Service, logger *slog.Logger, enableJobsAPI bool) *Handler {
	return &Handler{
		service:       service,
		logger:        server.EnsureContextLogger(logger),
		enableJobsAPI: enableJobsAPI,
	}
}

// Register mounts the /api/v1/lexicon sync and attribution operations onto api.
func (h *Handler) Register(api huma.API) {
	grp := huma.NewGroup(api, "/api/v1/lexicon")

	huma.Register(grp, huma.Operation{
		OperationID:   "startLexiconSync",
		Method:        http.MethodPost,
		Path:          "/sync",
		Summary:       "Start lexicon sync",
		Description:   "Starts an asynchronous lexicon synchronization job using server-configured sources.",
		Tags:          []string{"lexicon-sync"},
		DefaultStatus: http.StatusAccepted,
		Security: []map[string][]string{
			{"sessionCookie": {}},
			{"bearerAuth": {}},
		},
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
	}, h.startLexiconSync)

	huma.Register(grp, huma.Operation{
		OperationID:   "listLexiconAttributions",
		Method:        http.MethodGet,
		Path:          "/attributions",
		Summary:       "List lexicon attributions",
		Description:   "Returns licensing, provenance, adaptation, and sync-status metadata for Momiji lexicon sources.",
		Tags:          []string{"lexicon-sync"},
		DefaultStatus: http.StatusOK,
		Errors:        []int{http.StatusInternalServerError},
	}, h.listLexiconAttributions)
}

func (h *Handler) startLexiconSync(ctx context.Context, input *StartSyncInput) (*StartSyncOutput, error) {
	reqID := server.RequestIDFromContext(ctx)
	actor := authz.PrincipalFromContext(ctx)
	if err := authz.CanTriggerLexiconSync(actor, true); err != nil {
		return nil, h.mapSyncError(ctx, err)
	}
	if !h.enableJobsAPI && !actor.IsSystem {
		h.logger.WarnContext(ctx, "lexicon sync rejected: jobs api disabled")
		return nil, apierr.New(
			http.StatusForbidden,
			"jobs.api_disabled",
			"Background jobs HTTP API is disabled.",
		).WithRequestID(reqID)
	}

	run, err := h.service.StartAsync(ctx, actor, pkgjobs.TriggerAPI, toSyncOptions(input))
	if err != nil {
		return nil, h.mapSyncError(ctx, err)
	}

	return &StartSyncOutput{
		Location: fmt.Sprintf("/api/v1/jobs/%s", run.ID),
		Body:     toSyncJobDTO(run),
	}, nil
}

func (h *Handler) listLexiconAttributions(ctx context.Context, _ *struct{}) (*ListAttributionsOutput, error) {
	items, err := h.service.ListAttributions(ctx)
	if err != nil {
		return nil, h.internalError(ctx, "list lexicon attributions", err)
	}
	return &ListAttributionsOutput{
		Body: toAttributionListDTO(items),
	}, nil
}

func (h *Handler) mapSyncError(ctx context.Context, err error) error {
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
		apiErr := apierr.Validation(issues...).WithRequestID(reqID)
		h.logger.DebugContext(ctx, "lexicon sync validation failed",
			slog.Int("issue_count", len(apiErr.Issues)),
		)
		return apiErr
	}

	switch {
	case errors.Is(err, authz.ErrUnauthenticated):
		return apierr.New(http.StatusUnauthorized, "auth.unauthorized", "Authentication required.").WithRequestID(reqID)
	case errors.Is(err, authz.ErrPasswordChangeRequired):
		return apierr.New(http.StatusForbidden, "auth.password_change_required", "Password change required.").WithRequestID(reqID)
	case errors.Is(err, authz.ErrForbidden):
		return apierr.New(http.StatusForbidden, "auth.forbidden", "Insufficient permissions.").WithRequestID(reqID)
	case errors.Is(err, ErrJobsAPIDisabled):
		return apierr.New(
			http.StatusForbidden,
			"jobs.api_disabled",
			"Background jobs HTTP API is disabled.",
		).WithRequestID(reqID)
	case errors.Is(err, ErrAlreadyRunning) || errors.Is(err, pkgjobs.ErrAlreadyRunning):
		h.logger.WarnContext(ctx, "lexicon sync conflict: already running")
		return apierr.New(
			http.StatusConflict,
			"jobs.already_running",
			"A lexicon sync job is already running.",
		).WithRequestID(reqID)
	default:
		return h.internalError(ctx, "start lexicon sync", err)
	}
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
