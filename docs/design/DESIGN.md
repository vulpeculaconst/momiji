# Momiji Visual Design Specification

**Status: Locked — Tatsutagawa Folio (Warm Washi + Momiji Vermilion)**

This specification is the visual design source of truth for Momiji (`github.com/vulpeculaconst/momiji`). Live reference specimens and interactive state checks live in [`guide/index.html`](guide/index.html); production CSS tokens and primitives live in [`web/src/styles/`](../../web/src/styles/).

---

## Artistic Inspiration & Domain Purpose

Momiji draws from the **Tatsutagawa (竜田川)** woodblock print tradition—autumn maple vermilion (`紅葉`) and mineral river indigo over warm hand-made paper—applied strictly as an editorial color, typography, and tactile print grammar. Never use themed cosplay labels, archaic flavor copy, or decorative clutter in UI text.

Every token and layout rule is tuned for **long academic study sessions (30–60 minutes)** across three first-class scenes:

1. **Desktop**: Keyboard-driven active recall, typing readings, authoring course entries, and inspecting radical/phonetic (`形声`) etymology.
2. **Mobile**: One-handed review sessions between lectures and commutes.
3. **Tablet (stylus/touch)**: Guided Kanji writing practice (`Write` mode) with generous stroke-frame clearance.

---

## Locked Color Role Map & Contrast Floors (`light-dark()`)

All color tokens live in [`web/src/styles/tokens.css`](../../web/src/styles/tokens.css) using CSS `light-dark()` with `color-scheme: light dark` and `:has(> head > meta[name="color-scheme"][content="dark" | "light"])` (with `@media (prefers-color-scheme: dark)` in component overrides where needed, e.g. `ThemeToggle.css`).

**Absolute prohibitions**: Zero `#FFFFFF` or `#000000`, zero blue-tinted dark backgrounds, zero purple, and zero ochre.

### Paper & Ink Grounds

| Role | Tokens (`tokens.css`) | Warm Washi Light | Neutral Charcoal Dark | Usage |
| --- | --- | --- | --- | --- |
| Page Ground | `--color-bg` (`--washi-50` / `--sumi-950`) | `#FAF7F0` | `#141413` | Main study canvas; matte low-glare reading ground |
| Secondary Tint | `--color-surface` (`--washi-100` / `--sumi-900`) | `#F1ECE1` | `#1D1C1B` | Borderless tonal wells on `--color-bg`, static chips, disabled grounds |
| Elevated Surface | `--color-surface-elevated` (`--washi-0` / `--sumi-800`) | `#FFFDF9` | `#252422` | Kanji hero halo, form inputs, FSRS strip, carved cards, floating overlays |
| Recessed Well | `--color-surface-recessed` (`--washi-100` / `--sumi-950`) | `#F1ECE1` | `#141413` | Tonal wells (`<CopyField>`, nested info boxes) inside elevated modals/overlays |
| Hairline Border | `--color-border` (`--sumi-700` dark) | `#D7CFC0` | `#383633` | Tapered `--divider-fade` rules, static chip outlines, subtle separators |
| Strong Edge | `--color-border-strong` | `#7D7466` | `#807A70` | Interactive control edges, input rims, disabled dashed rims |
| Primary Ink | `--color-text` | `#1A1918` | `#F2EFE8` | Body copy, headings, Kanji strokes |
| Secondary / Muted Ink | `--color-text-secondary`, `--color-text-muted` | `#5A5349` | `#B5AFA4` | Captions, `<rt>` furigana, hints, interval labels |

### Semantic Accent & Status Roles

1. **Momiji Vermilion Primary (Direction A — Active Controls, Forward Commits & Selective Duotone)**:
   - Tokens: `--color-accent-fill` (`#C42824` Light / `#F06E65` Dark), `--color-accent-hover` (`#A9201C` / `#F58880`), `--color-accent` AA text (`#B3211D` / `#F06E65`), `--color-accent-on-fill` (`#FDFEFE` / `#141413`), `--color-accent-subtle` (`#FCECE9` / `#2D1B1A`), and `--icon-accent: var(--color-accent)` (`Highlight` in `@media (forced-colors: active)`).
   - **Rule**: Used for primary forward commits (`Reveal Answer` before reveal, `Save`, `Back to Review`), the Momiji leaf emblem, active navigation underlines, active filter pills, view-mode switches, stroke slider track/thumbs, selected dropdown rows, and focal accents inside selective duotone SVGs. (On solid `.btn-primary` and `.chip-phonetic`, `--icon-accent: currentColor` keeps icons monochrome.) Post-reveal, `Hide Answer` demotes to `.btn-ghost` (`primitives.css`) so the FSRS grading strip holds visual priority.

2. **Hollow Oxblood Dashed Danger & `422` Validation**:
   - Tokens: `--color-danger` (`#9E1D1A` Light / `#F58880` Dark), `--color-danger-bg` (`#FCECE9` Light / `#2D1B1A` Dark).
   - **Destructive Actions (`Delete`)**: Must remain unmistakably subordinate to Primary Vermilion. Style `.btn-danger` / `.btn-danger-ghost` with a **hollow neutral ground** (`var(--color-surface-elevated)`), **`2px dashed` Oxblood rim**, `box-shadow: none`, and an inline `trash`, `alert`, or `log-out` SVG (`packages/icons/src/trash.svg`, `alert.svg`, `log-out.svg`). Hover shifts background to `--color-danger-bg` (with solid border). Never use solid Vermilion fill for destructive buttons.
   - **API `422` Validation**: Invalid fields (`[aria-invalid="true"]`) apply a `var(--border-danger) solid` (`2px`) `--color-danger` border + `--color-danger-bg` fill, paired with `.field-error` styling (`primitives.css` / `FormField.Error`) containing inline `alert.svg` (`16×16`) and text linked via `aria-describedby`.

