package users

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/server"
	"github.com/vulpeculaconst/momiji/pkg/apierr"
)

// Handler exposes HTTP JSON endpoints for /api/v1/me/* and /api/v1/admin/*.
type Handler struct {
	service              *Service
	allowInsecureCookies bool
	sessionTTL           time.Duration
	logger               *slog.Logger
}

// NewHandler constructs a users Handler (nil-service safe for OpenAPI export).
func NewHandler(service *Service, allowInsecureCookies bool, sessionTTL time.Duration, logger *slog.Logger) *Handler {
	return &Handler{
		service:              service,
		allowInsecureCookies: allowInsecureCookies,
		sessionTTL:           sessionTTL,
		logger:               server.EnsureContextLogger(logger),
	}
}

// Register mounts /api/v1/me/* and /api/v1/admin/* operations onto api.
func (h *Handler) Register(api huma.API) {
	sec := []map[string][]string{{"sessionCookie": {}}, {"bearerAuth": {}}}

	meGrp := huma.NewGroup(api, "/api/v1/me")
	huma.Register(meGrp, huma.Operation{
		OperationID:   "getMe",
		Method:        http.MethodGet,
		Path:          "",
		Summary:       "Get current user",
		Description:   "Returns the authenticated user's profile and effective capabilities.",
		Tags:          []string{"me"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        []int{http.StatusUnauthorized, http.StatusInternalServerError},
	}, h.getMe)

	huma.Register(meGrp, huma.Operation{
		OperationID:   "patchMe",
		Method:        http.MethodPatch,
		Path:          "",
		Summary:       "Update current user profile",
		Description:   "Partially updates the caller's display name or email address.",
		Tags:          []string{"me"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        []int{http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden, http.StatusConflict, http.StatusRequestEntityTooLarge, http.StatusUnsupportedMediaType, http.StatusUnprocessableEntity, http.StatusInternalServerError},
	}, h.patchMe)

	huma.Register(meGrp, huma.Operation{
		OperationID:   "changeOwnPassword",
		Method:        http.MethodPost,
		Path:          "/password",
		Summary:       "Change current user password",
		Description:   "Verifies the current password, updates the password, rotates the active session, and revokes all other sessions.",
		Tags:          []string{"me"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        []int{http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden, http.StatusRequestEntityTooLarge, http.StatusUnsupportedMediaType, http.StatusUnprocessableEntity, http.StatusTooManyRequests, http.StatusServiceUnavailable, http.StatusInternalServerError},
	}, h.changePassword)

	huma.Register(meGrp, huma.Operation{
		OperationID:   "listOwnSessions",
		Method:        http.MethodGet,
		Path:          "/sessions",
		Summary:       "List active sessions",
		Description:   "Lists active web and bearer sessions for the current user.",
		Tags:          []string{"me"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusInternalServerError},
	}, h.listSessions)

	huma.Register(meGrp, huma.Operation{
		OperationID:   "revokeOwnSession",
		Method:        http.MethodDelete,
		Path:          "/sessions/{sessionId}",
		Summary:       "Revoke session",
		Description:   "Revokes a specific active session owned by the current user.",
		Tags:          []string{"me"},
		DefaultStatus: http.StatusNoContent,
		Security:      sec,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusInternalServerError},
	}, h.deleteSession)

	huma.Register(meGrp, huma.Operation{
		OperationID:   "revokeOtherOwnSessions",
		Method:        http.MethodPost,
		Path:          "/sessions/revoke-others",
		Summary:       "Revoke all other sessions",
		Description:   "Revokes every active session owned by the current user except the active session.",
		Tags:          []string{"me"},
		DefaultStatus: http.StatusNoContent,
		Security:      sec,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusInternalServerError},
	}, h.revokeOtherSessions)

	adminGrp := huma.NewGroup(api, "/api/v1/admin")
	huma.Register(adminGrp, huma.Operation{
		OperationID:   "listAdminUsers",
		Method:        http.MethodGet,
		Path:          "/users",
		Summary:       "List users",
		Description:   "Returns a filtered, cursor-paginated list of user accounts.",
		Tags:          []string{"admin"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusUnprocessableEntity, http.StatusInternalServerError},
	}, h.listAdminUsers)

	huma.Register(adminGrp, huma.Operation{
		OperationID:   "createAdminUser",
		Method:        http.MethodPost,
		Path:          "/users",
		Summary:       "Create user",
		Description:   "Creates a user account with an initial password or a one-time password reset link.",
		Tags:          []string{"admin"},
		DefaultStatus: http.StatusCreated,
		Security:      sec,
		Errors:        []int{http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden, http.StatusConflict, http.StatusRequestEntityTooLarge, http.StatusUnsupportedMediaType, http.StatusUnprocessableEntity, http.StatusServiceUnavailable, http.StatusInternalServerError},
	}, h.createAdminUser)

	huma.Register(adminGrp, huma.Operation{
		OperationID:   "getAdminUser",
		Method:        http.MethodGet,
		Path:          "/users/{userId}",
		Summary:       "Get user",
		Description:   "Returns details for a specific user account.",
		Tags:          []string{"admin"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusInternalServerError},
	}, h.getAdminUser)

	huma.Register(adminGrp, huma.Operation{
		OperationID:   "patchAdminUser",
		Method:        http.MethodPatch,
		Path:          "/users/{userId}",
		Summary:       "Update user",
		Description:   "Updates a user's role, active/disabled status, password-change flag, display name, or email.",
		Tags:          []string{"admin"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        []int{http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusConflict, http.StatusRequestEntityTooLarge, http.StatusUnsupportedMediaType, http.StatusUnprocessableEntity, http.StatusInternalServerError},
	}, h.patchAdminUser)

	huma.Register(adminGrp, huma.Operation{
		OperationID:   "createUserResetLink",
		Method:        http.MethodPost,
		Path:          "/users/{userId}/reset-link",
		Summary:       "Create password reset link",
		Description:   "Mints a single-use password reset link for an active user and revokes prior active reset tokens.",
		Tags:          []string{"admin"},
		DefaultStatus: http.StatusCreated,
		Security:      sec,
		Errors:        []int{http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusConflict, http.StatusRequestEntityTooLarge, http.StatusUnsupportedMediaType, http.StatusUnprocessableEntity, http.StatusInternalServerError},
	}, h.createResetLink)

	huma.Register(adminGrp, huma.Operation{
		OperationID:   "revokeUserSessions",
		Method:        http.MethodPost,
		Path:          "/users/{userId}/revoke-sessions",
		Summary:       "Revoke all user sessions",
		Description:   "Revokes every active session belonging to the specified user.",
		Tags:          []string{"admin"},
		DefaultStatus: http.StatusNoContent,
		Security:      sec,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusInternalServerError},
	}, h.revokeUserSessions)

	huma.Register(adminGrp, huma.Operation{
		OperationID:   "listInvites",
		Method:        http.MethodGet,
		Path:          "/invites",
		Summary:       "List registration invites",
		Description:   "Lists registration invites ordered newest-first.",
		Tags:          []string{"admin"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusUnprocessableEntity, http.StatusInternalServerError},
	}, h.listInvites)

	huma.Register(adminGrp, huma.Operation{
		OperationID:   "createInvite",
		Method:        http.MethodPost,
		Path:          "/invites",
		Summary:       "Create registration invite",
		Description:   "Creates a registration invite token and returns its one-time link.",
		Tags:          []string{"admin"},
		DefaultStatus: http.StatusCreated,
		Security:      sec,
		Errors:        []int{http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden, http.StatusRequestEntityTooLarge, http.StatusUnsupportedMediaType, http.StatusUnprocessableEntity, http.StatusInternalServerError},
	}, h.createInvite)

	huma.Register(adminGrp, huma.Operation{
		OperationID:   "revokeInvite",
		Method:        http.MethodDelete,
		Path:          "/invites/{inviteId}",
		Summary:       "Revoke registration invite",
		Description:   "Revokes an active registration invite.",
		Tags:          []string{"admin"},
		DefaultStatus: http.StatusNoContent,
		Security:      sec,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusInternalServerError},
	}, h.revokeInvite)

	huma.Register(adminGrp, huma.Operation{
		OperationID:   "getAdminConfig",
		Method:        http.MethodGet,
		Path:          "/config",
		Summary:       "Get admin configuration",
		Description:   "Returns read-only administrative TTL bounds and registration policy defaults.",
		Tags:          []string{"admin"},
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusInternalServerError},
	}, h.getAdminConfig)
}

