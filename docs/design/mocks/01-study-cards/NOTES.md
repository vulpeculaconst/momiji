# Core v1 Study Cards — Design Loop Notes

> **Status: Locked — Variant D (Hybrid) + `P2 · Autumn Nature` (awaiting implementation slice + mandatory SVG verification loop).**
>
> Promoted decisions live in [`docs/design/DESIGN.md`](../../DESIGN.md), [`docs/architecture/CARD_DESIGN.md`](../../../architecture/CARD_DESIGN.md), and `docs/architecture/cards/*.md`. Retain this directory as reference until implementation promotes tokens & SVGs into `web/` / `packages/icons/` (Design Loop Step 5), then prune.

---

## 1. Proven-System Inspirations & Variant Map

Each variant defines **one unified recall-card template** (shared by `Radical Naming`, `Kanji Meaning`, and `Kanji Reading`) plus **one distinct drawing-canvas layout** for `Kanji Writing`.

| Variant | File | Primary Inspiration | Composition | Best Strength | Main Trade-Off |
| --- | --- | --- | --- | --- | --- |
| **A · Unboxed Folio** | [variant-a.html](variant-a.html) | **JPDB.io** + **Anki JPMN** + **Kanji Study** | Warm Washi / Charcoal Dark page canvas with a mineral-tinted carved specimen box; Back expands vertically into a 2-column monograph; Writing uses a 2-column cue + square canvas split on desktop/tablet-landscape. | Calmest for 60-minute reading; zero visual fatigue; matches Momiji's existing Tier 1 unboxed folio grammar 1:1. | Softest peripheral entity signal compared to full-bleed color stages. |
| **B · Carved Study Sheet** | [variant-b.html](variant-b.html) | **MaruMori** + **Skritter** + **Bunpro** | Centered Tier 3A carved squircle card with soft mineral tonal header cap; Back widens into a **2-pane desktop study desk** (recall left / reference right); Writing stacks a prompt ribbon, large square canvas with stroke dots, and grouped `.btn-strip` tool dock. | Best desktop zero-scroll Back layout; crisp tactile card object; Skritter-clean centered stylus workspace. | Feels slightly more bounded/card-boxed than Variant A on open desktop canvases. |
| **C · Immersion Stage** | [variant-c.html](variant-c.html) | **WaniKani** + **Ringotan** | Edge-to-edge full-bleed deep mineral pigment hero stage (`AAA >= 7.3:1` ink) with minimal floating session bar, tonal Cue Strip, stark answer well below, and expandable Item Info folio; Writing uses a compact full-bleed cue band over an open paper canvas. | Instant `<100ms` peripheral Radical vs. Kanji recognition; strongest active-recall focus; beloved WaniKani rhythm without rainbow clutter. | Boldest departure from Momiji's quiet Warm Washi canvas; larger pigment field on dark monitors (mitigated with muted dark mineral stages). |

---

## 2. Principled Entity Color System (Tatsutagawa Mineral Triad)

### Why NOT Blindly Copy WaniKani?
WaniKani uses electric Cyan (`#00AAFF`), hot Magenta (`#FF00AA`), and saturated Purple (`#AA00FF`). Those work on stark white surfaces, but they clash sharply with Momiji's **Warm Washi (`#FAF7F0`) / Charcoal Dark (`#141413`)** study surfaces, fatigue the eye during 30–60 minute academic sessions, and collide with Momiji's semantic hues:
- **Momiji Vermilion** (`#C42824` / `#F06E65`) — primary forward commit (`Submit` / `Next`)
- **Oxblood Danger** (`#9E1D1A` / `#F58880`) — `Missed` verdict & `422` validation
- **Moss Pine Success** (`#2B633C` / `#82C98A`) — `Correct` verdict
- **River Prussian Indigo** (`#1B365D` / `#6E95CC` / `#89AFE0`) — `:focus-visible` outlines & `Phonetic 形声` chips

### Chosen Mineral Triad (Hue-Separated, Low-Glare, Dual-Coded with Emblems)

| Entity | Pigment | Light Tint / Ink / Border | Dark Tint / Ink / Border | Variant C Stage (Light / Dark) | Emblem (placeholder SVG) |
| --- | --- | --- | --- | --- | --- |
| **Radical** | *Asagi* Mineral Teal (`~184°`) | `#E4F1F0` / `#135C58` / `#2A7E78` | `#192726` / `#70CFC8` / `#4BA39C` | `#155B57` / `#163836` | 4-quadrant building block |
| **Kanji** | *Ume* Crimson-Plum (`~348°`) | `#F8EAEF` / `#8A1E3A` / `#A8405A` | `#2B1B20` / `#F28FA6` / `#C7647D` | `#841D38` / `#3A1923` | Framed single glyph |
| **Vocabulary (v2)** | *Shikon* Mineral Violet (`~270°`) | `#EFEAF6` / `#553478` / `#76549C` | `#251E2F` / `#C3A6EB` / `#9376BA` | `#4F3170` / `#2A1F38` | Linked pair |

