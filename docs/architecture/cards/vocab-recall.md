# Card Spec: Vocabulary Recall (`vocab_reading`, `vocab_meaning`)

> **Status:** Draft / Exploratory — visual layouts (especially card **backs**) are **not yet locked**; run a dedicated card design loop before building study card UI (audio, pitch accent, and verb conjugation deferred).  
> See [CARD_DESIGN.md](../CARD_DESIGN.md) for shared principles, platform layout, and auto-grading escape hatches.

---

## Card Split & Generation Rules

To preserve the Minimum Information Principle and match Momiji's Kanji card template, each vocabulary item generates up to **two independent recall cards**:

| Card Type | Generation Rule | Retrieval Target |
| --- | --- | --- |
| **`vocab_reading`** | Only if `displayForm` contains **≥ 1 kanji** AND ≥ 1 active vocab reading exists in the effective overlay. **Automatically skipped** for pure-kana words (e.g., `ありがとう`) and `usually_kana` forms whose displayed headword already reveals the reading. | Recall active kana reading(s) of the word |
| **`vocab_meaning`** | Only if ≥ 1 active sense gloss, canonical meaning, or overlay synonym exists in the effective locale (with deck locale fallback). | Recall word meaning(s) in active locale or synonym |

> [!NOTE]
> Because `vocab_reading` tests a *word* rather than an isolated character, readings use **Hiragana** (or **Katakana** for katakana words/loans) without `On` / `Kun` labels or okurigana dot notation (e.g., `生まれる` → `うまれる`, `学生` → `がくせい`, `一生` → `いっしょう`).

---

## Front (Prompt)

Both cards reuse the calm carved-sheet recall layout (`Tier 3A`) scoped to **`data-entity="vocab"` (*Aizome* Slate Blue + flat *Hanko* entity stamp)**:
- Borderless `--entity-tint` tonal cap with flat-pressed `entity-vocab-hanko.svg` stamp (zero redundant corner `"Vocabulary"` text label and zero front instructions).
- Headword (`displayForm`) rendered in Zen Old Mincho (`clamp(2.4rem, 5vw, 3.6rem)` for short words, scaling down cleanly for 4+ character compounds without awkward mid-word wraps).
- Flat-carved Option B2 answer input anchored below the cap:
  - **`vocab_reading`**: Subtle quiet **`Reading`** pill at the input zone (omitted on `vocab_meaning` or replaced with quiet **`Meaning`** cue). Romaji auto-converts to **Hiragana** (accepting Katakana for katakana readings); native OS IME works directly.
  - **`vocab_meaning`**: Same strictness settings as `kanji_meaning` (`Any 1` Default / `All active, count shown` Strict / `All active, count hidden` Hard with explicit soft-keyboard **`Add`** button).
- Auto-focus on mount; pre-submit **`I don't know`** leading before primary **`Submit`** / **`Reveal Answer`**.

---

## Input & Evaluation

- **`vocab_reading`**:
  - **Exact kana match** against the word's active vocab reading(s) (no fuzzy typo tolerance on kana).
  - If multiple active readings exist (rare; e.g., overlay-enabled alternate reading), `Count shown` defaults to accepting any valid active reading or showing `N` slots according to session strictness.
  - **Non-penalizing input guards** (shake + hint, never mark wrong):
    - Submitting Latin romaji that did not finish converting, or invalid non-kana characters.
    - Entering a duplicate reading in multi-item input (`"already entered"`).
- **`vocab_meaning`**:
  - Case-insensitive, whitespace/punctuation-normalized match against active sense glosses and overlay synonyms (same lenient typo tolerance as `kanji_meaning`).
  - **Escape hatches**: Pre-submit `I don't know`; post-wrong `Mark correct / Undo` (with 1-tap synonym addition to the active context: deck active locale when editable, or personal `user_overlays` in future Lexicon study); post-right `Mark incorrect`.

---

## Back (Reveal)

Full-width tonal verdict/escape band above a clean 2-pane Desktop reference desk (stacked cleanly on mobile):
1. **Furigana Reading Hero**:
   - Headword rendered with exact **`<ruby>` furigana segments** powered by **`JmdictFurigana`** (e.g., `<ruby>生<rt>う</rt></ruby>まれる`, `<ruby>学<rt>がく</rt></ruby><ruby>生<rt>せい</rt></ruby>`), preserving `DESIGN.md` `<ruby>` clearance (`line-height: 2.35`, dakuten never clipped).
   - Multi-kanji irregular/jukujikun spans display cleanly across the span (`<ruby>今日<rt>きょう</rt></ruby>`).
2. **Active Senses & Learner-Friendly POS**:
   - Numbered active senses using approachable learner labels (e.g., `Noun`, `ru-verb (Ichidan)`, `u-verb (Godan)`, `i-adjective`, `Transitive` / `Intransitive`), never raw JMdict XML codes.
3. **Constituent Kanji Chips**:
   - Interactive chips scoped to **`data-entity="kanji"` (*Kaki* Persimmon Clay)** linking to each constituent kanji (keeping `?deck=` context when studying from a deck), noting which kanji is the **parent attachment** when the vocab is attached under a kanji in the deck.
4. **Resolved Mnemonic & Deck Note**:
   - Plain text in Core ad-hoc study (rich inline formatting planned later).
   - **Deck study**: `Deck[active] → Deck[primary] → Deck[other enabled] → Canonical[active] → Canonical[primary] → Canonical[en]` (showing a locale badge on fallback).
   - **Lexicon study**: `User → Canonical`.

---

## Deferred Follow-Ups

- **Word audio playback & pitch accent diagrams**: Scoped to a dedicated media/phonetics slice once audio assets and pitch-accent data are integrated.
- **Verb conjugation acceptance (`ます`-form) & conjugation drills**: Requires the shared JMdict-backed conjugator in `packages/core`.
- **Vocab-based kanji reading cloze**: Optional future card variant asking for a single target kanji's reading *inside* a word context.
