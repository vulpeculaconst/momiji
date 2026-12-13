package users

import (
	"context"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/identity"
	"github.com/vulpeculaconst/momiji/pkg/publicid"
)

const userCursorPrefix = "u1|"

func encodeUserCursor(publicID string) string {
	return base64.RawURLEncoding.EncodeToString([]byte(userCursorPrefix + publicID))
}

func decodeUserCursor(raw string) (string, bool) {
	decoded, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return "", false
	}
	pubID, ok := strings.CutPrefix(string(decoded), userCursorPrefix)
	if !ok || !publicid.IsValid(pubID) {
		return "", false
	}
	return pubID, true
}

// ListUsers returns a cursor-paginated list of users for admin management.
func (s *Service) ListUsers(ctx context.Context, actor authz.Principal, filter ListUsersFilter) (ListUsersResult, error) {
	if err := authz.CanManageUsers(actor); err != nil {
		return ListUsersResult{}, err
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = defaultListLimit
	}
	if limit > maxListLimit {
		return ListUsersResult{}, &ValidationError{
			Issues: []ValidationIssue{{Field: "limit", Code: "validation.out_of_range", Params: map[string]any{"max": maxListLimit}}},
		}
	}

	var roleArg sql.NullString
	if trimmedRole := strings.TrimSpace(filter.Role); trimmedRole != "" {
		r, err := authz.ParseGlobalRole(trimmedRole)
		if err != nil {
			return ListUsersResult{}, &ValidationError{
				Issues: []ValidationIssue{{Field: "role", Code: "admin.user.invalid_role"}},
			}
		}
		roleArg = sql.NullString{String: string(r), Valid: true}
	}

	var statusArg sql.NullString
	if trimmedStatus := strings.TrimSpace(strings.ToLower(filter.Status)); trimmedStatus != "" {
		if trimmedStatus != "active" && trimmedStatus != "disabled" {
			return ListUsersResult{}, &ValidationError{
				Issues: []ValidationIssue{{Field: "status", Code: "admin.user.invalid_status"}},
			}
		}
		statusArg = sql.NullString{String: trimmedStatus, Valid: true}
	}

	var qArg sql.NullString
	if qTrim := strings.TrimSpace(filter.Query); qTrim != "" {
		qArg = sql.NullString{String: qTrim, Valid: true}
	}
	var cursorArg sql.NullString
	if cTrim := strings.TrimSpace(filter.Cursor); cTrim != "" {
		decodedCursor, ok := decodeUserCursor(cTrim)
		if !ok {
			return ListUsersResult{}, &ValidationError{
				Issues: []ValidationIssue{{Field: "cursor", Code: "validation.invalid"}},
			}
		}
		cursorArg = sql.NullString{String: decodedCursor, Valid: true}
	}

	rq := s.db.ReadQueries()
	total, err := rq.CountUsersFiltered(ctx, sqlcgen.CountUsersFilteredParams{
		Q:      qArg,
		Role:   roleArg,
		Status: statusArg,
	})
	if err != nil {
		return ListUsersResult{}, fmt.Errorf("users: count users: %w", err)
	}

	rows, err := rq.ListUsers(ctx, sqlcgen.ListUsersParams{
		Q:      qArg,
		Role:   roleArg,
		Status: statusArg,
		Cursor: cursorArg,
		Limit:  int64(limit + 1),
	})
	if err != nil {
		return ListUsersResult{}, fmt.Errorf("users: list users: %w", err)
	}

	var nextCursor string
	if len(rows) > limit {
		rows = rows[:limit]
		nextCursor = encodeUserCursor(rows[limit-1].PublicID)
	}

	items := make([]AdminUser, 0, len(rows))
	for _, r := range rows {
		items = append(items, adminUserFromListRow(r))
	}
	return ListUsersResult{
		Items:      items,
		Total:      int(total),
		NextCursor: nextCursor,
	}, nil
}

// GetUser returns a single user by public ID (or username/public ID for CLI resolution).
func (s *Service) GetUser(ctx context.Context, actor authz.Principal, userPublicID string) (AdminUser, error) {
	if err := authz.CanManageUsers(actor); err != nil {
		return AdminUser{}, err
	}
	if !publicid.IsValid(userPublicID) {
		return AdminUser{}, ErrUserNotFound
	}
	row, err := s.db.ReadQueries().GetUserByPublicID(ctx, userPublicID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return AdminUser{}, ErrUserNotFound
		}
		return AdminUser{}, fmt.Errorf("users: get user: %w", err)
	}
	return adminUserFromDetailRow(row), nil
}

