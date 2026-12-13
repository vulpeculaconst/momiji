# Backend Architecture

This document defines the locked-in backend conventions for Momiji (`github.com/vulpeculaconst/momiji`). All new Go packages, API slices, database queries, and tests must follow these patterns.

## 1. Package Layout & Dependency Rules

Momiji uses a strict **3-layer vertical slice** structure inside `internal/` supported by a small, application-agnostic `pkg/` layer:

```text
VERSION               -> Canonical bare SemVer release version (0.1.0) for Go, Vite, and OCI images
Containerfile         -> Multi-stage BuildKit OCI image (Node -> Go CGO_ENABLED=0 -> distroless nonroot)
.dockerignore         -> Excludes .git, node_modules, data, docs, and dev configs from OCI build context
.editorconfig         -> Repo-wide UTF-8, LF, and indentation defaults
.githooks/            -> Zero-dependency Git hooks (pre-commit staged lint/fmt + pre-push make check) via make hooks
tools.mod             -> Isolated CLI dev tools (air, sqlc, goose)
golangci-lint.mod     -> Isolated golangci-lint v2 tool module
.golangci.yml         -> Linter, formatter (gofumpt/goimports), and depguard boundary config
api/openapi.yaml      -> Committed OpenAPI 3.1 contract exported by cmd/openapi
cmd/momiji/main.go    -> Composition root: --version flag, `sync` CLI subcommand, loads config, opens DB, mounts API + SPA, runs http.Server
cmd/openapi/main.go   -> Deterministic OpenAPI 3.1 exporter (registers Huma routes with nil services)
pkg/apierr/           -> App-agnostic, stdlib-only JSON APIError envelope (zero internal/* or Huma imports; adapter in pkg/apierr/humaerr)
pkg/jobs/             -> App-agnostic, stdlib-only job runner, single-flight orchestration, and job_id context log propagation
pkg/publicid/         -> Opaque URL-safe alphanumeric public ID generator and validator
web/                  -> Embedded Vite + PWA production bundle (web/dist via //go:embed all:dist)
internal/
  buildinfo/          -> Compile-time (-ldflags) and VCS build metadata (Version, Commit, BuildDate, Dirty, GoVersion)
  config/             -> Typed configuration from environment variables and CLI flags (including -version/--version and sync)
  db/                 -> Hardened SQLite WAL pools, goose.NewProvider migrations (`00001`..`00004`), sqlc queries & codegen
  jobs/               -> SQLite `pkg/jobs.Store` adapter and `/api/v1/jobs` HTTP transport
  radicals/           -> Canonical Kangxi radical and positional-variant vertical slice
  kanji/              -> Kanji vertical slice
  lexiconsync/        -> Embedded radical catalog, KANJIDIC2/KRADFILE parsers, HTTPS/local loader, sync service, and `/api/v1/lexicon` API
  server/             -> HTTP middleware (RequestID/Logger/Recover/CSP/MaxBody/CSRF), Huma setup, /healthz, SPA/PWA handler
  <feature>/          -> Vertical slices: model.go + service.go (domain) & dto.go + handler.go (HTTP/Huma)
```

### Dependency & Layer Boundaries
- `cmd/momiji` and `cmd/openapi` may import `internal/*`, `pkg/*`, and `web`.
- `pkg/*` must never import `internal/*`.
- Feature slices (`internal/smoke/`, future `internal/kanji/`, `internal/study/`, `internal/auth/`) may import `internal/db`, `internal/server`, and `pkg/apierr`, **never each other directly**. Cross-slice collaboration uses small Go interfaces defined at the consumer and wired in `cmd/momiji/main.go`.
- **Strict 3-Layer Isolation Inside Every Slice**:
  1. **Persistence (`internal/db/sqlcgen`)**: SQLite-shaped rows (`INTEGER` Unix epochs, `sql.Null*`, internal columns like `password_hash`). Never serialized directly to HTTP.
  2. **Domain / Service (`model.go`, `service.go`)**: Pure Go domain types (`time.Time`) and typed domain errors (`ErrEmptyBody`, `ErrNoteNotFound`). **Zero** `net/http`, `huma`, or JSON tags.
  3. **HTTP Transport (`dto.go`, `handler.go`)**: Owns `huma.NewGroup(api, "/api/v1/...")`, `camelCase` JSON DTOs with ISO-8601 UTC timestamps, explicit domain↔DTO mappers, HTTP status codes, headers (`Location`), and domain-error → `*apierr.APIError` mapping.

