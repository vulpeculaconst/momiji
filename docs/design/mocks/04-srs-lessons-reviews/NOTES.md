# Momiji Slice 1B — FSRS-6 Lessons & Reviews Visual Design Loop (`04-srs-lessons-reviews/`)

**Status:** Gate 4 — Ready for User Approval (do **not** promote into `web/` or begin Slice 1C until locked).
**Branch:** `feat/srs` (renamed from `feat/srs-slice-1a`).
**Interactive Workbench:** Open [`index.html`](index.html) (or preview standalone [`variant-a.html`](variant-a.html), [`variant-b.html`](variant-b.html), [`variant-c.html`](variant-c.html), [`variant-d.html`](variant-d.html), and [`svg-check.html`](svg-check.html)).

---

## 0. Variant D — Illustrated Hybrid Folio & WaniKani-Style Interleaved Flow (Added)

Added after initial Gate 4 review to incorporate the user's two requests:
1. **Variant D ([`variant-d.html`](variant-d.html)) — Illustrated Hybrid Folio**: Synthesizes the recommended best-of-breed layout across all 4 surfaces, anchored by an unboxed **Tatsutagawa woodblock frontispiece** on the Home screen:
   - **Home & All-Caught-Up**: Uses Momiji's real alpha-matted [`../../guide/illustrations/tatsutagawa-example.png`](../../guide/illustrations/tatsutagawa-example.png) floating directly on Warm Washi Light (`#FAF7F0`) and Charcoal Dark (`#141413` with an ultra-soft feathered mist behind dark brushwork per `DESIGN.md`). `All caught up` and `Lesson graduated` states use the token-themed `momiji-fallen-leaves` SVG (`--momiji-leaf-1..5`). *(Note: `image-generator` / `gemini-nano-banana-3` returned `HTTP 503 UNAVAILABLE` during this session; swap in fresh Nano Banana rasters once server capacity returns if desired.)*
   - **Pre-Lesson Hybrid**: Budget stepper + text-free proportional facet-block meter + wrapped chips + 3-way `Checklist | Focus stack | Lesson picker` switch + undoable `Triaged this session` drawer.
   - **Intro & Natural Quiz Flow**: Open continuous monograph scroll + sticky anchors + WaniKani-style docked bottom queue rail + `Ready for the quiz?` slide + Learn-Check Quiz + `Lesson graduated` summary (`SRSLessonGraduationResultDTO`: `8 cards graduated · First review in 15m`).
   - **Review**: Locked Variant D stationary card + Flush In-Place Verdict Bar + permanent inline recovery (`Mark incorrect` / `Mark correct · Undo` + `+ Add synonym`) + smooth `grid-template-rows` `Tune` (`T`) tray (`Easy` disabled/capped on `writing-misses`).
3. **Visual & Text Noise Distillation Pass (ALL 4 Variants A, B, C, D)**:
   - Stripped redundant counters & labels (`"38 reviews due · 14 lessons ready"` above buttons already carrying counts, `"4 total"`/`"4 decks"`/`"4 enrolled · 2 active"`, duplicate `"46 reviewed today"`/`"8 learned today"` in B, `"1 active batch"`, `"X due"` chips beside `Review (X)`, `#10`–`#40` priority badges on Home, `"Active"` badges on active rows, `"suspended"`/`"buried"` Home clutter, `"Open deck →"`, duplicate footer counts in Pre-Lesson, `"8× in 15m"` on Graduation grid).
   - Removed instructional filler copy & helper prose across Pre-Lesson, Intro, and Review (including `"You typed: bright"` echoes on Correct cards, Flip/ribbon helper captions, duplicate in-stage `.srs-scenario-bar` on A & B, and developer meta-notes in `shared-srs-data.js`).
   - Removed premature/out-of-context metadata (`FSRS-6 · 90% target retention`, `JLPT`/`Grade`/`strokes`/`Kangxi #`/`sourceCollectionTitle` chip clusters on Intro specimens, synonyms on Intro, `"Priority #10 · Locale EN"` on Deck heroes) and replaced raw internal strings (`below_stability`, `isIrregular`, `reusedFromKanji`, `radical_naming`).
   - Re-verified in Chromium: `0` console errors, `0` failed requests, `0` overflow & `0` `<44×44px` targets across all 8 Desktop `1280×900` views (and wrapped `.vd-nav` cleanly on `390px` mobile).
