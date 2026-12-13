# Momiji (紅葉)

Momiji is a multi-user Go, SQLite, OpenAPI 3.1 (`huma/v2`), and React 19 Vite PWA application skeleton designed for a future university Kanji & Radical Spaced Repetition System (SRS), with a shared DOM-free TypeScript core (`packages/core`) ready for future mobile clients.

It prioritizes minimal dependencies, stdlib-first Go, zero external CDNs, hardened security defaults, 3-layer vertical slices, and offline-ready PWA delivery inside a single static Go binary.

## Architecture Overview

```mermaid
flowchart LR
    Browser["Browser / Installed PWA (React 19 + Workbox SW)"]
    Core["packages/core (openapi-fetch + i18next + Future FSRS/Sync)"]
    Middleware["RequestID + Logger + Recover + Strict CSP + MaxBody + CrossOriginProtection"]
    Router["net/http + Huma v2 (/api/v1/*) + SPA Handler (/)"]
    Slice["3-Layer Vertical Slice (internal/<feature>: handler/dto -> service -> DB)"]
    Err["pkg/apierr (Unified JSON APIError)"]
    DB["internal/db (Hardened Split SQLite Pools + sqlc + goose)"]
    Assets["web/dist (/assets/, manifest.webmanifest, sw.js via embed.FS)"]

    Browser --> Core
    Core -->|"JSON /api/v1/*"| Middleware
    Browser -->|"Static / SPA routes"| Middleware
    Middleware --> Router
    Router --> Slice
    Router --> Assets
    Slice --> Err
    Slice -->|"ReadQueries / WriteTx"| DB
```

## Prerequisites

- **Go**: `1.27+` (uses `go tool -modfile=tools.mod` for dev CLI tools)
- **Node.js & npm**: for npm workspaces (`packages/core` and `web/` with Vite, React 19, TypeScript, and Vitest)
- **GNU Make**: task runner for dev, codegen, tests, and builds

## Quickstart

```bash
# 1. Install workspace dependencies (packages/core + web)
npm install

# 2. Start hot-reload development environment (Vite on :5173 + air Go API on :8080)
make dev

# 3. Run Go race tests, TypeScript checks, and Vitest suites
make test

# 4. Build static production binary (CGO_ENABLED=0 -> ./bin/momiji)
make build
```

Run `make help` to list all available targets.

## Directory Map

| Path | Purpose |
| :--- | :--- |
| `api/openapi.yaml` | Committed OpenAPI 3.1 contract exported from Go Huma route & DTO definitions |
| `cmd/momiji/main.go` | Application entrypoint, dependency wiring, hardened `http.Server` lifecycle |
| `cmd/openapi/main.go` | Deterministic OpenAPI YAML exporter (no database required) |
| `pkg/apierr/` | App-agnostic, stdlib-only unified JSON `APIError` envelope (plus `humaerr/` Huma v2 adapter) |
| `internal/config/` | Environment & flag configuration loading |
| `internal/db/` | Hardened split SQLite WAL pools, `goose.NewProvider` migrations, `sqlcgen` |
| `internal/server/` | Security/CSP/CSRF/observability middleware, Huma v2 setup, `/healthz`, SPA/PWA static serving |
| `internal/smoke/` | End-to-end 3-layer vertical slice template (`model`, `service`, `dto`, `handler`) |
| `packages/tsconfig/` | Shared layered TypeScript presets (`@momiji/tsconfig`: `base.json` → `core.json` / `react.json`) |
| `packages/core/` | DOM-free `@momiji/core` (`openapi-fetch` client, `i18next` `en`/`de` catalogs + parity tests, `KeyValueStorage`) |
| `web/` | React 19 + Vite + `vite-plugin-pwa` frontend, Tatsutagawa CSS (`src/styles/`), standalone SVGs (`src/icons/*.svg`) |
| `web/embed.go` | Embeds `web/dist/` (`//go:embed all:dist`) into the Go binary |
| `docs/architecture/` | Locked-in [Backend](docs/architecture/BACKEND.md) and [Frontend](docs/architecture/FRONTEND.md) guides |
| `docs/design/` | [Visual Design Spec](docs/design/DESIGN.md) and static [HTML/CSS mocks](docs/design/mocks/README.md) |
| `.agents/skills/` | Workspace skills (`openapi-go-api`, `go-sqlite-sqlc`, `react-pwa-ui`, `design-loop`, `architect-review`) |

## Removing the Smoke Slice

Once you are ready to replace the smoke demo with real SRS domain slices (e.g., `internal/kanji/`, `internal/study/`):

1. Delete the smoke backend package: `rm -rf internal/smoke/`
2. Remove the smoke migration and queries:
   - `rm internal/db/migrations/00001_init_smoke_notes.sql`
   - `rm internal/db/queries/smoke_notes.sql`
3. Remove `smokeHandler` wiring from `cmd/momiji/main.go` and `cmd/openapi/main.go`.
4. Delete `web/src/features/smoke/`, `packages/core/src/i18n/locales/{en,de}/smoke.json`, and smoke helpers from `packages/core/src/api/client.ts` & `App.tsx`.
5. Create your domain migration via `make migrate-create NAME=init_srs`, regenerate code with `make generate`, and verify with `make test`.

## Documentation

- [Agent Rules (`AGENTS.md`)](AGENTS.md)
- [Backend Architecture](docs/architecture/BACKEND.md)
- [Frontend Architecture](docs/architecture/FRONTEND.md)
- [Visual Design Specification](docs/design/DESIGN.md)