3. **River Prussian Indigo Secondary (Focus & Phonetic Metadata)**:
   - Tokens: `--color-indigo` / `--color-indigo-border` (`#1B365D` Light / `#6E95CC` Dark), `--color-indigo-text` (`#1B365D` Light / `#89AFE0` Dark), `--color-indigo-soft` (`#E7ECEF` Light / `#252422` Dark — neutral charcoal in Dark so zero blue background slab), `--color-focus` (`var(--color-indigo-text)`).
   - **Rule**: Reserved strictly for `2.5px` keyboard `:focus-visible` outlines (staying unmistakable even on Vermilion buttons, active controls, and error inputs) and **`Phonetic`** (`phono_semantic` / phonetic component) metadata chips & cross-filter links.

4. **Success Feedback**:
   - Tokens: `--color-success` (`#2B633C` Light / `#82C98A` Dark), `--color-success-bg` (`#EAF3EC` Light / `#19291E` Dark). Used sparingly for non-intrusive status confirmation.

5. **Entity Visual Context (`P2 · Autumn Nature` — Locked for Study Cards, Lexicon, Chips & Search)**:
   - Zero `#FFFFFF`/`#000000`, zero purple, zero pink, zero ochre—zero exceptions to `DESIGN.md` prohibitions; every text pair clears `>= 4.5:1` and every UI/border pair clears `>= 3.0:1` across Warm Washi Light and Neutral Charcoal Dark.
   - **Dark `Seal B · Bright Ink + Dark Cutout` (Locked)**: Dark-mode seals render bright ink fills (`#B5C976`, `#EE9C76`, `#7ABAE0`) with `#141413` on-seal cutouts (`tokens.css`), staying razor-sharp at `16px` without hairline rims and matching `bookmark-hanko-stamped.svg` / `bookmark-hanko-sm.svg` (`#F06E65` + `#141413`) parity.
   - **Tri-Scale Hybrid Icon Set (`packages/icons/src/`, zero `<text>`, `0°`, zero drop-shadow)**:
     - **`radical`**: Sprouting root (*radix*).
     - **`kanji`**: Pure `<path>` 4-stroke calligraphic `文`.
     - **`vocab` *(v2)***: `11°` tilted cord-free *Tanzaku* slip with a single centered stroke (`~4.3px` open bottom breathing space).
     - **`entity-*-seal-sm.svg` (`16–18px` ringless solid seals)**: `0.76` motif scale, zero dotted ring; paired with **`bookmark-hanko-sm.svg` (`0.58` scale maple leaf)** for optical parity across entities and bookmarks.
     - **`entity-*-hanko.svg` (`24–48px` full *Hanko* seals)**: `0.62` motif scale, exact `bookmark-hanko-stamped.svg` superellipse + dotted `.hanko-ring`.
     - **`entity-radical-mark.svg` & `entity-vocab-mark.svg` (bare marks)**: Rendered inside wells for characterless radicals (`k-no-char`) and empty vocab specimens.
   - **Unified `EntitySpecimen` (`xs` / `sm` / `md` / `hero`) & Unclipped Row Trailing End Seal**:
     - **`xs` (`2rem`)**: Borderless `--entity-tint` well for `KanjiStructureSection`, `originKanji`, and variant links (`1px solid CanvasText` in `forced-colors`).
     - **`sm` (`3.25rem`, `2.75rem` compact)**: Borderless `--entity-tint` well in `EntryRow` leading rails, `SpotlightDialog`, and `CollectionItemOverlayDialog`.
     - **`md` (`3.5rem`)**: Borderless in Light; whisper-quiet `color-mix(in srgb, var(--entity-border) 38%, transparent)` edge in Dark inside elevated `ScholarTile` and `MonographKanjiPreviewGrid` cards (non-Vermilion entity-scoped hover on the outer card).
     - **`hero` (`7.75rem`)**: Standalone focal specimen (`--radius-squircle`, `1px solid var(--entity-border)`, symmetric `padding: var(--space-4)`, Zen Old Mincho `clamp(2.85rem, 5vw, 3.5rem)`, no inset corner stamp by default — opt-in via `showHeroStamp={true}`). Vocab hero bounds use `min-inline-size: 7.75rem`, `min-block-size: 6.25rem`, symmetric `padding-block: 1.15rem; padding-inline: 1.5rem`, and `clamp(1.85rem, 3.6vw, 2.5rem)`.
     - **Vocabulary Specimen & Variant A2 Horizontal Ledger (Locked)**:
       - Vocab `EntitySpecimen` wells hug the headword length (`inline-size: fit-content`, `max-inline-size: 100%`) instead of forcing a fixed wide column or wrapping short words.
       - Inside `size="hero"`, vocab renders strictly the headword (no corner stamp, no stacked reading inside the card, and no duplicate reading under the card).
       - Vocab list rows use the unboxed `EntryRow` rhythm (`gap` + hover wash), showing primary glosses, reading only when distinct from `displayForm`, quiet muted `Kanji form: ...` inline for unified kana-first entries (no duplicate rows), at most 1–2 concise coarse POS chips (`Noun`, `Verb`, `Adjective`) plus JLPT, and a quiet neutral `Common` chip **only when `Common only` is OFF** (never noisy green pills on every row). The dedicated Vocabulary tab also supports switching to Grid (`ScholarTile`) view via the standard `ViewModeToggle`, matching All/Kanji/Radicals.
       - Vocab detail pages use **open scrollable editorial sections** (no tabs, matching Jisho, Wadoku, and `KanjiDetailPage`): Hero specimen + primary glosses & actions + metadata chips + **Readings & Other Forms** `.primary-readings-panel` in the hero right column (reusing eye-toggle overlay controls, no duplicate reading under the hero card) -> Numbered **Senses** with approachable learner POS labels (e.g. `ru-verb (Ichidan)`, `u-verb (Godan)`, `suru-verb`, `i-adjective`, `Transitive`/`Intransitive`, never raw JMdict codes) & reading/form restrictions -> **Constituent Kanji** chips -> **Mnemonics & Personal Notes**.
     - **Seal Placement**: Zero overlapping corner stamps on `xs`/`sm`/`md`. Mixed `EntryRow` lists (and mixed `KanjiStructureSection` / *All* tile footers) place the `16px` ringless `EntityStamp` flush at the trailing end in a reserved `1.25rem` slot with a `gap` buffer (`var(--space-2)` default, `var(--space-3)` after `.bookmark-shubun-badge` so warm coral Kanji seals stay distinct from Vermilion bookmarks). Homogeneous lists omit trailing seals.
     - **Characterless Radicals (`k-no-char`)**: Wells remain strictly `1:1` square showing bare `entity-radical-mark.svg`; the monospace `slug` surfaces cleanly in the row summary, tile caption, or hero subline (never wrapped inside the box).

   | Entity | Pigment | Tint (L / D) | Ink (L / D) | Border (L / D) | Seal (L / D) | On-Seal (L / D) |
   | --- | --- | --- | --- | --- | --- | --- |
   | **Radical** | *Matsu-Ba* Forest Olive | `#EEF2E3` / `#202517` | `#45561A` / `#B5C976` | `#60732E` / `#839649` | `#435319` / `#B5C976` | `#FAF7F0` / `#141413` |
   | **Kanji** | *Kaki* Persimmon Clay | `#F7EAE3` / `#2D1F18` | `#8A3512` / `#EE9C76` | `#A8532F` / `#BD6F4D` | `#843311` / `#EE9C76` | `#FAF7F0` / `#141413` |
   | **Vocabulary *(v2)*** | *Aizome* Slate Blue | `#E6EFF4` / `#18242C` | `#1B4D6E` / `#7ABAE0` | `#3D6E8F` / `#4F8BAE` | `#1B4D6E` / `#7ABAE0` | `#FAF7F0` / `#141413` |