func (h *Handler) getMe(ctx context.Context, _ *struct{}) (*MeProfileOutput, error) {
	p, err := h.service.GetMe(ctx, authz.PrincipalFromContext(ctx))
	if err != nil {
		return nil, h.mapError(ctx, err)
	}
	return &MeProfileOutput{Body: toMeProfileDTO(p)}, nil
}

func (h *Handler) patchMe(ctx context.Context, input *PatchMeInputDTO) (*MeProfileOutput, error) {
	if input.Body.DisplayName.Set && input.Body.DisplayName.Null {
		return nil, apierr.Validation(apierr.ValidationIssue{
			Field: "displayName",
			Code:  "validation.invalid",
		}).WithRequestID(server.RequestIDFromContext(ctx))
	}
	p, err := h.service.PatchMe(
		ctx,
		authz.PrincipalFromContext(ctx),
		input.Body.DisplayName.Set,
		input.Body.DisplayName.Value,
		input.Body.Email.Set,
		input.Body.Email.Null,
		input.Body.Email.Value,
	)
	if err != nil {
		return nil, h.mapError(ctx, err)
	}
	return &MeProfileOutput{Body: toMeProfileDTO(p)}, nil
}

func (h *Handler) changePassword(ctx context.Context, input *ChangePasswordInputDTO) (*ChangePasswordOutput, error) {
	res, err := h.service.ChangeOwnPassword(
		ctx,
		authz.PrincipalFromContext(ctx),
		input.Body.CurrentPassword,
		input.Body.NewPassword,
	)
	if err != nil {
		return nil, h.mapError(ctx, err)
	}
	out := &ChangePasswordOutput{
		Body: ChangePasswordDTO{
			User:        toMeProfileDTO(res.Profile),
			AccessToken: res.AccessToken,
			ExpiresAt:   res.ExpiresAt,
		},
	}
	if res.Kind == "web" && res.Token != "" {
		out.SetCookie = server.BuildSessionCookie(res.Token, h.allowInsecureCookies, h.sessionTTL).String()
	}
	return out, nil
}

