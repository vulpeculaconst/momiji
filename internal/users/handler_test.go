package users_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/vulpeculaconst/momiji/internal/auth"
	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/config"
	"github.com/vulpeculaconst/momiji/internal/db"
	"github.com/vulpeculaconst/momiji/internal/server"
	"github.com/vulpeculaconst/momiji/internal/users"
)

type usersTestEnv struct {
	handler http.Handler
	db      *db.DB
	svc     *users.Service
}

func newUsersTestEnv(t *testing.T) *usersTestEnv {
	t.Helper()
	ctx := t.Context()

	database, err := db.Open(ctx, filepath.Join(t.TempDir(), "users.db"))
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })
	if err := database.Migrate(ctx); err != nil {
		t.Fatalf("db.Migrate: %v", err)
	}

	cfg := config.AuthConfig{
		RegistrationMode:     "invite",
		AllowInitialSetup:    true,
		SetupToken:           "0123456789abcdef0123456789abcdef",
		AllowInsecureCookies: false,
		SessionTTL:           24 * time.Hour,
		SessionIdleTTL:       12 * time.Hour,
		ResetTokenTTL:        30 * time.Minute,
		ResetTokenMaxTTL:     2 * time.Hour,
		InviteTTL:            14 * 24 * time.Hour,
		Argon2MaxConcurrent:  2,
		PublicBaseURL:        "https://momiji.example.org",
	}

	var logBuf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logBuf, nil))
	hasher, err := auth.NewHasher(cfg.Argon2MaxConcurrent)
	if err != nil {
		t.Fatalf("NewHasher: %v", err)
	}
	setupMgr, err := auth.NewSetupTokenManager(ctx, database, cfg.AllowInitialSetup, cfg.SetupToken, logger)
	if err != nil {
		t.Fatalf("NewSetupTokenManager: %v", err)
	}
	limiter, err := auth.NewRateLimiter(nil)
	if err != nil {
		t.Fatalf("NewRateLimiter: %v", err)
	}

	authSvc := auth.NewService(database, hasher, setupMgr, limiter, cfg, true, logger)
	usersSvc := users.NewService(database, hasher, authSvc, limiter, cfg, true, logger)

	authHandler := auth.NewHandler(authSvc, cfg.AllowInsecureCookies, cfg.SessionTTL, logger)
	usersHandler := users.NewHandler(usersSvc, cfg.AllowInsecureCookies, cfg.SessionTTL, logger)

	httpHandler, err := server.NewServer(server.Options{
		Health:               database,
		Logger:               logger,
		AllowInsecureCookies: cfg.AllowInsecureCookies,
		Authenticator:        auth.NewAuthenticatorAdapter(authSvc),
		RegisterAPI: func(api huma.API) {
			authHandler.Register(api)
			usersHandler.Register(api)
		},
	})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}

	return &usersTestEnv{
		handler: httpHandler,
		db:      database,
		svc:     usersSvc,
	}
}

