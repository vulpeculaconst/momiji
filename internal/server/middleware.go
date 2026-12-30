// Package server provides HTTP security/observability middleware, static SPA/PWA
// serving, and Huma v2 JSON API server wiring.
package server

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"net/http"
	"runtime/debug"
	"slices"
	"strings"
	"time"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/pkg/apierr"
)

const (
	sessionCookieBaseName = "momiji_session"
	hostCookiePrefix      = "__Host-"
)

// AuthCredentials carries an extracted session cookie or Bearer token and its transport kind.
type AuthCredentials struct {
	Kind  string // "web" or "bearer"
	Token string
}

// Authenticator resolves AuthCredentials into an authenticated authz.Principal.
type Authenticator interface {
	Authenticate(ctx context.Context, creds AuthCredentials) (authz.Principal, error)
}

// SessionCookieName returns the active session cookie name ("__Host-momiji_session"
// by default, dropping the "__Host-" prefix only when allowInsecureCookies is true).
func SessionCookieName(allowInsecureCookies bool) string {
	if allowInsecureCookies {
		return sessionCookieBaseName
	}
	return hostCookiePrefix + sessionCookieBaseName
}

// BuildSessionCookie constructs the HttpOnly session cookie with hardened attributes.
func BuildSessionCookie(token string, allowInsecureCookies bool, ttl time.Duration) *http.Cookie {
	//nolint:gosec // G124: Secure defaults to true; only disabled via explicit MOMIJI_ALLOW_INSECURE_COOKIES capability flag.
	return &http.Cookie{
		Name:     SessionCookieName(allowInsecureCookies),
		Value:    token,
		Path:     "/",
		MaxAge:   int(ttl.Seconds()),
		HttpOnly: true,
		Secure:   !allowInsecureCookies,
		SameSite: http.SameSiteLaxMode,
	}
}

// ClearSessionCookie builds an expired session cookie to clear browser state on logout/reset.
func ClearSessionCookie(allowInsecureCookies bool) *http.Cookie {
	//nolint:gosec // G124: Secure defaults to true; only disabled via explicit MOMIJI_ALLOW_INSECURE_COOKIES capability flag.
	return &http.Cookie{
		Name:     SessionCookieName(allowInsecureCookies),
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   !allowInsecureCookies,
		SameSite: http.SameSiteLaxMode,
	}
}

// Middleware wraps an http.Handler to add cross-cutting behavior.
type Middleware func(http.Handler) http.Handler

type (
	requestIDKey        struct{}
	remoteAddrKey       struct{}
	forwardedForKey     struct{}
	webSessionCookieKey struct{}
	authTokenKey        struct{}
)

// RequestIDFromContext returns the request ID stored by RequestID middleware, or "".
func RequestIDFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	id, _ := ctx.Value(requestIDKey{}).(string)
	return id
}

// RemoteAddrFromContext returns the raw HTTP RemoteAddr stored by RequestID middleware, or "".
func RemoteAddrFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	addr, _ := ctx.Value(remoteAddrKey{}).(string)
	return addr
}

// ForwardedForFromContext returns all joined X-Forwarded-For header values captured by RequestID middleware.
func ForwardedForFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	xff, _ := ctx.Value(forwardedForKey{}).(string)
	return xff
}

// WebSessionCookieFromContext returns the raw session cookie value extracted on /api requests, if any.
func WebSessionCookieFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	tok, _ := ctx.Value(webSessionCookieKey{}).(string)
	return tok
}

// AuthTokenFromContext returns the active request's extracted bearer token or session cookie token.
func AuthTokenFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	tok, _ := ctx.Value(authTokenKey{}).(string)
	return tok
}

// RequestID generates a 16-byte random hex request ID, stores it in the request
// context, and sets the X-Request-ID response header.
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var buf [16]byte
		if _, err := rand.Read(buf[:]); err != nil {
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}
		id := hex.EncodeToString(buf[:])
		w.Header().Set("X-Request-ID", id)
		ctx := context.WithValue(r.Context(), requestIDKey{}, id)
		ctx = context.WithValue(ctx, remoteAddrKey{}, r.RemoteAddr)
		if xffValues := r.Header.Values("X-Forwarded-For"); len(xffValues) > 0 {
			ctx = context.WithValue(ctx, forwardedForKey{}, strings.Join(xffValues, ", "))
		}
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// Logger logs structured request metadata after each HTTP request completes.
func Logger(log *slog.Logger) Middleware {
	log = EnsureContextLogger(log)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			slot := &userIDSlot{}
			ctx := withUserIDSlot(r.Context(), slot)
			rw := &responseRecorder{ResponseWriter: w, status: http.StatusOK}
			next.ServeHTTP(rw, r.WithContext(ctx))

			durationMS := float64(time.Since(start).Microseconds()) / 1000.0
			level := accessLogLevel(rw.status, r.URL.Path)
			log.LogAttrs(ctx, level, "http request",
				slog.String("method", r.Method),
				slog.String("path", r.URL.Path),
				slog.Int("status", rw.status),
				slog.Float64("duration_ms", durationMS),
			)
		})
	}
}

