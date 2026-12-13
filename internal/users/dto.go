package users

import (
	"time"

	"github.com/vulpeculaconst/momiji/internal/server"
)

// MeProfileDTO describes the caller's own profile and capabilities.
type MeProfileDTO struct {
	ID                 string     `json:"id" doc:"Opaque user public ID"`
	Username           string     `json:"username" doc:"Display username"`
	Email              string     `json:"email,omitempty" doc:"Optional email address"`
	EmailVerifiedAt    *time.Time `json:"emailVerifiedAt,omitempty" doc:"Timestamp when email was verified"`
	DisplayName        string     `json:"displayName" doc:"Optional display name"`
	GlobalRole         string     `json:"globalRole" enum:"user,curator,admin" doc:"Global role"`
	MustChangePassword bool       `json:"mustChangePassword" doc:"Whether password rotation is required"`
	Capabilities       []string   `json:"capabilities" nullable:"false" doc:"Effective UI capabilities"`
	LastLoginAt        *time.Time `json:"lastLoginAt,omitempty" doc:"Timestamp of most recent login"`
	CreatedAt          time.Time  `json:"createdAt" doc:"Account creation timestamp"`
	UpdatedAt          time.Time  `json:"updatedAt" doc:"Account last update timestamp"`
}

// MeProfileOutput wraps GET/PATCH /api/v1/me.
type MeProfileOutput struct {
	Body MeProfileDTO
}

// PatchMeInputDTO wraps PATCH /api/v1/me.
type PatchMeInputDTO struct {
	Body struct {
		DisplayName server.PatchValue[string] `json:"displayName,omitzero" maxLength:"120" doc:"Optional display name"`
		Email       server.Optional[string]   `json:"email,omitzero" maxLength:"254" doc:"Optional email address (null clears)"`
	}
}

// ChangePasswordInputDTO wraps POST /api/v1/me/password.
type ChangePasswordInputDTO struct {
	Body struct {
		CurrentPassword string `json:"currentPassword" minLength:"1" maxLength:"512" doc:"Current account password"`
		NewPassword     string `json:"newPassword" minLength:"12" maxLength:"128" doc:"New account password"`
	}
}

// ChangePasswordDTO returns the updated profile and rotated session details.
type ChangePasswordDTO struct {
	User        MeProfileDTO `json:"user" doc:"Updated user profile"`
	AccessToken string       `json:"accessToken,omitempty" doc:"Rotated bearer token when using bearer auth"`
	ExpiresAt   time.Time    `json:"expiresAt" doc:"New session expiration timestamp"`
}

// ChangePasswordOutput wraps POST /api/v1/me/password with optional Set-Cookie header.
type ChangePasswordOutput struct {
	SetCookie string `header:"Set-Cookie"`
	Body      ChangePasswordDTO
}

// SessionDTO describes an active session for the current user.
type SessionDTO struct {
	ID            string    `json:"id" doc:"Opaque session public ID"`
	Kind          string    `json:"kind" enum:"web,bearer" doc:"Session transport kind"`
	AuthMethod    string    `json:"authMethod" doc:"Authentication method used to create the session"`
	Label         string    `json:"label" doc:"Optional client label"`
	CreatedAt     time.Time `json:"createdAt" doc:"Session creation timestamp"`
	LastSeenAt    time.Time `json:"lastSeenAt" doc:"Most recent activity timestamp"`
	IdleExpiresAt time.Time `json:"idleExpiresAt" doc:"Sliding idle expiration timestamp"`
	ExpiresAt     time.Time `json:"expiresAt" doc:"Absolute expiration timestamp"`
	Current       bool      `json:"current" doc:"Whether this session is the caller's active session"`
}

// ListSessionsOutput wraps GET /api/v1/me/sessions.
type ListSessionsOutput struct {
	Body struct {
		Items []SessionDTO `json:"items" nullable:"false" doc:"Active user sessions"`
		Total int          `json:"total" doc:"Total active sessions returned"`
	}
}

