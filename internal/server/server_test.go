package server_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/danielgtaylor/huma/v2"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/db"
	"github.com/vulpeculaconst/momiji/internal/server"
)

func testSPAFS() fstest.MapFS {
	return fstest.MapFS{
		"index.html":           {Data: []byte(`<!doctype html><html><script src="/theme-init.js"></script><body><div id="root"></div></body></html>`)},
		"theme-init.js":        {Data: []byte(`console.log("theme");`)},
		"sw.js":                {Data: []byte(`self.addEventListener("fetch",()=>{});`)},
		"registerSW.js":        {Data: []byte(`navigator.serviceWorker.register("/sw.js");`)},
		"manifest.webmanifest": {Data: []byte(`{"name":"Momiji"}`)},
		"icons/favicon.svg":    {Data: []byte(`<svg></svg>`)},
		"assets/app-123.js":    {Data: []byte(`console.log("app");`)},
		"assets/app-123.js.map": {
			Data: []byte(`{}`),
		},
		".gitkeep": {Data: []byte(``)},
	}
}

func newServerTestEnv(
	t *testing.T,
	opts server.Options,
	spaOpts server.SPAOptions,
	logOut io.Writer,
) (http.Handler, *db.DB) {
	t.Helper()
	ctx := t.Context()

	dbPath := filepath.Join(t.TempDir(), "test.db")
	database, err := db.Open(ctx, dbPath)
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	t.Cleanup(func() {
		_ = database.Close()
	})
	if err := database.Migrate(ctx); err != nil {
		t.Fatalf("db.Migrate: %v", err)
	}

	if logOut == nil {
		logOut = io.Discard
	}
	opts.Health = database
	opts.Logger = slog.New(slog.NewJSONHandler(logOut, nil))
	if opts.SPA == nil {
		opts.SPA = server.NewSPAHandler(testSPAFS(), spaOpts)
	}

	handler, err := server.NewServer(opts)
	if err != nil {
		t.Fatalf("server.NewServer: %v", err)
	}
	return handler, database
}

func TestHealthzAndDegraded(t *testing.T) {
	handler, database := newServerTestEnv(t, server.Options{}, server.SPAOptions{}, nil)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("GET /healthz status = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "application/json") {
		t.Fatalf("Content-Type = %q, want application/json", ct)
	}
	if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
		t.Fatalf("Cache-Control = %q, want no-store", cc)
	}

	var payload map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("unmarshal /healthz body: %v", err)
	}
	if payload["status"] != "ok" {
		t.Fatalf("status = %q, want ok", payload["status"])
	}

	if err := database.Close(); err != nil {
		t.Fatalf("database.Close: %v", err)
	}
	rec2 := httptest.NewRecorder()
	handler.ServeHTTP(rec2, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rec2.Code != http.StatusServiceUnavailable {
		t.Fatalf("GET /healthz after close = %d, want 503", rec2.Code)
	}
	if err := json.Unmarshal(rec2.Body.Bytes(), &payload); err != nil {
		t.Fatalf("unmarshal degraded /healthz body: %v", err)
	}
	if payload["status"] != "degraded" {
		t.Fatalf("degraded status = %q, want degraded", payload["status"])
	}
}

