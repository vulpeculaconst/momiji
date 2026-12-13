---
name: react-pwa-ui
description: Guide for building React 19 + Vite PWA features and DOM-free @momiji/core modules while preserving Momiji's Tatsutagawa Folio CSS, i18next parity, accessibility, and offline readiness. Use when editing packages/core/ or web/src/.
---

# Momiji React PWA & `@momiji/core` Guide

Read [`docs/architecture/FRONTEND.md`](../../docs/architecture/FRONTEND.md) and [`docs/design/DESIGN.md`](../../docs/design/DESIGN.md) before editing frontend code, and always invoke the global `modern-web-guidance` skill before authoring HTML, CSS, or browser JS.

## 1. Keep `packages/core` DOM-Free & Expo-Ready

- `packages/core/tsconfig.json` extends `@momiji/tsconfig/core.json` (`"lib": ["ES2023"]`, **zero DOM types**). Never reference `window`, `document`, `HTMLElement`, CSS, or React DOM in `packages/core`.
- Place typed `openapi-fetch` clients, `ApiError` & error-lookup helpers, `i18next` JSON catalogs, pure UI state & build formatting logic (`theme/`, `toast/`, `version/`), `KeyValueStorage` interfaces, and future FSRS/sync/Japanese text utilities (`ts-fsrs`, `wanakana`) in `packages/core`.
- Keep presentation-independent UI state & decision logic in `packages/core` and keep `web/src/ui/` as thin React presentation wrappers that never import `web/src/features/*` or `web/src/lib/api.ts`.
- Keep `packages/core/src/i18n/locales/{en,de}/*.json` in 100% key, `{{placeholder}}`, rich-tag, and `_one`/`_other` plural parity (verified by `locales.test.ts`). Never put raw HTML inside translation JSON—use `<Trans>` components in React TSX.

## 2. Native HTML First, Selective `react-aria-components`, Editorial Layouts

- Target **`Baseline 2024 / Newly available`** with graceful progressive enhancement (`@supports` fallbacks, `popover` fallback), and comply with `biome.json` (`make check`) import-boundary rules.
- Reach for native HTML first (`<dialog>`, `popover="manual"`, `<details>`, `<ruby>`, `<time>`).
- Add `react-aria-components` only when native HTML falls short (searchable comboboxes, roving-focus filter strips, complex IME-safe listboxes). Never add opinionated styled UI libraries that fight Tatsutagawa Folio tokens.
- Prefer bespoke editorial lists and Kanji/radical tile grids with filter chips over spreadsheet data tables.
- Guard all global study keyboard shortcuts against Japanese IME composition (`event.isComposing || event.keyCode === 229 || event.defaultPrevented`).

## 3. Strict CSP, Assets & Offline PWA Rules

- **Zero inline scripts**: Pre-paint FOUC theme initialization lives in external `web/public/theme-init.js`.
- **Icons & Colocated CSS**: Import standalone `.svg` files from `web/src/icons/*.svg` via `Icon` (`web/src/ui/Icon/Icon.tsx`)—zero emoji UI icons. Global cascade order/tokens live in `web/src/styles/`; colocate component & feature `.css` files next to their TSX files wrapped in `@layer components { ... }`.
- **Fonts & Service Worker**: Never add `.woff`/`.woff2` font chunks to Workbox `globPatterns` precache (which would cache 200+ CJK subsets on install). Rely on `vite.config.ts`'s `CacheFirst` `runtimeCaching` rule and keep `navigateFallbackDenylist` excluding `/^\/api(?:\/|$)/` and `/^\/healthz$/`.

## 4. Verification

```bash
make check
make build
```
