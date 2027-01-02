# Errors & Translation Boundaries
> Pure domain errors, single-boundary `APIError` translation, canonical wire codes, and handle-or-return ownership.

**Read when:** Defining error types or sentinels, wrapping errors across layers, mapping SQLite errors, writing `internal/httpapi/errors.go`, or handling unexpected failures.

## Rules

| Do | Don't |
|---|---|
| Define sentinel errors for fixed conditions and typed errors for structured context (e.g., `ErrNotFound`, `ValidationError`) in `internal/authz` and owning `internal/<feature>` packages. | Embed HTTP status codes, JSON tags, or Huma/transport types inside domain or storage packages. |
| Keep wrapped errors free of PII and secrets; sanitize `*url.Error` in outbound HTTP/OIDC adapters (e.g., `internal/oidc`). | Embed emails, tokens, raw query strings, codes, or URLs in error messages. |
| Translate `sql.ErrNoRows` and unique/FK constraints to domain errors inside `internal/sqlite`. | Leak `sql.ErrNoRows`, SQLite error codes, table names, or constraint strings upward. |
| Translate all domain/authz errors to `APIError` `huma.StatusError` once in `internal/httpapi/errors.go`. | Build ad-hoc error payloads in handlers or leak raw `err.Error()` on `5xx`. |
| Follow **handle or return—never log AND return**. | Log in a repo/service and return the error upward, or double-log `401`/`403` in both middleware and mapper. |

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

- **Single worked example (`errors.As` → structured `issues`):** map `*authz.MissingScopeError` under `auth.insufficient_scope` by attaching `Issue{Field: "scope", Code: "auth.missing_scope", Params: map[string]any{"scope": missingScope.Scope}}`. Follow the same `errors.As` pattern for other typed domain errors without leaking internal details.
- **Unhandled `500` fallback:** emit `slog.ErrorContext` with `component`, `operation`, `route`, `method`, and `err`; return a generic message with zero internal details.

### Handle-or-Return & `Warn` Ownership
- **Repo / service:** return wrapped errors without logging; sanitize `*url.Error` in outbound HTTP/OIDC adapters (e.g., `internal/oidc`) so raw query strings, codes, or tokens never enter `err.Error()`.
- **Boundary:** auth middleware emits `Warn` for token/CSRF denials it rejects directly; `internal/httpapi/errors.go` emits `Warn` for service-returned `401`/`403` and `Error` for unexpected `5xx`—never both for the same request.
- **Exception:** swallowed non-fatal best-effort operations are handled, so log at `Warn` (or `Debug` if routine).

**See also:** [rest-api-dx.md](./rest-api-dx.md) · [logging.md](./logging.md) · [BACKEND.md](../../../../docs/architecture/BACKEND.md)