func (h *Handler) listSessions(ctx context.Context, _ *struct{}) (*ListSessionsOutput, error) {
	items, err := h.service.ListOwnSessions(ctx, authz.PrincipalFromContext(ctx))
	if err != nil {
		return nil, h.mapError(ctx, err)
	}
	dtos := make([]SessionDTO, 0, len(items))
	for _, s := range items {
		dtos = append(dtos, SessionDTO(s))
	}
	out := &ListSessionsOutput{}
	out.Body.Items = dtos
	out.Body.Total = len(dtos)
	return out, nil
}

func (h *Handler) deleteSession(ctx context.Context, input *DeleteSessionInputDTO) (*struct{}, error) {
	if err := h.service.RevokeOwnSession(ctx, authz.PrincipalFromContext(ctx), input.SessionID); err != nil {
		return nil, h.mapError(ctx, err)
	}
	return &struct{}{}, nil
}

func (h *Handler) revokeOtherSessions(ctx context.Context, _ *struct{}) (*struct{}, error) {
	if err := h.service.RevokeOwnOtherSessions(ctx, authz.PrincipalFromContext(ctx)); err != nil {
		return nil, h.mapError(ctx, err)
	}
	return &struct{}{}, nil
}

func (h *Handler) listAdminUsers(ctx context.Context, input *ListAdminUsersInputDTO) (*ListAdminUsersOutput, error) {
	res, err := h.service.ListUsers(ctx, authz.PrincipalFromContext(ctx), ListUsersFilter{
		Query:  input.Q,
		Role:   input.Role,
		Status: input.Status,
		Cursor: input.Cursor,
		Limit:  input.Limit,
	})
	if err != nil {
		return nil, h.mapError(ctx, err)
	}
	dtos := make([]AdminUserDTO, 0, len(res.Items))
	for _, u := range res.Items {
		dtos = append(dtos, toAdminUserDTO(u))
	}
	out := &ListAdminUsersOutput{}
	out.Body.Items = dtos
	out.Body.Total = res.Total
	out.Body.NextCursor = res.NextCursor
	return out, nil
}