2. **WaniKani-Style Interleaved Lesson Queue across ALL 4 Variants (A, B, C, D)**:
   - Updated `M.INTRO_ENTRIES` in `shared-srs-data.js` from rigid `Radical → Kanji → Vocab` to a natural interleaved 4-item curriculum batch: **`明` (Kanji) → `時計` (Vocab) → `音` (Radical) → `紅葉` (Vocab)** (`8` total facets).
   - Placed **`Quiz`** naturally as the final slot on each variant's queue rail/strip (A & D docked bottom rail, B top sequence strip, C sticky left outline rail). Pressing `Next →` / `ArrowRight` advances seamlessly from the final step of `紅葉` onto an inline **`Ready for the quiz?`** transition slide, and `Start Quiz →` / `Enter` launches the Learn-Check quiz (`4/8 cleared`, `3 lookahead`).

---

## 1. Three Genuinely Distinct Design Variants

Each variant explores a fundamentally different **layout architecture, information density, and interaction model** across all four SRS surfaces while sharing the locked Tatsutagawa Folio palette (`web/src/styles/tokens.css`, Warm Washi Light / Neutral Charcoal Dark + `P2 · Autumn Nature` entity tokens) and exact Slice 1A API contracts:

| Surface | Variant A · Quiet Editorial Folio | Variant B · Direct-Action Study Studio | Variant C · Keyboard-First Scholar Ledger |
| --- | --- | --- | --- |
| **1 · Home SRS Dashboard & Deck Enrollment** | Unboxed asymmetric `1.55fr / 0.9fr` folio: quiet `Study` `<h1>` + inline CTAs (zero hero cards), active-lesson resume strip, gap+wash enrolled deck rows with inline `<details>` facet override drawers, `Today’s Ledger` `<dl>` aside, and Deck-page preview (`Review this deck` / `Learn this deck` / `Practice deck` / `Enroll`). | Dual study runway slabs (`Reviews 38` with `6 learning · 3 relearning · 29 review` breakdown bar + `Lessons 14` with embedded resume strip), inline today summary, and 2-column carved interactive deck cards featuring one-click `Writing: ON/OFF` pills and top-layer anchored `[popover="auto"]` Configure menus. | Compact single-row top command strip (`Review 38 →` / `Learn 14` / `Resume active (3/9)` / metadata) above an enrolled deck coverage matrix (`#10`–`#40`) with inline `44×44px` 6-facet toggle strips (`R · M · Rd · W · VM · VR`) and inline legend. |
| **2 · Pre-Lesson Sheet & 3-Way Triage** | Centered `42rem` single-column checklist sheet: facet-budget stepper (`− 10 facets +` + `Save as default`), `Auto-batch \| Lesson picker`, single-line desktop rows with inline 3-way `Learn / Already know / Skip` + optional per-facet `<details>`, and collapsible `Locked prerequisites (3)` with bypass checkboxes. | `18.5rem` sticky left control rail (preset tiles `6 · 10 · 15 · 20`, stepper, `Save as default`, queue mode, daily remaining bar, `Show prerequisite-locked` switch) + right live queue with 3-way segmented pills (`Learn \| Known \| Skip`) that auto-refill from the eligible pool and move triaged items to an undoable drawer. | Text-free proportional facet-block budget meter with wrapped entity chips below (`音·1`, `明·3`, `時計·2`, `紅葉·2`, `日·1`, `ありがとう·1`) + **one-card-at-a-time Focus Card-Stack** (`L` / `K` / `S` / `Z` shortcuts) in Auto-batch mode and filterable stability-bar Picker mode. |
| **3 · Lesson Intro (“Learn”) & Learn-Check** | Centered `44rem` stepped folio: stationary `--entity-tint` cap + entry switcher (`音 · 明 · 時計`) + horizontal underline `<Tabs>` (`focusgroup="tablist nomemory"` + `hidden="until-found"`) for Radical (1-step), Kanji (3-step with progressive-fade KanjiVG trace + read-only `vocab_kanji_readings`), Vocab (2-step with `<ruby>` furigana + reused/irregular hints), transitioning into Learn-Check quiz. | Side-by-side 2-pane studio: batch sequence strip across top, sticky left specimen + pinned guided stroke pad / constituent kanji cards, right underline tabs (`Meaning \| Reading \| Vocab & Notes`), single forward primary CTA (`Next item` on steps `< N`, `Start Learn-Check` on final step), transitioning to quiz. | **Open continuous monograph scroll** (zero hidden tabs): `13rem` sticky left outline rail (batch switcher + adaptive `IntersectionObserver` section anchors; horizontal strip on mobile) + uninterrupted `62ch` editorial flow with RichDoc v1 mnemonics, interactive guided trace, sentence-case reading/vocab tables, and Learn-Check launch card. |
| **4 · SRS Review Verdict & Rating Controls** | **Flush In-Place Verdict Bar** (`StudyVerdictBand` evolution): single-line Moss Pine / Oxblood bar directly under stationary Variant D cap, `hanko` left / cue right, prefix-free diff chips, calm delay lock pill, quiet `2 misses` badge on Writing pass, optional secondary `Tune:` row (`Hard · 1d` / `Easy · 7d`), inline `Mark incorrect` / desk-top `Mark correct / Undo` + `+ Add synonym`, and Flip 2- vs 4-button `.fsrs-strip`. | **WaniKani-Style Unified Rating Ribbon**: compact verdict status stripe (pass/fail, diff chips, `2 misses`, delay lock, inline escape hatches) directly above a calm neutral horizontal `.fsrs-strip` (collapses to 2-cell `Again \| Good` or `Missed \| Got it` when tuning is OFF; expands to 4-cell `1–4` with thin highlight + `↵` on the auto-mapped cell when ON). | **Minimalist Split-Commit Bar + On-Demand Tuning Tray**: quiet flush verdict bar with carved split button (`[Good · 4d ↵ \| Tune ▾]`), permanent `.vc-escape-bar` (`Mark incorrect` / `Mark correct · Undo` / `+ Add synonym`) outside the tray, smooth `grid-template-rows` expandable 4-button `.fsrs-strip` (with `Easy` disabled/capped on `writing-misses`), hairline delay sweep, and Flip 2- vs 4-button. |

