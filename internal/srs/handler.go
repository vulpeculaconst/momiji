package srs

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
	"github.com/vulpeculaconst/momiji/internal/fsrs"
	"github.com/vulpeculaconst/momiji/internal/server"
	"github.com/vulpeculaconst/momiji/pkg/apierr"
)

// RateLimiter enforces per-user mutation and SRS grading rate limits.
// Each method returns (0, true) when allowed or (retryAfter, false) when throttled.
type RateLimiter interface {
	CheckUserWrite(userPublicID string) (retryAfter time.Duration, allowed bool)
	CheckUserSRSGrade(userPublicID string) (retryAfter time.Duration, allowed bool)
}

// Handler exposes HTTP JSON endpoints for SRS settings, enrollments, summaries,
// lessons, FSRS-6 reviews, and card management.
type Handler struct {
	service *Service
	limiter RateLimiter
	logger  *slog.Logger
}

// NewHandler constructs an SRS Handler (nil-safe for OpenAPI export).
func NewHandler(service *Service, limiter RateLimiter, logger *slog.Logger) *Handler {
	return &Handler{
		service: service,
		limiter: limiter,
		logger:  server.EnsureContextLogger(logger),
	}
}

// Register mounts all 22 SRS routes under /api/v1/me/settings/srs and /api/v1/srs.
func (h *Handler) Register(api huma.API) {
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

	settingsGrp := huma.NewGroup(api, "/api/v1/me/settings/srs")

	huma.Register(settingsGrp, huma.Operation{
		OperationID:   "getSRSSettings",
		Method:        http.MethodGet,
		Path:          "",
		Summary:       "Get SRS settings",
		Description:   "Returns the authenticated learner's SRS scheduling settings, or unsaved defaults if none have been stored yet.",
		Tags:          []string{"srs"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        readErrors,
	}, h.getSettings)

	huma.Register(settingsGrp, huma.Operation{
		OperationID:   "updateSRSSettings",
		Method:        http.MethodPatch,
		Path:          "",
		Summary:       "Update SRS settings",
		Description:   "Partially updates the authenticated learner's SRS scheduling settings, initializing unsaved defaults on first write.",
		Tags:          []string{"srs"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        writeErrors,
	}, h.updateSettings)

	grp := huma.NewGroup(api, "/api/v1/srs")

	huma.Register(grp, huma.Operation{
		OperationID:   "listSRSEnrollments",
		Method:        http.MethodGet,
		Path:          "/enrollments",
		Summary:       "List SRS deck enrollments",
		Description:   "Lists all root decks enrolled by the authenticated learner in priority order. Inaccessible revoked decks remain removable with redacted titles.",
		Tags:          []string{"srs"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        readErrors,
	}, h.listEnrollments)

	huma.Register(grp, huma.Operation{
		OperationID:   "upsertSRSEnrollment",
		Method:        http.MethodPut,
		Path:          "/enrollments/{collectionId}",
		Summary:       "Upsert SRS deck enrollment",
		Description:   "Idempotently creates or fully replaces an enrollment for an accessible root deck collection.",
		Tags:          []string{"srs"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        writeErrors,
	}, h.upsertEnrollment)

	huma.Register(grp, huma.Operation{
		OperationID:   "updateSRSEnrollment",
		Method:        http.MethodPatch,
		Path:          "/enrollments/{collectionId}",
		Summary:       "Update SRS deck enrollment",
		Description:   "Partially updates an existing SRS deck enrollment, allowing nullable override fields to be cleared with null.",
		Tags:          []string{"srs"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        writeErrors,
	}, h.updateEnrollment)

	huma.Register(grp, huma.Operation{
		OperationID:   "deleteSRSEnrollment",
		Method:        http.MethodDelete,
		Path:          "/enrollments/{collectionId}",
		Summary:       "Delete SRS deck enrollment",
		Description:   "Removes an enrollment for a deck (even if access was revoked) and optionally suspends active graduated cards unique to that deck tree.",
		Tags:          []string{"srs"},
		DefaultStatus: http.StatusNoContent,
		Security:      sec,
		Errors:        actionErrors,
	}, h.deleteEnrollment)

	huma.Register(grp, huma.Operation{
		OperationID:   "getSRSSummary",
		Method:        http.MethodGet,
		Path:          "/summary",
		Summary:       "Get global SRS summary",
		Description:   "Returns global due review counts, available lesson counts, daily rollover activity totals, and per-deck coverage summaries.",
		Tags:          []string{"srs"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        readErrors,
	}, h.getSummary)

	huma.Register(grp, huma.Operation{
		OperationID:   "getSRSDeckSummary",
		Method:        http.MethodGet,
		Path:          "/decks/{collectionId}/summary",
		Summary:       "Get deck SRS summary",
		Description:   "Returns entry-level and facet-level SRS coverage counts for an accessible collection tree.",
		Tags:          []string{"srs"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        readErrors,
	}, h.getDeckSummary)

	huma.Register(grp, huma.Operation{
		OperationID:   "listSRSLessonCandidates",
		Method:        http.MethodGet,
		Path:          "/lessons/candidates",
		Summary:       "List SRS lesson candidates",
		Description:   "Returns prerequisite-filtered, whole-entry facet-budgeted lesson candidates for a single collection or across active enrolled decks.",
		Tags:          []string{"srs"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        readErrors,
	}, h.listLessonCandidates)

	huma.Register(grp, huma.Operation{
		OperationID:   "triageSRSLessons",
		Method:        http.MethodPost,
		Path:          "/lessons/triage",
		Summary:       "Triage SRS lesson entries",
		Description:   "Marks requested entries or facets as known or suspended, preserving already-graduated cards unless includeGraduated is true.",
		Tags:          []string{"srs"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        writeErrors,
	}, h.triageLessons)

	huma.Register(grp, huma.Operation{
		OperationID:   "listSRSLessonSessions",
		Method:        http.MethodGet,
		Path:          "/lessons/sessions",
		Summary:       "List SRS lesson sessions",
		Description:   "Lists non-expired SRS lesson session summaries owned by the authenticated learner.",
		Tags:          []string{"srs"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        readErrors,
	}, h.listLessonSessions)

	huma.Register(grp, huma.Operation{
		OperationID:   "createSRSLessonSession",
		Method:        http.MethodPost,
		Path:          "/lessons/sessions",
		Summary:       "Create SRS lesson session",
		Description:   "Creates a new SRS lesson session in auto-batch mode or explicit picker mode and returns intro sheets plus the initial quiz queue.",
		Tags:          []string{"srs"},
		DefaultStatus: http.StatusCreated,
		Security:      sec,
		Errors:        writeErrors,
	}, h.createLessonSession)

	huma.Register(grp, huma.Operation{
		OperationID:   "getSRSLessonSession",
		Method:        http.MethodGet,
		Path:          "/lessons/sessions/{sessionId}",
		Summary:       "Get SRS lesson session",
		Description:   "Returns a non-expired SRS lesson session with intro sheets, current card, up to 3 lookahead cards, and graduation result when completed.",
		Tags:          []string{"srs"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        readErrors,
	}, h.getLessonSession)

	huma.Register(grp, huma.Operation{
		OperationID:   "updateSRSLessonSession",
		Method:        http.MethodPatch,
		Path:          "/lessons/sessions/{sessionId}",
		Summary:       "Update SRS lesson session",
		Description:   "Partially updates saved intro index navigation and/or quiz UI settings on an active SRS lesson session.",
		Tags:          []string{"srs"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        writeErrors,
	}, h.updateLessonSession)

	huma.Register(grp, huma.Operation{
		OperationID:   "startSRSLessonQuiz",
		Method:        http.MethodPost,
		Path:          "/lessons/sessions/{sessionId}/start-quiz",
		Summary:       "Start SRS lesson quiz",
		Description:   "Transitions an active SRS lesson session from intro phase into quiz phase (idempotent when already in quiz phase).",
		Tags:          []string{"srs"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        actionErrors,
	}, h.startLessonQuiz)

	huma.Register(grp, huma.Operation{
		OperationID:   "recordSRSLessonCardResult",
		Method:        http.MethodPost,
		Path:          "/lessons/sessions/{sessionId}/cards/{cardId}/result",
		Summary:       "Record SRS lesson card result",
		Description:   "Commits the outcome for the current lesson quiz card with attemptKey idempotency, retry re-insertion, and facet graduation on completion.",
		Tags:          []string{"srs"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        writeErrors,
	}, h.recordLessonCardResult)

	huma.Register(grp, huma.Operation{
		OperationID:   "abandonSRSLessonSession",
		Method:        http.MethodPost,
		Path:          "/lessons/sessions/{sessionId}/abandon",
		Summary:       "Abandon SRS lesson session",
		Description:   "Marks an active lesson session abandoned with short terminal retention without modifying any srs_cards rows.",
		Tags:          []string{"srs"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        actionErrors,
	}, h.abandonLessonSession)

	huma.Register(grp, huma.Operation{
		OperationID:   "deleteSRSLessonSession",
		Method:        http.MethodDelete,
		Path:          "/lessons/sessions/{sessionId}",
		Summary:       "Delete SRS lesson session",
		Description:   "Hard-deletes an SRS lesson session and cascades all associated lesson entries and quiz cards.",
		Tags:          []string{"srs"},
		DefaultStatus: http.StatusNoContent,
		Security:      sec,
		Errors:        actionErrors,
	}, h.deleteLessonSession)

	huma.Register(grp, huma.Operation{
		OperationID:   "getSRSReviewQueue",
		Method:        http.MethodGet,
		Path:          "/reviews/queue",
		Summary:       "Get SRS review queue",
		Description:   "Returns a sibling-separated window of due graduated SRS review cards hydrated with resolved overlays and 4-rating FSRS-6 previews.",
		Tags:          []string{"srs"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        readErrors,
	}, h.getReviewQueue)

	huma.Register(grp, huma.Operation{
		OperationID:   "gradeSRSReviewCard",
		Method:        http.MethodPost,
		Path:          "/reviews/{cardId}/grade",
		Summary:       "Grade SRS review card",
		Description:   "Commits an FSRS-6 review rating with optimistic concurrency, attemptKey idempotent replay, and optional sibling burying.",
		Tags:          []string{"srs"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        writeErrors,
	}, h.gradeReviewCard)

	huma.Register(grp, huma.Operation{
		OperationID:   "listSRSCards",
		Method:        http.MethodGet,
		Path:          "/cards",
		Summary:       "List SRS cards",
		Description:   "Returns a keyset-paginated list of the authenticated learner's SRS cards ordered by most recently updated.",
		Tags:          []string{"srs"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        readErrors,
	}, h.listCards)

	huma.Register(grp, huma.Operation{
		OperationID:   "updateSRSCard",
		Method:        http.MethodPatch,
		Path:          "/cards/{cardId}",
		Summary:       "Update SRS card",
		Description:   "Applies suspend, unsuspend, mark_known, or reset to an owned SRS card while preserving historical review logs.",
		Tags:          []string{"srs"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        writeErrors,
	}, h.updateCard)
}

func (h *Handler) getSettings(ctx context.Context, _ *struct{}) (*SRSSettingsOutput, error) {
	actor := authz.PrincipalFromContext(ctx)
	settings, err := h.service.GetSettings(ctx, actor)
	if err != nil {
		return nil, h.mapError(ctx, "getSRSSettings", err)
	}
	return &SRSSettingsOutput{Body: toSettingsDTO(settings)}, nil
}

func (h *Handler) updateSettings(ctx context.Context, input *UpdateSRSSettingsHTTPInput) (*SRSSettingsOutput, error) {
	actor, err := h.authorizeAndRateLimit(ctx, "updateSRSSettings", false)
	if err != nil {
		return nil, err
	}
	req, issues := parseUpdateSettingsRequest(input.Body)
	if len(issues) > 0 {
		return nil, h.mapError(ctx, "updateSRSSettings", newValidationError(issues...))
	}
	settings, err := h.service.UpdateSettings(ctx, actor, req)
	if err != nil {
		return nil, h.mapError(ctx, "updateSRSSettings", err)
	}
	return &SRSSettingsOutput{Body: toSettingsDTO(settings)}, nil
}

func (h *Handler) listEnrollments(ctx context.Context, _ *struct{}) (*ListSRSEnrollmentsOutput, error) {
	actor := authz.PrincipalFromContext(ctx)
	items, err := h.service.ListEnrollments(ctx, actor)
	if err != nil {
		return nil, h.mapError(ctx, "listSRSEnrollments", err)
	}
	dtos := make([]SRSEnrollmentDTO, 0, len(items))
	for _, e := range items {
		dtos = append(dtos, toEnrollmentDTO(e))
	}
	return &ListSRSEnrollmentsOutput{
		Body: ListSRSEnrollmentsResponseDTO{
			Items: dtos,
			Total: len(dtos),
		},
	}, nil
}

func (h *Handler) upsertEnrollment(ctx context.Context, input *UpsertSRSEnrollmentHTTPInput) (*SRSEnrollmentOutput, error) {
	actor, err := h.authorizeAndRateLimit(ctx, "upsertSRSEnrollment", false)
	if err != nil {
		return nil, err
	}
	req, issues := parseUpsertEnrollmentRequest(input.Body)
	if len(issues) > 0 {
		return nil, h.mapError(ctx, "upsertSRSEnrollment", newValidationError(issues...))
	}
	enr, err := h.service.UpsertEnrollment(ctx, actor, input.CollectionID, req)
	if err != nil {
		return nil, h.mapError(ctx, "upsertSRSEnrollment", err)
	}
	return &SRSEnrollmentOutput{Body: toEnrollmentDTO(enr)}, nil
}

func (h *Handler) updateEnrollment(ctx context.Context, input *UpdateSRSEnrollmentHTTPInput) (*SRSEnrollmentOutput, error) {
	actor, err := h.authorizeAndRateLimit(ctx, "updateSRSEnrollment", false)
	if err != nil {
		return nil, err
	}
	req, issues := parsePatchEnrollmentRequest(input.Body)
	if len(issues) > 0 {
		return nil, h.mapError(ctx, "updateSRSEnrollment", newValidationError(issues...))
	}
	enr, err := h.service.PatchEnrollment(ctx, actor, input.CollectionID, req)
	if err != nil {
		return nil, h.mapError(ctx, "updateSRSEnrollment", err)
	}
	return &SRSEnrollmentOutput{Body: toEnrollmentDTO(enr)}, nil
}

func (h *Handler) deleteEnrollment(ctx context.Context, input *DeleteSRSEnrollmentHTTPInput) (*struct{}, error) {
	actor, err := h.authorizeAndRateLimit(ctx, "deleteSRSEnrollment", false)
	if err != nil {
		return nil, err
	}
	if err := h.service.DeleteEnrollment(ctx, actor, input.CollectionID, input.SuspendUnique); err != nil {
		return nil, h.mapError(ctx, "deleteSRSEnrollment", err)
	}
	return &struct{}{}, nil
}

func (h *Handler) getSummary(ctx context.Context, _ *struct{}) (*SRSSummaryOutput, error) {
	actor := authz.PrincipalFromContext(ctx)
	summary, err := h.service.GetSummary(ctx, actor)
	if err != nil {
		return nil, h.mapError(ctx, "getSRSSummary", err)
	}
	return &SRSSummaryOutput{Body: toGlobalSummaryDTO(summary)}, nil
}

func (h *Handler) getDeckSummary(ctx context.Context, input *GetSRSDeckSummaryHTTPInput) (*SRSDeckSummaryOutput, error) {
	actor := authz.PrincipalFromContext(ctx)
	summary, err := h.service.GetDeckSummary(ctx, actor, input.CollectionID)
	if err != nil {
		return nil, h.mapError(ctx, "getSRSDeckSummary", err)
	}
	return &SRSDeckSummaryOutput{Body: toDeckCoverageSummaryDTO(summary)}, nil
}

func (h *Handler) listLessonCandidates(ctx context.Context, input *ListSRSLessonCandidatesHTTPInput) (*SRSLessonCandidatesOutput, error) {
	actor := authz.PrincipalFromContext(ctx)
	var facetBudget *int
	if input.FacetBudget.IsSet {
		v := input.FacetBudget.Value
		facetBudget = &v
	}
	res, err := h.service.GetLessonCandidates(ctx, actor, GetLessonCandidatesInput{
		CollectionID:  input.CollectionID,
		FacetBudget:   facetBudget,
		IncludeLocked: input.IncludeLocked,
		Locale:        input.Locale,
	})
	if err != nil {
		return nil, h.mapError(ctx, "listSRSLessonCandidates", err)
	}
	return &SRSLessonCandidatesOutput{Body: toLessonCandidatesDTO(res)}, nil
}

func (h *Handler) triageLessons(ctx context.Context, input *TriageSRSLessonsHTTPInput) (*SRSTriageResultOutput, error) {
	actor, err := h.authorizeAndRateLimit(ctx, "triageSRSLessons", false)
	if err != nil {
		return nil, err
	}
	items := make([]TriageItemInput, 0, len(input.Body.Items))
	for _, it := range input.Body.Items {
		items = append(items, TriageItemInput(it))
	}
	res, err := h.service.TriageLessons(ctx, actor, TriageLessonsInput{
		CollectionID:     input.Body.CollectionID,
		Items:            items,
		Action:           TriageAction(input.Body.Action),
		IncludeGraduated: input.Body.IncludeGraduated,
	})
	if err != nil {
		return nil, h.mapError(ctx, "triageSRSLessons", err)
	}
	return &SRSTriageResultOutput{
		Body: SRSTriageResultDTO(res),
	}, nil
}

func (h *Handler) listLessonSessions(ctx context.Context, input *ListSRSLessonSessionsHTTPInput) (*ListSRSLessonSessionsOutput, error) {
	actor := authz.PrincipalFromContext(ctx)
	items, total, err := h.service.ListLessonSessions(ctx, actor, ListLessonSessionsInput{
		Status:       input.Status,
		CollectionID: input.CollectionID,
		Limit:        input.Limit,
	})
	if err != nil {
		return nil, h.mapError(ctx, "listSRSLessonSessions", err)
	}
	dtos := make([]SRSLessonSessionSummaryDTO, 0, len(items))
	for _, s := range items {
		dtos = append(dtos, toLessonSessionSummaryDTO(s))
	}
	return &ListSRSLessonSessionsOutput{
		Body: ListSRSLessonSessionsResponseDTO{
			Items: dtos,
			Total: total,
		},
	}, nil
}

func (h *Handler) createLessonSession(ctx context.Context, input *CreateSRSLessonSessionHTTPInput) (*CreateSRSLessonSessionOutput, error) {
	actor, err := h.authorizeAndRateLimit(ctx, "createSRSLessonSession", false)
	if err != nil {
		return nil, err
	}
	settingsPatch, issues := parsePatchLessonSettings(input.Body.Settings)
	if len(issues) > 0 {
		return nil, h.mapError(ctx, "createSRSLessonSession", newValidationError(issues...))
	}
	detail, err := h.service.CreateLessonSession(ctx, actor, CreateLessonSessionInput{
		CollectionID: input.Body.CollectionID,
		FacetBudget:  input.Body.FacetBudget,
		EntryIDs:     input.Body.EntryIDs,
		Locale:       input.Body.Locale,
		Settings:     settingsPatch,
	})
	if err != nil {
		return nil, h.mapError(ctx, "createSRSLessonSession", err)
	}
	dto, err := toLessonSessionDetailDTO(detail)
	if err != nil {
		return nil, h.mapError(ctx, "createSRSLessonSession", err)
	}
	return &CreateSRSLessonSessionOutput{
		Location: fmt.Sprintf("/api/v1/srs/lessons/sessions/%s", dto.ID),
		Body:     dto,
	}, nil
}

func (h *Handler) getLessonSession(ctx context.Context, input *SRSLessonSessionIDInput) (*SRSLessonSessionDetailOutput, error) {
	actor := authz.PrincipalFromContext(ctx)
	detail, err := h.service.GetLessonSession(ctx, actor, input.SessionID)
	if err != nil {
		return nil, h.mapError(ctx, "getSRSLessonSession", err)
	}
	dto, err := toLessonSessionDetailDTO(detail)
	if err != nil {
		return nil, h.mapError(ctx, "getSRSLessonSession", err)
	}
	return &SRSLessonSessionDetailOutput{Body: dto}, nil
}

func (h *Handler) updateLessonSession(ctx context.Context, input *UpdateSRSLessonSessionHTTPInput) (*SRSLessonSessionDetailOutput, error) {
	actor, err := h.authorizeAndRateLimit(ctx, "updateSRSLessonSession", false)
	if err != nil {
		return nil, err
	}
	req, issues := parseUpdateLessonSessionRequest(input.Body)
	if len(issues) > 0 {
		return nil, h.mapError(ctx, "updateSRSLessonSession", newValidationError(issues...))
	}
	detail, err := h.service.UpdateLessonSession(ctx, actor, input.SessionID, req)
	if err != nil {
		return nil, h.mapError(ctx, "updateSRSLessonSession", err)
	}
	dto, err := toLessonSessionDetailDTO(detail)
	if err != nil {
		return nil, h.mapError(ctx, "updateSRSLessonSession", err)
	}
	return &SRSLessonSessionDetailOutput{Body: dto}, nil
}

func (h *Handler) startLessonQuiz(ctx context.Context, input *SRSLessonSessionIDInput) (*SRSLessonSessionDetailOutput, error) {
	actor, err := h.authorizeAndRateLimit(ctx, "startSRSLessonQuiz", false)
	if err != nil {
		return nil, err
	}
	detail, err := h.service.StartLessonQuiz(ctx, actor, input.SessionID)
	if err != nil {
		return nil, h.mapError(ctx, "startSRSLessonQuiz", err)
	}
	dto, err := toLessonSessionDetailDTO(detail)
	if err != nil {
		return nil, h.mapError(ctx, "startSRSLessonQuiz", err)
	}
	return &SRSLessonSessionDetailOutput{Body: dto}, nil
}

func (h *Handler) recordLessonCardResult(ctx context.Context, input *RecordSRSLessonCardResultHTTPInput) (*SRSLessonSessionDetailOutput, error) {
	actor, err := h.authorizeAndRateLimit(ctx, "recordSRSLessonCardResult", true)
	if err != nil {
		return nil, err
	}
	detail, err := h.service.RecordLessonCardResult(ctx, actor, input.SessionID, input.CardID, RecordLessonCardResultInput{
		Outcome:    LessonOutcome(input.Body.Outcome),
		Overridden: input.Body.Overridden,
		DurationMs: input.Body.DurationMs,
		AttemptKey: input.Body.AttemptKey,
	})
	if err != nil {
		return nil, h.mapError(ctx, "recordSRSLessonCardResult", err)
	}
	dto, err := toLessonSessionDetailDTO(detail)
	if err != nil {
		return nil, h.mapError(ctx, "recordSRSLessonCardResult", err)
	}
	return &SRSLessonSessionDetailOutput{Body: dto}, nil
}

func (h *Handler) abandonLessonSession(ctx context.Context, input *SRSLessonSessionIDInput) (*SRSLessonSessionDetailOutput, error) {
	actor, err := h.authorizeAndRateLimit(ctx, "abandonSRSLessonSession", false)
	if err != nil {
		return nil, err
	}
	detail, err := h.service.AbandonLessonSession(ctx, actor, input.SessionID)
	if err != nil {
		return nil, h.mapError(ctx, "abandonSRSLessonSession", err)
	}
	dto, err := toLessonSessionDetailDTO(detail)
	if err != nil {
		return nil, h.mapError(ctx, "abandonSRSLessonSession", err)
	}
	return &SRSLessonSessionDetailOutput{Body: dto}, nil
}

func (h *Handler) deleteLessonSession(ctx context.Context, input *SRSLessonSessionIDInput) (*struct{}, error) {
	actor, err := h.authorizeAndRateLimit(ctx, "deleteSRSLessonSession", false)
	if err != nil {
		return nil, err
	}
	if err := h.service.DeleteLessonSession(ctx, actor, input.SessionID); err != nil {
		return nil, h.mapError(ctx, "deleteSRSLessonSession", err)
	}
	return &struct{}{}, nil
}

func (h *Handler) getReviewQueue(ctx context.Context, input *GetSRSReviewQueueHTTPInput) (*SRSReviewQueueOutput, error) {
	actor := authz.PrincipalFromContext(ctx)
	res, err := h.service.GetReviewQueue(ctx, actor, GetReviewQueueInput{
		CollectionID: input.CollectionID,
		Limit:        input.Limit,
		Locale:       input.Locale,
	})
	if err != nil {
		return nil, h.mapError(ctx, "getSRSReviewQueue", err)
	}
	dto, err := toReviewQueueDTO(res)
	if err != nil {
		return nil, h.mapError(ctx, "getSRSReviewQueue", err)
	}
	return &SRSReviewQueueOutput{Body: dto}, nil
}

func (h *Handler) gradeReviewCard(ctx context.Context, input *GradeSRSReviewHTTPInput) (*GradeSRSReviewOutput, error) {
	actor, err := h.authorizeAndRateLimit(ctx, "gradeSRSReviewCard", true)
	if err != nil {
		return nil, err
	}
	res, err := h.service.GradeReviewCard(ctx, actor, input.CardID, GradeReviewInput{
		Rating:             fsrs.Rating(input.Body.Rating),
		Modality:           ReviewModality(input.Body.Modality),
		Overridden:         input.Body.Overridden,
		DurationMs:         input.Body.DurationMs,
		AttemptKey:         input.Body.AttemptKey,
		SourceCollectionID: input.Body.SourceCollectionID,
		ExpectedVersion:    input.Body.ExpectedVersion,
	})
	if err != nil {
		return nil, h.mapError(ctx, "gradeSRSReviewCard", err)
	}
	return &GradeSRSReviewOutput{Body: toGradeReviewDTO(res)}, nil
}

func (h *Handler) listCards(ctx context.Context, input *ListSRSCardsHTTPInput) (*ListSRSCardsOutput, error) {
	actor := authz.PrincipalFromContext(ctx)
	res, err := h.service.ListCards(ctx, actor, ListCardsInput{
		Status:       input.Status,
		EntryID:      input.EntryID,
		CardType:     input.CardType,
		CollectionID: input.CollectionID,
		Cursor:       input.Cursor,
		Limit:        input.Limit,
	})
	if err != nil {
		return nil, h.mapError(ctx, "listSRSCards", err)
	}
	items := make([]SRSCardSummaryDTO, 0, len(res.Items))
	for _, c := range res.Items {
		items = append(items, toCardSummaryDTO(c))
	}
	return &ListSRSCardsOutput{
		Body: ListSRSCardsResponseDTO{
			Items:      items,
			Total:      res.Total,
			NextCursor: res.NextCursor,
		},
	}, nil
}

func (h *Handler) updateCard(ctx context.Context, input *UpdateSRSCardHTTPInput) (*SRSCardSummaryOutput, error) {
	actor, err := h.authorizeAndRateLimit(ctx, "updateSRSCard", false)
	if err != nil {
		return nil, err
	}
	summary, err := h.service.UpdateCard(ctx, actor, input.CardID, UpdateCardInput{
		Action: CardAction(input.Body.Action),
	})
	if err != nil {
		return nil, h.mapError(ctx, "updateSRSCard", err)
	}
	return &SRSCardSummaryOutput{Body: toCardSummaryDTO(summary)}, nil
}

func (h *Handler) authorizeAndRateLimit(ctx context.Context, op string, isGrade bool) (authz.Principal, error) {
	actor := authz.PrincipalFromContext(ctx)
	if err := authz.RequireAuthenticated(actor); err != nil {
		return authz.Principal{}, h.mapError(ctx, op, err)
	}
	if h.limiter != nil {
		var (
			retryAfter time.Duration
			allowed    bool
		)
		if isGrade {
			retryAfter, allowed = h.limiter.CheckUserSRSGrade(actor.PublicID)
		} else {
			retryAfter, allowed = h.limiter.CheckUserWrite(actor.PublicID)
		}
		if !allowed {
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
	case errors.Is(err, ErrEnrollmentNotFound):
		apiErr = apierr.New(http.StatusNotFound, "srs.enrollment_not_found", "SRS deck enrollment not found.")
	case errors.Is(err, ErrDeckNotFound):
		apiErr = apierr.New(http.StatusNotFound, "srs.deck_not_found", "SRS deck not found.")
	case errors.Is(err, ErrDeckNotRoot):
		apiErr = apierr.New(http.StatusUnprocessableEntity, "srs.deck_not_root", "SRS deck must be a root collection.")
	case errors.Is(err, ErrCardNotFound):
		apiErr = apierr.New(http.StatusNotFound, "srs.card_not_found", "SRS card not found.")
	case errors.Is(err, ErrCardStale):
		apiErr = apierr.New(http.StatusConflict, "srs.card_stale", "SRS card version is stale. Refresh and retry.")
	case errors.Is(err, ErrCardNotReviewable):
		apiErr = apierr.New(http.StatusConflict, "srs.card_not_reviewable", "SRS card is not currently reviewable.")
	case errors.Is(err, ErrLessonSessionNotFound):
		apiErr = apierr.New(http.StatusNotFound, "srs.lesson_session_not_found", "SRS lesson session not found.")
	case errors.Is(err, ErrLessonSessionNotActive):
		apiErr = apierr.New(http.StatusConflict, "srs.lesson_session_not_active", "SRS lesson session is no longer active.")
	case errors.Is(err, ErrLessonCardNotFound):
		apiErr = apierr.New(http.StatusNotFound, "srs.lesson_card_not_found", "SRS lesson card not found.")
	case errors.Is(err, ErrLessonCardNotCurrent):
		apiErr = apierr.New(http.StatusConflict, "srs.lesson_card_not_current", "SRS lesson card is not the current card.")
	case errors.Is(err, ErrLessonCardAlreadyResolved):
		apiErr = apierr.New(http.StatusConflict, "srs.lesson_card_already_resolved", "SRS lesson card has already been resolved.")
	case errors.Is(err, ErrLessonQuizNotStarted):
		apiErr = apierr.New(http.StatusConflict, "srs.lesson_quiz_not_started", "SRS lesson quiz has not started.")
	case errors.Is(err, ErrLessonEmpty):
		apiErr = apierr.New(http.StatusUnprocessableEntity, "srs.lesson_empty", "No eligible lesson cards are available for this selection.")
	case errors.Is(err, ErrIncompatiblePayload):
		apiErr = apierr.New(http.StatusConflict, "srs.session_incompatible", "SRS payload version is incompatible.")
	default:
		if errors.Is(err, context.Canceled) {
			h.logger.DebugContext(ctx, "srs request canceled",
				slog.String("operation", op),
				slog.String("request_id", reqID),
			)
		} else {
			h.logger.ErrorContext(ctx, "srs request failed",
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
	h.logger.DebugContext(ctx, "srs request rejected",
		slog.String("operation", op),
		slog.String("code", apiErr.Code),
		slog.Int("status", apiErr.GetStatus()),
		slog.Int("issue_count", len(apiErr.Issues)),
		slog.String("request_id", apiErr.RequestID),
	)
}
