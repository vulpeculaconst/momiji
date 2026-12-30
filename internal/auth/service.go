package auth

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

const (
	maxSessionsPerUser    = 50
	resetTokenRetention   = 7 * 24 * time.Hour
	cleanupInterval       = time.Hour
	clientTypeWeb         = "web"
	clientTypeBearer      = "bearer"
	authMethodPassword    = "password"
	authMethodSetup       = "setup"
	authMethodInvite      = "invite"
	registrationModeOpen  = "open"
	registrationModeClose = "closed"
	registrationModeInv   = "invite"
)

// PasswordHasher abstracts Argon2id password hashing and verification.
type PasswordHasher interface {
	Hash(ctx context.Context, password string) (string, error)
	Verify(ctx context.Context, encodedHash, password string) (bool, error)
	VerifyDummy(ctx context.Context, password string) error
}

// Service implements local authentication, session validation, setup, registration,
// and password reset flows.
type Service struct {
	db            *db.DB
	hasher        PasswordHasher
	setup         *SetupTokenManager
	limiter       *RateLimiter
	cfg           config.AuthConfig
	enableJobsAPI bool
	logger        *slog.Logger
	nowFn         func() time.Time
}

// NewService constructs an auth Service.
func NewService(
	database *db.DB,
	hasher PasswordHasher,
	setup *SetupTokenManager,
	limiter *RateLimiter,
	cfg config.AuthConfig,
	enableJobsAPI bool,
	logger *slog.Logger,
) *Service {
	return &Service{
		db:            database,
		hasher:        hasher,
		setup:         setup,
		limiter:       limiter,
		cfg:           cfg,
		enableJobsAPI: enableJobsAPI,
		logger:        logger,
		nowFn:         time.Now,
	}
}

// Status returns public authentication and registration capability flags.
func (s *Service) Status(ctx context.Context) (Status, error) {
	count, err := s.db.ReadQueries().CountUsers(ctx)
	if err != nil {
		return Status{}, fmt.Errorf("auth: count users: %w", err)
	}
	return Status{
		RegistrationMode:  s.cfg.RegistrationMode,
		SetupRequired:     s.cfg.AllowInitialSetup && count == 0 && s.setup.Active(),
		PublicLexiconRead: s.cfg.PublicLexiconRead,
	}, nil
}

// AuthenticateToken resolves a raw opaque token and expected session kind into an authz.Principal.
func (s *Service) AuthenticateToken(ctx context.Context, kind, rawToken string) (authz.Principal, error) {
	if rawToken == "" || (kind != clientTypeWeb && kind != clientTypeBearer) {
		return authz.Anonymous(), nil
	}
	row, err := s.db.ReadQueries().GetSessionWithUserByTokenHash(ctx, identity.HashToken(rawToken))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return authz.Anonymous(), nil
		}
		return authz.Anonymous(), fmt.Errorf("auth: lookup session: %w", err)
	}

	now := s.nowFn().Unix()
	if row.SessionKind != kind || row.DisabledAt.Valid || row.ExpiresAt <= now || row.IdleExpiresAt <= now {
		return authz.Anonymous(), nil
	}

	uid, err := db.NewUserID(row.UserID)
	if err != nil {
		return authz.Anonymous(), fmt.Errorf("auth: invalid session user id: %w", err)
	}
	role, err := authz.ParseGlobalRole(row.GlobalRole)
	if err != nil {
		return authz.Anonymous(), fmt.Errorf("auth: invalid session global role: %w", err)
	}

	principal, err := authz.Authenticated(
		uid,
		row.UserPublicID,
		row.SessionID,
		row.SessionPublicID,
		row.SessionKind,
		role,
		row.MustChangePassword != 0,
	)
	if err != nil {
		return authz.Anonymous(), fmt.Errorf("auth: construct authenticated principal: %w", err)
	}

	touchThreshold := min(5*time.Minute, s.cfg.SessionIdleTTL/4)
	if now-row.LastSeenAt >= int64(touchThreshold.Seconds()) {
		newIdle := min(now+int64(s.cfg.SessionIdleTTL.Seconds()), row.ExpiresAt)
		if _, touchErr := s.db.WriteQueries().TouchSessionByID(ctx, sqlcgen.TouchSessionByIDParams{
			LastSeenAt:      now,
			IdleExpiresAt:   newIdle,
			ID:              row.SessionID,
			ExpiresAt:       now,
			IdleExpiresAt_2: now,
		}); touchErr != nil && s.logger != nil {
			s.logger.DebugContext(ctx, "auth session touch failed", slog.Any("error", touchErr))
		}
	}

	return principal, nil
}

