---
name: backend
description: How to build and review Momiji Go backend code (Huma v2/OpenAPI 3.1, SQLite/sqlc/Goose, server AuthN/AuthZ, security headers, log/slog, concurrency, tests). Use when creating, editing, or reviewing Go files under cmd/, internal/, or pkg/, SQL migrations/queries, sqlc/Goose/golangci config, API routes/DTOs, server auth/OIDC/API keys, MOMIJI_* config flags, Go logging, or Go tests.
---

# Momiji Backend Guide

How-to guide for Momiji's Go backend. For locked architecture decisions and *why* they exist, read [`docs/architecture/BACKEND.md`](../../../docs/architecture/BACKEND.md).

## Incremental Convergence

- **New features & packages** follow the modular-monolith architecture (pure feature cores + separate adapter trees) strictly.
- **Edits to legacy packages** apply portable invariants immediately (error handling, canonical `log/slog`, security/auth checks, SQLite hygiene, focused tests) without unrequested repo-wide rewrites.
- **Package restructuring** happens in dedicated, behavior-preserving migration slices—never mixed silently into unrelated feature work.

## References (in Typical Build Order)

| Step | Reference | Read when… |
|---:|---|---|
| 1 | [`architecture-boundaries.md`](references/architecture-boundaries.md) | Placing new packages/files, checking DAG/`depguard` rules, `internal/` vs `pkg/`, or cross-feature ports. |
| 2 | [`go-design-dx.md`](references/go-design-dx.md) | Designing Go interfaces, constructors, signatures, naming, or splitting large files. |
| 3 | [`rest-api-dx.md`](references/rest-api-dx.md) | Designing `/api/v1` endpoints, `camelCase` DTOs, `APIError`, cursor pagination, idempotency, or OpenAPI 3.1 DX. |
| 4 | [`domain-service.md`](references/domain-service.md) | Building `internal/<feature>/` entities, value objects, invariants, or compute-before-write services. |
| 5 | [`auth-authz.md`](references/auth-authz.md) | Implementing `internal/authz`, `Actor`, scopes, 4-way identity schema, route policies, tenancy, or OIDC drop-in. |
| 5 | [references/oidc.md](./references/oidc.md) | Designing or implementing multi-provider OIDC (pre-implementation protocol baseline). |
| 5 | [`security-hardening.md`](references/security-hardening.md) | Handling credentials, token hashing, CSRF, cookies, Argon2id, rate limits, or CSP/security headers. |
| 5 | [`config.md`](references/config.md) | Adding or modifying `internal/config`, YAML/JSON config schemas, `MOMIJI_*` env vars, `*_FILE` secrets, `momiji config` CLI, or startup guards. |
| 6 | [`sqlite-storage.md`](references/sqlite-storage.md) | Creating Goose migrations, `sqlc` queries, split reader/writer pools, pragmas, `STRICT` tables, row mappers, or transactions. |
| 7 | [`http-transport.md`](references/http-transport.md) | Writing Huma v2 handlers, DTOs, `errors.go`, `openapi.go`, `cmd/openapi`, timeouts, or static PWA hosting. |
| 8 | [`errors.md`](references/errors.md) | Defining sentinel/typed errors, dot-namespaced wire codes, or handle-or-return translation boundaries. |
| 8 | [`logging.md`](references/logging.md) | Choosing when/what/level to log, canonical `log/slog` fields, `*Context` propagation, or redaction. |
| 8 | [`concurrency-lifecycle.md`](references/concurrency-lifecycle.md) | Spawning goroutines, graceful shutdown, semaphores, `time.Timer`/`time.After`, or bounded maps. |
| 9 | [`testing.md`](references/testing.md) | Writing pure unit tests, real SQLite tests, HTTP contract/security/redaction tests, or fuzz tests. |
| 9 | [`gotchas.md`](references/gotchas.md) | Debugging `SQLITE_BUSY`, typed nil errors, `LIMIT -1`, Huma `/docs`/`422` echo, CSP-blocked OIDC, or cookie/CSRF traps. |

## Verification

- Architecture & locked decisions: [`docs/architecture/BACKEND.md`](../../../docs/architecture/BACKEND.md).
- Run `make generate` after SQL/route/DTO edits, then `make check` and `make build` (plus `architect-review` at milestones).