func TestStrictCSPStaticPWACacheAndSPAFallback(t *testing.T) {
	handler, _ := newServerTestEnv(t, server.Options{}, server.SPAOptions{}, nil)

	// Root document serves index.html with strict CSP and no-cache.
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET / status = %d, want 200", rec.Code)
	}
	if cc := rec.Header().Get("Cache-Control"); cc != "no-cache" {
		t.Fatalf("GET / Cache-Control = %q, want no-cache", cc)
	}
	if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Errorf("X-Content-Type-Options = %q", got)
	}
	if got := rec.Header().Get("Referrer-Policy"); got != "strict-origin-when-cross-origin" {
		t.Errorf("Referrer-Policy = %q", got)
	}
	if got := rec.Header().Get("Permissions-Policy"); got != "camera=(), microphone=(), geolocation=()" {
		t.Errorf("Permissions-Policy = %q", got)
	}
	if got := rec.Header().Get("X-Request-ID"); len(got) != 32 {
		t.Errorf("X-Request-ID = %q, want 32-char hex", got)
	}

	csp := rec.Header().Get("Content-Security-Policy")
	for _, want := range []string{
		"default-src 'self'",
		"script-src 'self'",
		"style-src 'self'",
		"img-src 'self' data: blob:",
		"font-src 'self'",
		"connect-src 'self'",
		"worker-src 'self'",
		"manifest-src 'self'",
		"form-action 'self'",
		"base-uri 'none'",
		"object-src 'none'",
		"frame-ancestors 'none'",
	} {
		if !strings.Contains(csp, want) {
			t.Fatalf("CSP %q missing %q", csp, want)
		}
	}
	if strings.Contains(csp, "'unsafe-inline'") || strings.Contains(csp, "'unsafe-eval'") {
		t.Fatalf("CSP %q must not contain unsafe-inline/unsafe-eval", csp)
	}

	// Hashed asset serves immutable.
	assetRec := httptest.NewRecorder()
	handler.ServeHTTP(assetRec, httptest.NewRequest(http.MethodGet, "/assets/app-123.js", nil))
	if assetRec.Code != http.StatusOK {
		t.Fatalf("GET /assets/app-123.js status = %d, want 200", assetRec.Code)
	}
	if cc := assetRec.Header().Get("Cache-Control"); cc != "public, max-age=31536000, immutable" {
		t.Errorf("asset Cache-Control = %q, want immutable", cc)
	}

	// PWA files serve with no-cache.
	for _, pwaPath := range []string{"/sw.js", "/registerSW.js", "/manifest.webmanifest", "/theme-init.js"} {
		pwaRec := httptest.NewRecorder()
		handler.ServeHTTP(pwaRec, httptest.NewRequest(http.MethodGet, pwaPath, nil))
		if pwaRec.Code != http.StatusOK {
			t.Fatalf("GET %s status = %d, want 200", pwaPath, pwaRec.Code)
		}
		if cc := pwaRec.Header().Get("Cache-Control"); cc != "no-cache" {
			t.Errorf("%s Cache-Control = %q, want no-cache", pwaPath, cc)
		}
	}

	// Deep link falls back to index.html.
	deepRec := httptest.NewRecorder()
	handler.ServeHTTP(deepRec, httptest.NewRequest(http.MethodGet, "/study/session", nil))
	if deepRec.Code != http.StatusOK || !strings.Contains(deepRec.Body.String(), `<div id="root"></div>`) {
		t.Fatalf("SPA deep link = (%d, %q), want 200 with index.html", deepRec.Code, deepRec.Body.String())
	}

	// Missing static asset with extension, dotfiles, maps, and directories return 404.
	for _, blocked := range []string{
		"/assets/missing.js",
		"/assets/app-123.js.map",
		"/.gitkeep",
		"/assets/",
		"/icons/",
	} {
		bRec := httptest.NewRecorder()
		handler.ServeHTTP(bRec, httptest.NewRequest(http.MethodGet, blocked, nil))
		if bRec.Code != http.StatusNotFound {
			t.Errorf("GET %s status = %d, want 404", blocked, bRec.Code)
		}
	}

	// Unknown /api/* routes return JSON 404 (never HTML) and /api/docs + /api/openapi.yaml are disabled by default.
	for _, apiPath := range []string{"/api/v1/does-not-exist", "/api/docs", "/api/openapi.yaml", "/api/openapi.json", "/api"} {
		apiRec := httptest.NewRecorder()
		handler.ServeHTTP(apiRec, httptest.NewRequest(http.MethodGet, apiPath, nil))
		if apiRec.Code != http.StatusNotFound {
			t.Fatalf("GET %s status = %d, want 404", apiPath, apiRec.Code)
		}
		if ct := apiRec.Header().Get("Content-Type"); !strings.Contains(ct, "application/json") {
			t.Fatalf("GET %s Content-Type = %q, want application/json", apiPath, ct)
		}
		var errBody struct {
			Code      string `json:"code"`
			RequestID string `json:"requestId"`
		}
		if err := json.Unmarshal(apiRec.Body.Bytes(), &errBody); err != nil {
			t.Fatalf("unmarshal %s: %v", apiPath, err)
		}
		if errBody.Code != "not_found" || errBody.RequestID == "" {
			t.Fatalf("GET %s unexpected JSON 404 payload: %+v", apiPath, errBody)
		}
	}
}