### Contrast, Disabled & Forced-Colors Floors

- **WCAG 2.1 AA Minimums**: `>= 4.5:1` for all body text, captions, placeholders, and error text; `>= 3.0:1` for large headings, UI borders, icons, and focus indicators.
- **No Low-Opacity `:disabled` Washout**: `:disabled` controls MUST keep `opacity: 1`, using `--color-surface` background, `--color-text-muted` ink, `1.5px dashed var(--color-border-strong)` rim, `box-shadow: none`, `transform: none`, and `cursor: not-allowed`.
- **High Contrast / Forced Colors**: Maintain full `@media (forced-colors: active)` token overrides in `tokens.css` (`Canvas`, `CanvasText`, `ButtonFace`, `ButtonText`, `ButtonBorder`, `Highlight`, `LinkText`), plus `2.5px solid Mark` on `[aria-invalid="true"]` and `2.5px solid Highlight` on `:focus-visible`.

---

## Typography & `<ruby>` Clearance Contract

**Zero external CDNs.** All fonts are self-hosted via the **6 locked `@fontsource` packages** in `web/package.json`, imported in [`web/src/styles/fonts.css`](../../web/src/styles/fonts.css), and bundled locally by Vite into `web/dist/assets/`.

| Font Package | Weights / Styles | Token | Locked Role |
| --- | --- | --- | --- |
| `@fontsource-variable/literata` | `opsz`, `opsz-italic` | `--font-display` | Page and band headings (`h1`, `h2`, `h3`) |
| `@fontsource/atkinson-hyperlegible-next` | `400`, `500`, `600` | `--font-sans` | UI controls, labels, English/German prose (`Il1 0O` clarity) |
| `@fontsource/zen-old-mincho` | `500`, `600` | `--font-ja-display` | Hero study Kanji (`clamp(4.25rem, 7.5vw, 6rem)` single, `clamp(3.25rem, 5.8vw, 4.75rem)` compound) |
| `@fontsource/klee-one` | `400`, `600` | `--font-ja-write` | Tablet `Write` mode stroke frames & optional `手書き` script preview |
| `@fontsource/biz-udpgothic` | `400`, `700` | `--font-ja` | `<ruby>` furigana, dense multi-stroke Kanji (`鬱`, `響`), readings, example sentences |
| `@fontsource/jetbrains-mono` | `400`, `500` | `--font-mono` | FSRS intervals (`10m`, `1d`, `4d`, `7d`), hotkey pills, timestamps, code tokens (`tabular-nums`) |

### `<ruby>` Clearance Rules (`web/src/styles/base.css`)

- `ruby { ruby-position: over; line-height: 2.35; }` for standard Japanese text and readings.
- `.ruby-dense { line-height: 2.75; }` for multi-line `<ruby>` example prose and high-stroke clusters (e.g., 29-stroke `鬱`).
- `ruby rt { font-family: var(--font-ja); font-size: max(0.75rem, 0.48em); line-height: 1.2; padding-block-end: 0.22em; color: var(--color-text-secondary); }`.
- Voiced dakuten/handakuten (`゛`, `゜`) must never clip or touch Kanji top strokes or descending lines above.
- Future study-mode hidden furigana states (`[data-revealed="false"] rt`, `[data-furigana="false"] rt`, previewed in `docs/design/guide/index.html`) use `visibility: hidden` so revealing answers never shifts layout height.

---

## Shape, Control Physics & Calm Unified FSRS Strip

1. **Organic Hand-Carved Squircles & Border Tokens**:
   - Primary controls, containers, stroke frames, and floating overlays use `--radius-squircle: 18px 14px 20px 15px / 14px 18px 15px 19px`.
   - Compact pills, chips, hover rows, and icon buttons use `--radius-squircle-sm: 12px 9px 14px 10px / 10px 12px 9px 13px`.
   - Inline `<code>` and `.kbd-pill` tokens use `--radius-code: 7px 6px 8px 6px`.
   - Standardized border-width tokens in `tokens.css`: `--border-carved: 1.2px 2.2px 2.2px 1.2px`, `--border-hairline: 1px`, `--border-disabled: 1.5px`, and `--border-danger: 2px`.
   - Elevation shadow tokens: `--shadow-sm` (slider thumbs) and `--shadow-md` (floating overlays and skip-link).