### Dependency Policy (Stdlib-First, Strong Third-Party Libs When Warranted)
- Prefer the Go standard library (`net/http`, `log/slog`, `embed.FS`, `database/sql`, `context`) first; adopt a strong, well-maintained third-party library whenever it clearly improves on stdlib or fills a gap stdlib does not cover (e.g., `golang.org/x/*`, OIDC/WebAuthn, FSRS, rate limiting). Keep CLI dev tools isolated in `tools.mod` / `golangci-lint.mod`, never `go.mod`.
- Direct runtime dependencies in `go.mod`:
  1. `modernc.org/sqlite` (pure-Go driver supporting `CGO_ENABLED=0` static builds)
  2. `pressly/goose/v3` (embedded SQL schema migrations via `goose.NewProvider`)
  3. `github.com/danielgtaylor/huma/v2` (OpenAPI 3.1 contract, schema validation, and stdlib `net/http` integration via `humago`)
  4. `golang.org/x/text` (Unicode NFC normalization for Japanese kanji/reading inputs and search queries)
- **Never add CLI dev tools to `go.mod`**: `air`, `sqlc`, and `goose` live separately in `tools.mod` (`go tool -modfile=tools.mod <tool>` via `make`); `golangci-lint` v2 lives in isolated `golangci-lint.mod` (`go tool -modfile=golangci-lint.mod golangci-lint`) with `.golangci.yml` enforcing `gofumpt`/`goimports` formatting, `sloglint` (`attr-only`, `no-mixed-args`), and `depguard` rules (`pkg/*` isolation, stdlib-only `pkg/apierr`, pure `model.go`/`service.go`, and `legacy-banned` `io/ioutil`/`github.com/pkg/errors`).
- **Build Metadata & Versioning (`internal/buildinfo`)**: Release version lives in root `VERSION` (bare SemVer, paired with annotated Git tags `vX.Y.Z`) and is injected at build time via `-ldflags` (`Makefile` and `Containerfile`) with `runtime/debug.ReadBuildInfo()` fallback for `air`/`go build`. Surfaced via `./bin/momiji --version` and startup `slog` only—never used for `isDev` mode branching. OpenAPI `info.version` (`apiVersion = "1.0.0"` in `internal/server/server.go`) stays decoupled from app release versions so `api/openapi.yaml` remains deterministic. Never hand-edit `api/openapi.yaml` or `internal/db/sqlcgen/` — run `make generate` after any SQL, route, or DTO change.

---

## 2. API DX & "API UX" Contract (`huma/v2` + `pkg/apierr`)

Every `/api/v1/*` endpoint is designed for both clean developer ergonomics (OpenAPI 3.1 + `curl`) and rich client UX (React + future Expo):

1. **URL & Resource Naming**:
   - Versioned prefix `/api/v1/...` (health probe at `/healthz`).
   - Plural lowercase kebab-case resource nouns (`/api/v1/smoke/notes`, `/api/v1/radicals`, `/api/v1/kanji`, `/api/v1/decks/{deckId}/items`). Avoid CRUD verbs in URLs; use command sub-resources only for non-CRUD transitions (`POST /api/v1/reviews/sync`, `POST /api/v1/auth/logout`).
   - Consistent `camelCase` path parameters (`{noteId}`, `{deckId}`, `{kanjiId}`).
2. **HTTP Methods & Exact Status Codes**:
   - `GET` → `200 OK`
   - `POST` (create) → `201 Created` + `Location` header + created resource DTO
   - `PATCH` (partial update) → `200 OK`
   - `DELETE` → `204 No Content` (empty body), `404 Not Found` if missing/unowned (`:execrows`)
   - Client/error codes: `400` (malformed JSON / invalid path syntax), `401` (unauthenticated), `403` (forbidden / `csrf.blocked`), `404` (unknown `/api/*` route or missing/unowned resource), `409` (state/uniqueness conflict), `413` (`MaxBodyBytes`), `415` (unsupported media type), `422` (field/domain validation), `429` (rate limit + `Retry-After`), `500` (opaque `internal_error` + `requestId`).
3. **Ergonomic DTOs & Envelopes**:
   - `camelCase` JSON keys and **ISO-8601 UTC** timestamps (`time.Time`).
   - **Collection envelope**: `{ "items": [...], "total": N }` (never bare top-level arrays; initialize empty slices so `items` is always `[]`, never `null`, and tag `nullable:"false"` for clean TypeScript types).
   - **Single resource**: direct resource DTO (no redundant wrapper).
4. **Unified `APIError` Envelope (`pkg/apierr`)**:
   ```json
   {
     "code": "validation.failed",
     "message": "One or more fields failed validation.",
     "requestId": "a1b2c3...",
     "issues": [
       { "field": "body", "code": "smoke.note.too_long", "params": { "max": 200 } }
     ]
   }
   ```
   - `code` and `issues[].code` are stable machine-readable keys translated client-side via `i18next` in `@momiji/core`.
   - `message` provides immediate human clarity during debugging.
   - `requestId` matches `X-Request-ID` and `slog` logs.
   - Disable Huma's `$schema` link transformer (`cfg.CreateHooks = nil`), `DocsPath = ""` (zero external CDNs), and CBOR format (JSON-only).

