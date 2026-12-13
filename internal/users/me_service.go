package users

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/config"
	"github.com/vulpeculaconst/momiji/internal/db"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/identity"
	"github.com/vulpeculaconst/momiji/pkg/publicid"
)

// Service implements self-service account management (/me/*) and admin user/invite management (/admin/*).
type Service struct {
	db            *db.DB
	hasher        PasswordHasher
	sessions      SessionRotator
	pwLimiter     PasswordChangeLimiter
	cfg           config.AuthConfig
	enableJobsAPI bool
	logger        *slog.Logger
	nowFn         func() time.Time
}

// NewService constructs a users Service.
func NewService(
	database *db.DB,
	hasher PasswordHasher,
	sessions SessionRotator,
	pwLimiter PasswordChangeLimiter,
	cfg config.AuthConfig,
	enableJobsAPI bool,
	logger *slog.Logger,
) *Service {
	return &Service{
		db:            database,
		hasher:        hasher,
		sessions:      sessions,
		pwLimiter:     pwLimiter,
		cfg:           cfg,
		enableJobsAPI: enableJobsAPI,
		logger:        logger,
		nowFn:         time.Now,
	}
}

// GetMe returns the authenticated user's profile (allowed even when mustChangePassword is true).
func (s *Service) GetMe(ctx context.Context, actor authz.Principal) (Profile, error) {
	if err := authz.RequireAuthenticatedAllowPasswordChange(actor); err != nil {
		return Profile{}, err
	}
	row, err := s.db.ReadQueries().GetOwnProfile(ctx, actor.UserID.Int64())
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Profile{}, authz.ErrUnauthenticated
		}
		return Profile{}, fmt.Errorf("users: get own profile: %w", err)
	}
	return profileFromRow(row, actor, s.enableJobsAPI), nil
}

// PatchMe updates the authenticated user's display name and/or email.
func (s *Service) PatchMe(
	ctx context.Context,
	actor authz.Principal,
	hasDisplayName bool,
	displayName string,
	hasEmail bool,
	emailNull bool,
	email string,
) (Profile, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return Profile{}, err
	}
	if !hasDisplayName && !hasEmail {
		return s.GetMe(ctx, actor)
	}

	cur, err := s.db.ReadQueries().GetOwnProfile(ctx, actor.UserID.Int64())
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Profile{}, authz.ErrUnauthenticated
		}
		return Profile{}, fmt.Errorf("users: load own profile: %w", err)
	}

	nextDisplay := cur.DisplayName
	nextEmail := cur.Email
	var nextEmailNorm sql.NullString
	if cur.Email.Valid {
		_, normVal := identity.NormalizeEmail(cur.Email.String)
		nextEmailNorm = sql.NullString{String: normVal, Valid: normVal != ""}
	}
	nextEmailVerified := cur.EmailVerifiedAt

	var issues []ValidationIssue
	if hasDisplayName {
		clean, iss := identity.ValidateDisplayName(displayName)
		if iss != nil {
			issues = append(issues, *iss)
		} else {
			nextDisplay = clean
		}
	}
	if hasEmail {
		if emailNull || strings.TrimSpace(email) == "" {
			if cur.Email.Valid {
				nextEmailVerified = sql.NullInt64{}
			}
			nextEmail = sql.NullString{}
			nextEmailNorm = sql.NullString{}
		} else {
			dispEmail, normEmail, iss := identity.ValidateOptionalEmail(email)
			if iss != nil {
				issues = append(issues, *iss)
			} else {
				if !nextEmailNorm.Valid || nextEmailNorm.String != normEmail {
					nextEmailVerified = sql.NullInt64{}
				}
				nextEmail = sql.NullString{String: dispEmail, Valid: true}
				nextEmailNorm = sql.NullString{String: normEmail, Valid: true}
			}
		}
	}
	if len(issues) > 0 {
		return Profile{}, &ValidationError{Issues: issues}
	}

	now := s.nowFn().Unix()
	rows, err := s.db.WriteQueries().UpdateOwnProfile(ctx, sqlcgen.UpdateOwnProfileParams{
		DisplayName:     nextDisplay,
		Email:           nextEmail,
		EmailNorm:       nextEmailNorm,
		EmailVerifiedAt: nextEmailVerified,
		UpdatedAt:       now,
		ID:              actor.UserID.Int64(),
	})
	if err != nil {
		return Profile{}, mapUniqueConstraintErr(err)
	}
	if rows == 0 {
		return Profile{}, authz.ErrUnauthenticated
	}
	return s.GetMe(ctx, actor)
}