2. **Option B2 — Flat-Carved Form Fields vs. Tactile Detents**:
   - **Form fields are flat-carved (`0px` detent)**: `Input`, `Textarea`, `TokenChipInput`, and `ThemedSelect` triggers carry `border-width: var(--border-carved)` on `--color-border-strong` with `box-shadow: none` so every input type aligns on the same calm baseline.
   - **Tactile detents are reserved strictly for pressable buttons & interactive tiles**: `.btn`, `.btn-secondary`, `.btn-strip`, `.fsrs-btn`, `.scholar-tile-link`, `.monograph-kanji-card`, and `<Surface variant="interactive">` carry `box-shadow: 0 2px 0 var(--detent-neutral)` (`--detent-primary` on `.btn-primary`).
   - Active press settles cleanly (`transform: scale(0.98) translateY(1px); box-shadow: none;`), suppressed under `@media (prefers-reduced-motion: reduce)`.
3. **Corner-vs-Middle Grouped Strips (`.fsrs-strip`, `.btn-strip`, `.locale-switcher-group`)**:
   - Outer ends carry `18px` outer squircle corners (`--radius-strip-outer`); inner seams carry `7px` corners (`--radius-strip-inner`) separated by `3px–4px` gaps—reading as one unified instrument rather than perforated tickets.
   - Desktop FSRS strips lay out as `repeat(4, minmax(0, 1fr))`; mobile wraps to a `2×2` grid with outer corners adjusted per quadrant.
4. **Calm Unified FSRS `1–4` Strip**:
   - All four buttons (`1 Again`, `2 Hard`, `3 Good`, `4 Easy`) share the calm neutral `var(--color-surface-elevated)` ground, `var(--border-carved)` edge, uniform `0 2px 0 var(--detent-neutral)` detent, and tabular monospace intervals. **Never** use a 4-color traffic-light / rainbow patchwork.
5. **Flat Static Metadata Chips (`0px` Elevation)**:
   - Informational badges (`.chip`, `.badge`, `.badge-muted`, `.badge-danger`, `.badge-success`, `.chip-phonetic`) sit flat on `var(--color-surface)` (or status/indigo soft tints) with `1px solid` borders, `box-shadow: none`, and `cursor: default`, making clickable vs. non-interactive unmistakable.
6. **Touch & Pointer Hitboxes**:
   - Every interactive control (buttons, `.btn-icon` `2.75rem × 2.75rem`, tabs, checkboxes via `44×44px` input hit area, locale/theme buttons, `TokenChipInput` clear button, toast close button) enforces `>= 44×44px` (`2.75rem`) minimum target size; FSRS buttons enforce `>= 56px` height.
   - Popover toasts (`<div className="toast" popover="manual">` in `web/src/ui/Toast/ToastProvider.tsx`) use the unified floating overlay recipe (`--radius-squircle`, `var(--border-carved)`, `var(--shadow-md)` without stacked detents) and dock clear of header navigation and bottom FSRS controls (moving to top-end on viewports `<= 66rem`).

---

## Surface & Card Taxonomy

Every container in Momiji maps to one of three explicit tiers (`web/src/ui/Surface/`):

1. **Tier 1 — Unboxed Folio Canvas (`--color-bg`)**:
   - Default ground for study sessions, monographs, lists, and settings sections. Organize content with generous vertical spacing and Tapered Sumi Ink `<Divider>` bands rather than wrapping whole pages in card cages.
2. **Tier 2 — Borderless Tonal Paper Well (`<Surface variant="well">`)**:
   - Quiet structural grouping (`border: none`, `box-shadow: none`, `--radius-squircle`) for callouts, metadata blocks, `AlertBanner tone="info"`, and ephemeral secret boxes.
   - Uses `--color-surface` (`#F1ECE1` / `#1D1C1B`) when sitting on `--color-bg`, and **`tone="recessed"` (`--color-surface-recessed`, `#F1ECE1` / `#141413`)** when nested inside an elevated `--color-surface-elevated` modal or overlay (e.g. `<CopyField>` inside `ModalDialog`) so Charcoal Dark preserves clear tonal separation (`#141413` well inside `#252422` dialog).
   - Under `@media (forced-colors: active)`, wells add `border: 1px solid CanvasText` so boundaries remain legible when background fills are stripped.
3. **Tier 3A — Carved Woodblock Focal Card / Tile (`<Surface variant="carved" | "interactive">`)**:
   - `--color-surface-elevated`, `--radius-squircle`, `border: solid var(--color-border-strong); border-width: var(--border-carved);` (`2px solid CanvasText` in `forced-colors`).
   - `variant="carved"` (`box-shadow: none`): standalone focal surfaces (Auth folio cards, dedicated focal callouts).
   - `variant="interactive"` (`box-shadow: 0 2px 0 var(--detent-neutral)` + press settle): clickable cards and lexicon reference tiles (`.scholar-tile-link`, `.monograph-kanji-card`).
4. **Tier 3B — Unified Floating Overlays (`ModalDialog`, `Popover`, `ThemedSelect` listbox, `Toast`)**:
   - All top-layer overlays share one recipe: `--color-surface-elevated`, `--radius-squircle`, `border: solid var(--color-border-strong); border-width: var(--border-carved);`, `box-shadow: var(--shadow-md)` (never stacked with a button detent), and `2px solid CanvasText` in `forced-colors`.
   - Separate overlay headers/footers with `--color-surface` tonal bands + padding or inset `--divider-fade` rules—never straight edge-to-edge `1px` borders hitting squircle corners.

---

## Separator & Divider Grammar