// ResolveUserPublicID resolves either a public_id or a username into a user's public_id (for CLI).
func (s *Service) ResolveUserPublicID(ctx context.Context, identifier string) (string, error) {
	trimmed := strings.TrimSpace(identifier)
	if trimmed == "" {
		return "", ErrUserNotFound
	}
	rq := s.db.ReadQueries()
	if publicid.IsValid(trimmed) {
		if u, err := rq.GetUserByPublicID(ctx, trimmed); err == nil {
			return u.PublicID, nil
		}
	}
	_, normUsername := identity.NormalizeUsername(trimmed)
	u, err := rq.GetUserForLoginByUsernameNorm(ctx, normUsername)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrUserNotFound
		}
		return "", fmt.Errorf("users: resolve username: %w", err)
	}
	return u.PublicID, nil
}

// AdminCreateUser creates a user with either an initial password or a one-time reset link.
func (s *Service) AdminCreateUser(ctx context.Context, actor authz.Principal, input AdminCreateUserInput) (AdminCreateUserResult, error) {
	if err := authz.CanManageUsers(actor); err != nil {
		return AdminCreateUserResult{}, err
	}

	var issues []ValidationIssue
	username, usernameNorm, uIss := identity.ValidateUsername(input.Username)
	if uIss != nil {
		issues = append(issues, *uIss)
	}
	email, emailNorm, eIss := identity.ValidateOptionalEmail(input.Email)
	if eIss != nil {
		issues = append(issues, *eIss)
	}
	displayName, dIss := identity.ValidateDisplayName(input.DisplayName)
	if dIss != nil {
		issues = append(issues, *dIss)
	}
	role := input.GlobalRole
	if role == "" {
		role = authz.RoleUser
	}
	if !role.Valid() {
		issues = append(issues, ValidationIssue{Field: "globalRole", Code: "admin.user.invalid_role"})
	}

	hasPassword := input.Password != ""
	if hasPassword && input.GenerateResetLink {
		issues = append(issues, ValidationIssue{Field: "generateResetLink", Code: "admin.user.password_and_reset_conflict"})
	} else if !hasPassword && !input.GenerateResetLink {
		issues = append(issues, ValidationIssue{Field: "password", Code: "admin.user.credential_required"})
	}
	if hasPassword {
		if pwIss := identity.ValidatePasswordForCreate("password", input.Password); pwIss != nil {
			issues = append(issues, *pwIss)
		}
	}

	var resetTTL time.Duration
	if input.GenerateResetLink {
		var ttlIss *ValidationIssue
		resetTTL, ttlIss = s.resolveResetTTL(input.ResetLinkTTL, "resetLinkTtlSeconds")
		if ttlIss != nil {
			issues = append(issues, *ttlIss)
		}
	}
	if len(issues) > 0 {
		return AdminCreateUserResult{}, &ValidationError{Issues: issues}
	}

	var passwordHash sql.NullString
	var passwordUpdatedAt sql.NullInt64
	now := s.nowFn().Unix()
	if hasPassword {
		hashed, err := s.hasher.Hash(ctx, input.Password)
		if err != nil {
			return AdminCreateUserResult{}, err
		}
		passwordHash = sql.NullString{String: hashed, Valid: true}
		passwordUpdatedAt = sql.NullInt64{Int64: now, Valid: true}
	}

	userPublicID, err := publicid.New()
	if err != nil {
		return AdminCreateUserResult{}, fmt.Errorf("users: generate user public id: %w", err)
	}

	var resetRawToken, resetPublicID string
	var resetExpiresAt int64
	if input.GenerateResetLink {
		resetRawToken, err = identity.GenerateOpaqueToken()
		if err != nil {
			return AdminCreateUserResult{}, fmt.Errorf("users: generate reset token: %w", err)
		}
		resetPublicID, err = publicid.New()
		if err != nil {
			return AdminCreateUserResult{}, fmt.Errorf("users: generate reset public id: %w", err)
		}
		resetExpiresAt = now + int64(resetTTL.Seconds())
	}

	var created sqlcgen.CreateUserRow
	err = s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		var mustChange int64
		if input.MustChangePassword || input.GenerateResetLink {
			mustChange = 1
		}
		created, err = q.CreateUser(ctx, sqlcgen.CreateUserParams{
			PublicID:           userPublicID,
			Username:           username,
			UsernameNorm:       usernameNorm,
			Email:              nullStr(email),
			EmailNorm:          nullStr(emailNorm),
			DisplayName:        displayName,
			GlobalRole:         string(role),
			PasswordHash:       passwordHash,
			PasswordUpdatedAt:  passwordUpdatedAt,
			MustChangePassword: mustChange,
		})
		if err != nil {
			return mapUniqueConstraintErr(err)
		}

		if input.GenerateResetLink {
			source := input.ResetSource
			if source == "" {
				source = "admin_ui"
			}
			var createdBy sql.NullInt64
			if actor.UserID.Valid() {
				createdBy = sql.NullInt64{Int64: actor.UserID.Int64(), Valid: true}
			}
			if _, err := q.CreatePasswordResetToken(ctx, sqlcgen.CreatePasswordResetTokenParams{
				PublicID:        resetPublicID,
				UserID:          created.ID,
				TokenHash:       identity.HashToken(resetRawToken),
				Source:          source,
				CreatedByUserID: createdBy,
				ExpiresAt:       resetExpiresAt,
				CreatedAt:       now,
			}); err != nil {
				return fmt.Errorf("users: insert reset token: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return AdminCreateUserResult{}, err
	}

	if s.logger != nil {
		s.logger.InfoContext(ctx, "admin created user",
			slog.String("target_user_id", created.PublicID),
			slog.String("role", string(role)),
		)
	}

	res := AdminCreateUserResult{
		User: adminUserFromCreateRow(created),
	}
	if input.GenerateResetLink {
		res.ResetLink = s.buildTokenLink("/reset-password", resetRawToken, &resetExpiresAt, input.PublicBaseURLOverride)
	}
	return res, nil
}

// AdminPatchUser updates role, disabled status, mustChangePassword, displayName, or email.
// Enforces self-modification prevention (for authenticated HTTP users) and the last usable admin invariant.
func (s *Service) AdminPatchUser(ctx context.Context, actor authz.Principal, userPublicID string, input AdminPatchUserInput) (AdminUser, error) {
	if err := authz.CanManageUsers(actor); err != nil {
		return AdminUser{}, err
	}
	if !publicid.IsValid(userPublicID) {
		return AdminUser{}, ErrUserNotFound
	}
	if !input.HasGlobalRole && !input.HasDisabled && !input.HasMustChangePassword && !input.HasDisplayName && !input.HasEmail {
		return s.GetUser(ctx, actor, userPublicID)
	}

	if !actor.IsSystem && actor.PublicID == userPublicID {
		if (input.HasGlobalRole && input.GlobalRole != authz.RoleAdmin) || (input.HasDisabled && input.Disabled) {
			return AdminUser{}, ErrSelfModificationForbidden
		}
	}

	var issues []ValidationIssue
	if input.HasGlobalRole && !input.GlobalRole.Valid() {
		issues = append(issues, ValidationIssue{Field: "globalRole", Code: "admin.user.invalid_role"})
	}
	var cleanDisplay string
	if input.HasDisplayName {
		var iss *ValidationIssue
		cleanDisplay, iss = identity.ValidateDisplayName(input.DisplayName)
		if iss != nil {
			issues = append(issues, *iss)
		}
	}
	var dispEmail, normEmail string
	if input.HasEmail && !input.EmailSetNull && strings.TrimSpace(input.Email) != "" {
		var iss *ValidationIssue
		dispEmail, normEmail, iss = identity.ValidateOptionalEmail(input.Email)
		if iss != nil {
			issues = append(issues, *iss)
		}
	}
	if len(issues) > 0 {
		return AdminUser{}, &ValidationError{Issues: issues}
	}

	now := s.nowFn().Unix()
	var updated sqlcgen.GetUserByPublicIDRow

	err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		cur, err := q.GetUserByPublicID(ctx, userPublicID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrUserNotFound
			}
			return fmt.Errorf("users: tx load user: %w", err)
		}

		nextRole := cur.GlobalRole
		if input.HasGlobalRole {
			nextRole = string(input.GlobalRole)
		}
		nextDisabled := cur.DisabledAt
		becomingDisabled := false
		if input.HasDisabled {
			if input.Disabled {
				if !cur.DisabledAt.Valid {
					nextDisabled = sql.NullInt64{Int64: now, Valid: true}
					becomingDisabled = true
				}
			} else {
				nextDisabled = sql.NullInt64{}
			}
		}

		hasPassword := cur.HasPassword != 0
		wasUsableAdmin := cur.GlobalRole == string(authz.RoleAdmin) && !cur.DisabledAt.Valid && hasPassword
		willBeUsableAdmin := nextRole == string(authz.RoleAdmin) && !nextDisabled.Valid && hasPassword
		if wasUsableAdmin && !willBeUsableAdmin {
			usableAdmins, err := q.CountActiveUsableAdmins(ctx)
			if err != nil {
				return fmt.Errorf("users: count active usable admins: %w", err)
			}
			if usableAdmins <= 1 {
				return ErrLastAdminProtected
			}
		}

		nextMustChange := cur.MustChangePassword
		if input.HasMustChangePassword {
			if input.MustChangePassword {
				nextMustChange = 1
			} else {
				nextMustChange = 0
			}
		}
		nextDisplay := cur.DisplayName
		if input.HasDisplayName {
			nextDisplay = cleanDisplay
		}
		nextEmail := cur.Email
		nextEmailNorm := cur.EmailNorm
		nextEmailVerified := cur.EmailVerifiedAt
		if input.HasEmail {
			if input.EmailSetNull || strings.TrimSpace(input.Email) == "" {
				if cur.Email.Valid {
					nextEmailVerified = sql.NullInt64{}
				}
				nextEmail = sql.NullString{}
				nextEmailNorm = sql.NullString{}
			} else {
				if !cur.EmailNorm.Valid || cur.EmailNorm.String != normEmail {
					nextEmailVerified = sql.NullInt64{}
				}
				nextEmail = sql.NullString{String: dispEmail, Valid: true}
				nextEmailNorm = sql.NullString{String: normEmail, Valid: true}
			}
		}

		rows, err := q.AdminUpdateUser(ctx, sqlcgen.AdminUpdateUserParams{
			GlobalRole:         nextRole,
			DisplayName:        nextDisplay,
			Email:              nextEmail,
			EmailNorm:          nextEmailNorm,
			EmailVerifiedAt:    nextEmailVerified,
			MustChangePassword: nextMustChange,
			DisabledAt:         nextDisabled,
			UpdatedAt:          now,
			ID:                 cur.ID,
		})
		if err != nil {
			return mapUniqueConstraintErr(err)
		}
		if rows == 0 {
			return ErrUserNotFound
		}

		if becomingDisabled {
			if _, err := q.DeleteAllSessionsByUserID(ctx, cur.ID); err != nil {
				return fmt.Errorf("users: revoke disabled user sessions: %w", err)
			}
			if _, err := q.RevokeActiveResetTokensForUser(ctx, sqlcgen.RevokeActiveResetTokensForUserParams{
				RevokedAt: sql.NullInt64{Int64: now, Valid: true},
				UserID:    cur.ID,
			}); err != nil {
				return fmt.Errorf("users: revoke disabled user reset tokens: %w", err)
			}
		}

		updated, err = q.GetUserByPublicID(ctx, userPublicID)
		return err
	})
	if err != nil {
		return AdminUser{}, err
	}

	if s.logger != nil {
		s.logger.InfoContext(ctx, "admin updated user",
			slog.String("target_user_id", updated.PublicID),
			slog.String("role", updated.GlobalRole),
			slog.Bool("disabled", updated.DisabledAt.Valid),
		)
	}
	return adminUserFromDetailRow(updated), nil
}

