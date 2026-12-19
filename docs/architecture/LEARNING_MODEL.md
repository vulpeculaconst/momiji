# Learning Model & Equivalence Architecture

> **Status: Alpha / Initial Design — intentionally evolving, not locked in.**
>
> This document captures Momiji's current product thesis, the implemented Layer 1 deck-authoring equivalence rules, and the initial architectural direction for the upcoming SRS / study engine (`internal/study`). For card types, prompts, evaluation rules, and pre-SRS ad-hoc study flow, see [CARD_DESIGN.md](CARD_DESIGN.md) and its per-card specs under `docs/architecture/cards/`. Unlike `BACKEND.md` and `FRONTEND.md`, the study-time sections here are exploratory and expected to evolve as the SRS slice is built.

---

## 1. Product Thesis: Why Momiji (vs. WaniKani & Anki)

Momiji is designed for learners who study Japanese across **multiple non-linear, real-world contexts simultaneously**—for example, a university course with its own weekly syllabus, an external textbook or self-study track, and dedicated mining decks per book, manga, or media source.

- **WaniKani** excels when you want one fixed, strictly linear `Radical → Kanji → Vocabulary` curriculum. It breaks down as soon as your coursework or reading introduces kanji out of that order.
- **Anki** excels at raw spaced-repetition scheduling (FSRS), but treats each deck as an isolated pile of note cards: it has no native radical/kanji structural graph, no canonical learner-state sharing across independent decks, and no first-class stroke-order writing practice without fragile third-party add-ons.

