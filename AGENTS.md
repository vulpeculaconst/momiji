# Momiji — Agent Rules & Architecture Guide

Momiji (`github.com/vulpeculaconst/momiji`) is a multi-user Go + SQLite + OpenAPI 3.1 (`huma/v2`) + React 19 Vite PWA monorepo skeleton for a future Kanji & Radical Spaced Repetition System (SRS) built for university coursework, with a shared DOM-free TypeScript core (`packages/core`) ready for future Expo / React Native or Capacitor mobile clients.

## Architectural & Dependency Rules

1. **Stdlib-First Go & Reviewed Dependencies**: Use `net/http` (Go 1.22+ method/path routing), `http.NewCrossOriginProtection()`, `log/slog`, and `embed.FS`. Evaluate the Go standard library first before adding a runtime dependency; review and justify any non-trivial third-party dependency before adding it to `go.mod` (currently: `modernc.org/sqlite`, `pressly/goose/v3`, and `github.com/danielgtaylor/huma/v2`).
2. **Tooling via `tools.mod`**: Run `air`, `sqlc`, and `goose` via `go tool -modfile=tools.mod <tool>` or `Makefile`—never add CLI tool deps to `go.mod`.
3. **3-Layer Vertical Slices & Clean Boundaries**:
   - `cmd/momiji/main.go` wires config, DB, SPA static handler, HTTP server, and API slice handlers (`./bin/momiji`).
   - `cmd/openapi/main.go` exports deterministic `api/openapi.yaml` from Go Huma route & DTO definitions without opening SQLite.
   - `pkg/*` is app-agnostic (e.g., `pkg/apierr`). Never import `internal/*` from `pkg/*`.
   - `internal/server` owns HTTP security/CSP/CSRF/observability middleware, `/healthz`, `/api/*` JSON 404 isolation, Huma v2 JSON API setup (`NewAPI`), and SPA/PWA static & history-fallback serving.
   - `internal/<feature>/` owns strict 3-layer vertical slices:
     1. Persistence rows stay inside `internal/db/sqlcgen/` (never serialized directly to HTTP).
     2. Domain models & business rules (`model.go`, `service.go`) contain pure Go types (`time.Time`) and typed domain errors—zero `net/http`, `huma`, or JSON tags.
     3. HTTP transport (`dto.go`, `handler.go`) owns `huma.NewGroup(api, "/api/v1/...")`, `camelCase` JSON DTOs with ISO-8601 UTC timestamps, explicit domain↔DTO mappers, and `pkg/apierr` error mapping.
   - Feature slices never import each other directly; cross-slice contracts use small Go interfaces defined at the consumer and wired in `cmd/momiji/main.go`.
4. **OpenAPI Code-First Contract & API DX/UX**:
   - Go owns `/api/v1/*` routes, DTOs, and OpenAPI 3.1 schema via `huma/v2`; `make generate` exports `api/openapi.yaml` and regenerates `packages/core/src/api/schema.d.ts` via `openapi-typescript`.
   - Follow strict API DX/UX standards: plural kebab-case resource nouns, accurate methods & status codes (`200`, `201` + `Location`, `204`, `400`, `401`, `403`, `404`, `409`, `413`, `415`, `422` `issues[]`, `429`, `500`), collection envelopes `{ items, total }`, and `pkg/apierr.APIError` (`{ code, message, requestId, issues }`).
5. **Zero External CDNs, No `IsDev` Mode-Switching & Single Strict CSP**:
   - Never branch application behavior on an `isDev` / `MOMIJI_ENV` boolean. Configure explicit, secure-by-default capabilities at `cmd/momiji/main.go` (`MOMIJI_LOG_FORMAT`, `MOMIJI_STATIC_DIR`, `MOMIJI_EXPOSE_OPENAPI`).
   - Disable Huma's built-in CDN docs (`cfg.DocsPath = ""`) unconditionally; expose `/api/openapi` schemas only when `ExposeOpenAPI` is enabled.
   - Bundle all JS, CSS, `@fontsource` fonts, and SVGs locally into `web/dist/` (embedded via `//go:embed all:dist` in `web/embed.go`).
   - Enforce one strict static CSP everywhere: `default-src 'self'`, `script-src 'self'`, `style-src 'self'`, `img-src 'self' data: blob:`, `font-src 'self'`, `connect-src 'self'`, `worker-src 'self'`, `manifest-src 'self'`, `form-action 'self'`, `base-uri 'none'`, `object-src 'none'`, and `frame-ancestors 'none'`—zero inline scripts (`web/public/theme-init.js` is external), zero `'unsafe-inline'`, zero `'unsafe-eval'`.
6. **DOM-Free `packages/core` & Colocated React PWA UI (`web/`)**:
   - `packages/core` (`@momiji/core`, extending `@momiji/tsconfig/core.json`) compiles with `"lib": ["ES2023"]` and **no `DOM` lib**—it owns typed `openapi-fetch` API clients, client `i18next` (`en`/`de`) JSON catalogs with automated parity tests, presentation-independent UI state logic (`theme/`, `toast/`, error lookup), storage adapter contracts (`KeyValueStorage`), and future FSRS/sync/Japanese text logic reusable in Expo / React Native.
   - `packages/tsconfig` (`@momiji/tsconfig`) owns shared layered TypeScript presets (`base.json` → `core.json` / `react.json`).
   - `web/` (`@momiji/web`) owns React 19 + React Router + TanStack Query + `vite-plugin-pwa`, global foundation CSS (`web/src/styles/`), thin colocated UI primitives (`web/src/ui/<Component>/` with colocated `<Component>.css` inside `@layer components`—never importing `web/src/features/*` or `web/src/lib/api.ts`), and feature slices (`web/src/features/<feature>/` with colocated CSS).
   - Prefer native modern HTML (`<dialog>`, `popover`, `<details>`, `<ruby>`) first; reach for headless `react-aria-components` only when native HTML cannot meet accessibility/IME requirements. Favor editorial lists and responsive grids over data tables.
