---
name: frontend
description: How to build Momiji frontend code the Momiji way — React 19 + Vite PWA in web/, shared hooks in packages/react, asset registry in packages/icons, pure TS logic in packages/core. Use when creating or editing components, primitives, hooks, styles, file layout/naming, frontend tests, or anything under web/, packages/core/, packages/react/, or packages/icons/.
---

# Momiji Frontend Guide

How-to guide for Momiji's frontend. For locked architecture decisions and *why* they exist, read [`docs/architecture/FRONTEND.md`](../../../docs/architecture/FRONTEND.md).

## Principles

- **Web platform first, minimal JS:** solve layout and state with HTML/CSS and native APIs before reaching for React state or libraries.
- **Logic out of components:** keep pure logic in `packages/core` and DOM-free React hooks/query glue in `@momiji/react` so web and future Expo clients reuse them.
- **Small, cohesive pieces:** one concept per file, one responsibility per component; split primitives out early and avoid grab-bag files.
- **DX-first APIs:** predictable prop names, typed element polymorphism where appropriate, rest-prop pass-through, and sensible defaults.
- **Accessible, localized, CSP-safe by default:** semantic HTML, en/de parity, zero inline `style=` or scripts, and edge-case-first tests.

## Skill Gate

Run the matching skill/rule before writing code:

| Trigger | Required action |
|---|---|
| Any HTML, CSS, or browser-API code | Read [`modern-web-guidance`](../modern-web-guidance/SKILL.md) first. |
| Any UI change (including small components using existing patterns) | Apply [`impeccable`](../impeccable/SKILL.md) critique/audit/polish checks. |
| New screen/route, pattern not yet in `DESIGN.md`, or token/visual-language change | Run [`design-loop`](../design-loop/SKILL.md) (2–3 mock variants, user lock-in) first. |
| Gap or contradiction found in [`DESIGN.md`](../../../docs/design/DESIGN.md) | Stop and raise an explicit **Design gap** note to the user—never silently invent a token or pattern. |

## Workflow for a New UI Piece

1. **Gate** — check the table above.
2. **Decompose** — inventory the mock/screen and classify pieces (`references/component-design.md`).
3. **Place logic** — separate pure logic and DOM-free hooks (`references/shared-logic.md`).
4. **Locate & name** — follow the decision tree and naming rules (`references/file-structure.md`, `references/naming.md`).
5. **Design primitive API** — apply the polymorphism tier and DX checklist (`references/primitives-api.md`).
6. **Style** — layered CSS, tokens, strict CSP, icons (`references/styling-csp.md`).
7. **A11y & i18n** — semantics, focus, IME safety, en/de catalogs (`references/accessibility-i18n.md`).
8. **Test** — edge/failure paths, regression tests, a11y, security (`references/testing.md`).
9. **Check gotchas & verify** — review `references/gotchas.md`, then run `make check`.

## References

| Reference | Read when… |
|---|---|
| [`platform-first.md`](references/platform-first.md) | Deciding between HTML/CSS, native APIs, `react-aria-components`, or React state. |
| [`file-structure.md`](references/file-structure.md) | Choosing where a file belongs, splitting files, managing `index.ts` barrels, or placing tests. |
| [`naming.md`](references/naming.md) | Naming folders, components, hooks, CSS classes, i18n keys, props, or functions. |
| [`shared-logic.md`](references/shared-logic.md) | Moving logic into `packages/core` / `@momiji/react`, handling `@momiji/icons`, or writing TanStack Query hooks. |
| [`component-design.md`](references/component-design.md) | Planning components from a mock, splitting a growing component, or applying SOLID / React 19 patterns. |
| [`primitives-api.md`](references/primitives-api.md) | Building or updating reusable `web/src/ui/` primitives, `as` polymorphism, or compound subcomponents. |
| [`styling-csp.md`](references/styling-csp.md) | Writing CSS, tokens, animations, icons, fonts, or Workbox rules under strict CSP. |
| [`accessibility-i18n.md`](references/accessibility-i18n.md) | Handling focus, keyboard/IME, live regions, `en`/`de` catalogs, `<Trans>`, or API error messages. |
| [`testing.md`](references/testing.md) | Writing unit, component, MSW integration, `vitest-axe` a11y, or security tests. |
| [`gotchas.md`](references/gotchas.md) | Working with TanStack Query resets, modals/popovers, inline 422s, IME `Enter`, `dnd-kit`, or Workbox. |

## Architecture & Verification

- Architecture decisions & workspace boundaries: [`docs/architecture/FRONTEND.md`](../../../docs/architecture/FRONTEND.md).
- Run `make check` and `make build` before finishing.
- Root `npm run test` runs all 4 workspaces in one Vitest 5 `test.projects` pass (`vmThreads` + `fsModuleCache: true` on `web`/`react`, `threads` + `isolate: false` on `core`/`icons`); per-workspace `npm --workspace @momiji/<pkg> run test` also works independently.