// CreateResetLink mints a single-use password reset token for an active user and revokes prior active tokens.
func (s *Service) CreateResetLink(
	ctx context.Context,
	actor authz.Principal,
	userPublicID string,
	ttlOverride *time.Duration,
	source string,
	publicBaseURLOverride string,
) (GeneratedTokenLink, error) {
	if err := authz.CanManageUsers(actor); err != nil {
		return GeneratedTokenLink{}, err
	}
	if !publicid.IsValid(userPublicID) {
		return GeneratedTokenLink{}, ErrUserNotFound
	}

	ttl, ttlIss := s.resolveResetTTL(ttlOverride, "ttlSeconds")
	if ttlIss != nil {
		return GeneratedTokenLink{}, &ValidationError{Issues: []ValidationIssue{*ttlIss}}
	}

	rawToken, err := identity.GenerateOpaqueToken()
	if err != nil {
		return GeneratedTokenLink{}, fmt.Errorf("users: generate reset token: %w", err)
	}
	resetPublicID, err := publicid.New()
	if err != nil {
		return GeneratedTokenLink{}, fmt.Errorf("users: generate reset public id: %w", err)
	}

	now := s.nowFn().Unix()
	expiresAt := now + int64(ttl.Seconds())
	if source == "" {
		source = "admin_ui"
	}

	err = s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		target, err := q.GetUserByPublicID(ctx, userPublicID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrUserNotFound
			}
			return fmt.Errorf("users: tx load user: %w", err)
		}
		if target.DisabledAt.Valid {
			return ErrUserDisabled
		}

		if _, err := q.RevokeActiveResetTokensForUser(ctx, sqlcgen.RevokeActiveResetTokensForUserParams{
			RevokedAt: sql.NullInt64{Int64: now, Valid: true},
			UserID:    target.ID,
		}); err != nil {
			return fmt.Errorf("users: revoke prior reset tokens: %w", err)
		}

		var createdBy sql.NullInt64
		if actor.UserID.Valid() {
			createdBy = sql.NullInt64{Int64: actor.UserID.Int64(), Valid: true}
		}
		if _, err := q.CreatePasswordResetToken(ctx, sqlcgen.CreatePasswordResetTokenParams{
			PublicID:        resetPublicID,
			UserID:          target.ID,
			TokenHash:       identity.HashToken(rawToken),
			Source:          source,
			CreatedByUserID: createdBy,
			ExpiresAt:       expiresAt,
			CreatedAt:       now,
		}); err != nil {
			return fmt.Errorf("users: create reset token: %w", err)
		}
		return nil
	})
	if err != nil {
		return GeneratedTokenLink{}, err
	}

	if s.logger != nil {
		s.logger.InfoContext(ctx, "admin minted password reset link",
			slog.String("target_user_id", userPublicID),
			slog.String("source", source),
		)
	}
	return *s.buildTokenLink("/reset-password", rawToken, &expiresAt, publicBaseURLOverride), nil
}

