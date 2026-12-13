# Momiji — Agent Rules

Multi-user Kanji & Radical SRS monorepo: Go/SQLite API (`internal/`), React 19 PWA (`web/`), and DOM-free TypeScript core (`packages/core`) for future mobile clients.

## Global Invariants

- **Never hand-edit generated files**: `internal/db/sqlcgen/`, `api/openapi.yaml`, and `packages/core/src/api/schema.d.ts` are code-first outputs; run `make generate` after SQL, route, or DTO changes.
- **No `isDev` / `MOMIJI_ENV` branching**: Use explicit, secure-by-default capability flags across backend, config, and frontend.
- **Zero external CDNs & one strict static CSP**: Bundle all JS, CSS, fonts, and SVGs locally; zero inline scripts, `'unsafe-inline'`, or `'unsafe-eval'`.
- **Lean, isolated Go dependencies**: Prefer stdlib before adding `go.mod` runtime deps; keep CLI dev tools in `tools.mod` / `golangci-lint.mod`, never `go.mod`.
- **Verify before finishing**: Run `make check` (`lint` + `test`); run `make help` for build, migration, and release targets.

## Read On Demand

- `docs/architecture/BACKEND.md` — before editing `cmd/`, `internal/`, `pkg/`, SQL, HTTP/API, or auth.
- `docs/architecture/FRONTEND.md` — before editing `packages/core/` or `web/` (architecture, PWA, i18n, UI boundaries).
- `docs/design/DESIGN.md` — before designing or styling UI, tokens, typography, or SVGs.
