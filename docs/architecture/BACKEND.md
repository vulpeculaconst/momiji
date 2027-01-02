# Backend Architecture

This document records the locked-in target architecture decisions for Momiji's Go backend (`github.com/vulpeculaconst/momiji`) and the reasoning behind them. It compiles into a single static `CGO_ENABLED=0` binary embedding the React 19 PWA (`web/`) and exposing a code-first OpenAPI 3.1 contract consumed by `@momiji/core` and future Expo mobile clients.

For day-to-day how-to guidance (boundaries, Go/REST DX, HTTP transport, SQLite/sqlc, AuthN/AuthZ, security, config, errors, logging, concurrency, testing, and gotchas), see the [`backend` skill](../../.agents/skills/backend/SKILL.md).

## 1. Modular Monolith & Package Boundaries

Momiji uses **package-level compiler enforcement** rather than same-package file conventions: pure feature cores define domain logic and narrow ports, while transport (`httpapi`) and persistence (`sqlite`) live in separate adapter trees wired once at the composition root.

| Package | Role | Allowed Dependencies |
| :--- | :--- | :--- |
| `cmd/momiji` | Single composition root: config loading, adapter wiring, lifecycle, graceful shutdown. | All `internal/*` packages. |
| `cmd/openapi` | Exports `api/openapi.yaml` from route definitions with **zero** DB/storage dependency. | `internal/httpapi` only (no SQL or `internal/sqlite`). |
| `internal/<feature>` | Pure vertical domains (e.g., `auth`, `srs`; live domains under `internal/`): entities, domain errors, consumer-defined ports, `Service`. | Stdlib, `internal/authz`, `pkg/*`, DAG-ordered sibling ports. Zero HTTP, SQL, config, or adapter imports. |
| `internal/config` | Layered config loader & validator. | Stdlib + YAML decoder only; parsed once in `cmd/momiji`. |
| `internal/authz` | Pure stdlib-only leaf: immutable `Actor`, `Role`, `AuthMethod`, `Scope`, fail-closed `ScopeSet`, policy helpers. | Stdlib only (zero internal imports, zero PII). |
| `internal/httpapi` | Inbound Huma v2 (`humago` on stdlib `net/http`) adapter: middleware, CSRF, credential extraction, DTOs, error mapping, CSP, embedded PWA. | `internal/<feature>`, `internal/authz`, Huma/`net/http`. Zero SQL or `internal/sqlite`. |
| `internal/sqlite` | Outbound persistence subtree: migrations, queries, split reader/writer pools, search, tx helpers, `Store` implementations. | `internal/<feature>`, `internal/authz`, SQLite/migration libs, `internal/sqlite/internal/sqlcgen`. |
| `internal/sqlite/internal/sqlcgen` | Generated `sqlc` query code — **compiler-private** via Go's native `internal/` rule. | Unreachable outside `internal/sqlite/...`. |
| `internal/<adapter>` | Outbound non-SQL adapters implementing narrow consumer ports (e.g., `fsrs`, `oidc`). | Wrapped library + target feature/authz types (never `httpapi`). |
| `pkg/*` | Reserved strictly for zero-internal-dep, intentionally public reusable packages (e.g., `pkg/richtext`). | Default everything else to `internal/`. |

**Why separate adapter trees over single-package features or per-feature subpackages?** In Go, visibility is per package, not per file—colocating `handler.go`, `service.go`, and `store.go` lets handlers bypass services and lets `:=` type inference leak `sqlcgen`. Separate adapter trees compiler-hide `sqlcgen`, keep multi-table SQLite atomic transactions simple, and avoid per-feature domain/http/storage subpackage sprawl and import aliasing.

Package-level `depguard` rules in `.golangci.yml` enforce these boundaries with zero filename globs.

## 2. Persistence & SQLite Transaction Model

Pure-Go **`modernc.org/sqlite`** keeps builds `CGO_ENABLED=0`. Schema evolves through forward-only **Goose** migrations; queries use **`sqlc`** (no dynamic SQL strings). New tables use **`STRICT`** and UTC Unix epoch **`INTEGER`** timestamps (mapped to `time.Time` internally and ISO 8601 UTC on the wire). Split serialized **writer** and concurrent **reader** pools isolate writes from reads; services compute business logic purely in memory, then invoke one atomic `Store` write method.

## 3. HTTP API, OpenAPI Contract & Static PWA Hosting

**Huma v2** (`humago` on stdlib `net/http`) generates `api/openapi.yaml` code-first via `cmd/openapi`, feeding `@momiji/core`'s generated TypeScript client (`make generate`). All `/api/v1/*` JSON keys and query params use **`camelCase`** (enum values `snake_case`, error codes dot-namespaced). Errors use Momiji's **`APIError`** envelope (`application/json`) so web and mobile clients own copy translation. One static CSP with zero external CDNs or inline scripts protects both API and embedded PWA HTML; unmatched API paths always return JSON `404`.

## 4. AuthN, AuthZ & Multi-User Security Posture

- **Identity separation & roles:** Global roles separate standard users (`user`), content publishers (`curator`), and system administrators (`admin`, with self-modification and atomic last-admin protections). Root-level visibility and sharing grants inherit to child items. Bootstrap, invite/registration gating, admin-issued reset links, forced credential-change gates, and public non-tenant reads are fail-closed.
- **Explicit `authz.Actor`:** `httpapi` resolves credentials once and passes immutable `authz.Actor` explicitly to feature services. Effective permission is `Authenticated ∧ HasScope ∧ (RoleGrants ∨ Owns ∨ ResourceGrant)`—empty/unknown scopes and zero-value `Actor{}` fail closed.
- **Default-deny routes & two-layer tenancy:** Every route registers through one of 5 typed policy tiers (public, interactive user, curator-or-admin, user-or-API-key with non-admin scope, interactive admin). Tenant isolation holds in both service AuthZ checks and scoped SQL queries.
- **Multi-AuthN & OIDC:** Single-credential resolution checks explicit headers before cookies with zero fallback; CSRF protects cookie-auth mutations and pre-auth state-changing/session-creating endpoints. Multi-provider OIDC runs behind a static registry of narrow provider adapters with per-provider callbacks, RFC 9207 mix-up checks, PKCE, and explicit authenticated linking.

## 5. Configuration, Observability & Single-Binary Deployment

Zero `isDev` or `MOMIJI_ENV` branching: every toggle is an explicit fail-closed capability flag. Configuration layers defaults → optional nested `snake_case` YAML/JSON config file → mechanically derived `MOMIJI_*` env overrides → secret-file references → CLI flags, parsed once in `cmd/momiji` (`internal/config` and `schemas/config.schema.json` are the live source of truth). Observability uses stdlib **`log/slog`** with context propagation, canonical `snake_case` fields, and zero PII/secrets. The binary ships as a single static executable with bounded timeouts, supervised background jobs, and graceful signal-driven shutdown.

## 6. Library Policy & Sources of Truth

Prefer the Go stdlib (`net/http`, `log/slog`, `testing`, `crypto/*`, `encoding/json`) and adopt maintained third-party packages behind narrow adapters where they fill a real gap. **Do not duplicate version or dependency lists here** — read `go.mod` for the Go version and installed runtime libraries, and `tools.mod` / `golangci-lint.mod` for CLI/lint tooling (never add dev tools to `go.mod`).

---

**Implementation guide:** [`.agents/skills/backend/SKILL.md`](../../.agents/skills/backend/SKILL.md)