// DeleteSessionInputDTO identifies a session to revoke.
type DeleteSessionInputDTO struct {
	SessionID string `path:"sessionId" doc:"Opaque session public ID"`
}

// AdminUserDTO describes a user account for administrators.
type AdminUserDTO struct {
	ID                 string     `json:"id" doc:"Opaque user public ID"`
	Username           string     `json:"username" doc:"Display username"`
	Email              string     `json:"email,omitempty" doc:"Optional email address"`
	EmailVerifiedAt    *time.Time `json:"emailVerifiedAt,omitempty" doc:"Timestamp when email was verified"`
	DisplayName        string     `json:"displayName" doc:"Optional display name"`
	GlobalRole         string     `json:"globalRole" enum:"user,curator,admin" doc:"Global role"`
	MustChangePassword bool       `json:"mustChangePassword" doc:"Whether password change is required on next login"`
	DisabledAt         *time.Time `json:"disabledAt,omitempty" doc:"Timestamp when the account was disabled"`
	LastLoginAt        *time.Time `json:"lastLoginAt,omitempty" doc:"Timestamp of last login"`
	CreatedAt          time.Time  `json:"createdAt" doc:"Creation timestamp"`
	UpdatedAt          time.Time  `json:"updatedAt" doc:"Last update timestamp"`
}

// ListAdminUsersInputDTO filters admin user listings.
type ListAdminUsersInputDTO struct {
	Q      string `query:"q" maxLength:"128" doc:"Search username, display name, or email"`
	Role   string `query:"role" enum:"user,curator,admin," doc:"Optional global role filter"`
	Status string `query:"status" enum:"active,disabled," doc:"Optional account status filter"`
	Cursor string `query:"cursor" maxLength:"64" doc:"Cursor from previous page"`
	Limit  int    `query:"limit" minimum:"1" maximum:"100" default:"20" doc:"Page size (default 20, max 100)"`
}

// ListAdminUsersOutput wraps GET /api/v1/admin/users.
type ListAdminUsersOutput struct {
	Body struct {
		Items      []AdminUserDTO `json:"items" nullable:"false" doc:"Matching user accounts"`
		Total      int            `json:"total" doc:"Total matching users"`
		NextCursor string         `json:"nextCursor,omitempty" doc:"Cursor for next page"`
	}
}

// AdminCreateUserInputDTO wraps POST /api/v1/admin/users.
type AdminCreateUserInputDTO struct {
	Body struct {
		Username            string `json:"username" minLength:"1" maxLength:"64" doc:"Unique username"`
		Email               string `json:"email,omitempty" maxLength:"254" doc:"Optional email address"`
		DisplayName         string `json:"displayName,omitempty" maxLength:"120" doc:"Optional display name"`
		GlobalRole          string `json:"globalRole,omitempty" enum:"user,curator,admin" doc:"Global role (default user)"`
		Password            string `json:"password,omitempty" maxLength:"128" doc:"Initial temporary password (mutually exclusive with generateResetLink)"`
		MustChangePassword  bool   `json:"mustChangePassword,omitempty" doc:"Require password rotation on next login"`
		GenerateResetLink   bool   `json:"generateResetLink,omitempty" doc:"Generate a one-time reset link instead of setting a password"`
		ResetLinkTTLSeconds *int64 `json:"resetLinkTtlSeconds,omitempty" minimum:"1" doc:"Optional reset link lifetime override in seconds"`
	}
}

// GeneratedTokenLinkDTO carries a one-time token and its fragment path/URL.
type GeneratedTokenLinkDTO struct {
	Token     string     `json:"token" doc:"One-time secret token (shown only once)"`
	Path      string     `json:"path" doc:"Relative SPA fragment path"`
	URL       string     `json:"url,omitempty" doc:"Full URL when MOMIJI_PUBLIC_BASE_URL is configured"`
	ExpiresAt *time.Time `json:"expiresAt,omitempty" doc:"Token expiration timestamp"`
}