// AdminSetPassword sets a user's password directly (e.g. CLI break-glass recovery),
// revoking all active sessions and reset tokens atomically.
func (s *Service) AdminSetPassword(
	ctx context.Context,
	actor authz.Principal,
	userPublicID string,
	newPassword string,
	mustChangePassword bool,
) (AdminUser, error) {
	if err := authz.CanManageUsers(actor); err != nil {
		return AdminUser{}, err
	}
	if !publicid.IsValid(userPublicID) {
		return AdminUser{}, ErrUserNotFound
	}
	if pwIss := identity.ValidatePasswordForCreate("password", newPassword); pwIss != nil {
		return AdminUser{}, &ValidationError{Issues: []ValidationIssue{*pwIss}}
	}

	newHash, err := s.hasher.Hash(ctx, newPassword)
	if err != nil {
		return AdminUser{}, err
	}

	now := s.nowFn().Unix()
	var mustChange int64
	if mustChangePassword {
		mustChange = 1
	}

	var updated sqlcgen.GetUserByPublicIDRow
	err = s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		target, err := q.GetUserByPublicID(ctx, userPublicID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrUserNotFound
			}
			return fmt.Errorf("users: tx load user: %w", err)
		}

		rows, err := q.AdminUpdateUserPassword(ctx, sqlcgen.AdminUpdateUserPasswordParams{
			PasswordHash:       sql.NullString{String: newHash, Valid: true},
			PasswordUpdatedAt:  sql.NullInt64{Int64: now, Valid: true},
			MustChangePassword: mustChange,
			UpdatedAt:          now,
			ID:                 target.ID,
		})
		if err != nil {
			return fmt.Errorf("users: admin update password: %w", err)
		}
		if rows == 0 {
			return ErrUserNotFound
		}

		if _, err := q.DeleteAllSessionsByUserID(ctx, target.ID); err != nil {
			return fmt.Errorf("users: revoke sessions on password reset: %w", err)
		}
		if _, err := q.RevokeActiveResetTokensForUser(ctx, sqlcgen.RevokeActiveResetTokensForUserParams{
			RevokedAt: sql.NullInt64{Int64: now, Valid: true},
			UserID:    target.ID,
		}); err != nil {
			return fmt.Errorf("users: revoke reset tokens on password set: %w", err)
		}

		updated, err = q.GetUserByPublicID(ctx, userPublicID)
		return err
	})
	if err != nil {
		return AdminUser{}, err
	}

	if s.logger != nil {
		s.logger.InfoContext(ctx, "admin set user password",
			slog.String("target_user_id", updated.PublicID),
			slog.Bool("must_change_password", mustChangePassword),
		)
	}
	return adminUserFromDetailRow(updated), nil
}

