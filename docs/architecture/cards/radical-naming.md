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
- Single auto-focused text input with minimal `"Radical name"` placeholder (or Flip button when Flip modality is selected).

### Input & Evaluation
- **Accepted answers:** Localized canonical name (matching the active study locale, with fallback when empty) or any context synonym (deck synonym in deck study; personal synonym in Lexicon study).
- **Normalization:** Case-insensitive, trimmed, collapsed internal whitespace.
- **Typo tolerance:** Light tolerance (e.g., 1-character edit distance on words of ≥ 5 letters), flagging close matches subtly without failing.
- **Escape hatches:** Pre-submit `I don't know`; post-wrong `Mark correct / Undo`; post-right `Mark incorrect`.

### Back (Reveal)
- Grading verdict + escape hatches (including one-tap `+ Add synonym` saving to personal `user_overlays`).
- Canonical localized radical name, read-only `Deck synonyms` (when distinct from base names), and live inline personal synonyms (`user_overlays`).
- Quiet cap chips on Back: stroke count, optional Kangxi `#`, and optional Japanese name.
- Resolved mnemonic (plain text in Core v1; rich inline formatting planned later) with live inline personal `meaningMnemonic` editing (`user_overlays`), plus read-only `Deck note` if present:
  - **Deck study:** `Deck[active] → Deck[primary] → Deck[other enabled] → Canonical[active] → Canonical[primary] → Canonical[en]` (showing a locale badge on fallback).
  - **Lexicon study:** `User (user_overlays) → Canonical (radical_translations)`.
- Structural position(s) (`hen`, `tsukuri`, `kanmuri`, `ashi`, `tare`, `nyou`, `kamae`, `standalone`) paired with the matching **`position-*.svg` diagram icon**.
- Clickable `originKanji` chip (`data-entity="kanji"`, opening `/lexicon/kanji/{entryId}?deck=...` in a new tab) when present.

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
