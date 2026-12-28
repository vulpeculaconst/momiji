# Learning Model & Equivalence Architecture

> **Status: Alpha / Initial Design — intentionally evolving, not locked in.**
>
> This document captures Momiji's current product thesis, the implemented Layer 1 deck-authoring equivalence rules, and how they connect to the SRS / study engine. For the locked FSRS-6 scheduling, deck enrollment, prerequisite gating, Lesson ("Learn"), and Review specification, see [SRS_DESIGN.md](SRS_DESIGN.md). For card types, prompts, evaluation rules, and pre-SRS ad-hoc study flow, see [CARD_DESIGN.md](CARD_DESIGN.md) and its per-card specs under `docs/architecture/cards/`.

---

## 1. Product Thesis: Why Momiji (vs. WaniKani & Anki)

Momiji is designed for learners who study Japanese across **multiple non-linear, real-world contexts simultaneously**—for example, a university course with its own weekly syllabus, an external textbook or self-study track, and dedicated mining decks per book, manga, or media source.

- **WaniKani** excels when you want one fixed, strictly linear `Radical → Kanji → Vocabulary` curriculum. It breaks down as soon as your coursework or reading introduces kanji out of that order.
- **Anki** excels at raw spaced-repetition scheduling (FSRS), but treats each deck as an isolated pile of note cards: it has no native radical/kanji structural graph, no canonical learner-state sharing across independent decks, and no first-class stroke-order writing practice without fragile third-party add-ons.