// RevokeUserSessions deletes all active sessions for userPublicID.
func (s *Service) RevokeUserSessions(ctx context.Context, actor authz.Principal, userPublicID string) error {
	if err := authz.CanManageUsers(actor); err != nil {
		return err
	}
	if !publicid.IsValid(userPublicID) {
		return ErrUserNotFound
	}
	return s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		target, err := q.GetUserByPublicID(ctx, userPublicID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrUserNotFound
			}
			return fmt.Errorf("users: tx load user: %w", err)
		}
		if _, err := q.DeleteAllSessionsByUserID(ctx, target.ID); err != nil {
			return fmt.Errorf("users: delete sessions: %w", err)
		}
		if s.logger != nil {
			s.logger.InfoContext(ctx, "admin revoked user sessions", slog.String("target_user_id", userPublicID))
		}
		return nil
	})
}

// ListInvites returns registration invites ordered newest-first.
func (s *Service) ListInvites(ctx context.Context, actor authz.Principal, limit int) ([]Invite, int, error) {
	if err := authz.CanManageInvites(actor); err != nil {
		return nil, 0, err
	}
	if limit <= 0 {
		limit = defaultListLimit
	}
	if limit > maxListLimit {
		return nil, 0, &ValidationError{
			Issues: []ValidationIssue{{Field: "limit", Code: "validation.out_of_range", Params: map[string]any{"max": maxListLimit}}},
		}
	}

	rq := s.db.ReadQueries()
	total, err := rq.CountRegistrationInvites(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("users: count invites: %w", err)
	}
	rows, err := rq.ListRegistrationInvites(ctx, int64(limit))
	if err != nil {
		return nil, 0, fmt.Errorf("users: list invites: %w", err)
	}

	items := make([]Invite, 0, len(rows))
	for _, r := range rows {
		items = append(items, inviteFromListRow(r))
	}
	return items, int(total), nil
}

