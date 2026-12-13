package auth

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

// AuthenticatorAdapter adapts *Service to server.Authenticator using raw http.Request credentials.
type AuthenticatorAdapter struct {
	service *Service
}

// NewAuthenticatorAdapter constructs a server.Authenticator backed by svc.
func NewAuthenticatorAdapter(svc *Service) *AuthenticatorAdapter {
	return &AuthenticatorAdapter{service: svc}
}

// Authenticate implements server.Authenticator.
func (a *AuthenticatorAdapter) Authenticate(ctx context.Context, creds server.AuthCredentials) (authz.Principal, error) {
	if a == nil || a.service == nil {
		return authz.Anonymous(), nil
	}
	return a.service.AuthenticateToken(ctx, creds.Kind, creds.Token)
}

// Handler exposes HTTP JSON endpoints for /api/v1/auth/*.
type Handler struct {
	service              *Service
	allowInsecureCookies bool
	sessionTTL           time.Duration
	logger               *slog.Logger
}

// NewHandler constructs an auth Handler (nil-service safe for OpenAPI schema generation).
func NewHandler(service *Service, allowInsecureCookies bool, sessionTTL time.Duration, logger *slog.Logger) *Handler {
	return &Handler{
		service:              service,
		allowInsecureCookies: allowInsecureCookies,
		sessionTTL:           sessionTTL,
		logger:               server.EnsureContextLogger(logger),
	}
}

// Register mounts /api/v1/auth operations onto api.
func (h *Handler) Register(api huma.API) {
	grp := huma.NewGroup(api, "/api/v1/auth")

	huma.Register(grp, huma.Operation{
		OperationID:   "getAuthStatus",
		Method:        http.MethodGet,
		Path:          "/status",
		Summary:       "Get auth status",
		Description:   "Returns public registration, initial setup, and lexicon read capability flags.",
		Tags:          []string{"auth"},
		DefaultStatus: http.StatusOK,
		Errors: []int{
			http.StatusInternalServerError,
		},
	}, h.getStatus)

	huma.Register(grp, huma.Operation{
		OperationID:   "setupInitialAdmin",
		Method:        http.MethodPost,
		Path:          "/setup",
		Summary:       "Complete initial admin setup",
		Description:   "Creates the first administrator account using the one-time startup setup token when no users exist.",
		Tags:          []string{"auth"},
		DefaultStatus: http.StatusCreated,
		Errors: []int{
			http.StatusBadRequest,
			http.StatusForbidden,
			http.StatusNotFound,
			http.StatusRequestEntityTooLarge,
			http.StatusUnsupportedMediaType,
			http.StatusUnprocessableEntity,
			http.StatusTooManyRequests,
			http.StatusServiceUnavailable,
			http.StatusInternalServerError,
		},
	}, h.setup)

	huma.Register(grp, huma.Operation{
		OperationID:   "login",
		Method:        http.MethodPost,
		Path:          "/login",
		Summary:       "Sign in",
		Description:   "Authenticates using username or email and password, issuing a web session cookie or bearer token.",
		Tags:          []string{"auth"},
		DefaultStatus: http.StatusOK,
		Errors: []int{
			http.StatusBadRequest,
			http.StatusUnauthorized,
			http.StatusForbidden,
			http.StatusRequestEntityTooLarge,
			http.StatusUnsupportedMediaType,
			http.StatusUnprocessableEntity,
			http.StatusTooManyRequests,
			http.StatusServiceUnavailable,
			http.StatusInternalServerError,
		},
	}, h.login)

	huma.Register(grp, huma.Operation{
		OperationID:   "register",
		Method:        http.MethodPost,
		Path:          "/register",
		Summary:       "Register account",
		Description:   "Creates a new user account according to the active registration mode (invite or open).",
		Tags:          []string{"auth"},
		DefaultStatus: http.StatusCreated,
		Errors: []int{
			http.StatusBadRequest,
			http.StatusForbidden,
			http.StatusConflict,
			http.StatusRequestEntityTooLarge,
			http.StatusUnsupportedMediaType,
			http.StatusUnprocessableEntity,
			http.StatusTooManyRequests,
			http.StatusServiceUnavailable,
			http.StatusInternalServerError,
		},
	}, h.register)

	huma.Register(grp, huma.Operation{
		OperationID:   "logout",
		Method:        http.MethodPost,
		Path:          "/logout",
		Summary:       "Sign out",
		Description:   "Revokes the current web session cookie or bearer token.",
		Tags:          []string{"auth"},
		DefaultStatus: http.StatusNoContent,
		Security: []map[string][]string{
			{"sessionCookie": {}},
			{"bearerAuth": {}},
		},
		Errors: []int{
			http.StatusUnauthorized,
			http.StatusForbidden,
			http.StatusInternalServerError,
		},
	}, h.logout)

	huma.Register(grp, huma.Operation{
		OperationID:   "confirmPasswordReset",
		Method:        http.MethodPost,
		Path:          "/password-reset/confirm",
		Summary:       "Confirm password reset",
		Description:   "Consumes a single-use password reset token, sets the new password, and revokes all active sessions.",
		Tags:          []string{"auth"},
		DefaultStatus: http.StatusNoContent,
		Errors: []int{
			http.StatusBadRequest,
			http.StatusForbidden,
			http.StatusRequestEntityTooLarge,
			http.StatusUnsupportedMediaType,
			http.StatusUnprocessableEntity,
			http.StatusTooManyRequests,
			http.StatusServiceUnavailable,
			http.StatusInternalServerError,
		},
	}, h.confirmPasswordReset)
}