### Verified WCAG 2.1 Contrast Ratios (`0` failures across 58 checks)

- **Radical (*Asagi* Teal)**:
  - Light: ink on tint `6.72:1`, ink on `#FAF7F0` `7.27:1`, border on `#FAF7F0` `4.51:1`, stage ink `#FAF7F0` on `#155B57` `7.36:1`, muted stage `#CFE6E4` `6.04:1`.
  - Dark: ink on tint `8.42:1`, ink on `#141413` `10.05:1`, border on `#141413` `6.16:1`, stage ink `#F2EFE8` on `#163836` `11.06:1`, muted stage `#A8CCC9` `7.35:1`.
- **Kanji (*Ume* Crimson-Plum)**:
  - Light: ink on tint `7.74:1`, ink on `#FAF7F0` `8.43:1`, border on `#FAF7F0` `5.54:1`, stage ink `#FAF7F0` on `#841D38` `8.87:1`, muted stage `#F0CED6` `6.55:1`.
  - Dark: ink on tint `7.23:1`, ink on `#141413` `8.12:1`, border on `#141413` `4.87:1`, stage ink `#F2EFE8` on `#3A1923` `13.61:1`, muted stage `#DFB5BF` `8.56:1`.
- **Vocabulary (*Shikon* Mineral Violet — proposed narrow exception)**:
  - Light: ink on tint `8.27:1`, ink on `#FAF7F0` `9.13:1`, border on `#FAF7F0` `5.58:1`, stage ink `#FAF7F0` on `#4F3170` `9.79:1`.
  - Dark: ink on tint `7.64:1`, ink on `#141413` `8.76:1`, border on `#141413` `4.86:1`, stage ink `#F2EFE8` on `#2A1F38` `13.53:1`.