func TestExplicitOptionsCSRFJSONAndPanicRecovery(t *testing.T) {
	if _, err := server.NewServer(server.Options{TrustedOrigins: []string{"not a valid origin"}}); err == nil {
		t.Fatal("expected NewServer to fail on invalid trusted origin")
	}

	var logBuf bytes.Buffer
	handler, _ := newServerTestEnv(
		t,
		server.Options{
			TrustedOrigins: []string{"https://trusted.example"},
			ExposeOpenAPI:  true,
			RegisterAPI: func(api huma.API) {
				huma.Post(api, "/api/v1/ping", func(context.Context, *struct{}) (*struct{}, error) {
					return &struct{}{}, nil
				})
				huma.Get(api, "/api/v1/panic", func(context.Context, *struct{}) (*struct{}, error) {
					panic("unexpected api panic")
				})
			},
		},
		server.SPAOptions{DisableCache: true},
		&logBuf,
	)

	// DisableCache sets Cache-Control: no-store while keeping the exact same strict CSP.
	rootRec := httptest.NewRecorder()
	handler.ServeHTTP(rootRec, httptest.NewRequest(http.MethodGet, "/", nil))
	if cc := rootRec.Header().Get("Cache-Control"); cc != "no-store" {
		t.Errorf("DisableCache Cache-Control = %q, want no-store", cc)
	}
	if csp := rootRec.Header().Get("Content-Security-Policy"); strings.Contains(csp, "'unsafe-inline'") {
		t.Errorf("CSP must stay strict even with DisableCache/ExposeOpenAPI, got %q", csp)
	}

	// ExposeOpenAPI: true serves /api/openapi.yaml while keeping /api/docs disabled.
	specRec := httptest.NewRecorder()
	handler.ServeHTTP(specRec, httptest.NewRequest(http.MethodGet, "/api/openapi.yaml", nil))
	if specRec.Code != http.StatusOK || !strings.Contains(specRec.Body.String(), "Momiji API") {
		t.Errorf("GET /api/openapi.yaml = (%d, %q), want 200 with Momiji API", specRec.Code, specRec.Body.String())
	}

	docsRec := httptest.NewRecorder()
	handler.ServeHTTP(docsRec, httptest.NewRequest(http.MethodGet, "/api/docs", nil))
	if docsRec.Code != http.StatusNotFound {
		t.Errorf("GET /api/docs status = %d, want 404 (CDN docs disabled)", docsRec.Code)
	}

	// Cross-origin POST is rejected with structured JSON 403.
	csrfReq := httptest.NewRequest(http.MethodPost, "/api/v1/ping", nil)
	csrfReq.Host = "localhost:8080"
	csrfReq.Header.Set("Origin", "https://evil.example")
	csrfReq.Header.Set("Sec-Fetch-Site", "cross-site")
	csrfRec := httptest.NewRecorder()
	handler.ServeHTTP(csrfRec, csrfReq)
	if csrfRec.Code != http.StatusForbidden {
		t.Fatalf("cross-site POST status = %d, want 403", csrfRec.Code)
	}
	var csrfErr struct {
		Code      string `json:"code"`
		RequestID string `json:"requestId"`
	}
	if err := json.Unmarshal(csrfRec.Body.Bytes(), &csrfErr); err != nil {
		t.Fatalf("unmarshal CSRF 403: %v", err)
	}
	if csrfErr.Code != "csrf.blocked" || len(csrfErr.RequestID) != 32 {
		t.Fatalf("unexpected CSRF payload: %+v", csrfErr)
	}

	// Trusted origin is allowed.
	trustedReq := httptest.NewRequest(http.MethodPost, "/api/v1/ping", nil)
	trustedReq.Host = "localhost:8080"
	trustedReq.Header.Set("Origin", "https://trusted.example")
	trustedReq.Header.Set("Sec-Fetch-Site", "cross-site")
	trustedRec := httptest.NewRecorder()
	handler.ServeHTTP(trustedRec, trustedReq)
	if trustedRec.Code != http.StatusNoContent && trustedRec.Code != http.StatusOK {
		t.Errorf("trusted origin POST status = %d, want 200/204", trustedRec.Code)
	}

	// API panic recovery returns JSON 500 with requestId and logs stack + request_id.
	logBuf.Reset()
	panicRec := httptest.NewRecorder()
	handler.ServeHTTP(panicRec, httptest.NewRequest(http.MethodGet, "/api/v1/panic", nil))
	if panicRec.Code != http.StatusInternalServerError {
		t.Fatalf("GET /api/v1/panic status = %d, want 500", panicRec.Code)
	}
	if ct := panicRec.Header().Get("Content-Type"); !strings.Contains(ct, "application/json") {
		t.Fatalf("panic Content-Type = %q, want application/json", ct)
	}
	var panicErr struct {
		Code      string `json:"code"`
		RequestID string `json:"requestId"`
	}
	if err := json.Unmarshal(panicRec.Body.Bytes(), &panicErr); err != nil {
		t.Fatalf("unmarshal panic JSON: %v", err)
	}
	reqID := panicRec.Header().Get("X-Request-ID")
	if panicErr.Code != "internal_error" || panicErr.RequestID != reqID {
		t.Fatalf("unexpected panic payload: %+v (header request_id=%q)", panicErr, reqID)
	}
	if !strings.Contains(logBuf.String(), `"msg":"panic recovered"`) || !strings.Contains(logBuf.String(), `"request_id":"`+reqID+`"`) {
		t.Errorf("panic log missing request_id %q: %s", reqID, logBuf.String())
	}
}