// ChangeOwnPassword verifies currentPassword, sets newPassword, clears must_change_password,
// rotates the current session, and revokes all other sessions.
func (s *Service) ChangeOwnPassword(
	ctx context.Context,
	actor authz.Principal,
	currentPassword string,
	newPassword string,
) (RotatedSession, error) {
	if err := authz.RequireAuthenticatedAllowPasswordChange(actor); err != nil {
		return RotatedSession{}, err
	}
	if s.pwLimiter != nil {
		if err := s.pwLimiter.AllowPasswordChange(actor.PublicID); err != nil {
			return RotatedSession{}, err
		}
	}

	var issues []ValidationIssue
	if len(currentPassword) == 0 {
		issues = append(issues, ValidationIssue{Field: "currentPassword", Code: "auth.password.required"})
	} else if len(currentPassword) > MaxPasswordBytes {
		issues = append(issues, ValidationIssue{
			Field:  "currentPassword",
			Code:   "auth.password.too_long",
			Params: map[string]any{"max": MaxPasswordRunes},
		})
	}
	if pwIssue := identity.ValidatePasswordForCreate("newPassword", newPassword); pwIssue != nil {
		issues = append(issues, *pwIssue)
	}
	if len(issues) > 0 {
		return RotatedSession{}, &ValidationError{Issues: issues}
	}

	pwRow, err := s.db.ReadQueries().GetOwnPasswordHash(ctx, actor.UserID.Int64())
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return RotatedSession{}, authz.ErrUnauthenticated
		}
		return RotatedSession{}, fmt.Errorf("users: load own password hash: %w", err)
	}
	if !pwRow.Valid {
		return RotatedSession{}, ErrInvalidCurrentPassword
	}

	ok, err := s.hasher.Verify(ctx, pwRow.String, currentPassword)
	if err != nil {
		return RotatedSession{}, err
	}
	if !ok {
		return RotatedSession{}, ErrInvalidCurrentPassword
	}

	newHash, err := s.hasher.Hash(ctx, newPassword)
	if err != nil {
		return RotatedSession{}, err
	}

	now := s.nowFn().Unix()
	sessionKind := actor.SessionKind
	if sessionKind == "" {
		sessionKind = "web"
	}

	var (
		rawToken  string
		expiresAt int64
		profile   sqlcgen.GetOwnProfileRow
	)

	err = s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		rows, err := q.UpdateOwnPassword(ctx, sqlcgen.UpdateOwnPasswordParams{
			PasswordHash:      sql.NullString{String: newHash, Valid: true},
			PasswordUpdatedAt: sql.NullInt64{Int64: now, Valid: true},
			UpdatedAt:         now,
			ID:                actor.UserID.Int64(),
		})
		if err != nil {
			return fmt.Errorf("users: update own password: %w", err)
		}
		if rows == 0 {
			return authz.ErrUnauthenticated
		}

		if s.sessions != nil {
			rawToken, _, _, expiresAt, err = s.sessions.ReplaceAllSessionsTx(ctx, q, actor.UserID.Int64(), sessionKind, "password-rotated")
			if err != nil {
				return err
			}
		}

		profile, err = q.GetOwnProfile(ctx, actor.UserID.Int64())
		return err
	})
	if err != nil {
		return RotatedSession{}, err
	}

	if s.logger != nil {
		s.logger.InfoContext(ctx, "user changed own password and rotated sessions",
			slog.String("user_id", actor.PublicID),
		)
	}

	updatedPrincipal := actor
	updatedPrincipal.MustChangePassword = false
	out := RotatedSession{
		Profile:   profileFromRow(profile, updatedPrincipal, s.enableJobsAPI),
		Kind:      sessionKind,
		Token:     rawToken,
		ExpiresAt: time.Unix(expiresAt, 0).UTC(),
	}
	if sessionKind == "bearer" {
		out.AccessToken = rawToken
	}
	return out, nil
}