// CreateInvite creates a registration invite limited to 'user' or 'curator' role.
func (s *Service) CreateInvite(ctx context.Context, actor authz.Principal, input CreateInviteInput) (CreateInviteResult, error) {
	if err := authz.CanManageInvites(actor); err != nil {
		return CreateInviteResult{}, err
	}

	role := input.GrantedRole
	if role == "" {
		role = authz.RoleUser
	}
	var issues []ValidationIssue
	if role != authz.RoleUser && role != authz.RoleCurator {
		issues = append(issues, ValidationIssue{Field: "role", Code: "admin.invite.invalid_role"})
	}
	note := strings.TrimSpace(input.Note)
	if len([]rune(note)) > MaxInviteNoteRunes {
		issues = append(issues, ValidationIssue{
			Field:  "note",
			Code:   "admin.invite.note_too_long",
			Params: map[string]any{"max": MaxInviteNoteRunes},
		})
	}
	maxUses := 1
	if input.MaxUses != nil {
		if *input.MaxUses < 1 || *input.MaxUses > maxInviteUses {
			issues = append(issues, ValidationIssue{
				Field:  "maxUses",
				Code:   "validation.out_of_range",
				Params: map[string]any{"min": 1, "max": maxInviteUses},
			})
		} else {
			maxUses = *input.MaxUses
		}
	}

	now := s.nowFn().Unix()
	var expiresAt sql.NullInt64
	var expiresAtPtr *int64
	if !input.NoExpiry {
		ttl := s.defaultInviteTTL()
		if input.TTL != nil {
			ttl = *input.TTL
		}
		if ttl < time.Minute {
			issues = append(issues, ValidationIssue{Field: "expiresInSeconds", Code: "validation.out_of_range"})
		} else {
			exp := now + int64(ttl.Seconds())
			expiresAt = sql.NullInt64{Int64: exp, Valid: true}
			expiresAtPtr = &exp
		}
	}
	if len(issues) > 0 {
		return CreateInviteResult{}, &ValidationError{Issues: issues}
	}

	rawToken, err := identity.GenerateOpaqueToken()
	if err != nil {
		return CreateInviteResult{}, fmt.Errorf("users: generate invite token: %w", err)
	}
	invPublicID, err := publicid.New()
	if err != nil {
		return CreateInviteResult{}, fmt.Errorf("users: generate invite public id: %w", err)
	}

	var createdBy sql.NullInt64
	if actor.UserID.Valid() {
		createdBy = sql.NullInt64{Int64: actor.UserID.Int64(), Valid: true}
	}

	row, err := s.db.WriteQueries().CreateRegistrationInvite(ctx, sqlcgen.CreateRegistrationInviteParams{
		PublicID:        invPublicID,
		TokenHash:       identity.HashToken(rawToken),
		GrantedRole:     string(role),
		Note:            note,
		MaxUses:         sql.NullInt64{Int64: int64(maxUses), Valid: true},
		ExpiresAt:       expiresAt,
		CreatedByUserID: createdBy,
		CreatedAt:       now,
	})
	if err != nil {
		return CreateInviteResult{}, fmt.Errorf("users: create invite: %w", err)
	}

	if s.logger != nil {
		s.logger.InfoContext(ctx, "admin created registration invite",
			slog.String("invite_id", row.PublicID),
			slog.String("role", row.GrantedRole),
		)
	}

	inv := inviteFromCreateRow(row)
	return CreateInviteResult{
		Invite: inv,
		Link:   *s.buildTokenLink("/register", rawToken, expiresAtPtr, ""),
	}, nil
}

