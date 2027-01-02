# Engineering Practices

Shared, language-agnostic standards across Momiji's backend and frontend. Stack-specific rules live in the [`backend`](../../.agents/skills/backend/SKILL.md) and [`frontend`](../../.agents/skills/frontend/SKILL.md) skills.

## 1. Testing Philosophy

- **Priority order:** edge, failure, and adversarial ("evil") tests first across **unit and integration layers** (boundary values, malformed/oversized/unicode input, forged/cross-tenant state, races/replays) → regression test per fixed bug → lean happy path.
- **Assert observable contracts, never brittle internals:** do not assert specific log wording/presence in business tests, rely on snapshot-primary checks, or mock away the boundary under test (allow negative redaction/plumbing tests for security).
- **Clean output:** treat unexpected stderr warnings and console errors during test runs as defects.

## 2. Cohesion, Slices & Incremental Convergence

- **One concept per file:** ban grab-bag filenames (`utils`, `helpers`, `common`, `shared`, `types`, `constants`, `misc`, `models`). Split around ~200–300 lines or >3 distinct concerns; start local and extract on the **2nd** consumer.
- **Incremental convergence:** new features follow target architecture strictly; edits to legacy code apply portable invariants without unrequested repo-wide rewrites; structural moves land in separate, behavior-preserving slices.
- **Validate API & DX before coding:** sketch contracts, boundaries, and failure shapes before writing implementation code. Keep changes minimal, cohesive, and linear in git history.

## 3. Rules & *Why*, Not Live State

Docs and skills capture durable rules, invariants, and rationale—never live inventories of versions, file counts, routes, env flags, or dependency lists. Inspect the authoritative source directly:

| Fact | Source of Truth |
| :--- | :--- |
| Go version, runtime deps, CLI/lint tools | `go.mod`, `tools.mod`, `golangci-lint.mod` |
| Go lint & import boundary rules | `.golangci.yml` |
| JS/TS deps, workspace lint, test config | Workspace `package.json`, `biome.json`, `vitest.config.*` |
| HTTP wire contract & generated TS types | `api/openapi.yaml`, `packages/core/src/api/schema.d.ts` |
| Runtime config keys, types & defaults | `internal/config`, `schemas/config.schema.json` (when generated) |
| Build, codegen & check commands | `Makefile` |
| Visual tokens & UI system | `docs/design/DESIGN.md` |

## 4. Subagent, Model & Effort Right-Sizing

Keep main context compact by delegating bounded exploration, batch edits, and independent read-only reviews. Match scope, model tier, and effort to task risk (skip nested spawns inside `/swarm`):

| Tier | Model Profile | Use For |
| :--- | :--- | :--- |
| Light / Fast | Fast (`flash`) | Mechanical surveys, link/grep audits, narrow read-only lookups. |
| Standard | Balanced (`inherit`) | Well-scoped authoring, batch edits, contract/test/UI audits. |
| High / Deep | Deep (`pro`) | Architecture design, security audits, subtle bug hunts, complex reviews. |
