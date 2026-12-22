# Card Spec: Kanji Writing / Stroke Order

> **Status:** Evolving — Core v1.  
> See [CARD_DESIGN.md](../CARD_DESIGN.md) for shared principles, platform layout, and auto-grading escape hatches.

---

## Generation Rule
- Generated whenever KanjiVG stroke data exists in `kanji_strokes`.
- Kanji without KanjiVG stroke paths are skipped during session generation (freehand self-grade fallback deferred).

---

## Front (Prompt)
- **Hidden kanji glyph & stroke count** (production task: cue → draw kanji; stroke dots, `accepted / total` counter, and stroke-index live-region announcements stay hidden until Hint Step 1 is requested so recall is never leaked).
- **Disambiguation cue:** Shows Active Meaning(s) **and** Active Reading(s) so near-synonyms (e.g., `見` vs. `観` vs. `視`) remain unambiguous.
- **Progressive on-demand hints** (revealed one step at a time when requested; `components` step omitted when a kanji has no components):
  1. Stroke count
  2. Component names (in Radical/Kanji color context, never spoiling the target glyph)
  3. Faint translucent vermilion trace-paper preview of the next stroke (`opacity: 0.24`) + start dot directly on the canvas (no redundant text pill)
- **Flip modality:** Shows meanings + formatted readings cue (`On`/`Kun`/`Nanori`, Katakana/Hiragana preserved) with a short recall prompt, `I don't know`, and `Reveal answer`.
- **Focus Canvas (drawing front):** Icon-only maximize/minimize toggle (`F` to toggle, `Esc` to exit) expands the writing stage into a fixed viewport overlay hiding the topbar against accidental palm/stylus taps. Disengages automatically on reveal while persisting the preference for the next writing card.

---

## Input & Evaluation
- **Real-time KanjiVG stroke-by-stroke validation:** Checks stroke order, direction, and approximate shape/position against canonical KanjiVG paths as each stroke is drawn.
- **Immediate corrective feedback:** Wrong strokes bounce immediately instead of reinforcing bad motor memory. Repeated misses on the same stroke briefly flash a faint ghost guide for that stroke.
- **Platform notes (Mobile/Tablet-First):**
  - **Smartphone (`390×844`):** Unified bottom thumb control bar below the canvas (`Hint n/3`, `Undo`, `Clear` grouped; `I don't know` spatially separated), `>= 28px` horizontal edge clearance + `touch-action: none` so horizontal strokes never trigger OS back-swipe gestures.
  - **Tablet Portrait (`820×1180`):** Generous *genkō yōshi*-sized square canvas (`~27–28rem`) inside a whisper-quiet recessed washi paper well (`inset 0 1px 3px`) with unified bottom stylus controls and `-webkit-touch-callout: none`.
  - **Tablet Landscape (`>= 54rem and (orientation: landscape)`) & Desktop:** Zero-scroll 2-column split (cue + hints + controls beside canvas) with a left/right-hand layout swap toggle; easily toggled off per session when practicing without a stylus.
- **Strict unassisted grading:** Any requested hint or auto-ghost activation latches the attempt as `assisted` (sticky across `Undo` and `Clear`) and grades completion as `incorrect`, still reversible via `Mark correct / Undo`. Unassisted completions grade `correct` (displaying a quiet miss-count badge when `totalMisses > 0`).
- **Escape hatches:**
  - Pre-submit **`I don't know`**: reveals the kanji and stroke order diagram as missed.
  - Post-wrong **`Mark correct / Undo`**: overrides an assisted completion or strict path rejection.
  - Post-right **`Mark incorrect`**: overrides a lucky or shaky completion.

---

## Back (Reveal)
- Completed kanji glyph in *Persimmon Clay* context + flat *Hanko* stamp + metadata chips (`JLPT`, `Joyo`, stroke count).
- Progressive step-by-step **stroke-order diagram** (`KanjiVG`) wrapped in the expandable **`Write`** practice well (`Try` / `Guided` / `Trace`, collapsed by default, with local icon-only Focus Canvas) so learners can re-drill missed kanji before advancing without altering the settled verdict.
- Active meanings & readings (`On`/`Kun`/`Nanori`), unified-height component breakdown (Radical/Kanji color context; River Indigo `rikusho-phonetic.svg` for phonetic source kanji), editable personal meaning mnemonic overlay (`user_overlays`), and `Deck note` if present.