// AdminCreateUserOutput wraps 201 Created for POST /api/v1/admin/users.
type AdminCreateUserOutput struct {
	Location string `header:"Location"`
	Body     struct {
		User      AdminUserDTO           `json:"user" doc:"Created user account"`
		ResetLink *GeneratedTokenLinkDTO `json:"resetLink,omitempty" doc:"One-time reset link when generateResetLink was true"`
	}
}

// AdminUserPathInput identifies a user by public ID.
type AdminUserPathInput struct {
	UserID string `path:"userId" doc:"Opaque user public ID"`
}

// AdminUserOutput wraps GET/PATCH /api/v1/admin/users/{userId}.
type AdminUserOutput struct {
	Body AdminUserDTO
}

// AdminPatchUserInputDTO wraps PATCH /api/v1/admin/users/{userId}.
type AdminPatchUserInputDTO struct {
	UserID string `path:"userId" doc:"Opaque user public ID"`
	Body   struct {
		GlobalRole         server.PatchValue[string] `json:"globalRole,omitzero" enum:"user,curator,admin" doc:"Updated global role (user, curator, admin)"`
		Disabled           server.PatchValue[bool]   `json:"disabled,omitzero" doc:"Disable or re-enable account"`
		MustChangePassword server.PatchValue[bool]   `json:"mustChangePassword,omitzero" doc:"Force or clear password rotation requirement"`
		DisplayName        server.PatchValue[string] `json:"displayName,omitzero" maxLength:"120" doc:"Updated display name"`
		Email              server.Optional[string]   `json:"email,omitzero" maxLength:"254" doc:"Updated email address (null clears)"`
	}
}

// CreateResetLinkInputDTO wraps POST /api/v1/admin/users/{userId}/reset-link.
type CreateResetLinkInputDTO struct {
	UserID string `path:"userId" doc:"Opaque user public ID"`
	Body   struct {
		TTLSeconds *int64 `json:"ttlSeconds,omitempty" minimum:"1" doc:"Optional lifetime override in seconds (clamped to server max)"`
	}
}

// CreateResetLinkOutput wraps 201 Created for reset-link minting.
type CreateResetLinkOutput struct {
	Body GeneratedTokenLinkDTO
}

// InviteDTO describes a registration invite record.
type InviteDTO struct {
	ID                string     `json:"id" doc:"Opaque invite public ID"`
	Role              string     `json:"role" enum:"user,curator" doc:"Role granted on registration"`
	Note              string     `json:"note" doc:"Optional admin note"`
	MaxUses           *int       `json:"maxUses,omitempty" doc:"Maximum allowed registrations"`
	UseCount          int        `json:"useCount" doc:"Completed registrations using this invite"`
	ExpiresAt         *time.Time `json:"expiresAt,omitempty" doc:"Expiration timestamp"`
	RevokedAt         *time.Time `json:"revokedAt,omitempty" doc:"Revocation timestamp"`
	CreatedByUserID   string     `json:"createdByUserId,omitempty" doc:"Creator user public ID"`
	CreatedByUsername string     `json:"createdByUsername,omitempty" doc:"Creator username"`
	CreatedAt         time.Time  `json:"createdAt" doc:"Creation timestamp"`
}

// ListInvitesInputDTO queries invites.
type ListInvitesInputDTO struct {
	Limit int `query:"limit" minimum:"1" maximum:"100" default:"20" doc:"Maximum invites to return"`
}

// ListInvitesOutput wraps GET /api/v1/admin/invites.
type ListInvitesOutput struct {
	Body struct {
		Items []InviteDTO `json:"items" nullable:"false" doc:"Registration invites"`
		Total int         `json:"total" doc:"Total registration invites"`
	}
}

// CreateInviteInputDTO wraps POST /api/v1/admin/invites.
type CreateInviteInputDTO struct {
	Body struct {
		Role             string `json:"role,omitempty" enum:"user,curator" doc:"Role granted to registered user (default user)"`
		MaxUses          *int   `json:"maxUses,omitempty" minimum:"1" maximum:"1000" doc:"Maximum uses (default 1)"`
		ExpiresInSeconds *int64 `json:"expiresInSeconds,omitempty" minimum:"60" doc:"Lifetime in seconds (defaults to configured invite TTL)"`
		NoExpiry         bool   `json:"noExpiry,omitempty" doc:"If true, invite does not expire"`
		Note             string `json:"note,omitempty" maxLength:"500" doc:"Optional admin note"`
	}
}

