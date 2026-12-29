# SRS Lessons & Reviews — Architecture Specification

> **Status: Locked Architectural Direction (Slice 1 & Slice 2 Blueprint).**
>
> This specification defines Momiji's FSRS-6 spaced-repetition memory model, deck enrollment, prerequisite gating, Lesson ("Learn") flow, interleaved Learn-Check quiz, Review loop, grading policy, and phased delivery roadmap. For overall product thesis and deck-authoring equivalence rules, see [LEARNING_MODEL.md](LEARNING_MODEL.md). For card taxonomy, prompt rules, and pre-SRS ad-hoc practice, see [CARD_DESIGN.md](CARD_DESIGN.md) and its per-card specs ([kanji-reading.md](cards/kanji-reading.md), [kanji-writing.md](cards/kanji-writing.md), [vocab-recall.md](cards/vocab-recall.md)). For backend layer boundaries and SQLite conventions, see [BACKEND.md](BACKEND.md).

```mermaid
flowchart TD
    E["Enrolled Decks (Global or Per-Deck Filter)"] --> P["Prerequisite Filter (Deck-present Components & Kanji -> Dependents + Layer 2 kan->rad equiv)"]
    P --> PL["Pre-Lesson Sheet (Facet Budget ~10 · Auto-batch or Picker + Triage)"]
    PL -->|"Already know"| K["srs_cards (status = 'known')"]
    PL -->|"Skip / Suspend"| S["srs_cards (status = 'suspended')"]
    PL -->|"Start Lesson"| I["Stepped Intro Phase (Adaptive tabs · RichDoc mnemonics & deck_note · Guided stroke trace · Read-only vocab_kanji_readings hints)"]
    I --> Q["Interleaved Learn-Check Quiz (No back-to-back same entry · Retry until all pass)"]
    Q -->|"Miss"| Q
    Q -->|"All passed"| G["Independent Per-Facet Graduation -> srs_cards (FSRS-6) + Optional 15m Intraday Step"]
    G --> R["SRS Review Queue (Global due or Deck-filtered · Sibling separation / optional burying)"]
    R --> A["Recall Attempt (Typed / Writing / Flip · Default Again/Good + Optional Hard/Easy Tune)"]
    A --> L["FSRS-6 Update + Append-Only srs_review_logs"]
    L --> R
```

---

## 1. Canonical SRS Memory Model (Architecture B: Phased Shared State)

Momiji uses **Architecture B — Canonical Shared SRS State, Phased across Slice 1 → Slice 2**. Every learner has exactly **one** canonical FSRS-6 card per `(user_id, entry_id, facet_key)`, independent of how many decks contain that entry.

### 1.1 Card Types & Canonical `facet_key` Mapping

SRS card identity mirrors the 6 card types and exact `facet_key` strings already produced by `internal/study/cards.go`:

| Card Type | `entry_kind` | `facet_key` | Scheduling Independence |
| --- | --- | --- | --- |
| `radical_naming` | `radical` | `name` | Independent FSRS-6 state |
| `kanji_meaning` | `kanji` | `meaning` | Independent FSRS-6 state |
| `kanji_reading` | `kanji` | `reading:on`, `reading:kun`, `reading:nanori` | Separate independent FSRS-6 state **per reading type** |
| `kanji_writing` | `kanji` | `writing` | Independent FSRS-6 state (generated only when KanjiVG strokes exist) |
| `vocab_meaning` | `vocab` | `meaning` | Independent FSRS-6 state |
| `vocab_reading` | `vocab` | `reading:vocab` | Independent FSRS-6 state (auto-skipped for pure-kana / `usually_kana` words) |

Failing a kanji's reading or writing **never** penalizes its meaning card (and vice versa).

### 1.2 Why Canonical Day-1 + Phased Slice 1 → Slice 2

