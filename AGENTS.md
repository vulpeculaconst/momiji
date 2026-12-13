# Momiji — Agent Rules

Multi-user Kanji & Radical SRS monorepo: Go/SQLite API (`internal/`), React 19 PWA (`web/`), and DOM-free TypeScript core (`packages/core`) for future mobile clients.

## Global Invariants

- **Never hand-edit generated files**: `internal/db/sqlcgen/`, `api/openapi.yaml`, and `packages/core/src/api/schema.d.ts` are code-first outputs; run `make generate` after SQL, route, or DTO changes.
- **No `isDev` / `MOMIJI_ENV` branching**: Use explicit, secure-by-default capability flags across backend, config, and frontend.
- **Zero external CDNs & one strict static CSP**: Bundle all JS, CSS, fonts, and SVGs locally; zero inline scripts, `'unsafe-inline'`, or `'unsafe-eval'`.
- **Stdlib-first, strong third-party libs when warranted**: Prefer the Go standard library first; adopt a strong, well-maintained third-party library when it clearly improves on stdlib or fills a gap stdlib does not cover. Keep CLI dev tools in `tools.mod` / `golangci-lint.mod`, never `go.mod`.
- **Intentional `log/slog` logging**: Log meaningful lifecycle, mutation, security, and error events with `*Context` methods (`server.EnsureContextLogger` propagates `request_id`, zero PII, `sloglint` attr-only) and review every log site for necessity and accurate level (`Debug`/`Info`/`Warn`/`Error`).
- **Verify before finishing**: Run `make check` (`lint` + `test`); run `make help` for build, migration, and release targets.

## Read On Demand

- `docs/architecture/BACKEND.md` — before editing `cmd/`, `internal/`, `pkg/`, SQL, HTTP/API, or auth.
- `docs/architecture/FRONTEND.md` — before editing `packages/core/` or `web/` (architecture, PWA, i18n, UI boundaries).
- `docs/design/DESIGN.md` — before designing or styling UI, tokens, typography, or SVGs.