---

## 2. Slice 1A DTO Contract Grounding (Zero Invented Fields)

Every field rendered across Variants A, B, and C traces directly to `internal/srs/dto.go`, `internal/srs/intro.go`, and `internal/srs/handler.go`:

| UI Element | Exact Slice 1A DTO & Field(s) |
| --- | --- |
| Global reviews/lessons due & today counts | `SRSGlobalSummaryDTO`: `dueReviewsCount`, `dueLearningCount`, `dueRelearningCount`, `dueReviewCount`, `buriedDueCount`, `availableLessonsCount`, `totalLearnedCards`, `knownCards`, `suspendedCards`, `reviewsTodayCount`, `lessonsTodayCount`, `nextReviewDueAt`, `activeLessonSessionCount` |
| Enrolled decks & revoked state | `SRSEnrollmentDTO`: `rootCollectionId`, `title`, `accessible`, `status` (`active\|paused`), `priority`, `overrideCardTypes`, `enabledCardTypes`, `effectiveCardTypes`, `dailyNewFacetsLimit`, `localeOverride` |
| Deck coverage & daily cap | `SRSDeckCoverageSummaryDTO`: `totalEntries`, `knownEntries`, `learnedEntries`, `inProgressEntries`, `newEntries`, `suspendedEntries`, `dueReviewFacets`, `newFacets`, `uniqueActiveCardCount`, `dailyNewFacetsUsed`, `dailyNewFacetsLimit`, `dailyNewFacetsRemaining` |
| Un-enroll confirmation checkbox | `DELETE /api/v1/srs/enrollments/{collectionId}?suspendUnique=true\|false` with `uniqueActiveCardCount` (*"Also suspend 42 unique cards"*) |
| Pre-lesson batching & locked bypass | `SRSLessonCandidatesResponseDTO`: `facetBudget` (`4..30`), `recommendedFacetCount`, `recommendedBatch`, `lockedEntries`, `missingPrerequisites` (`reason: "unlearned" \| "below_stability"`, `currentStability`, `requiredStability`), `coveredByIdenticalKanji`, `dailyNewFacetsRemaining`; `PATCH /api/v1/me/settings/srs` (`defaultLessonFacetBudget`); `POST /api/v1/srs/lessons/triage` (`mark_known \| suspend`); `POST /api/v1/srs/lessons/sessions` (`entryIds` bypass) |
| Lesson intro & RichDoc v1 | `SRSLessonEntryIntroDTO` (discriminated `radical\|kanji\|vocab`): `strokePaths` (real KanjiVG 109×109 from local dataset for `明`), `components`, `meanings`, `userSynonyms`, `readings` (`on\|kun\|nanori`), `furiganaSegments`, `senses`, `kanjiReadingHints` / `attachedVocab[].readings` (`reusedFromKanji`, `isIrregular`, `readingType`), RichDoc v1 `meaningMnemonic`, `readingMnemonic`, `deckNote` with `termHighlight` (`radical\|kanji\|vocab\|reading`) |
| Learn-Check quiz transition | `SRSLessonSessionDetailDTO`: `phase` (`intro\|quiz`), `progress` (`totalCards`, `clearedCards`, `remainingCards`, `firstTryCorrectCards`), `currentCard`, `upcomingCards` (up to 3 lookahead) |
| SRS review verdict, tuning & flip | `SRSReviewCardDTO`: `cardType`, `modality`, `intervalPreviews` (`again\|hard\|good\|easy` with `intervalSeconds`), `SRSSettingsDTO.showGradeTuning`, `SRSSettingsDTO.flipFourButtons`, `GradeSRSReviewRequestDTO` (`rating`, `modality`, `overridden`) |