Momiji bridges both:
1. **Non-linear, multi-source decks over one canonical knowledge graph**: Courses, lecture lists, and book-mining decks reference canonical `lexicon_entries` (`radical` and `kanji`) rather than duplicating isolated cards.
2. **No re-learning what you already know**: Learning a kanji in one setting (e.g., a university deck) updates your canonical learner state everywhere—if a later book-mining deck includes that same kanji with the same meanings and readings, you are not forced to learn it from scratch again.
3. **Strict Deck vs. Lexicon overlay separation & multi-language decks**:
   - **Deck context (`Base → Deck`)**: Deck views, `?deck=` detail pages, and deck study resolve canonical `lexicon_entries` plus per-deck overlays (`collection_items`, `collection_item_overlay_translations`, `collection_item_overlay_synonyms`) only—personal `user_overlays` content never layers onto decks (bookmarks, tags, and private `personal_note` remain private to the learner's account). Root decks declare `enabledLocales` (1+ locales, extensible to arbitrary future locales) and `primaryLocale` (inherited read-only by nested child decks). Active study locale auto-matches the learner's UI locale if enabled, else falls back to `primaryLocale`. Disabling a language keeps stored per-locale deck rows **dormant** (ignored by resolution and writes, restored if re-enabled). Mnemonics resolve Deck-first across enabled locales (`Deck[active] → Deck[primary] → Deck[other enabled] → Canonical[active] → Canonical[primary] → Canonical[en]`); meanings resolve in `activeLocale` and fall back to `primaryLocale → en` only when `activeLocale` has zero canonical meanings and zero deck synonyms.
   - **Lexicon context (`Base → User`)**: Standalone Lexicon pages and future ad-hoc Lexicon study resolve canonical `lexicon_entries` plus personal `user_overlays` only. When editing a deck card, existing personal synonyms are offered as one-click suggestions rather than silently merged.
   - Because overlays capture reading rules, custom readings, per-locale meaning rules, synonyms, and mnemonics on top of the canonical lexicon, a new deck can introduce *only* a newly required reading or context-specific meaning without resetting the rest of the character.
4. **First-class writing & stroke-order testing**: Written recall and stroke-order practice (backed by stroke-order data and touch/stylus-ready UI) are core study modalities alongside meaning and reading recall, rather than an afterthought.

---

## 2. Core Pillars (Initial Alpha Model)

### 2.1 Decks as Views over Canonical Lexicon Entries
- Every `collection_items` row points to a canonical `lexicon_entries` ID (`kind: 'radical' | 'kanji'`).
- A learner can belong to or create any number of unrelated deck trees (e.g., `Uni Semester 2`, `JLPT N4`, `Novel: Kitchen`), plus nested lesson trees (`Course → Chapter → Lesson`).
- Deck structure organizes *exposure order, notes, and pedagogical overlays*; it does not fragment the learner's memory state into separate isolated clones.
- **Keep learned items in decks by default**: Personal, course, and book-mining decks intentionally retain already-learned kanji and radicals at authoring time—because SRS deduplicates scheduling canonically, keeping the full list preserves source fidelity and shareability, supports pre-exam cramming over a whole chapter, enables real coverage stats (e.g., *"73% already known, 68 new to learn"*), and keeps reading/meaning deltas and stroke-order writing practice intact. Once `internal/study` exists, two opt-in conveniences can complement this: a non-destructive `"Unlearned only"` deck view filter and an optional `skipLearned` add/import toggle (default `false`, patterned after `skipEarlierItems`) for lean personal scratchpad lists.

### 2.2 Granular Facet Mastery (Planned for `internal/study`)
Instead of a single opaque "card passed" flag per deck item, learner knowledge in `internal/study` is intended to track canonical character mastery with facet awareness (see [CARD_DESIGN.md](CARD_DESIGN.md) for the exact per-card breakdown):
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

### Layer 2: Study-Time & Cross-Deck Equivalence (Planned for `internal/study`)
Deck-authoring dedup intentionally stays within a single deck or course tree. Cross-deck overlap (for example, subscribing to a community deck containing radical `木` after already mastering kanji `木` in a university deck) belongs in the study engine:

- **Cross-deck canonical satisfaction**: If a learner has already mastered kanji `木` in *any* context, `internal/study` can treat identical-glyph radical `木` as already satisfied (auto-completed or optionally skippable) without mutating the subscribed deck's structure.
- **Overlay-divergence protection**: If a deck or personal overlay customizes a radical's meaning, name, or mnemonic (for example, giving `月` a distinct *flesh/meat* hook or WaniKani-style mnemonic alias), `internal/study` should **not** suppress it as redundant, because the learner explicitly opted into distinct study semantics.

---

## 4. Open Alpha Design Questions (Deferred to `internal/study`)

The following decisions are intentionally left open until the SRS domain slice is designed and tested:

1. **Card/facet granularity in FSRS**: Whether one `kanji` spawns separate FSRS states per modality (meaning, reading, stroke-order writing) or a composite state with per-facet deltas when new deck overlays expand active readings/meanings.
2. **Facet-level delta detection**: How precisely to represent "already learned readings/meanings vs. newly unlocked readings/meanings in Deck B" (for example, tracking learned `kanji_reading_id` / `kanji_meaning_id` sets or normalized strings across canonical + custom overlays).
3. **Prerequisite gating policy**: Whether unlearned components/kanji act as a soft study-order preference (recommended default for university/mining flexibility) or an optional strict unlock gate per deck tree.
4. **Stroke-order grading**: How stroke-count, stroke-direction, and visual accuracy map onto FSRS 4-grade ratings (`Again` / `Hard` / `Good` / `Easy`) or a dedicated writing practice mode.
5. **Overlay-divergence heuristic**: What constitutes a meaningfully distinct radical overlay in Layer 2 (any non-empty mnemonic/meaning override vs. explicit opt-in flag).
6. **Follow-up — Per-locale personal Lexicon overlays (`user_overlays`)**: Personal `user_overlays` currently store single-column `meaning_mnemonic` / `reading_mnemonic` and non-locale-scoped `user_overlay_synonyms` (while `meaning_rules` are preserved per locale). A dedicated follow-up slice should migrate `user_overlays` to per-locale translations + locale-scoped synonyms matching the `collection_item_overlay_translations` / `collection_item_overlay_synonyms` model so personal Lexicon overlays also support arbitrary locales.
7. **Follow-up — Dormant disabled-locale retention policy**: Disabled deck locales are currently kept dormant indefinitely so toggling a language off and back on is non-destructive. A future cleanup job can optionally purge dormant `collection_item_overlay_translations` / `collection_item_overlay_synonyms` rows after a configurable retention window (`N` days) if the language is not re-enabled.