func TestAccessLogLevels(t *testing.T) {
	ctx := t.Context()
	dbPath := filepath.Join(t.TempDir(), "test.db")
	database, err := db.Open(ctx, dbPath)
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	t.Cleanup(func() {
		_ = database.Close()
	})
	if err := database.Migrate(ctx); err != nil {
		t.Fatalf("db.Migrate: %v", err)
	}

	var logBuf bytes.Buffer
	handler, err := server.NewServer(server.Options{
		Health: database,
		SPA:    server.NewSPAHandler(testSPAFS(), server.SPAOptions{}),
		Logger: slog.New(slog.NewJSONHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelDebug})),
		RegisterAPI: func(api huma.API) {
			huma.Get(api, "/api/v1/ok", func(context.Context, *struct{}) (*struct{}, error) {
				return &struct{}{}, nil
			})
			huma.Post(api, "/api/v1/ok", func(
				_ context.Context,
				_ *struct {
					Body struct {
						Data string `json:"data"`
					}
				},
			) (*struct{}, error) {
				return &struct{}{}, nil
			})
			huma.Get(api, "/api/v1/boom", func(context.Context, *struct{}) (*struct{}, error) {
				return nil, huma.Error500InternalServerError("boom")
			})
		},
	})
	if err != nil {
		t.Fatalf("server.NewServer: %v", err)
	}

	type logEntry struct {
		Level  string `json:"level"`
		Msg    string `json:"msg"`
		Path   string `json:"path"`
		Status int    `json:"status"`
	}
	lastAccessLog := func(t *testing.T) logEntry {
		t.Helper()
		lines := strings.Split(strings.TrimSpace(logBuf.String()), "\n")
		for _, line := range slices.Backward(lines) {
			var entry logEntry
			if err := json.Unmarshal([]byte(line), &entry); err == nil && entry.Msg == "http request" {
				return entry
			}
		}
		t.Fatalf("no http request log found in:\n%s", logBuf.String())
		return logEntry{}
	}

	checkReq := func(req *http.Request, wantStatus int, wantLevel string) {
		t.Helper()
		logBuf.Reset()
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != wantStatus {
			t.Fatalf("%s %s status = %d, want %d", req.Method, req.URL.Path, rec.Code, wantStatus)
		}
		entry := lastAccessLog(t)
		if entry.Level != wantLevel || entry.Status != wantStatus {
			t.Fatalf("%s %s log = %+v, want level=%s status=%d", req.Method, req.URL.Path, entry, wantLevel, wantStatus)
		}
	}

	// Quiet static/health routes log at DEBUG when < 400.
	checkReq(httptest.NewRequest(http.MethodGet, "/healthz", nil), http.StatusOK, "DEBUG")
	checkReq(httptest.NewRequest(http.MethodGet, "/assets/app-123.js", nil), http.StatusOK, "DEBUG")
	checkReq(httptest.NewRequest(http.MethodGet, "/sw.js", nil), http.StatusOK, "DEBUG")
	checkReq(httptest.NewRequest(http.MethodGet, "/icons/favicon.svg", nil), http.StatusOK, "DEBUG")

	// Normal API 2xx and 404 log at INFO.
	checkReq(httptest.NewRequest(http.MethodGet, "/api/v1/ok", nil), http.StatusNoContent, "INFO")
	checkReq(httptest.NewRequest(http.MethodGet, "/api/v1/missing", nil), http.StatusNotFound, "INFO")

	// Security/rate/size rejections (403, 413) log at WARN.
	csrfReq := httptest.NewRequest(http.MethodPost, "/api/v1/ok", strings.NewReader(`{"data":"x"}`))
	csrfReq.Host = "localhost:8080"
	csrfReq.Header.Set("Origin", "https://evil.example")
	csrfReq.Header.Set("Sec-Fetch-Site", "cross-site")
	csrfReq.Header.Set("Content-Type", "application/json")
	checkReq(csrfReq, http.StatusForbidden, "WARN")

	oversized := `{"data":"` + strings.Repeat("a", (1<<20)+64) + `"}`
	bigReq := httptest.NewRequest(http.MethodPost, "/api/v1/ok", strings.NewReader(oversized))
	bigReq.Header.Set("Content-Type", "application/json")
	checkReq(bigReq, http.StatusRequestEntityTooLarge, "WARN")

	// 5xx responses (including degraded /healthz) log at ERROR.
	checkReq(httptest.NewRequest(http.MethodGet, "/api/v1/boom", nil), http.StatusInternalServerError, "ERROR")
	if err := database.Close(); err != nil {
		t.Fatalf("database.Close: %v", err)
	}
	checkReq(httptest.NewRequest(http.MethodGet, "/healthz", nil), http.StatusServiceUnavailable, "ERROR")
}

