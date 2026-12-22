# Card & Ad-Hoc Learning Design Specification

> **Status: Evolving — initial v1 design, open to refinement.**
>
> These specifications define *what cards exist*, *what is on each card*, *how answers are evaluated*, and *how ad-hoc deck practice flows* before SRS scheduling (`internal/study`) is built. Expect details to evolve as we build, test, and study with real decks.

For product thesis, deck equivalence, and cross-deck scheduling concepts, see [LEARNING_MODEL.md](LEARNING_MODEL.md). For locked visual tokens and layout grammar, see [DESIGN.md](../design/DESIGN.md).

---

## 1. Core Principles

1. **Minimum Information Principle (Atomicity):** Each card tests one clear retrieval target rather than bundling meaning, all *on'yomi*, all *kun'yomi*, and writing into a single pass/fail prompt.
2. **Zero-Overhead Entity Visual Context (`P2 · Autumn Nature`):** Every entity kind (`Radical` *Matsu-Ba* Forest Olive, `Kanji` *Kaki* Persimmon Clay, and reserved `Vocabulary` *Aizome* Slate Blue) carries an unmistakable, consistent **color context + flat-pressed Momiji *Hanko* entity stamp** (`bookmark-hanko-stamped.svg` geometry; `0°`, zero drop-shadow) everywhere it appears (study cards, component chips, deck rows, and search). Redundant corner `"Kanji"`/`"Radical"` text labels are omitted on card fronts; an on-demand `(i)` `popover="auto"` info legend explains the color & stamp system. *(Mandatory gate: run the full SVG workflow loop in [SVG_WORKFLOW_EVAL.md](../design/SVG_WORKFLOW_EVAL.md) before promoting final entity stamp SVGs to `packages/icons/src/`.)*
3. **Script-Explicit Reading Recall:** `On'yomi` is strictly **Katakana** and `Kun'yomi` is strictly **Hiragana** so learners always encode which reading system a pronunciation belongs to.
4. **Auto-Grading with Bidirectional Escape Hatches:** Typed active recall and stroke-by-stroke writing avoid the *illusion of competence* and eliminate subjective 4-button grading overhead, while `"I don't know"`, `"Mark correct / Undo"`, and `"Mark incorrect"` keep grading truthful.
5. **Overlay Fidelity & Additive Personal Recall Aids:** Deck study cards resolve `Base → Deck` (`collection_items` overlays in the deck's active locale, with explicit locale fallback for mnemonics and empty-locale meanings). On top of that immutable deck layer, deck study overlays strictly **two additive personal fields** from `user_overlays` (`synonyms` and `meaningMnemonic`/`readingMnemonic`), editable inline on every card back across owned, shared, and subscribed decks without ever mutating deck author content. Reading rules, custom readings, meaning selection rules, bookmarks, tags, and private `personal_note` remain strictly excluded from decks. Future ad-hoc Lexicon study resolves `Base → User` (`user_overlays`) only.

---

## 2. Entity Scope (v1 vs. Reserved v2)

| Entity | v1 (Ad-Hoc Study) | Reserved for v2 (Vocabulary & Drills) |
| --- | --- | --- |
| **Radical** | First-class (`lexicon_entries.kind = 'radical'`). Isolated Naming in core v1; In-Kanji Highlighted Radical in v1.5 once KanjiVG stroke groups are synced. | — |
| **Kanji** | First-class (`lexicon_entries.kind = 'kanji'`). Meaning, On'yomi, Kun'yomi, and Writing/Stroke Order in core v1; Full-Kanji Decomposition in v1.5 once KanjiVG stroke groups are synced. | Optional inline example-word chips on card backs. |
| **Vocabulary** | **Draft for Ad-Hoc Study (`vocab_meaning`, `vocab_reading`)** — *Aizome* Slate Blue + Vocab *Hanko* stamp (card backs not yet visually locked; dedicated card design loop before UI build). `vocab_reading` is skipped automatically for pure-kana / `usually_kana` words where the headword already reveals the reading. | Word audio, **pitch accent diagrams**, and a JMdict-backed **verb conjugation engine** (`packages/core`) for `ます`-form acceptance and future conjugation drills. |

> [!NOTE]
> **Audio & Pitch Accent:** Because lexical pitch accent is a property of *words* rather than isolated kanji characters, audio playback and pitch accent diagrams are scoped to Vocabulary (v2) and future example-word chips on Kanji backs.

---

## 3. Card Taxonomy (Progressive Disclosure)

Each card type has its own focused specification under `docs/architecture/cards/`. Read only the card spec relevant to your task.

```mermaid
flowchart LR
    R["Radical (Color Context A + Emblem)"] --> R1["Radical Naming (Core v1)"]
    R --> R2["In-Kanji Highlighted Radical (v1.5)"]

    K["Kanji (Color Context B + Emblem)"] --> K1["Meaning (Core v1)"]
    K --> K2["On'yomi · Katakana (Core v1)"]
    K --> K3["Kun'yomi · Hiragana (Core v1)"]
    K --> K4["Writing · Stroke Order (Core v1)"]
    K --> K5["Full-Kanji Decomposition (v1.5)"]

    V["Vocabulary (Color Context C + Emblem)"] --> V1["Meaning (Ad-Hoc Active)"]
    V --> V2["Reading · Kana (Ad-Hoc Active)"]
    V -.-> V3["Audio + Pitch + Conjugation (v2.x)"]
```

| Card Spec | Entity | Status | Retrieval Target |
| --- | --- | --- | --- |
| [cards/radical-naming.md](cards/radical-naming.md) | Radical | Core v1 (Isolated) · v1.5 (In-Kanji Highlight) | Recall radical name (`en`/`de` or synonym), standalone or highlighted inside a kanji |
| [cards/kanji-meaning.md](cards/kanji-meaning.md) | Kanji | Core v1 | Recall kanji meaning(s) in active locale or synonym |
| [cards/kanji-reading.md](cards/kanji-reading.md) | Kanji | Core v1 | Recall `On'yomi` (Katakana), `Kun'yomi` (Hiragana), or deck-activated `Nanori` |
| [cards/kanji-writing.md](cards/kanji-writing.md) | Kanji | Core v1 | Draw kanji stroke-by-stroke from meaning + reading cue via KanjiVG validation (with Flip mode & Focus Canvas) |
| [cards/kanji-decomposition.md](cards/kanji-decomposition.md) | Kanji | v1.5 (requires KanjiVG stroke groups) | Select and name every component radical inside a kanji |
| [cards/vocab-recall.md](cards/vocab-recall.md) | Vocabulary | Active (Ad-Hoc) · Audio/Pitch/Conjugation later | Recall word meaning(s) or kana reading (skips reading when headword has no kanji) |

---

## 4. Input Ergonomics, Dual-Platform Layout & Auto-Grading

### Primary & Optional Modalities
- **Unified Recall Card Template:** `Radical Naming`, `Kanji Meaning`, and `Kanji Reading` share one calm carved-sheet recall layout (tonal entity cap + flat *Hanko* stamp + Zen Old Mincho glyph + flat-carved Option B2 input area). Minimal fronts omit corner entity text labels and instructional copy; only reading cards show a subtle **`On`** / **`Kun`** pill anchored right at the input zone.
- **Active-Only Backs & Plain-Text Mnemonics (Core v1):** Card backs show active meanings/readings only (no collapsed inactive dictionary clutter on study cards) and treat mnemonics as plain text for Core v1 (rich inline formatting is a planned future slice).
- **Primary modality:** Typed active recall for Radical Naming, Kanji Meaning, and Kanji Reading cards, with an explicit soft-keyboard **`Add`** button inside Hard-mode multi-item inputs alongside `Enter`/chip entry.
- **Optional toggle:** Flip / Self-Grade mode (handy for one-handed mobile commuting).
- **Writing cards (Mobile/Tablet-First):** Generated only when KanjiVG stroke data exists (freehand self-grade fallback deferred). Supports both stroke-by-stroke drawing with strict unassisted grading (any hint or auto-ghost assistance grades incorrect, reversible via override) and Flip / Self-Grade mode. Drawing fronts show a unified bottom thumb/stylus control bar (`Hint n/N`, `Undo`, `Clear` grouped; `I don't know` spatially separated), `>= 28px` phone edge clearance + `touch-action: none` (OS edge-swipe safe), `~27–28rem` portrait-tablet *genkō yōshi* canvas, orientation-based landscape 2-column split with left/right-hand swap toggle, and an icon-only **Focus Canvas** toggle (`F` / `Esc`) that disengages automatically on reveal while keeping the preference persisted.

### First-Class Desktop *and* Smartphone/Tablet
- **Auto-focus input** on card mount across both desktop and mobile/tablet.
- **Desktop:** Full keyboard-driven workflow on a generous folio canvas — never cramped or visually compromised by mobile-only layout constraints.
- **Smartphone & Tablet:** Layouts explicitly account for the **virtual keyboard overlay**, keeping the hero glyph, prompt cue, answer input, and primary action bar visible above the keyboard viewport (plus generous touch/stylus clearance for Writing mode).
- **Decoupled input layer:** Answer grading stays cleanly separated from the input widget so a future **custom non-IME Japanese input method** (separate slice) plugs in without rewriting card grading logic.

### Auto-Grading & Bidirectional Escape Hatches
| Control | When Shown | Effect |
| --- | --- | --- |
| **`I don't know`** | Pre-submit | Immediately reveals the card back and records the card as missed (no dummy text required). |
| **`Mark correct / Undo`** | Post-wrong reveal | Overrides an auto-grader rejection (e.g., mobile fat-finger, valid unlisted phrasing, or assisted writing completion). On Radical Naming and Meaning cards, offers one-tap synonym addition saving strictly to the learner's personal `user_overlays` (works on every deck without mutating deck content). |
| **`Mark incorrect`** | Post-right reveal | Overrides an accidental pass (e.g., lucky guess or overly generous typo tolerance) and marks the card missed. |
| **Non-penalizing input guards** | On submit | Wrong kana script (Hiragana on `On'yomi`, Katakana on `Kun'yomi`), missing `.` boundary in strict okurigana mode, or duplicate entry in multi-item input ("already entered") shakes/hints without counting as a wrong answer. |

---

## 5. Ad-Hoc Deck Study Flow (Pre-SRS)

To let learners immediately practice and evaluate the card experience without blocking on FSRS:

- **Entry point:** Launch an ad-hoc practice session directly from any deck view (**no SRS scheduling or state mutation**).
- **Per-session toggles:**
  - **Facets (all 6 defaults on):** `Radical name` (`radical_naming`), `Kanji meaning` (`kanji_meaning`), `Kanji reading` (`kanji_reading`), `Kanji writing` (`kanji_writing`), `Vocab meaning` (`vocab_meaning`), `Vocab reading` (`vocab_reading`) — toggle off Writing on desktop without a stylus, or drill Writing-only on tablet.
  - **Strictness:** Meaning (`Any 1` Default / `All active, count shown` Strict / `All active, count hidden` Hard), Readings (`Count shown` Default / `Count hidden` Hard), Okurigana (`Guided cue` Default / `Hidden + '.'` boundary Strict — `Count hidden` on `Kun'yomi` implies hidden okurigana).
  - **Modality:** `Typed` vs. `Flip`.
- **Queue behavior:**
  - **Interleaved order:** Facets of the same kanji are spaced apart across the session queue (interleaving effect) rather than shown back-to-back.
  - **Retry-until-cleared:** Missed cards re-enter the queue a few cards later until answered correctly.

### Intro ("Learn") Cards Direction (Deferred to SRS / Lesson Slice)
When spaced-repetition lessons (`Learn (Introduce) → Review`) land, brand-new entries will be introduced via calm, untimed **WaniKani-style stepped exposure sheets** **before** entering recall quizzes (preventing walls of text and keeping each mnemonic focused on one target):
- **Order**: `Radical → Kanji → Vocab` following nested deck order (each Kanji's attached vocab immediately follow the Kanji).
- **Kanji Intro Sheet** (stepped: `Components → Meaning → Anchor Reading → Attached Vocab`):
  - **Components**: Radical chips (`Matsu-Ba` Forest Olive) that compose the kanji.
  - **Meaning**: Active meanings + whole-kanji `meaning_mnemonic` connecting the component radicals to the kanji's core concept.
  - **Anchor Reading**: Active anchor reading (e.g., `セイ`) + `reading_mnemonic` targeting **that single anchor reading** (omitted when an author disables isolated kanji readings).
  - **Attached Vocab Preview**: Compact list of the deck's attached vocab carrying additional readings.
- **Vocab Intro Sheet** (stepped: `Constituent Kanji → Meaning → Reading`):
  - **Constituent Kanji**: Interactive Persimmon Clay kanji chips composing the word.
  - **Meaning**: Active senses with learner-friendly POS labels + `meaning_mnemonic` combining kanji meanings.
  - **Reading**: `<ruby>` furigana headword; notes when reusing known anchor readings (e.g., `学生` = `がく + せい`), and surfaces the **Vocab's own `reading_mnemonic`** whenever the word introduces a non-anchor or irregular reading (e.g., `生まれる` → `う`, `今日` → `きょう`).
- Pre-SRS ad-hoc study stays focused on direct recall practice without blocking behind intro sheets.

### Deferred to the SRS Slice
- `Learn (Introduce) → Review` flow separation and batch introduction sizes.
- Per-deck vs. global introduction defaults.
- Layer 2 cross-deck equivalence and facet-level delta scheduling ([LEARNING_MODEL.md](LEARNING_MODEL.md)).
