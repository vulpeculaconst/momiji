package auth_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/vulpeculaconst/momiji/internal/auth"
	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/config"
	"github.com/vulpeculaconst/momiji/internal/db"
	"github.com/vulpeculaconst/momiji/internal/db/dbtest"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/identity"
	"github.com/vulpeculaconst/momiji/internal/server"
)

type busyPasswordHasher struct{}

func (busyPasswordHasher) Hash(context.Context, string) (string, error) {
	return "", identity.ErrPasswordHasherBusy
}

func (busyPasswordHasher) Verify(context.Context, string, string) (bool, error) {
	return false, identity.ErrPasswordHasherBusy
}

func (busyPasswordHasher) VerifyDummy(context.Context, string) error {
	return identity.ErrPasswordHasherBusy
}

type authTestEnv struct {
	handler http.Handler
	db      *db.DB
	svc     *auth.Service
	hasher  *auth.Hasher
	logBuf  *bytes.Buffer
	cfg     config.AuthConfig
}

func newAuthTestEnv(t *testing.T, mutateCfg func(*config.AuthConfig)) *authTestEnv {
	t.Helper()
	ctx := t.Context()

	database := dbtest.Open(t)

	cfg := config.AuthConfig{
		RegistrationMode:     "invite",
		AllowInitialSetup:    true,
		SetupToken:           "0123456789abcdef0123456789abcdef",
		PublicLexiconRead:    false,
		AllowInsecureCookies: false,
		SessionTTL:           24 * time.Hour,
		SessionIdleTTL:       12 * time.Hour,
		ResetTokenTTL:        30 * time.Minute,
		ResetTokenMaxTTL:     24 * time.Hour,
		Argon2MaxConcurrent:  2,
	}
	if mutateCfg != nil {
		mutateCfg(&cfg)
	}

	var logBuf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logBuf, nil))
	hasher, err := auth.NewHasherWithParams(cfg.Argon2MaxConcurrent, auth.Argon2Params{
		MemoryKiB: 1024,
		Time:      1,
		Threads:   1,
	})
	if err != nil {
		t.Fatalf("NewHasher: %v", err)
	}
	setupMgr, err := auth.NewSetupTokenManager(ctx, database, cfg.AllowInitialSetup, cfg.SetupToken, logger)
	if err != nil {
		t.Fatalf("NewSetupTokenManager: %v", err)
	}
	limiter, err := auth.NewRateLimiter(cfg.TrustedProxies)
	if err != nil {
		t.Fatalf("NewRateLimiter: %v", err)
	}

	svc := auth.NewService(database, hasher, setupMgr, limiter, cfg, false, logger)
	authHandler := auth.NewHandler(svc, cfg.AllowInsecureCookies, cfg.SessionTTL, logger)

	httpHandler, err := server.NewServer(server.Options{
		Health:               database,
		Logger:               logger,
		AllowInsecureCookies: cfg.AllowInsecureCookies,
		Authenticator:        auth.NewAuthenticatorAdapter(svc),
		RegisterAPI: func(api huma.API) {
			authHandler.Register(api)
			huma.Get(api, "/api/v1/protected-ping", func(ctx context.Context, _ *struct{}) (*struct {
				Body struct {
					UserID string `json:"userId"`
				}
			}, error,
			) {
				p := authz.PrincipalFromContext(ctx)
				if err := authz.RequireAuthenticated(p); err != nil {
					return nil, huma.Error401Unauthorized("auth required")
				}
				out := &struct {
					Body struct {
						UserID string `json:"userId"`
					}
				}{}
				out.Body.UserID = p.PublicID
				return out, nil
			})
		},
	})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}

	return &authTestEnv{
		handler: httpHandler,
		db:      database,
		svc:     svc,
		hasher:  hasher,
		logBuf:  &logBuf,
		cfg:     cfg,
	}
}