type stubAuthenticator struct {
	calls int
	fn    func(ctx context.Context, creds server.AuthCredentials) (authz.Principal, error)
}

func (s *stubAuthenticator) Authenticate(ctx context.Context, creds server.AuthCredentials) (authz.Principal, error) {
	s.calls++
	return s.fn(ctx, creds)
}

func TestAuthenticatorMiddlewareAndLogUserID(t *testing.T) {
	uid, err := db.NewUserID(7)
	if err != nil {
		t.Fatalf("NewUserID: %v", err)
	}
	principal, err := authz.Authenticated(uid, "usrTestAuth00001", 9, "sesTestAuth00001", "web", authz.RoleUser, false)
	if err != nil {
		t.Fatalf("authz.Authenticated: %v", err)
	}

	stub := &stubAuthenticator{
		fn: func(_ context.Context, creds server.AuthCredentials) (authz.Principal, error) {
			if creds.Kind == "bearer" && creds.Token == "good-bearer" {
				p := principal
				p.SessionKind = "bearer"
				return p, nil
			}
			if creds.Kind == "web" && creds.Token == "good-cookie" {
				return principal, nil
			}
			return authz.Anonymous(), nil
		},
	}

	var logBuf bytes.Buffer
	handler, _ := newServerTestEnv(t, server.Options{
		Authenticator:        stub,
		AllowInsecureCookies: false,
		RegisterAPI: func(api huma.API) {
			huma.Get(api, "/api/v1/whoami", func(ctx context.Context, _ *struct{}) (*struct {
				Body struct {
					UserID string `json:"userId"`
					Kind   string `json:"kind"`
				}
			}, error,
			) {
				p := authz.PrincipalFromContext(ctx)
				out := &struct {
					Body struct {
						UserID string `json:"userId"`
						Kind   string `json:"kind"`
					}
				}{}
				out.Body.UserID = p.PublicID
				out.Body.Kind = p.SessionKind
				return out, nil
			})
		},
	}, server.SPAOptions{}, &logBuf)

	// Static SPA and healthz must not invoke Authenticator.
	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/assets/app-123.js", nil))
	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if stub.calls != 0 {
		t.Fatalf("static/healthz invoked Authenticator %d times, want 0", stub.calls)
	}

	// Insecure cookie name must be ignored when AllowInsecureCookies=false.
	insecureReq := httptest.NewRequest(http.MethodGet, "/api/v1/whoami", nil)
	insecureReq.AddCookie(&http.Cookie{Name: server.SessionCookieName(true), Value: "good-cookie"})
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, insecureReq)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"userId":""`) {
		t.Fatalf("insecure cookie was accepted when AllowInsecureCookies=false: %s", rec.Body.String())
	}

	// Invalid Authorization header must NOT fall back to cookie.
	mixedReq := httptest.NewRequest(http.MethodGet, "/api/v1/whoami", nil)
	mixedReq.Header.Set("Authorization", "Bearer bad-token")
	mixedReq.AddCookie(&http.Cookie{Name: server.SessionCookieName(false), Value: "good-cookie"})
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, mixedReq)
	if !strings.Contains(rec.Body.String(), `"userId":""`) {
		t.Fatalf("invalid Authorization fell back to cookie: %s", rec.Body.String())
	}

	// Valid __Host- cookie populates principal, Vary header, and access-log user_id.
	logBuf.Reset()
	cookieReq := httptest.NewRequest(http.MethodGet, "/api/v1/whoami", nil)
	cookieReq.AddCookie(&http.Cookie{Name: server.SessionCookieName(false), Value: "good-cookie"})
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, cookieReq)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"userId":"usrTestAuth00001"`) {
		t.Fatalf("valid cookie failed: %s", rec.Body.String())
	}
	if !strings.Contains(rec.Header().Get("Vary"), "Cookie") {
		t.Errorf("Vary header missing Cookie: %q", rec.Header().Get("Vary"))
	}
	var logEntry map[string]any
	if err := json.Unmarshal(bytes.TrimSpace(logBuf.Bytes()), &logEntry); err != nil {
		t.Fatalf("unmarshal access log: %v", err)
	}
	if logEntry["user_id"] != "usrTestAuth00001" {
		t.Errorf("access log user_id = %v, want usrTestAuth00001", logEntry["user_id"])
	}
}