// Authenticate resolves session credentials on /api* requests and injects an authz.Principal
// into the request context (defaulting to authz.Anonymous() on missing or invalid credentials).
// Infrastructure failures returned by auth.Authenticate fail closed with 500/503 JSON APIError.
func Authenticate(auth Authenticator, allowInsecureCookies bool, log *slog.Logger) Middleware {
	log = EnsureContextLogger(log)
	cookieName := SessionCookieName(allowInsecureCookies)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !isAPIPath(r.URL.Path) {
				next.ServeHTTP(w, r)
				return
			}

			ctx := r.Context()
			if c, err := r.Cookie(cookieName); err == nil {
				if trimmed := strings.TrimSpace(c.Value); trimmed != "" {
					ctx = context.WithValue(ctx, webSessionCookieKey{}, trimmed)
				}
			}

			creds, ok := extractAuthCredentials(r, cookieName)
			if ok {
				ctx = context.WithValue(ctx, authTokenKey{}, creds.Token)
			}

			if auth == nil || !ok {
				ctx = authz.WithPrincipal(ctx, authz.Anonymous())
				next.ServeHTTP(w, r.WithContext(ctx))
				return
			}

			principal, err := auth.Authenticate(ctx, creds)
			if err != nil {
				if errors.Is(err, context.Canceled) {
					log.DebugContext(ctx, "authentication canceled by caller", slog.Any("error", err))
					return
				}
				reqID := RequestIDFromContext(ctx)
				log.ErrorContext(ctx, "authentication backend failed", slog.Any("error", err))
				if errors.Is(err, context.DeadlineExceeded) {
					apierr.WriteJSON(w, apierr.New(
						http.StatusServiceUnavailable,
						"service_unavailable",
						"Authentication service is temporarily unavailable.",
					).WithRequestID(reqID))
					return
				}
				apierr.WriteJSON(w, apierr.New(
					http.StatusInternalServerError,
					"internal_error",
					http.StatusText(http.StatusInternalServerError),
				).WithRequestID(reqID))
				return
			}

			if !principal.IsAuthenticated {
				ctx = authz.WithPrincipal(ctx, authz.Anonymous())
				next.ServeHTTP(w, r.WithContext(ctx))
				return
			}

			if slot := userIDSlotFromContext(ctx); slot != nil {
				slot.set(principal.PublicID)
			}
			ctx = authz.WithPrincipal(ctx, principal)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func extractAuthCredentials(r *http.Request, cookieName string) (AuthCredentials, bool) {
	// If Authorization header is present at all, never fall back silently to cookie auth.
	if authValues := r.Header.Values("Authorization"); len(authValues) > 0 {
		if len(authValues) > 1 {
			return AuthCredentials{}, false
		}
		authHeader := strings.TrimSpace(authValues[0])
		if authHeader == "" {
			return AuthCredentials{}, false
		}
		scheme, token, found := strings.Cut(authHeader, " ")
		if !found || !strings.EqualFold(scheme, "Bearer") {
			return AuthCredentials{}, false
		}
		token = strings.TrimSpace(token)
		if token == "" {
			return AuthCredentials{}, false
		}
		return AuthCredentials{Kind: "bearer", Token: token}, true
	}

	cookie, err := r.Cookie(cookieName)
	if err != nil || strings.TrimSpace(cookie.Value) == "" {
		return AuthCredentials{}, false
	}
	return AuthCredentials{Kind: "web", Token: strings.TrimSpace(cookie.Value)}, true
}

func accessLogLevel(status int, path string) slog.Level {
	switch {
	case status >= http.StatusInternalServerError:
		return slog.LevelError
	case status == http.StatusUnauthorized ||
		status == http.StatusForbidden ||
		status == http.StatusRequestEntityTooLarge ||
		status == http.StatusTooManyRequests:
		return slog.LevelWarn
	case status < http.StatusBadRequest && isQuietPath(path):
		return slog.LevelDebug
	default:
		return slog.LevelInfo
	}
}

func isQuietPath(p string) bool {
	switch p {
	case "/healthz", "/sw.js", "/registerSW.js", "/manifest.webmanifest", "/theme-init.js":
		return true
	}
	return strings.HasPrefix(p, "/assets/") ||
		strings.HasPrefix(p, "/icons/") ||
		strings.HasPrefix(p, "/workbox-")
}

// Recover recovers from downstream handler panics, logs the stack trace, and
// writes a 500 Internal Server Error response (JSON for /api/* paths) if headers
// have not yet been sent.
func Recover(log *slog.Logger) Middleware {
	log = EnsureContextLogger(log)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			rw := &responseRecorder{ResponseWriter: w, status: http.StatusOK}
			defer func(ctx context.Context) {
				if p := recover(); p != nil {
					if err, ok := p.(error); ok && errors.Is(err, http.ErrAbortHandler) {
						panic(p)
					}
					reqID := RequestIDFromContext(ctx)
					log.ErrorContext(ctx, "panic recovered",
						slog.Any("panic", p),
						slog.String("stack", string(debug.Stack())),
					)
					if !rw.wroteHeader {
						if isAPIPath(r.URL.Path) {
							apierr.WriteJSON(rw, apierr.New(
								http.StatusInternalServerError,
								"internal_error",
								http.StatusText(http.StatusInternalServerError),
							).WithRequestID(reqID))
							return
						}
						http.Error(rw, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
					}
				}
			}(r.Context())
			next.ServeHTTP(rw, r)
		})
	}
}