- **No destructive FSRS-6 state merging later:** Starting with isolated per-deck cards (`(user_id, collection_id, entry_id, facet_key)`) and trying to merge them into canonical state later (`C → A`) is mathematically lossy—combining two divergent `(S, D, due)` timelines and interleaved review logs corrupts FSRS-6 parameter optimization.
- **No Silent Memory Drop or broken trees:** Archiving or un-enrolling Deck A never silently drops entries also present in Deck B; `Clone & Edit`, deck-tree re-parenting (`AttachModeMove`), and subscriptions keep 100% of learned progress without PK collisions or duplicate cards.
- **Real deck coverage stats out of the box:** Every deck immediately reports truthful learner progress (e.g., *"73% already known, 68 new to learn"*).
- **Slice 1 already covers ~85% of cross-deck additions naturally:** Because `reading:on`, `reading:kun`, `reading:nanori`, `writing`, and attached `vocab` entries already have distinct canonical `(entry_id, facet_key)` keys, a second deck adding kun'yomi `い.きる`, writing, or vocab `一生` under a kanji learned in Deck A automatically generates clean new lessons in Slice 1—no intra-facet delta engine required.

### 1.3 Overlay Resolution, Provenance & Resilience

Each `srs_cards` row records provenance metadata outside the unique key:

- `origin_collection_id` (`REFERENCES collections(id) ON DELETE SET NULL`): the deck where the card was first learned. Deleting or unpublishing a shared/subscribed deck never wipes FSRS state or review logs.
- `origin_locale`: active study locale at learn time (supports future locale-aware delta checks across bilingual decks).
- `learned_targets_json`: compact snapshot of the active meanings/readings learned when the card graduated (negligible Slice 1 cost; unlocks lossless Slice 2 intra-facet delta detection without backfilling).

**Review overlay resolution fallback chain:**
1. `origin_collection_id` (if still accessible and containing `entry_id`).
2. Any other active enrolled accessible deck containing `entry_id` (in enrollment priority order).
3. Canonical `lexicon_entries` + personal `user_overlays`.

Existing live `hydrateCardUserOverlays` continues layering personal `user_overlays` (synonyms, `meaning_mnemonic`, `reading_mnemonic`) on top at read time without mutating shared decks.

**Un-enroll policy:** Un-enrolling a deck keeps already-learned cards active in personal reviews by default, with an optional reversible UI checkbox: *"Also suspend X cards unique to this deck"*.

### 1.4 Slice 2 Additive Evolution (Zero Schema Loss)

Because canonical identity, `origin_collection_id`, `origin_locale`, and `learned_targets_json` exist from Day 1, Slice 2 layers cleanly on top:
- **Opt-in intra-facet delta lessons:** Detect newly added readings inside an already-learned facet (e.g., Deck B adding `ショウ` inside `reading:on` after Deck A taught `セイ`) by comparing against `learned_targets_json`, prompting explicit learner opt-in instead of silently resetting a mature card's stability.
- **Multi-deck mnemonic & note switcher:** Read-time switcher on card backs across all enrolled accessible decks containing `entry_id`.
- **`Learned` smart vocab discovery scope** and **Lexicon-only SRS** (`origin_collection_id = NULL`, resolving `Base → User`).

---

## 2. FSRS-6 Engine & Configurable User Settings

### 2.1 Library & Boundary

Momiji uses the official pure-Go **`github.com/open-spaced-repetition/go-fsrs/v4`** module (FSRS-6 with 21 weights `w0..w20`, including personal forgetting-curve flatness `w20`, same-day memory parameters `w17..w19`, `DefaultWeights()`, `MigrateWeights()`, and interval fuzzing). It is wrapped behind a thin internal scheduler interface so domain services stay decoupled, deterministic, and easy to unit-test.

### 2.2 Configurable `srs_user_settings`

All scheduling and lesson defaults live in a per-user settings record from Day 1—working out of the box now, writable via the Pre-Lesson sheet's *"Save as default"* action, and ready to back a future global Settings page:

| Setting | Default | Constraints / Purpose |
| --- | --- | --- |
| `fsrs_weights_json` | `DefaultWeights()` (21 floats) | FSRS-6 parameter vector (`w0..w20`), upgradable via per-user optimization in Slice 2 |
| `desired_retention` | `0.90` | Target recall probability (`0.70..0.97`) |
| `max_interval_days` | `36500` | Maximum scheduled interval cap |
| `enable_fuzz` | `true` | Slight random interval fuzzing to smooth review spikes |
| `learning_step_minutes` | `15` | Single short intraday confirmation step after Learn-Check (`0` = direct FSRS-6 graduation; capped at `30`—**never** multi-day steps under FSRS-6) |
| `default_lesson_facet_budget` | `10` | Target active facets per lesson batch (`4..30`) |
| `prereq_threshold_days` | `0` | `0` = Learned-first; `> 0` enables WaniKani-style FSRS Stability gating (`days`) |
| `enabled_card_types_json` | All 6 card types ON | Includes `kanji_writing` ON by default |
| `bury_siblings` | `false` | `false` = in-session sibling separation; `true` = Anki-style next-day sibling burying |
| `show_grade_tuning` | `false` | Controls prominence of post-reveal `Hard`/`Easy` tuning on auto-graded cards (backend always accepts all 4 ratings) |
| `flip_four_buttons` | `false` | `false` = 2-button (`Missed`/`Got it`); `true` = 4-button (`Again`/`Hard`/`Good`/`Easy`) |
| `rollover_hour` | `4` | Local hour (`0..23`) starting a new review/burying day |
| `timezone` | `"UTC"` | IANA timezone string for rollover day boundaries |

### 2.3 Append-Only Review History (`srs_review_logs`)

Every graded review appends an immutable row capturing `rating`, `elapsed_days`, `scheduled_days`, pre-review and post-review `(state, stability, difficulty)`, `overridden`, `modality`, `duration_ms`, `source_collection_id`, and `reviewed_at` (Unix epoch). Preserving exact sequential history ensures future per-user FSRS-6 weight optimization has clean, unbiased training data.

---

## 3. Deck Enrollment & Prerequisite Graph

### 3.1 Per-User Deck Enrollment (`srs_deck_enrollments`)

Learners explicitly enroll root decks (owned, shared, or subscribed) into SRS via `srs_deck_enrollments`, keeping draft, browsed, or reference decks out of daily queues without mutating shared decks. Each row stores:
- `user_id`, `root_collection_id`, `status` (`active | paused`), `priority` (determines global lesson ordering).
- Nullable per-deck overrides inheriting from `srs_user_settings`: `enabled_card_types_json`, `daily_new_facets_limit`, and `locale_override`.

### 3.2 Three-Layer Learner Facet Control

Learners control which facets they study cleanly at three cascading layers:
1. **Global defaults:** `srs_user_settings.enabled_card_types_json` (all 6 facets ON by default).
2. **Per-deck override:** `srs_deck_enrollments.enabled_card_types_json` (e.g., `kanji_writing` ON for a university course deck, OFF for a novel-mining deck).
3. **Per-card skip/suspend:** `srs_cards.status = 'suspended'` (e.g., skip writing on a single dense character without affecting any other deck or learner).

### 3.3 Prerequisite Gating (`Radicals / Sub-Kanji → Kanji → Vocab`)

Momiji applies **soft, configurable prerequisite gating**—never WaniKani's rigid 90% multi-day Guru wall:

1. **Deck-present scope only:** Only component radicals, sub-kanji, and constituent kanji **actually present in the enrolled deck / deck tree** count as prerequisites. Authors who omit a radical or use `includeComponents: none` never deadlock a kanji.
2. **Traversal order:** Enrolled deck trees are walked in DFS pre-order (reusing `internal/study/source_collection.go`), inverting `parent_role = 'component'` nesting so components always precede their parent kanji in the lesson queue.
3. **Threshold (`prereq_threshold_days`):**
   - **Default (`0`, Learned-first):** A prerequisite is satisfied once all of its active facets have passed Learn-Check or been marked `known`.
   - **Stability-gated (`> 0`):** Requires FSRS `stability >= prereq_threshold_days` on the prerequisite's core recognition facet (`name` for radicals, `meaning` for kanji), or `status = 'known'`.