---

## 3. HTTP Security Baseline & SPA/PWA Serving

Every server instance and response enforces these hardened defaults:

- **Default Loopback Bind**: Default listen address is `127.0.0.1:8080` (`MOMIJI_ADDR`).
- **`http.Server` Timeouts & Limits**:
  - `ReadHeaderTimeout: 5 * time.Second`, `ReadTimeout: 15 * time.Second`, `WriteTimeout: 30 * time.Second`, `IdleTimeout: 60 * time.Second`, `MaxHeaderBytes: 64 << 10`, graceful shutdown on `SIGINT`/`SIGTERM`.
- **Global Body Limit**: `MaxBodyBytes(1 << 20)` (1 MiB) wraps incoming requests globally before handlers run.
- **CSRF Protection (`http.NewCrossOriginProtection()`)**:
  - Validates `Sec-Fetch-Site` and `Origin` on unsafe methods, supports `MOMIJI_TRUSTED_ORIGINS`, and returns JSON `403` (`code: "csrf.blocked"`).
- **Strict Static CSP (`SecurityHeaders`)**:
  - Enforced unconditionally everywhere (zero `isDev` / `devCSP` switching): `default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data: blob:; font-src 'self'; connect-src 'self'; worker-src 'self'; manifest-src 'self'; form-action 'self'; base-uri 'none'; object-src 'none'; frame-ancestors 'none'`.
  - No `unsafe-inline`, no `unsafe-eval`, no external CDNs (Huma docs disabled unconditionally).
- **Explicit Capability Injection (`server.Options`, `SPAOptions`)**:
  - Never branch on an `isDev` / `MOMIJI_ENV` boolean or pass `isDev` into `internal/server`. `cmd/momiji/main.go` loads explicit, secure-by-default capabilities (`MOMIJI_ADDR`, `MOMIJI_DB_PATH`, `MOMIJI_LOG_LEVEL`, `MOMIJI_LOG_FORMAT`, `MOMIJI_EXPOSE_OPENAPI`, `MOMIJI_TRUSTED_ORIGINS`, and `MOMIJI_STATIC_DIR` — empty default → `NewEmbeddedSPAHandler()`; when set → `NewSPAHandler(os.DirFS(dir), SPAOptions{DisableCache: true})`).
- **API vs SPA Routing Isolation (`internal/server/spa.go`)**:
  - All `/api/*` requests return `Cache-Control: private, no-store`; unknown `/api/*` paths return JSON `404` (`{"code":"not_found"}`), never `index.html`.
  - Static `/assets/*` (Vite hashed bundles) serve `Cache-Control: public, max-age=31536000, immutable` (unless `SPAOptions{DisableCache: true}` sets `no-store`).
  - PWA entrypoints (`/index.html`, `/sw.js`, `/registerSW.js`, `/manifest.webmanifest`, `/theme-init.js`) serve `Cache-Control: no-cache` so service worker updates apply cleanly; other static files (e.g. `/icons/*`) default to `Cache-Control: public, max-age=86400`.
  - Non-`/api/` `GET`/`HEAD` paths without a file extension fall back to `index.html` (`200`, `no-cache`); missing `.js`/`.css`/`.png` files, dotfiles, and `.map` files return `404`.

---

## 4. Internationalization Separation (Backend vs Client)

- **UI Chrome Translations (`en` / `de`)**: Owned exclusively by the client in `packages/core/src/i18n/` (`i18next` + parity tests) so installed PWAs and future mobile clients switch languages offline without server round-trips. Go returns machine-readable `code` + `params` in `APIError`.
- **Domain Content Translations (Database-Backed per Feature Slice)**:
  - User/instructor-authored content (Kanji meanings, Radical names, mnemonics, deck descriptions) belongs in typed SQLite `STRICT` translation tables per entity (e.g., `kanji_translations(kanji_id, locale, meaning, mnemonic, PRIMARY KEY (kanji_id, locale))`), queried via explicit locale fallback chains (`["de", "en"]`).

---

## 5. SQLite Hardening & WAL Concurrency (`internal/db`)

SQLite in WAL mode enables concurrent readers alongside a serialized writer while defending against file-permission, corruption, and SQL-injection/gadget classes:

1. **Writer Pool (`db.WriteQueries()`, `db.WriteTx(ctx, fn)`)**:
   - `SetMaxOpenConns(1)` — serializes writes cleanly in Go.
   - DSN pragmas: `_txlock=immediate`, `journal_mode(WAL)`, `synchronous(NORMAL)`, `busy_timeout(5000)`, `foreign_keys(1)`, `temp_store(MEMORY)`, `trusted_schema(0)`, `cell_size_check(1)`, `secure_delete(1)`.
   - Use `WriteTx` for multi-statement mutations and read-then-write sequences.