func (h *Handler) getStatus(ctx context.Context, _ *struct{}) (*AuthStatusOutput, error) {
	status, err := h.service.Status(ctx)
	if err != nil {
		return nil, h.mapError(ctx, err)
	}
	return &AuthStatusOutput{
		Body: AuthStatusDTO(status),
	}, nil
}

func (h *Handler) clientIP(ctx context.Context) string {
	return h.service.limiter.ClientIP(server.RemoteAddrFromContext(ctx), server.ForwardedForFromContext(ctx))
}

func (h *Handler) setup(ctx context.Context, input *SetupInputDTO) (*AuthSessionOutput, error) {
	res, err := h.service.Setup(ctx, SetupInput{
		SetupToken:  input.Body.SetupToken,
		Username:    input.Body.Username,
		Email:       input.Body.Email,
		DisplayName: input.Body.DisplayName,
		Password:    input.Body.Password,
		ClientIP:    h.clientIP(ctx),
	})
	if err != nil {
		return nil, h.mapError(ctx, err)
	}
	return h.sessionOutput(res), nil
}

func (h *Handler) login(ctx context.Context, input *LoginInputDTO) (*AuthSessionOutput, error) {
	oldCookieToken := server.WebSessionCookieFromContext(ctx)
	res, err := h.service.Login(ctx, LoginInput{
		Identifier: input.Body.Identifier,
		Password:   input.Body.Password,
		ClientType: input.Body.ClientType,
		Label:      input.Body.Label,
		ClientIP:   h.clientIP(ctx),
	}, oldCookieToken)
	if err != nil {
		return nil, h.mapError(ctx, err)
	}
	return h.sessionOutput(res), nil
}

func (h *Handler) register(ctx context.Context, input *RegisterInputDTO) (*AuthSessionOutput, error) {
	res, err := h.service.Register(ctx, RegisterInput{
		Username:    input.Body.Username,
		Email:       input.Body.Email,
		DisplayName: input.Body.DisplayName,
		Password:    input.Body.Password,
		InviteToken: input.Body.InviteToken,
		ClientType:  input.Body.ClientType,
		Label:       input.Body.Label,
		ClientIP:    h.clientIP(ctx),
		OldWebToken: server.WebSessionCookieFromContext(ctx),
	})
	if err != nil {
		return nil, h.mapError(ctx, err)
	}
	return h.sessionOutput(res), nil
}

