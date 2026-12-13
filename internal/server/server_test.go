package server_test

import (
	"bytes"
	"context"
	"encoding/json"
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