1. **Whitespace & Tonal Rhythm First**: Prefer generous spacing (`--space-5`–`--space-8`) and `<Surface variant="well">` tonal shifts over drawing lines.
2. **Zero Intra-Container Straight `1px` Lines**: Never draw straight edge-to-edge `1px` lines inside squircle containers, never stack adjacent rules (`PageHeader` + `Tabs bordered`), and never create horizontal+vertical T-junctions across columns.
3. **Interactive Lists via Gap + Hover Wash**: Separate interactive list rows (`EntryRow`, search results, `Popover.MenuItem`, settings lists) using `gap` (`--space-1` / `2px`) and `--radius-squircle-sm` hover washes (`--color-wash-hover`) rather than per-row `1px` rules.
4. **Tapered Sumi Ink `<Divider>` (`--divider-fade`)**:
   - `1.5px` height, `border: 0`, `border-radius: var(--radius-full)` (`9999px`), `background: var(--divider-fade)` (`linear-gradient(to right, transparent, var(--color-border) 12%, var(--color-border) 88%, transparent)`, switching to `CanvasText` ends in `@media (forced-colors: active)`).
   - Use `variant="section"` for open folio section transitions, `variant="inset"` (`margin-inline: var(--space-3)`) inside rounded cards/popovers (`Popover.Divider`), and `variant="subtle"` for low-emphasis breaks.

---

## Interactive Control Grammar & Surface Boundaries

### Button Taxonomy & Icon/Text Economy

| Variant | Role & Constraint | Icon / Text Rule |
| --- | --- | --- |
| `.btn-primary` | Max **1 per visible band, form, or dialog**. Primary forward commit or creation (`Reveal Answer`, `Save`, `Create`, `New Collection`, `Sign In`). | **Text-only** inside form/dialog submits; **leading `.icon-sm` (`plus`) + Text** on page-header creation CTAs. |
| `.btn-secondary` | Peer view/toolbar actions (`Edit`, `Share`, `Clone`, `Copy`, `Load more`, `Bookmark`, utility `Done`) and stateful toggles (`aria-pressed`). | **Leading `.icon-sm` + Text** in header/row action bars, copy (`copy` → `check`), and directional links (`arrow-left` leading / `arrow-right` trailing); **text-only** for `Load more`, `Done`, and inline `Add`. |
| `.btn-ghost` | Low-priority cancel, dismiss, or reset (`Cancel`, `Clear filters`, post-reveal `Hide Answer`, inline reveal). Never the sole submit CTA. | **Text-only** by default; optional leading `.icon-sm` only for state toggles (`eye` / `eye-off`). |
| `.btn-danger` / `.btn-danger-ghost` | Destructive or access-revoking actions (`Delete`, `Remove`, `Revoke`, `Clear notes`). `.btn-danger` in headers/`ConfirmDialog`; `.btn-danger-ghost` in dense rows. | **Mandatory inline `trash`, `alert`, or `log-out` `.icon-sm` + Text** (enforced in `ConfirmDialog` and admin screens). Exception: dense item rows paired with `ReorderControls` may use icon-only `trash` (`>= 44×44px` + `aria-label`). |
| `.token-suggest-btn` | Dashed additive chip strictly scoped to **inline optional-add / suggestion pills** (`+ tag`, `+ Add synonym`). Never used for standard buttons (avoids colliding with the `1.5px dashed` `:disabled` floor). | **Mandatory leading `plus` `.icon-sm` + Text.** |
| Icon-only (strict exception list) | **Only** universal chrome (`close` on dialogs/toasts/chips/search clear, `ReorderControls` grip/up/down, `ThemeToggle`, inline synonym `pencil`, reading `eye`/`eye-off`, dense row `trash` next to `ReorderControls`). Requires `>= 44×44px` hitbox + `aria-label`. Never for primary CTAs or domain verbs (`Share`, `Clone`, `Revoke`). | — |

### Selection Controls

- **`SegmentedControl` (`.btn-strip`)**: Use for **2–3 static, mutually exclusive choices** (e.g., `Deck | Course`, `Private | Published`, `User | Curator | Admin`, `1d | 7d | 30d`, `Set password | Generate reset link`). Replaces native `<input type="radio">` groups with roving-tabindex `radiogroup`/`radio` semantics for form fields or `group`/`aria-pressed` for filters.
- **Top-Layer `ThemedSelect`**: Use for **4+ choices**, dynamic/filterable lists, or option rows carrying icons/descriptions. Renders via native `popover="auto"` Top Layer + CSS Anchor Positioning (with viewport-clamped fallback) so menus never clip inside scrolling dialogs, and exposes `invalid` / `describedBy` for `422` field validation. Never ship raw OS-styled `<select>` elements.
- **`.check-row`**: Use for **independent booleans** (`>= 44×44px` hitbox), preserving the `opacity: 1` + `1.5px dashed` `:disabled` border floor and `@media (forced-colors: active)` `Highlight` checked state.

### Dialog vs. Separate Page Matrix

- **Use `ModalDialog` / `ConfirmDialog`** when: (1) preserving parent scroll, filter, or study context matters, (2) the form stays compact (`<= 6` scalar fields) or outputs an **ephemeral copy-once secret** (e.g., reset or invite links) that must never live on a bookmarkable URL, and (3) no nested modal is opened (**zero modal stacking**). Use `ModalDialog.Body` + `ModalDialog.Footer` inside `<form>` so submit/cancel controls stay sticky without scrolling below the fold.
- **Use a Dedicated Page** when: (1) the task requires multi-section authoring, embedded live search/pickers, or reorderable lists, (2) the workflow benefits from deep-linking and browser history, or (3) the form exceeds a single calm viewport.

---

## Unboxed Layout & Anti-Slop Rules