func (h *Handler) logout(ctx context.Context, _ *struct{}) (*LogoutOutput, error) {
	p := authz.PrincipalFromContext(ctx)
	rawToken := server.AuthTokenFromContext(ctx)

	if err := h.service.Logout(ctx, p, rawToken); err != nil {
		return nil, h.mapError(ctx, err)
	}
	if p.SessionKind == clientTypeBearer {
		return &LogoutOutput{}, nil
	}
	return &LogoutOutput{
		SetCookie: server.ClearSessionCookie(h.allowInsecureCookies).String(),
	}, nil
}

func (h *Handler) confirmPasswordReset(ctx context.Context, input *ConfirmPasswordResetInputDTO) (*ConfirmPasswordResetOutput, error) {
	err := h.service.ConfirmPasswordReset(ctx, ConfirmResetInput{
		Token:       input.Body.Token,
		NewPassword: input.Body.NewPassword,
		ClientIP:    h.clientIP(ctx),
	})
	if err != nil {
		return nil, h.mapError(ctx, err)
	}
	return &ConfirmPasswordResetOutput{
		SetCookie: server.ClearSessionCookie(h.allowInsecureCookies).String(),
	}, nil
}

func (h *Handler) sessionOutput(res SessionResult) *AuthSessionOutput {
	out := &AuthSessionOutput{
		Body: toAuthSessionDTO(res),
	}
	if res.Kind == clientTypeWeb {
		out.SetCookie = server.BuildSessionCookie(res.Token, h.allowInsecureCookies, h.sessionTTL).String()
	}
	return out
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
	case errors.Is(err, authz.ErrForbidden):
		return apierr.New(http.StatusForbidden, "auth.forbidden", "Insufficient permissions.").WithRequestID(reqID)
	case errors.Is(err, ErrSetupUnavailable):
		return apierr.New(http.StatusNotFound, "not_found", "API endpoint not found.").WithRequestID(reqID)
	case errors.Is(err, ErrInvalidSetupToken):
		return apierr.New(http.StatusForbidden, "auth.invalid_setup_token", "Invalid setup token.").WithRequestID(reqID)
	case errors.Is(err, ErrInvalidCredentials):
		return apierr.New(http.StatusUnauthorized, "auth.invalid_credentials", "Invalid username/email or password.").WithRequestID(reqID)
	case errors.Is(err, ErrAccountDisabled):
		return apierr.New(http.StatusForbidden, "auth.account_disabled", "This account has been disabled.").WithRequestID(reqID)
	case errors.Is(err, ErrRegistrationClosed):
		return apierr.New(http.StatusForbidden, "auth.registration_closed", "Registration is closed.").WithRequestID(reqID)
	case errors.Is(err, ErrInvalidInvite):
		return apierr.New(http.StatusForbidden, "auth.invite_invalid", "Registration invite is invalid or expired.").WithRequestID(reqID)
	case errors.Is(err, ErrInvalidResetToken):
		return apierr.New(http.StatusForbidden, "auth.reset_token_invalid", "Password reset token is invalid or expired.").WithRequestID(reqID)
	case errors.Is(err, ErrUsernameTaken):
		return apierr.New(http.StatusConflict, "user.username_taken", "Username is already taken.").WithRequestID(reqID)
	case errors.Is(err, ErrEmailTaken):
		return apierr.New(http.StatusConflict, "user.email_taken", "Email is already registered.").WithRequestID(reqID)
	case errors.Is(err, ErrAuthBusy):
		apiErr := apierr.New(
			http.StatusServiceUnavailable,
			"service_unavailable",
			"Authentication service is temporarily busy.",
		).WithRequestID(reqID)
		return huma.ErrorWithHeaders(apiErr, http.Header{
			"Retry-After": {"2"},
		})
	default:
		if errors.Is(err, context.Canceled) {
			h.logger.DebugContext(ctx, "auth request canceled", slog.Any("error", err))
			return apierr.New(http.StatusRequestTimeout, "request.canceled", "Request canceled.").WithRequestID(reqID)
		}
		h.logger.ErrorContext(ctx, "auth handler failed", slog.Any("error", err))
		return apierr.New(http.StatusInternalServerError, "internal_error", http.StatusText(http.StatusInternalServerError)).WithRequestID(reqID)
	}
}