// Setup creates the first admin user using the one-time setup token and starts a web session.
func (s *Service) Setup(ctx context.Context, input SetupInput) (SessionResult, error) {
	if err := s.limiter.AllowSetup(input.ClientIP); err != nil {
		return SessionResult{}, err
	}

	if !s.cfg.AllowInitialSetup {
		return SessionResult{}, ErrSetupUnavailable
	}
	count, err := s.db.ReadQueries().CountUsers(ctx)
	if err != nil {
		return SessionResult{}, fmt.Errorf("auth: check user count: %w", err)
	}
	if count > 0 {
		return SessionResult{}, ErrSetupUnavailable
	}

	if err := s.setup.Verify(strings.TrimSpace(input.SetupToken)); err != nil {
		if s.logger != nil {
			s.logger.WarnContext(ctx, "initial setup token verification failed")
		}
		return SessionResult{}, err
	}

	username, usernameNorm, email, emailNorm, displayName, err := validateRegistrationFields(
		input.Username, input.Email, input.DisplayName, input.Password,
	)
	if err != nil {
		return SessionResult{}, err
	}

	passwordHash, err := s.hasher.Hash(ctx, input.Password)
	if err != nil {
		return SessionResult{}, err
	}

	userPublicID, err := publicid.New()
	if err != nil {
		return SessionResult{}, fmt.Errorf("auth: generate user public id: %w", err)
	}

	var (
		createdUser sqlcgen.CreateUserRow
		rawToken    string
		expiresAt   int64
	)
	now := s.nowFn().Unix()

	err = s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		txCount, err := q.CountUsers(ctx)
		if err != nil {
			return fmt.Errorf("auth: tx count users: %w", err)
		}
		if txCount > 0 {
			return ErrSetupUnavailable
		}

		createdUser, err = q.CreateUser(ctx, sqlcgen.CreateUserParams{
			PublicID:           userPublicID,
			Username:           username,
			UsernameNorm:       usernameNorm,
			Email:              nullString(email),
			EmailNorm:          nullString(emailNorm),
			DisplayName:        displayName,
			GlobalRole:         string(authz.RoleAdmin),
			PasswordHash:       sql.NullString{String: passwordHash, Valid: true},
			PasswordUpdatedAt:  sql.NullInt64{Int64: now, Valid: true},
			MustChangePassword: 0,
		})
		if err != nil {
			return mapUserUniqueErr(err)
		}

		rawToken, _, _, expiresAt, err = s.createSessionTx(ctx, q, createdUser.ID, clientTypeWeb, authMethodSetup, "initial-setup")
		return err
	})
	if err != nil {
		return SessionResult{}, err
	}

	s.setup.Complete()
	if s.logger != nil {
		s.logger.InfoContext(ctx, "initial admin account created via setup",
			slog.String("user_id", createdUser.PublicID),
		)
	}

	return buildSessionResult(createdUser, clientTypeWeb, rawToken, expiresAt, s.enableJobsAPI)
}

