package jobs

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/vulpeculaconst/momiji/internal/server"
	"github.com/vulpeculaconst/momiji/pkg/apierr"
	pkgjobs "github.com/vulpeculaconst/momiji/pkg/jobs"
)

// Handler exposes HTTP JSON endpoints for observing and canceling job runs.
type Handler struct {
	runner        pkgjobs.JobRunner
	logger        *slog.Logger
	enableJobsAPI bool
}

// NewHandler constructs a jobs Handler with the given runner, logger, and mutation gate flag.
func NewHandler(runner pkgjobs.JobRunner, logger *slog.Logger, enableJobsAPI bool) *Handler {
	return &Handler{
		runner:        runner,
		logger:        server.EnsureContextLogger(logger),
		enableJobsAPI: enableJobsAPI,
	}
}

// Register mounts the /api/v1/jobs operations onto api.
func (h *Handler) Register(api huma.API) {
	grp := huma.NewGroup(api, "/api/v1/jobs")

	huma.Register(grp, huma.Operation{
		OperationID:   "listJobs",
		Method:        http.MethodGet,
		Path:          "",
		Summary:       "List job runs",
		Description:   "Returns job runs matching optional type and status filters ordered newest-first.",
		Tags:          []string{"jobs"},
		DefaultStatus: http.StatusOK,
		Errors: []int{
			http.StatusBadRequest,
			http.StatusUnprocessableEntity,
			http.StatusInternalServerError,
		},
	}, h.listJobs)

	huma.Register(grp, huma.Operation{
		OperationID:   "getJob",
		Method:        http.MethodGet,
		Path:          "/{jobId}",
		Summary:       "Get job run",
		Description:   "Returns the current state, progress, parameters, and result of a single job run.",
		Tags:          []string{"jobs"},
		DefaultStatus: http.StatusOK,
		Errors: []int{
			http.StatusBadRequest,
			http.StatusNotFound,
			http.StatusInternalServerError,
		},
	}, h.getJob)

	huma.Register(grp, huma.Operation{
		OperationID:   "cancelJob",
		Method:        http.MethodPost,
		Path:          "/{jobId}/cancel",
		Summary:       "Cancel job run",
		Description:   "Requests cancellation of an actively running job when the jobs API is enabled.",
		Tags:          []string{"jobs"},
		DefaultStatus: http.StatusOK,
		Errors: []int{
			http.StatusBadRequest,
			http.StatusForbidden,
			http.StatusNotFound,
			http.StatusConflict,
			http.StatusInternalServerError,
		},
	}, h.cancelJob)
}

func (h *Handler) listJobs(ctx context.Context, input *ListJobsInput) (*ListJobsOutput, error) {
	if h.runner == nil {
		return nil, h.internalError(ctx, "listJobs", errors.New("job runner is nil"))
	}

	runs, total, err := h.runner.List(ctx, pkgjobs.ListFilter{
		Type:   input.Type,
		Status: pkgjobs.Status(input.Status),
		Limit:  input.Limit,
	})
	if err != nil {
		return nil, h.mapError(ctx, "listJobs", err)
	}

	return &ListJobsOutput{
		Body: toJobListDTO(runs, total),
	}, nil
}

func (h *Handler) getJob(ctx context.Context, input *GetJobInput) (*GetJobOutput, error) {
	if h.runner == nil {
		return nil, h.internalError(ctx, "getJob", errors.New("job runner is nil"))
	}

	run, err := h.runner.Get(ctx, input.JobID)
	if err != nil {
		return nil, h.mapError(ctx, "getJob", err)
	}

	return &GetJobOutput{
		Body: toJobRunDTO(run),
	}, nil
}

func (h *Handler) cancelJob(ctx context.Context, input *CancelJobInput) (*CancelJobOutput, error) {
	if !h.enableJobsAPI {
		apiErr := apierr.New(
			http.StatusForbidden,
			"jobs.api_disabled",
			"Jobs API is disabled.",
		).WithRequestID(server.RequestIDFromContext(ctx))
		h.logger.DebugContext(ctx, "job request rejected",
			slog.String("operation", "cancelJob"),
			slog.String("code", apiErr.Code),
			slog.Int("status", apiErr.GetStatus()),
		)
		return nil, apiErr
	}
	if h.runner == nil {
		return nil, h.internalError(ctx, "cancelJob", errors.New("job runner is nil"))
	}

	run, err := h.runner.Cancel(ctx, input.JobID)
	if err != nil {
		return nil, h.mapError(ctx, "cancelJob", err)
	}

	h.logger.InfoContext(pkgjobs.WithJobID(ctx, run.ID), "job canceled",
		slog.String("job_type", run.Type),
	)

	return &CancelJobOutput{
		Body: toJobRunDTO(run),
	}, nil
}

func (h *Handler) mapError(ctx context.Context, op string, err error) error {
	reqID := server.RequestIDFromContext(ctx)

	var apiErr *apierr.APIError
	switch {
	case errors.Is(err, pkgjobs.ErrInvalidID):
		apiErr = apierr.New(
			http.StatusBadRequest,
			"jobs.invalid_id",
			"Invalid job ID.",
		).WithRequestID(reqID)
	case errors.Is(err, pkgjobs.ErrNotFound):
		apiErr = apierr.New(
			http.StatusNotFound,
			"jobs.not_found",
			"Job run not found.",
		).WithRequestID(reqID)
	case errors.Is(err, pkgjobs.ErrNotRunning):
		apiErr = apierr.New(
			http.StatusConflict,
			"jobs.not_running",
			"Job run is not actively running.",
		).WithRequestID(reqID)
	case errors.Is(err, pkgjobs.ErrRunnerClosed):
		apiErr = apierr.New(
			http.StatusConflict,
			"jobs.runner_closed",
			"Job runner is closed.",
		).WithRequestID(reqID)
	case errors.Is(err, pkgjobs.ErrInvalidFilter):
		apiErr = apierr.New(
			http.StatusBadRequest,
			"jobs.invalid_filter",
			"Invalid job list filter.",
		).WithRequestID(reqID)
	default:
		return h.internalError(ctx, op, err)
	}

	h.logger.DebugContext(ctx, "job request rejected",
		slog.String("operation", op),
		slog.String("code", apiErr.Code),
		slog.Int("status", apiErr.GetStatus()),
	)
	return apiErr
}

func (h *Handler) internalError(ctx context.Context, op string, err error) error {
	reqID := server.RequestIDFromContext(ctx)
	if errors.Is(err, context.Canceled) {
		h.logger.DebugContext(ctx, "request canceled",
			slog.String("operation", op),
		)
	} else {
		h.logger.ErrorContext(ctx, op,
			slog.Any("error", err),
		)
	}
	return apierr.New(
		http.StatusInternalServerError,
		"internal_error",
		http.StatusText(http.StatusInternalServerError),
	).WithRequestID(reqID)
}