func (h *Handler) createAdminUser(ctx context.Context, input *AdminCreateUserInputDTO) (*AdminCreateUserOutput, error) {
	var ttl *time.Duration
	if input.Body.ResetLinkTTLSeconds != nil {
		d := time.Duration(*input.Body.ResetLinkTTLSeconds) * time.Second
		ttl = &d
	}
	res, err := h.service.AdminCreateUser(ctx, authz.PrincipalFromContext(ctx), AdminCreateUserInput{
		Username:           input.Body.Username,
		Email:              input.Body.Email,
		DisplayName:        input.Body.DisplayName,
		GlobalRole:         authz.GlobalRole(input.Body.GlobalRole),
		Password:           input.Body.Password,
		MustChangePassword: input.Body.MustChangePassword,
		GenerateResetLink:  input.Body.GenerateResetLink,
		ResetLinkTTL:       ttl,
		ResetSource:        "admin_ui",
	})
	if err != nil {
		return nil, h.mapError(ctx, err)
	}
	out := &AdminCreateUserOutput{
		Location: "/api/v1/admin/users/" + res.User.ID,
	}
	out.Body.User = toAdminUserDTO(res.User)
	if res.ResetLink != nil {
		link := toTokenLinkDTO(*res.ResetLink)
		out.Body.ResetLink = &link
	}
	return out, nil
}

func (h *Handler) getAdminUser(ctx context.Context, input *AdminUserPathInput) (*AdminUserOutput, error) {
	u, err := h.service.GetUser(ctx, authz.PrincipalFromContext(ctx), input.UserID)
	if err != nil {
		return nil, h.mapError(ctx, err)
	}
	return &AdminUserOutput{Body: toAdminUserDTO(u)}, nil
}

func (h *Handler) patchAdminUser(ctx context.Context, input *AdminPatchUserInputDTO) (*AdminUserOutput, error) {
	reqID := server.RequestIDFromContext(ctx)
	var issues []apierr.ValidationIssue
	for _, field := range []struct {
		name   string
		isNull bool
	}{
		{"globalRole", input.Body.GlobalRole.Set && input.Body.GlobalRole.Null},
		{"disabled", input.Body.Disabled.Set && input.Body.Disabled.Null},
		{"mustChangePassword", input.Body.MustChangePassword.Set && input.Body.MustChangePassword.Null},
		{"displayName", input.Body.DisplayName.Set && input.Body.DisplayName.Null},
	} {
		if field.isNull {
			issues = append(issues, apierr.ValidationIssue{
				Field: field.name,
				Code:  "validation.invalid",
			})
		}
	}
	if len(issues) > 0 {
		return nil, apierr.Validation(issues...).WithRequestID(reqID)
	}

	u, err := h.service.AdminPatchUser(ctx, authz.PrincipalFromContext(ctx), input.UserID, AdminPatchUserInput{
		HasGlobalRole:         input.Body.GlobalRole.Set,
		GlobalRole:            authz.GlobalRole(input.Body.GlobalRole.Value),
		HasDisabled:           input.Body.Disabled.Set,
		Disabled:              input.Body.Disabled.Value,
		HasMustChangePassword: input.Body.MustChangePassword.Set,
		MustChangePassword:    input.Body.MustChangePassword.Value,
		HasDisplayName:        input.Body.DisplayName.Set,
		DisplayName:           input.Body.DisplayName.Value,
		HasEmail:              input.Body.Email.Set,
		EmailSetNull:          input.Body.Email.Null,
		Email:                 input.Body.Email.Value,
	})
	if err != nil {
		return nil, h.mapError(ctx, err)
	}
	return &AdminUserOutput{Body: toAdminUserDTO(u)}, nil
}