// Login authenticates a user by username or email and password.
func (s *Service) Login(ctx context.Context, input LoginInput, oldWebToken string) (SessionResult, error) {
	clientType, err := parseClientType(input.ClientType)
	if err != nil {
		return SessionResult{}, err
	}

	trimmedID := strings.TrimSpace(input.Identifier)
	if trimmedID == "" {
		return SessionResult{}, &ValidationError{
			Issues: []ValidationIssue{{Field: "identifier", Code: "auth.identifier.required"}},
		}
	}
	if issue := ValidatePasswordForLogin("password", input.Password); issue != nil {
		return SessionResult{}, &ValidationError{Issues: []ValidationIssue{*issue}}
	}

	isEmail := strings.ContainsRune(trimmedID, '@')
	var normID string
	if isEmail {
		_, normID = NormalizeEmail(trimmedID)
	} else {
		_, normID = NormalizeUsername(trimmedID)
	}

	if err := s.limiter.AllowLogin(input.ClientIP, normID); err != nil {
		return SessionResult{}, err
	}

	var (
		userID       int64
		publicID     string
		username     string
		email        sql.NullString
		displayName  string
		globalRole   string
		passwordHash sql.NullString
		mustChange   int64
		disabledAt   sql.NullInt64
		found        bool
	)

	rq := s.db.ReadQueries()
	if isEmail {
		row, err := rq.GetUserForLoginByEmailNorm(ctx, sql.NullString{String: normID, Valid: true})
		if err == nil {
			found = true
			userID, publicID, username = row.ID, row.PublicID, row.Username
			email, displayName, globalRole = row.Email, row.DisplayName, row.GlobalRole
			passwordHash, mustChange, disabledAt = row.PasswordHash, row.MustChangePassword, row.DisabledAt
		} else if !errors.Is(err, sql.ErrNoRows) {
			return SessionResult{}, fmt.Errorf("auth: login email lookup: %w", err)
		}
	} else {
		row, err := rq.GetUserForLoginByUsernameNorm(ctx, normID)
		if err == nil {
			found = true
			userID, publicID, username = row.ID, row.PublicID, row.Username
			email, displayName, globalRole = row.Email, row.DisplayName, row.GlobalRole
			passwordHash, mustChange, disabledAt = row.PasswordHash, row.MustChangePassword, row.DisabledAt
		} else if !errors.Is(err, sql.ErrNoRows) {
			return SessionResult{}, fmt.Errorf("auth: login username lookup: %w", err)
		}
	}

	if !found || !passwordHash.Valid {
		if err := s.hasher.VerifyDummy(ctx, input.Password); err != nil {
			return SessionResult{}, err
		}
		if s.logger != nil {
			s.logger.WarnContext(ctx, "login failed: invalid credentials")
		}
		return SessionResult{}, ErrInvalidCredentials
	}

	ok, err := s.hasher.Verify(ctx, passwordHash.String, input.Password)
	if err != nil {
		return SessionResult{}, err
	}
	if !ok {
		if s.logger != nil {
			s.logger.WarnContext(ctx, "login failed: invalid credentials", slog.String("user_id", publicID))
		}
		return SessionResult{}, ErrInvalidCredentials
	}

	// Only reveal disabled status after verifying a matching password.
	if disabledAt.Valid {
		if s.logger != nil {
			s.logger.WarnContext(ctx, "login blocked: account disabled", slog.String("user_id", publicID))
		}
		return SessionResult{}, ErrAccountDisabled
	}

	label := identity.CleanSessionLabel(input.Label)
	var (
		rawToken  string
		expiresAt int64
	)
	now := s.nowFn().Unix()

	err = s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		rows, err := q.UpdateUserLastLogin(ctx, sqlcgen.UpdateUserLastLoginParams{
			LastLoginAt: sql.NullInt64{Int64: now, Valid: true},
			UpdatedAt:   now,
			ID:          userID,
		})
		if err != nil {
			return fmt.Errorf("auth: update last login: %w", err)
		}
		if rows == 0 {
			return ErrAccountDisabled
		}
		if oldWebToken != "" && clientType == clientTypeWeb {
			_, _ = q.DeleteSessionByTokenHash(ctx, identity.HashToken(oldWebToken))
		}
		rawToken, _, _, expiresAt, err = s.createSessionTx(ctx, q, userID, clientType, authMethodPassword, label)
		return err
	})
	if err != nil {
		if errors.Is(err, ErrAccountDisabled) {
			return SessionResult{}, ErrAccountDisabled
		}
		return SessionResult{}, fmt.Errorf("auth: create login session: %w", err)
	}

	if s.logger != nil {
		s.logger.InfoContext(ctx, "user logged in",
			slog.String("user_id", publicID),
			slog.String("session_kind", clientType),
		)
	}

	role, err := authz.ParseGlobalRole(globalRole)
	if err != nil {
		return SessionResult{}, fmt.Errorf("auth: parse global role: %w", err)
	}
	uid, err := db.NewUserID(userID)
	if err != nil {
		return SessionResult{}, fmt.Errorf("auth: user id: %w", err)
	}
	p, err := authz.Authenticated(uid, publicID, 0, "", clientType, role, mustChange != 0)
	if err != nil {
		return SessionResult{}, fmt.Errorf("auth: construct principal: %w", err)
	}
	res := SessionResult{
		User: AuthenticatedUser{
			ID:                 publicID,
			Username:           username,
			Email:              email.String,
			DisplayName:        displayName,
			GlobalRole:         role,
			MustChangePassword: mustChange != 0,
			Capabilities:       authz.EffectiveCapabilities(p, s.enableJobsAPI),
		},
		Kind:      clientType,
		Token:     rawToken,
		ExpiresAt: expiresAt,
	}
	if clientType == clientTypeBearer {
		res.AccessToken = rawToken
	}
	return res, nil
}

