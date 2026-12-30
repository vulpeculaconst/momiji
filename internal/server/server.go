package server

import (
	"context"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"

	"github.com/vulpeculaconst/momiji/pkg/apierr"
	"github.com/vulpeculaconst/momiji/pkg/apierr/humaerr"
)

const (
	maxRequestBodyBytes int64 = 1 << 20
	// apiVersion tracks the /api/v1 HTTP contract independently from application
	// release/build versions so exported api/openapi.yaml stays deterministic.
	apiVersion = "1.0.0"
)

// HealthChecker reports whether the backing datastore reader pool is reachable.
type HealthChecker interface {
	PingReader(ctx context.Context) error
}

// APIOptions configures Huma OpenAPI schema exposure.
type APIOptions struct {
	ExposeOpenAPI bool
}

// Options configures NewServer with explicit capabilities and dependencies.
type Options struct {
	TrustedOrigins       []string
	Health               HealthChecker
	SPA                  http.Handler
	ExposeOpenAPI        bool
	AllowInsecureCookies bool
	Authenticator        Authenticator
	Logger               *slog.Logger
	RouteMaxBodyBytes    map[string]int64
	RegisterAPI          func(api huma.API)
}

var humaErrInstallOnce sync.Once

// NewAPI constructs a JSON-only Huma v2 API bound to mux with CDN docs disabled
// and unified *apierr.APIError error handling.
func NewAPI(mux *http.ServeMux, opts APIOptions) huma.API {
	humaErrInstallOnce.Do(func() {
		humaerr.Install(RequestIDFromContext)
	})

	cfg := huma.DefaultConfig("Momiji API", apiVersion)
	// Zero external CDNs: Huma's built-in docs UI loads external JS/CSS.
	cfg.DocsPath = ""
	if opts.ExposeOpenAPI {
		cfg.OpenAPIPath = "/api/openapi"
		cfg.SchemasPath = "/api/schemas"
	} else {
		cfg.OpenAPIPath = ""
		cfg.SchemasPath = ""
	}
	cfg.Formats = map[string]huma.Format{
		"application/json": huma.DefaultJSONFormat,
		"json":             huma.DefaultJSONFormat,
	}
	cfg.DefaultFormat = "application/json"
	cfg.CreateHooks = nil
	if cfg.Components == nil {
		cfg.Components = &huma.Components{}
	}
	cfg.Components.SecuritySchemes = map[string]*huma.SecurityScheme{
		"sessionCookie": {
			Type:        "apiKey",
			In:          "cookie",
			Name:        SessionCookieName(false),
			Description: "HttpOnly session cookie issued on login or initial setup.",
		},
		"bearerAuth": {
			Type:        "http",
			Scheme:      "bearer",
			Description: "Opaque 256-bit bearer token issued on login for native/CLI clients.",
		},
	}

	api := humago.New(mux, cfg)
	api.UseMiddleware(func(ctx huma.Context, next func(huma.Context)) {
		ctx.SetHeader("Cache-Control", "private, no-store")
		ctx.AppendHeader("Vary", "Cookie, Authorization")
		next(ctx)
	})
	return api
}

// NewServer configures global security/observability middlewares, /healthz,
// Huma JSON API routes, JSON 404 isolation for /api/*, and the SPA/PWA static handler.
func NewServer(opts Options) (http.Handler, error) {
	logger := EnsureContextLogger(opts.Logger)
	spa := opts.SPA
	if spa == nil {
		spa = http.NotFoundHandler()
	}

	csrfMiddleware, err := CrossOriginProtection(opts.TrustedOrigins, logger)
	if err != nil {
		return nil, err
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", healthHandler(opts.Health, logger))

	api := NewAPI(mux, APIOptions{ExposeOpenAPI: opts.ExposeOpenAPI})
	if opts.RegisterAPI != nil {
		opts.RegisterAPI(api)
	}

	// Ensure unknown /api/* paths always return structured JSON 404 rather than SPA index.html.
	mux.Handle("/api/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		apierr.WriteJSON(w, apierr.New(
			http.StatusNotFound,
			"not_found",
			"API endpoint not found.",
		).WithRequestID(RequestIDFromContext(r.Context())))
	}))
	mux.Handle("/api", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		apierr.WriteJSON(w, apierr.New(
			http.StatusNotFound,
			"not_found",
			"API endpoint not found.",
		).WithRequestID(RequestIDFromContext(r.Context())))
	}))

	mux.Handle("/", spa)

	return chain(
		mux,
		RequestID,
		Logger(logger),
		Recover(logger),
		SecurityHeaders(),
		MaxBodyBytesWithOverrides(maxRequestBodyBytes, opts.RouteMaxBodyBytes),
		csrfMiddleware,
		Authenticate(opts.Authenticator, opts.AllowInsecureCookies, logger),
	), nil
}

func healthHandler(health HealthChecker, logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")

		if health == nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"status":"degraded"}`))
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		if err := health.PingReader(ctx); err != nil {
			logger.ErrorContext(r.Context(), "healthz database ping failed",
				slog.Any("error", err),
			)
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"status":"degraded"}`))
			return
		}

		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	}
}
