# Styling, Assets & Strict CSP
> Rules for Tatsutagawa Folio CSS, design tokens, icons, fonts, and offline PWA styling under Momiji's single static CSP (`style-src 'self'`, zero inline scripts, zero external CDNs).

**Read when:** Authoring or editing `.css` files, JSX layout/motion, icons, fonts, `index.html`, `web/public/theme-init.js`, or Workbox/PWA asset config in `vite.config.ts`.

## Rules

| Do | Don't |
|---|---|
| Keep global cascade order and design tokens in `web/src/styles/`; colocate component & feature `.css` files next to their TSX files inside `@layer components { ... }`. | Write unlayered component/feature CSS or scatter global tokens across feature stylesheets. |
| Reference design tokens only; use CSS logical properties (`inline-size`, `margin-inline`, `padding-block`, `gap`) and `light-dark()` theme tokens. | Hardcode raw hex/px colors, physical properties (`left`/`right`/`width`/`margin-left`), or duplicate light/dark blocks where `light-dark()` applies. |
| Support `@media (forced-colors: active)` and `@media (prefers-reduced-motion: reduce)`; guard imperative animations (e.g. `momijiBurst`) on both explicit user intent and `prefers-reduced-motion`. | Ship animations without reduced-motion fallbacks, trigger bursts on passive mounts/refetches, or break contrast in High Contrast mode. |
| Keep pre-paint FOUC theme initialization in external `web/public/theme-init.js`. | Add inline `<script>` tags or event-handler attributes (`onclick`, etc.) in HTML or JSX. |
| Pass dynamic coordinates (Top-Layer fallback positioning, range slider track progress, DnD transforms) via individual CSSOM `el.style.setProperty("--var", value)` calls or Canvas 2D. | Pass JSX `style={...}` props or assign `el.style.cssText` (blocked by `style-src 'self'`). |
| Self-host fonts and assets locally (`@fontsource`, local SVGs/JS/CSS). | Load fonts, scripts, styles, or icons from external CDNs or add `'unsafe-inline'` / `'unsafe-eval'`. |
| Render UI icons via `Icon` (`web/src/ui/Icon/Icon.tsx`) backed by standalone `.svg` files — currently `web/src/icons/*.svg`, planned to move to `@momiji/icons` (`packages/icons/src/*.svg`). | Use emoji as UI icons or hand-inline `<svg><path .../></svg>` markup in JSX. |
| Rely on `vite.config.ts` `CacheFirst` `runtimeCaching` for `.woff`/`.woff2` fonts, and keep `navigateFallbackDenylist` excluding `/^\/api(?:\/|$)/` and `/^\/healthz$/`. | Add `.woff`/`.woff2` font chunks to Workbox `globPatterns` precache (would precache 200+ CJK subsets on install). |

### Colocated Component Styles

```css
/* Placeholder names — reuse light-dark() tokens from web/src/styles/. */
@layer components {
  .entry-card {
    inline-size: 100%;
    padding-block: var(--space-md);
    margin-inline: auto;
    gap: var(--space-sm);
    color: var(--color-ink);
  }
  @media (forced-colors: active) { .entry-card { border-color: CanvasText; } }
  @media (prefers-reduced-motion: reduce) { .entry-card { transition: none; animation: none; } }
}
```

### CSP-Safe Dynamic Values (CSSOM)

```ts
useLayoutEffect(() => {
  const el = ref.current;
  if (!el) return;
  el.style.setProperty("--slider-progress", `${percent}%`);
}, [percent]);
```

## Checklist
- [ ] Component/feature CSS is colocated beside its TSX and wrapped in `@layer components { ... }`.
- [ ] Only design tokens, logical properties, and `light-dark()` theme tokens are used; zero hardcoded colors.
- [ ] `@media (forced-colors: active)` and `@media (prefers-reduced-motion: reduce)` are handled; imperative effects check user intent + reduced motion.
- [ ] Zero inline `<script>`, zero JSX `style={...}`, zero `cssText`, and zero external CDN URLs.
- [ ] Dynamic values use `el.style.setProperty(...)` or Canvas 2D; FOUC init stays in `web/public/theme-init.js`.
- [ ] UI icons go through `Icon` (`web/src/ui/Icon/Icon.tsx`) with standalone `.svg` files (no emoji, no inline SVG paths).
- [ ] Workbox `globPatterns` excludes `.woff`/`.woff2`; `CacheFirst` `runtimeCaching` and `navigateFallbackDenylist` (`/api`, `/healthz`) remain intact.

**See also:** [`DESIGN.md`](../../../../docs/design/DESIGN.md) · [`impeccable`](../../impeccable/SKILL.md) · [`design-loop`](../../design-loop/SKILL.md) · [`gotchas.md`](./gotchas.md) · [`FRONTEND.md`](../../../../docs/architecture/FRONTEND.md)
