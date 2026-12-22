# Card Spec: Kanji Reading (`On'yomi`, `Kun'yomi`, `Nanori`)

> **Status:** Evolving — Core v1.  
> See [CARD_DESIGN.md](../CARD_DESIGN.md) for shared principles, platform layout, and auto-grading escape hatches.

---

## Reading-Type Split & Generation Rules

To respect the Minimum Information Principle and enforce unambiguous script cues, readings are split into **separate cards by reading type**:

| Card | Generation Rule | Required Script |
| --- | --- | --- |
| **`On'yomi`** | Only if ≥ 1 active `on` reading in effective overlay | **Katakana only** |
| **`Kun'yomi`** | Only if ≥ 1 active `kun` reading in effective overlay | **Hiragana only** |
| **`Nanori`** | Only if a deck overlay explicitly activates `nanori` readings | **Hiragana only** |

---

## Front (Prompt)
- Kanji glyph rendered in the **Kanji color context (*Persimmon Clay*) + flat *Hanko* stamp** (zero redundant `"Kanji"` corner text label and zero `"type in katakana"` instructional copy).
- Subtle, quiet reading-type pill (**`On`** / **`Kun`** / **`Nanori`**) anchored right at the reading input zone—never a large banner above the glyph.
- **Reading count setting:**
  - **Default (`Count shown`):** Displays **`N` input slots** corresponding to the `N` deck-active readings of that type (answerable in any order).
  - **Hard (`Count hidden`):** Open multi-item chip input with an explicit soft-keyboard **`Add`** button and **no count shown** (answerable in any order). Implies hidden okurigana on `Kun'yomi`, since showing okurigana rows would leak the count.
- **Kun'yomi okurigana cue setting** (applies when reading count is shown):
  - **Default (Guided):** Okurigana is displayed beside each slot (e.g., `[ ___ ] べる`).
  - **Strict (Hidden):** Blank slots with no okurigana cue and non-leaking `"…"` placeholders.

---

## Input & Evaluation

- **Built-in romaji → kana conversion + native OS IME:**
  - On `On'yomi` cards, romaji auto-converts to **Katakana**.
  - On `Kun'yomi` / `Nanori` cards, romaji auto-converts to **Hiragana**.
  - Input layer remains decoupled so a future custom non-IME Japanese input method plugs in without altering grading logic.
- **Exact kana match:** No fuzzy typo tolerance on kana readings.
- **Hard mode (`Count hidden`) evaluation:** Graded **strictly on submit** with no pre-submit "missing N" hint (since hinting leaks the count). Fails immediately if any active reading is missing or an invalid one is added, showing a per-item `✓` / `✗` diff on the back.
- **Non-penalizing input guards (shake + hint, never mark wrong):**
  - Typing Hiragana on an `On'yomi` card prompts for **Katakana**.
  - Typing Katakana on a `Kun'yomi` card prompts for **Hiragana**.
  - Omitting the `.` stem/okurigana separator in Strict `Kun'yomi` mode prompts for the boundary (e.g., `た.べる`).
  - Entering the same reading twice in multi-item input triggers an `"already entered"` hint.
- **Kun'yomi okurigana evaluation:**
  - **Default (Guided):** Accept stem (`た`) or full word (`たべる`).
  - **Strict (Hidden) / Hard (`Count hidden`):** Require explicit `.` boundary (`た.べる`) whenever okurigana exists.
- **Escape hatches:** Pre-submit `I don't know`; post-wrong `Mark correct / Undo` (including premature submit in Hard mode); post-right `Mark incorrect`.

---

## Back (Reveal)
- Grading verdict (with per-item `✓` / `✗` / `○` diff in Hard mode).
- **Active readings only** of that type (`On'yomi` in Katakana; `Kun'yomi` showing stem/okurigana boundary, e.g., `た・べる`); inactive dictionary readings are omitted from study card backs.
- Always-present reading mnemonic (plain text in Core v1; rich inline formatting planned later):
  - **Deck study:** Personal `user_overlays.reading_mnemonic` displays by default when set (with a quiet toggle to switch to the deck/canonical mnemonic whenever one exists). When unset, shows the resolved reference mnemonic with `Add yours`, or a bare `+ Add mnemonic` trigger: `Deck[active] → Deck[primary] → Deck[other enabled] → Canonical[active] → Canonical[primary] → Canonical[en]` (showing a locale badge on fallback). `Deck note` renders separately below.
  - **Lexicon study:** `User → Canonical`.
- On `On'yomi` cards, highlight **`Phonetic` (`形声`)** source-kanji chips directly in **River Prussian Indigo with `rikusho-phonetic.svg`** at unified `2.75rem` height.

---

## Deferred to v2 (Vocabulary & Conjugation Boundary)
- **Verb conjugation (`ます`-form, etc.):** Deferred until Vocabulary/JMDict exists, because reliable conjugation requires POS/verb-group metadata (`v1` ichidan vs. `v5` godan) that isolated `kanji_readings` do not carry (e.g., `帰.る` vs. `見.る`). Once v2 lands, a shared conjugator in `packages/core` can power both study acceptance and conjugation drills.
- **Audio & pitch accent diagrams:** Lexical pitch accent belongs to words rather than isolated kanji readings and is therefore scoped to Vocabulary (v2) and future example-word chips.
- **Vocab-based kanji reading mode:** Planned as an additional study mode once Vocabulary decks exist, complementing isolated `On'yomi` / `Kun'yomi` cards for course decks.
