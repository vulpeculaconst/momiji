# Shared Logic Boundaries
> Layer ownership and platform-abstraction rules that keep logic reusable between Web and future Expo clients.

**Read when:** Adding domain logic, hooks, API fetchers, query keys, storage adapters, icons, or i18n glue, or deciding where new code belongs.

## Rules

| Package | Runtime | Owns | Must NOT contain |
|---|---|---|---|
| `packages/core` (`@momiji/core`) | Pure TS (see `tsconfig.json`), no React or DOM | Domain rules, validation, parsing, formatters, reducers/state machines, query-key factories, `openapi-fetch` fetchers, adapter interfaces (`KeyValueStorage`), i18n catalogs | React, `react-dom`, DOM globals (`window`, `document`), CSS |
| `packages/react` (`@momiji/react`) | React without DOM | Shared hooks, context providers, `queryOptions` + TanStack Query hooks, i18n hook glue | `react-dom`, DOM globals, CSS, unstable `?? []` fallbacks |
| `packages/icons` (`@momiji/icons`) | Asset-only | Raw `.svg` sources + typed DOM-free `IconName` union / custom glyph registry | React components, `vite-plugin-svgr`, `react-native-svg`, platform code |
| `web` (`@momiji/web`) | Browser DOM + React | Thin presentational components, CSS, router, concrete adapters (IndexedDB for `KeyValueStorage`), icon renderer (`vite-plugin-svgr`) | Business rules, ad-hoc query-key arrays, cross-screen orchestration |

- **Litmus checks:** Before placing code, ask **"Would Expo need this?"** (→ keep out of `web/`) and **"Does it touch the DOM, CSS, or `window`/`document`?"** (→ keep in `web/` only) so browser globals never leak into shared packages.
- **Platform adapters:** Hide platform services behind interfaces in `packages/core` (e.g., `KeyValueStorage`: IndexedDB on web, `expo-sqlite` on Expo) and inject implementations from each app shell rather than accessing `localStorage`, `IndexedDB`, or `expo-sqlite` directly in shared hooks or domain modules.
- **Shared prop contracts:** Share prop names/contracts between web and Expo while writing platform-specific JSX per app; avoid sharing DOM JSX or polymorphic `as` props, which do not share with React Native.
- **Query keys & options:** Define query-key factories in `packages/core` and wrap them in `queryOptions` + hooks in `@momiji/react`; avoid ad-hoc query-key arrays in components and unstable `?? []` fallbacks (see [gotchas.md](./gotchas.md)).
- **Thin views:** Keep `.tsx` view components presentational—consume hooks, apply styles, and wire DOM/a11y attributes, keeping `fetch`, state machines, storage calls, and business rules out of views.

```ts
// core: adapter + query-key factory
export interface KeyValueStorage { get(key: string): Promise<string | null>; set(key: string, value: string): Promise<void>; delete(key: string): Promise<void>; }
export const kanjiKeys = { all: ['kanji'] as const, detail: (id: string) => [...kanjiKeys.all, id] as const };
// @momiji/react: queryOptions wrapper
export const kanjiDetailOptions = (id: string) => queryOptions({ queryKey: kanjiKeys.detail(id), queryFn: () => fetchKanjiDetail(id) });
```

**See also:** [file-structure.md](./file-structure.md) · [gotchas.md](./gotchas.md) · [FRONTEND.md](../../../../docs/architecture/FRONTEND.md)