func TestAuthenticatorFailClosedBlankAuthAndMultiXFF(t *testing.T) {
	uid, err := db.NewUserID(7)
	if err != nil {
		t.Fatalf("NewUserID: %v", err)
	}
	principal, err := authz.Authenticated(uid, "usrTestAuth00001", 9, "sesTestAuth00001", "web", authz.RoleUser, false)
	if err != nil {
		t.Fatalf("authz.Authenticated: %v", err)
	}

	mode := "ok"
	var sawXFF string
	stub := &stubAuthenticator{
		fn: func(_ context.Context, creds server.AuthCredentials) (authz.Principal, error) {
			switch mode {
			case "db_error":
				return authz.Anonymous(), errors.New("sqlite busy")
			case "deadline":
				return authz.Anonymous(), context.DeadlineExceeded
			default:
				if creds.Kind == "web" && creds.Token == "good-cookie" {
					return principal, nil
				}
				return authz.Anonymous(), nil
			}
		},
	}

	var logBuf bytes.Buffer
	handler, _ := newServerTestEnv(t, server.Options{
		Authenticator:        stub,
		AllowInsecureCookies: false,
		RegisterAPI: func(api huma.API) {
			huma.Get(api, "/api/v1/inspect-ctx", func(ctx context.Context, _ *struct{}) (*struct {
				Body struct {
					UserID string `json:"userId"`
					XFF    string `json:"xff"`
				}
			}, error,
			) {
				sawXFF = server.ForwardedForFromContext(ctx)
				p := authz.PrincipalFromContext(ctx)
				out := &struct {
					Body struct {
						UserID string `json:"userId"`
						XFF    string `json:"xff"`
					}
				}{}
				out.Body.UserID = p.PublicID
				out.Body.XFF = sawXFF
				return out, nil
			})
		},
	}, server.SPAOptions{}, &logBuf)

	// 1. Literal blank Authorization header must NOT fall back to session cookie.
	reqBlankAuth := httptest.NewRequest(http.MethodGet, "/api/v1/inspect-ctx", nil)
	reqBlankAuth.Header.Set("Authorization", "")
	reqBlankAuth.AddCookie(&http.Cookie{Name: server.SessionCookieName(false), Value: "good-cookie"})
	recBlankAuth := httptest.NewRecorder()
	handler.ServeHTTP(recBlankAuth, reqBlankAuth)
	if recBlankAuth.Code != http.StatusOK || !strings.Contains(recBlankAuth.Body.String(), `"userId":""`) {
		t.Fatalf("blank Authorization fell back to cookie: %d %s", recBlankAuth.Code, recBlankAuth.Body.String())
	}

	// 2. Multi-header X-Forwarded-For values are joined cleanly into ForwardedForFromContext.
	reqMultiXFF := httptest.NewRequest(http.MethodGet, "/api/v1/inspect-ctx", nil)
	reqMultiXFF.Header.Add("X-Forwarded-For", "198.51.100.10")
	reqMultiXFF.Header.Add("X-Forwarded-For", "203.0.113.5")
	recMultiXFF := httptest.NewRecorder()
	handler.ServeHTTP(recMultiXFF, reqMultiXFF)
	if recMultiXFF.Code != http.StatusOK || sawXFF != "198.51.100.10, 203.0.113.5" {
		t.Fatalf("multi XFF = %q (%d %s), want joined header list", sawXFF, recMultiXFF.Code, recMultiXFF.Body.String())
	}

	// 3. DB error fails closed with 500 internal_error rather than treating caller as anonymous.
	mode = "db_error"
	logBuf.Reset()
	reqErr := httptest.NewRequest(http.MethodGet, "/api/v1/inspect-ctx", nil)
	reqErr.AddCookie(&http.Cookie{Name: server.SessionCookieName(false), Value: "good-cookie"})
	recErr := httptest.NewRecorder()
	handler.ServeHTTP(recErr, reqErr)
	if recErr.Code != http.StatusInternalServerError || !strings.Contains(recErr.Body.String(), `"internal_error"`) {
		t.Fatalf("authenticator DB error = %d %s, want 500 internal_error", recErr.Code, recErr.Body.String())
	}

	// 4. context.DeadlineExceeded returns 503 service_unavailable.
	mode = "deadline"
	reqDeadline := httptest.NewRequest(http.MethodGet, "/api/v1/inspect-ctx", nil)
	reqDeadline.AddCookie(&http.Cookie{Name: server.SessionCookieName(false), Value: "good-cookie"})
	recDeadline := httptest.NewRecorder()
	handler.ServeHTTP(recDeadline, reqDeadline)
	if recDeadline.Code != http.StatusServiceUnavailable || !strings.Contains(recDeadline.Body.String(), `"service_unavailable"`) {
		t.Fatalf("authenticator deadline = %d %s, want 503 service_unavailable", recDeadline.Code, recDeadline.Body.String())
	}
}