// Register creates a new account under invite or open registration mode.
// Strict check ordering prevents enumeration on closed/invite instances.
func (s *Service) Register(ctx context.Context, input RegisterInput) (SessionResult, error) {
	if err := s.limiter.AllowRegister(input.ClientIP); err != nil {
		return SessionResult{}, err
	}

	clientType, err := parseClientType(input.ClientType)
	if err != nil {
		return SessionResult{}, err
	}

	var inviteID int64
	grantedRole := authz.RoleUser
	authMethod := authMethodPassword

	switch s.cfg.RegistrationMode {
	case registrationModeClose:
		return SessionResult{}, ErrRegistrationClosed
	case registrationModeOpen:
		// Open self-registration creates standard User accounts.
	case registrationModeInv:
		token := strings.TrimSpace(input.InviteToken)
		if token == "" {
			return SessionResult{}, ErrInvalidInvite
		}
		inv, err := s.db.ReadQueries().GetRegistrationInviteByTokenHash(ctx, identity.HashToken(token))
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return SessionResult{}, ErrInvalidInvite
			}
			return SessionResult{}, fmt.Errorf("auth: lookup invite: %w", err)
		}
		now := s.nowFn().Unix()
		if inv.RevokedAt.Valid ||
			(inv.ExpiresAt.Valid && inv.ExpiresAt.Int64 <= now) ||
			(inv.MaxUses.Valid && inv.UseCount >= inv.MaxUses.Int64) {
			return SessionResult{}, ErrInvalidInvite
		}
		role, roleErr := authz.ParseGlobalRole(inv.GrantedRole)
		if roleErr != nil || role == authz.RoleAdmin {
			return SessionResult{}, ErrInvalidInvite
		}
		inviteID = inv.ID
		grantedRole = role
		authMethod = authMethodInvite
	default:
		return SessionResult{}, ErrRegistrationClosed
	}

	username, usernameNorm, email, emailNorm, displayName, err := validateRegistrationFields(
		input.Username, input.Email, input.DisplayName, input.Password,
	)
	if err != nil {
		return SessionResult{}, err
	}

	passwordHash, err := s.hasher.Hash(ctx, input.Password)
	if err != nil {
		return SessionResult{}, err
	}

	userPublicID, err := publicid.New()
	if err != nil {
		return SessionResult{}, fmt.Errorf("auth: generate user public id: %w", err)
	}

	label := identity.CleanSessionLabel(input.Label)
	var (
		createdUser sqlcgen.CreateUserRow
		rawToken    string
		expiresAt   int64
	)
	now := s.nowFn().Unix()

	err = s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		if inviteID > 0 {
			rows, err := q.IncrementInviteUseCount(ctx, sqlcgen.IncrementInviteUseCountParams{
				ID:        inviteID,
				ExpiresAt: sql.NullInt64{Int64: now, Valid: true},
			})
			if err != nil {
				return fmt.Errorf("auth: consume invite: %w", err)
			}
			if rows == 0 {
				return ErrInvalidInvite
			}
		}

		createdUser, err = q.CreateUser(ctx, sqlcgen.CreateUserParams{
			PublicID:           userPublicID,
			Username:           username,
			UsernameNorm:       usernameNorm,
			Email:              nullString(email),
			EmailNorm:          nullString(emailNorm),
			DisplayName:        displayName,
			GlobalRole:         string(grantedRole),
			PasswordHash:       sql.NullString{String: passwordHash, Valid: true},
			PasswordUpdatedAt:  sql.NullInt64{Int64: now, Valid: true},
			MustChangePassword: 0,
		})
		if err != nil {
			return mapUserUniqueErr(err)
		}

		if input.OldWebToken != "" && clientType == clientTypeWeb {
			_, _ = q.DeleteSessionByTokenHash(ctx, identity.HashToken(input.OldWebToken))
		}
		rawToken, _, _, expiresAt, err = s.createSessionTx(ctx, q, createdUser.ID, clientType, authMethod, label)
		return err
	})
	if err != nil {
		return SessionResult{}, err
	}

	if s.logger != nil {
		s.logger.InfoContext(ctx, "user registered",
			slog.String("user_id", createdUser.PublicID),
			slog.String("role", string(grantedRole)),
		)
	}

	return buildSessionResult(createdUser, clientType, rawToken, expiresAt, s.enableJobsAPI)
}

