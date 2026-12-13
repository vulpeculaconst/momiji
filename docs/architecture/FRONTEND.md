# Frontend Architecture

This document defines the locked-in frontend architecture for Momiji (`github.com/vulpeculaconst/momiji`). It uses a shared, DOM-free TypeScript core (`packages/core`) paired with a **React 19 + Vite + PWA** web application (`web/`), preserving Momiji's locked **Tatsutagawa Folio** visual design system (`web/src/styles/`) and self-hosted assets.

## 1. Monorepo Workspaces & Portability Boundary

Momiji uses npm workspaces with a hard compile-time boundary between shared logic and web UI:

| Workspace | Package | `tsconfig` `lib` | Owns |
| :--- | :--- | :--- | :--- |
| `packages/tsconfig` | `@momiji/tsconfig` | — | Shared layered TypeScript presets (`base.json` → `core.json` / `react.json`) |
| `packages/core` | `@momiji/core` | `["ES2023"]` (**no `DOM`**) | `openapi-fetch` client + generated `schema.d.ts`, `ApiError` & error-lookup helpers, `i18next` `en`/`de` catalogs & parity tests, pure `theme/`, `toast/`, & `version/` (`BuildInfo`) logic, `KeyValueStorage` adapter interface, future `ts-fsrs` / `wanakana` / offline sync queue logic |
| `web` | `@momiji/web` | `["ES2023", "DOM", "DOM.Iterable"]` | React 19, React Router (library mode), TanStack Query, `react-i18next`, `vite-plugin-pwa`, global cascade CSS (`src/styles/`), thin colocated UI primitives (`src/ui/`), feature views (`src/features/`), standalone SVGs (`src/icons/*.svg`), future `<kanji-stroke-pad>` |

**Rules**:
- Never import `window`, `document`, `HTMLElement`, CSS, or React DOM inside `packages/core`. Keep presentation-independent UI state & decision logic (`theme/`, `toast/`, `version/`, error translation resolution) inside `packages/core` so both Web and future Expo clients reuse it cleanly.
- Never hand-edit `packages/core/src/api/schema.d.ts` — regenerate it from Go's OpenAPI spec via `make generate`.
- `web/src/ui/*` primitives may import `@momiji/core/*` and sibling `web/src/ui/*` primitives, **never** `web/src/features/*` or `web/src/lib/api.ts`.
- **Linting, Formatting, Hooks & Guardrails (`biome.json`, `.editorconfig`, `.githooks/`)**: Biome v2 (`make fmt` / `make lint` / `make check`) formats and lints TS/JSX/CSS/JSON (excluding generated `packages/core/src/api/schema.d.ts` and `web/dist/`), validates React hooks and a11y, and enforces `web/src/ui/**` and `packages/core/**` import boundaries via `noRestrictedImports`. Enable staged pre-commit + pre-push checks via `make hooks`.
- **Colocated Tests**: Keep unit and component tests (`*.test.{ts,tsx}`) colocated alongside their source files across `packages/core/` and `web/src/`, keeping only shared Vitest setup (`setup.ts`, `pwa-register-stub.ts`) in `web/src/__tests__/`.
- **Versioning**: Workspace `package.json` versions remain pinned to `"0.0.0"` (preserving OCI `npm ci` caching in `Containerfile`). `web/vite.config.ts` reads `MOMIJI_VERSION` (falling back to root `VERSION` → `"dev"`), `MOMIJI_COMMIT`, and `MOMIJI_BUILD_DATE` (empty default, never `Date.now()`) into `__MOMIJI_*__` build constants consumed via `web/src/lib/buildInfo.ts` and rendered calmly in `AppShell`'s footer.

---

## 2. State Ownership & Offline PWA Strategy

| Layer | Mechanism | Responsibility |
| :--- | :--- | :--- |
| **Server State** | TanStack Query + `@momiji/core` (`openapi-fetch`) | Fetching Kanji/radicals, course decks, due queues, and mutating server records with typed `ApiError` handling. |
| **Offline SRS Queue & Outbox** | `KeyValueStorage` (Web: IndexedDB via `idb`; future Expo: `expo-sqlite`) + `ts-fsrs` | Caching due study cards locally and queuing review grades (`1–4`) offline, then syncing idempotently to `/api/v1/*` once online. |
| **App Shell & Fonts Cache** | `vite-plugin-pwa` (Workbox `generateSW`, `registerType: "prompt"`) | Precaches HTML/JS/CSS/SVG/PNG app shell (excluding `/api/*` and `/healthz` from `navigateFallback`), while runtime-caching self-hosted `.woff2`/`.woff` font subsets on demand (`CacheFirst`) so initial SW install stays fast. `PwaStatus` checks `registration.update()` on `online` and throttled `visibilitychange` (15 min) while preserving prompt-only reload. |
| **Ephemeral UI State** | Local React state (`useState` / `useReducer` / `ToastProvider`) | Card flip reveal, modal/popover open state, form input drafts, theme preference (`localStorage` + `<meta name="color-scheme">`), and transient notifications. |

---

## 3. UI Primitives, Accessibility & Editorial Layouts

