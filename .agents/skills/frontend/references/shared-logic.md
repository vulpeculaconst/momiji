# Shared Logic Boundaries
> Layer ownership and platform-abstraction rules that keep logic reusable between Web and future Expo clients.

**Read when:** Adding domain logic, hooks, API fetchers, query keys, storage adapters, icons, or i18n glue, or deciding where new code belongs.

## Rules

| Do | Don't |
|---|---|
| Put pure TS domain logic, validation, parsing, formatters, reducers/state machines, query-key factories, `openapi-fetch` fetchers, adapter interfaces, and i18n catalogs in `packages/core`. | Import React, `react-dom`, DOM globals (`window`, `document`), or CSS inside `packages/core`. |
| Put DOM-free React hooks, context providers, `queryOptions` + TanStack Query hooks, and i18n hook glue in `@momiji/react` (until it exists, keep them DOM-free in `web/src/features/<f>/useX.ts`, ready to move). | Mix `fetch`, state machines, or storage calls directly inside presentational components. |
| Hide platform services behind interfaces in `packages/core` (e.g. `KeyValueStorage`: IndexedDB on web, `expo-sqlite` on Expo) and inject implementations from each app shell. | Access `localStorage`, `IndexedDB`, or `expo-sqlite` directly inside shared hooks or domain modules. |
| Store raw `.svg` sources and a typed DOM-free `IconName` union / custom glyph registry in `@momiji/icons`; bind renderers per platform. | Put React components, `vite-plugin-svgr` imports, or `react-native-svg` code inside `@momiji/icons`. |
| Share prop contracts (same names/props) between web and Expo while writing platform-specific JSX per app. | Share DOM JSX implementations or rely on polymorphic `as` props (which do not share code with React Native). |
| Define query-key factories in `packages/core` and wrap them in `queryOptions` + hooks in `@momiji/react`. | Hardcode ad-hoc query-key arrays in components, or return unstable `?? []` fallbacks from hooks (see `./gotchas.md`). |
| Keep components thin and presentational: consume hooks, apply styles, and wire DOM/a11y attributes. | Embed business rules or cross-screen orchestration in `.tsx` view components. |

### Package Ownership

| Package | Runtime | Owns |
|---|---|---|
| `packages/core` (`@momiji/core`) | Pure TS (`lib: ["ES2023"]`), no React, no DOM | Domain rules, validation, parsing, formatters, reducers/state machines, query-key factories, fetchers (`openapi-fetch`), platform adapter interfaces (`KeyValueStorage`), i18n catalogs |
| `packages/react` (`@momiji/react`, **planned**) | React without DOM, no CSS, no `react-dom` | Shared hooks, context providers, `queryOptions` + TanStack Query hooks, i18n hook glue |
| `packages/icons` (`@momiji/icons`, **planned**) | Asset-only, no React, no platform code | Raw `.svg` sources + typed DOM-free `IconName` union / custom glyph registry; web renders with `vite-plugin-svgr` + `lucide-react`, Expo with `react-native-svg` + `lucide-react-native` |
| `web` (`@momiji/web`) | Browser DOM + React | Thin DOM components, CSS, router, browser APIs behind adapters (e.g. IndexedDB for `KeyValueStorage`), icon renderer |

### Litmus Questions
- **"Would Expo need this?"** → Not in `web/`.
- **"Does it touch the DOM, CSS, or `window`/`document`?"** → Only `web/`.

```ts
// packages/core/src/storage.ts — platform adapter interface
export interface KeyValueStorage {
  get(key: string): Promise<string | null>;
  set(key: string, value: string): Promise<void>;
  delete(key: string): Promise<void>;
}
```

```ts
// packages/core/src/api/keys.ts — query-key factory
export const kanjiKeys = {
  all: ['kanji'] as const,
  detail: (id: string) => [...kanjiKeys.all, id] as const,
};
```

```ts
// @momiji/react (or web/src/features/kanji/useKanji.ts until created)
export function kanjiDetailOptions(id: string) {
  return queryOptions({
    queryKey: kanjiKeys.detail(id),
    queryFn: () => fetchKanjiDetail(id),
  });
}
```

## Checklist
- [ ] Passed both litmus questions ("Would Expo need this?" and "Does it touch the DOM, CSS, or `window`/`document`?").
- [ ] Pure domain logic, validation, formatters, query-key factories, and `openapi-fetch` fetchers live in `packages/core` with no React or DOM imports.
- [ ] Platform APIs sit behind interfaces in `packages/core` (e.g. `KeyValueStorage`), with concrete web (IndexedDB) and Expo (`expo-sqlite`) adapters in app shells.
- [ ] Hooks are DOM-free (`@momiji/react`, or `web/src/features/<f>/useX.ts` until it exists) and avoid unstable `?? []` fallbacks.
- [ ] Components consume hooks, stay presentational, and share prop contracts—not JSX or `as` props—with future Expo views.
- [ ] Raw `.svg` sources and `IconName` stay in `@momiji/icons`; renderers live in each platform app.

**See also:** [file-structure.md](./file-structure.md) · [gotchas.md](./gotchas.md) · [FRONTEND.md](../../../../docs/architecture/FRONTEND.md)