func TestMaxBodyBytesWithOverrides(t *testing.T) {
	overrides := map[string]int64{
		"POST /api/v1/large": 64,
	}
	mw := server.MaxBodyBytesWithOverrides(16, overrides)
	// Mutating caller's map after middleware construction must have no effect.
	overrides["POST /api/v1/large"] = 4
	overrides["POST /api/v1/other"] = 1024

	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, err := io.ReadAll(r.Body)
		if err != nil {
			if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
				w.WriteHeader(http.StatusRequestEntityTooLarge)
				return
			}
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
	h := mw(inner)

	send := func(method, path string, size int) int {
		t.Helper()
		req := httptest.NewRequest(method, path, bytes.NewReader(bytes.Repeat([]byte("a"), size)))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code
	}

	// Exact override allows > default (16) up to override (64), rejects > override.
	if code := send(http.MethodPost, "/api/v1/large", 48); code != http.StatusOK {
		t.Fatalf("POST /api/v1/large 48B status = %d, want 200", code)
	}
	if code := send(http.MethodPost, "/api/v1/large?foo=1", 48); code != http.StatusOK {
		t.Fatalf("POST /api/v1/large?foo=1 48B status = %d, want 200", code)
	}
	if code := send(http.MethodPost, "/api/v1/large", 65); code != http.StatusRequestEntityTooLarge {
		t.Fatalf("POST /api/v1/large 65B status = %d, want 413", code)
	}

	// Different method on same path stays at default limit (16).
	if code := send(http.MethodPut, "/api/v1/large", 24); code != http.StatusRequestEntityTooLarge {
		t.Fatalf("PUT /api/v1/large 24B status = %d, want 413", code)
	}

	// Different path stays at default limit (16), ignoring post-construction mutation.
	if code := send(http.MethodPost, "/api/v1/other", 16); code != http.StatusOK {
		t.Fatalf("POST /api/v1/other 16B status = %d, want 200", code)
	}
	if code := send(http.MethodPost, "/api/v1/other", 24); code != http.StatusRequestEntityTooLarge {
		t.Fatalf("POST /api/v1/other 24B status = %d, want 413", code)
	}
}
