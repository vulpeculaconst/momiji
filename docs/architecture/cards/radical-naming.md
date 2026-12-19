# Card Spec: Radical Naming

> **Status:** Evolving — Core v1 (Isolated) · v1.5 (In-Kanji Highlighted Radical).  
> See [CARD_DESIGN.md](../CARD_DESIGN.md) for shared principles, platform layout, and auto-grading escape hatches.

---

## 1. Isolated Radical Naming (Core v1)

- **Entity:** `radical` (`lexicon_entries.kind = 'radical'`).
- **Generation rule:** Generated for every radical in the active deck (subject to deck-authoring equivalence in [LEARNING_MODEL.md](../LEARNING_MODEL.md)).

### Front (Prompt)
- Radical glyph rendered in the **Radical color context (*Forest Olive*) + flat *Hanko* stamp** (zero redundant `"Radical"` corner text label; entity legend lives in the on-demand `(i)` popover).
- Zero name, position, or mnemonic hints.
- Single auto-focused text input with minimal `"Name"` placeholder (or Flip button when Flip modality is selected).

### Input & Evaluation
- **Accepted answers:** Localized canonical name (`en` or `de`, matching the active study locale) or any deck/user synonym.
- **Normalization:** Case-insensitive, trimmed, collapsed internal whitespace.
- **Typo tolerance:** Light tolerance (e.g., 1-character edit distance on words of ≥ 5 letters), flagging close matches subtly without failing.
- **Escape hatches:** Pre-submit `I don't know`; post-wrong `Mark correct / Undo`; post-right `Mark incorrect`.

### Back (Reveal)
- Grading verdict.
- Canonical localized radical name (plus synonyms if present).
- Resolved mnemonic (plain text in Core v1; rich inline formatting planned later) in precedence order: personal (`user_overlays`) → deck (`collection_items`) → canonical (`radical_translations`).
- Structural position(s) (`hen`, `tsukuri`, `kanmuri`, `ashi`, `tare`, `nyou`, `kamae`, `standalone`) paired with the matching **`position-*.svg` diagram icon**.
- `originKanji` link when present (e.g., `氵 ← 水`).

---

## 2. In-Kanji Highlighted Radical (v1.5)

- **Purpose:** Train recognizing radicals in compressed, real-world shapes (`hen`, `kanmuri`, etc.) inside actual kanji rather than only in isolation.
- **Dependency:** Requires extending KanjiVG sync to persist `<g kvg:element="...">` stroke-group mappings alongside `kanji_strokes`, with a clean fallback when KRADFILE and KanjiVG decompositions differ.

### Front (Prompt)
- A kanji from the deck rendered with **one target radical's strokes highlighted** in the Radical color context.
- Zero name or position hints.

### Input, Evaluation & Back
- Same naming matcher, typo tolerance, and bidirectional override controls as Isolated Radical Naming.
- Back reveals the same radical details as Isolated Radical Naming **plus** a link to the host kanji.