func doReq(t *testing.T, h http.Handler, method, path, body string, cookies []*http.Cookie, bearer string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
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

func TestMePasswordRotationSessionsAndIDOR(t *testing.T) {
	env := newUsersTestEnv(t)

	// Setup initial admin.
	setupRec := doReq(t, env.handler, http.MethodPost, "/api/v1/auth/setup", `{
		"setupToken":"0123456789abcdef0123456789abcdef",
		"username":"admin1",
		"password":"admin-password-very-strong"
	}`, nil, "")
	if setupRec.Code != http.StatusCreated {
		t.Fatalf("setup = %d %s", setupRec.Code, setupRec.Body.String())
	}
	adminCookies := setupRec.Result().Cookies()

	// Admin creates alice with temporary password + mustChangePassword=true.
	createAlice := doReq(t, env.handler, http.MethodPost, "/api/v1/admin/users", `{
		"username":"alice",
		"email":"alice@example.org",
		"password":"alice-temp-password-123",
		"mustChangePassword":true
	}`, adminCookies, "")
	if createAlice.Code != http.StatusCreated {
		t.Fatalf("create alice = %d %s", createAlice.Code, createAlice.Body.String())
	}

	// Alice logs in -> gets web session + bearer session.
	aliceLogin1 := doReq(t, env.handler, http.MethodPost, "/api/v1/auth/login", `{
		"identifier":"alice",
		"password":"alice-temp-password-123",
		"clientType":"web",
		"label":"laptop"
	}`, nil, "")
	if aliceLogin1.Code != http.StatusOK {
		t.Fatalf("alice login1 = %d %s", aliceLogin1.Code, aliceLogin1.Body.String())
	}
	aliceWebCookies := aliceLogin1.Result().Cookies()

	aliceLogin2 := doReq(t, env.handler, http.MethodPost, "/api/v1/auth/login", `{
		"identifier":"alice",
		"password":"alice-temp-password-123",
		"clientType":"bearer",
		"label":"phone"
	}`, nil, "")
	var bearerPayload struct {
		AccessToken string `json:"accessToken"`
	}
	_ = json.Unmarshal(aliceLogin2.Body.Bytes(), &bearerPayload)

	// While mustChangePassword=true: GET /me allowed, GET /me/sessions blocked with 403.
	meAllowed := doReq(t, env.handler, http.MethodGet, "/api/v1/me", "", aliceWebCookies, "")
	if meAllowed.Code != http.StatusOK || !strings.Contains(meAllowed.Body.String(), `"mustChangePassword":true`) {
		t.Fatalf("GET /me while mustChange = %d %s", meAllowed.Code, meAllowed.Body.String())
	}
	sessBlocked := doReq(t, env.handler, http.MethodGet, "/api/v1/me/sessions", "", aliceWebCookies, "")
	if sessBlocked.Code != http.StatusForbidden || !strings.Contains(sessBlocked.Body.String(), `"auth.password_change_required"`) {
		t.Fatalf("GET /me/sessions while mustChange = %d %s", sessBlocked.Code, sessBlocked.Body.String())
	}

	// Wrong currentPassword returns 403 (NOT 401!) and does NOT invalidate session.
	wrongPW := doReq(t, env.handler, http.MethodPost, "/api/v1/me/password", `{
		"currentPassword":"wrong-password-123",
		"newPassword":"alice-new-strong-password-456"
	}`, aliceWebCookies, "")
	if wrongPW.Code != http.StatusForbidden || !strings.Contains(wrongPW.Body.String(), `"auth.invalid_current_password"`) {
		t.Fatalf("wrong currentPassword = %d %s", wrongPW.Code, wrongPW.Body.String())
	}

	// Correct password change clears flag, rotates web cookie, and revokes bearer session.
	changeOK := doReq(t, env.handler, http.MethodPost, "/api/v1/me/password", `{
		"currentPassword":"alice-temp-password-123",
		"newPassword":"alice-new-strong-password-456"
	}`, aliceWebCookies, "")
	if changeOK.Code != http.StatusOK || !strings.Contains(changeOK.Body.String(), `"mustChangePassword":false`) {
		t.Fatalf("changePassword = %d %s", changeOK.Code, changeOK.Body.String())
	}
	aliceRotatedCookies := changeOK.Result().Cookies()

	// Old web cookie & old bearer token are now invalid.
	if rec := doReq(t, env.handler, http.MethodGet, "/api/v1/me", "", aliceWebCookies, ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("old web cookie after pw change = %d, want 401", rec.Code)
	}
	if rec := doReq(t, env.handler, http.MethodGet, "/api/v1/me", "", nil, bearerPayload.AccessToken); rec.Code != http.StatusUnauthorized {
		t.Fatalf("old bearer after pw change = %d, want 401", rec.Code)
	}

	// Alice lists sessions using rotated cookie.
	aliceSessRec := doReq(t, env.handler, http.MethodGet, "/api/v1/me/sessions", "", aliceRotatedCookies, "")
	if aliceSessRec.Code != http.StatusOK {
		t.Fatalf("alice list sessions = %d %s", aliceSessRec.Code, aliceSessRec.Body.String())
	}
	var aliceSessions struct {
		Items []struct {
			ID      string `json:"id"`
			Current bool   `json:"current"`
		} `json:"items"`
	}
	_ = json.Unmarshal(aliceSessRec.Body.Bytes(), &aliceSessions)
	if len(aliceSessions.Items) != 1 || !aliceSessions.Items[0].Current {
		t.Fatalf("expected 1 current session for alice, got %+v", aliceSessions.Items)
	}

	// Cross-tenant IDOR: admin trying to delete alice's session via /me/sessions/{id} gets 404.
	idorRec := doReq(t, env.handler, http.MethodDelete, "/api/v1/me/sessions/"+aliceSessions.Items[0].ID, "", adminCookies, "")
	if idorRec.Code != http.StatusNotFound {
		t.Fatalf("cross-tenant session delete = %d, want 404; body=%s", idorRec.Code, idorRec.Body.String())
	}

	// Non-admin alice cannot call /admin/users (403).
	nonAdminRec := doReq(t, env.handler, http.MethodGet, "/api/v1/admin/users", "", aliceRotatedCookies, "")
	if nonAdminRec.Code != http.StatusForbidden {
		t.Fatalf("alice GET /admin/users = %d, want 403", nonAdminRec.Code)
	}
}

func TestAdminUserInvariantsResetLinksAndInvites(t *testing.T) {
	env := newUsersTestEnv(t)

	setupRec := doReq(t, env.handler, http.MethodPost, "/api/v1/auth/setup", `{
		"setupToken":"0123456789abcdef0123456789abcdef",
		"username":"admin1",
		"password":"admin-password-very-strong"
	}`, nil, "")
	adminCookies := setupRec.Result().Cookies()
	var setupPayload struct {
		User struct {
			ID string `json:"id"`
		} `json:"user"`
	}
	_ = json.Unmarshal(setupRec.Body.Bytes(), &setupPayload)

	// Create a pending admin with reset link (password_hash IS NULL -> NOT a usable admin yet!).
	createPendingAdmin := doReq(t, env.handler, http.MethodPost, "/api/v1/admin/users", `{
		"username":"admin2",
		"globalRole":"admin",
		"generateResetLink":true,
		"resetLinkTtlSeconds":600
	}`, adminCookies, "")
	if createPendingAdmin.Code != http.StatusCreated {
		t.Fatalf("create pending admin = %d %s", createPendingAdmin.Code, createPendingAdmin.Body.String())
	}
	var createdAdmin2 struct {
		User struct {
			ID string `json:"id"`
		} `json:"user"`
		ResetLink struct {
			Token string `json:"token"`
			Path  string `json:"path"`
			URL   string `json:"url"`
		} `json:"resetLink"`
	}
	_ = json.Unmarshal(createPendingAdmin.Body.Bytes(), &createdAdmin2)
	if !strings.HasPrefix(createdAdmin2.ResetLink.URL, "https://momiji.example.org/reset-password#") {
		t.Fatalf("unexpected resetLink URL: %+v", createdAdmin2.ResetLink)
	}

	// Admin1 cannot demote or disable self (409 admin.self_modification_forbidden).
	selfDemote := doReq(t, env.handler, http.MethodPatch, "/api/v1/admin/users/"+setupPayload.User.ID, `{
		"globalRole":"user"
	}`, adminCookies, "")
	if selfDemote.Code != http.StatusConflict || !strings.Contains(selfDemote.Body.String(), `"admin.self_modification_forbidden"`) {
		t.Fatalf("self demote = %d %s", selfDemote.Code, selfDemote.Body.String())
	}

	// Complete admin2's reset link so admin2 becomes usable, then admin2 tries to demote admin1 (succeeds),
	// then admin2 tries to demote self or create/use admin3 to verify last-admin protection.
	// Even better: BEFORE admin2 sets a password, test that admin2 (pending, password_hash IS NULL)
	// cannot protect admin1 if a third usable admin exists... Wait: verify via direct API:
	// First, set admin2's password via reset-confirm, log in as admin2, and verify admin2 CAN demote admin1;
	// then with admin2 as the sole usable admin, create admin3 (pending) and verify admin2 cannot demote admin2 (self)
	// AND create a usable admin3 so admin3 tries to demote admin2 when admin3 is disabled? No, test admin3 demoting admin2 when admin3 is curator? Wait: test directly by logging in as admin3, disabling admin2? Only 1 admin left -> last_admin_protected!
	// Specifically: while admin2 is still pending (password_hash IS NULL), create usable admin3, login as admin3,
	// try to demote admin1 -> 2 usable admins (admin1, admin3) -> succeeds, leaving admin3 as sole usable admin (admin2 is still pending!).
	// Wait: test that pending admin2 doesn't allow demoting admin1 if admin3 isn't created yet -> test via a second usable admin isn't needed if admin1 is demoted by... wait: only an admin can call PATCH /admin/users/{id}!
	// Let's have admin1 create usable admin3, login as admin3, demote admin1 (now only admin3 is usable, admin2 is pending!),
	// then confirm admin1 is user and admin2 is still pending, then... wait: admin3 cannot demote self because self_modification_forbidden triggers first.
	// Test CountActiveUsableAdmins directly by having admin3 demote admin1 while admin2 is pending (works because admin3 + admin1 = 2),
	// whereas if admin1 was the ONLY usable admin, system/CLI PatchUser cannot demote admin1 -> 409 admin.last_admin_protected!
	// Let's assert that right here via PATCH as admin2 after admin2 activates: activate admin2? No, keep admin2 pending and test admin1 cannot be demoted when only admin1 is usable:
	// Create bob (user), confirm bob is user.
	createBob := doReq(t, env.handler, http.MethodPost, "/api/v1/admin/users", `{
		"username":"bob",
		"password":"bob-password-very-strong",
		"globalRole":"user"
	}`, adminCookies, "")
	var bobPayload struct {
		User struct {
			ID string `json:"id"`
		} `json:"user"`
	}
	_ = json.Unmarshal(createBob.Body.Bytes(), &bobPayload)

	// Minting reset link with TTL exceeding server MaxTTL (2h) fails with 422.
	badTTL := doReq(t, env.handler, http.MethodPost, "/api/v1/admin/users/"+bobPayload.User.ID+"/reset-link", `{
		"ttlSeconds":86400
	}`, adminCookies, "")
	if badTTL.Code != http.StatusUnprocessableEntity {
		t.Fatalf("reset link over max TTL = %d, want 422; body=%s", badTTL.Code, badTTL.Body.String())
	}

	// Disable bob, then reset-link for disabled bob returns 409 user.disabled.
	disableBob := doReq(t, env.handler, http.MethodPatch, "/api/v1/admin/users/"+bobPayload.User.ID, `{
		"disabled":true
	}`, adminCookies, "")
	if disableBob.Code != http.StatusOK {
		t.Fatalf("disable bob = %d %s", disableBob.Code, disableBob.Body.String())
	}
	disabledReset := doReq(t, env.handler, http.MethodPost, "/api/v1/admin/users/"+bobPayload.User.ID+"/reset-link", `{}`, adminCookies, "")
	if disabledReset.Code != http.StatusConflict || !strings.Contains(disabledReset.Body.String(), `"user.disabled"`) {
		t.Fatalf("reset link on disabled user = %d %s", disabledReset.Code, disabledReset.Body.String())
	}

	// Invite role cannot be admin (422), curator succeeds, and revoke works once (204 then 404).
	adminInvite := doReq(t, env.handler, http.MethodPost, "/api/v1/admin/invites", `{
		"role":"admin"
	}`, adminCookies, "")
	if adminInvite.Code != http.StatusUnprocessableEntity {
		t.Fatalf("admin-role invite = %d, want 422; body=%s", adminInvite.Code, adminInvite.Body.String())
	}

	curatorInvite := doReq(t, env.handler, http.MethodPost, "/api/v1/admin/invites", `{
		"role":"curator",
		"maxUses":2,
		"note":"cohort curator"
	}`, adminCookies, "")
	if curatorInvite.Code != http.StatusCreated {
		t.Fatalf("curator invite = %d %s", curatorInvite.Code, curatorInvite.Body.String())
	}
	var invPayload struct {
		Invite struct {
			ID string `json:"id"`
		} `json:"invite"`
	}
	_ = json.Unmarshal(curatorInvite.Body.Bytes(), &invPayload)

	revokeInv := doReq(t, env.handler, http.MethodDelete, "/api/v1/admin/invites/"+invPayload.Invite.ID, "", adminCookies, "")
	if revokeInv.Code != http.StatusNoContent {
		t.Fatalf("revoke invite = %d %s", revokeInv.Code, revokeInv.Body.String())
	}
	revokeAgain := doReq(t, env.handler, http.MethodDelete, "/api/v1/admin/invites/"+invPayload.Invite.ID, "", adminCookies, "")
	if revokeAgain.Code != http.StatusNotFound {
		t.Fatalf("revoke invite twice = %d, want 404", revokeAgain.Code)
	}
}

func TestLastAdminMeEndpointsAndAdminQueries(t *testing.T) {
	env := newUsersTestEnv(t)
	ctx := t.Context()

	// Setup admin1 (sole usable admin).
	setupRec := doReq(t, env.handler, http.MethodPost, "/api/v1/auth/setup", `{
		"setupToken":"0123456789abcdef0123456789abcdef",
		"username":"admin1",
		"password":"admin-password-very-strong"
	}`, nil, "")
	if setupRec.Code != http.StatusCreated {
		t.Fatalf("setup = %d %s", setupRec.Code, setupRec.Body.String())
	}
	adminCookies := setupRec.Result().Cookies()
	var setupPayload struct {
		User struct {
			ID string `json:"id"`
		} `json:"user"`
	}
	_ = json.Unmarshal(setupRec.Body.Bytes(), &setupPayload)

	// Create pending admin2 (password_hash IS NULL -> does NOT count as usable admin).
	createPending := doReq(t, env.handler, http.MethodPost, "/api/v1/admin/users", `{
		"username":"pendingadmin",
		"globalRole":"admin",
		"generateResetLink":true
	}`, adminCookies, "")
	if createPending.Code != http.StatusCreated {
		t.Fatalf("create pending admin = %d %s", createPending.Code, createPending.Body.String())
	}

	// Demoting or disabling sole usable admin1 via system caller must fail with ErrLastAdminProtected
	// even though pendingadmin exists.
	if _, err := env.svc.AdminPatchUser(ctx, authz.System("test"), setupPayload.User.ID, users.AdminPatchUserInput{
		HasGlobalRole: true,
		GlobalRole:    authz.RoleUser,
	}); !errors.Is(err, users.ErrLastAdminProtected) {
		t.Fatalf("expected ErrLastAdminProtected when demoting sole usable admin, got %v", err)
	}

	// Create active users charlie and dana + 1 invite for search/filter/pagination coverage.
	for _, u := range []struct {
		username string
		role     string
	}{
		{"charlie", "curator"},
		{"dana", "user"},
	} {
		rec := doReq(t, env.handler, http.MethodPost, "/api/v1/admin/users", `{
			"username":"`+u.username+`",
			"email":"`+u.username+`@example.org",
			"password":"very-strong-password-123",
			"globalRole":"`+u.role+`"
		}`, adminCookies, "")
		if rec.Code != http.StatusCreated {
			t.Fatalf("create %s = %d %s", u.username, rec.Code, rec.Body.String())
		}
	}
	invRec := doReq(t, env.handler, http.MethodPost, "/api/v1/admin/invites", `{
		"role":"user",
		"note":"cohort-list"
	}`, adminCookies, "")
	if invRec.Code != http.StatusCreated {
		t.Fatalf("create invite = %d %s", invRec.Code, invRec.Body.String())
	}

	// GET /api/v1/admin/invites lists created invite.
	listInv := doReq(t, env.handler, http.MethodGet, "/api/v1/admin/invites", "", adminCookies, "")
	if listInv.Code != http.StatusOK || !strings.Contains(listInv.Body.String(), `"cohort-list"`) {
		t.Fatalf("GET /admin/invites = %d %s", listInv.Code, listInv.Body.String())
	}

	// GET /api/v1/admin/users supports limit=1 cursor pagination and search filters.
	page1 := doReq(t, env.handler, http.MethodGet, "/api/v1/admin/users?limit=2&status=active", "", adminCookies, "")
	if page1.Code != http.StatusOK {
		t.Fatalf("page1 = %d %s", page1.Code, page1.Body.String())
	}
	var p1 struct {
		Items []struct {
			ID       string `json:"id"`
			Username string `json:"username"`
		} `json:"items"`
		NextCursor string `json:"nextCursor"`
		Total      int64  `json:"total"`
	}
	_ = json.Unmarshal(page1.Body.Bytes(), &p1)
	if len(p1.Items) != 2 || p1.NextCursor == "" || p1.Total < 3 {
		t.Fatalf("unexpected page1 payload: %+v", p1)
	}
	page2 := doReq(t, env.handler, http.MethodGet, "/api/v1/admin/users?limit=2&status=active&cursor="+p1.NextCursor, "", adminCookies, "")
	if page2.Code != http.StatusOK {
		t.Fatalf("page2 = %d %s", page2.Code, page2.Body.String())
	}
	filtered := doReq(t, env.handler, http.MethodGet, "/api/v1/admin/users?q=charlie&role=curator", "", adminCookies, "")
	if filtered.Code != http.StatusOK || !strings.Contains(filtered.Body.String(), `"charlie"`) || strings.Contains(filtered.Body.String(), `"dana"`) {
		t.Fatalf("filtered search = %d %s", filtered.Code, filtered.Body.String())
	}

	// Charlie logs in with web + bearer, updates profile via PATCH /api/v1/me, changes password via bearer (no Set-Cookie),
	// and revokes other sessions via POST /api/v1/me/sessions/revoke-others.
	charlieWeb := doReq(t, env.handler, http.MethodPost, "/api/v1/auth/login", `{
		"identifier":"charlie",
		"password":"very-strong-password-123",
		"label":"charlie-web"
	}`, nil, "")
	if charlieWeb.Code != http.StatusOK {
		t.Fatalf("charlie web login = %d %s", charlieWeb.Code, charlieWeb.Body.String())
	}
	charlieCookies := charlieWeb.Result().Cookies()

	charlieBearer := doReq(t, env.handler, http.MethodPost, "/api/v1/auth/login", `{
		"identifier":"charlie",
		"password":"very-strong-password-123",
		"clientType":"bearer",
		"label":"charlie-cli"
	}`, nil, "")
	var cb struct {
		AccessToken string `json:"accessToken"`
		User        struct {
			ID string `json:"id"`
		} `json:"user"`
	}
	_ = json.Unmarshal(charlieBearer.Body.Bytes(), &cb)

	patchMe := doReq(t, env.handler, http.MethodPatch, "/api/v1/me", `{
		"displayName":"Charlie Curator",
		"email":"charlie2@example.org"
	}`, charlieCookies, "")
	if patchMe.Code != http.StatusOK || !strings.Contains(patchMe.Body.String(), `"Charlie Curator"`) || !strings.Contains(patchMe.Body.String(), `"charlie2@example.org"`) {
		t.Fatalf("PATCH /me = %d %s", patchMe.Code, patchMe.Body.String())
	}

	revokeOthers := doReq(t, env.handler, http.MethodPost, "/api/v1/me/sessions/revoke-others", "", charlieCookies, "")
	if revokeOthers.Code != http.StatusNoContent {
		t.Fatalf("revoke-others = %d %s", revokeOthers.Code, revokeOthers.Body.String())
	}
	if rec := doReq(t, env.handler, http.MethodGet, "/api/v1/me", "", nil, cb.AccessToken); rec.Code != http.StatusUnauthorized {
		t.Fatalf("bearer after revoke-others = %d, want 401", rec.Code)
	}

	// Re-login bearer, change password via bearer -> NO Set-Cookie header!
	charlieBearer2 := doReq(t, env.handler, http.MethodPost, "/api/v1/auth/login", `{
		"identifier":"charlie",
		"password":"very-strong-password-123",
		"clientType":"bearer"
	}`, nil, "")
	var cb2 struct {
		AccessToken string `json:"accessToken"`
	}
	_ = json.Unmarshal(charlieBearer2.Body.Bytes(), &cb2)

	pwBearer := doReq(t, env.handler, http.MethodPost, "/api/v1/me/password", `{
		"currentPassword":"very-strong-password-123",
		"newPassword":"charlie-brand-new-password-456"
	}`, nil, cb2.AccessToken)
	if pwBearer.Code != http.StatusOK {
		t.Fatalf("bearer POST /me/password = %d %s", pwBearer.Code, pwBearer.Body.String())
	}
	if sc := pwBearer.Header().Values("Set-Cookie"); len(sc) != 0 {
		t.Fatalf("bearer POST /me/password emitted Set-Cookie: %v", sc)
	}
	var pwBody struct {
		AccessToken string `json:"accessToken"`
	}
	_ = json.Unmarshal(pwBearer.Body.Bytes(), &pwBody)
	if !strings.HasPrefix(pwBody.AccessToken, "momiji_tok_") {
		t.Fatalf("rotated bearer accessToken = %q, want momiji_tok_ prefix", pwBody.AccessToken)
	}

	// Admin revokes all of charlie's sessions via POST /api/v1/admin/users/{userId}/revoke-sessions.
	adminRevoke := doReq(t, env.handler, http.MethodPost, "/api/v1/admin/users/"+cb.User.ID+"/revoke-sessions", "", adminCookies, "")
	if adminRevoke.Code != http.StatusNoContent {
		t.Fatalf("admin revoke-sessions = %d %s", adminRevoke.Code, adminRevoke.Body.String())
	}
	if rec := doReq(t, env.handler, http.MethodGet, "/api/v1/me", "", nil, pwBody.AccessToken); rec.Code != http.StatusUnauthorized {
		t.Fatalf("charlie bearer after admin revoke-sessions = %d, want 401", rec.Code)
	}
}

func TestAdminConfigAndConfiguredInviteTTL(t *testing.T) {
	env := newUsersTestEnv(t)
	ctx := t.Context()

	uid, err := db.NewUserID(1)
	if err != nil {
		t.Fatalf("NewUserID: %v", err)
	}
	userPrincipal, err := authz.Authenticated(uid, "u1", 1, "s1", "web", authz.RoleUser, false)
	if err != nil {
		t.Fatalf("Authenticated(user): %v", err)
	}
	curatorPrincipal, err := authz.Authenticated(uid, "u2", 2, "s2", "web", authz.RoleCurator, false)
	if err != nil {
		t.Fatalf("Authenticated(curator): %v", err)
	}
	adminRotPrincipal, err := authz.Authenticated(uid, "u3", 3, "s3", "web", authz.RoleAdmin, true)
	if err != nil {
		t.Fatalf("Authenticated(admin mustChange): %v", err)
	}

	// Service authorization checks.
	if _, err := env.svc.GetAdminConfig(ctx, authz.Anonymous()); !errors.Is(err, authz.ErrUnauthenticated) {
		t.Fatalf("GetAdminConfig(anonymous) = %v, want ErrUnauthenticated", err)
	}
	if _, err := env.svc.GetAdminConfig(ctx, userPrincipal); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("GetAdminConfig(user) = %v, want ErrForbidden", err)
	}
	if _, err := env.svc.GetAdminConfig(ctx, curatorPrincipal); !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("GetAdminConfig(curator) = %v, want ErrForbidden", err)
	}
	if _, err := env.svc.GetAdminConfig(ctx, adminRotPrincipal); !errors.Is(err, authz.ErrPasswordChangeRequired) {
		t.Fatalf("GetAdminConfig(admin mustChange) = %v, want ErrPasswordChangeRequired", err)
	}

	svcCfg, err := env.svc.GetAdminConfig(ctx, authz.System("test"))
	if err != nil {
		t.Fatalf("GetAdminConfig(system): %v", err)
	}
	if svcCfg.ResetLinkDefaultTTL != 30*time.Minute ||
		svcCfg.ResetLinkMaxTTL != 2*time.Hour ||
		svcCfg.InviteDefaultTTL != 14*24*time.Hour ||
		svcCfg.RegistrationMode != "invite" {
		t.Fatalf("unexpected service AdminConfig: %+v", svcCfg)
	}

	// CreateInvite with nil TTL uses configured InviteTTL (14d).
	createdInv, err := env.svc.CreateInvite(ctx, authz.System("test"), users.CreateInviteInput{
		GrantedRole: authz.RoleUser,
		Note:        "configured-ttl",
	})
	if err != nil {
		t.Fatalf("CreateInvite: %v", err)
	}
	if createdInv.Invite.ExpiresAt == nil {
		t.Fatal("expected non-nil Invite.ExpiresAt")
	}
	gotTTL := createdInv.Invite.ExpiresAt.Sub(createdInv.Invite.CreatedAt)
	if gotTTL != 14*24*time.Hour {
		t.Fatalf("CreateInvite default TTL = %s, want 14d", gotTTL)
	}

	// HTTP 401 unauthenticated.
	if rec := doReq(t, env.handler, http.MethodGet, "/api/v1/admin/config", "", nil, ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated GET /api/v1/admin/config = %d, want 401", rec.Code)
	}

	// Setup admin and create regular + curator users.
	setupRec := doReq(t, env.handler, http.MethodPost, "/api/v1/auth/setup", `{
		"setupToken":"0123456789abcdef0123456789abcdef",
		"username":"admin1",
		"password":"admin-password-very-strong"
	}`, nil, "")
	if setupRec.Code != http.StatusCreated {
		t.Fatalf("setup = %d %s", setupRec.Code, setupRec.Body.String())
	}
	adminCookies := setupRec.Result().Cookies()

	for _, u := range []struct {
		name string
		role string
	}{
		{"regular1", "user"},
		{"curator1", "curator"},
	} {
		createRec := doReq(t, env.handler, http.MethodPost, "/api/v1/admin/users", `{
			"username":"`+u.name+`",
			"password":"very-strong-password-123",
			"globalRole":"`+u.role+`"
		}`, adminCookies, "")
		if createRec.Code != http.StatusCreated {
			t.Fatalf("create %s = %d %s", u.name, createRec.Code, createRec.Body.String())
		}
		loginRec := doReq(t, env.handler, http.MethodPost, "/api/v1/auth/login", `{
			"identifier":"`+u.name+`",
			"password":"very-strong-password-123"
		}`, nil, "")
		if loginRec.Code != http.StatusOK {
			t.Fatalf("login %s = %d %s", u.name, loginRec.Code, loginRec.Body.String())
		}
		forbiddenRec := doReq(t, env.handler, http.MethodGet, "/api/v1/admin/config", "", loginRec.Result().Cookies(), "")
		if forbiddenRec.Code != http.StatusForbidden {
			t.Fatalf("%s GET /api/v1/admin/config = %d, want 403; body=%s", u.name, forbiddenRec.Code, forbiddenRec.Body.String())
		}
	}

	// Admin 200 OK returns exact JSON fields.
	adminRec := doReq(t, env.handler, http.MethodGet, "/api/v1/admin/config", "", adminCookies, "")
	if adminRec.Code != http.StatusOK {
		t.Fatalf("admin GET /api/v1/admin/config = %d %s", adminRec.Code, adminRec.Body.String())
	}
	var payload struct {
		ResetLinkDefaultTTLSeconds int64  `json:"resetLinkDefaultTtlSeconds"`
		ResetLinkMaxTTLSeconds     int64  `json:"resetLinkMaxTtlSeconds"`
		InviteDefaultTTLSeconds    int64  `json:"inviteDefaultTtlSeconds"`
		RegistrationMode           string `json:"registrationMode"`
	}
	if err := json.Unmarshal(adminRec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode admin config JSON: %v", err)
	}
	if payload.ResetLinkDefaultTTLSeconds != 1800 ||
		payload.ResetLinkMaxTTLSeconds != 7200 ||
		payload.InviteDefaultTTLSeconds != 1209600 ||
		payload.RegistrationMode != "invite" {
		t.Fatalf("unexpected admin config payload: %+v", payload)
	}

	// Public /api/v1/auth/status must NEVER expose admin TTL bounds.
	statusRec := doReq(t, env.handler, http.MethodGet, "/api/v1/auth/status", "", nil, "")
	if statusRec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/auth/status = %d %s", statusRec.Code, statusRec.Body.String())
	}
	statusBody := statusRec.Body.String()
	for _, forbiddenField := range []string{"resetLinkDefaultTtlSeconds", "resetLinkMaxTtlSeconds", "inviteDefaultTtlSeconds"} {
		if strings.Contains(statusBody, forbiddenField) {
			t.Fatalf("public /api/v1/auth/status unexpectedly exposed %q: %s", forbiddenField, statusBody)
		}
	}
}