// Logout revokes the caller's current session token.
func (s *Service) Logout(ctx context.Context, p authz.Principal, rawToken string) error {
	if err := authz.RequireAuthenticatedAllowPasswordChange(p); err != nil {
		return err
	}
	if rawToken != "" {
		if _, err := s.db.WriteQueries().DeleteSessionByTokenHash(ctx, identity.HashToken(rawToken)); err != nil {
			return fmt.Errorf("auth: delete session: %w", err)
		}
	}
	if s.logger != nil {
		s.logger.InfoContext(ctx, "user logged out", slog.String("user_id", p.PublicID))
	}
	return nil
}

// ConfirmPasswordReset verifies a single-use reset token, updates the user's password,
// revokes all active reset tokens and sessions for that user, and clears must_change_password.
func (s *Service) ConfirmPasswordReset(ctx context.Context, input ConfirmResetInput) error {
	if err := s.limiter.AllowResetConfirm(input.ClientIP); err != nil {
		return err
	}

	token := strings.TrimSpace(input.Token)
	if token == "" {
		return ErrInvalidResetToken
	}
	if issue := ValidatePasswordForCreate("newPassword", input.NewPassword); issue != nil {
		return &ValidationError{Issues: []ValidationIssue{*issue}}
	}

	row, err := s.db.ReadQueries().GetPasswordResetTokenByHash(ctx, identity.HashToken(token))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrInvalidResetToken
		}
		return fmt.Errorf("auth: lookup reset token: %w", err)
	}

	now := s.nowFn().Unix()
	if row.UsedAt.Valid || row.RevokedAt.Valid || row.ExpiresAt <= now || row.UserDisabledAt.Valid {
		return ErrInvalidResetToken
	}

	newHash, err := s.hasher.Hash(ctx, input.NewPassword)
	if err != nil {
		return err
	}

	err = s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		userRow, err := q.GetUserByID(ctx, row.UserID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrInvalidResetToken
			}
			return fmt.Errorf("auth: tx lookup user: %w", err)
		}
		if userRow.DisabledAt.Valid {
			return ErrInvalidResetToken
		}

		rows, err := q.ConsumePasswordResetToken(ctx, sqlcgen.ConsumePasswordResetTokenParams{
			UsedAt:    sql.NullInt64{Int64: now, Valid: true},
			ID:        row.ID,
			ExpiresAt: now,
		})
		if err != nil {
			return fmt.Errorf("auth: consume reset token: %w", err)
		}
		if rows == 0 {
			return ErrInvalidResetToken
		}

		if _, err := q.RevokeActiveResetTokensForUser(ctx, sqlcgen.RevokeActiveResetTokensForUserParams{
			RevokedAt: sql.NullInt64{Int64: now, Valid: true},
			UserID:    row.UserID,
		}); err != nil {
			return fmt.Errorf("auth: revoke sibling reset tokens: %w", err)
		}

		if _, err := q.UpdateUserPasswordByID(ctx, sqlcgen.UpdateUserPasswordByIDParams{
			PasswordHash:      sql.NullString{String: newHash, Valid: true},
			PasswordUpdatedAt: sql.NullInt64{Int64: now, Valid: true},
			UpdatedAt:         now,
			ID:                row.UserID,
		}); err != nil {
			return fmt.Errorf("auth: update password: %w", err)
		}

		if _, err := q.DeleteAllSessionsByUserID(ctx, row.UserID); err != nil {
			return fmt.Errorf("auth: revoke user sessions: %w", err)
		}
		return nil
	})
	if err != nil {
		return err
	}

	if s.logger != nil {
		s.logger.InfoContext(ctx, "password reset completed", slog.String("user_id", row.UserPublicID))
	}
	return nil
}

