# Card Spec: Kanji Meaning

> **Status:** Evolving — Core v1.  
> See [CARD_DESIGN.md](../CARD_DESIGN.md) for shared principles, platform layout, and auto-grading escape hatches.

---

## Generation Rule
- Generated for a kanji whenever it has **≥ 1 active meaning** in the active context's effective overlay (`Base → Deck` for deck study; `Base → User` for Lexicon study, honoring `selected_only` / `all_except_hidden` rules) or context synonym in the active study locale (any enabled deck locale, falling back to `primaryLocale → en` only when the active locale has zero canonical meanings and zero deck synonyms).

---

## Front (Prompt)
- Kanji glyph rendered in the **Kanji color context (*Persimmon Clay*) + flat *Hanko* stamp** (zero redundant `"Kanji"` corner text label or loud `"Meaning"` banner above the glyph).
- Zero meaning, reading, or component hints.
- Auto-focused text input with minimal `"Meaning"` placeholder (1 input in Default mode; `N` slots in Strict mode; open multi-item chip input with an explicit soft-keyboard **`Add`** button and no count shown in Hard mode).

---

## Input & Evaluation

| Mode | Rule |
| --- | --- |
| **Default (`Any 1`)** | Accept **any 1** active meaning (active locale) or context synonym (deck synonym in deck study; personal synonym in Lexicon study). |
| **Strict (`All active, count shown`)** | Require **all** deck-active meanings (`N` slots shown, accepted in any order). |
| **Hard (`All active, count hidden`)** | Open multi-item input with no count shown. Graded **strictly on submit** (no pre-submit "missing N" hint, since that leaks the count): fails immediately if any active meaning is missing or an invalid one is added, displaying a per-item `✓` / `✗` diff on the back. |

- **Normalization:** Case-insensitive, trimmed, collapsed internal whitespace, punctuation-insensitive.
- **Duplicate guard:** Entering the same meaning twice in multi-item input triggers a non-penalizing `"already entered"` hint.
- **Typo tolerance:** Light tolerance (e.g., 1-character edit distance on words of ≥ 5 letters), flagging close matches subtly without failing.
- **Escape hatches:**
  - Pre-submit **`I don't know`**: reveals back immediately as missed.
  - Post-wrong **`Mark correct / Undo`**: overrides rejection (including premature submit in Hard mode), plus a one-tap synonym action saving into the learner's personal `user_overlays` on every deck (never mutating deck author content).
  - Post-right **`Mark incorrect`**: overrides an accidental pass or overly generous match.

---

## Back (Reveal)
- Grading verdict (with per-item `✓` / `✗` / `○` diff in Hard mode).
- **Active meanings only** in the study locale (with primary meaning(s) highlighted); inactive dictionary meanings are omitted from study card backs to keep focus on what was configured for the card. Read-only `Deck synonyms:` remain plain muted text; **Your synonyms** (`user_overlays`) are always inline-editable below meanings on every deck without inflating Strict/Hard required counts.
- Always-present meaning mnemonic (plain text in Core v1; rich inline formatting planned later):
  - **Deck study:** Personal `user_overlays.meaning_mnemonic` displays by default when set (with a quiet toggle to switch to the deck/canonical mnemonic whenever one exists). When unset, shows the resolved reference mnemonic with `Add yours`, or a bare `+ Add mnemonic` trigger: `Deck[active] → Deck[primary] → Deck[other enabled] → Canonical[active] → Canonical[primary] → Canonical[en]` (showing a locale badge whenever the resolved mnemonic locale differs from the active study locale). `Deck note` renders separately below so editing never hides or mixes with author notes.
  - **Lexicon study:** `User → Canonical`.
- Clickable **Component chips** at unified `2.75rem` height in their respective Radical/Kanji color context; **`Phonetic` (`形声`)** components render directly in **River Prussian Indigo with `rikusho-phonetic.svg`**, showing the phonetic source kanji (e.g., `郷 Village`) rather than a detached sound pill.
