// Package authz defines Momiji's pure-Go authorization principals, roles,
// capabilities, and policy predicates.
package authz

import (
	"errors"
	"fmt"

	"github.com/vulpeculaconst/momiji/internal/db"
)

// GlobalRole identifies a user's instance-wide privilege tier.
type GlobalRole string

const (
	RoleUser    GlobalRole = "user"
	RoleCurator GlobalRole = "curator"
	RoleAdmin   GlobalRole = "admin"
)

// ParseGlobalRole parses and validates a global role string.
func ParseGlobalRole(s string) (GlobalRole, error) {
	r := GlobalRole(s)
	if !r.Valid() {
		return "", fmt.Errorf("authz: invalid global role %q", s)
	}
	return r, nil
}

// Valid reports whether r is a supported global role.
func (r GlobalRole) Valid() bool {
	switch r {
	case RoleUser, RoleCurator, RoleAdmin:
		return true
	default:
		return false
	}
}

// Capability names a coarse-grained UI/API action granted to a principal.
type Capability string

const (
	CapLexiconRead        Capability = "lexicon.read"
	CapLexiconWrite       Capability = "lexicon.write"
	CapLexiconSync        Capability = "lexicon.sync"
	CapCollectionsPublish Capability = "collections.publish"
	CapJobsRead           Capability = "jobs.read"
	CapJobsCancel         Capability = "jobs.cancel"
	CapAdminUsers         Capability = "admin.users"
	CapAdminInvites       Capability = "admin.invites"
)

var (
	// ErrUnauthenticated indicates the request has no valid authenticated session or token.
	ErrUnauthenticated = errors.New("authz: unauthenticated")
	// ErrForbidden indicates the authenticated principal lacks permission for the operation.
	ErrForbidden = errors.New("authz: forbidden")
	// ErrPasswordChangeRequired indicates the user must rotate their password before accessing the API.
	ErrPasswordChangeRequired = errors.New("authz: password change required")
	// ErrNotFound indicates the resource does not exist or is concealed from the caller (404 concealment).
	ErrNotFound = errors.New("authz: not found")
	// ErrNotRootCollection indicates the requested operation is valid only on a root collection, not a child unit.
	ErrNotRootCollection = errors.New("authz: operation requires root collection")
)

// Principal represents the caller identity for HTTP requests, CLI operations, and background jobs.
type Principal struct {
	UserID             db.UserID
	PublicID           string
	SessionID          int64
	SessionPublicID    string
	SessionKind        string
	GlobalRole         GlobalRole
	MustChangePassword bool
	IsAuthenticated    bool
	IsSystem           bool
	SystemName         string
}

// Anonymous returns an unauthenticated caller principal.
func Anonymous() Principal {
	return Principal{}
}

// System returns an internal system/CLI caller principal with full canonical & job privileges.
func System(name string) Principal {
	return Principal{
		IsSystem:   true,
		SystemName: name,
	}
}

// Authenticated constructs an authenticated user Principal.
func Authenticated(
	userID db.UserID,
	publicID string,
	sessionID int64,
	sessionPublicID string,
	sessionKind string,
	role GlobalRole,
	mustChangePassword bool,
) (Principal, error) {
	if !userID.Valid() {
		return Principal{}, fmt.Errorf("authz: %w", db.ErrInvalidUserID)
	}
	if publicID == "" {
		return Principal{}, errors.New("authz: empty user public_id")
	}
	if !role.Valid() {
		return Principal{}, fmt.Errorf("authz: invalid global role %q", role)
	}
	return Principal{
		UserID:             userID,
		PublicID:           publicID,
		SessionID:          sessionID,
		SessionPublicID:    sessionPublicID,
		SessionKind:        sessionKind,
		GlobalRole:         role,
		MustChangePassword: mustChangePassword,
		IsAuthenticated:    true,
	}, nil
}