- **Vocabulary Fallback — *Walnut* (if keeping `DESIGN.md`'s "zero purple" rule strictly absolute)**:
  - Already exists in `web/src/styles/tokens.css` as `.user-avatar[data-tone="walnut"]`:
  - Light: `#5C3D22` on `#F1EAE2` `8.21:1`, border `#825A37` on `#FAF7F0` `5.66:1`, stage `#FAF7F0` on `#5C3D22` `9.15:1`.
  - Dark: `#D9B38C` on `#2A241E` `7.87:1`, border `#A6825F` on `#141413` `5.25:1`, stage `#F2EFE8` on `#3B2C1E` `11.69:1`.

### Learner-Overhead Justification for Proposing *Shikon* (vs. *Walnut*)
1. *Ume* (cool rose-crimson) vs. *Asagi* (mineral teal) vs. *Shikon* (mineral violet) give **three clearly separated hue quadrants** (~184°, ~270°, ~348°) that stay distinct from Momiji Vermilion (~2°), Moss Pine (~138°), and River Prussian Indigo (~215°).
2. *Walnut* brown sits perceptually close to muted Sumi/Washi warm grays (`#5A5349` / `#7D7466`), reducing peripheral entity-recognition speed in mixed Radical + Kanji + Vocabulary review queues and risking confusion with neutral chrome.
3. Because **Shikon** is a historical Japanese botanical dye (lithospermum root) rendered at muted mineral saturation—never neon SaaS purple—it fits the Tatsutagawa woodblock palette while giving Vocabulary instant peripheral separation.

*(Decision question for Step 4: adopt Shikon as a narrow documented exception to `DESIGN.md`'s "zero purple" rule, or keep the rule absolute with Walnut?)*

---

## 3. Minimal Fronts & Full Backs Contract

- **No redundant corner `"Kanji"` / `"Radical"` text labels** on fronts: entity color context + subtle geometric emblem + `aria-label` carry identity without noise. The **`(i)` Info Popover** exposes the full Entity Legend and keyboard shortcuts on demand.
- **No instructional copy on fronts** (no `"type in katakana"`, `"press Enter"`, or `"leave blank"`): only minimal cues (`Meaning`, `On'yomi`, `Kun'yomi`, or clean empty cue on Radical Naming).
- **Non-penalizing input guards** (`Use Katakana`, `Add '.' before okurigana`, `Already entered`) use calm neutral dashed framing—never danger-red error styling and never River Indigo (reserved for focus & `Phonetic 形声`).
- **All escape hatches mocked**: pre-submit `I don't know`, post-wrong `Mark correct / Undo`, Meaning one-tap `+ Add "sound" as personal synonym`, Hard-mode per-item `✓`/`✗`/`○` diff, and post-right `Mark incorrect`.
- **Virtual-keyboard clearance**: every variant includes an explicit `@media (max-height: 560px)` layout so glyph, cue, input, and actions remain visible inside `390×480` above the soft keyboard.

---

## 4. Mobile & Tablet-First Kanji Writing / Stroke Order Ergonomics

Because **Kanji Writing** is primarily practiced on **tablets (stylus/touch)** and **smartphones (finger/thumb)**—not desktop mice—the Writing layouts across all three variants prioritize touch/stylus ergonomics directly:

1. **Unified Bottom Thumb/Stylus Control Bar (`< 54rem`)**: On smartphones (`390×844`) and portrait tablets (`820×1180`), all four controls (`Hint n/3`, `Undo`, `Clear`, `I don't know`) sit *below* the drawing canvas. Learners never reach across wet ink or block the prompt with their drawing hand.
2. **OS Edge-Swipe Margin Clearance**: On smartphones, `.write-canvas-frame` enforces `min(calc(100% - 0.5rem), 22rem, 48dvb)` alongside outer horizontal padding (`touch-action: none`) so left-to-right horizontal strokes (`一`, `横`) never accidentally trigger browser Back navigation.
3. **Tablet Portrait *Genkō Yōshi* Sizing (`820×1180`)**: Scales the canvas cleanly up to `~27–28rem` (`432–448px`)—close to real Japanese practice grid paper—for relaxed wrist-supported Apple Pencil / stylus strokes.
4. **Tablet Landscape Zero-Scroll Split (`1024×768`)**: Variants A and B reflow into side-by-side cue/canvas panes (zero vertical scroll), and Variant C compresses its *Ume* upper cue band (`min-block-size: 6.25rem`) so the full Ringotan open-paper canvas and bottom controls fit inside `768px` height. *(Future slice enhancement: a left-handed mirror toggle flipping the cue/canvas columns on landscape tablets.)*
5. **Calligraphy Trace-Paper Ghost Stroke (`Hint 3`)**: Uses a smooth translucent vermilion trace (`opacity: 0.24`, continuous stroke) plus a crisp start dot (`r="3.8"`) rather than a noisy beaded dash—and drops the redundant `"Next stroke preview"` text pill so the canvas itself carries the cue.
6. **9-Step KanjiVG Back Legibility**: Reuses `StrokeOrderDiagram.css` (`minmax(min(100%, 4.125rem), 1fr)` on narrow phones → 2 clean rows for `秋`, `4.75rem+` on tablets/desktop).

---

## 5. Variant D (Hybrid) vs. Variant E (Hangaki Woodblock + Momiji *Hanko* Stamps)

Added to test whether leaning harder into physical woodblock craft (*koma-waku* frames, *kento* notches, *yamazakura*/*sumi* drawing slab, and `bookmark-hanko-stamped.svg` entity seals) elevates Momiji or crosses into distracting novelty during 30–60 minute sessions:

| Ingredient | Verdict | Why |
| --- | --- | --- |
| **Momiji *Hanko* Entity Stamps** (`bookmark-hanko-stamped.svg` family) | **Keep** *(flatten: remove drop-shadow, `0°` or `-1°` tilt)* | Unmistakably Momiji—replaces wireframe placeholders with authentic seal craft at zero extra text cost; reuse inside the `(i)` legend popover. |
| **Organic squircle + *koma-waku* / *kento* marks** | **Dial back / Skip** | Keep locked `--radius-squircle` (`18px 14px 20px 15px`) and `--border-carved` (`1.2px 2.2px 2.2px 1.2px`); skip double inset frames and *kento* corner ticks (crowd mobile Keyboard view and add edge clutter). |
| ***Hangaki* woodgrain Recall card + nested cartouche** | **Skip** *(keep D's tonal cap)* | Woodblock *prints* belong on smooth washi paper, not striped raw wood; nested bordered cartouche breaks Momiji's anti-box rule. |
| **3D carved woodblock drawing slab + gouge shadows** | **Skip** *(optional subtle `inset` paper well)* | Hard `6px–9px` bottom slab makes a static drawing pad look clickable (Option B2 inversion), adds SVG filter cost during live drawing, and lowers ghost-stroke legibility vs. clean `#FFFDF9`/`#252422`. |

**Recommended "Best-of-Both" Lock-In:** **90% Variant D** (clean tonal cap, full-width verdict band, orientation-based Writing split, separated `I don't know`, Hard-mode `Add` button) **+ flat-pressed Momiji *Hanko* entity stamps from Variant E** (with an optional whisper-quiet `inset 0 1px 3px` drawing well).
