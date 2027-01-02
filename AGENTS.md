# Momiji — Agent Rules

Multi-user Kanji & Radical SRS monorepo: Go/SQLite API (`internal/`, entrypoint `cmd/momiji`), React 19 PWA (`web/`), DOM-free TypeScript core (`packages/core`), DOM-free shared React glue (`packages/react`), and icon registry (`packages/icons`) for future mobile clients. npm workspaces cover `packages/*` and `web`.

## Global Invariants

- **Never hand-edit generated files**: `internal/db/sqlcgen/` (target: `internal/sqlite/internal/sqlcgen/`), `api/openapi.yaml`, and `packages/core/src/api/schema.d.ts` are code-first outputs; run `make generate` after SQL, route, or DTO changes.
- **No `isDev` / `MOMIJI_ENV` branching**: Use explicit, secure-by-default capability flags across backend, config, and frontend.
- **Zero external CDNs & one strict static CSP**: Bundle all JS, CSS, fonts (`@fontsource`), and SVGs locally; zero inline scripts, `'unsafe-inline'`, or `'unsafe-eval'`.
- **Platform/stdlib-first, strong third-party libs when warranted**: Prefer the Go standard library and native HTML/CSS/web APIs first; adopt a strong, well-maintained third-party library behind narrow boundaries when it clearly improves on platform defaults or fills a gap. Keep Go CLI dev tools in `tools.mod` / `golangci-lint.mod`, never `go.mod`.
- **Intentional `log/slog` logging**: Log meaningful lifecycle, mutation, security, and error events with `*Context` methods (`server.EnsureContextLogger` — target: `httpapi.EnsureContextLogger` — propagates `request_id`, zero PII, `sloglint` attr-only) and review every log site for necessity and accurate level (`Debug`/`Info`/`Warn`/`Error`).
- **Verify before finishing**: Run `make check` (`lint` + `test`); run `make help` for build, migration, and release targets.

## Delivery Workflow

- **Pre-implementation API & DX review**: Before coding a new vertical slice or API contract, validate abstraction boundaries, extensibility, maintainability, testability, idiomaticity, and OpenAPI/TS DX.
- **Incremental commits & 2-tier review**: Build multi-part features on a feature branch in small, independently verifiable slices (linear history)—run a focused diff-scoped read-only `architect-review` (1–2 matching reviewers) after each slice, and finish with a full parallel milestone gate and `make check`.
- **Optional subagent delegation**: Use appropriately scoped subagents across planning, implementation, and review—matching model, effort, and read-only scope to task risk—to keep main context compact (not needed when already running inside `/swarm`).

## Workflow Commands

- `make dev` starts Vite plus Air hot-reloaded Go API. It intentionally sets `MOMIJI_LOG_FORMAT=text`, `MOMIJI_EXPOSE_OPENAPI=true`, and `MOMIJI_ALLOW_INSECURE_COOKIES=true` for the local Go process.
- `make generate` runs sqlc, exports `api/openapi.yaml` via `cmd/openapi`, then regenerates TS API types. `make build` depends on `generate` + `assets` and builds a `CGO_ENABLED=0` static binary.
- `make migrate-create NAME=add_kanji` creates a Goose SQL migration; tooling runs through `go tool -modfile=tools.mod` (and `golangci-lint.mod` for lint).
- `make hooks` enables `.githooks` (`core.hooksPath`) for pre-commit/pre-push checks.
- `make test` runs `go test -race ./...`, `npm run typecheck`, then `npm run test` (Vitest across workspaces). `make lint` includes `go vet`, golangci-lint, Go format diff check, and Biome.

## Read On Demand

- `docs/architecture/ENGINEERING.md` — shared testing philosophy, slice/convergence discipline, doc longevity rules, and subagent right-sizing.
- `docs/architecture/BACKEND.md` — before editing `cmd/`, `internal/`, `pkg/`, SQL, HTTP/API, or auth (target architecture decisions, package boundaries, security & persistence invariants); the `backend` skill (`.agents/skills/backend/SKILL.md`) holds the how-to (Go design, REST/HTTP DX, SQLite/sqlc, auth, logging, testing).
- `docs/architecture/FRONTEND.md` — before editing `packages/core/`, `packages/react/`, or `web/` (architecture decisions, workspace boundaries, Expo reuse); the `frontend` skill (`.agents/skills/frontend/SKILL.md`) holds the how-to (layout, naming, components, testing).
- `docs/design/DESIGN.md` — before designing or styling UI, tokens, typography, or SVGs.
- `CONTRIBUTING.md` — detailed setup, tool-module, and pull-request expectations.
- `docs/architecture/LEARNING_MODEL.md` — before changing SRS scheduling or rating logic.
- `docs/architecture/SRS_DESIGN.md` — before designing or implementing FSRS-6 scheduling, deck enrollment, lessons, or SRS reviews.
- `docs/architecture/CARD_DESIGN.md` (and `docs/architecture/cards/`) — before designing or implementing study cards or ad-hoc study sessions.