1. **Native Modern HTML First & Browser Support Policy**:
   - Target **`Baseline 2024 / Newly available`** with graceful progressive enhancement (`@supports` fallbacks, `popover` fallback), and invoke the global `modern-web-guidance` skill before authoring HTML, CSS, or client-side JS.
   - Use native `<dialog>`, `popover="manual"` / `popover="auto"`, `<details>`, `<ruby>`, and `<time>` before reaching for JS libraries.
2. **Selective Headless Primitives (`react-aria-components`)**:
   - Reach for **`react-aria-components`** only where native HTML falls short (e.g., searchable radical/Kanji comboboxes, roving-focus filter strips, complex IME-safe listboxes)—never adopt opinionated styled UI kits (such as MUI or Tailwind component suites) that fight `docs/design/DESIGN.md`.
3. **Editorial Lists & Grids Over Spreadsheet Tables**:
   - Prefer bespoke editorial lists and responsive Kanji/radical tile grids with filter chips rather than dense data tables (`@tanstack/react-table` is omitted unless a future instructor admin view genuinely requires tabular grids).
4. **Japanese IME & Study Shortcut Guards**:
   - Global review/navigation keyboard handlers (`1`–`4`, Spacebar reveal) must ignore events where `event.isComposing || event.keyCode === 229 || event.defaultPrevented`, and ignore keystrokes originating inside text inputs unless explicitly scoped.
5. **Accessible Toasts (`ToastProvider.tsx`)**:
   - Renders `popover="manual"` notifications (with `data-fallback-open` fallback), `document.ariaNotify` + polite/assertive live regions, max 4 active toasts, `--toast-offset` stacking, focus/hover timer pause, and Escape dismissal that respects open `<dialog>`s.

---

## 4. Internationalization (`@momiji/core` + `react-i18next`)

- **Client-Owned UI Chrome**: Static UI translations live in `packages/core/src/i18n/locales/{en,de}/*.json` (bundled into the SPA & PWA for offline support and instant zero-reload switching).
- **No Raw HTML in Catalogs**: Inline styled terms or `<code>` tags use `<Trans>` component placeholders (`<kanji/>`, `<openapi/>`) mapped in React TSX.
- **API Error Localization**: Backend endpoints return `APIError` (`code`, `issues[{ field, code, params }]`), which React resolves via `packages/core/src/i18n/errors.ts` (`resolveApiErrorTranslation` / `resolveValidationIssueTranslation`), falling back to `"common:err.validation.invalid"` for 422 field issues and `"common:err.generic"` for other API errors.
- **Parity Enforcement**: `packages/core/src/i18n/locales.test.ts` enforces 100% key, `{{placeholder}}`, rich-tag, and `_one`/`_other` plural parity across all locales on every `make check` / `make test`.

---

## 5. Standalone SVGs & Colocated Layered CSS

- **Standalone SVGs (`web/src/icons/*.svg`)**: Imported cleanly as React SVG components via `vite-plugin-svgr` (`Icon` component in `web/src/ui/Icon/Icon.tsx`)—never hand-inline SVG paths in JSX or substitute emojis for UI icons.
- **Zero-FOUC Theme Under Strict CSP**: `web/public/theme-init.js` loads as a synchronous external `<script src="/theme-init.js">` immediately after `<meta name="color-scheme" content="light dark">`, keeping `script-src 'self'` 100% free of `'unsafe-inline'`. `ThemeToggle.tsx` delegates state transitions to `@momiji/core/theme` (`computeNextSchemeOverride` / `resolveEffectiveScheme`) without retroactively deleting stored overrides when OS preferences change.
- **Global Cascade Layers + Colocated Component/Feature CSS**:
  - `web/src/styles/app.css` declares `@layer reset, tokens, base, layout, components, utilities;` upfront and imports global foundations (`reset.css`, `fonts.css`, `tokens.css`, `base.css`, `layout.css`, `components/primitives.css`, `utilities.css`).
  - Component primitives (`web/src/ui/<Component>/<Component>.css`) and feature slices (`web/src/features/<feature>/<View>.css`) wrap their styles in `@layer components { ... }` and are imported directly by their TSX component so removing a component or feature removes its CSS too.
  - Logical properties (`inline-size`, `margin-inline`, `padding-block`, `gap`), `light-dark()` tokens, `@media (forced-colors: active)`, and `@media (prefers-reduced-motion: reduce)`.
  - 6 self-hosted `@fontsource` fonts imported in `web/src/styles/fonts.css` and bundled locally by Vite.

---

## 6. Vetted Domain Libraries Roadmap (Install Per Slice)

Add these only when implementing their corresponding SRS feature slices:
- **`ts-fsrs`**: FSRS-5/6 scheduling & instant interval preview in `packages/core`.
- **`wanakana`**: Romaji ↔ hiragana/katakana conversion and reading validation in `packages/core`.
- **`perfect-freehand`** + self-hosted **KanjiVG** SVG paths: Calligraphic stylus stroke capture & guided writing practice for Tablet `Write` mode.
- **`idb`**: Lightweight IndexedDB wrapper implementing `packages/core`'s `KeyValueStorage` / offline review queue on Web.
