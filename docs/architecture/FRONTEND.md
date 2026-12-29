# Frontend Architecture

This document records the locked-in architecture decisions for Momiji's frontend (`github.com/vulpeculaconst/momiji`) and the reasoning behind them. It pairs a DOM-free TypeScript core (`packages/core`) with a **React 19 + Vite + PWA** web application (`web/`) built on the **Tatsutagawa Folio** design system ([`docs/design/DESIGN.md`](../design/DESIGN.md)).

For day-to-day how-to guidance (file layout, naming, component decomposition, primitives API, styling, testing, and gotchas), see the [`frontend` skill](../../.agents/skills/frontend/SKILL.md).

## 1. Workspaces & Expo Reuse Model

Momiji separates logic, shared React glue, assets, and platform rendering across three reuse layers so a future Expo mobile app can share everything except DOM UI:

| Workspace | Package | Status | `tsconfig` `lib` | Owns |
| :--- | :--- | :--- | :--- | :--- |
| `packages/tsconfig` | `@momiji/tsconfig` | Active | — | Layered TypeScript presets (`base.json` → `core.json` / `react.json` / `react-native-safe.json`). |
| `packages/core` | `@momiji/core` | Active | `["ES2023"]` (no DOM, no React) | `openapi-fetch` client + generated `schema.d.ts`, `ApiError` & error-lookup helpers, `i18next` `en`/`de` catalogs & parity tests, pure domain logic (`richtext/`, `theme/`, `toast/`, `version/`), `KeyValueStorage` interface, query-key factories, future `ts-fsrs` / `wanakana` / sync queue. |
| `packages/react` | `@momiji/react` | Active | `["ES2023"]` + JSX (no DOM) | Shared React hooks, context providers, `queryOptions` + TanStack Query hooks, and `i18next` hook glue—zero `react-dom`, router, or CSS imports. |
| `packages/icons` | `@momiji/icons` | Active | `["ES2023"]` (no React) | Asset-only raw `.svg` sources and a typed `IconName` / `CUSTOM_GLYPH_REGISTRY` registry. Each platform renders them with its own adapter (`vite-plugin-svgr` on web; `react-native-svg` on Expo). |
| `web` | `@momiji/web` | Active | `["ES2023", "DOM", "DOM.Iterable"]` | React 19, React Router (library mode), TanStack Query, `react-i18next`, `vite-plugin-pwa`, global cascade CSS (`src/styles/`), thin UI primitives (`src/ui/`), and feature slices (`src/features/`). |

**Why three layers instead of universal JSX?** React Native has no DOM elements or CSS, so element polymorphism (`as`) cannot share UI implementations across web and Expo. Web and Expo instead share pure logic (`@momiji/core`), DOM-free hooks (`@momiji/react`), icon assets/names (`@momiji/icons`), and component prop contracts, while keeping platform renderers thin and native.

**Key boundaries & tooling:**
- Biome (`biome.json`) enforces import boundaries (`packages/core/**` free of React/CSS; `packages/icons/**` free of React/router/i18n/CSS; `packages/react/**` free of `react-dom`/router/CSS; `web/src/ui/**` free of `features/*` and `lib/api.ts`), formatting, React hooks, and a11y checks on `make check` and pre-commit/pre-push hooks (`make hooks`).
- Never hand-edit `packages/core/src/api/schema.d.ts`—regenerate from Go's OpenAPI spec via `make generate`.
- Workspace `package.json` versions stay pinned to `"0.0.0"` to preserve OCI `npm ci` caching. `web/vite.config.ts` injects `__MOMIJI_*__` build constants (`MOMIJI_VERSION` → `VERSION` → `"dev"`, `MOMIJI_COMMIT`, `MOMIJI_BUILD_DATE`).
- File layout, promotion rules, naming conventions, and `index.ts` boundary rules are documented in the [`frontend` skill](../../.agents/skills/frontend/SKILL.md).

## 2. State Ownership & Offline PWA Strategy