// ReplaceAllSessionsTx creates a fresh session for userID and revokes all other sessions inside an existing tx.
func (s *Service) ReplaceAllSessionsTx(
	ctx context.Context,
	q *sqlcgen.Queries,
	userID int64,
	kind string,
	label string,
) (rawToken string, newSessionID int64, newSessionPublicID string, expiresAt int64, err error) {
	rawToken, newSessionID, newSessionPublicID, expiresAt, err = s.createSessionTx(ctx, q, userID, kind, authMethodPassword, label)
	if err != nil {
		return "", 0, "", 0, err
	}
	if _, err := q.DeleteOwnOtherSessions(ctx, sqlcgen.DeleteOwnOtherSessionsParams{
		UserID: userID,
		ID:     newSessionID,
	}); err != nil {
		return "", 0, "", 0, fmt.Errorf("auth: revoke other sessions: %w", err)
	}
	return rawToken, newSessionID, newSessionPublicID, expiresAt, nil
}

// StartCleanupLoop periodically prunes expired sessions and aged password reset tokens until ctx ends,
// returning a wait function that blocks until the background goroutine exits.
func (s *Service) StartCleanupLoop(ctx context.Context) func() {
	done := make(chan struct{})
	ticker := time.NewTicker(cleanupInterval)
	go func() {
		defer close(done)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				s.pruneExpired(ctx)
			}
		}
	}()
	return func() { <-done }
}

func (s *Service) pruneExpired(ctx context.Context) {
	now := s.nowFn().Unix()
	cutoff := now - int64(resetTokenRetention.Seconds())
	wq := s.db.WriteQueries()
	if _, err := wq.DeleteExpiredSessions(ctx, sqlcgen.DeleteExpiredSessionsParams{
		ExpiresAt:     now,
		IdleExpiresAt: now,
	}); err != nil && !errors.Is(err, context.Canceled) && s.logger != nil {
		s.logger.WarnContext(ctx, "prune expired sessions failed", slog.Any("error", err))
	}
	if _, err := wq.DeleteExpiredPasswordResetTokens(ctx, sqlcgen.DeleteExpiredPasswordResetTokensParams{
		ExpiresAt: now,
		UsedAt:    sql.NullInt64{Int64: cutoff, Valid: true},
		RevokedAt: sql.NullInt64{Int64: cutoff, Valid: true},
	}); err != nil && !errors.Is(err, context.Canceled) && s.logger != nil {
		s.logger.WarnContext(ctx, "prune expired password reset tokens failed", slog.Any("error", err))
	}
}

