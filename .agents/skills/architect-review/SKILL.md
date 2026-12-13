---
name: architect-review
description: Runbook for executing a 3-architect read-only audit (Backend, Frontend, Security) after major feature milestones and consolidating findings before merging or building the next slice. Use after completing a major feature slice, refactor, or auth/security milestone.
---

# Momiji 3-Architect Review Gate

Run this review after major feature milestones (e.g., new vertical slices, schema/auth changes, or frontend feature refactors) before merging or starting the next slice.

## 1. Spawn 3 Independent Read-Only `pro` Subagents

Launch three parallel **read-only** subagents (instruct each **not** to modify files and to cite exact `file:line` references and concrete verification checks) against Momiji's locked-in docs (`AGENTS.md`, `docs/architecture/BACKEND.md`, `docs/architecture/FRONTEND.md`, `docs/design/DESIGN.md`):

1. **Senior Backend & API DX/UX Architect** (`pro`, read-only):
   - Audit package & 3-layer boundaries (`VERSION`, `golangci-lint.mod`/`.golangci.yml`, `cmd/momiji`, `cmd/openapi`, `pkg/apierr`, `internal/buildinfo`, `internal/config`, `internal/server`, `internal/db`, `internal/<feature>` — verify `sqlcgen` rows stay out of HTTP DTOs, `model.go`/`service.go` have zero `net/http`/`huma`/JSON imports, no cross-slice imports, `pkg/*` free of `internal/*`).
   - **API DX/UX Audit**: Check URL resource naming (plural kebab-case, `camelCase` path params), HTTP method semantics, exact status codes (`200`, `201` + `Location`, `204`, `400`, `401`, `403`, `404`, `409`, `413`, `415`, `422` `issues[]`, `429`, `500`), non-null collection envelopes (`{ items, total }`), ISO-8601 UTC timestamps, and `api/openapi.yaml` ↔ `packages/core/src/api/schema.d.ts` sync.
   - Check SQLite hardening (`STRICT` tables, Unix epoch `INTEGER` timestamps, `:execrows` on mutations, split writer/reader pools, `WriteTx` atomicity, `goose.NewProvider`, no `file:` URI bypasses).

2. **Senior Frontend & Mobile-Readiness Architect** (`pro`, read-only):
   - Audit `@momiji/core` portability (`packages/core` extending `@momiji/tsconfig/core.json` free of DOM/React DOM imports, presentation-independent `theme`/`toast`/`version`/error-lookup logic, `openapi-fetch` client usage, `i18next` key/plural/placeholder parity, `KeyValueStorage` boundaries, `biome.json` & `.editorconfig` hygiene) and verify `web/src/ui/*` never imports `features/*` or `lib/api.ts`.
   - Audit React 19 + PWA architecture (TanStack Query error handling, Workbox `navigateFallbackDenylist` excluding `/api/` and `/healthz`, runtime font caching without precaching 200+ CJK font chunks, zero-FOUC `theme-init.js`, Popover toast focus/escape/live-region compliance).
   - Check UI primitives, accessibility & CSS (`@layer` order in `app.css`, colocated `@layer components` CSS in `web/src/ui/` and `web/src/features/`, `web/src/styles/tokens.css` `light-dark()` tokens, logical properties, native HTML first + selective `react-aria-components`, standalone `web/src/icons/*.svg` via `Icon`, IME-safe keyboard guards, anti-slop guardrails).
   - Check React lifecycle & polish regressions: audit `useEffect` for unstable `?? []` + `mutation.reset()` render loops, verify `<dialog>` Top-Layer popovers escape overflow cleanly while guarding backdrop clicks when a descendant `[popover]:popover-open` is active, confirm colocated `*.test.tsx` coverage on all UI primitives/features, and run `.agent/skills/impeccable/scripts/impeccable detect --json web/src/features web/src/ui web/src/styles`.

3. **Senior Security Architect** (`pro`, read-only):
   - Audit HTTP, CSP & SPA/API isolation (`http.Server` timeouts/limits, `MaxBodyBytes`, loopback bind default, `CrossOriginProtection` + `MOMIJI_TRUSTED_ORIGINS` + JSON `403`, zero `IsDev`/`devCSP` mode-switching, static strict CSP with `script-src 'self'`, `worker-src 'self'`, `manifest-src 'self'`, zero `'unsafe-inline'`/`'unsafe-eval'`/CDNs including Huma `DocsPath = ""`, unknown `/api/*` returning JSON `404`, `.map`/dotfile blocking).
   - Audit SQLite, container & filesystem security (`0o700` dir / `0o600` file perms, `trusted_schema(0)`, `cell_size_check(1)`, `secure_delete(1)`, reader `query_only(1)`, `Containerfile` non-root `65532:65532` `/data` ownership, and `.dockerignore` exclusions).
   - If auth/multi-user routes exist, verify every item in the **Multi-User Cohort Auth & Security Checklist** (`docs/architecture/BACKEND.md`: `__Host-` hashed cookies + Bearer tokens, `AND user_id = ?` + `:execrows`, JSON `401`, `POST /api/v1/auth/logout`, rate limiting, FERPA/GDPR log hygiene).

## 2. Consolidate & Triage Findings

Collect all three reports and classify findings into:
- **Blockers (Must Fix Now)**: Security flaws, CSP/CSRF/tenant-isolation gaps, data-loss/race risks, broken 3-layer boundaries, or OpenAPI contract drift.
- **Should Fix Before Next Slice**: API DX/UX inconsistencies, missing tests, or accessibility/offline-PWA gaps.
- **Deferred / Follow-up Notes**: Minor polish or future-slice considerations.

## 3. Resolve & Re-Verify

Fix all blockers (and agreed follow-ups), then re-run full verification before closing the milestone:

```bash
make generate
make build
make check
```
Run `make release-check` as well before cutting a release tag.
