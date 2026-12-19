# Card Spec: Full-Kanji Decomposition

> **Status:** Planned — v1.5 (requires KanjiVG `<g kvg:element>` stroke-group sync).  
> See [CARD_DESIGN.md](../CARD_DESIGN.md) for shared principles, platform layout, and auto-grading escape hatches.

---

## Purpose
Unlike [Radical Naming](radical-naming.md) (which tests a *single* radical), Full-Kanji Decomposition tests a learner's mastery of a **kanji's complete component structure**—identifying and naming every radical inside it.

---

## Prerequisites & Generation Rule
- Requires KanjiVG `<g kvg:element="...">` stroke-group metadata alongside `kanji_strokes` (with fallback handling where KRADFILE and KanjiVG decompositions differ).
- Generated for a kanji whose components are known/included in the deck.

---

## Front (Prompt)
- Full kanji glyph rendered in the **Kanji color context**.
- Interactive stroke/region selection: the learner selects each radical region inside the kanji and types its name until all required radicals are cleared.

---

## Input & Evaluation
- Uses the same naming matcher, normalization, and light typo tolerance as [Radical Naming](radical-naming.md) for each component.
- Supports bidirectional escape hatches (`I don't know`, `Mark correct / Undo`, `Mark incorrect`).

---

## Back (Reveal)
- Full color-coded component breakdown (Radical/Kanji color context, highlighting `Phonetic` `形声` components).
- Links to each component radical/kanji and resolved mnemonic.