4. **Non-blocking disabled facets:** If a prerequisite entry has `0` active facets for the learner (e.g., `radical_naming` disabled or all facets suspended), it is treated as satisfied immediately so dependent entries never stall.
5. **Layer 2 identical-glyph equivalence (`kanji 木 → radical 木`):** Uses the existing `ListIdenticalGlyphKanjiByRadicalIDs` query. When a learner already has kanji `木` learned/known (meeting `prereq_threshold_days`), identical-glyph radical `木` is auto-satisfied **unless** the deck overlay or personal `user_overlays` diverges semantically on that radical. Concrete divergence heuristic: non-empty deck/user `meaning_mnemonic`, any custom synonym, or `meaning_selection_mode = 'selected_only'` hiding canonical names.
6. **Manual bypass:** The Lesson Picker always allows explicitly selecting prerequisite-locked items (e.g., cramming for an upcoming class quiz).

---

## 4. Lesson Lifecycle (Triage → Stepped Intro → Interleaved Learn-Check → Graduation)

### 4.1 Global Dashboard + Per-Deck Launch

One unified backend engine serves both entry points:
- **Global Home SRS Dashboard:** Due canonical reviews across all learned cards plus upcoming lessons aggregated from active enrolled decks in `priority` order.
- **Per-Deck Launch:** *"Learn this deck"* and *"Review this deck"* actions right on deck views alongside existing Ad-Hoc Practice.

### 4.2 Facet-Budgeted Batching (Avoiding Multi-Facet Overload)