Momiji bridges both:
1. **Non-linear, multi-source decks over one canonical knowledge graph**: Courses, lecture lists, and book-mining decks reference canonical `lexicon_entries` (`radical`, `kanji`, and `vocab`) rather than duplicating isolated cards.
2. **No re-learning what you already know**: Learning a kanji in one setting (e.g., a university deck) updates your canonical learner state everywhere—if a later book-mining deck includes that same kanji with the same meanings and readings, you are not forced to learn it from scratch again.
3. **Kanji anchor reading + Vocab-carried readings**:
   - Memorizing 5–15 isolated readings on a single kanji card (`生`) causes heavy interference. Adding a kanji to a deck (directly or via vocab component expansion) therefore defaults to **all canonical meanings** and **1 anchor reading** (`reading_selection_mode = 'selected_only'`: primary *on'yomi*, falling back to primary *kun'yomi* if no *on'yomi* exists).
   - Additional readings—including multi-reading university syllabi—are taught by **attaching Vocabulary words under that kanji** (e.g., `学生`, `生きる`, `生まれる`, `生ビール` under `生`).
   - Authors still have full overlay control on any kanji to check extra readings (when a course quizzes isolated kanji readings) or uncheck the anchor reading down to `0` (meaning + writing only, 100% vocab-driven readings). **Multi-reading kanji** (e.g., `セイ`, `ショウ`, `い.きる` active together) and **0-reading kanji** (*"Via vocab only"*) are both first-class states surfaced directly on each kanji row in decks with 1-click reading toggling.
4. **Strict Deck vs. Lexicon overlay separation & multi-language decks**:
   - **Deck context (`Base → Deck` + additive personal study aids)**: Deck views and `?deck=` detail pages resolve canonical `lexicon_entries` plus per-deck overlays (`collection_items`, `collection_item_overlay_translations`, `collection_item_overlay_synonyms`) only. During **deck study**, two additive personal fields from `user_overlays` layer live onto card backs without ever overwriting deck author content: **personal synonyms** (`user_overlay_synonyms`, accepted as optional answers without inflating required counts) and **personal mnemonics** (`meaning_mnemonic` / `reading_mnemonic`, shown by default with a switch back to the deck/canonical mnemonic). Bookmarks, tags, private `personal_note`, reading rules, custom readings, and meaning selection rules remain strictly excluded from decks. Root decks declare `enabledLocales` (1+ locales, extensible to arbitrary future locales) and `primaryLocale` (inherited read-only by nested child decks). Active study locale auto-matches the learner's UI locale if enabled, else falls back to `primaryLocale`. Disabling a language keeps stored per-locale deck rows **dormant** (ignored by resolution and writes, restored if re-enabled). Mnemonics resolve Deck-first across enabled locales (`Deck[active] → Deck[primary] → Deck[other enabled] → Canonical[active] → Canonical[primary] → Canonical[en]`); meanings resolve in `activeLocale` and fall back to `primaryLocale → en` only when `activeLocale` has zero canonical meanings and zero deck synonyms.
   - **Lexicon context (`Base → User`)**: Standalone Lexicon pages and future ad-hoc Lexicon study resolve canonical `lexicon_entries` plus personal `user_overlays` only. When editing a deck card, existing personal synonyms are offered as one-click suggestions rather than silently merged.
   - Because overlays capture reading rules, custom readings, per-locale meaning rules, synonyms, and mnemonics on top of the canonical lexicon, a new deck can introduce *only* a newly required reading or context-specific meaning without resetting the rest of the character.
5. **First-class writing & stroke-order testing**: Written recall and stroke-order practice (backed by stroke-order data and touch/stylus-ready UI) are core study modalities alongside meaning and reading recall, rather than an afterthought.

---

## 2. Core Pillars (Initial Alpha Model)

### 2.1 Decks as Views over Canonical Lexicon Entries
- Every `collection_items` row points to a canonical `lexicon_entries` ID (`kind: 'radical' | 'kanji' | 'vocab'`).
- **Optional Kanji → Vocab attachment vs. standalone vocab**: Every vocabulary item remains a first-class `collection_items` row (own deck overlay, mnemonics, senses, study cards, and earlier-tree deduplication) and may optionally reference **one parent kanji** in the same deck (`parent_entry_id`). Attached vocab renders indented and expandable beneath that kanji; unattached vocab (kana-only words, fun/non-standard/jukujikun words such as `今日` or `大人`, or top-level book-mining words) appears as normal top-level deck items. Standalone vocab can be attached under a constituent kanji, moved to another constituent kanji, or detached back to top-level non-destructively (preserving overlays and notes).
- **Smart vocab discovery scope (`Deck` | `Learned` | `All`)**:
  - **`Deck`** *(default)*: Scopes strictly to the **current deck plus earlier collections in pre-order traversal of the deck tree**—never private learner SRS state—so shared and published decks remain self-contained and never leak private learner data.
  - **`Learned`** *(personal opt-in, active once SRS learner progress exists)*: Widens to `deck/tree kanji ∪ kanji already learned by the user in other decks`. Words relying on external learned kanji are labeled quietly, and sharing/publishing a deck warns when it depends on kanji outside its own tree (offering to add the missing kanji or clone & edit).
  - **`All`**: Shows all words containing the target kanji, surfacing an inline unknown-kanji warning with a 1-click option to add the missing kanji alongside the word (or add the word only).
- A learner can belong to or create any number of unrelated deck trees (e.g., `Uni Semester 2`, `JLPT N4`, `Novel: Kitchen`), plus nested lesson trees (`Course → Chapter → Lesson`).
- Deck structure organizes *exposure order, notes, and pedagogical overlays*; it does not fragment the learner's memory state into separate isolated clones.
- **Keep learned items in decks by default**: Personal, course, and book-mining decks intentionally retain already-learned kanji and radicals at authoring time—because SRS deduplicates scheduling canonically, keeping the full list preserves source fidelity and shareability, supports pre-exam cramming over a whole chapter, enables real coverage stats (e.g., *"73% already known, 68 new to learn"*), and keeps reading/meaning deltas and stroke-order writing practice intact. Once `internal/study` exists, two opt-in conveniences can complement this: a non-destructive `"Unlearned only"` deck view filter and an optional `skipLearned` add/import toggle (default `false`, patterned after `skipEarlierItems`) for lean personal scratchpad lists.

### 2.2 Granular Facet Mastery (Specified in [SRS_DESIGN.md](SRS_DESIGN.md))
Instead of a single opaque "card passed" flag per deck item, learner knowledge in `internal/study` tracks canonical character mastery with independent per-facet FSRS-6 scheduling (see [CARD_DESIGN.md](CARD_DESIGN.md) for the exact per-card breakdown and [SRS_DESIGN.md](SRS_DESIGN.md) for Architecture B phased canonical state):
- **Meaning & Reading facets**: Knowing `生` from an earlier deck with primary meaning/readings avoids re-introducing it in a book-mining deck that uses the same subset. If a new deck's overlay activates an additional reading or meaning (for example, a specific *kun'yomi* or *nanori* reading not yet studied), the study engine can surface just that **unlearned delta**.
- **Writing / Stroke-order modality**: Stroke-order drawing practice (especially on tablet/stylus and mobile touch) is treated as a first-class recall facet linked to the canonical character rather than tied to a single deck.

