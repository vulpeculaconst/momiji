# Errors & Translation Boundaries
> Pure domain errors, single-boundary `APIError` translation, canonical wire codes, and handle-or-return ownership.

**Read when:** Defining error types or sentinels, wrapping errors across layers, mapping SQLite errors, writing `internal/httpapi/errors.go`, or handling unexpected failures.

## Rules

- **Keep domain errors transport-free:** Define sentinel errors for fixed conditions and typed errors for structured context (e.g., `ErrNotFound`, `ValidationError`) in `internal/authz` and owning `internal/<feature>` packages without HTTP status codes, JSON tags, or Huma/transport types, keeping domain and storage layers decoupled from HTTP.
- **Keep error messages secret-free and sanitized:** Keep wrapped errors free of emails, tokens, raw query strings, codes, and URLs, and sanitize `*url.Error` in outbound HTTP/OIDC adapters (e.g., `internal/oidc`) because `net/http` embeds full request URLs and query strings inside transport errors.
- **Return generic `5xx` messages:** Never leak raw `err.Error()` on unhandled `5xx` responses—emit a generic `APIError` message from `internal/httpapi/errors.go` and log the underlying error once at `Error`.

### HTTP Status-Class Mapping & Wire Code Naming

| HTTP Status | Category | Primary Owner |
|---|---|---|
| `400` | Request syntax / malformed cursor | `internal/httpapi` |
| `401` | Unauthenticated / invalid credentials | `internal/authz` / `internal/httpapi` |
| `403` | AuthZ, CSRF, interactive-only, or policy denial | `internal/authz` / `internal/httpapi` |
| `404` | Missing resource or cross-tenant private resource | `internal/<feature>` |
| `409` | State conflict or CAS mismatch | `internal/<feature>` |
| `413` | Request body size limit exceeded | `internal/httpapi` |
| `415` | Unsupported media type | `internal/httpapi` |
| `422` | Domain or field validation failure | `internal/<feature>` / `internal/httpapi` |
| `429` | Rate limit exceeded | `internal/httpapi` |
| `503` | Overload shedding or upstream unavailable | `internal/<feature>` / `internal/httpapi` |
| `500` | Unhandled fallback (generic message only) | `internal/httpapi/errors.go` |

Errors serialize as Momiji's **`APIError`** (`application/json`: `code`, `message`, optional `requestId`, and `issues[{ field, code, params }]`, matching [rest-api-dx.md](./rest-api-dx.md)). Use **dot-namespaced `<domain>.<kind>`** wire codes: shared prefixes `auth.*`, `request.*`, `resource.*`, `validation.*`, and `server.*`, plus feature-owned `<feature>.*` subcodes (e.g., `auth.insufficient_scope`, `validation.failed`). `@momiji/core`'s `client.ts` fallback codes are only used when a response payload omits `code`.

**Single source of truth:** define domain/authz errors in `internal/authz` and owning `internal/<feature>` packages, map them in `internal/httpapi/errors.go`, expose the live wire contract in `api/openapi.yaml`, and maintain localized client copy in `packages/core/src/i18n/`.

**Single worked example (`errors.As` → structured `issues`):** follow this pattern for typed domain errors without leaking internal details:

```go
var missingScope *authz.MissingScopeError
if errors.As(err, &missingScope) {
	return newAPIError(http.StatusForbidden, "auth.insufficient_scope",
		Issue{Field: "scope", Code: "auth.missing_scope", Params: map[string]any{"scope": missingScope.Scope}})
}
```

### Handle-or-Return & Layer Ownership

| Layer | Responsibility | Logs? | Never |
|---|---|---|---|
| `internal/sqlite` / `internal/<feature>` | Translate `sql.ErrNoRows` and unique/FK constraints to domain errors (`internal/sqlite`); return wrapped domain/authz errors upward; sanitize `*url.Error` in outbound adapters. | No (except swallowed non-fatal best-effort ops at `Warn`, or `Debug` if routine) | Log **and** return; leak `sql.ErrNoRows`, SQLite error codes, table names, or constraint strings upward. |
| Auth middleware (`internal/httpapi`) | Reject token/CSRF denials directly before handlers run. | `Warn` once for denials it rejects | Double-log `401`/`403` that also pass through `errors.go`. |
| `internal/httpapi/errors.go` | Translate all domain/authz errors to `APIError` `huma.StatusError` once. | `Warn` for service-returned `401`/`403`; `Error` (`component`, `operation`, `route`, `method`, `err`) for unhandled `5xx` | Build ad-hoc error payloads in handlers; leak raw `err.Error()` on `5xx` (generic message only); double-log middleware rejections. |

**See also:** [rest-api-dx.md](./rest-api-dx.md) · [logging.md](./logging.md) · [BACKEND.md](../../../../docs/architecture/BACKEND.md)