// RevokeInvite revokes an active registration invite by public ID.
func (s *Service) RevokeInvite(ctx context.Context, actor authz.Principal, invitePublicID string) error {
	if err := authz.CanManageInvites(actor); err != nil {
		return err
	}
	if !publicid.IsValid(invitePublicID) {
		return ErrInviteNotFound
	}
	var revokedBy sql.NullInt64
	if actor.UserID.Valid() {
		revokedBy = sql.NullInt64{Int64: actor.UserID.Int64(), Valid: true}
	}
	rows, err := s.db.WriteQueries().RevokeRegistrationInviteByPublicID(ctx, sqlcgen.RevokeRegistrationInviteByPublicIDParams{
		RevokedAt:       sql.NullInt64{Int64: s.nowFn().Unix(), Valid: true},
		RevokedByUserID: revokedBy,
		PublicID:        invitePublicID,
	})
	if err != nil {
		return fmt.Errorf("users: revoke invite: %w", err)
	}
	if rows == 0 {
		return ErrInviteNotFound
	}
	if s.logger != nil {
		s.logger.InfoContext(ctx, "admin revoked registration invite", slog.String("invite_id", invitePublicID))
	}
	return nil
}

// GetAdminConfig returns read-only administrative TTL bounds and registration policy defaults.
func (s *Service) GetAdminConfig(_ context.Context, actor authz.Principal) (AdminConfig, error) {
	if err := authz.CanManageUsers(actor); err != nil {
		if authz.CanManageInvites(actor) != nil {
			return AdminConfig{}, err
		}
	}
	resetTTL, resetMaxTTL := s.resetTTLBounds()
	regMode := s.cfg.RegistrationMode
	if regMode == "" {
		regMode = "invite"
	}
	return AdminConfig{
		ResetLinkDefaultTTL: resetTTL,
		ResetLinkMaxTTL:     resetMaxTTL,
		InviteDefaultTTL:    s.defaultInviteTTL(),
		RegistrationMode:    regMode,
	}, nil
}

func (s *Service) resetTTLBounds() (defaultTTL, maxTTL time.Duration) {
	defaultTTL = s.cfg.ResetTokenTTL
	if defaultTTL <= 0 {
		defaultTTL = 30 * time.Minute
	}
	maxTTL = s.cfg.ResetTokenMaxTTL
	if maxTTL <= 0 {
		maxTTL = 24 * time.Hour
	}
	return defaultTTL, maxTTL
}

func (s *Service) defaultInviteTTL() time.Duration {
	if s.cfg.InviteTTL > 0 {
		return s.cfg.InviteTTL
	}
	return defaultInviteTTL
}

func (s *Service) resolveResetTTL(override *time.Duration, field string) (time.Duration, *ValidationIssue) {
	ttl, maxTTL := s.resetTTLBounds()
	if override != nil {
		ttl = *override
	}
	if ttl < time.Second || ttl > maxTTL {
		return 0, &ValidationIssue{
			Field:  field,
			Code:   "admin.reset_link.invalid_ttl",
			Params: map[string]any{"maxSeconds": int64(maxTTL.Seconds())},
		}
	}
	return ttl, nil
}

func (s *Service) buildTokenLink(routePath, token string, expiresAtUnix *int64, baseOverride string) *GeneratedTokenLink {
	path := routePath + "#" + token
	base := strings.TrimRight(strings.TrimSpace(s.cfg.PublicBaseURL), "/")
	if trimmed := strings.TrimRight(strings.TrimSpace(baseOverride), "/"); trimmed != "" {
		base = trimmed
	}
	var fullURL string
	if base != "" {
		fullURL = base + path
	}
	var exp *time.Time
	if expiresAtUnix != nil {
		t := time.Unix(*expiresAtUnix, 0).UTC()
		exp = &t
	}
	return &GeneratedTokenLink{
		Token:     token,
		Path:      path,
		URL:       fullURL,
		ExpiresAt: exp,
	}
}

