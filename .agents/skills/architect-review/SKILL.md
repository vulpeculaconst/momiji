---
name: architect-review
description: Runbook for executing right-sized, read-only architecture reviews—focused diff-scoped checks (1–2 reviewers) after each slice and a full parallel milestone gate across Backend, Frontend, Security, REST/OpenAPI DX, Live UI/UX, and Test Quality before merging.
---

# Architect Review Gate

Run independent, **read-only** reviews right-sized to what changed. Reviewers route directly to the authoritative architecture docs and skills—do not duplicate checklists here.

## Cadence (2-Tier)

- **Per-slice focused review (diff-scoped):** After each vertical slice, spawn only the **1–2** read-only reviewers matching the changed surface (e.g., Security + Test Quality for a security fix; Backend + REST/OpenAPI DX for an API slice; Frontend for a UI slice), scoped strictly to that slice's diff to catch contract, boundary, or security drift early.
- **Milestone / pre-merge full gate:** At major feature milestones or before merging, run all applicable reviewers across the integrated feature (including end-to-end Security, cross-slice Test Quality, and Live UI/UX & Copy in Chromium when UI changed).

## 1. Spawn Independent Read-Only Reviewers

Right-size model/effort per [`docs/architecture/ENGINEERING.md`](../../../docs/architecture/ENGINEERING.md).

| # | Reviewer | Trigger | Model | Authoritative Refs | Unique Milestone Delta |
|---:|---|---|---|---|---|
| 1 | **Backend Architecture & Persistence** | Go, SQL, config, or `cmd/` changed | Deep (`pro`) | `docs/architecture/BACKEND.md`, `.agents/skills/backend/SKILL.md` | Verify `.golangci.yml` `depguard` parity, composition-root-only wiring, no unintended legacy-path drift, and DB-free `cmd/openapi`. |
| 2 | **Frontend & Mobile-Readiness** | `web/` or `packages/*` changed | Standard–Deep | `docs/architecture/FRONTEND.md`, `.agents/skills/frontend/SKILL.md` | Verify `@momiji/core`, `@momiji/react`, and `@momiji/icons` stay DOM-free; run `.agents/skills/impeccable/scripts/impeccable detect --json` on touched UI/styles. |
| 3 | **Security & Privacy** | Always (deepen on auth/HTTP/SQL/container) | Deep (`pro`) | `backend/SKILL.md` (auth, security, transport, config, logging), `frontend/SKILL.md` (CSP) | Container/deploy delta: `Containerfile` non-root ownership (`65532:65532`), `.dockerignore` exclusions, zero `isDev`/`MOMIJI_ENV`, zero-PII logs and secret redaction. |
| 4 | **REST & OpenAPI Contract DX** | Routes, DTOs, `api/openapi.yaml`, or `packages/core/src/api/*` changed | Standard (`inherit`) | `backend/SKILL.md` (REST, errors), `frontend/SKILL.md` (i18n), `api/openapi.yaml`, `schema.d.ts` | Check codegen sync (`schema.d.ts` matches `openapi.yaml`), additive evolution, `APIError` stability, and `en`/`de` error-code parity. |
| 5 | **Live UI/UX & Copy** | User-visible UI or copy changed | Standard (browser/vision) | `docs/design/DESIGN.md`, `.agents/skills/impeccable/reference/critique-rubric.md` | Run built binary against a temp DB in headless Chromium across Light/Dark & Desktop/`375px`: zero `securitypolicyviolation` during interactive flows, responsive layout & focus sanity, plain-language localized copy. |
| 6 | **Test Quality & Edge-Case Audit** | Any slice adding non-trivial logic/tests, major milestone, or new migration | Standard (`inherit`) | `docs/architecture/ENGINEERING.md`, `backend/SKILL.md` (testing), `frontend/SKILL.md` (testing) | Catch mocked-away assertions, async races, misleading test titles, stderr noise, and for new backfill migrations verify populated `N-1 → N` upgrade + `PRAGMA foreign_key_check`. |

**Required reviewer prompt contract:** strictly read-only, zero speculative style nits outside referenced rules, and report every finding as:
`[P0|P1|P2] file:line — Rule (<ref>) — Concrete failure mode / impact — Fix or verification check`

## 2. Consolidate & Triage Findings

- **P0 (Blocker — must fix before merge/next slice):** security, CSP/CSRF, AuthN/AuthZ, tenant-isolation, data-loss, or race defect; broken package/workspace boundary; `openapi.yaml` ↔ `schema.d.ts` drift; `make check` failure; unsafe migration.
- **P1 (Should fix before closing milestone):** contract/DX inconsistency, missing edge/failure/adversarial/regression/a11y test, brittle test masking real risk, missing `en`/`de` copy, material UX/responsive defect.
- **P2 (Follow-up / defer):** non-blocking polish, future-slice note, or legacy cleanup outside slice scope (record briefly without ballooning scope).

## 3. Resolve & Targeted Re-Verify

1. Fix all **P0**s and agreed **P1**s in small, focused commits (linear history).
2. Re-run **only** the specific reviewer(s) whose P0/P1 findings changed (re-run Live UI/UX only if UI, styles, or CSP changed).
3. Close out per slice with `make check` (plus `make generate` if codegen inputs changed), and at milestones with:
   ```bash
   make generate   # if SQL, routes, DTOs, or config schema changed
   make check      # lint + race Go tests + typecheck + Vitest
   make build      # CGO_ENABLED=0 static binary + assets sanity
   ```
   Run `make release-check` before tagging a release.