// MaxBodyBytes bounds request body reads to limit bytes via http.MaxBytesReader.
func MaxBodyBytes(limit int64) Middleware {
	return MaxBodyBytesWithOverrides(limit, nil)
}

// MaxBodyBytesWithOverrides bounds request body reads to defaultLimit bytes via
// http.MaxBytesReader, applying exact "METHOD /path" route overrides when configured.
func MaxBodyBytesWithOverrides(defaultLimit int64, overrides map[string]int64) Middleware {
	cloned := maps.Clone(overrides)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			limit := defaultLimit
			if len(cloned) > 0 {
				if override, ok := cloned[r.Method+" "+r.URL.Path]; ok {
					limit = override
				}
			}
			if limit > 0 && r.Body != nil {
				r.Body = http.MaxBytesReader(w, r.Body, limit)
			}
			next.ServeHTTP(w, r)
		})
	}
}

// SecurityHeaders sets defensive security headers and a single strict Content-Security-Policy.
func SecurityHeaders() Middleware {
	const csp = "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data: blob:; font-src 'self'; connect-src 'self'; worker-src 'self'; manifest-src 'self'; form-action 'self'; base-uri 'none'; object-src 'none'; frame-ancestors 'none'"

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
			w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
			w.Header().Set("Content-Security-Policy", csp)

			next.ServeHTTP(w, r)
		})
	}
}

// CrossOriginProtection enforces CSRF checks via Go's stdlib CrossOriginProtection,
// configuring optional trusted origins and returning a structured JSON 403 error.
func CrossOriginProtection(trustedOrigins []string, log *slog.Logger) (Middleware, error) {
	log = EnsureContextLogger(log)

	cop := http.NewCrossOriginProtection()
	for _, origin := range trustedOrigins {
		origin = strings.TrimSpace(origin)
		if origin == "" {
			continue
		}
		if err := cop.AddTrustedOrigin(origin); err != nil {
			return nil, fmt.Errorf("server: invalid trusted origin %q: %w", origin, err)
		}
	}

	cop.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reqID := RequestIDFromContext(r.Context())
		log.WarnContext(r.Context(), "cross-origin request blocked",
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.String("origin", r.Header.Get("Origin")),
			slog.String("sec_fetch_site", r.Header.Get("Sec-Fetch-Site")),
		)
		apierr.WriteJSON(w, apierr.New(
			http.StatusForbidden,
			"csrf.blocked",
			"Cross-origin request blocked.",
		).WithRequestID(reqID))
	}))

	return cop.Handler, nil
}

func isAPIPath(p string) bool {
	return p == "/api" || strings.HasPrefix(p, "/api/")
}

func chain(h http.Handler, mws ...Middleware) http.Handler {
	wrapped := h
	for _, mw := range slices.Backward(mws) {
		if mw != nil {
			wrapped = mw(wrapped)
		}
	}
	return wrapped
}

type responseRecorder struct {
	http.ResponseWriter
	status      int
	wroteHeader bool
}

func (rw *responseRecorder) WriteHeader(code int) {
	if rw.wroteHeader {
		return
	}
	rw.status = code
	rw.wroteHeader = true
	rw.ResponseWriter.WriteHeader(code)
}

func (rw *responseRecorder) Write(b []byte) (int, error) {
	if !rw.wroteHeader {
		rw.WriteHeader(http.StatusOK)
	}
	return rw.ResponseWriter.Write(b)
}

func (rw *responseRecorder) Flush() {
	if !rw.wroteHeader {
		rw.status = http.StatusOK
		rw.wroteHeader = true
	}
	_ = http.NewResponseController(rw.ResponseWriter).Flush()
}

func (rw *responseRecorder) Unwrap() http.ResponseWriter {
	return rw.ResponseWriter
}
