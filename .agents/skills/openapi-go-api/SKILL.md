---
name: openapi-go-api
description: Runbook for implementing 3-layer vertical API slices in Momiji with Huma v2 (humago on stdlib net/http), pkg/apierr, OpenAPI 3.1 contract export, and API DX/UX standards. Use when adding or modifying HTTP API routes, DTOs, handlers, or error envelopes.
---

# Momiji OpenAPI & Go 3-Layer API Guide

Follow [`docs/architecture/BACKEND.md`](../../docs/architecture/BACKEND.md) and this runbook whenever creating or modifying `/api/v1/*` routes in Momiji.

## 1. Strict 3-Layer Vertical Slice Structure (`internal/<feature>/`)

Every feature slice isolates persistence, domain logic, and HTTP transport across separate files:

1. **Persistence (`internal/db/sqlcgen`)**: SQLite-shaped rows (`INTEGER` Unix epochs, `:execrows`). Never serialize `sqlcgen` structs directly as HTTP JSON.
2. **Domain (`model.go`, `service.go`)**: Pure Go structs (`time.Time`, semantic field names) and typed domain errors (`ErrNotFound`, `BodyTooLongError`). **Zero** `net/http`, `huma`, or JSON imports/tags — even for internal SQLite JSON blob columns, isolate DB JSON wire structs and encode/decode helpers in a dedicated `codec.go`.
3. **HTTP Transport (`dto.go`, `handler.go`)**:
   - Owns `huma.NewGroup(api, "/api/v1/<resource>")` route registration, `camelCase` DTOs with `doc` descriptions, explicit `toDTO(...)` mappers, and domain-error → `*apierr.APIError` conversion.
   - Wire every new handler in **both** `cmd/momiji/main.go` and `cmd/openapi/main.go`.

## 2. API DX & "API UX" Checklist

Verify every endpoint against these standards before committing:

- **URLs & Verbs**: Plural lowercase kebab-case resource nouns (`/api/v1/kanji`, `/api/v1/decks/{deckId}/items`). `camelCase` path parameters. Command sub-resources only for non-CRUD transitions (`POST /api/v1/reviews/sync`, `POST /api/v1/auth/logout`).
- **Exact HTTP Status Codes**:
  - `GET` → `200 OK`
  - `POST` (create) → `201 Created` + `Location: /api/v1/.../{id}` header + created DTO
  - `PATCH` (partial update) → `200 OK`
  - `DELETE` → `204 No Content` (empty body), `404` when missing/unowned (`:execrows`)
  - `400` malformed JSON/param, `401` unauthenticated, `403` forbidden/`csrf.blocked`, `404` missing/unowned, `409` conflict, `413` `MaxBodyBytes`, `415` non-JSON, `422` domain/field validation, `429` rate limit + `Retry-After`, `500` opaque error.
- **Collection Envelopes & Non-Null Arrays**: Always wrap lists in `{ items, total }` (plus `nextCursor` when paginated). Initialize empty slices with `make([]DTO, 0, len(...))` and tag `nullable:"false"` so JSON emits `[]`, never `null`.
- **Unified `APIError` (`pkg/apierr`, Huma adapter `pkg/apierr/humaerr`)**: Map domain validation failures to `apierr.Validation(apierr.ValidationIssue{Field, Code, Params}).WithRequestID(reqID)` so the SPA & mobile clients translate exact issue codes via `i18next` without parsing English error prose. Non-Huma packages can import `pkg/apierr` without pulling in `huma/v2`.
- **Mixed create/mutate endpoints & JSON `POST` bounds**: Any endpoint mode that creates a new resource (e.g., `clone`) must return `201 Created` + `Location`; every JSON-body `POST`/`PUT`/`PATCH` route must declare `413`/`415` in OpenAPI `Errors` and `minItems`/`maxItems`/`maxLength` schema bounds (including `maxLength:"128"` on `cursor`).
- **i18n Error Key Parity**: Every machine-readable `APIError` `code` and `ValidationIssue.Code` emitted by Go must have matching `en` and `de` entries in `packages/core/src/i18n/locales/`.
- **Discriminated Unions (`huma.SchemaProvider`)**: Use `oneOf` with `$ref` items (`r.Schema(reflect.TypeFor[Variant](), true, "")`), full `#/components/schemas/<TypeName>` entries in `Discriminator.Mapping`, and `const:"..."` on every variant's discriminator field so `openapi-typescript` generates flat TypeScript discriminated unions. For nullable unions, wrap them in a `SchemaProvider` appending `{Type: huma.TypeNull}` to `OneOf` (never `nullable:"true"` on a pointer to a `oneOf` schema). Always validate discriminators explicitly in Go (`UnmarshalJSON` + domain check) because Huma's `validateDiscriminator` silently skips `null` values.
- **Partial `PATCH` DTOs (`server.PatchValue[T]`)**: Tag `PatchValue[T]` struct fields with `,omitzero` — never `,omitempty` (flagged by `modernize`) and never bare tags (marks PATCH fields `required:` in OpenAPI).
- **Uniform Rate-Limit Code**: Emit `"rate_limited"` on `429` responses across all handlers.
- **Alpha API Policy**: Keep backend URL prefixes stable when UI copy evolves (e.g., `/api/v1/collections*` backing `/decks` SPA routes), and avoid backward-compatibility DTO shims while pre-beta.
- **Zero External CDNs & No `IsDev` Checks**: Keep `cfg.DocsPath = ""` unconditionally in `server.NewAPI`, and use explicit capability flags (`ExposeOpenAPI`, `SPAOptions`) rather than `isDev` mode-switching.

## 3. Fast, Race-Safe Handler & Service Tests

- **Use `dbtest.Open(t)` & `t.Parallel()`**: Never call `db.Open` + `db.Migrate` per test; use `dbtest.Open(t)` and mark all isolated tests (and independent `t.Run` subtests) `t.Parallel()`.
- **Share servers across roles via token-map auth**: Use a token-map `server.Authenticator` (`user-token`, `curator-token`, `admin-token`, `pw-change-token`) so authz matrices share one DB/server per capability flag instead of spinning up one per role.
- **Fast injectable Argon2id params**: In HTTP/service tests exercising auth flows, inject `auth.NewHasherWithParams(maxConcurrent, auth.Argon2Params{MemoryKiB: 1024, Time: 1, Threads: 1})` (never `isDev` branching); keep production OWASP defaults (`64 MiB, t=3, p=1`) in `cmd/momiji` and `internal/auth/password_test.go`.
- **Avoid global/timing flakes under `-race`**: Guard any one-time global registration (such as `humaerr.Install`) with `sync.Once`, use generous poll deadlines (e.g., `30s`) for async background jobs, and keep wall-clock burst rate-limit tests sequential (without `t.Parallel()`).

## 4. Contract Sync & Verification

After any DTO, route, or status-code change (never hand-edit `api/openapi.yaml` or `packages/core/src/api/schema.d.ts`):

```bash
make generate   # Exports api/openapi.yaml and updates packages/core/src/api/schema.d.ts
make check      # Runs lint, go vet, go test -race ./..., TypeScript checks, and Vitest suites
```
