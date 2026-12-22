# Vocabulary Study Cards (`vocab_reading`, `vocab_meaning`) — Design Loop Notes

> **Status:** **Locked & Promoted** — **Variant D (`variant-d.html`, Stationary Cap + In-Place Verdict Bar)** is locked and promoted into `web/src/features/study/` (with `design-critic`'s P1/P2 fixes and the seal-less / `Parent`-free chip rules applied).
>
> Built directly on Momiji's locked `P2 · Autumn Nature` tokens (`web/src/styles/tokens.css`), production `packages/icons/src/*.svg` marks (`entity-vocab-hanko.svg`, `entity-kanji-hanko.svg`, `entity-kanji-seal-sm.svg`, `entity-radical-seal-sm.svg`, `home.svg`), and self-hosted `@fontsource` typography. Open [`index.html`](index.html) to switch live across variants (`A`, `B`, `C`, `D`, `Compare B/C/D`), words (including a unified Kanji `On'yomi` parity preview `明`), facets, states (`Front`, `Right`, `Wrong`, `Hard Diff`, `Flip Back`, `Done`), modes, viewports, and Light/Dark themes.

---

## 1. Locked Refinement Rules Incorporated in Variant D

1. **Option A — Quiet Borderless Prompt Cue Top-Right of the Tonal Cap (Unified Kanji + Vocab)**:
   - Top-left of the entity tonal cap carries the flat-pressed *Hanko* entity stamp (`entity-vocab-hanko` / `entity-kanji-hanko`).
   - Top-right of the tonal cap carries quiet, borderless tracked type in `--entity-ink` (`Reading`, `Meaning`, `On'yomi`, `Kun'yomi` — zero pill box/border, zero entity noun repetition).
   - Removes the floating `[ Reading ]` / `[ Meaning ]` pill from the input zone completely, reclaiming ~34px of vertical clearance on `390×480` Phone + Keyboard viewports.
2. **Zero Duplicate Readings & Zero Redundant `Active:` Echoes**:
   - On Vocab backs, `<ruby>` furigana inside the tonal cap **is** the primary reading — zero plain-kana repeat underneath and zero separate "Active reading" block. An `Also: …` line appears only when `readings.length > 1`.
   - Beneath numbered `Active Senses`, the redundant `Active: …` echo line is omitted whenever it merely repeats sense glosses; only non-redundant `Deck synonyms: …` are shown when present (e.g., `学生` → `Deck synonyms: college student`).
   - On Kanji `On'yomi` backs (`明`), the stationary *Kaki* Persimmon Clay cap keeps the pure glyph anchored while active readings (`メイ`, `ミョウ`) appear cleanly once in the reference desk below.
3. **Stationary Hero Cap + In-Place Graded Verdict Bar (WaniKani / Bunpro Rhythm)**:
   - **Zero hero teleport**: The tonal cap stays anchored at the top of the card across both Front and Back. On Vocab Back, the headword reveals `<ruby>` furigana (`line-height: 2.35`, Aizome-tinted `<rt>`, zero dakuten clipping) + quiet learner POS chips in place.
   - **In-Place Flush Graded Answer Bar (3-Zone Stack in Phase 2)**: Directly below the cap, the answer zone transforms in place into a full-width flush Moss Pine (`--color-success-bg` / `--color-success`) or Oxblood (`--color-danger-bg` / `--color-danger`) band showing `✓` / `✗` + learner's typed answer (plus `Close match` when typo-tolerated, or elevated per-item `✓`/`✗`/`−` diff chips in Hard mode with a solid `missing` border) and primary Momiji Vermilion `Next →` trailing. Phase 2 collapses the mock's 4th beige escape strip into 3 zones (`Mark incorrect` inline on Correct; `Mark correct / Undo` + `+ Add "…" as deck synonym` on `--color-surface-elevated` above a tapered `<Divider variant="inset" />` on Wrong / Hard Diff).
   - **Flip Self-Grade**: In Flip mode (`back-flip`), the cap reveals `<ruby>` + POS in place while the bar directly underneath holds **`Missed`** (`.btn-secondary`) and **`Got it`** (`.btn-primary`) right where `I don't know` and `Reveal Answer` sat on the Front.
4. **Real Backend `VocabKanjiChipRefDTO` Parity & Seal-Less / `Parent`-Free Chips**:
   - Constituent Kanji chips (`data-entity="kanji"`, *Kaki* Persimmon Clay) render strictly `{ character, primaryMeaning }` using color context only — **zero inline entity seal icons** and **zero `Parent` badge** (only `rikusho-phonetic.svg` is permitted on phonetic kanji component chips), opening `/lexicon/kanji/{id}?deck=...` in a new tab.

---

## 2. Four Vocab Back Architectures — Comparison & Trade-Offs

| Variant | File | Back Architecture | Best Strength | Main Trade-Off |
| --- | --- | --- | --- | --- |
| **A · 2-Pane Desk** | [variant-a.html](variant-a.html) | Compact headword-hugging Aizome mini-specimen + boxed verdict/escape header above a 2-pane desktop desk (`<ruby>` Reading + Active Senses left; Constituent Kanji + Notes right). | Structural sibling to earlier `01-study-cards/variant-d.html`. | Duplicates the headword (mini-specimen + `<ruby>`), pushing Mnemonic near the fold on `390×844` mobile; boxed verdict banner pushes the headword sideways. |
| **B · Integrated `<ruby>` Cap** | [variant-b.html](variant-b.html) | Boxed Verdict/Escape header at top → full-width Aizome `<ruby>` tonal cap → 2-column Senses \| Constituent Kanji + Notes desk. | Eliminates headword duplication and fits cleanly on desktop & mobile. | Putting the Verdict band *above* the Aizome cap teleports the hero ~140px downward on reveal. |
| **C · Single-Column Sheet** | [variant-c.html](variant-c.html) | Narrower `42rem` single-column editorial sheet (boxed Verdict header → `<ruby>` hero line + inline POS → tapered Sumi divider → Senses → Kanji rail → Recessed Notes). | Calmest book-measure reading rhythm, lowest pigment footprint, 1:1 mobile/desktop flow. | Still shifts the hero down below the Verdict band on reveal; taller on `1280×900` desktop for 5-kanji compounds with Hard Diff + Notes. |
| **D · Stationary Cap + In-Place Verdict Bar *(Locked & Promoted)*** | [variant-d.html](variant-d.html) | **Top stationary tonal cap** (flat *Hanko* top-left + borderless tracked cue top-right + in-place `<ruby>` reveal & POS) → **flush in-place Verdict / Flip Self-Grade bar** → **2-column Reference Desk** (Senses \| seal-less, `Parent`-free `VocabKanjiChipRefDTO` Kanji chips + Recessed Notes). Unified for both Vocab and Kanji (`明` `On'yomi`). | **Zero hero teleport** on reveal, **zero duplicate readings or `Active:` echoes**, **zero boxed alert chrome**, ~34px extra Phone+KB clearance on Front, seamless Flip self-grade placement, and exact Kanji + Vocab card parity. | Mock expanded `34rem` → `60rem` on desktop; Phase 2 locks one unified `48rem` width + identical hero scales Front vs. Back. |

---

## 3. Realistic Dataset Coverage

All 6 fixtures (5 vocabulary + 1 Kanji parity preview) exercise real pedagogical and typographic edge cases (zero Lorem Ipsum):

1. **`学生` (`がくせい`, `student`)** — Short 2-char compound, `Noun`, parent kanji `生`, extra `Deck synonyms: college student`.
2. **`生まれる` (`うまれる`, `to be born` / `to come into being`)** — Multi-sense `ru-verb (Ichidan)` + `Intransitive`, `<ruby>生<rt>う</rt></ruby>まれる`, parent kanji `生`.
3. **`今日` (`きょう`, `today`)** — Whole-span jukujikun `<ruby>今日<rt>きょう</rt></ruby>` (`ruby-align: center`), `Jukujikun` chip, `EN fallback` canonical mnemonic badge.
4. **`自動販売機` (`じどうはんばいき`, `vending machine`)** — 5-char compound with voiced dakuten (`じ`, `ど`, `ば`), 5 interactive Kaki Persimmon Clay kanji chips (`機` marked `Parent` in the static mock; dropped in Phase 2), single-line headword scaling on `390px` mobile.
5. **`ありがとう` (`thank you`, `Expression`)** — Pure-kana entry: `vocab_reading` disabled (`vocab_meaning` only), zero `<ruby>`, zero Constituent Kanji block.
6. **`明` (`メイ・ミョウ`, `Bright, Light`)** — Kanji `On'yomi` parity card in *Kaki* Persimmon Clay (`data-entity="kanji"`) with `entity-kanji-hanko`, borderless top-right `On'yomi` cue, and *Matsu-Ba* Forest Olive radical chips (`日 Sun`, `月 Moon`).

---

## 4. WCAG 2.1 Contrast & Headless Chromium Verification

All colors come verbatim from locked `web/src/styles/tokens.css` (`P2 · Autumn Nature` + Warm Washi Light / Neutral Charcoal Dark):

| Pair | Light Mode | Dark Mode | Standard |
| --- | --- | --- | --- |
| Vocab Aizome ink on tint (`#1B4D6E` / `#E6EFF4`, `#7ABAE0` / `#18242C`) — Cap, borderless cue & `<ruby>`/`<rt>` | **7.64:1** | **7.89:1** | AAA (`>= 7.0:1`) |
| Kanji Kaki ink on tint (`#8A3512` / `#F7EAE3`, `#EE9C76` / `#2D1F18`) — Kanji cap, cue & Kanji chips | **7.21:1** | **7.46:1** | AAA (`>= 7.0:1`) |
| Moss Pine verdict ink on fill (`#2B633C` / `#EAF3EC`, `#82C98A` / `#19291E`) — Flush Correct bar | **6.65:1** | **8.05:1** | AA+ / AAA |
| Oxblood verdict ink on fill (`#9E1D1A` / `#FCECE9`, `#F58880` / `#2D1B1A`) — Flush Missed bar | **6.62:1** | **6.83:1** | AA+ |
| Primary ink on recessed well (`#1A1918` / `#F1ECE1`, `#F2EFE8` / `#141413`) — Mnemonic & Notes | **14.99:1** | **16.21:1** | AAA |
| Vocab *Hanko* seal cutout (`#FAF7F0` / `#1B4D6E`, `#141413` / `#7ABAE0`) | **8.44:1** | **9.31:1** | AAA |

### Headless Chromium Audit (`Google Chrome for Testing 149`, 23 total captures)
- **Horizontal overflow**: `0` across `1280×900`, `390×844`, and `390×480`.
- **Touch targets**: `0` interactive elements under `44×44px` (`smallHitboxes: []`, `clippedControls: []`).
- **Fonts & Console**: `0` broken `@fontsource` faces, `0` JS/console exceptions.
- **Phone + Keyboard (`390×480`)**: Variant D Front (including Hard-mode multi-chip input + `Add` button) fits comfortably inside `480px` height with zero floating cue pill overhead (`cardFitsViewportHeight: true`).
- **Modern Web Guidance**: `@supports (position-area: block-end)` gated Top-Layer `popover="auto"` anchor positioning with fixed fallback, `color-scheme` + `light-dark()`, `:has(ruby)` optical seal alignment, and `@media (forced-colors: active)` + `prefers-reduced-motion` safety.

---

## 5. Locked Decision & Phase 2 Promotion Notes

**Variant D (`variant-d.html`, Stationary Cap + In-Place Verdict Bar)** is **locked and promoted** into `web/src/features/study/` for both **Vocabulary (`vocab_reading`, `vocab_meaning`)** and **Kanji / Radical recall cards**:
- Eliminates vertical hero jump on submit/reveal and unifies the prompt cue cleanly into the top-right corner of the entity tonal cap (zero pill clutter, maximum Phone+KB room).
- Eliminates every redundant reading repeat and `Active:` echo while preserving crisp `<ruby>` dakuten clearance (`line-height: 2.35`), calm Moss Pine / Oxblood graded feedback, bidirectional escape hatches, Flip self-grade parity, and exact `VocabKanjiChipRefDTO` structure.

### `design-critic` P1/P2 Fixes Rolled into Phase 2 (`web/src/features/study/` & `packages/icons/`)
- **P1 #1 (3-Zone Stack)**: Removed the 4th beige escape strip — `Mark incorrect` sits inline left of `Next →` on Correct; `Mark correct / Undo` + `+ Add synonym` sit on `--color-surface-elevated` above a tapered `<Divider variant="inset" />` on Wrong / Hard Diff.
- **P1 #2 (True Stationary Cap Physics)**: Locked unified `min(100%, 48rem)` desktop card width across Front & Back (front input centered at `30rem`), identical hero font scales Front vs. Back, and reserved vertical clearance (`min-block-size: 11.25rem`, empty `1.5rem` meta track on Front, zero answer `<rt>` in Front DOM).
- **P1 #3 (Mobile Verdict Density)**: Removed forced `inline-size: 100%` on mobile `Next →` so `flex-wrap` + `margin-inline-start: auto` keeps single-row layout whenever space allows, bringing the mnemonic above the fold on `390×844`.
- **P1 #4 (Cap Chip Restraint)**: Styled `.study-cap-chip` with `color-mix(in srgb, var(--entity-ink) 8%, transparent)` and `42%` border so metadata never masquerades as clickable buttons or clashes in Dark mode.
- **P1 #5 (Hard-Diff Chip Clarity)**: Lifted `.study-diff-chip` onto `--color-surface-elevated` and switched `[data-diff="missing"]` to a **solid** hairline `var(--color-border-strong)` border so dashed rims remain exclusive to `.token-suggest-btn` and `:disabled`.
- **P1 #6 (Script Placeholders)**: Replaced ambiguous `かな` / generic `Answer` placeholders with `ひらがな`, `カタカナ`, and localized `Meaning`.
- **P2 Refinements**: Widened `packages/icons/src/flip-card.svg` arrowhead-to-axis gap for crisp `16px` Dark-mode legibility (`6bd01f9`); added single-Kanji `0.35rem` top optical padding and `·` reading separators; bumped Hard-mode chip box `row-gap` to `0.75rem`; switched `.study-topbar` to `auto 1fr auto` (compact icon-only toggle `<= 24rem`); and added `padding-inline: 0.12em` on `<ruby> rt` for long mobile compounds.
- **Seal-less / `Parent`-free Reference Chips**: Constituent kanji and component chips use `data-entity` color context only (`{ character, primaryMeaning }`), with **zero inline entity seal icons** and **zero `Parent` badge**; only `rikusho-phonetic.svg` is rendered on phonetic kanji component chips.