---

## 3. Chromium Visual, Responsive, Interactive & SVG Verification

Served locally at `http://127.0.0.1:4173/docs/design/mocks/04-srs-lessons-reviews/` and inspected in real Chromium (`browser` subagent, `flash`):

- **Assets & Console**: `0` HTTP 404s; all 6 self-hosted `@fontsource` families loaded (`literata`, `atkinson-hyperlegible-next`, `zen-old-mincho`, `klee-one`, `biz-udpgothic`, `jetbrains-mono` Latin + JP subsets). Zero external CDNs, zero inline `<script>` / `onclick`.
- **Responsive & Touch-Target Audits**:
  - Desktop (`1280×900`, Light & Dark): `0` horizontal overflow and `0` `<44×44px` interactive targets across all 3 variants and all 4 surfaces after fixes.
  - Mobile (`390×844`, Light): `0` horizontal overflow on Variant A/B/C `dashboard`, `prelesson`, `review`, and Variant B `intro`; Variant B header fits all 4 nav links cleanly inside `390px`; Variant C `intro` horizontal jump pills scroll strictly inside their own container.
  - Interactive checks passed after fixing the P0 `onClick` lowercase event bug: `Un-enroll <dialog>` opens with `"Also suspend 42 unique cards"` + focused `Cancel` + `Esc` dismiss; Variant B `[popover="auto"]` Configure menu opens unclipped in Top Layer; Variant B `Known` triage live-refills queue and recalculates facet budget; stroke pad `Step` / `Pass 2 · Ghost` advances strokes cleanly; `Start Learn-Check` transitions to quiz (`4/9 cleared`, `3 lookahead`); Variant B `Show answer` button flips directly.
- **SVG Verification (`svg-check.html` at `16px`, `18px`, `48px`, Light & Dark)**:
  - *Superseded by §4.1:* All 5 initial icons have since been harmonized to 4 Momiji-native SRS glyphs (`play`, `pause`, `skip-forward`, `unlock`; duplicate `pen-line` retired in favor of `pencil.svg`) plus the real `momiji-mark.svg`, re-verified at `16px`/`18px`/`48px` in Light & Dark.
  - Empirically confirmed `DESIGN.md` rule: use ringless `entity-*-seal-sm` at `16–18px` and dotted-ring `entity-*-hanko` at `24–48px`.

---

## 4. `impeccable` Critique Summary & Fixes Applied

*Scanner note:* `impeccable detect` CLI binary (`0.1.51`) could not run in this sandbox (`IMPECCABLE_HOME` write + network blocked). Critique was executed by a dedicated `pro` review subagent across 22 rendered Chromium PNGs and all source files against `DESIGN.md` and `.agents/skills/impeccable/reference/{craft-floor,critique,audit,operate}.md`.