func nullStr(s string) sql.NullString {
	if s == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: s, Valid: true}
}

func optTime(v sql.NullInt64) *time.Time {
	if !v.Valid {
		return nil
	}
	t := time.Unix(v.Int64, 0).UTC()
	return &t
}

func adminUserFromListRow(r sqlcgen.ListUsersRow) AdminUser {
	role, _ := authz.ParseGlobalRole(r.GlobalRole)
	return AdminUser{
		ID:                 r.PublicID,
		Username:           r.Username,
		Email:              r.Email.String,
		EmailVerifiedAt:    optTime(r.EmailVerifiedAt),
		DisplayName:        r.DisplayName,
		GlobalRole:         role,
		MustChangePassword: r.MustChangePassword != 0,
		DisabledAt:         optTime(r.DisabledAt),
		LastLoginAt:        optTime(r.LastLoginAt),
		CreatedAt:          time.Unix(r.CreatedAt, 0).UTC(),
		UpdatedAt:          time.Unix(r.UpdatedAt, 0).UTC(),
	}
}

func adminUserFromDetailRow(r sqlcgen.GetUserByPublicIDRow) AdminUser {
	role, _ := authz.ParseGlobalRole(r.GlobalRole)
	return AdminUser{
		ID:                 r.PublicID,
		Username:           r.Username,
		Email:              r.Email.String,
		EmailVerifiedAt:    optTime(r.EmailVerifiedAt),
		DisplayName:        r.DisplayName,
		GlobalRole:         role,
		MustChangePassword: r.MustChangePassword != 0,
		DisabledAt:         optTime(r.DisabledAt),
		LastLoginAt:        optTime(r.LastLoginAt),
		CreatedAt:          time.Unix(r.CreatedAt, 0).UTC(),
		UpdatedAt:          time.Unix(r.UpdatedAt, 0).UTC(),
	}
}

func adminUserFromCreateRow(r sqlcgen.CreateUserRow) AdminUser {
	role, _ := authz.ParseGlobalRole(r.GlobalRole)
	return AdminUser{
		ID:                 r.PublicID,
		Username:           r.Username,
		Email:              r.Email.String,
		EmailVerifiedAt:    optTime(r.EmailVerifiedAt),
		DisplayName:        r.DisplayName,
		GlobalRole:         role,
		MustChangePassword: r.MustChangePassword != 0,
		DisabledAt:         optTime(r.DisabledAt),
		LastLoginAt:        optTime(r.LastLoginAt),
		CreatedAt:          time.Unix(r.CreatedAt, 0).UTC(),
		UpdatedAt:          time.Unix(r.UpdatedAt, 0).UTC(),
	}
}

func inviteFromListRow(r sqlcgen.ListRegistrationInvitesRow) Invite {
	role, _ := authz.ParseGlobalRole(r.GrantedRole)
	var maxUses *int
	if r.MaxUses.Valid {
		v := int(r.MaxUses.Int64)
		maxUses = &v
	}
	return Invite{
		ID:                r.PublicID,
		GrantedRole:       role,
		Note:              r.Note,
		MaxUses:           maxUses,
		UseCount:          int(r.UseCount),
		ExpiresAt:         optTime(r.ExpiresAt),
		RevokedAt:         optTime(r.RevokedAt),
		CreatedByUserID:   r.CreatedByPublicID.String,
		CreatedByUsername: r.CreatedByUsername.String,
		CreatedAt:         time.Unix(r.CreatedAt, 0).UTC(),
	}
}

func inviteFromCreateRow(r sqlcgen.CreateRegistrationInviteRow) Invite {
	role, _ := authz.ParseGlobalRole(r.GrantedRole)
	var maxUses *int
	if r.MaxUses.Valid {
		v := int(r.MaxUses.Int64)
		maxUses = &v
	}
	return Invite{
		ID:          r.PublicID,
		GrantedRole: role,
		Note:        r.Note,
		MaxUses:     maxUses,
		UseCount:    int(r.UseCount),
		ExpiresAt:   optTime(r.ExpiresAt),
		RevokedAt:   optTime(r.RevokedAt),
		CreatedAt:   time.Unix(r.CreatedAt, 0).UTC(),
	}
}