// ListOwnSessions returns active sessions belonging to actor.
func (s *Service) ListOwnSessions(ctx context.Context, actor authz.Principal) ([]SessionInfo, error) {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return nil, err
	}
	now := s.nowFn().Unix()
	rows, err := s.db.ReadQueries().ListOwnSessions(ctx, sqlcgen.ListOwnSessionsParams{
		UserID:        actor.UserID.Int64(),
		ExpiresAt:     now,
		IdleExpiresAt: now,
	})
	if err != nil {
		return nil, fmt.Errorf("users: list own sessions: %w", err)
	}

	items := make([]SessionInfo, 0, len(rows))
	for _, r := range rows {
		items = append(items, SessionInfo{
			ID:            r.PublicID,
			Kind:          r.Kind,
			AuthMethod:    r.AuthMethod,
			Label:         r.Label,
			CreatedAt:     time.Unix(r.CreatedAt, 0).UTC(),
			LastSeenAt:    time.Unix(r.LastSeenAt, 0).UTC(),
			IdleExpiresAt: time.Unix(r.IdleExpiresAt, 0).UTC(),
			ExpiresAt:     time.Unix(r.ExpiresAt, 0).UTC(),
			Current:       r.PublicID == actor.SessionPublicID,
		})
	}
	return items, nil
}

// RevokeOwnSession deletes a specific session owned by actor, returning ErrSessionNotFound otherwise.
func (s *Service) RevokeOwnSession(ctx context.Context, actor authz.Principal, sessionPublicID string) error {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return err
	}
	if !publicid.IsValid(sessionPublicID) {
		return ErrSessionNotFound
	}
	rows, err := s.db.WriteQueries().DeleteOwnSessionByPublicID(ctx, sqlcgen.DeleteOwnSessionByPublicIDParams{
		PublicID: sessionPublicID,
		UserID:   actor.UserID.Int64(),
	})
	if err != nil {
		return fmt.Errorf("users: delete own session: %w", err)
	}
	if rows == 0 {
		return ErrSessionNotFound
	}
	return nil
}

// RevokeOwnOtherSessions deletes all active sessions for actor except the current session.
func (s *Service) RevokeOwnOtherSessions(ctx context.Context, actor authz.Principal) error {
	if err := authz.RequireAuthenticated(actor); err != nil {
		return err
	}
	if _, err := s.db.WriteQueries().DeleteOwnOtherSessions(ctx, sqlcgen.DeleteOwnOtherSessionsParams{
		UserID: actor.UserID.Int64(),
		ID:     actor.SessionID,
	}); err != nil {
		return fmt.Errorf("users: revoke other sessions: %w", err)
	}
	if s.logger != nil {
		s.logger.InfoContext(ctx, "user revoked all other sessions", slog.String("user_id", actor.PublicID))
	}
	return nil
}

func profileFromRow(row sqlcgen.GetOwnProfileRow, actor authz.Principal, enableJobsAPI bool) Profile {
	role, _ := authz.ParseGlobalRole(row.GlobalRole)
	var emailVerifiedAt, lastLoginAt *time.Time
	if row.EmailVerifiedAt.Valid {
		ts := time.Unix(row.EmailVerifiedAt.Int64, 0).UTC()
		emailVerifiedAt = &ts
	}
	if row.LastLoginAt.Valid {
		ts := time.Unix(row.LastLoginAt.Int64, 0).UTC()
		lastLoginAt = &ts
	}
	p := actor
	p.GlobalRole = role
	p.MustChangePassword = row.MustChangePassword != 0

	return Profile{
		ID:                 row.PublicID,
		Username:           row.Username,
		Email:              row.Email.String,
		EmailVerifiedAt:    emailVerifiedAt,
		DisplayName:        row.DisplayName,
		GlobalRole:         role,
		MustChangePassword: row.MustChangePassword != 0,
		Capabilities:       authz.EffectiveCapabilities(p, enableJobsAPI),
		LastLoginAt:        lastLoginAt,
		CreatedAt:          time.Unix(row.CreatedAt, 0).UTC(),
		UpdatedAt:          time.Unix(row.UpdatedAt, 0).UTC(),
	}
}

func mapUniqueConstraintErr(err error) error {
	if !db.IsUniqueViolation(err) {
		return fmt.Errorf("users: persist user: %w", err)
	}
	if db.IsUniqueViolationOn(err, "email_norm") {
		return ErrEmailTaken
	}
	return ErrUsernameTaken
}
