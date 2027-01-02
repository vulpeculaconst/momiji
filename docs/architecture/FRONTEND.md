# Frontend Architecture

This document records the locked-in architecture decisions for Momiji's frontend (`github.com/vulpeculaconst/momiji`) and the reasoning behind them. It pairs a DOM-free TypeScript core (`packages/core`) with a **React 19 + Vite + PWA** web application (`web/`) built on the **Tatsutagawa Folio** design system ([`docs/design/DESIGN.md`](../design/DESIGN.md)).

For day-to-day how-to guidance (file layout, naming, component decomposition, primitives API, styling, testing, and gotchas), see the [`frontend` skill](../../.agents/skills/frontend/SKILL.md).

## 1. Workspaces & Expo Reuse Model

Momiji separates logic, shared React glue, assets, and platform rendering across three reuse layers so a future Expo mobile app can share everything except DOM UI:

| Workspace | Package | Status | `tsconfig` `lib` | Owns |
| :--- | :--- | :--- | :--- | :--- |
| `packages/tsconfig` | `@momiji/tsconfig` | Active | — | Layered TypeScript presets (`base.json` → `core.json` / `react.json` / `react-native-safe.json`). |
| `packages/core` | `@momiji/core` | Active | `["ES2023"]` (no DOM, no React) | `openapi-fetch` client + generated `schema.d.ts`, `ApiError` & error-lookup helpers, `i18next` `en`/`de` catalogs & parity tests, pure domain logic, `KeyValueStorage` interface, and query-key factories. |
| `packages/react` | `@momiji/react` | Active | `["ES2023"]` + JSX (no DOM) | Shared React hooks, context providers, `queryOptions` + TanStack Query hooks, and `i18next` hook glue—zero `react-dom`, router, or CSS imports. |
| `packages/icons` | `@momiji/icons` | Active | `["ES2023"]` (no React) | Asset-only raw `.svg` sources and a typed icon registry. Each platform renders them with its own adapter (`vite-plugin-svgr` on web; `react-native-svg` on Expo). |
| `web` | `@momiji/web` | Active | `["ES2023", "DOM", "DOM.Iterable"]` | React 19, React Router (library mode), TanStack Query, `react-i18next`, `vite-plugin-pwa`, global cascade CSS, thin UI primitives, and feature slices. |

**Why three layers instead of universal JSX?** React Native has no DOM elements or CSS, so element polymorphism (`as`) cannot share UI implementations across web and Expo. Web and Expo instead share pure logic (`@momiji/core`), DOM-free hooks (`@momiji/react`), icon assets/names (`@momiji/icons`), and component prop contracts, while keeping platform renderers thin and native.

**Key boundaries & tooling:**
- Biome (`biome.json`) enforces workspace import boundaries, formatting, React hooks, and a11y checks on `make check` and pre-commit/pre-push hooks (`make hooks`).
- Never hand-edit `packages/core/src/api/schema.d.ts`—regenerate from Go's OpenAPI spec via `make generate`.
- Workspace `package.json` versions stay pinned to `"0.0.0"` to preserve OCI `npm ci` caching.

## 2. State Ownership & Offline PWA Strategy

| Layer | Mechanism | Responsibility |
| :--- | :--- | :--- |
| **Server State** | TanStack Query + `@momiji/core` (`openapi-fetch`) | Fetching Kanji/radicals, decks, due queues, and mutating server records with typed `ApiError` handling. |
| **Offline SRS Queue & Outbox** | `KeyValueStorage` (Web: IndexedDB; future Expo: `expo-sqlite`) + local scheduler | Caching due study cards locally and queuing review grades offline, then syncing idempotently to `/api/v1/*` once online. |
| **App Shell & Fonts Cache** | `vite-plugin-pwa` (Workbox `generateSW`, `registerType: "prompt"`) | Precaches app shell assets (excluding `/api/*` and `/healthz` from `navigateFallback`) and runtime-caches `.woff2`/`.woff` font subsets on demand (`CacheFirst`) with prompt-only service-worker updates. |
| **Ephemeral UI State** | Local React state & contexts | Card flip reveal, modal/popover open state, form drafts, theme preference, and transient notifications. |

## 3. Web Platform & Browser Policy

Momiji targets **`Baseline 2024 / Newly available`** with progressive enhancement, relying on native HTML/CSS (`<dialog>`, `popover`, `<details>`, `<ruby>`, `<time>`, cascade layers) before JavaScript. Headless `react-aria-components` is adopted selectively only where native HTML falls short (e.g., searchable comboboxes, roving-focus filter strips, IME-safe listboxes)—never opinionated styled UI kits that fight `DESIGN.md`. Editorial lists and Kanji/radical tile grids are preferred over spreadsheet tables.

## 4. Strict CSP & Self-Hosted Assets

All JS, CSS, SVGs, and self-hosted `@fontsource` fonts are bundled locally with zero external CDNs. Strict static CSP forbids inline scripts, inline `style=` props, `'unsafe-inline'`, and `'unsafe-eval'`; pre-paint theme initialization loads from an external static script.

User-authored rich prose (`RichDoc` AST in `@momiji/core`) renders via a zero-`dangerouslySetInnerHTML` AST component (0 KB editor cost on read-only views) and edits via a modular lazy-loaded headless rich-text editor.

## 5. Internationalization Ownership

Static UI copy lives in `@momiji/core` (`en`/`de` catalogs) so both web and future Expo clients share catalogs offline with instant zero-reload switching. Backend endpoints emit structured `APIError` codes and field issues localized client-side through `@momiji/core`. Automated tests enforce 100% key, placeholder, rich-tag, and plural parity across locales on every `make test` / `make check`.

## 6. Library Policy & Sources of Truth

Read each workspace's `package.json` for currently installed dependencies and versions. Planned domain libraries (installed only when their feature lands): **`ts-fsrs`** (local SRS scheduling), **`wanakana`** (kana conversion/validation), **`perfect-freehand`** + self-hosted **KanjiVG** paths (stroke capture & guided writing), and **`idb`** (IndexedDB wrapper for `KeyValueStorage`).

---

**Implementation guide:** [`.agents/skills/frontend/SKILL.md`](../../.agents/skills/frontend/SKILL.md)