func doJSON(t *testing.T, h http.Handler, method, path, body string, cookies []*http.Cookie, bearer string) *httptest.ResponseRecorder {
	t.Helper()
	var reqBody *strings.Reader
	if body != "" {
		reqBody = strings.NewReader(body)
	} else {
		reqBody = strings.NewReader("")
	}
	req := httptest.NewRequest(method, path, reqBody)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if method != http.MethodGet && method != http.MethodHead {
		req.Header.Set("Sec-Fetch-Site", "same-origin")
	}
	for _, c := range cookies {
		req.AddCookie(c)
	}
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestSetupRaceAndFailClosed(t *testing.T) {
	t.Parallel()
	t.Run("disabled setup returns setupRequired=false and 404", func(t *testing.T) {
		env := newAuthTestEnv(t, func(c *config.AuthConfig) {
			c.AllowInitialSetup = false
		})
		statusRec := doJSON(t, env.handler, http.MethodGet, "/api/v1/auth/status", "", nil, "")
		if statusRec.Code != http.StatusOK || !strings.Contains(statusRec.Body.String(), `"setupRequired":false`) {
			t.Fatalf("status = %d %s", statusRec.Code, statusRec.Body.String())
		}
		setupRec := doJSON(t, env.handler, http.MethodPost, "/api/v1/auth/setup", `{
			"setupToken":"0123456789abcdef0123456789abcdef",
			"username":"admin1",
			"password":"very-strong-password-123"
		}`, nil, "")
		if setupRec.Code != http.StatusNotFound {
			t.Fatalf("disabled setup status = %d, want 404; body=%s", setupRec.Code, setupRec.Body.String())
		}
	})

	t.Run("concurrent setup claims exactly once", func(t *testing.T) {
		env := newAuthTestEnv(t, nil)
		var wg sync.WaitGroup
		codes := make(chan int, 3)
		for i := range 3 {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				rec := doJSON(t, env.handler, http.MethodPost, "/api/v1/auth/setup", `{
					"setupToken":"0123456789abcdef0123456789abcdef",
					"username":"admin`+string(rune('a'+idx))+`",
					"password":"very-strong-password-123"
				}`, nil, "")
				codes <- rec.Code
			}(i)
		}
		wg.Wait()
		close(codes)

		created := 0
		notFound := 0
		for code := range codes {
			switch code {
			case http.StatusCreated:
				created++
			case http.StatusNotFound:
				notFound++
			default:
				t.Fatalf("unexpected setup status %d", code)
			}
		}
		if created != 1 || notFound != 2 {
			t.Fatalf("concurrent setup results: created=%d notFound=%d, want 1/2", created, notFound)
		}
	})
}

