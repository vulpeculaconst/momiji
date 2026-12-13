// Package users implements self-service account management (/api/v1/me/*)
// and administrator user/invite management (/api/v1/admin/*).
package users

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/identity"
)

const (
	MaxUsernameRunes    = identity.MaxUsernameRunes
	MaxEmailBytes       = identity.MaxEmailBytes
	MaxDisplayNameRunes = identity.MaxDisplayNameRunes
	MinPasswordRunes    = identity.MinPasswordRunes
	MaxPasswordRunes    = identity.MaxPasswordRunes
	MaxPasswordBytes    = identity.MaxPasswordBytes
	MaxInviteNoteRunes  = 500
	maxInviteUses       = 1000
	defaultListLimit    = 20
	maxListLimit        = 100
	defaultInviteTTL    = 7 * 24 * time.Hour
)

var (
	// ErrUserNotFound indicates the target user public ID does not exist.
	ErrUserNotFound = errors.New("users: user not found")
	// ErrSessionNotFound indicates the target session public ID does not exist for the user.
	ErrSessionNotFound = errors.New("users: session not found")
	// ErrInviteNotFound indicates the target invite does not exist or is already revoked.
	ErrInviteNotFound = errors.New("users: invite not found")
	// ErrUsernameTaken indicates another user owns that normalized username.
	ErrUsernameTaken = errors.New("users: username already taken")
	// ErrEmailTaken indicates another user owns that normalized email.
	ErrEmailTaken = errors.New("users: email already taken")
	// ErrInvalidCurrentPassword indicates the caller's current password check failed.
	ErrInvalidCurrentPassword = errors.New("users: invalid current password")
	// ErrSelfModificationForbidden prevents an admin from demoting or disabling themselves via HTTP.
	ErrSelfModificationForbidden = errors.New("users: cannot demote or disable yourself")
	// ErrLastAdminProtected prevents removing or disabling the last active usable admin.
	ErrLastAdminProtected = errors.New("users: cannot remove or disable the last active admin")
	// ErrUserDisabled indicates an operation cannot target a disabled user (such as minting a reset link).
	ErrUserDisabled = errors.New("users: user account is disabled")
	// ErrAuthBusy indicates the Argon2id concurrency limiter timed out under load.
	ErrAuthBusy = identity.ErrPasswordHasherBusy
)

// RateLimitError indicates a rate limit was exceeded.
type RateLimitError struct {
	RetryAfterSeconds int
}

func (e *RateLimitError) Error() string {
	return fmt.Sprintf("users: rate limit exceeded (retry after %ds)", e.RetryAfterSeconds)
}

// ValidationIssue describes a single domain validation failure.
type ValidationIssue = identity.ValidationIssue

// ValidationError collects one or more domain validation failures.
type ValidationError = identity.ValidationError

// PasswordHasher verifies and hashes passwords outside SQLite write transactions.
type PasswordHasher interface {
	Hash(ctx context.Context, password string) (string, error)
	Verify(ctx context.Context, encodedHash, password string) (bool, error)
}

// SessionRotator issues a fresh session and revokes all other sessions inside an existing SQLite write transaction.
type SessionRotator interface {
	ReplaceAllSessionsTx(
		ctx context.Context,
		q *sqlcgen.Queries,
		userID int64,
		kind string,
		label string,
	) (rawToken string, newSessionID int64, newSessionPublicID string, expiresAt int64, err error)
}

// PasswordChangeLimiter rate-limits self-service password changes per user.
type PasswordChangeLimiter interface {
	AllowPasswordChange(userPublicID string) error
}

// Profile is the self-service user profile view.
type Profile struct {
	ID                 string
	Username           string
	Email              string
	EmailVerifiedAt    *time.Time
	DisplayName        string
	GlobalRole         authz.GlobalRole
	MustChangePassword bool
	Capabilities       []authz.Capability
	LastLoginAt        *time.Time
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

// SessionInfo describes an active session for GET /api/v1/me/sessions.
type SessionInfo struct {
	ID            string
	Kind          string
	AuthMethod    string
	Label         string
	CreatedAt     time.Time
	LastSeenAt    time.Time
	IdleExpiresAt time.Time
	ExpiresAt     time.Time
	Current       bool
}

// RotatedSession is returned after POST /api/v1/me/password.
type RotatedSession struct {
	Profile     Profile
	Kind        string
	Token       string
	AccessToken string
	ExpiresAt   time.Time
}

// AdminUser describes a user account for admin views and CLI output.
type AdminUser struct {
	ID                 string
	Username           string
	Email              string
	EmailVerifiedAt    *time.Time
	DisplayName        string
	GlobalRole         authz.GlobalRole
	MustChangePassword bool
	DisabledAt         *time.Time
	LastLoginAt        *time.Time
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

// ListUsersFilter configures cursor-paginated admin user queries.
type ListUsersFilter struct {
	Query  string
	Role   string
	Status string
	Cursor string
	Limit  int
}

// ListUsersResult returns paginated AdminUser rows and total count.
type ListUsersResult struct {
	Items      []AdminUser
	Total      int
	NextCursor string
}

// GeneratedTokenLink represents a one-time reset or invite token and formatted paths.
type GeneratedTokenLink struct {
	Token     string
	Path      string
	URL       string
	ExpiresAt *time.Time
}

// AdminCreateUserInput creates a new user via Admin API or CLI.
type AdminCreateUserInput struct {
	Username              string
	Email                 string
	DisplayName           string
	GlobalRole            authz.GlobalRole
	Password              string
	MustChangePassword    bool
	GenerateResetLink     bool
	ResetLinkTTL          *time.Duration
	ResetSource           string // "admin_ui" or "cli"
	PublicBaseURLOverride string
}

// AdminCreateUserResult returns the created user and any one-time reset link.
type AdminCreateUserResult struct {
	User      AdminUser
	ResetLink *GeneratedTokenLink
}

// AdminPatchUserInput models partial admin edits to a user account.
type AdminPatchUserInput struct {
	HasGlobalRole         bool
	GlobalRole            authz.GlobalRole
	HasDisabled           bool
	Disabled              bool
	HasMustChangePassword bool
	MustChangePassword    bool
	HasDisplayName        bool
	DisplayName           string
	HasEmail              bool
	EmailSetNull          bool
	Email                 string
}

// Invite describes a registration invite record.
type Invite struct {
	ID                string
	GrantedRole       authz.GlobalRole
	Note              string
	MaxUses           *int
	UseCount          int
	ExpiresAt         *time.Time
	RevokedAt         *time.Time
	CreatedByUserID   string
	CreatedByUsername string
	CreatedAt         time.Time
}

// CreateInviteInput creates a registration invite.
type CreateInviteInput struct {
	GrantedRole authz.GlobalRole
	Note        string
	MaxUses     *int
	TTL         *time.Duration
	NoExpiry    bool
}

// CreateInviteResult returns the created invite metadata and one-time link.
type CreateInviteResult struct {
	Invite Invite
	Link   GeneratedTokenLink
}

// AdminConfig exposes read-only administrative TTL bounds and registration policy defaults.
type AdminConfig struct {
	ResetLinkDefaultTTL time.Duration
	ResetLinkMaxTTL     time.Duration
	InviteDefaultTTL    time.Duration
	RegistrationMode    string
}
