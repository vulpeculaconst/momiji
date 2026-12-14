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
- **Reuse `web/src/ui/` Idiomatic React 19 Primitives First**: Build and reuse compound primitives (`FormField`, `Popover`, `ModalDialog.Body`/`Footer`, `ConfirmDialog`, `Tabs`, `ThemedSelect`, `SegmentedControl`, `TokenChipInput`, `UserAvatar`, `BookmarkButton`, `EntryRow`, `SortableList`, `ReorderControls`) via React Context + subcomponents + direct React 19 `ref` forwarding (zero `cloneElement` magic). Use `<SortableList>` (`@dnd-kit` via `useLayoutEffect` CSSOM `--dnd-transform`/`--dnd-transition`, localized `announcements`, `aria-live` step feedback, and narrow-container two-band wrapping so `375px` mobile rows never overflow or crush text). Never ship raw OS `<select>`, native radio groups, or unrounded hand-rolled tab buttons.
- Add `react-aria-components` only when native HTML falls short (searchable comboboxes, roving-focus filter strips, complex IME-safe listboxes). Never add opinionated styled UI libraries that fight Tatsutagawa Folio tokens.
- Prefer bespoke editorial lists and Kanji/radical tile grids with filter chips over spreadsheet data tables.
- Guard all global study keyboard shortcuts against Japanese IME composition (`event.isComposing || event.keyCode === 229 || event.defaultPrevented`). When intercepting `Enter` inside a `<form>`, call `event.preventDefault()` alongside `isImeComposingEvent` so WebKit `keyCode === 229` cannot trigger an implicit form submit.

## 3. State, Validation, Focus & Testing Guardrails

- **TanStack Query `useEffect` + `mutation.reset()` Loop Guard**: Never pass an unstable inline fallback (`query.data?.items ?? []`) into a `useEffect` that calls `mutation.reset()` (v5 notifies observers and triggers `Maximum update depth exceeded` render loops and test hangs). Use module-level `EMPTY_*` constants, gate dialog resets on `open: true -> false` transition refs (`wasOpenRef`), and guard editor/modal draft `useEffect` resets with dirty state or an explicit `resetKey` so background TanStack Query refetches on window focus don't wipe unsaved edits.
- **Sticky Modal Actions**: Keep modal `Save`/`Cancel` buttons in `<ModalDialog.Footer>` inside `<form>` wrapping `ModalDialog.Body` + `ModalDialog.Footer` so actions stay sticky without scrolling below the fold.
- **Inline Validation & Banner Suppression**: Wire field errors with `role="alert"` (`FormField.Error`, `FieldErrorText`, `CollectionFieldError`) and omit/return `null` from top-level `"Please check the highlighted fields."` banners when every `422 validation.failed` issue is already highlighted inline.
- **Zero-Reflow Clear & Focus Handoff**: Pin per-field clear controls inside fields without shifting layout (`FormField.Input`/`Textarea` inset `×`; trailing `Clear` text inside `TokenChipInput` to avoid duplicate-`×` ambiguity). When a mode toggle unmounts its trigger (`Edit` ↔ `Save`/`Cancel`, `Manage readings` ↔ `Done`), restore focus explicitly via a user-triggered ref guard.
- **Colocated Tests**: Co-locate `*.test.tsx` beside every `web/src/ui/<Component>/` primitive and `web/src/features/<feature>/` slice; keep `web/src/__tests__/` strictly for test setup and stubs (`setup.ts`, `pwa-register-stub.ts`).

## 4. Strict CSP, Assets & Offline PWA Rules

- **Zero inline scripts**: Pre-paint FOUC theme initialization lives in external `web/public/theme-init.js`.
- **Zero inline `style=` props (`style-src 'self'`)**: Never pass JSX `style={...}` or assign `cssText`; compute dynamic coordinates (Top-Layer fallback positioning, range slider track progress) strictly via individual CSSOM `el.style.setProperty(...)` calls or Canvas 2D, and guard animations (`momijiBurst`) with user-intent checks + `prefers-reduced-motion`.
- **Icons & Colocated CSS**: Import standalone `.svg` files from `web/src/icons/*.svg` via `Icon` (`web/src/ui/Icon/Icon.tsx`)—zero emoji UI icons. Global cascade order/tokens live in `web/src/styles/`; colocate component & feature `.css` files next to their TSX files wrapped in `@layer components { ... }`.
- **Fonts & Service Worker**: Never add `.woff`/`.woff2` font chunks to Workbox `globPatterns` precache (which would cache 200+ CJK subsets on install). Rely on `vite.config.ts`'s `CacheFirst` `runtimeCaching` rule and keep `navigateFallbackDenylist` excluding `/^\/api(?:\/|$)/` and `/^\/healthz$/`.

## 5. Verification

```bash
make check
make build
```

If unconstrained `vitest run` hits 5s JSDOM timeouts under heavy parallel CPU load, verify with `npm --workspace @momiji/web run test -- --maxWorkers=2`.
