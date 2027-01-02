# Styling, Assets & Strict CSP
> Rules for Tatsutagawa Folio CSS, design tokens, icons, fonts, and offline PWA styling under Momiji's single static CSP (`style-src 'self'`, zero inline scripts, zero external CDNs).

**Read when:** Authoring or editing `.css` files, JSX layout/motion, icons, fonts, `index.html`, `web/public/theme-init.js`, or Workbox/PWA asset config in `vite.config.ts`.

## Rules

- **Cascade & colocation:** Keep global cascade order and design tokens in `web/src/styles/`; colocate component and feature `.css` files next to their TSX inside `@layer components { ... }` (never unlayered).
- **Tokens & logical CSS:** Reference design tokens only, use logical properties (`inline-size`, `margin-inline`, `padding-block`, `gap`) instead of physical `left`/`right`/`width`/`margin-left`, and use `light-dark()` tokens instead of duplicated light/dark blocks or raw hex/px colors.
- **Motion & High Contrast:** Support `@media (forced-colors: active)` and `@media (prefers-reduced-motion: reduce)`; guard imperative animations (e.g., `momijiBurst`) on both explicit user intent (never passive mounts/refetches) and `prefers-reduced-motion`.
- **Zero inline scripts/handlers:** Keep pre-paint FOUC theme initialization in external `web/public/theme-init.js` — never add inline `<script>` tags or event-handler attributes (`onclick`, etc.) in HTML or JSX.
- **Dynamic styles via CSSOM:** Pass dynamic coordinates (Top-Layer fallback positioning, range slider track progress, DnD transforms) through individual `el.style.setProperty("--var", value)` calls or Canvas 2D — never JSX `style={...}` props or `el.style.cssText` (blocked by `style-src 'self'`).
- **Self-hosted assets & strict CSP:** Bundle all fonts, scripts, styles, and icons locally (`@fontsource`, local SVGs/JS/CSS) — zero external CDNs, `'unsafe-inline'`, or `'unsafe-eval'`.
- **Icon registry:** Render UI icons via `Icon` (`web/src/ui/Icon/Icon.tsx`) backed by standalone `.svg` files in `@momiji/icons` (`packages/icons/src/*.svg`) — not emoji or hand-inlined `<svg><path .../></svg>` JSX.
- **Workbox caching:** Rely on `vite.config.ts` `CacheFirst` `runtimeCaching` for `.woff`/`.woff2` fonts (never add them to `globPatterns` precache, which would download 200+ CJK subsets on install), and keep `navigateFallbackDenylist` excluding `/^\/api(?:\/|$)/` and `/^\/healthz$/`.

### CSP-Safe Dynamic Values (CSSOM)

```ts
useLayoutEffect(() => {
  const el = ref.current;
  if (!el) return;
  el.style.setProperty("--slider-progress", `${percent}%`);
}, [percent]);
```

**See also:** [`DESIGN.md`](../../../../docs/design/DESIGN.md) · [`gotchas.md`](./gotchas.md) · [`FRONTEND.md`](../../../../docs/architecture/FRONTEND.md)