- **Pre-fix Nielsen Heuristic Scores (of 40):** Variant A **31/40 (Good)** · Variant B **24/40 (Acceptable)** · Variant C **24/40 (Acceptable)**.
- **P0 Fixed:**
  - `shared-srs-data.js`: `el()` used `k.slice(2)` instead of `k.slice(2).toLowerCase()`, silently dropping `onClick`/`onInput`/`onSubmit` listeners across all 3 variants.
- **P1 Fixed:**
  - Removed systemic River Prussian Indigo misuse from non-phonetic/non-focus UI in Variants B & C and `shared-srs-base.css` (kept Indigo strictly for `:focus-visible` and `rikusho-phonetic`).
  - Fixed Variant C `ありがとう · 1` packed-entries pill overflow (text-free proportional bar + wrapped chips below).
  - Fixed Variant B mobile `390px` header clipping (`Review` off-screen).
  - Fixed mobile `intro` grid container `min-inline-size: 0` across A/B/C.
  - Replaced raw camelCase labels (`showGradeTuning`, `flipFourButtons`) with plain learner copy (`Grade tuning (1–4)`, `4-button self-grade`).
  - Removed inaccurate `郷 → 響` phonetic cue from semantic compound `明` (and guarded `payload.phoneticExample` in all 3 variants).
  - Enforced `>= 44×44px` on `.btn-sm` (fixing Variant B `43×44px` `+/-` steppers).
  - Removed loud Vermilion border on Variant B's `Reviews` slab & calmed `.vb-fsrs-strip` auto-highlight to neutral surface ground; fixed dual primary CTAs & duplicate heading on Variant B `intro`.
  - Moved Variant C error recovery (`Mark incorrect` / `Mark correct · Undo` / `+ Add synonym`) out of collapsed tuning tray into permanent inline `.vc-escape-bar`, labeled chevron `Tune`, and disabled/capped `Easy` on `writing-misses`.
  - Tightened coverage bar contrast using `tokens.css` variables + `1px solid var(--color-border)` outer rim.
- **P2/P3 Applied:**
  - Widened `pause` SVG bars; replaced `rgb(0 0 0 / 0.4)` with `rgb(8 8 7 / 0.4)`; changed trace user stroke to Sumi ink; removed vertical T-junction border in Variant A `Today’s Ledger`; calmed repeated `sliders` icons & pre-lesson row `Learn` outlines; swapped Variant A cap top to `hanko` left / `cue` right; cleaned diff chips (no `wrong:`/`hit:`/`missing:` prefixes); hid raw `S`/`D`/`reps` telemetry and corner modality badges from learner caps; added progressive KanjiVG stroke-order thumbnail strips on `writing-misses` Back across A/B/C; changed Variant C review topbar to `Home` icon link; added `R · M · Rd · W · VM · VR` legend & sentence-case table headers.

---

## 4.1 Coherence & Momiji-Native Icon Harmonization Pass (All 4 Variants)

Executed after user review noted cross-variant drift and raw-Lucide icon mismatch:

- **Momiji-Native Icons (`shared-srs-data.js` & [`svg-check.html`](svg-check.html))**:
  - Replaced placeholder headers with the real `momiji-mark.svg` (`viewBox="0 0 32 32"`, `--mark-vein`).
  - Harmonized the **4 new SRS utility icons** (`play`, `pause`, `skip-forward`, `unlock`) to match `packages/icons/src/*.svg` grammar (`stroke-width="1.75"`, zero `<polygon>`, `rx="1.75"` on `pause` bars, rounded quadratic `Q` curves on `play`/`skip-forward`, and `unlock` sharing `lock.svg`'s exact `<rect x="4" y="11" width="16" height="10" rx="2"/>` body + shackle arc center/radius so state toggling has zero jump).
  - **Retired duplicate `pen-line`** in favor of production `pencil.svg` across all variants.
- **Cross-Variant Coherence & Hierarchy Fixes**:
  - Aligned header navigation to `.mode-tabs` (`2.5px` Vermilion active underline) with real `momiji-mark` across A, B, C, and D; Variant D dropped the redundant 4th `Session` tab so `Study / Lessons / Review` fits on a single row at `390px` mobile.
  - **Canonical KanjiVG stroke-order strip (`M.createStrokeOrderStrip`)** adopted across A, B, C, and D (matches `StrokeOrderDiagram.tsx`: `viewBox="-2 -2 113 113"`, dotted crosshair, Sumi prior + Vermilion active + haloed start dot, zero visible numerals).
  - **Option A card cap** (`hanko` left, tracked cue right) aligned across A, B, C, and D; corner entity/modality badges omitted.
  - **Variant D Review locked 3-zone stack** (`Cap → Verdict Bar → Desk`): fixed Flip Front `<rt>` furigana leak (`0` `<rt>` elements when unrevealed, button labeled `"Reveal Answer"` / `"Missed it"` / `"Got it"`), placed `2 misses` in the Verdict Bar, kept text-only `Mark incorrect` inline on Correct and `Mark correct / Undo` + `+ Add synonym` atop Desk on Wrong, and moved the `T` `Tune` tray inside the Verdict Bar (`Easy` capped on `writing-misses`).
  - **Variant C Review**: removed the 4th `.vc-escape-bar` strip (recovery moved inline / atop Desk to match A & D), aligned Option A cap, capped `Easy` on `writing-misses`, and removed a dead `syncToolbar()` branch.
  - **Variant B & A**: demoted deck `Review (X)` pills to `.btn-secondary` (single `.btn-primary` on Home), flattened nested bordered wells, removed redundant seals on `originKanji` / constituent chips, and aligned `Reveal Answer` / `Missed it` / `Got it` labels.
  - **Tatsutagawa dark-ground mist**: softened `tatsutagawa-example.png` radial mist (`0.11 → 0.03 → transparent`) on Charcoal Dark (`svg-check.html` + Variant D Home).
- **Latest Chromium Verification (Passed):**
  - `0` console errors, `0` failed requests, `0` horizontal overflow, `0` `<44×44px` targets across Desktop (`1280×900`) and Mobile (`390×844`) checks: `svg-check-harmonized.png` (Light + Dark `16/18/48px`), `vd-home-coherent.png`, `vd-home-mobile-coherent.png`, `vd-review-correct-coherent.png`, `vd-review-wrong-coherent.png`, `vd-review-writing-coherent.png`, `vb-home-coherent.png`, and `vc-review-wrong-coherent.png` (plus `0` `<rt>` verified on Variant D unrevealed Flip Front).
  - *Minor non-blocking note:* On `vc-review-wrong-coherent.png`, `Reviewing... 1.5s` inside the dashed delay-locked button sits slightly tight horizontally. Also, direct URL `?reviewState=flip` on Variant D opens the revealed Flip Back, while clicking `Flip` in the toolbar opens the unrevealed Flip Front.

---

## 5. Step 4 Decision Matrix (Recommended Hybrid vs. Pure Variant)

| Surface | Recommended Direction | Rationale |
| --- | --- | --- |
| **1 · Home & Deck Enrollment** | **Variant A (Quiet Editorial Folio)** | Calmest for 30–60 min study sessions; zero hero-metric clutter; clean `<details>` deck overrides. Optionally adopt B's anchored `[popover="auto"]` Configure menu for quick single-tap facet toggles and C's subtle `R`/`L` shortcut hints. |
| **2 · Pre-Lesson & 3-Way Triage** | **Hybrid A + C (with B’s Undo drawer)** | Default to A's calm single-row checklist; offer optional toggle to C's keyboard-first Focus Card-Stack (`L`/`K`/`S`/`Z`) and proportional facet meter; include B's live-refill `Triaged this session` undo drawer. |
| **3 · Lesson Intro & Learn-Check** | **Variant C (Open Continuous Monograph Scroll)** | Matches `DESIGN.md`'s locked `KanjiDetailPage`/`VocabDetailPage` open-scroll rhythm with sticky outline rail (no hidden tab friction on desktop), paired with A's progressive-fade trace widget and single forward CTA (`Next entry` → `Start Learn-Check` only on final item). |
| **4 · SRS Review Verdict & Rating Controls** | **Variant A Flush In-Place Verdict Bar + optional C `T` Tuning Tray** | A's flush bar is calmest, shortest vertically, keeps recovery inline, and directly extends production `StudyVerdictBand`. Adding C's smooth `grid-template-rows` expandable `Tune` tray (`T`) gives power users 1-key `Hard`/`Easy` overrides without moving the cap or cluttering default sessions. Reject B's two-band ribbon as default. |

---

## 6. Locked Candidate Mock & Final Senior Web Designer Sign-Off (`locked.html`)

Built [`locked.html`](locked.html) / [`locked.css`](locked.css) / [`locked.js`](locked.js) as the synthesized candidate (now the default view in [`index.html`](index.html)):

- **Surface 1 · Home (`dashboard`):** Variant A unboxed `1.55fr / 0.9fr` editorial folio (zero Tatsutagawa hero on active daily Home; gap + hover-wash deck rows with zero straight `1px` rules). Single `.btn-primary` `Review 38 due` (`R`), `.btn-secondary` `Learn 14 ready` (`L` — opens Intro directly, no Pre-Lesson gate), quiet `Lesson picker` link, `Resume` strip, and `Today’s Ledger` aside. One `Configure` button per row opens a top-layer anchored `[popover="auto"]` menu (`Writing` at top; `Un-enroll` opens `<dialog>` with `"Also suspend X unique cards"`; revoked decks disable non-removable controls). Alternate states: `All caught up` (`momiji-fallen-leaves`) and `Empty (0 decks)` (unboxed `tatsutagawa-example.png` with soft Dark mist).
- **Surface 2 · Optional WaniKani-Style Lesson Picker (`picker` / alias `prelesson`):** Unboxed header (search, `All | Radicals | Kanji | Vocab`, `Show locked (3)`, `Batch size` stepper + `Save as default`), grouped `--entity-tint` squircle tiles (`Radicals → Kanji → Vocab`, group `Select all`, glyph + 1-line gloss + `Nf` badge; locked tiles open `<dialog>` with prerequisite stability bars + bypass), sticky bottom selection bar (proportional entity-color facet meter + `Start lesson`, `Already know`, `Skip`, `Clear`), and Undo toast that restores both items and selection state.
- **Surface 3 · Lesson Intro & Direct Quiz (`intro`):** Variant A `44rem` folio, distraction-free topbar (`Home | 1 / 4 + 2px bar | Settings`), zero bottom queue rail, zero `"Ready for the quiz?"` interstitial slide (`Start quiz →` on final item's last tab launches Quiz `4 / 8` directly). Radical Intro (`音`) renders all `positions[]` in neutral `.badge.study-position-chip` using all 9 bundled verbatim `position-*.svg` icons (`packages/icons/src/position-*.svg`). Shared `EntryInfoTabs` is facet-aware (`Incremental: 明 Writing-only` auto-opens `Strokes & Vocab` with `NEW` badge); `deck_note` renders once beneath the tab panel.
- **Surface 4 · SRS Review (`review`):** Locked 3-zone stack (`Cap → Verdict Bar → Desk`, zero straight `1px` inner borders). Option A cap (`hanko` left / cue right, `0` `<rt>` on unrevealed Flip Front). Flush Verdict Bar with `Correct · 4d` / `Incorrect · 15m`, `2 misses` chip + `Mark incorrect` on `writing-misses`, Mistake Delay lock pill (`Tune` never bypasses Mistake Delay), and carved split button **`[Next card ↵ | Tune ▾]`**. `Tune ▾` (`T`) opens a top-layer anchored `[popover="auto"]` menu (zero Desk jump; `1–4` hotkeys active while open; `Easy` disabled/`capped` on `writing-misses`; opt-in `Always show rating buttons` expands Variant C's inline `.fsrs-strip` with `--duration-normal`). Flip Back uses 2 equal neutral buttons (`Missed it · 15m` | `Got it · 5d`). Wrong-answer recovery (`Mark correct / Undo`, `+ Add personal synonym`, prefix-free diff chips) sits pinned above a tapered inset divider and shared `EntryInfoTabs` auto-opens the tab matching `cardType` / `facetKey`.
- **Shared Contract Alignment (`shared-srs-data.js`):** Bundled all 9 `position-*.svg` icons + `POSITION_META` / `getPositionIconName` / `getPositionLabel`; aligned `facetKey` strings to `00020_init_srs.sql` (`name`, `meaning`, `reading:on`, `writing`, `reading:vocab`); added `targetFacets` on `INTRO_ENTRIES` and `divider()` helper; renamed `"deck synonym"` → `"personal synonym"`.
- **Senior Web Designer Sign-Off & Fixes Verified in Chromium:**
  - Verdict: **Approved with polish fixes** (0 P0 blockers). All 6 P1 fixes + P2 refinements applied and re-verified (`0` console errors, `0` failed requests, `0` horizontal overflow, `0` `<44×44px` interactive targets including `44×44px` mobile `.srs-brand`):
    1. Review Back `autoTab` derived from `cardType` / `facetKey` (`typed-wrong` `紅葉` and `flip` `時計` now auto-open `Meaning`).
    2. Open `[popover="auto"]` (`Configure` / `Study options`) persists open across stepper and checkbox `renderAll()` updates.
    3. Lesson Picker `Already know` / `Skip` → `Undo` restores both items and selection state (`4 selected · 8 / 10 facets`).
    4. Mobile `390px` `.srs-brand` `<a>` fixed to `44×44px`; `Configure` stays right-aligned inline on every Home deck row.
    5. Replaced undefined `--duration-base` with `--duration-normal` (`220ms`); replaced raw `5px` radii with `var(--radius-code)`; disabled non-removable controls on revoked decks; added `.lk-tile-check` breathing room and `@media (forced-colors: active)` rules; wired `Enter` to `Next card` on Review Back.
  - **Fresh screenshots verified:** `step_752_shot_{1..5}`, `step_758_shot_{1..6}`, `step_763_shot_{1..5}`, `step_786_shot_{1..4}`, `step_799_shot_{1..3}`, `step_806_shot_{1..2}`, `step_809_shot_{1..2}`, `step_818_shot_{1..3}`, and `step_827_shot_{1..2}` (`lk-final-mark-incorrect-pass.png`, `lk-final-mark-correct-wrong.png`).
  - **Final Polish Pass (`LOCKED` by Senior Web Designer — 0 P0 / 0 P1):**
    - **`Next card ↵` primary Vermilion:** Styled `.lk-split-main` with production `.btn-primary` tokens (`--color-accent-fill` / `--color-accent-hover` / `--detent-primary`); dashed neutral when locked during Mistake Delay; `Tune ▾` remains calm neutral carved paper.
    - **Separate `Strokes` + optional `Vocab` tabs:** Kanji `Strokes & Vocab` split into `Strokes` and optional `Vocab` (shown only when `attachedVocab.length > 0`, skipped by `Next →` so learners aren't forced through it).
    - **Compact `Guided ▾` trace selector & dots-only progress:** Replaced `"Pass 1/2/3"` strip with an anchored `[popover="auto"]` **`Guided ▾`** menu (`Guided` / `Ghost` / `Free`); removed duplicate visible `"Stroke 1 of 8"` text (dots-only for `<= 14` strokes, single `1 / N` counter for `> 14` strokes, full status kept in `.visually-hidden`).
    - **On-demand `Practice strokes` ↔ `Stroke order` toggle:** Review Back `Strokes` tab defaults to the canonical 8-panel KanjiVG strip with a quiet `Practice strokes` button that toggles in-place to the interactive `Guided ▾` trace pad (`← Stroke order` returns).
    - **Symmetric calm ghost escape hatches:** Both `Mark incorrect` (inline on Correct Verdict Bar) and `Mark correct / Undo` (atop Desk on Wrong next to `+ Add personal synonym`) use matching calm ghost styling + `undo` icon with zero underline.
    - **Final noise trim & null-guards:** Removed duplicate `.lk-ruby-lead` on Review Back `Reading` tab (plus fixed `wrap.append(null)` and `dotRow` null-guards in `locked.js` and `shared-srs-data.js`), removed Lesson Picker filler subtitle, omitted disabled `← Back` on Intro step 1, tightened `All caught up` to `"Next review at 12:00."`, and tightened mobile `390px` `.lk-entry-tabs .srs-tab` padding so all 4 Kanji tabs fit cleanly on 1 row.
  - **Slice 1C carry-overs:** Add additive `targetFacets` to `SRSLessonEntryIntroDTO` (zero DB migration), update `SRS_DESIGN.md` §4.3 (optional Picker) & `DESIGN.md` (tabbed Review Back + `[Next card | Tune]` split bar), wire `useAnchorPopover` fallback alongside CSS Anchor Positioning, manage focus when toggling `Practice strokes` ↔ `Stroke order`, ensure Vocab Reading Review Backs populate `heroRuby` when `hideRubyLead` is set, drop unused `isFirstStep`/`isLastStep` vars, wire `ArrowRight`/`ArrowLeft` on Intro, confirm hover/focus affordance on borderless `Mark incorrect` over Moss Pine, and swap mock header nav back to production `AppShell`.
