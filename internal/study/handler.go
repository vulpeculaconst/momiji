package study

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

// RateLimiter enforces per-user write rate limits.
// CheckUserWrite returns (0, true) when allowed or (retryAfter, false) when throttled.
type RateLimiter interface {
	CheckUserWrite(userPublicID string) (retryAfter time.Duration, allowed bool)
}

// Handler exposes HTTP JSON endpoints under /api/v1/study/sessions.
type Handler struct {
	service *Service
	limiter RateLimiter
	logger  *slog.Logger
}

// NewHandler constructs a study Handler (nil-safe for OpenAPI export).
func NewHandler(service *Service, limiter RateLimiter, logger *slog.Logger) *Handler {
	return &Handler{
		service: service,
		limiter: limiter,
		logger:  server.EnsureContextLogger(logger),
	}
}

// Register mounts /api/v1/study/sessions routes onto api.
func (h *Handler) Register(api huma.API) {
	grp := huma.NewGroup(api, "/api/v1/study/sessions")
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
	actionErrors := []int{
		http.StatusBadRequest,
		http.StatusUnauthorized,
		http.StatusForbidden,
		http.StatusNotFound,
		http.StatusConflict,
		http.StatusTooManyRequests,
		http.StatusInternalServerError,
	}

	huma.Register(grp, huma.Operation{
		OperationID:   "createStudySession",
		Method:        http.MethodPost,
		Path:          "",
		Summary:       "Create study session",
		Description:   "Builds and persists a new ad-hoc study session from a pluggable card source and returns the current card plus up to 3 lookahead cards.",
		Tags:          []string{"study"},
		DefaultStatus: http.StatusCreated,
		Security:      sec,
		Errors:        writeErrors,
	}, h.createSession)

	huma.Register(grp, huma.Operation{
		OperationID:   "listStudySessions",
		Method:        http.MethodGet,
		Path:          "",
		Summary:       "List study sessions",
		Description:   "Lists non-expired study sessions owned by the authenticated user.",
		Tags:          []string{"study"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        readErrors,
	}, h.listSessions)

	huma.Register(grp, huma.Operation{
		OperationID:   "getStudySession",
		Method:        http.MethodGet,
		Path:          "/{sessionId}",
		Summary:       "Get study session",
		Description:   "Returns a non-expired study session with its current card and up to 3 lookahead cards.",
		Tags:          []string{"study"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        readErrors,
	}, h.getSession)

	huma.Register(grp, huma.Operation{
		OperationID:   "updateStudySession",
		Method:        http.MethodPatch,
		Path:          "/{sessionId}",
		Summary:       "Update study session settings",
		Description:   "Partially updates mutable study-mode settings on an active study session.",
		Tags:          []string{"study"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        writeErrors,
	}, h.updateSession)

	huma.Register(grp, huma.Operation{
		OperationID:   "recordStudyCardResult",
		Method:        http.MethodPost,
		Path:          "/{sessionId}/cards/{cardId}/result",
		Summary:       "Record study card result",
		Description:   "Commits the settled outcome for the current card, handling idempotency via attemptKey, retry re-insertion, and auto-completion.",
		Tags:          []string{"study"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        writeErrors,
	}, h.recordCardResult)

	huma.Register(grp, huma.Operation{
		OperationID:   "abandonStudySession",
		Method:        http.MethodPost,
		Path:          "/{sessionId}/abandon",
		Summary:       "Abandon study session",
		Description:   "Marks an active study session as abandoned with short terminal retention.",
		Tags:          []string{"study"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        actionErrors,
	}, h.abandonSession)

	huma.Register(grp, huma.Operation{
		OperationID:   "deleteStudySession",
		Method:        http.MethodDelete,
		Path:          "/{sessionId}",
		Summary:       "Delete study session",
		Description:   "Hard-deletes a study session and cascades all associated session cards.",
		Tags:          []string{"study"},
		DefaultStatus: http.StatusNoContent,
		Security:      sec,
		Errors:        actionErrors,
	}, h.deleteSession)
}

func (h *Handler) createSession(ctx context.Context, input *CreateStudySessionInput) (*CreateStudySessionOutput, error) {
	actor, err := h.authorizeAndRateLimitWrite(ctx, "createStudySession")
	if err != nil {
		return nil, err
	}

	req := CreateSessionInput{
		SourceKind: SourceKind(input.Body.Source.Kind),
	}
	if input.Body.Source.Collection != nil {
		req.Collection = &CollectionSourceRequest{
			CollectionID:          input.Body.Source.Collection.CollectionID,
			IncludeSubcollections: input.Body.Source.Collection.IncludeSubcollections,
		}
	}
	if input.Body.Options != nil {
		opts := input.Body.Options
		if len(opts.CardTypes) > 0 {
			req.CardTypes = make([]CardType, 0, len(opts.CardTypes))
			for _, ct := range opts.CardTypes {
				req.CardTypes = append(req.CardTypes, CardType(ct))
			}
		}
		req.Locale = opts.Locale
		req.Order = QueueOrder(opts.Order)
		req.RetryMissed = opts.RetryMissed
		req.MaxEntries = opts.MaxEntries
		settingsPatch, issues := parsePatchSettings(opts.Settings)
		if len(issues) > 0 {
			return nil, h.mapError(ctx, "createStudySession", newValidationError(issues...))
		}
		req.Settings = settingsPatch
	}

	detail, err := h.service.CreateSession(ctx, actor, req)
	if err != nil {
		return nil, h.mapError(ctx, "createStudySession", err)
	}
	dto, err := toDetailDTO(detail)
	if err != nil {
		return nil, h.mapError(ctx, "createStudySession", err)
	}
	return &CreateStudySessionOutput{
		Location: fmt.Sprintf("/api/v1/study/sessions/%s", dto.ID),
		Body:     dto,
	}, nil
}

func (h *Handler) listSessions(ctx context.Context, input *ListStudySessionsHTTPInput) (*ListStudySessionsOutput, error) {
	actor := authz.PrincipalFromContext(ctx)
	items, total, err := h.service.ListSessions(ctx, actor, ListSessionsInput{
		Status:             input.Status,
		SourceCollectionID: input.SourceCollectionID,
		Limit:              input.Limit,
	})
	if err != nil {
		return nil, h.mapError(ctx, "listStudySessions", err)
	}
	dtos := make([]StudySessionSummaryDTO, 0, len(items))
	for _, s := range items {
		dto, err := toSummaryDTO(s)
		if err != nil {
			return nil, h.mapError(ctx, "listStudySessions", err)
		}
		dtos = append(dtos, dto)
	}
	return &ListStudySessionsOutput{
		Body: ListStudySessionsResponseDTO{
			Items: dtos,
			Total: total,
		},
	}, nil
}

func (h *Handler) getSession(ctx context.Context, input *GetStudySessionInput) (*StudySessionDetailOutput, error) {
	actor := authz.PrincipalFromContext(ctx)
	detail, err := h.service.GetSession(ctx, actor, input.SessionID)
	if err != nil {
		return nil, h.mapError(ctx, "getStudySession", err)
	}
	dto, err := toDetailDTO(detail)
	if err != nil {
		return nil, h.mapError(ctx, "getStudySession", err)
	}
	return &StudySessionDetailOutput{Body: dto}, nil
}

func (h *Handler) updateSession(ctx context.Context, input *UpdateStudySessionHTTPInput) (*StudySessionDetailOutput, error) {
	actor, err := h.authorizeAndRateLimitWrite(ctx, "updateStudySession")
	if err != nil {
		return nil, err
	}
	patch, issues := parsePatchSettings(&input.Body.Settings)
	if len(issues) > 0 {
		return nil, h.mapError(ctx, "updateStudySession", newValidationError(issues...))
	}
	var upd UpdateSettingsInput
	if patch != nil {
		upd = *patch
	}
	detail, err := h.service.UpdateSessionSettings(ctx, actor, input.SessionID, upd)
	if err != nil {
		return nil, h.mapError(ctx, "updateStudySession", err)
	}
	dto, err := toDetailDTO(detail)
	if err != nil {
		return nil, h.mapError(ctx, "updateStudySession", err)
	}
	return &StudySessionDetailOutput{Body: dto}, nil
}

func (h *Handler) recordCardResult(ctx context.Context, input *RecordCardResultHTTPInput) (*StudySessionDetailOutput, error) {
	actor, err := h.authorizeAndRateLimitWrite(ctx, "recordStudyCardResult")
	if err != nil {
		return nil, err
	}
	detail, err := h.service.RecordCardResult(ctx, actor, input.SessionID, input.CardID, RecordResultInput{
		Outcome:    Outcome(input.Body.Outcome),
		Overridden: input.Body.Overridden,
		DurationMs: input.Body.DurationMs,
		AttemptKey: input.Body.AttemptKey,
	})
	if err != nil {
		return nil, h.mapError(ctx, "recordStudyCardResult", err)
	}
	dto, err := toDetailDTO(detail)
	if err != nil {
		return nil, h.mapError(ctx, "recordStudyCardResult", err)
	}
	return &StudySessionDetailOutput{Body: dto}, nil
}

func (h *Handler) abandonSession(ctx context.Context, input *AbandonStudySessionInput) (*StudySessionDetailOutput, error) {
	actor, err := h.authorizeAndRateLimitWrite(ctx, "abandonStudySession")
	if err != nil {
		return nil, err
	}
	detail, err := h.service.AbandonSession(ctx, actor, input.SessionID)
	if err != nil {
		return nil, h.mapError(ctx, "abandonStudySession", err)
	}
	dto, err := toDetailDTO(detail)
	if err != nil {
		return nil, h.mapError(ctx, "abandonStudySession", err)
	}
	return &StudySessionDetailOutput{Body: dto}, nil
}

func (h *Handler) deleteSession(ctx context.Context, input *DeleteStudySessionInput) (*struct{}, error) {
	actor, err := h.authorizeAndRateLimitWrite(ctx, "deleteStudySession")
	if err != nil {
		return nil, err
	}
	if err := h.service.DeleteSession(ctx, actor, input.SessionID); err != nil {
		return nil, h.mapError(ctx, "deleteStudySession", err)
	}
	return &struct{}{}, nil
}

func (h *Handler) authorizeAndRateLimitWrite(ctx context.Context, op string) (authz.Principal, error) {
	actor := authz.PrincipalFromContext(ctx)
	if err := authz.RequireAuthenticated(actor); err != nil {
		return authz.Principal{}, h.mapError(ctx, op, err)
	}
	if h.limiter != nil {
		if retryAfter, allowed := h.limiter.CheckUserWrite(actor.PublicID); !allowed {
			retrySec := max(1, int(math.Ceil(retryAfter.Seconds())))
			reqID := server.RequestIDFromContext(ctx)
			apiErr := apierr.New(http.StatusTooManyRequests, "rate_limited", "Too many attempts. Please wait a moment and try again.").
				WithRequestID(reqID)
			h.logRejection(ctx, op, apiErr)
			return authz.Principal{}, huma.ErrorWithHeaders(apiErr, http.Header{
				"Retry-After": {strconv.Itoa(retrySec)},
			})
		}
	}
	return actor, nil
}

func (h *Handler) mapError(ctx context.Context, op string, err error) error {
	reqID := server.RequestIDFromContext(ctx)

	if valErr, ok := errors.AsType[*ValidationError](err); ok {
		issues := make([]apierr.ValidationIssue, 0, len(valErr.Issues))
		for _, issue := range valErr.Issues {
			issues = append(issues, apierr.ValidationIssue{
				Field:  issue.Field,
				Code:   issue.Code,
				Params: issue.Params,
			})
		}
		apiErr := apierr.Validation(issues...).WithRequestID(reqID)
		h.logRejection(ctx, op, apiErr)
		return apiErr
	}

	var apiErr *apierr.APIError
	switch {
	case errors.Is(err, authz.ErrUnauthenticated):
		apiErr = apierr.New(http.StatusUnauthorized, "auth.unauthorized", "Authentication required.")
	case errors.Is(err, authz.ErrPasswordChangeRequired):
		apiErr = apierr.New(http.StatusForbidden, "auth.password_change_required", "Password change required.")
	case errors.Is(err, authz.ErrForbidden):
		apiErr = apierr.New(http.StatusForbidden, "auth.forbidden", "Forbidden.")
	case errors.Is(err, authz.ErrNotFound):
		apiErr = apierr.New(http.StatusNotFound, "collection.not_found", "Collection not found.")
	case errors.Is(err, ErrSessionNotFound):
		apiErr = apierr.New(http.StatusNotFound, "study.session_not_found", "Study session not found.")
	case errors.Is(err, ErrCardNotFound):
		apiErr = apierr.New(http.StatusNotFound, "study.card_not_found", "Study card not found.")
	case errors.Is(err, ErrSessionNotActive):
		apiErr = apierr.New(http.StatusConflict, "study.session_not_active", "Study session is no longer active.")
	case errors.Is(err, ErrCardNotCurrent):
		apiErr = apierr.New(http.StatusConflict, "study.card_not_current", "Study card is not the current card.")
	case errors.Is(err, ErrCardAlreadyResolved):
		apiErr = apierr.New(http.StatusConflict, "study.card_already_resolved", "Study card has already been resolved.")
	case errors.Is(err, ErrIncompatibleCardPayload):
		apiErr = apierr.New(http.StatusConflict, "study.session_incompatible", "Study session payload version is incompatible.")
	default:
		if errors.Is(err, context.Canceled) {
			h.logger.DebugContext(ctx, "study request canceled",
				slog.String("operation", op),
				slog.String("request_id", reqID),
			)
		} else {
			h.logger.ErrorContext(ctx, "study request failed",
				slog.String("operation", op),
				slog.String("request_id", reqID),
				slog.Any("error", err),
			)
		}
		return apierr.New(http.StatusInternalServerError, "internal_error", "Internal server error.").
			WithRequestID(reqID)
	}

	apiErr = apiErr.WithRequestID(reqID)
	h.logRejection(ctx, op, apiErr)
	return apiErr
}

func (h *Handler) logRejection(ctx context.Context, op string, apiErr *apierr.APIError) {
	h.logger.DebugContext(ctx, "study request rejected",
		slog.String("operation", op),
		slog.String("code", apiErr.Code),
		slog.Int("status", apiErr.GetStatus()),
		slog.Int("issue_count", len(apiErr.Issues)),
		slog.String("request_id", apiErr.RequestID),
	)
}