| Layer | Mechanism | Responsibility |
| :--- | :--- | :--- |
| **Server State** | TanStack Query + `@momiji/core` (`openapi-fetch`) | Fetching Kanji/radicals, course decks, due queues, and mutating server records with typed `ApiError` handling. |
| **Offline SRS Queue & Outbox** | `KeyValueStorage` (Web: IndexedDB via `idb`; future Expo: `expo-sqlite`) + `ts-fsrs` | Caching due study cards locally and queuing review grades (`1–4`) offline, then syncing idempotently to `/api/v1/*` once online. |
| **App Shell & Fonts Cache** | `vite-plugin-pwa` (Workbox `generateSW`, `registerType: "prompt"`) | Precaches app shell assets (excluding `/api/*` and `/healthz` from `navigateFallback`) and runtime-caches `.woff2`/`.woff` font subsets on demand (`CacheFirst`) to avoid precaching 200+ CJK chunks on install. `PwaStatus` checks updates on `online` and throttled `visibilitychange` (15 min) with prompt-only reload. |
| **Ephemeral UI State** | Local React state (`useState` / `useReducer` / `ToastProvider`) | Card flip reveal, modal/popover open state, form drafts, theme preference (`localStorage` + `<meta name="color-scheme">`), and transient notifications. |

## 3. Web Platform & Browser Policy

Momiji targets **`Baseline 2024 / Newly available`** with progressive enhancement (`@supports` and popover fallbacks), relying on native HTML/CSS (`<dialog>`, `popover`, `<details>`, `<ruby>`, `<time>`, cascade layers) before JavaScript. Headless `react-aria-components` is adopted selectively only where native HTML falls short (e.g., searchable comboboxes, roving-focus filter strips, IME-safe listboxes)—never opinionated styled UI kits that fight `DESIGN.md`. Editorial lists and Kanji/radical tile grids are preferred over spreadsheet tables (`@tanstack/react-table` is omitted unless a future admin workflow truly requires tabular grids).

## 4. Strict CSP & Self-Hosted Assets

All JS, CSS, SVGs, and the 6 `@fontsource` fonts are bundled locally with zero external CDNs. Strict static CSP (`script-src 'self'`, `style-src 'self'`, `worker-src 'self'`) forbids inline scripts, inline `style=` props, `'unsafe-inline'`, and `'unsafe-eval'`; pre-paint theme initialization loads from external `web/public/theme-init.js` immediately after `<meta name="color-scheme" content="light dark">`.

User-authored rich prose (`RichDoc` v1 AST in `@momiji/core/richtext`, including `termHighlight`, inline `ruby` furigana, and `callout` blocks) renders via the zero-TipTap, zero-`dangerouslySetInnerHTML` `<RichTextRenderer />` AST component (0 KB editor cost on read-only views) and edits via the modular lazy-loaded headless **TipTap v3 (MIT)** `<RichTextEditor />` (`full` / `compact` variants).

## 5. Internationalization Ownership

Static UI copy lives in `packages/core/src/i18n/locales/{en,de}/*.json` so both web and future Expo clients share catalogs offline with instant zero-reload switching. Backend endpoints emit structured `APIError` codes and field issues (`issues[{ field, code, params }]`), localized client-side through `packages/core/src/i18n/errors.ts`. `packages/core/src/i18n/locales.test.ts` enforces 100% key, placeholder, rich-tag, and plural parity across locales on every `make test` / `make check`.

## 6. Vetted Domain Libraries Roadmap (Install Per Slice)

Add these only when implementing their corresponding SRS feature slices:
- **`ts-fsrs`**: FSRS-5/6 scheduling & instant interval preview in `packages/core`.
- **`wanakana`**: Romaji ↔ hiragana/katakana conversion and reading validation in `packages/core`.
- **`perfect-freehand`** + self-hosted **KanjiVG** SVG paths: Calligraphic stylus stroke capture & guided writing practice for Tablet `Write` mode.
- **`idb`**: Lightweight IndexedDB wrapper implementing `packages/core`'s `KeyValueStorage` / offline review queue on Web.

---

**Implementation guide:** [`.agents/skills/frontend/SKILL.md`](../../.agents/skills/frontend/SKILL.md)