// CreateInviteOutput wraps 201 Created for POST /api/v1/admin/invites.
type CreateInviteOutput struct {
	Location string `header:"Location"`
	Body     struct {
		Invite InviteDTO             `json:"invite" doc:"Created invite metadata"`
		Link   GeneratedTokenLinkDTO `json:"link" doc:"One-time invite link"`
	}
}

// InvitePathInput identifies an invite by public ID.
type InvitePathInput struct {
	InviteID string `path:"inviteId" doc:"Opaque invite public ID"`
}

// AdminConfigDTO describes read-only administrative TTL bounds and registration policy defaults.
type AdminConfigDTO struct {
	ResetLinkDefaultTTLSeconds int64  `json:"resetLinkDefaultTtlSeconds" doc:"Default password reset link lifetime in seconds"`
	ResetLinkMaxTTLSeconds     int64  `json:"resetLinkMaxTtlSeconds" doc:"Maximum allowed password reset link lifetime in seconds"`
	InviteDefaultTTLSeconds    int64  `json:"inviteDefaultTtlSeconds" doc:"Default registration invite lifetime in seconds"`
	RegistrationMode           string `json:"registrationMode" enum:"closed,invite,open" doc:"Current self-registration policy"`
}

// AdminConfigOutput wraps GET /api/v1/admin/config.
type AdminConfigOutput struct {
	Body AdminConfigDTO
}

func toMeProfileDTO(p Profile) MeProfileDTO {
	caps := make([]string, 0, len(p.Capabilities))
	for _, c := range p.Capabilities {
		caps = append(caps, string(c))
	}
	return MeProfileDTO{
		ID:                 p.ID,
		Username:           p.Username,
		Email:              p.Email,
		EmailVerifiedAt:    p.EmailVerifiedAt,
		DisplayName:        p.DisplayName,
		GlobalRole:         string(p.GlobalRole),
		MustChangePassword: p.MustChangePassword,
		Capabilities:       caps,
		LastLoginAt:        p.LastLoginAt,
		CreatedAt:          p.CreatedAt,
		UpdatedAt:          p.UpdatedAt,
	}
}

// ToAdminUserDTO converts a domain AdminUser to its camelCase AdminUserDTO wire representation.
func ToAdminUserDTO(u AdminUser) AdminUserDTO {
	return toAdminUserDTO(u)
}

func toAdminUserDTO(u AdminUser) AdminUserDTO {
	return AdminUserDTO{
		ID:                 u.ID,
		Username:           u.Username,
		Email:              u.Email,
		EmailVerifiedAt:    u.EmailVerifiedAt,
		DisplayName:        u.DisplayName,
		GlobalRole:         string(u.GlobalRole),
		MustChangePassword: u.MustChangePassword,
		DisabledAt:         u.DisabledAt,
		LastLoginAt:        u.LastLoginAt,
		CreatedAt:          u.CreatedAt,
		UpdatedAt:          u.UpdatedAt,
	}
}

func toTokenLinkDTO(l GeneratedTokenLink) GeneratedTokenLinkDTO {
	return GeneratedTokenLinkDTO(l)
}

func toInviteDTO(inv Invite) InviteDTO {
	return InviteDTO{
		ID:                inv.ID,
		Role:              string(inv.GrantedRole),
		Note:              inv.Note,
		MaxUses:           inv.MaxUses,
		UseCount:          inv.UseCount,
		ExpiresAt:         inv.ExpiresAt,
		RevokedAt:         inv.RevokedAt,
		CreatedByUserID:   inv.CreatedByUserID,
		CreatedByUsername: inv.CreatedByUsername,
		CreatedAt:         inv.CreatedAt,
	}
}
