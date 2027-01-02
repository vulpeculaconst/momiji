# Architecture Boundaries
> Modular-monolith package layout, dependency DAG, and package-level `depguard` boundary enforcement.

**Read when:** Placing new packages or files, adding imports across `internal/` or `cmd/`, defining cross-feature ports, or wiring `cmd/momiji` vs `cmd/openapi`.

## Rules

| Do | Don't |
|---|---|
| Put domain cores, ports, and services in `internal/<feature>/` (one cohesive package per vertical domain). | Colocate HTTP handlers, SQL queries, and domain logic in one package or split features into per-feature domain/http/storage subpackages. |
| Hide generated `sqlc` output under `internal/sqlite/internal/sqlcgen` so Go's compiler blocks external imports. | Export `sqlcgen` row types, leak them via `:=`, or place generated SQL outside `internal/sqlite/internal/`. |
| Default every internal package to `internal/`; reserve `pkg/` for zero-internal-dep, public reusable packages. | Drop app-specific helpers or internal domain packages into `pkg/`. |
| Wire adapters and concrete dependencies once in `cmd/momiji`. | Instantiate SQLite pools, HTTP clients, or adapters inside feature packages or `init()`. |
| Keep `cmd/openapi` DB-free: depend only on stdlib, `internal/httpapi`, and `huma/v2`. | Import `database/sql`, `modernc.org/sqlite`, or `internal/sqlite` from `cmd/openapi`. |
| Communicate across features in a strict DAG via narrow consumer-defined interfaces and local types. | Create circular feature imports or import another feature's concrete `Store`. |
| Put composite read-model ports in `internal/httpapi` or a dedicated read-only feature package, backed by SQL in `internal/sqlite`. | Compose dashboard screens via N+1 sequential calls across multiple feature services. |
| Enforce all package-level `depguard` rules below with zero filename globs. | Rely on naming conventions or per-file review comments to prevent layer leaks. |

### Directory Layout

```text
cmd/
  momiji/                   # Single composition root (flags, config, wiring, web.FS, lifecycle)
  openapi/                  # DB-free OpenAPI 3.1 exporter (stdlib + internal/httpapi + huma/v2)
internal/
  authz/                    # Stdlib-only leaf: Actor, Role, Scope, ScopeSet, policy helpers
  config/                   # Layered YAML/JSON/env/*_FILE config loader & validator (cmd/momiji only)
  <feature>/                # Pure vertical domains (e.g., auth, srs; see internal/ for live domains)
  httpapi/                  # Inbound Huma v2 + net/http adapter, DTOs, EnsureContextLogger, PWA
  sqlite/                   # Outbound persistence: migrations/, queries/, pools, tx, Store impls
    internal/sqlcgen/       # Compiler-private sqlc output (unreachable outside internal/sqlite/...)
  <adapter>/                # Outbound library/protocol adapters implementing feature ports (e.g., fsrs, oidc; see internal/ for live adapters)
pkg/
  <lib>/                    # Zero-internal-dep, intentionally public reusable packages only (e.g., richtext)
web/embed.go                # Exports embedded SPA embed.FS, wired by cmd/momiji into internal/httpapi
```

### Dependency DAG

```text
cmd/momiji ──> web.FS + internal/{config,httpapi,sqlite,<adapter>...} ──> internal/<feature> ──> internal/authz
cmd/openapi ──> internal/httpapi ──> internal/<feature> ──> internal/authz (stdlib only)
```

- **Allowed feature DAG direction:** keep cross-feature imports strictly acyclic (e.g., higher-level study/SRS features importing lower-level lexicon/auth domains; cycles are forbidden).
- **Config boundary:** `internal/config` is loaded and validated once in `cmd/momiji`; feature packages never import `internal/config` or call `os.Getenv`—they receive narrow typed structs.
- **Adapter boundary:** outbound adapters implement feature ports structurally (e.g., `internal/oidc` implementing `auth.ExternalIdentityProvider`) and never import `internal/httpapi`.
- `httpapi.EnsureContextLogger` keeps request-scoped logging in the transport adapter.

### Package-Level `depguard` Rules

Zero filename globs; rules target package import paths directly. **`.golangci.yml` is the single source of truth** for exact allow/deny import lists—inspect it when adding packages or third-party dependencies.

| Package Glob | Rule | Layer Boundary |
|---|---|---|
| `internal/authz/**` | Allow only | `$gostd` (zero internal or third-party deps) |
| `internal/config/**` | Allow only | `$gostd` + config format lib (e.g., YAML parser); imported by `cmd/momiji` only (deny HTTP, SQL, Huma, `internal/authz`, features, adapters) |
| `internal/<feature>/**` *(deny-by-default on `internal/**`, excluding adapters & composition)* | Deny | HTTP/transport libs, SQL/migration drivers, wrapped external libs, `internal/config`, `internal/httpapi`, `internal/sqlite`, and `internal/<adapter>` packages |
| `internal/httpapi/**` | Deny | SQL/migration drivers, wrapped external libs, `internal/config`, `internal/sqlite`, and `internal/<adapter>` packages |
| `internal/sqlite/**` | Deny | HTTP/transport libs, non-SQL wrapped external libs, `internal/config`, `internal/httpapi`, and `internal/<adapter>` packages |
| `internal/<adapter>/**` | Allow wrapped lib + target feature/`internal/authz`; Deny | `internal/config`, `internal/httpapi`, `internal/sqlite` |
| `pkg/**` | Deny | `internal/` (all internal module imports) |
| `cmd/openapi/**` | Allow only | `$gostd`, `internal/httpapi`, Huma (deny SQL drivers and `internal/sqlite`) |

### Cross-Feature Communication & Read Models

- **Write/command path:** when feature A calls feature B (following the DAG above), A defines a narrow consumer interface with A's own types; `cmd/momiji` wires B's implementation.
- **Composite read path:** define a read-model port in `internal/httpapi` or a dedicated read-only feature package, fulfilled by one SQL query in `internal/sqlite` rather than N+1 service calls.
- **External libraries:** wrap non-SQL third-party libs (e.g., scheduling, OIDC/OAuth, archive decompression) in small `internal/<adapter>` packages implementing the consumer's narrow port.

**See also:** [go-design-dx.md](./go-design-dx.md) · [domain-service.md](./domain-service.md) · [BACKEND.md](../../../../docs/architecture/BACKEND.md)
