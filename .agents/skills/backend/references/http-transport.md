# HTTP Transport
> Mechanics for `internal/httpapi/` using Huma v2 (`humago` on stdlib `net/http`), middleware ordering, error translation, timeouts, and embedded PWA hosting.

**Read when:** Writing or modifying HTTP handlers, request/response DTOs, middleware, `errors.go`, `openapi.go`, `cmd/openapi`, server timeouts, body limits, or static PWA serving.

## Middleware Ordering & Response Headers

Wire middleware strictly in this outer-to-inner order around the API mux:

`RequestID` → `Recover` → `SecurityHeaders` → `MethodGuard(TRACE/CONNECT → 405)` → `RateLimit(IP)` → `MaxBytesReader` → `AuthN` → `CSRF` → `RoutePolicy` → `Handler`

Outer `RateLimit(IP)` applies IP-level buckets only; account-HMAC, per-provider OIDC, and actor-scoped limits run after decoding/routing/AuthN ([security-hardening.md](./security-hardening.md)). Attach a per-request context deadline inside the chain (`http.Server.WriteTimeout` also applies to future SSE/streaming endpoints—clear per-route write deadlines via `http.ResponseController` when streaming). Send `Vary: Authorization, Cookie, Origin` on credential- or origin-dependent responses; `Cache-Control: no-store` and CSP header policy live in [security-hardening.md](./security-hardening.md).

## Thin Handler Pipeline

Keep handlers thin (extract `authz.Actor` → call feature `Service` → map to dedicated DTOs) and obey package boundaries in [architecture-boundaries.md](./architecture-boundaries.md):

```go
actor, ok := actorFromContext(ctx) // unexported ctx key set by AuthN middleware
if !ok {
	return nil, mapError(authz.ErrUnauthenticated)
}
res, err := h.decks.Enroll(ctx, actor, req.ID)
if err != nil {
	return nil, mapError(err)
}
return &enrollDeckResponse{Body: toEnrollmentDTO(res)}, nil
```

Follow [rest-api-dx.md](./rest-api-dx.md) for `camelCase` DTOs, `APIError` shapes, `Optional[T]` patch semantics, and `additionalProperties: false`.

## Centralized `errors.go` & Huma `422` Scrubbing

Translate every known sentinel/typed error once in `errors.go` via `errors.Is`/`errors.As` into `huma.StatusError` serialized as Momiji's **`APIError`** (`application/json`). Unknown faults log once at `Error` with `request_id` and return generic `500`; `*http.MaxBytesError` maps to `413` (canonical codes in [errors.md](./errors.md)).

Install a once-initialized `huma.NewError` override at startup (never mutate inside handlers/tests concurrently), and never break `@momiji/core`'s `APIError` contract without a coordinated client change. Unconditionally strip/omit `value` on **all** `422` `ErrorDetail` entries—no field-name denylist—and scrub `Message` so Go struct/type names, raw JSON snippets, SQLite errors, or credentials never leak.

## Huma Config & DB-Free `openapi.go`

- Permanently set `cfg.DocsPath = ""` (Huma's built-in docs reference external CDNs, violating zero-CDN/CSP).
- When OpenAPI exposure is disabled (the default in `internal/config`), also set `cfg.OpenAPIPath = ""` and `cfg.SchemasPath = ""`.
- Implement `RegisterRoutes(api huma.API, deps Deps)` without dereferencing `deps` fields so `cmd/openapi` runs `RegisterRoutes(api, Deps{})` on a blank `http.ServeMux` to export `api/openapi.yaml` DB-free.

## Server Limits & Embedded PWA Hosting

Configure `&http.Server{Addr: cfg.Addr, Handler: handler, ErrorLog: slog.NewLogLogger(logger.Handler(), slog.LevelWarn), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 32 << 10}`.

- **Liveness probe (`/healthz`):** expose an unauthenticated `/healthz` operational probe excluded from `Info` request logs and Workbox `navigateFallback`.
- **Body limits & compression:** wrap bodies with `http.MaxBytesReader` before decoding (`1 MiB` general default; tighter `16–64 KiB` on auth routes). Disable or strictly cap compressed request-body decoding to prevent decompression bombs.
- **Embedded PWA (`embed.FS`):** `web/embed.go` exports the embedded SPA `embed.FS`, passed from `cmd/momiji` into `internal/httpapi`. Route **both** `/api` and `/api/` to the API mux so unmatched API paths always return `APIError` JSON `404` (never `index.html`). Reject any cleaned path segment starting with `.` or containing `%2e`, reject `.map` files, and reject directories lacking `index.html`. Guard extension-based SPA fallback so dot-containing SPA routes still resolve cleanly without exposing missing static assets.

**See also:** [rest-api-dx.md](./rest-api-dx.md) · [security-hardening.md](./security-hardening.md) · [BACKEND.md](../../../../docs/architecture/BACKEND.md)
