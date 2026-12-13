// Package auth implements Momiji's local authentication, password hashing,
// first-run setup token verification, rate limiting, and session management.
package auth

import (
	"errors"
	"fmt"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/identity"
)

const (
	MaxUsernameRunes    = identity.MaxUsernameRunes
	MaxEmailBytes       = identity.MaxEmailBytes
	MaxDisplayNameRunes = identity.MaxDisplayNameRunes
	MinPasswordRunes    = identity.MinPasswordRunes
	MaxPasswordRunes    = identity.MaxPasswordRunes
	MaxPasswordBytes    = identity.MaxPasswordBytes
	MaxSessionLabelLen  = identity.MaxSessionLabelLen
)

var (
	// ErrSetupUnavailable indicates initial setup is disabled or already completed.
	ErrSetupUnavailable = errors.New("auth: setup unavailable")
	// ErrInvalidSetupToken indicates the supplied first-run setup token is invalid or burned.
	ErrInvalidSetupToken = errors.New("auth: invalid setup token")
	// ErrInvalidCredentials indicates the login identifier or password was incorrect.
	ErrInvalidCredentials = errors.New("auth: invalid credentials")
	// ErrAccountDisabled indicates the verified user account has been disabled by an admin.
	ErrAccountDisabled = errors.New("auth: account disabled")
	// ErrRegistrationClosed indicates self-registration is disabled.
	ErrRegistrationClosed = errors.New("auth: registration closed")
	// ErrInvalidInvite indicates the registration invite token is missing, invalid, expired, or exhausted.
	ErrInvalidInvite = errors.New("auth: invalid invite")
	// ErrInvalidResetToken indicates the password reset token is invalid, expired, revoked, or belongs to a disabled user.
	ErrInvalidResetToken = errors.New("auth: invalid reset token")
	// ErrUsernameTaken indicates another user already claims that normalized username.
	ErrUsernameTaken = errors.New("auth: username already taken")
	// ErrEmailTaken indicates another user already claims that normalized email.
	ErrEmailTaken = errors.New("auth: email already taken")
	// ErrAuthBusy indicates the Argon2id concurrency limiter timed out under load.
	ErrAuthBusy = identity.ErrPasswordHasherBusy
)

// RateLimitError indicates a rate limit was exceeded and includes retry delay seconds.
type RateLimitError struct {
	RetryAfterSeconds int
}

func (e *RateLimitError) Error() string {
	return fmt.Sprintf("auth: rate limit exceeded (retry after %ds)", e.RetryAfterSeconds)
}

// RetryAfter returns the minimum number of seconds the caller should wait before retrying.
func (e *RateLimitError) RetryAfter() int {
	return e.RetryAfterSeconds
}

// ValidationIssue describes a single domain field validation error.
type ValidationIssue = identity.ValidationIssue

// ValidationError collects one or more domain validation issues.
type ValidationError = identity.ValidationError

// Status describes public authentication and registration capabilities.
type Status struct {
	RegistrationMode  string
	SetupRequired     bool
	PublicLexiconRead bool
}

// AuthenticatedUser is the domain view of the signed-in account.
type AuthenticatedUser struct {
	ID                 string
	Username           string
	Email              string
	DisplayName        string
	GlobalRole         authz.GlobalRole
	MustChangePassword bool
	Capabilities       []authz.Capability
}

// SessionResult is returned when a login, setup, or registration creates a session.
type SessionResult struct {
	User        AuthenticatedUser
	Kind        string
	Token       string
	ExpiresAt   int64
	AccessToken string // Populated only for Kind == "bearer"
}

// SetupInput carries parameters for first-run admin account creation.
type SetupInput struct {
	SetupToken  string
	Username    string
	Email       string
	DisplayName string
	Password    string
	ClientIP    string
}

// LoginInput carries parameters for password authentication.
type LoginInput struct {
	Identifier string
	Password   string
	ClientType string
	Label      string
	ClientIP   string
}

// RegisterInput carries parameters for invite or open account registration.
type RegisterInput struct {
	Username    string
	Email       string
	DisplayName string
	Password    string
	InviteToken string
	ClientType  string
	Label       string
	ClientIP    string
	OldWebToken string
}

// ConfirmResetInput carries parameters for completing a single-use password reset.
type ConfirmResetInput struct {
	Token       string
	NewPassword string
	ClientIP    string
}

// NormalizeUsername trims, applies Unicode NFC, and returns (display, normalized) forms.
func NormalizeUsername(raw string) (display, normalized string) {
	return identity.NormalizeUsername(raw)
}

// NormalizeEmail trims, applies Unicode NFC, and returns (display, normalized) forms.
func NormalizeEmail(raw string) (display, normalized string) {
	return identity.NormalizeEmail(raw)
}

// NormalizeDisplayName trims, applies Unicode NFC, and cleans display name text.
func NormalizeDisplayName(raw string) string {
	return identity.NormalizeDisplayName(raw)
}

// ValidateUsername checks username length, whitespace, control/bidi characters, and absence of '@'.
func ValidateUsername(raw string) (display, normalized string, issue *ValidationIssue) {
	return identity.ValidateUsername(raw)
}

// ValidateOptionalEmail checks an optional email address (empty returns empty strings and nil issue).
func ValidateOptionalEmail(raw string) (display, normalized string, issue *ValidationIssue) {
	return identity.ValidateOptionalEmail(raw)
}

// ValidateDisplayName validates optional display name length and control/bidi safety.
func ValidateDisplayName(raw string) (string, *ValidationIssue) {
	return identity.ValidateDisplayName(raw)
}

// ValidatePasswordForCreate enforces minimum/maximum runes and byte length on new passwords.
func ValidatePasswordForCreate(field, password string) *ValidationIssue {
	return identity.ValidatePasswordForCreate(field, password)
}

// ValidatePasswordForLogin checks non-empty and byte upper bound without enforcing MinPasswordRunes.
func ValidatePasswordForLogin(field, password string) *ValidationIssue {
	return identity.ValidatePasswordForLogin(field, password)
}