- **Unboxed Page Rhythm**: Separate study and form bands with generous vertical spacing, `<Surface variant="well">` tonal paper rhythm, and Tapered Sumi Ink `<Divider>` rules (`--divider-fade`)—never wrap everything in nested boxes-in-boxes or SaaS card grids.
- **No Arbitrary 90° Right Angles**: Never ship raw `0–6px` rectangular boxes on buttons, inputs, or content panels; adhere to squircle tokens and `>= 7px` strip seams.
- **No AI-UI Color Stripes**: Never use `border-inline-start: 4px solid ...` or top accent bars on toasts, alerts, or cards.
- **No Emoji UI Icons & Clean Geometric Duotone SVG Contract**: Always author minimal standalone `.svg` files in `packages/icons/src/*.svg` (with Clean Geometric corners `rx="1.75"`–`"2.25"` so `16px`/`18px` kanji diagrams stay square), registered in `@momiji/icons` (`packages/icons/src/index.ts`) and rendered via [`web/src/ui/Icon/Icon.tsx`](../../web/src/ui/Icon/Icon.tsx). Use selective Sumi (`currentColor`) + Momiji Vermilion (`var(--icon-accent, var(--color-accent))`) duotone where two semantic layers exist (9 structural positions, 6 Rikusho compositions, and focal UI glyphs `sliders`, `sun`, `moon`, overriding `--icon-accent: HighlightText` on active forced-color rows), keeping utility glyphs single-tone. See [`SVG_WORKFLOW_EVAL.md`](SVG_WORKFLOW_EVAL.md) for the asset workflow and scheduled evaluation spike.
- **Transparent Raster Illustrations**: Vignettes such as [`guide/illustrations/tatsutagawa-example.png`](guide/illustrations/tatsutagawa-example.png) (`513×540` RGBA) must be cleanly matted on alpha so they sit directly on Warm Washi and Charcoal Dark without opaque sticker boxes (in Dark mode, use at most a wide, soft feathered mist behind dark brushwork).
- **No Gamified Clutter**: Reject decorative sparklines, fake streak counters, glassmorphism, gradients, or neon glows.

---

## Specificity Boundary

### Locked by `DESIGN.md` & `web/src/styles/`

- All color tokens, `light-dark()` pairings, contrast floors, `:disabled` (`opacity: 1`), and `forced-colors: active` in `tokens.css`, plus `prefers-reduced-motion` rules in `web/src/styles/base.css` and `web/src/ui/Toast/Toast.css`.
- The 6 self-hosted `@fontsource` fonts (`fonts.css`) and `<ruby>` clearance rules (`base.css`).
- Squircle radii, `--border-carved`/`--border-hairline`/`--border-disabled`/`--border-danger` border tokens, `--divider-fade`, `--shadow-sm`/`--shadow-md`, Option B2 flat-carved form fields vs. tactile button/tile detents, corner-vs-middle grouped strip geometry, calm uniform FSRS `1–4` strip, flat `0px` static chips & semantic `.badge-*` variants (`.badge-muted`, `.badge-danger`, `.badge-success`), hollow dashed Oxblood danger + `422` validation styling, `>= 44×44px` hitboxes, unified floating overlays (`ModalDialog`, `Popover`, `ThemedSelect`, `Toast`), and the standalone SVG icon pipeline (`web/src/ui/Icon/Icon.tsx`).
- **Button Taxonomy, Selection Controls & Dialog Boundaries**: Shared `Button`, `ButtonLink`, and `IconButton` (`web/src/ui/Button/`, `.btn` + `.btn-icon`) enforcing role-strict variants (`.btn-primary`, `.btn-secondary`, `.btn-ghost`, `.btn-danger`/`.btn-danger-ghost`, `.token-suggest-btn`, strict icon-only exceptions); `SegmentedControl` vs. Top-Layer `ThemedSelect` vs. `.check-row` selection hierarchy; and the `<= 6`-field / copy-once secret `ModalDialog` vs. dedicated-page boundary with zero modal stacking.
- **Surfaces, Dividers, Headers, Status & Identity Primitives**:
  - `Surface` (`web/src/ui/Surface/`): 3-tier `well` (`default` / `recessed` via `--color-surface-recessed`), `carved`, and `interactive` container taxonomy.
  - `Divider` (`web/src/ui/Divider/`): Tapered Sumi Ink `section`, `inset`, and `subtle` dividers powered by `--divider-fade`.
  - `PageHeader` (`web/src/ui/PageHeader/`): Standardized back link, `.eyebrow`, title + `.heading-ja`, lead, actions, and optional tapered `divider`.
  - `AlertBanner` (`web/src/ui/AlertBanner/`): Inline `error` / `info` / `success` status banners (zero Indigo) and `extractFieldError` helper.
  - `EmptyState` (`web/src/ui/EmptyState/`): Unified editorial empty view (`FallenLeavesIllustration` support, title, description, CTA; replacing legacy `.status-card-body`).
  - `ListPagination` (`web/src/ui/ListPagination/`): Tabular summary + `.btn-secondary` load-more control.
  - `CopyField` (`web/src/ui/CopyField/`): Ephemeral copy-once secret box built on `<Surface variant="well" tone="recessed">` (zero Indigo misuse).
  - `UserIdentity` (`web/src/ui/UserIdentity/`): `<UserAvatar>` paired with display name, monospace `@username`, and optional trailing badge.
  - `EntitySpecimen` (`web/src/ui/EntitySpecimen/`) & `EntityStamp` (`web/src/ui/EntityStamp/`): Unified `xs`/`sm`/`md`/`hero` square squircle glyph wells (bare `entity-radical-mark.svg` for characterless radicals, whisper-quiet Dark `md` edge, `hero` corner full-ring *Hanko* seal) and dual-coded `sm` ringless / `hero` full-ring *Hanko* entity stamps (`bookmark-hanko-sm.svg` parity). Replaces retired `RadicalEmblem`, `.lexicon-kind-tag*`, `.bookmark-row-slug`, and `bookmark-shubun.svg`.
  - `EntryRow` (`web/src/ui/EntryRow/`) `entity` / `entitySeal` props: Optional entity scoping and unclipped trailing-end `EntityStamp` slot with bookmark buffer gap on mixed rows (homogeneous lists omit `entitySeal`; non-entity deck rows remain neutral).