func (s *Service) createSessionTx(
	ctx context.Context,
	q *sqlcgen.Queries,
	userID int64,
	kind string,
	authMethod string,
	label string,
) (rawToken string, sessionID int64, sessionPublicID string, expiresAt int64, err error) {
	if kind == clientTypeBearer {
		rawToken, err = identity.GenerateBearerToken()
	} else {
		rawToken, err = identity.GenerateOpaqueToken()
	}
	if err != nil {
		return "", 0, "", 0, fmt.Errorf("auth: generate session token: %w", err)
	}
	sessionPublicID, err = publicid.New()
	if err != nil {
		return "", 0, "", 0, fmt.Errorf("auth: generate session public id: %w", err)
	}

	now := s.nowFn().Unix()
	expiresAt = now + int64(s.cfg.SessionTTL.Seconds())
	idleExpiresAt := min(now+int64(s.cfg.SessionIdleTTL.Seconds()), expiresAt)

	created, err := q.CreateSession(ctx, sqlcgen.CreateSessionParams{
		PublicID:      sessionPublicID,
		UserID:        userID,
		TokenHash:     identity.HashToken(rawToken),
		Kind:          kind,
		AuthMethod:    authMethod,
		Label:         identity.CleanSessionLabel(label),
		CreatedAt:     now,
		LastSeenAt:    now,
		IdleExpiresAt: idleExpiresAt,
		ExpiresAt:     expiresAt,
	})
	if err != nil {
		return "", 0, "", 0, fmt.Errorf("auth: insert session: %w", err)
	}

	if _, err := q.PruneExcessSessionsForUser(ctx, sqlcgen.PruneExcessSessionsForUserParams{
		UserID:   userID,
		UserID_2: userID,
		Keep:     maxSessionsPerUser,
	}); err != nil {
		return "", 0, "", 0, fmt.Errorf("auth: prune excess sessions: %w", err)
	}

	return rawToken, created.ID, created.PublicID, expiresAt, nil
}

func validateRegistrationFields(rawUsername, rawEmail, rawDisplayName, password string) (username, usernameNorm, email, emailNorm, displayName string, err error) {
	var issues []ValidationIssue
	var issue *ValidationIssue

	username, usernameNorm, issue = ValidateUsername(rawUsername)
	if issue != nil {
		issues = append(issues, *issue)
	}
	email, emailNorm, issue = ValidateOptionalEmail(rawEmail)
	if issue != nil {
		issues = append(issues, *issue)
	}
	displayName, issue = ValidateDisplayName(rawDisplayName)
	if issue != nil {
		issues = append(issues, *issue)
	}
	if pwIssue := ValidatePasswordForCreate("password", password); pwIssue != nil {
		issues = append(issues, *pwIssue)
	}
	if len(issues) > 0 {
		return "", "", "", "", "", &ValidationError{Issues: issues}
	}
	return username, usernameNorm, email, emailNorm, displayName, nil
}

func parseClientType(raw string) (string, error) {
	trimmed := strings.ToLower(strings.TrimSpace(raw))
	if trimmed == "" || trimmed == clientTypeWeb {
		return clientTypeWeb, nil
	}
	if trimmed == clientTypeBearer {
		return clientTypeBearer, nil
	}
	return "", &ValidationError{
		Issues: []ValidationIssue{{Field: "clientType", Code: "auth.client_type.invalid"}},
	}
}

func nullString(s string) sql.NullString {
	if s == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: s, Valid: true}
}

func mapUserUniqueErr(err error) error {
	if !db.IsUniqueViolation(err) {
		return fmt.Errorf("auth: create user: %w", err)
	}
	if db.IsUniqueViolationOn(err, "email_norm") {
		return ErrEmailTaken
	}
	return ErrUsernameTaken
}

func buildSessionResult(
	row sqlcgen.CreateUserRow,
	kind string,
	rawToken string,
	expiresAt int64,
	enableJobsAPI bool,
) (SessionResult, error) {
	role, err := authz.ParseGlobalRole(row.GlobalRole)
	if err != nil {
		return SessionResult{}, fmt.Errorf("auth: parse created role: %w", err)
	}
	uid, err := db.NewUserID(row.ID)
	if err != nil {
		return SessionResult{}, fmt.Errorf("auth: created user id: %w", err)
	}
	p, err := authz.Authenticated(uid, row.PublicID, 0, "", kind, role, row.MustChangePassword != 0)
	if err != nil {
		return SessionResult{}, fmt.Errorf("auth: construct created principal: %w", err)
	}
	res := SessionResult{
		User: AuthenticatedUser{
			ID:                 row.PublicID,
			Username:           row.Username,
			Email:              row.Email.String,
			DisplayName:        row.DisplayName,
			GlobalRole:         role,
			MustChangePassword: row.MustChangePassword != 0,
			Capabilities:       authz.EffectiveCapabilities(p, enableJobsAPI),
		},
		Kind:      kind,
		Token:     rawToken,
		ExpiresAt: expiresAt,
	}
	if kind == clientTypeBearer {
		res.AccessToken = rawToken
	}
	return res, nil
}
