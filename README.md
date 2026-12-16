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

# 3. Format, lint, typecheck, and run Go + Vitest suites
make check

# 4. Build static production binary (CGO_ENABLED=0 -> ./bin/momiji)
make build
./bin/momiji --version

# 5. (Optional) Enable zero-dependency Git hooks (.githooks)
make hooks

# 6. (Optional) Build multi-stage distroless container image (Docker or Podman)
make image
make image IMAGE_PLATFORM=linux/arm64          # cross-build single architecture (or arm64, linux/arm/v7)
make image-multiarch                           # multi-arch index (default: linux/amd64,linux/arm64)
make image-multiarch IMAGE_PLATFORMS=linux/amd64,linux/arm64 IMAGE_NAME=ghcr.io/org/momiji IMAGE_PUSH=true
```

Run `make help` to list all available targets (including `fmt`, `lint`, `test`, `release-check`, `hooks`, `image`, and `image-multiarch`; override `CONTAINER_ENGINE=podman` if needed). For a ready-to-run deployment and lexicon-sync guide, see [examples/docker-compose](examples/docker-compose/README.md).

## Versioning & Release Workflow

- **Single source of truth**: Root `VERSION` holds bare SemVer (e.g., `0.1.0`); releases are marked with annotated Git tags (`git tag -a v0.1.0 -m "v0.1.0"`). Workspace `package.json` files stay pinned at `"0.0.0"` so Docker `npm ci` caches are never busted by version bumps.
- **Build injection**: `Makefile` and `Containerfile` inject `MOMIJI_VERSION`, `MOMIJI_COMMIT`, `MOMIJI_BUILD_DATE`, and `MOMIJI_DIRTY` into Go (`internal/buildinfo` via `-ldflags`) and Vite (`__MOMIJI_*__` via `define`), falling back cleanly to `VERSION` / `runtime/debug.ReadBuildInfo()` when `.git/` is absent.
- **Container runtime**: `Containerfile` (paired with `.dockerignore` for both Docker and Podman) runs as non-root `65532:65532` (`gcr.io/distroless/static-debian12:nonroot`) with `MOMIJI_ADDR=:8080` and `MOMIJI_DB_PATH=/data/momiji.db` (`VOLUME ["/data"]`, `0700` owned by `65532:65532`). Use a named volume (`-v momiji-data:/data`) or `chown 65532:65532` on a host bind mount.

## Directory Map

| Path | Purpose |
| :--- | :--- |
| `VERSION` | Canonical bare SemVer release version (`0.1.0`) shared by Go, Vite, and OCI images |
| `Containerfile` / `.dockerignore` | Multi-stage (`docker.io/library/node:24-alpine` → `docker.io/library/golang:1.27-alpine` → `distroless/static:nonroot`) OCI build (Docker/Podman) |
| `examples/docker-compose/` | Ready-to-run Docker Compose deployment example, Raspberry Pi 5 (`linux/arm64`) deploy notes, and lexicon sync guide |
| `.githooks/` | Zero-dependency Git `pre-commit` (staged lint/format) and `pre-push` (`make check`) hooks enabled via `make hooks` |
| `.editorconfig` / `biome.json` | Repo-wide editor hygiene and Biome v2 TS/React/CSS/JSON formatting, linting, and import-boundary guardrails |
| `golangci-lint.mod` / `.golangci.yml` | Isolated Go `golangci-lint` v2 toolchain (`gofumpt`, `goimports`, curated linters, `depguard` layer checks) |
| `api/openapi.yaml` | Committed OpenAPI 3.1 contract exported from Go Huma route & DTO definitions |
| `cmd/momiji/main.go` | Application entrypoint, `--version` flag, dependency wiring, hardened `http.Server` lifecycle |
| `cmd/openapi/main.go` | Deterministic OpenAPI YAML exporter (no database required) |
| `pkg/apierr/` | App-agnostic, stdlib-only unified JSON `APIError` envelope (plus `humaerr/` Huma v2 adapter) |
| `pkg/jobs/` | App-agnostic, stdlib-only job runner (`JobRunner`, `Store`, single-flight locking, `job_id` context logging) |
| `pkg/publicid/` | CSPRNG NanoID generator and validator for opaque URL-safe public identifiers |
| `internal/buildinfo/` | Compile-time (`-ldflags`) and `runtime/debug.ReadBuildInfo()` metadata (`Version`, `Commit`, `BuildDate`, `Dirty`, `GoVersion`) |
| `internal/config/` | Environment & flag configuration loading |
| `internal/db/` | Hardened split SQLite WAL pools, `goose.NewProvider` migrations, `sqlcgen` |
| `internal/jobs/` | SQLite `pkg/jobs.Store` adapter and `/api/v1/jobs` HTTP transport |
| `internal/radicals/` | Kangxi radical & positional-variant domain slice and `/api/v1/radicals` API |
| `internal/kanji/` | Kanji domain slice and `/api/v1/kanji` API |
| `internal/lexiconsync/` | EDRDG KANJIDIC2/KRADFILE & opt-in JMdict/German overlay fetcher, parsers, built-in radical catalog, sync orchestrator, and `/api/v1/lexicon` API |
| `internal/server/` | Security/CSP/CSRF/observability middleware, Huma v2 setup, `/healthz`, SPA/PWA static serving |
| `internal/smoke/` | End-to-end 3-layer vertical slice template (`model`, `service`, `dto`, `handler`) |
| `packages/tsconfig/` | Shared layered TypeScript presets (`@momiji/tsconfig`: `base.json` → `core.json` / `react.json`) |
| `packages/core/` | DOM-free `@momiji/core` (`openapi-fetch` client, `i18next` `en`/`de` catalogs + parity tests, `version`, `KeyValueStorage`) |
| `web/` | React 19 + Vite + `vite-plugin-pwa` frontend, Tatsutagawa CSS (`src/styles/`), standalone SVGs (`src/icons/*.svg`) |
| `web/embed.go` | Embeds `web/dist/` (`//go:embed all:dist`) into the Go binary |
| `docs/architecture/` | Locked-in [Backend](docs/architecture/BACKEND.md) and [Frontend](docs/architecture/FRONTEND.md) guides, plus evolving alpha [Learning Model](docs/architecture/LEARNING_MODEL.md) |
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
5. Create your domain migration via `make migrate-create NAME=init_srs`, regenerate code with `make generate`, and verify with `make check`.

## Lexicon Sync & Optional German Kanji Meanings

`momiji sync` imports KANJIDIC2 (`en` meanings, readings, grades/JLPT), KRADFILE decompositions, and the built-in bilingual (`ja`/`en`/`de`) Kangxi radical catalog. German (`de`) kanji meanings are **opt-in** and can be supplied from two complementary sources:

1. **EDRDG `JMdict.gz` (human-curated standalone words)**: Set `MOMIJI_SYNC_JMDICT_URL=https://www.edrdg.org/pub/Nihongo/JMdict.gz` (or `--jmdict-url` / server `--sync-jmdict-url`), or place `JMdict.gz` / `JMdict` in `--source-dir` (`MOMIJI_SYNC_SOURCE_DIR`). Momiji extracts single-kanji entries whose readings match KANJIDIC2 `on`/`kun` readings.
2. **Curated German Overlay (`kanji_glosses_de.json` / `.json.gz`)**: Set `MOMIJI_SYNC_KANJI_DE_URL` (or `--kanji-de-url` / server `--sync-kanji-de-url`), or place `kanji_glosses_de.json(.gz)` in `--source-dir`. Overlay entries take precedence over `JMdict.gz` and fill bound-morpheme kanji; unverified entries (`"verified": false`) are skipped by default unless `MOMIJI_SYNC_ALLOW_UNVERIFIED_GLOSSES=true` (`--allow-unverified-glosses`) is set.

```json
{
  "schemaVersion": 1,
  "source": {
    "name": "Course German Kanji Glossary",
    "holder": "Example University",
    "license": "CC BY-SA 4.0",
    "licenseUrl": "https://creativecommons.org/licenses/by-sa/4.0/",
    "sourceUrl": "https://example.edu/kanji-de",
    "notice": "Attribution text surfaced in /api/v1/lexicon/attributions."
  },
  "entries": [
    {
      "character": "学",
      "meanings": ["lernen", "Wissenschaft", "Schule"],
      "origin": "human",
      "verified": true
    }
  ]
}
```

(`origin` must be `"human"`, `"external"`, or `"ai_assisted"`.)

## Documentation

- [Agent Rules (`AGENTS.md`)](AGENTS.md)
- [Backend Architecture](docs/architecture/BACKEND.md)
- [Frontend Architecture](docs/architecture/FRONTEND.md)
- [Learning Model (Alpha)](docs/architecture/LEARNING_MODEL.md)
- [Visual Design Specification](docs/design/DESIGN.md)
- [Third-Party Notices & Lexicon Attribution](THIRD_PARTY_NOTICES.md)