- **App Shell & Navigation (`web/src/ui/AppShell/`)**: Single-row header on compact viewports (`<= 36rem` collapses display/language to a `Popover`) paired with a fixed thumb-friendly bottom bar (`<= 66rem`, `viewport-fit=cover` + `env(safe-area-inset-bottom)` + conditional `:has(.mobile-bottom-nav)` footer/scroll-padding clearance, omitted when empty) centering the flush carved Search keycap (`--border-carved`, `0 2px 0 var(--detent-neutral)`, Vermilion `search` icon) and marking active destinations with a `2.5px` Vermilion indicator pill, plus Desktop `.mode-tabs` Momiji Vermilion underline navigation and compact `Mod+K` Spotlight trigger, backed by compound `Popover` (`popover="auto"`, `Popover.MenuItem`, `Popover.Divider`).
- **Tabs (`web/src/ui/Tabs/`)**: Use shared `<Tabs>` (`.mode-tabs` / `.mode-tab` with `--radius-squircle-sm` hover and `2.5px` Vermilion active underline, `>= 44×44px` hitboxes, `--radius-squircle-sm` tabular counts, `bordered` tapered `--divider-fade` rule, and `endSlot`) for tab strips so features never hand-roll unrounded tab buttons.
- **Themed Pickers, Segmented Strips & Range Sliders (`web/src/ui/ThemedSelect/`, `web/src/ui/SegmentedControl/`, `web/src/ui/StrokeRangeSlider/`)**: Top-Layer ARIA combobox/listbox (`ThemedSelect`) with `popover="auto"`, CSS Anchor Positioning flip fallbacks, `>= 44px` option rows, flat-carved Option B2 trigger, `invalid`/`describedBy`, optional SVG icons, and Momiji Vermilion checked state; `.btn-strip` `SegmentedControl` (`>= 44×44px`); dual-thumb native range slider (`StrokeRangeSlider`) using CSP-safe CSSOM track progress, Vermilion track/thumb accents, Indigo `:focus-visible`, and separate WebKit/Firefox pseudo-element blocks.
- **Compound Form Fields & Clearable Controls (`web/src/ui/FormField/`, `web/src/ui/TokenChipInput/`)**: Shared `<FormField>` React Context wrapper (`Label`, `Input`, `Textarea`, `Group`, `Hint`, `Error`, `useFormField`) providing automatic single-`useId()` label/hint/error wiring, `aria-invalid`, `aria-describedby`, and `role="alert"` validation errors; clearable inputs/textareas render a zero-reflow `44×44px` inset `×` button (center-right for inputs, top-right for `--multiline` textareas) that restores input focus, while `TokenChipInput` (inheriting `useFormField()` when un-overridden) uses a `>= 44×44px` trailing `Clear` text button inside `.token-chip-box` to avoid duplicate `×` confusion beside per-chip `×`.
- **Interactive Reference Tiles (`web/src/features/lexicon/ScholarTile.tsx` / `shared.css`)**: Scholar Index grid tiles and monograph preview tiles accept `entity` (`data-entity`), share `var(--border-carved)` (`1.2px 2.2px 2.2px 1.2px`) and `0 2px 0 var(--detent-neutral)` detent physics, pair with `<EntitySpecimen size="md" surface="elevated" />`, and use calm entity-scoped hover instead of Vermilion.
- **Kanji Stroke Order Diagram (`web/src/features/lexicon/StrokeOrderDiagram.tsx` / `.css`)**: Progressive step-by-step wrapped `auto-fill` squircle grid (`4.75rem` desktop / `4.125rem` narrow mobile) inside `KanjiDetailPage` using `--radius-squircle-sm`, `0px` elevation (`box-shadow: none`), `cursor: default`, warm dotted `2×2` crosshair (`light-dark(var(--washi-300), var(--sumi-600))`, `1.65` stroke, `2.2 4.4` rounded dashes) inside `viewBox="-2 -2 113 113"`, Sumi prior strokes (`3.6`), Momiji Vermilion active stroke (`4.0`) + surface-haloed start dot (`r="3.4"`), zero visible step numerals (retaining `<ol>` + localized `.visually-hidden` `"Step k of N"` labels), and a right-aligned `KanjiVG` link (`--color-text-secondary`, `LinkText` in `forced-colors`, `>= 44×44px` hitbox) to `/attributions`.
- **Core Study Cards (`Variant D + P2 · Autumn Nature` — locked in `docs/design/mocks/01-study-cards/` & `03-vocab-study-cards/`, promoted to `web/src/features/study/`)**:
  - **Distraction-Free Shell & Naming**: `/study/:sessionId` mounts outside `AppShell` with a WaniKani-style topbar (`auto 1fr auto`: leading `44×44px` `Home` icon link, centered tabular progress, trailing `Typed`/`Flip` toggle, Settings `Popover`, and `(i)` Entity Legend & Shortcuts `Popover`). Ad-hoc sessions consistently use the **`Practice`** naming family (`Practice deck`, `Resume practice`, `Practice again`) and the 6 mono study icons in `packages/icons/src/` (`info`, `keyboard`, `flip-card`, `undo`, `x-circle`, `minus`).
  - **Stationary Cap + In-Place Verdict Bar (`Radical`, `Kanji`, `Vocab` Recall)**: Unified `min(100%, 48rem)` Tier 3A carved squircle card (`--radius-squircle`, `--border-carved`) with identical hero font scales and reserved vertical clearance Front vs. Back (`min-block-size: 11.25rem` desktop, `1.5rem` meta track empty on Front, zero answer `<rt>` in Front DOM). The borderless `--entity-tint` cap pairs a flat-pressed *Hanko* seal top-left with **Option A** borderless tracked prompt cue top-right (`Meaning`, `Reading`, `On'yomi`, `Kun'yomi`, `Nanori` — zero corner entity text label, zero front instructions, zero input-zone floating pill). Option B2 flat-carved inputs use unambiguous script placeholders (`ひらがな`, `カタカナ`, localized `Meaning`), solid carved neutral non-penalizing guards (distinct from dashed `:disabled`), `I don't know` leading before `Submit`/`Reveal Answer`, and `<= 560px` virtual-keyboard clearance (`390×480`). Back uses a **3-zone stack** (no 4th beige escape strip): in-place `<ruby>` / metadata cap with whisper-quiet `color-mix` `.study-cap-chip` tags → flush Moss Pine / Oxblood graded verdict bar (`Mark incorrect` inline on Correct; `Mark correct / Undo` + `+ Add synonym` on elevated `--color-surface-elevated` desk above tapered `<Divider variant="inset" />` on Wrong/Hard Diff; elevated `.study-diff-chip` with **solid** hairline `missing` border; Flip `Missed`/`Got it` in place) → 2-pane Desktop reference desk (zero duplicate readings, zero `Active:` echoes, plain-text mnemonics, `position-*.svg` Radical position chips, and **seal-less / `Parent`-free** `data-entity` reference chips opening `/lexicon/{kind}/{id}?deck=...` in a new tab; only `rikusho-phonetic.svg` appears on River Prussian Indigo phonetic chips).
  - **Mobile/Tablet-First Kanji Writing Layout**: Unified bottom thumb/stylus control bar on phones & portrait tablets (`Hint n/3`, `Undo`, `Clear` carved `.btn-secondary` tools + spatially separated `.btn-ghost` `I don't know`), `>= 28px` mobile horizontal margin + `touch-action: none` + `-webkit-touch-callout: none` (OS edge-swipe safe), `~27–28rem` portrait-tablet *genkō yōshi* canvas, orientation-based landscape 2-column split (`>= 54rem and (orientation: landscape)`) with left/right-hand column swap toggle, whisper-quiet recessed washi paper well (`inset 0 1px 3px`), smooth translucent trace-paper `Hint 3` ghost stroke (`opacity: 0.24` + start dot), bordered pending `.stroke-dot` indicators (`forced-colors` safe), and progressive KanjiVG `stroke-order-grid` on Back.