func TestLoginRegisterTransportBindingAndReset(t *testing.T) {
	t.Parallel()
	env := newAuthTestEnv(t, func(c *config.AuthConfig) {
		c.RegistrationMode = "invite"
	})
	ctx := t.Context()

	// Complete setup first.
	setupRec := doJSON(t, env.handler, http.MethodPost, "/api/v1/auth/setup", `{
		"setupToken":"0123456789abcdef0123456789abcdef",
		"username":"AdminOne",
		"email":"Admin@Example.ORG",
		"password":"very-strong-password-123"
	}`, nil, "")
	if setupRec.Code != http.StatusCreated {
		t.Fatalf("setup = %d %s", setupRec.Code, setupRec.Body.String())
	}
	setupCookies := setupRec.Result().Cookies()
	if len(setupCookies) != 1 || setupCookies[0].Name != server.SessionCookieName(false) || !setupCookies[0].HttpOnly || !setupCookies[0].Secure {
		t.Fatalf("unexpected setup cookie: %+v", setupCookies)
	}

	// Missing/invalid invite collapses to 403 auth.invite_invalid before username uniqueness checks.
	regBad := doJSON(t, env.handler, http.MethodPost, "/api/v1/auth/register", `{
		"username":"AdminOne",
		"password":"another-strong-password-123",
		"inviteToken":"bad-token"
	}`, nil, "")
	if regBad.Code != http.StatusForbidden || !strings.Contains(regBad.Body.String(), `"auth.invite_invalid"`) {
		t.Fatalf("bad invite register = %d %s", regBad.Code, regBad.Body.String())
	}

	// Create a valid 1-use invite in DB.
	invRaw := "valid-invite-token-123456"
	invDigest := sha256.Sum256([]byte(invRaw))
	if _, err := env.db.WriteQueries().CreateRegistrationInvite(ctx, sqlcgen.CreateRegistrationInviteParams{
		PublicID:    "invTest000000002",
		TokenHash:   invDigest[:],
		GrantedRole: "user",
		MaxUses:     sql.NullInt64{Int64: 1, Valid: true},
		CreatedAt:   time.Now().Unix(),
	}); err != nil {
		t.Fatalf("CreateRegistrationInvite: %v", err)
	}

	// Register via invite as bearer client.
	regOK := doJSON(t, env.handler, http.MethodPost, "/api/v1/auth/register", `{
		"username":"StudentOne",
		"email":"student@example.org",
		"password":"student-strong-password-123",
		"inviteToken":"valid-invite-token-123456",
		"clientType":"bearer",
		"label":"expo-ios"
	}`, nil, "")
	if regOK.Code != http.StatusCreated {
		t.Fatalf("register = %d %s", regOK.Code, regOK.Body.String())
	}
	var regPayload struct {
		AccessToken string `json:"accessToken"`
		User        struct {
			ID string `json:"id"`
		} `json:"user"`
	}
	if err := json.Unmarshal(regOK.Body.Bytes(), &regPayload); err != nil {
		t.Fatalf("unmarshal register: %v", err)
	}
	if regPayload.AccessToken == "" {
		t.Fatal("expected non-empty accessToken for bearer register")
	}

	// Exhausted invite collapses to 403 auth.invite_invalid.
	regExhausted := doJSON(t, env.handler, http.MethodPost, "/api/v1/auth/register", `{
		"username":"StudentTwo",
		"password":"student-strong-password-123",
		"inviteToken":"valid-invite-token-123456"
	}`, nil, "")
	if regExhausted.Code != http.StatusForbidden || !strings.Contains(regExhausted.Body.String(), `"auth.invite_invalid"`) {
		t.Fatalf("exhausted invite = %d %s", regExhausted.Code, regExhausted.Body.String())
	}

	// Bearer token cannot be used as cookie and vice versa.
	pingBearerAsCookie := doJSON(t, env.handler, http.MethodGet, "/api/v1/protected-ping", "", []*http.Cookie{{
		Name:  server.SessionCookieName(false),
		Value: regPayload.AccessToken,
	}}, "")
	if pingBearerAsCookie.Code != http.StatusUnauthorized {
		t.Fatalf("bearer token in cookie = %d, want 401", pingBearerAsCookie.Code)
	}

	// Valid bearer works.
	pingBearer := doJSON(t, env.handler, http.MethodGet, "/api/v1/protected-ping", "", nil, regPayload.AccessToken)
	if pingBearer.Code != http.StatusOK {
		t.Fatalf("valid bearer ping = %d %s", pingBearer.Code, pingBearer.Body.String())
	}

	// Case-insensitive email login works as web cookie.
	loginEmail := doJSON(t, env.handler, http.MethodPost, "/api/v1/auth/login", `{
		"identifier":"ADMIN@example.org",
		"password":"very-strong-password-123"
	}`, nil, "")
	if loginEmail.Code != http.StatusOK {
		t.Fatalf("email login = %d %s", loginEmail.Code, loginEmail.Body.String())
	}
	webCookies := loginEmail.Result().Cookies()

	// Web cookie rejected as Bearer.
	pingCookieAsBearer := doJSON(t, env.handler, http.MethodGet, "/api/v1/protected-ping", "", nil, webCookies[0].Value)
	if pingCookieAsBearer.Code != http.StatusUnauthorized {
		t.Fatalf("web cookie in bearer = %d, want 401", pingCookieAsBearer.Code)
	}

	// Logout clears session.
	logoutRec := doJSON(t, env.handler, http.MethodPost, "/api/v1/auth/logout", "", webCookies, "")
	if logoutRec.Code != http.StatusNoContent {
		t.Fatalf("logout = %d %s", logoutRec.Code, logoutRec.Body.String())
	}
	pingAfterLogout := doJSON(t, env.handler, http.MethodGet, "/api/v1/protected-ping", "", webCookies, "")
	if pingAfterLogout.Code != http.StatusUnauthorized {
		t.Fatalf("ping after logout = %d, want 401", pingAfterLogout.Code)
	}

	// Password reset token consumes once, updates password, and revokes all sessions.
	studentRow, err := env.db.ReadQueries().GetUserByPublicID(ctx, regPayload.User.ID)
	if err != nil {
		t.Fatalf("GetUserByPublicID: %v", err)
	}
	resetRaw := "reset-token-secret-123456"
	resetDigest := sha256.Sum256([]byte(resetRaw))
	now := time.Now().Unix()
	if _, err := env.db.WriteQueries().CreatePasswordResetToken(ctx, sqlcgen.CreatePasswordResetTokenParams{
		PublicID:  "rstTest000000002",
		UserID:    studentRow.ID,
		TokenHash: resetDigest[:],
		Source:    "cli",
		ExpiresAt: now + 1800,
		CreatedAt: now,
	}); err != nil {
		t.Fatalf("CreatePasswordResetToken: %v", err)
	}

	confirmRec := doJSON(t, env.handler, http.MethodPost, "/api/v1/auth/password-reset/confirm", `{
		"token":"reset-token-secret-123456",
		"newPassword":"brand-new-strong-password-999"
	}`, nil, "")
	if confirmRec.Code != http.StatusNoContent {
		t.Fatalf("reset confirm = %d %s", confirmRec.Code, confirmRec.Body.String())
	}
	// Re-using reset token fails.
	confirmAgain := doJSON(t, env.handler, http.MethodPost, "/api/v1/auth/password-reset/confirm", `{
		"token":"reset-token-secret-123456",
		"newPassword":"another-strong-password-999"
	}`, nil, "")
	if confirmAgain.Code != http.StatusForbidden {
		t.Fatalf("reused reset token = %d, want 403", confirmAgain.Code)
	}
	// Existing bearer session was revoked by reset.
	pingAfterReset := doJSON(t, env.handler, http.MethodGet, "/api/v1/protected-ping", "", nil, regPayload.AccessToken)
	if pingAfterReset.Code != http.StatusUnauthorized {
		t.Fatalf("bearer after reset = %d, want 401", pingAfterReset.Code)
	}
}

