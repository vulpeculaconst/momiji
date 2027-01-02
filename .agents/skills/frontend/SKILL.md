---
name: frontend
description: How to build Momiji frontend code the Momiji way — React 19 + Vite PWA in web/, shared hooks in packages/react, asset registry in packages/icons, pure TS logic in packages/core. Use when creating or editing components, primitives, hooks, styles, file layout/naming, frontend tests, or anything under web/, packages/core/, packages/react/, or packages/icons/.
---

# Momiji Frontend Guide

How-to guide for Momiji's frontend. For locked architecture decisions and *why* they exist, read [`docs/architecture/FRONTEND.md`](../../../docs/architecture/FRONTEND.md).

## Skill Gate

Run the matching skill/rule before writing code:

| Trigger | Required action |
|---|---|
| Any HTML, CSS, or browser-API code | Read [`modern-web-guidance`](../modern-web-guidance/SKILL.md) first. |
| Any UI change (including small components using existing patterns) | Apply [`impeccable`](../impeccable/SKILL.md) critique/audit/polish checks. |
| New screen/route, pattern not yet in `DESIGN.md`, or token/visual-language change | Run [`design-loop`](../design-loop/SKILL.md) (2–3 mock variants, user lock-in) first. |
| Gap or contradiction found in [`DESIGN.md`](../../../docs/design/DESIGN.md) | Stop and raise an explicit **Design gap** note to the user—never silently invent a token or pattern. |

## References (in Typical Build Order)

| Step | Reference | Read when… |
|---:|---|---|
| 1 | [`platform-first.md`](references/platform-first.md) | Deciding between HTML/CSS, native APIs, `react-aria-components`, or React state. |
| 2 | [`component-design.md`](references/component-design.md) | Planning components from a mock, splitting a growing component, or applying SOLID / React 19 patterns. |
| 3 | [`shared-logic.md`](references/shared-logic.md) | Moving logic into `packages/core` / `@momiji/react`, handling `@momiji/icons`, or writing TanStack Query hooks. |
| 4 | [`file-structure.md`](references/file-structure.md) | Choosing where a file belongs, splitting files, managing `index.ts` barrels, or placing tests. |
| 4 | [`naming.md`](references/naming.md) | Naming folders, components, hooks, CSS classes, i18n keys, props, or functions. |
| 5 | [`primitives-api.md`](references/primitives-api.md) | Building or updating reusable `web/src/ui/` primitives, `as` polymorphism, or compound subcomponents. |
| 6 | [`styling-csp.md`](references/styling-csp.md) | Writing CSS, tokens, animations, icons, fonts, or Workbox rules under strict CSP. |
| 7 | [`accessibility-i18n.md`](references/accessibility-i18n.md) | Handling focus, keyboard/IME, live regions, `en`/`de` catalogs, `<Trans>`, plain-language copy, German expansion, `Intl.NumberFormat` / decimal inputs, or API error messages. |
| 8 | [`testing.md`](references/testing.md) | Writing unit, component, MSW integration, `vitest-axe` a11y, or security tests. |
| 9 | [`gotchas.md`](references/gotchas.md) | Avoiding runtime/browser footguns (TanStack Query resets, modals/popovers, inline 422s, IME `Enter`, `dnd-kit`, zero-shift clear controls) and easy-to-miss UI conventions (reading dots, `.check-row`). |

## Verification

- Run `make check` and `make build` before finishing (or `npm --workspace @momiji/<pkg> run test` per package); see [`docs/architecture/ENGINEERING.md`](../../../docs/architecture/ENGINEERING.md) for shared standards.