func (h *Handler) createResetLink(ctx context.Context, input *CreateResetLinkInputDTO) (*CreateResetLinkOutput, error) {
	var ttl *time.Duration
	if input.Body.TTLSeconds != nil {
		d := time.Duration(*input.Body.TTLSeconds) * time.Second
		ttl = &d
	}
	link, err := h.service.CreateResetLink(ctx, authz.PrincipalFromContext(ctx), input.UserID, ttl, "admin_ui", "")
	if err != nil {
		return nil, h.mapError(ctx, err)
	}
	return &CreateResetLinkOutput{Body: toTokenLinkDTO(link)}, nil
}

func (h *Handler) revokeUserSessions(ctx context.Context, input *AdminUserPathInput) (*struct{}, error) {
	if err := h.service.RevokeUserSessions(ctx, authz.PrincipalFromContext(ctx), input.UserID); err != nil {
		return nil, h.mapError(ctx, err)
	}
	return &struct{}{}, nil
}

func (h *Handler) listInvites(ctx context.Context, input *ListInvitesInputDTO) (*ListInvitesOutput, error) {
	items, total, err := h.service.ListInvites(ctx, authz.PrincipalFromContext(ctx), input.Limit)
	if err != nil {
		return nil, h.mapError(ctx, err)
	}
	dtos := make([]InviteDTO, 0, len(items))
	for _, inv := range items {
		dtos = append(dtos, toInviteDTO(inv))
	}
	out := &ListInvitesOutput{}
	out.Body.Items = dtos
	out.Body.Total = total
	return out, nil
}

func (h *Handler) createInvite(ctx context.Context, input *CreateInviteInputDTO) (*CreateInviteOutput, error) {
	var ttl *time.Duration
	if input.Body.ExpiresInSeconds != nil {
		d := time.Duration(*input.Body.ExpiresInSeconds) * time.Second
		ttl = &d
	}
	res, err := h.service.CreateInvite(ctx, authz.PrincipalFromContext(ctx), CreateInviteInput{
		GrantedRole: authz.GlobalRole(input.Body.Role),
		Note:        input.Body.Note,
		MaxUses:     input.Body.MaxUses,
		TTL:         ttl,
		NoExpiry:    input.Body.NoExpiry,
	})
	if err != nil {
		return nil, h.mapError(ctx, err)
	}
	out := &CreateInviteOutput{
		Location: "/api/v1/admin/invites/" + res.Invite.ID,
	}
	out.Body.Invite = toInviteDTO(res.Invite)
	out.Body.Link = toTokenLinkDTO(res.Link)
	return out, nil
}

func (h *Handler) revokeInvite(ctx context.Context, input *InvitePathInput) (*struct{}, error) {
	if err := h.service.RevokeInvite(ctx, authz.PrincipalFromContext(ctx), input.InviteID); err != nil {
		return nil, h.mapError(ctx, err)
	}
	return &struct{}{}, nil
}

func (h *Handler) getAdminConfig(ctx context.Context, _ *struct{}) (*AdminConfigOutput, error) {
	cfg, err := h.service.GetAdminConfig(ctx, authz.PrincipalFromContext(ctx))
	if err != nil {
		return nil, h.mapError(ctx, err)
	}
	return &AdminConfigOutput{
		Body: AdminConfigDTO{
			ResetLinkDefaultTTLSeconds: int64(cfg.ResetLinkDefaultTTL.Seconds()),
			ResetLinkMaxTTLSeconds:     int64(cfg.ResetLinkMaxTTL.Seconds()),
			InviteDefaultTTLSeconds:    int64(cfg.InviteDefaultTTL.Seconds()),
			RegistrationMode:           cfg.RegistrationMode,
		},
	}, nil
}