7. **SQLite Hardening**: Separate writer (`_txlock=immediate`, `trusted_schema(0)`, `secure_delete(1)`) and reader (`query_only(1)`) pools, `0o700`/`0o600` permissions, no `file:` URIs, `STRICT` tables with Unix epoch `INTEGER` timestamps, `:execrows` on mutations, and `goose.NewProvider`.
8. **Browser Support Policy**: Target `Baseline 2024 / Newly available` with graceful progressive enhancement (`@supports` fallbacks, `popover` fallback).

## Mandatory Workflows

- **Before writing HTML, CSS, or client-side JS**: Invoke the global `modern-web-guidance` skill first.
- **Before designing new UI screens, components, or visual tokens**: Follow [`.agents/skills/design-loop/SKILL.md`](.agents/skills/design-loop/SKILL.md) and [`docs/design/DESIGN.md`](docs/design/DESIGN.md).
- **After major feature milestones**: Run the 3-architect review in [`.agents/skills/architect-review/SKILL.md`](.agents/skills/architect-review/SKILL.md) (including API DX/UX & 3-layer audit) before merging or starting the next slice.
- **Task-specific runbooks**: Load the matching skill in `.agents/skills/` (`openapi-go-api`, `go-sqlite-sqlc`, `react-pwa-ui`) before editing API endpoints, SQLite/sqlc, or React/PWA components.

## Directory Map

```text
api/openapi.yaml        Committed OpenAPI 3.1 spec exported from Go Huma routes
cmd/
  momiji/main.go        Entrypoint, HTTP server, middleware, API & SPA wiring
  openapi/main.go       Deterministic OpenAPI 3.1 YAML exporter (no DB required)
pkg/
  apierr/               App-agnostic, stdlib-only unified APIError envelope (with humaerr/ Huma v2 adapter)
internal/
  config/               Runtime config (env + flags)
  db/                   Hardened SQLite WAL pools, goose.NewProvider migrations, sqlcgen
  server/               Security/CSP/CSRF/observability middleware, Huma setup, /healthz, SPA/PWA serving
  smoke/                Disposable 3-layer vertical slice (model, service, dto, handler) proving the stack
packages/
  tsconfig/             Shared layered @momiji/tsconfig presets (base.json -> core.json / react.json)
  core/                 DOM-free @momiji/core (openapi-fetch, i18next, theme/toast logic, KeyValueStorage)
web/
  embed.go              Embeds web/dist (//go:embed all:dist)
  vite.config.ts        Vite + React 19 + SVGR + vite-plugin-pwa (Workbox + runtime font caching)
  public/               theme-init.js (CSP-safe pre-paint theme script) & PWA icons
  src/
    styles/             Global Tatsutagawa Folio cascade layers, tokens, fonts, base, layout, primitives
    ui/                 Thin colocated UI primitives (AppShell, Icon, LocaleSwitcher, PwaStatus, ThemeToggle, Toast)
    features/           Feature slices with colocated CSS (e.g. features/smoke/)
    icons/              Standalone SVGs
  dist/                 Built production bundle served from Go embed.FS (gitignored except .gitkeep)
docs/
  architecture/         BACKEND.md & FRONTEND.md
  design/               DESIGN.md & static HTML/CSS mocks
.agents/skills/         openapi-go-api, go-sqlite-sqlc, react-pwa-ui, design-loop, architect-review
```

## Core Commands

- `make dev` — Hot-reload dev stack (`air` Go API on `:8080` + Vite React SPA on `:5173` with `/api` proxy).
- `make generate` — Run `sqlc generate`, export `api/openapi.yaml`, and generate `packages/core/src/api/schema.d.ts`.
- `make test` — Run `go test -race ./...`, TypeScript checks, and Vitest suites (`packages/core` + `web`).
- `make build` — Generate code, build Vite PWA assets, and compile static `CGO_ENABLED=0` `./bin/momiji`.
- `make migrate-create NAME=...` — Create a new `goose` SQL migration in `internal/db/migrations/`.

## Deep-Dive Documentation

- Backend: [`docs/architecture/BACKEND.md`](docs/architecture/BACKEND.md)
- Frontend: [`docs/architecture/FRONTEND.md`](docs/architecture/FRONTEND.md)
- Visual Design: [`docs/design/DESIGN.md`](docs/design/DESIGN.md)
- Skills: [`openapi-go-api`](.agents/skills/openapi-go-api/SKILL.md), [`go-sqlite-sqlc`](.agents/skills/go-sqlite-sqlc/SKILL.md), [`react-pwa-ui`](.agents/skills/react-pwa-ui/SKILL.md), [`design-loop`](.agents/skills/design-loop/SKILL.md), [`architect-review`](.agents/skills/architect-review/SKILL.md)