- **FSRS-6 Lessons & Reviews (`Slice 1B` — locked in `docs/design/mocks/04-srs-lessons-reviews/locked.html`)**:
  - **Home SRS Folio & Deck Configure**: Unboxed `1.55fr / 0.9fr` editorial folio (gap + hover-wash deck rows, zero straight `1px` row rules), single `.btn-primary` `Review N due` (`R`), `.btn-secondary` `Learn M ready` (`L` — launches Intro directly with no mandatory Pre-Lesson gate), quiet `Lesson picker` link, `Resume` strip, and `Today’s Ledger` `<dl>` aside. One `Configure` trigger per deck row opens a top-layer anchored `[popover="auto"]` menu (`Writing` first; revoked decks disable non-removable controls; `Un-enroll` opens `<dialog>` with `"Also suspend X unique cards"`). `All caught up` renders `momiji-fallen-leaves`; zero-deck empty state reserves the alpha-matted Tatsutagawa woodblock vignette.
  - **Optional WaniKani-Style Lesson Picker**: Grouped `--entity-tint` squircle tiles (`Radicals → Kanji → Vocab`, group `Select all`, glyph + 1-line truncated gloss + `Nf` badge, locked tiles behind `Show locked (N)` opening a prerequisite stability `<dialog>` with explicit bypass), header `Batch size` stepper (`Save as default`), sticky bottom bar (proportional entity-color facet meter + `Start lesson`, `Already know`, `Skip`, `Clear`), and Undo toast restoring both items and selection state.
  - **Shared Facet-Aware `EntryInfoTabs` (Intro & Review Back)**: Radical Intro renders all `positions[]` in neutral `.study-position-chip` badges (`position-*.svg` at `20–24px`); Kanji uses `Meaning | Reading | Strokes` + optional `Vocab` (shown only when `attachedVocab` is non-empty, skipped by `Next →` as 1-click reference); Vocab uses `Meaning | Reading` (omitting duplicate `<ruby>` lead on Review Back when the hero cap already displays furigana). `deck_note` renders once in a quiet tonal well beneath the active tab panel. Intro uses a distraction-free topbar (`Home | 1 / N + 2px hairline | Settings`), zero bottom queue rail, zero `"Ready for the quiz?"` interstitial (`Start quiz →` on final item's last tab), omits disabled `← Back` on step 1, and pairs a compact **`Guided ▾`** `[popover="auto"]` trace selector (`Guided` / `Ghost` / `Free`) with dots-only progress (`<= 14` strokes; `1 / N` for `> 14`). Review Back `Strokes` defaults to the 8-panel KanjiVG strip with an in-place **`Practice strokes` ↔ `Stroke order`** toggle.
  - **Review Verdict Split-Commit Bar & New Mono Icons**: Extends the 3-zone stack (`Stationary Option A Cap → Flush Tonal Verdict Bar → Desk`, zero straight `1px` inner borders) with a carved split button pairing primary Vermilion **`Next card ↵`** (dashed neutral while locked during Mistake Delay) and neutral **`Tune ▾`** (`T`, top-layer anchored `[popover="auto"]` menu with `1–4` hotkeys active while open, `Easy` disabled/`capped` on `writing-misses`, never bypassing Mistake Delay; opt-in `show_grade_tuning` expands the inline 4-button `.fsrs-strip`). Flip Back renders 2 equal neutral buttons (or 4 when `flip_four_buttons` is enabled). Escape hatches (`Mark incorrect` inline on Correct; `Mark correct / Undo` atop Desk on Wrong beside dashed `+ Add personal synonym`) share symmetric calm ghost styling + `undo` icon with zero underline. Promoted 4 Momiji-native mono UI icons (`play`, `pause`, `skip-forward`, `unlock` matching `lock.svg` geometry) in `packages/icons/src/` and `web/src/ui/Icon/Icon.tsx`.

### Free for Feature Slices to Design

Feature slices under `web/src/features/<feature>/` design their own screen layouts and domain workflows on top of the locked tokens and primitives (running the [Design Loop](../../.agents/skills/design-loop/SKILL.md) before designing new UI screens, components, or visual tokens, and pairing `.agents/skills/impeccable` `craft-floor`, `critique`, `audit`, and `polish` hooks for frontend mocks and UI reviews):

- Screen-level `Reveal Answer` progression, recall cues, and IME-safe (`isComposing` / `keyCode === 229`) shortcut orchestration.
- Editorial course lists, radical lookup filters, and instructor authoring forms.
- Custom Kanji writing practice (`<kanji-stroke-pad>` / `perfect-freehand` pointer/stylus stroke capture, guide crosshairs, undo/reset controls).