2. **Reader Pool (`db.ReadQueries()`)**:
   - `SetMaxOpenConns(max(4, runtime.NumCPU()))` — concurrent `SELECT` execution.
   - DSN includes `query_only(1)` alongside `busy_timeout(5000)`, `foreign_keys(1)`, `temp_store(MEMORY)`, `trusted_schema(0)`, `cell_size_check(1)`.
3. **File Permissions & Path Validation**:
   - Reject `file:` URIs in database path configuration.
   - Enforce `0o700` on database parent dir and `0o600` on DB, `-wal`, and `-shm` files.
4. **Schema, Queries, & Migrations**:
   - `STRICT` tables with **Unix epoch `INTEGER`** timestamps (`unixepoch()`).
   - Annotate `UPDATE` / `DELETE` statements with `sqlc` `:execrows`.
   - Use `goose.NewProvider(goose.DialectSQLite3, db.writer, subFS)` where `subFS` is `fs.Sub(migrationsFS, "migrations")`. Never hand-edit `internal/db/sqlcgen/`.

---

## 6. Multi-User Cohort Auth & Security Checklist

Before enabling multi-user university cohorts (`internal/auth/`, `/api/v1/study/*`, `/api/v1/instructor/*`), verify every item below:

- [ ] **Authentication**: Support university **OIDC + PKCE** SSO, **WebAuthn Passkeys**, or **Argon2id** password hashing (`golang.org/x/crypto/argon2`)—never plaintext, bcrypt-truncated, or unsalted hashes.
- [ ] **Web Sessions & Mobile Tokens**: Issue **`__Host-momiji_session`** cookies (`HttpOnly`, `Secure`, `SameSite=Lax`, `Path=/`, no `Domain`; only opt out of `Secure` via an explicit cookie config flag if serving plain HTTP locally—never via `isDev`) for Web/PWA clients, and opaque CSPRNG Bearer tokens (for future native Expo clients) — storing only **SHA-256 hashes** of 256-bit tokens in SQLite.
- [ ] **Logout**: Terminate sessions exclusively via **`POST /api/v1/auth/logout`** (`204 No Content`), deleting the DB session row (`:execrows`) and expiring the cookie.
- [ ] **Unauthenticated API Responses**: Protected routes return JSON `401` (`code: "auth.unauthorized"`); TanStack Query / `openapi-fetch` middleware routes the SPA cleanly to `/login`.
- [ ] **Reverse Proxy & Transport**: Enforce canonical `Host` validation and `Strict-Transport-Security` (HSTS) at the TLS-terminating reverse proxy.
- [ ] **Tenant Isolation**: Every user-owned query and mutation **must** scope by `AND user_id = ?` (or verified course/cohort membership) and use `:execrows` to fail closed.
- [ ] **Auth Rate Limiting**: Apply strict per-IP and per-account rate limiting on login, passkey assertion, and token exchange endpoints (`429` + `Retry-After`).
- [ ] **FERPA / GDPR Log Hygiene**: Never log email addresses, student names, raw tokens, `Cookie`/`Authorization` headers, or OIDC tokens via `slog`. Log opaque internal `user_id` and `request_id` only.

---

## 7. Testing, Linting & Release Verification

- **Database Tests**: Test queries, `WriteTx`, `query_only(1)`, `STRICT` constraints, and `:execrows` against real SQLite files in `t.TempDir()`.
- **HTTP Integration Tests**: Use `net/http/httptest` against `server.NewServer` to assert JSON DTO shapes, `201` + `Location`, `204`, `400`, `403` CSRF, `404` JSON isolation, `413` `MaxBodyBytes`, `415`, `422` `issues[]`, CSP headers, and SPA/PWA static cache headers.
- **Formatting & Linting (`make fmt`, `make lint`)**: Respects `.editorconfig` and runs `go vet ./...`, `golangci-lint` v2 (`run` + `fmt --diff` with `gofumpt`, `goimports`, and `depguard`, excluding generated `internal/db/sqlcgen/`), and Biome v2 (`biome check .`).
- **Verification & Release Gate (`make check`, `make release-check`, `make hooks`, `make image`)**:
  - `make check` runs `lint` + `test` (`go test -race ./...`, TypeScript checks, and Vitest suites).
  - `make release-check` verifies a clean Git tree, `VERSION`/tag parity, zero diff from `make generate` (`api/openapi.yaml`, `internal/db/sqlcgen/`, `packages/core/src/api/schema.d.ts`), and `make check`.
  - `make hooks` enables zero-dependency `.githooks/` (`pre-commit` staged lint/fmt + `pre-push` `make check`); `make image` builds `Containerfile` via `CONTAINER_ENGINE` (auto-detecting `docker` or `podman`).