---

## 3. Two-Layer Identical-Glyph Radical ↔ Kanji Equivalence

In Japanese, many standalone Kangxi radicals share the exact same glyph and core concept as an independent kanji (e.g., `一`, `木`, `火`, `口`, `水`, `人`). Teaching both unconditionally—as WaniKani's rigid `Radical → Kanji` pipeline requires—creates redundant review cards when learners are only trying to learn kanji.

Momiji addresses this in **two layers**, keeping deck authoring predictable today while deferring cross-deck scheduling intelligence to `internal/study`.

### Layer 1: Deck-Authoring Equivalence (Implemented)
Implemented in `internal/db/queries/lexicon_common.sql`, `internal/collections/components.go`, and `internal/collections/service_items.go` (`AddItems`):

1. **Exact-glyph matching only (`r.character == k.character`)**:
   - Equivalence is matched strictly on identical Unicode character (`ListIdenticalGlyphKanjiByRadicalIDs`), **never** via `radical_origin_kanji` alone.
   - Positional and shape variants—such as `氵` (*Three-Dot Water*, `originKanji: "水"`), `亻` (*Person Left*, `originKanji: "人"`), and `⺼` (*Meat/Moon*, `originKanji: "肉"`)—have distinct characters, stroke counts, names, and structural positions, so they are **never** suppressed.
2. **One-way coverage (`kanji → auto-added radical`, never `radical → kanji`)**:
   - Knowing or studying the kanji `木` satisfies an *auto-expanded* component dependency on radical `木`.
   - Having radical `木` in a deck or earlier lesson **never** suppresses adding kanji `木`, because the kanji still carries *on'yomi*/*kun'yomi* readings, kanji-level meanings, and writing practice.
3. **Auto-added components only (`AddedAsComponent: true`)**:
   - Explicit user/curator additions of a radical (for example, building a 214 Kangxi Radicals deck or attaching a custom radical mnemonic) are **never** suppressed across any scope.
4. **Three authoring scopes handled by `AddItems`**:
   - **Same-batch (`expandComponentClosure`)**: When a batch submits both a composite kanji (e.g., `桜`) and its identical-glyph kanji (`木`), or discovers `木` recursively via another kanji (e.g., `林`), `childrenOf` rewrites the `radTree` edge to `kanjiTree`. Post-order DFS emits `木` **before** `桜` and drops the redundant `radTree` candidate.
   - **Target-deck (`isSuppressedByExistingKanji`)**: When the target collection already contains kanji `木`, adding `桜` with component expansion suppresses auto-adding radical `木` silently (without adding it to `skippedAlreadyPresent`, which remains strictly truthful for exact `collection_items` rows).
   - **Earlier-tree (`loadEarlierTreeCoverage`)**: When `skipEarlierItems` is enabled on a lesson inside a tree and an earlier collection in pre-order traversal contains kanji `木`, adding `桜` attributes radical `木` to `skippedCoveredByEarlierItems` pointing to the earliest covering collection (tie-breaking between earlier kanji `木` and earlier radical `木` by pre-order position).
5. **`CheckItemPresence` remains exact-entry**:
   - Batch presence checks (`POST /api/v1/collections/{collectionId}/items/presence`) report exact `entryId` presence and earlier-tree coverage without conflating radical and kanji IDs.

### Layer 2: Study-Time & Cross-Deck Equivalence (Specified in [SRS_DESIGN.md](SRS_DESIGN.md))
Deck-authoring dedup intentionally stays within a single deck or course tree. Cross-deck overlap (for example, subscribing to a community deck containing radical `木` after already mastering kanji `木` in a university deck) belongs in the study engine:

- **Cross-deck canonical satisfaction**: If a learner has already mastered kanji `木` in *any* context (meeting the configured `prereq_threshold_days`), the SRS engine treats identical-glyph radical `木` as already satisfied (auto-completed or optionally skippable) without mutating the subscribed deck's structure.
- **Overlay-divergence protection**: If a deck or personal overlay customizes a radical's meaning, name, or mnemonic (non-empty deck/user `meaning_mnemonic`, custom synonym, or `meaning_selection_mode = 'selected_only'` hiding canonical names), the SRS engine does **not** suppress it as redundant, because the learner explicitly opted into distinct study semantics. See [SRS_DESIGN.md](SRS_DESIGN.md#33-prerequisite-gating-radicals--sub-kanji--kanji--vocab).

---

## 4. Alpha Design Questions (Resolved & Open Follow-Ups)

SRS, Lesson, and Review decisions (#1–#5 and #8) are now locked in [SRS_DESIGN.md](SRS_DESIGN.md); items #6–#7 remain open follow-ups:

1. **Resolved — Card/facet granularity in FSRS ([SRS_DESIGN.md](SRS_DESIGN.md#11-card-types--canonical-facet_key-mapping))**: Canonical Architecture B identity `(user_id, entry_id, facet_key)` schedules every active facet (`name`, `meaning`, `reading:on`, `reading:kun`, `reading:nanori`, `writing`, `reading:vocab`) as an independent FSRS-6 card (`open-spaced-repetition/go-fsrs/v4`).
2. **Resolved — Facet-level delta detection ([SRS_DESIGN.md](SRS_DESIGN.md#13-overlay-resolution-provenance--resilience))**: Slice 1 handles cross-facet additions automatically (distinct `facet_key` / `vocab` entries) and snapshots `learned_targets_json` + `origin_locale` on `srs_cards`; Slice 2 additively layers opt-in intra-facet delta lessons and a multi-deck mnemonic switcher.
3. **Resolved — Prerequisite gating policy ([SRS_DESIGN.md](SRS_DESIGN.md#33-prerequisite-gating-radicals--sub-kanji--kanji--vocab))**: Deck-present parts default to **Learned-first** (`prereq_threshold_days = 0`), configurable to `N > 0` days of FSRS Stability, with disabled facets non-blocking and manual Lesson Picker bypass.
4. **Resolved — Stroke-order grading ([SRS_DESIGN.md](SRS_DESIGN.md#52-kanji-writing-auto-grading-policy))**: Kanji Writing stays **ON by default** and auto-grades strictly binary (`Unassisted → Good`, `Assisted / I don't know → Again`)—never auto-`Easy` or auto-`Hard`—with optional post-reveal `Hard`/`Easy` tuning.
5. **Resolved — Overlay-divergence heuristic ([SRS_DESIGN.md](SRS_DESIGN.md#33-prerequisite-gating-radicals--sub-kanji--kanji--vocab))**: Layer 2 identical-glyph `kanji → radical` satisfaction is skipped whenever the deck or user overlay adds a non-empty `meaning_mnemonic`, a custom synonym, or hides canonical names via `meaning_selection_mode = 'selected_only'`.
6. **Follow-up — Per-locale personal Lexicon overlays (`user_overlays`)**: Personal `user_overlays` currently store single-column `meaning_mnemonic` / `reading_mnemonic` and non-locale-scoped `user_overlay_synonyms` (while `meaning_rules` are preserved per locale). A dedicated follow-up slice should migrate `user_overlays` to per-locale translations + locale-scoped synonyms matching the `collection_item_overlay_translations` / `collection_item_overlay_synonyms` model so personal Lexicon overlays also support arbitrary locales.
7. **Follow-up — Dormant disabled-locale retention policy**: Disabled deck locales are currently kept dormant indefinitely so toggling a language off and back on is non-destructive. A future cleanup job can optionally purge dormant `collection_item_overlay_translations` / `collection_item_overlay_synonyms` rows after a configurable retention window (`N` days) if the language is not re-enabled.
8. **Resolved — Stepped Intro ("Learn") progression ([SRS_DESIGN.md](SRS_DESIGN.md#44-untimed-stepped-intro-learn-sheet))**: Facet-budgeted batch Intro (~10 active facets default) reuses existing RichDoc v1 mnemonics and `deck_note` in adaptive stepped tabs (with progressive-fade guided stroke tracing for Writing and read-only `vocab_kanji_readings` hints), followed by an interleaved retry-until-pass Learn-Check quiz.