Copying WaniKani's "5 items per batch" fails when a single kanji has 3–4 facets (5 kanji × 4 facets = 20 retrieval targets). Momiji therefore budgets batches by **active facet count**:
- Default budget: **`10` active facets** (typically 2–3 kanji with Writing ON, or ~5 vocab words).
- **Whole-entry integrity:** All active facets of a selected entry stay together in the same batch (never split a kanji's Meaning and Reading across different Intro batches). If the very first eligible entry exceeds a tiny custom budget, include that whole entry so the queue always makes forward progress.

### 4.3 Optional Lesson Picker & 3-Way Lesson Triage

Daily **`Learn`** launches the auto-batched Lesson Intro directly in **1 click** (no mandatory Pre-Lesson gate). A secondary WaniKani-style **`Lesson picker`** link (on Home, Deck pages, and the Intro Settings popover before the quiz starts) opens the optional triage & picker surface:
- **Grouped visual tile grid:** `--entity-tint` squircle tiles grouped by `Radicals → Kanji → Vocab` (with group `Select all`), showing glyph/headword, quiet 1-line truncated gloss, and facet count badge (`Nf` when `> 1`). Prerequisite-locked entries hide behind a `Show locked (N)` toggle; clicking a locked tile opens a prerequisite inspection `<dialog>` with stability progress and explicit bypass confirmation.
- **Batch size & Undoable 3-way actions:** Header `Batch size` stepper (`Save as default` writes straight to `srs_user_settings`), plus a sticky bottom action bar (proportional entity-color facet meter) offering:
  1. **Start lesson (`N facets`):** Proceeds straight into the stepped Intro → interleaved Learn-Check flow.
  2. **Already know:** Creates canonical `srs_cards` rows with `status = 'known'` across active facets (with an Undo toast restoring both items and selection)—counting positively toward deck Known % and satisfying prerequisites globally across all decks.
  3. **Skip / Suspend:** Creates `srs_cards` rows with `status = 'suspended'` for selected entries or facets without mutating shared decks or claiming mastery.

### 4.4 Untimed Stepped Intro ("Learn") Sheet

Intro sheets reuse existing **RichDoc v1** fields (`meaning_mnemonic`, `reading_mnemonic`, `deck_note`)—introducing **zero** extra author fields—and render in a calm `44rem` **Variant A** folio with a distraction-free topbar (`Home | 1 / N + 2px hairline | Settings`), **zero bottom glyph queue rail**, and **zero `"Ready for the quiz?"` interstitial slide** (the final item's last tab primary CTA reads **`Start quiz →`** and launches the Learn-Check quiz directly).

Tabs are **facet-aware** via `SRSLessonEntryIntroDTO.targetFacets` (auto-opening the first newly taught facet on incremental cross-deck lessons while keeping context tabs 1 click away), and `deck_note` renders **once** in a quiet tonal well beneath the active tab panel when non-empty:

| Entity | Stepped Tabs | Contents |
| --- | --- | --- |
| **Radical** | Single calm sheet | Glyph, neutral `.study-position-chip` badges (`position-*.svg` + label), Japanese name, origin kanji, active names, `meaning_mnemonic`, `deck_note` |
| **Kanji** | `Meaning` → `Reading` *(if active)* → `Strokes` *(if strokes exist)* · optional `Vocab` *(if attached vocab exist)* | Radical/sub-kanji chips (`position-*.svg`) + active meanings + `meaning_mnemonic`; active readings + `reading_mnemonic`; **Strokes** includes an interactive progressive-fade guided trace with a compact **`Guided ▾`** `[popover="auto"]` selector (`Guided` / `Ghost` / `Free`) and dots-only progress for `<= 14` strokes (`1 / N` for `> 14`); optional **Vocab** tab shows read-only `vocab_kanji_readings` badges and is skipped by `Next →` as 1-click reference |
| **Vocab** | `Meaning` → `Reading` *(if non-kana / not `usually_kana`)* | Constituent kanji chips, active senses (learner-friendly POS), `meaning_mnemonic`; `<ruby>` furigana headword, read-only hints from `vocab_kanji_readings` flagging reused vs. new/irregular kanji readings, `reading_mnemonic`, `deck_note` |

**Kanji ↔ Vocab reading principle:** A kanji's deck-selected readings remain explicit author truth (default 1 anchor, `0` for *"via vocab only"*, or multiple for exam syllabi). The existing `vocab_kanji_readings` table provides strictly **read-only informational badges** on Intro sheets—never automatically hiding, restricting, or mutating author-selected readings.

### 4.5 Interleaved Learn-Check Quiz & Graduation

After stepping through the batch's Intro sheets, learners clear a single **interleaved retry-until-pass Learn-Check quiz** covering every active facet in the batch:
- **Strict interleaving:** Two facets of the same entry never appear back-to-back (reusing/extending `internal/study/queue.go`).
- **Retry-until-pass:** Missed cards re-enter later in the same quiz until every facet is answered correctly.
- **Independent graduation:** Passing the quiz graduates each facet **independently** into `srs_cards` with initial FSRS-6 state and `due_at` set to `now + learning_step_minutes` (default `15m`), or directly to FSRS-6's first review interval when `learning_step_minutes = 0`.

---

## 5. Review Lifecycle, Grading Policy & Sibling Spacing

### 5.1 Auto-Graded Recall (`Again` / `Good` Default + Optional Tuning)

- **Default 2-grade mapping:** Auto-graded Typed and Writing cards map cleanly to **`Again` / `Good`**, eliminating Anki's #1 FSRS calibration killer (the *"Hard = soft fail"* trap) and avoiding subjective decision fatigue.
- **Mistake Delay & overrides:** Preserves Momiji's Mistake Delay on wrong answers and bidirectional escape hatches (`I don't know`, `Mark correct / Undo`, `Mark incorrect`).
- **Optional post-reveal tuning (`Again` / `Hard` / `Good` / `Easy`):** The grading API accepts all 4 FSRS ratings from Day 1. Pressing `Enter` / `Next →` submits the auto-mapped rating immediately with zero extra clicks; quiet/optional tuning controls let learners downgrade a hesitant pass to `Hard` or promote an effortless pass to `Easy` whenever desired.
- **Flip / Self-Grade mode:** Defaults to 2 buttons (`Missed` → `Again`, `Got it` → `Good`), with an optional 4-button mode (`flip_four_buttons`).

### 5.2 Kanji Writing Auto-Grading Policy

Consistent with [cards/kanji-writing.md](cards/kanji-writing.md), Kanji Writing auto-grading stays **strictly binary**:
- Unassisted completion → **`Good`** (displaying a quiet miss-count badge when `totalMisses > 0`).
- Assisted completion (any requested hint or auto-ghost activation) or `I don't know` → **`Again`** (reversible via `Mark correct / Undo`).

**Why Writing never auto-grades to `Easy` or `Hard`:**
- **No auto-`Easy`:** Fast `0`-miss draws occur routinely on simple 1–3 stroke kanji (`一`, `二`, `川`, `人`) or recently primed items; auto-`Easy` causes premature interval explosions and elevated lapses.
- **No auto-`Hard` on hints:** FSRS-6 treats `Hard` as a **pass** that grows stability—mapping assisted completions to `Hard` corrupts scheduling.
- **No auto-`Hard` on `1–2` rejected strokes:** On touchscreens and mice, rejected strokes are often geometric/stylus slips rather than memory lapses. Learners who genuinely hesitated can 1-tap `Hard` after reveal.

### 5.3 Sibling Spacing in Reviews

- **Default (`bury_siblings = false`):** **In-session sibling separation**—due facets of the same entry are spaced apart inside the review queue so they never spoil each other back-to-back.
- **Optional (`bury_siblings = true`):** Anki-style **next-day sibling burying**—after reviewing one facet of an entry, remaining due sibling facets for that same entry defer until the next rollover day (`rollover_hour` in `timezone`).

### 5.4 Locked Visual Direction (Slice 1B)

Visual design is locked in [`docs/design/mocks/04-srs-lessons-reviews/locked.html`](../design/mocks/04-srs-lessons-reviews/locked.html) (synthesized from Variants A–D and signed off via Senior Web Designer audit):
- **Home SRS Dashboard:** Variant A unboxed `1.55fr / 0.9fr` editorial folio (gap + hover-wash deck rows, `Today’s Ledger` aside, `Resume` strip, single `.btn-primary` `Review N due` + `.btn-secondary` `Learn M ready` + quiet `Lesson picker` link, top-layer anchored `[popover="auto"]` deck `Configure` menu with `Writing` at top and `Un-enroll` `<dialog>`). `All caught up` uses `momiji-fallen-leaves`; zero-deck empty state reserves `tatsutagawa-example.png`.
- **Optional Lesson Picker:** WaniKani-style grouped `--entity-tint` tile grid with sticky bottom batch bar, proportional facet meter, locked prerequisite inspection/bypass `<dialog>`, and Undo toast restoring both items and selection.
- **Review Back & Rating Controls:** Locked 3-zone stack (`Stationary Option A Cap → Flush Tonal Verdict Bar → Desk`) reusing shared facet-aware `EntryInfoTabs` (auto-opening the tab matching `cardType` / `facetKey`, no duplicate `<ruby>` lead when hero shows furigana, and an in-place **`Practice strokes` ↔ `Stroke order`** toggle on Kanji `Strokes`). Verdict Bar hosts a carved split button with primary Vermilion **`Next card ↵`** (dashed neutral during Mistake Delay) + neutral **`Tune ▾`** anchored `[popover="auto"]` menu (`1–4` hotkeys while open; `Easy` capped on `writing-misses`; `Tune` never bypasses Mistake Delay), plus symmetric calm ghost `undo`-icon escape hatches (`Mark incorrect` inline on Correct; `Mark correct / Undo` atop Desk on Wrong beside dashed `+ Add personal synonym`). Flip Back uses 2 equal neutral buttons (or 4 when `flip_four_buttons = true`). Opt-in `show_grade_tuning = true` expands the inline 4-button strip below the Verdict Bar.

---

## 6. Conceptual SQLite Schema & API Surface Blueprint (Slice 1A Reference)

Exact column constraints, indexes, and OpenAPI DTOs will be finalized during the Slice 1A pre-implementation API & DX review. All tables follow `BACKEND.md` invariants (`STRICT`, Unix epoch `INTEGER` timestamps, nominal `db.UserID` tenant isolation, `:execrows` mutations):

- **`srs_user_settings`**: Per-user FSRS-6 parameters, lesson budget, `learning_step_minutes`, `prereq_threshold_days`, `enabled_card_types_json`, `bury_siblings`, `show_grade_tuning`, `flip_four_buttons`, `rollover_hour`, `timezone`.
- **`srs_deck_enrollments`**: `(user_id, root_collection_id)` with `status` (`active | paused`), `priority`, nullable `enabled_card_types_json`, `daily_new_facets_limit`, `locale_override`.
- **`srs_cards`**: `id`, `public_id`, `user_id`, `entry_id REFERENCES lexicon_entries(id) ON DELETE CASCADE`, `card_type`, `facet_key`, `UNIQUE (user_id, entry_id, facet_key)`, FSRS-6 state columns (`state`, `stability`, `difficulty`, `due_at`, `last_review_at`, `reps`, `lapses`, `step`), `status` (`active | suspended | known`), `buried_until`, `origin_collection_id REFERENCES collections(id) ON DELETE SET NULL`, `origin_locale`, `learned_targets_json`.
- **`srs_review_logs`**: Append-only FSRS-6 review history keyed to `srs_card_id` and `user_id`.
- **Lesson / Review sessions**: Either extend `study_sessions.kind` or add dedicated SRS session storage—selected during the Slice 1A API DX review to keep ad-hoc practice cleanly separated from persistent FSRS mutations.

**Planned `/api/v1/srs/*` endpoint groups:**
- `GET / PATCH /api/v1/me/settings/srs` — read/update user SRS configuration.
- `GET / PUT / PATCH / DELETE /api/v1/srs/enrollments/*` — list, enroll, override facets/limits, pause, or un-enroll decks (with optional `suspendUnique` flag).
- `GET /api/v1/srs/summary` — global due/lesson counts plus per-deck coverage summary.
- `GET /api/v1/srs/lessons/candidates` — prerequisite-filtered, facet-budgeted eligible lessons (global or deck-filtered).
- `POST /api/v1/srs/lessons/triage` — bulk/single `Already know` (`known`) or `Skip` (`suspended`) actions.
- `POST /api/v1/srs/lessons/sessions` — start/advance/graduate a Lesson Intro + interleaved Learn-Check session.
- `GET /api/v1/srs/reviews/queue` — due review queue (global or deck-filtered) honoring sibling spacing/burying.
- `POST /api/v1/srs/reviews/{cardId}/grade` — submit FSRS-6 rating (`again | hard | good | easy`), append `srs_review_logs`, return updated card/interval.
- `PATCH /api/v1/srs/cards/{cardId}` — suspend, unsuspend, mark `known`, or reset progress.

---

## 7. Phased Delivery Roadmap

1. **Slice 1A — Backend FSRS-6 & Lesson/Review Engine:**
   - Pre-implementation API & DX review, Goose migration, `open-spaced-repetition/go-fsrs/v4` adapter, settings/enrollment/lesson/review services, Huma v2 routes, `make generate`, unit + SQLite + HTTP integration tests, and `make check`.
2. **Slice 1B — Visual `design-loop`:**
   - Static HTML/CSS light & dark mocks and screenshot sign-off for Lesson Intro sheets (including interactive progressive-fade stroke trace), Pre-Lesson batch/triage sheet, Home SRS Dashboard, Deck enrollment/coverage UI, and Review verdict/rating controls.
3. **Slice 1C — Frontend SRS Integration:**
   - `@momiji/core` + `@momiji/react` hooks and `web/` pages/components wired to Slice 1A APIs, plus unit/integration tests and live verification.
4. **Slice 2 — Cross-Deck & Power Features:**
   - Opt-in intra-facet delta lessons powered by `learned_targets_json`, multi-deck mnemonic & note switcher on card backs, `Learned` smart vocab discovery scope, Lexicon-only SRS (`origin_collection_id = NULL`), and per-user FSRS-6 weight optimization from `srs_review_logs`.
