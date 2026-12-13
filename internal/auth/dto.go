package auth

import "time"

// AuthStatusDTO describes public instance auth capabilities.
type AuthStatusDTO struct {
	RegistrationMode  string `json:"registrationMode" enum:"closed,invite,open" doc:"Current self-registration policy"`
	SetupRequired     bool   `json:"setupRequired" doc:"Whether initial admin setup is currently required and enabled"`
	PublicLexiconRead bool   `json:"publicLexiconRead" doc:"Whether unauthenticated canonical lexicon reads are permitted"`
}

// AuthenticatedUserDTO describes the signed-in user and effective UI capabilities.
type AuthenticatedUserDTO struct {
	ID                 string   `json:"id" doc:"Opaque user public ID"`
	Username           string   `json:"username" doc:"Display username"`
	Email              string   `json:"email,omitempty" doc:"Optional account email"`
	DisplayName        string   `json:"displayName" doc:"Optional user display name"`
	GlobalRole         string   `json:"globalRole" enum:"user,curator,admin" doc:"Global privilege tier"`
	MustChangePassword bool     `json:"mustChangePassword" doc:"Whether the user must set a new password before normal API use"`
	Capabilities       []string `json:"capabilities" nullable:"false" doc:"Effective capability keys for UI rendering"`
}

// AuthSessionDTO is returned after setup, login, or registration.
type AuthSessionDTO struct {
	User        AuthenticatedUserDTO `json:"user" doc:"Authenticated user details"`
	AccessToken string               `json:"accessToken,omitempty" doc:"Opaque bearer token (returned only when clientType is bearer)"`
	ExpiresAt   time.Time            `json:"expiresAt" doc:"Session absolute expiration time (UTC)"`
}

// AuthStatusOutput wraps GET /api/v1/auth/status.
type AuthStatusOutput struct {
	Body AuthStatusDTO
}

// SetupInputDTO is the request payload for POST /api/v1/auth/setup.
type SetupInputDTO struct {
	Body struct {
		SetupToken  string `json:"setupToken" minLength:"1" maxLength:"256" doc:"One-time bootstrap token printed at startup or set via MOMIJI_SETUP_TOKEN"`
		Username    string `json:"username" minLength:"1" maxLength:"64" doc:"Initial admin username"`
		Email       string `json:"email,omitempty" maxLength:"254" doc:"Optional email address"`
		DisplayName string `json:"displayName,omitempty" maxLength:"120" doc:"Optional display name"`
		Password    string `json:"password" minLength:"12" maxLength:"128" doc:"Initial admin password"`
	}
}

// LoginInputDTO is the request payload for POST /api/v1/auth/login.
type LoginInputDTO struct {
	Body struct {
		Identifier string `json:"identifier" minLength:"1" maxLength:"254" doc:"Username or email address"`
		Password   string `json:"password" minLength:"1" maxLength:"512" doc:"Account password"`
		ClientType string `json:"clientType,omitempty" enum:"web,bearer" doc:"Session transport type (web cookie default, or bearer)"`
		Label      string `json:"label,omitempty" maxLength:"200" doc:"Optional device or client label"`
	}
}

// RegisterInputDTO is the request payload for POST /api/v1/auth/register.
type RegisterInputDTO struct {
	Body struct {
		Username    string `json:"username" minLength:"1" maxLength:"64" doc:"Desired username"`
		Email       string `json:"email,omitempty" maxLength:"254" doc:"Optional email address"`
		DisplayName string `json:"displayName,omitempty" maxLength:"120" doc:"Optional display name"`
		Password    string `json:"password" minLength:"12" maxLength:"128" doc:"Account password"`
		InviteToken string `json:"inviteToken,omitempty" maxLength:"256" doc:"Registration invite token when invite mode is active"`
		ClientType  string `json:"clientType,omitempty" enum:"web,bearer" doc:"Session transport type (web cookie default, or bearer)"`
		Label       string `json:"label,omitempty" maxLength:"200" doc:"Optional device or client label"`
	}
}

// AuthSessionOutput wraps session-issuing responses with optional Set-Cookie header.
type AuthSessionOutput struct {
	SetCookie string `header:"Set-Cookie"`
	Body      AuthSessionDTO
}

// LogoutOutput clears any active web session cookie.
type LogoutOutput struct {
	SetCookie string `header:"Set-Cookie"`
}

// ConfirmPasswordResetInputDTO is the request payload for POST /api/v1/auth/password-reset/confirm.
type ConfirmPasswordResetInputDTO struct {
	Body struct {
		Token       string `json:"token" minLength:"1" maxLength:"256" doc:"Single-use password reset token"`
		NewPassword string `json:"newPassword" minLength:"12" maxLength:"128" doc:"New account password"`
	}
}

// ConfirmPasswordResetOutput clears any stale web session cookie.
type ConfirmPasswordResetOutput struct {
	SetCookie string `header:"Set-Cookie"`
}

func toAuthSessionDTO(res SessionResult) AuthSessionDTO {
	caps := make([]string, 0, len(res.User.Capabilities))
	for _, c := range res.User.Capabilities {
		caps = append(caps, string(c))
	}
	return AuthSessionDTO{
		User: AuthenticatedUserDTO{
			ID:                 res.User.ID,
			Username:           res.User.Username,
			Email:              res.User.Email,
			DisplayName:        res.User.DisplayName,
			GlobalRole:         string(res.User.GlobalRole),
			MustChangePassword: res.User.MustChangePassword,
			Capabilities:       caps,
		},
		AccessToken: res.AccessToken,
		ExpiresAt:   time.Unix(res.ExpiresAt, 0).UTC(),
	}
}
