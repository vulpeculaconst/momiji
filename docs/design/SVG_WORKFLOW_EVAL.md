# Momiji — SVG Icon & Illustration Workflow & Evaluation Spike

**Status**: Proposed workflow adopted · **4-Part Eval Spike Scheduled** (run after the duotone icon & theme pass)

Blind one-shot LLM generation of raw `<path>` XML suffers from coordinate hallucination and metaphorical drift. Going forward, Momiji matches each asset class to the lowest-overhead workflow that guarantees crisp geometry, consistent stroke weight, strict CSP safety (zero external CDNs, zero inline `<script>`/`<style>`), and automatic Warm Washi Light / Neutral Charcoal Dark theming (`currentColor` + `--icon-accent`).

---

## Ongoing Asset Workflow by Graphic Type

| Asset Class | Workflow | Momiji Constraints & Notes |
| :--- | :--- | :--- |
| **Standard UI icons** (`home`, `search`, `check`, `list`, `layout-grid`, `chevron-down`, `close`, arrows, `trash`, `alert`, `db`, `layers`, `external-link`) | **Hybrid `lucide-react` behind [`Icon.tsx`](../../web/src/ui/Icon/Icon.tsx)** (`strokeWidth={1.75}`) | Vite tree-shakes imported Lucide icons cleanly into the local bundle (zero external CDNs, MIT license in [`THIRD_PARTY_NOTICES.md`](../../THIRD_PARTY_NOTICES.md)) and aligns icon names for future mobile clients (`lucide-react-native`). Keep [`Icon.tsx`](../../web/src/ui/Icon/Icon.tsx) as the sole app boundary. |
| **Custom brand, diagram & duotone icons** (`momiji-mark`, 9 `position-*`, 6 `rikusho-*`, duotone `sliders`/`sun`/`moon`) | **Parametric Node.js `.mjs` script** (for geometric families) + **mandatory Generate → Render → Inspect → Repair loop** via Chromium (`browser` subagent) | Derive shared margins, corner radii, dash cadence, and fill opacity from parameters using Node.js scripts (staying within Momiji's existing Go + Node toolchain). Store standalone `.svg` files in `packages/icons/src/` with `currentColor` + `var(--icon-accent)`. Inspect rendered PNGs at `16px`, `18px`, and `48px` in Light & Dark mode before promoting. Group multi-part artwork in named `<g id="...">` elements. |
| **SVG post-processing** (`packages/icons/src/*.svg`) | **SVGO (`viewBox`-safe config)** | Optimize decimals and metadata while **preserving** `viewBox`, `<title>`/`<desc>`, named `<g id="...">` groups, `fill-rule="evenodd"`, `stroke-dasharray`, and CSS custom properties (`var(--icon-accent)`). Verify via `make check` and `make build`. |
| **Tatsutagawa woodblock vignettes & illustrations** | **Alpha-matted local WebP/PNG rasters** (`image-generator` / Nano Banana per [`DESIGN.md`](DESIGN.md#transparent-raster-illustrations)) | Do **not** vectorize painterly brush artwork (avoids path soup and gradient banding). Reserve native vector APIs (e.g., Recraft V4.1) strictly for rare bespoke flat/layered vector logos or badges. |
| **Architecture & design docs diagrams** | **Mermaid / D2 DSLs** | Let layout engines compute box sizing and edge routing automatically instead of hand-writing diagram SVG XML. |

### Explicit Non-Goals (Skipped for Momiji)

- **CairoSVG**: Avoid as a visual verification oracle; its simplified text/baseline engine diverges from Chromium on font metrics and `<tspan>` positioning.
- **Self-hosted GPU SVG/segmentation models** (`OmniSVG`, `DuetSVG`, `InternSVG`, `Chat2SVG`, `SAM 3`): Unnecessary GPU complexity for crisp UI icons and geometric study diagrams.

---

## Scheduled 4-Part Evaluation Spike

**Schedule**: Run after completing the active duotone icon & Vermilion theme pass.  
**Available locally today**: `node`/`npx`, `/usr/bin/rsvg-convert`, and Chromium (`browser` subagent). (`resvg`, `svgo`, and `lucide-react` are not installed yet; keep scripts strictly on Node.js rather than adding a Python runtime requirement.)

### 1. Renderer Oracle Check (`browser` Chromium vs. `rsvg-convert` vs. `@resvg/resvg-js`)

- **Test**: Render the 15 position + Rikusho SVGs across headless Chromium (`browser` subagent), `/usr/bin/rsvg-convert`, and `npx` `@resvg/resvg-js`.
- **Pass criteria**: Verify which renderers accurately resolve CSS variables (`var(--icon-accent)`), `fill-opacity`, `fill-rule="evenodd"`, and `stroke-dasharray`. If `rsvg-convert` / `resvg` drop or mis-resolve CSS variables without pre-substitution, codify **Chromium (`browser`)** as Momiji's sole authoritative visual oracle for themed SVGs (using lightweight Node/`resvg` only for geometry-only previews).

### 2. SVGO + `vite-plugin-svgr` Safety Check

- **Test**: Run SVGO (`safe` vs. `viewBox`-preserving `default` preset with `removeViewBox: false`, `cleanupIds` preserving `<g id>`, `convertShapeToPath: false` / guarded) on a scratch copy of `packages/icons/src/*.svg`, then run `make check`, `make build`, and inspect live Light/Dark rendering.
- **Pass criteria**: Zero visual regressions at `16px`/`18px`/`48px`, `var(--icon-accent)` and `fill-rule="evenodd"` preserved in `vite-plugin-svgr` React components, and measurable byte reduction across `packages/icons/src/*.svg`. If clean, add a repeatable Node.js check or SVGO config in the repo.

### 3. `lucide-react` Hybrid Migration Eval

- **Test**: Evaluate moving the single-tone standard UI/navigation icons out of hand-authored files in `packages/icons/src/*.svg` onto `lucide-react` (`strokeWidth={1.75}`) behind `web/src/ui/Icon/Icon.tsx`, keeping `momiji-mark`, `position-*`, `rikusho-*`, and duotone icons (`sliders`, `sun`, `moon`) as custom local SVGs.
- **Pass criteria**: Confirm Vite tree-shaking keeps JS bundle delta minimal (zero bloated icon manifest), optical stroke weights harmonize at `16px`/`18px` with Momiji's `1.75px` custom SVGs, unit tests + CSP stay green, and MIT attribution fits cleanly in [`THIRD_PARTY_NOTICES.md`](../../THIRD_PARTY_NOTICES.md).

### 4. Parametric Node.js Diagram Generator Prototype

- **Test**: Build a small Node.js `.mjs` prototype script generating the 9 structural position SVGs (`hen`, `tsukuri`, `kanmuri`, `ashi`, `tare`, `nyou`, `kamae`, `inside`, `standalone`) from shared constants (`margin`, `gap`, `rx`, `activeStroke`, `inactiveStroke`, `dashArray`, `fillOpacity`, `--icon-accent`).
- **Pass criteria**: Output SVGs match or improve upon hand-authored geometry byte-for-byte with zero manual coordinate drift when tweaking global parameters such as `rx` or dash cadence.
