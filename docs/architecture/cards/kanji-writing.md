# Card Spec: Kanji Writing / Stroke Order

> **Status:** Evolving — Core v1.  
> See [CARD_DESIGN.md](../CARD_DESIGN.md) for shared principles, platform layout, and auto-grading escape hatches.

---

## Generation Rule
- Generated whenever KanjiVG stroke data exists in `kanji_strokes`.
- If a kanji lacks stroke data, falls back cleanly to a freehand self-grade canvas.

---

## Front (Prompt)
- **Hidden kanji glyph** (production task: cue → draw kanji).
- **Disambiguation cue:** Shows Active Meaning(s) **and** Active Reading(s) so near-synonyms (e.g., `見` vs. `観` vs. `視`) remain unambiguous.
- **Progressive on-demand hints** (revealed one step at a time when requested):
  1. Stroke count
  2. Component names (in Radical/Kanji color context)
  3. Faint translucent vermilion trace-paper preview of the next stroke (`opacity: 0.24`) + start dot directly on the canvas (no redundant text pill)

---

## Input & Evaluation
- **Real-time KanjiVG stroke-by-stroke validation:** Checks stroke order, direction, and approximate shape/position against canonical KanjiVG paths as each stroke is drawn.
- **Immediate corrective feedback:** Wrong strokes bounce immediately instead of reinforcing bad motor memory. Repeated misses on the same stroke briefly flash a faint ghost guide for that stroke.
- **Platform notes (Mobile/Tablet-First):**
  - **Smartphone (`390×844`):** Unified bottom thumb control bar below the canvas (`Hint n/3`, `Undo`, `Clear` grouped; `I don't know` spatially separated), `>= 28px` horizontal edge clearance + `touch-action: none` so horizontal strokes never trigger OS back-swipe gestures.
  - **Tablet Portrait (`820×1180`):** Generous *genkō yōshi*-sized square canvas (`~27–28rem`) inside a whisper-quiet recessed washi paper well (`inset 0 1px 3px`) with unified bottom stylus controls and `-webkit-touch-callout: none`.
  - **Tablet Landscape (`>= 54rem and (orientation: landscape)`) & Desktop:** Zero-scroll 2-column split (cue + hints + controls beside canvas) with a left/right-hand layout swap toggle; easily toggled off per session when practicing without a stylus.
- **Escape hatches:**
  - Pre-submit **`I don't know`**: reveals the kanji and stroke order diagram as missed.
  - Post-wrong **`Mark correct / Undo`**: overrides a strict path rejection.
  - Post-right **`Mark incorrect`**: overrides a lucky or overly aided completion (e.g., after revealing ghost hints).

---

## Back (Reveal)
- Completed kanji glyph in *Persimmon Clay* context + flat *Hanko* stamp.
- Progressive step-by-step **stroke-order diagram** (`KanjiVG`).
- Unified-height component breakdown (Radical/Kanji color context; River Indigo `rikusho-phonetic.svg` for phonetic source kanji) and resolved plain-text mnemonics (rich formatting planned later).