func (h *Handler) mapError(ctx context.Context, err error) error {
	reqID := server.RequestIDFromContext(ctx)

	if rlErr, ok := errors.AsType[*RateLimitError](err); ok {
		apiErr := apierr.New(
			http.StatusTooManyRequests,
			"rate_limited",
			"Too many requests. Please try again later.",
		).WithRequestID(reqID)
		return huma.ErrorWithHeaders(apiErr, http.Header{
			"Retry-After": {strconv.Itoa(max(1, rlErr.RetryAfterSeconds))},
		})
	}
	if valErr, ok := errors.AsType[*ValidationError](err); ok {
		issues := make([]apierr.ValidationIssue, 0, len(valErr.Issues))
		for _, iss := range valErr.Issues {
			issues = append(issues, apierr.ValidationIssue{
				Field:  iss.Field,
				Code:   iss.Code,
				Params: iss.Params,
			})
		}
		return apierr.Validation(issues...).WithRequestID(reqID)
	}

	switch {
	case errors.Is(err, authz.ErrUnauthenticated):
		return apierr.New(http.StatusUnauthorized, "auth.unauthorized", "Authentication required.").WithRequestID(reqID)
	case errors.Is(err, authz.ErrPasswordChangeRequired):
		return apierr.New(http.StatusForbidden, "auth.password_change_required", "Password change required before accessing this resource.").WithRequestID(reqID)
	case errors.Is(err, authz.ErrForbidden):
		return apierr.New(http.StatusForbidden, "auth.forbidden", "Insufficient permissions.").WithRequestID(reqID)
	case errors.Is(err, ErrInvalidCurrentPassword):
		return apierr.New(http.StatusForbidden, "auth.invalid_current_password", "Current password is incorrect.").WithRequestID(reqID)
	case errors.Is(err, ErrUserNotFound):
		return apierr.New(http.StatusNotFound, "user.not_found", "User not found.").WithRequestID(reqID)
	case errors.Is(err, ErrSessionNotFound):
		return apierr.New(http.StatusNotFound, "session.not_found", "Session not found.").WithRequestID(reqID)
	case errors.Is(err, ErrInviteNotFound):
		return apierr.New(http.StatusNotFound, "invite.not_found", "Registration invite not found.").WithRequestID(reqID)
	case errors.Is(err, ErrUsernameTaken):
		return apierr.New(http.StatusConflict, "user.username_taken", "Username is already taken.").WithRequestID(reqID)
	case errors.Is(err, ErrEmailTaken):
		return apierr.New(http.StatusConflict, "user.email_taken", "Email is already registered.").WithRequestID(reqID)
	case errors.Is(err, ErrSelfModificationForbidden):
		return apierr.New(http.StatusConflict, "admin.self_modification_forbidden", "Cannot demote or disable your own account.").WithRequestID(reqID)
	case errors.Is(err, ErrLastAdminProtected):
		return apierr.New(http.StatusConflict, "admin.last_admin_protected", "Cannot demote or disable the last active admin.").WithRequestID(reqID)
	case errors.Is(err, ErrUserDisabled):
		return apierr.New(http.StatusConflict, "user.disabled", "Cannot create a reset link for a disabled account.").WithRequestID(reqID)
	case errors.Is(err, ErrAuthBusy):
		apiErr := apierr.New(http.StatusServiceUnavailable, "service_unavailable", "Authentication service is temporarily busy.").WithRequestID(reqID)
		return huma.ErrorWithHeaders(apiErr, http.Header{"Retry-After": {"2"}})
	default:
		if errors.Is(err, context.Canceled) {
			h.logger.DebugContext(ctx, "users request canceled", slog.Any("error", err))
			return apierr.New(http.StatusRequestTimeout, "request.canceled", "Request canceled.").WithRequestID(reqID)
		}
		h.logger.ErrorContext(ctx, "users handler failed", slog.Any("error", err))
		return apierr.New(http.StatusInternalServerError, "internal_error", http.StatusText(http.StatusInternalServerError)).WithRequestID(reqID)
	}
}
