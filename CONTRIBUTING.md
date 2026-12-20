# Contributing to Momiji

Thanks for your interest in contributing! Here is how the workspace is structured, how checks run, and how releases are automated.

## Prerequisites

- **Go**: `1.27+` (CLI tools like `sqlc`, `goose`, `air`, and `golangci-lint` are managed via `tools.mod` and `golangci-lint.mod`)
- **Node.js & npm**: `24+` (npm workspaces for `packages/core` and `web`)
- **GNU Make**
- *(Optional)* Docker (with `buildx`) or Podman for building container images locally

## Local Workflow

```bash
npm install     # Install workspace dependencies
make hooks      # Enable .githooks (pre-commit staged lint + pre-push make check)
make dev        # Run Go API (:8080, air) + Vite SPA (:5173)
make generate   # Regenerate sqlcgen, api/openapi.yaml, and TypeScript API types
make check      # Run go vet, golangci-lint, go test -race, Biome, tsc, and Vitest
make build      # Build production frontend + static CGO_ENABLED=0 binary -> ./bin/momiji
```

Run `make help` for all targets (including `fmt`, `image`, `image-multiarch`, and `migrate-create`).

## Key Invariants

- **Never hand-edit generated files**: `internal/db/sqlcgen/`, `api/openapi.yaml`, and `packages/core/src/api/schema.d.ts` are code-first outputs. Run `make generate` after SQL, route, or DTO changes.
- **Zero external CDNs & strict static CSP**: Bundle all fonts, icons, styles, and scripts locally; no inline scripts, `'unsafe-inline'`, or `'unsafe-eval'`.
- **Architecture & design guides**:
  - [Backend Architecture](docs/architecture/BACKEND.md)
  - [Frontend Architecture](docs/architecture/FRONTEND.md)
  - [Visual Design Specification](docs/design/DESIGN.md)
  - [Agent / Repo Rules](AGENTS.md)

## Commits & Git History

- Keep Git history **linear** (rebase / fast-forward or squash merges, no merge commits).
- Use **Conventional Commits** (`feat:`, `fix:`, `perf:`, `refactor:`, `docs:`, `build:`, `ci:`, `chore:`) so automated changelog and version bumps stay accurate.

## Versioning, CI/CD & Releases

- **Continuous Integration (`CI`)**:
  - Path-filtered `changes` gating runs only the checks affected by a PR or push (docs-only and `VERSION`-only Release PR changes skip Go, Web, codegen, and container jobs) while reporting a single stable **`CI Gate`** required status check.
  - Code PRs and pushes to `main` run consolidated Go (`lint-go`, race tests, and `linux/arm64` static cross-compile check), Web (Biome, `tsc`, Vitest, and Vite build), and codegen sync verification.
  - A hardened `linux/amd64` container smoke test + single-pass Trivy scan (JSON converted to table, SARIF, and CRITICAL gate) runs on PRs only when `Containerfile` or `.dockerignore` changes.
- **Automated Releases (`release-please`)**:
  - Root [`VERSION`](VERSION) is the single source of truth for bare SemVer.
  - The **Release** workflow triggers after **CI** succeeds on `main` (never in parallel with it) and verifies the commit is still the tip of `main`.
  - `release-please` reads Conventional Commits on `main`, maintains an open **Release PR** updating `VERSION`, `.release-please-manifest.json`, and `CHANGELOG.md`, and creates a **draft** GitHub Release (`"draft": true`) when merged—keeping the release mutable for GitHub **Immutable Releases**.
  - On each release, the workflow builds the multi-arch image (`linux/amd64` and `linux/arm64`) **once** by digest with SBOM and BuildKit provenance (`push-by-digest=true`, deterministic commit timestamp), verifies that exact digest natively on `ubuntu-24.04` and `ubuntu-24.04-arm` plus single-pass Trivy, extracts the static Linux `amd64`/`arm64` binaries into `.tar.gz` archives + `SHA256SUMS.txt` with provenance attestations on the draft release, promotes GHCR tags (`:X.Y.Z`, `:sha-<short>`, `:main`, plus `:X.Y`, `:X` for `>=1`, and `:latest` only on stable tags) with container provenance attestation via `imagetools create`, and atomically publishes (`draft=false`) to create the tag and lock the release.
- **Dependabot & Security Updates**:
  - Routine non-major dependency updates use `build(deps):` / `ci(deps):` and auto-merge once CI passes without triggering a release.
  - Non-major Dependabot PRs tied to a GitHub Security Advisory are squashed as `fix(deps):`, which prompts `release-please` to open or update a Release PR.
- **Manual tag publishing & graduating to stable**:
  - To publish an existing tag manually (for example, `v0.1.0-alpha.0`), push the tag and trigger the **Release** workflow via `workflow_dispatch` with that tag name.
  - To graduate from `-alpha` prereleases to stable `0.1.0` releases, remove `"versioning"`, `"prerelease"`, and `"prerelease-type"` (or set `"prerelease": false`) in [`release-please-config.json`](release-please-config.json).