func TestBearerNoSetCookieOpenClosedModesIdleExpiryAndRateLimit(t *testing.T) {
	t.Parallel()
	t.Run("bearer login/register/logout emit no Set-Cookie and open vs closed registration modes work", func(t *testing.T) {
		envOpen := newAuthTestEnv(t, func(c *config.AuthConfig) {
			c.RegistrationMode = "open"
		})
		// Setup admin first.
		setupRec := doJSON(t, envOpen.handler, http.MethodPost, "/api/v1/auth/setup", `{
			"setupToken":"0123456789abcdef0123456789abcdef",
			"username":"openadmin",
			"password":"very-strong-password-123"
		}`, nil, "")
		if setupRec.Code != http.StatusCreated {
			t.Fatalf("setup = %d %s", setupRec.Code, setupRec.Body.String())
		}

		// Open registration without invite token succeeds for bearer and sets NO Set-Cookie header.
		regBearer := doJSON(t, envOpen.handler, http.MethodPost, "/api/v1/auth/register", `{
			"username":"OpenLearner",
			"password":"learner-strong-password-123",
			"clientType":"bearer",
			"label":"android"
		}`, nil, "")
		if regBearer.Code != http.StatusCreated {
			t.Fatalf("open bearer register = %d %s", regBearer.Code, regBearer.Body.String())
		}
		if cookies := regBearer.Header().Values("Set-Cookie"); len(cookies) != 0 {
			t.Fatalf("bearer register emitted Set-Cookie: %v", cookies)
		}
		var regBody struct {
			AccessToken string `json:"accessToken"`
		}
		_ = json.Unmarshal(regBearer.Body.Bytes(), &regBody)
		if !strings.HasPrefix(regBody.AccessToken, "momiji_tok_") {
			t.Fatalf("bearer accessToken = %q, want momiji_tok_ prefix", regBody.AccessToken)
		}

		// Bearer login emits NO Set-Cookie header.
		loginBearer := doJSON(t, envOpen.handler, http.MethodPost, "/api/v1/auth/login", `{
			"identifier":"OpenLearner",
			"password":"learner-strong-password-123",
			"clientType":"bearer"
		}`, nil, "")
		if loginBearer.Code != http.StatusOK {
			t.Fatalf("bearer login = %d %s", loginBearer.Code, loginBearer.Body.String())
		}
		if cookies := loginBearer.Header().Values("Set-Cookie"); len(cookies) != 0 {
			t.Fatalf("bearer login emitted Set-Cookie: %v", cookies)
		}

		// Bearer logout emits NO Set-Cookie header (unlike web cookie logout).
		logoutBearer := doJSON(t, envOpen.handler, http.MethodPost, "/api/v1/auth/logout", "", nil, regBody.AccessToken)
		if logoutBearer.Code != http.StatusNoContent {
			t.Fatalf("bearer logout = %d %s", logoutBearer.Code, logoutBearer.Body.String())
		}
		if cookies := logoutBearer.Header().Values("Set-Cookie"); len(cookies) != 0 {
			t.Fatalf("bearer logout emitted Set-Cookie: %v", cookies)
		}

		// Closed mode rejects registration even with an invite token (403 auth.registration_closed).
		envClosed := newAuthTestEnv(t, func(c *config.AuthConfig) {
			c.RegistrationMode = "closed"
		})
		_ = doJSON(t, envClosed.handler, http.MethodPost, "/api/v1/auth/setup", `{
			"setupToken":"0123456789abcdef0123456789abcdef",
			"username":"closedadmin",
			"password":"very-strong-password-123"
		}`, nil, "")
		closedReg := doJSON(t, envClosed.handler, http.MethodPost, "/api/v1/auth/register", `{
			"username":"ClosedUser",
			"password":"learner-strong-password-123"
		}`, nil, "")
		if closedReg.Code != http.StatusForbidden || !strings.Contains(closedReg.Body.String(), `"auth.registration_closed"`) {
			t.Fatalf("closed register = %d %s", closedReg.Code, closedReg.Body.String())
		}
	})

	t.Run("multi-header X-Forwarded-For cannot spoof rate limit and returns 429 + Retry-After", func(t *testing.T) {
		env := newAuthTestEnv(t, func(c *config.AuthConfig) {
			c.TrustedProxies = []netip.Prefix{netip.MustParsePrefix("192.0.2.0/24")}
		})
		_ = doJSON(t, env.handler, http.MethodPost, "/api/v1/auth/setup", `{
			"setupToken":"0123456789abcdef0123456789abcdef",
			"username":"rladmin",
			"password":"very-strong-password-123"
		}`, nil, "")

		// Burst is 10 per IP; send 12 failed logins with different usernames and a spoofed first XFF header
		// while the rightmost untrusted hop stays 198.51.100.77.
		var got429 *httptest.ResponseRecorder
		for i := range 12 {
			req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{
				"identifier":"unknown-`+string(rune('a'+i))+`",
				"password":"wrong-password-12345"
			}`))
			req.RemoteAddr = "192.0.2.10:12345"
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Sec-Fetch-Site", "same-origin")
			req.Header.Add("X-Forwarded-For", "203.0.113."+string(rune('1'+i)))
			req.Header.Add("X-Forwarded-For", "198.51.100.77")
			rec := httptest.NewRecorder()
			env.handler.ServeHTTP(rec, req)
			if rec.Code == http.StatusTooManyRequests {
				got429 = rec
				break
			}
		}
		if got429 == nil {
			t.Fatal("expected 429 rate limit across multi-header XFF requests")
		}
		if got429.Header().Get("Retry-After") == "" {
			t.Errorf("429 missing Retry-After header: %v", got429.Header())
		}
	})

	t.Run("hasher busy returns 503 auth.hasher_busy with Retry-After", func(t *testing.T) {
		ctx := t.Context()
		database := dbtest.Open(t)
		cfg := config.AuthConfig{
			RegistrationMode:     "invite",
			AllowInitialSetup:    true,
			SetupToken:           "0123456789abcdef0123456789abcdef",
			PublicLexiconRead:    false,
			AllowInsecureCookies: false,
			SessionTTL:           24 * time.Hour,
			SessionIdleTTL:       12 * time.Hour,
			ResetTokenTTL:        30 * time.Minute,
			ResetTokenMaxTTL:     24 * time.Hour,
			Argon2MaxConcurrent:  1,
		}
		logger := slog.New(slog.DiscardHandler)
		setupMgr, err := auth.NewSetupTokenManager(ctx, database, cfg.AllowInitialSetup, cfg.SetupToken, logger)
		if err != nil {
			t.Fatalf("NewSetupTokenManager: %v", err)
		}
		limiter, err := auth.NewRateLimiter(cfg.TrustedProxies)
		if err != nil {
			t.Fatalf("NewRateLimiter: %v", err)
		}
		svc := auth.NewService(database, busyPasswordHasher{}, setupMgr, limiter, cfg, false, logger)
		authHandler := auth.NewHandler(svc, cfg.AllowInsecureCookies, cfg.SessionTTL, logger)
		httpHandler, err := server.NewServer(server.Options{
			Health:               database,
			Logger:               logger,
			AllowInsecureCookies: cfg.AllowInsecureCookies,
			Authenticator:        auth.NewAuthenticatorAdapter(svc),
			RegisterAPI:          authHandler.Register,
		})
		if err != nil {
			t.Fatalf("NewServer: %v", err)
		}

		rec := doJSON(t, httpHandler, http.MethodPost, "/api/v1/auth/login", `{
			"identifier":"busyadmin",
			"password":"wrong-password-123456"
		}`, nil, "")
		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("login with busy hasher = %d %s, want 503", rec.Code, rec.Body.String())
		}
		if !strings.Contains(rec.Body.String(), `"service_unavailable"`) {
			t.Fatalf("expected service_unavailable code, got %s", rec.Body.String())
		}
		if rec.Header().Get("Retry-After") == "" {
			t.Fatal("expected Retry-After header on 503 service_unavailable")
		}
	})

	t.Run("idle expiry rejects stale sessions and TouchSessionByID slides expiry", func(t *testing.T) {
		ctx := t.Context()
		env := newAuthTestEnv(t, func(c *config.AuthConfig) {
			c.SessionTTL = 24 * time.Hour
			c.SessionIdleTTL = 1 * time.Hour
		})
		setupRec := doJSON(t, env.handler, http.MethodPost, "/api/v1/auth/setup", `{
			"setupToken":"0123456789abcdef0123456789abcdef",
			"username":"idleadmin",
			"password":"very-strong-password-123"
		}`, nil, "")
		if setupRec.Code != http.StatusCreated {
			t.Fatalf("setup = %d %s", setupRec.Code, setupRec.Body.String())
		}
		var setupPayload struct {
			User struct {
				ID string `json:"id"`
			} `json:"user"`
		}
		_ = json.Unmarshal(setupRec.Body.Bytes(), &setupPayload)
		userRow, err := env.db.ReadQueries().GetUserByPublicID(ctx, setupPayload.User.ID)
		if err != nil {
			t.Fatalf("GetUserByPublicID: %v", err)
		}

		// Seed a near-idle web session (remaining idle < SessionIdleTTL/2) -> ping succeeds and TouchSessionByID slides it forward.
		now := time.Now().Unix()
		slideRaw := "web-slide-token-0123456789abcdef"
		slideHash := sha256.Sum256([]byte(slideRaw))
		if _, err := env.db.WriteQueries().CreateSession(ctx, sqlcgen.CreateSessionParams{
			PublicID:      "sesIdleSlide0001",
			UserID:        userRow.ID,
			TokenHash:     slideHash[:],
			Kind:          "web",
			AuthMethod:    "password",
			Label:         "slide",
			CreatedAt:     now - 3500,
			LastSeenAt:    now - 3500,
			IdleExpiresAt: now + 100,
			ExpiresAt:     now + 86400,
		}); err != nil {
			t.Fatalf("CreateSession(slide): %v", err)
		}
		slideCookies := []*http.Cookie{{Name: server.SessionCookieName(false), Value: slideRaw}}
		pingSlide := doJSON(t, env.handler, http.MethodGet, "/api/v1/protected-ping", "", slideCookies, "")
		if pingSlide.Code != http.StatusOK {
			t.Fatalf("pingSlide = %d %s", pingSlide.Code, pingSlide.Body.String())
		}
		updatedSess, err := env.db.ReadQueries().GetSessionWithUserByTokenHash(ctx, slideHash[:])
		if err != nil {
			t.Fatalf("GetSessionWithUserByTokenHash: %v", err)
		}
		if updatedSess.IdleExpiresAt <= now+1000 {
			t.Fatalf("expected TouchSessionByID to slide idle_expires_at past %d, got %d", now+1000, updatedSess.IdleExpiresAt)
		}

		// Seed an already-idle-expired session -> must fail 401.
		expiredRaw := "web-expired-token-0123456789abcd"
		expiredHash := sha256.Sum256([]byte(expiredRaw))
		if _, err := env.db.WriteQueries().CreateSession(ctx, sqlcgen.CreateSessionParams{
			PublicID:      "sesIdleExpire001",
			UserID:        userRow.ID,
			TokenHash:     expiredHash[:],
			Kind:          "web",
			AuthMethod:    "password",
			Label:         "expired",
			CreatedAt:     now - 7200,
			LastSeenAt:    now - 7200,
			IdleExpiresAt: now - 10,
			ExpiresAt:     now + 86400,
		}); err != nil {
			t.Fatalf("CreateSession(expired): %v", err)
		}
		pingExpired := doJSON(t, env.handler, http.MethodGet, "/api/v1/protected-ping", "", []*http.Cookie{{
			Name:  server.SessionCookieName(false),
			Value: expiredRaw,
		}}, "")
		if pingExpired.Code != http.StatusUnauthorized {
			t.Fatalf("expired idle session ping = %d, want 401", pingExpired.Code)
		}
	})
}
