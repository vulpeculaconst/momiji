# Authoring & Study UX Findings — Reference Course Evaluation

> **Status: Active backlog / design notes (2026-12-22)**
>
> Captures concrete findings from building Momiji's interactive `/guides`, seeding a representative 3-lesson bilingual (`en` + `de`) reference course + compact subset deck on the local dev setup, auditing auto-added radicals, and evaluating how decks and study sessions feel for real authors and learners.

Related specs: [LEARNING_MODEL.md](LEARNING_MODEL.md), [CARD_DESIGN.md](CARD_DESIGN.md), [DESIGN.md](../design/DESIGN.md).

---

## 1. Reference Decks Used for Evaluation

Both decks live on the local dev instance (`http://127.0.0.1:5173`), authored by the local `momiji_curator` account (`curator` role, credentials stored strictly in gitignored `.env.local`), **published**, and shared with `admin` (`editor`):

| Deck | ID | Structure & Purpose |
| :--- | :--- | :--- |
| **Everyday Nature & Campus — Bilingual Reference Course** | `gP8h80ZGp34tupap` | 3 nested bilingual lessons (`en` + `de`, `primaryLocale: "en"`, `defaultIncludeComponents: "direct"`, `defaultSkipEarlierItems: true`):<br>• **Lesson 1 (`qktM6D7YvzNy2mHP`)**: `木`, `水`, `火`, `日` (multi-reading `ニチ` + `ひ`) + attached vocab + standalone *jukujikun* `今日`<br>• **Lesson 2 (`RWaKvgAMiloTw3ih`)**: `林`, `森`, `海`, `生` (1 anchor reading `セイ` + attached `学生`, `生きる`, `生まれる`, `先生`)<br>• **Lesson 3 (`xrEA3xmx7thPwB3Y`)**: `学`, `校`, `食` (*Via vocab only*, `0` isolated readings + `食べる`, `食事`, `食堂`), `飲` + standalone *jukujikun* `大人` |
| **Quick Study Subset: 氵・生・学生 (EN/DE)** | `JgpDIgES0h10bzzi` | Compact 4-item deck (`氵`, `生`, attached `学生`, standalone `今日`) covering **all 6 v1.5 study card facets** in one short practice session |

---

## 2. Auto-Added Radicals Audit (`includeComponents: "direct"`, `skipEarlierItems: true`)

Exact component-expansion output from seeding Lessons 1–3:

| Lesson | Submitted Kanji | Auto-Added Radicals | Skipped by Layer 1 Equivalence | Assessment |
| :--- | :--- | :--- | :--- | :--- |
| **Lesson 1** | `木`, `水`, `火`, `日` | *(none)* | *(none)* | **Good** — primitive characters have no redundant dependencies. |
| **Lesson 2** | `林`, `森`, `海`, `生` | `氵` (*Three-Dot Water*), `母` (*Mother*), `毋` (*Do Not*), `乙` (*Second*) | `木` (*Tree*), `水` (*Water*) | **Mixed** — Layer 1 correctly skipped `木` & `水` (already kanji in Lesson 1) and kept distinct variant `氵`. **Noise:** `海` pulled in **both** visual component `母` **and** historical Kangxi classifier `毋`, plus sub-stroke artifact `乙`. |
| **Lesson 3** | `学`, `校`, `食`, `飲` | `子` (*Child*), `⺌` (*Small Top*), `冖` (*Cover*), `父` (*Father*), `亠` (*Lid*), `欠` (*Lack*) | `木` (*Tree*) | **Good** — clean mnemonic building blocks; same-batch equivalence kept kanji `食` instead of adding a duplicate radical `食`. |

> [!NOTE]
> `CoveredCollectionItemDTO` returns the covering lesson as a nested `coveredByCollection` object (`CollectionNavRefDTO`), so there is no missing title bug in the backend DTO.

---

## 3. Design Direction: Nesting Auto-Pulled Radicals Under Kanji (Like Vocab)

**Proposal (user feedback):** When a radical is auto-added as a component dependency of a kanji, **nest it under that kanji in the deck view/editor** — parallel to how vocabulary attaches under a parent kanji — instead of dumping flat top-level radical rows above the kanji.

### Why This Helps
1. **Immediate causal clarity**: Seeing `子`, `⺌`, and `冖` grouped right beneath `学` explains *why* those radicals exist in the lesson.
2. **Cleaner scanning & representative decks**: Top-level lesson rows read cleanly as the author's curriculum (`学 → 校 → 食 → 飲`) instead of interleaving 6–10 auto-added radical rows between them.
3. **Easier cleanup & curation**: Removing a kanji can clearly surface/offer cleanup of its auto-pulled radicals that aren't used elsewhere in the lesson.

### Key Differences from Kanji → Vocab to Design Carefully

| Concern | Kanji → Vocab | Kanji → Auto-Pulled Radical (Component) |
| :--- | :--- | :--- |
| **Cardinal relationship** | 1 parent kanji per word (optional attachment). | **Many-to-many**: one radical (e.g. `氵`) can be shared across multiple kanji in a single lesson (`海`, `泳`). Keep **one canonical `collection_items` row per deck**, nested under the **first** kanji that introduced it (later kanji link to it quietly via component chip / Layer 1 coverage). |
| **Visual separation inside an expanded kanji** | Single indented list of vocab rows (`Aizome` Slate Blue). | Keep two unmistakably separate sub-groups inside the expanded kanji: **Components** (`Matsu-Ba` Forest Olive, e.g., compact `"Built from"` sub-band) vs. **Vocabulary** (`Aizome` Slate Blue) so prerequisites never blur with reinforcing words. |
| **Manual overrides** | Attach / move / detach non-destructively. | Allow detaching an auto-pulled radical to top-level (for radical-first decks) or removing unwanted historical/sub-stroke radicals cleanly without deleting the parent kanji. |
| **Study & Intro order** | `Kanji → Attached Vocab` (kanji introduced before words). | **Inverted from visual authoring list**: even when nested visually beneath the parent kanji for calm curation, study/intro queues **MUST introduce attached radicals *before* their parent kanji** (`Radical → Kanji → Vocab`). |
| **Backend schema & API** | Currently enforced strictly by `collection.item.parent_vocab_only` (`internal/collections/service_items.go:308,1119`). | Relax `parent_vocab_only` to allow `kind = 'radical'` (and potentially `kind = 'kanji'` sub-components) with an explicit `parent_role` (`'vocab' | 'component'`) or rely on child `kind` + `added_as_component`. Keep `parentEntryId` strictly acyclic and same-collection. |

### Companion Authoring Improvements
1. **Batch-add component preview checklist (P1)**: Before committing `includeComponents`, show a lightweight toggleable chip strip (*"Also adding 4 components: `[x] 氵`, `[x] 母`, `[ ] 毋`, `[ ] 乙`"*) so authors drop noisy radicals in one click instead of deleting them row by row afterward.
2. **Separate visual components from historical Kangxi classifiers & adopt hybrid extraction (P1)**:
   - In `expandComponentClosure` (`internal/collections/components.go`), distinguish `kanji_components` (modern visual pieces like `母`) from `kangxi_radical_id` (historical classifiers like `毋`). Default `direct` to visual components (making Kangxi-only fallback only apply when `kanji_components` is empty) so `海` no longer drags in both `母` and `毋`.
   - **Hybrid KanjiVG-first → KRADFILE fallback (user preference)**: Do not blindly blacklist stroke radicals like `丨`, `丶`, `ノ`, or `亅` — they are genuinely structural in characters such as `中`, `太`, and `犬`. Instead, prefer KanjiVG direct structural `<g>` children first (eliminating deep leaked fragments like `乙` inside `毎` in `海` while keeping true direct strokes), and fall back to KRADFILE only when KanjiVG lacks the kanji, optionally paired with the Quick Add preview checklist above.
3. **Calm "no new components" feedback (P2)**: When adding primitive kanji like Lesson 1 (`木`, `水`, `火`, `日`) with component expansion on, show a quiet confirmation note (*"No new component dependencies needed"*).
4. **Guided first-deck onboarding (P2 — evaluated during `/guides` plan)**:
   - **Option A**: Goal-based presets in the Create Deck modal (`Course / Textbook`, `Book / Media Mining`, `Custom List`).
   - **Option B**: Inline dismissible starter checklist inside empty `CollectionEditPage` (add kanji with sample chip → review anchor reading → attach vocab → practice).
   - **Option C**: Optional one-click *"Create example deck"* on empty `/decks`.
   - Avoid multi-step wizard modals that duplicate `QuickAddBar` / `SmartVocabPicker`.

---

## 4. Guides Verification Findings (Already Implemented & Fixed)

- Built `/guides` and `/guides/:slug` with `@mdx-js/rollup`, 6 lazy-loaded Workbox-precached EN/DE chunks, zero inline `style` attributes, exact EN/DE anchor parity, 12/12 passing Guides/Demo tests, and zero console/CSP errors in Chromium.
- **Polish caught during live Chromium verification (fixed)**:
  - Switched desktop sticky TOC active highlight purely to `.guide-toc-link[aria-current="true"]` via `IntersectionObserver` — fixed duplicate adjacent highlights in Chrome and eliminated the `lightningcss` `:target-current` build warning.
  - Added `white-space: nowrap` to `.guide-study-card-host .btn` so `Hint 0/2` stays single-line inside the Writing card sandbox.
- **Minor follow-up note**: On unauthenticated instances where `publicLexiconRead` is `false`, `Guides` sits in the footer (not the top header, since `<nav className="site-header-nav">` hides when `showLexiconNav` is `false`). Revisit if guests should also see a top-header `Guides` link before signing in.

---

## 5. Live Learner-Flow Review (`gP8h80ZGp34tupap` & `JgpDIgES0h10bzzi`)

Walked all 3 lessons in **EN** + **DE** and completed **all 8 Practice cards** on `JgpDIgES0h10bzzi` to the Session Summary screen (`50` network requests, **0** console errors, **0** CSP violations, **0** `>=400` responses).

### What Works Well
- **Visual calm & entity recognition**: Warm parchment palette, distinct per-entity tints & Hanko stamps (`Matsu-Ba` Radical, `Kaki` Kanji, `Aizome` Vocab), and minimal card fronts make switching between all 6 card types effortless.
- **Non-penalizing Katakana guard & WanaKana conversion**: Typing hiragana `せい` on `生` *On'yomi* showed `"Please use Katakana."` without failing or advancing; typing `sei` converted cleanly to `セイ` and graded Correct.
- **In-place `<ruby>` furigana & constituent chips**: Vocab card backs (`今日`, `学生`) reveal furigana directly above each kanji alongside clickable constituent Kanji chips, mnemonics, and author Deck Notes.
- **Kanji Writing (`生`) scaffolding**: Progressive `Hint 0/3 → 3/3` (stroke dots + count → component pill → ghost stroke + start dot), `Focus canvas`, and post-grade KanjiVG step-by-step diagrams feel calm and supportive.
- **Escape hatches & additive personal aids**: `I don't know` → `Mark correct` (with `Undo`), one-tap synonym add, and inline `Add yours` personal mnemonic editors are forgiving and unobtrusive.
- **Layer 1 equivalence & *Via vocab only* clarity**: Lesson 2 cleanly skipped redundant radical `木` before `林`/`森`; Lesson 3 clearly showed `食`'s `Via vocab only` state with attached `食べる`, `食事`, and `食堂`.

### High-Impact Bugs & Learning-UX Improvements (P1)
1. **Vocab Senses mix EN & DE into the same list** *(Bug)*:
   - On `今日` and `学生` card backs, English and German senses appear in the same numbered list: **EN** shows blank numbered lines (`3.`, `4.` on `今日`; `2.`, `3.` on `学生`), while **DE** shows both languages together (`1. today; this day` … `3. heute`).
   - *Fix*: Filter `senses` strictly by `activeLocale` (with explicit fallback only when `activeLocale` has zero glosses) when building vocab study card payloads.
2. **Parenthetical glosses break fair grading (`学生` Meaning)** *(Bug)*:
   - Typing `"student"` on `学生` was marked **Incorrect** because Sense 1 is `"student (esp. a university student)"` and deck synonyms only listed `"pupil"`.
   - *Fix*: Strip/accept parenthetical qualifiers during meaning evaluation (e.g. `"student (esp. a university student)"` accepts both `"student"` and the full string).
3. **Vocab reading defaults to ALL canonical readings (`今日` Reading)** *(UX)*:
   - Even with a deck note saying *"read きょう as a whole word"*, the `今日` card front required **4 stacked `ひらがな` boxes** (`きょう`, `こんにち`, `こんち`, `こんじつ`) and refused submitting `きょう` alone.
   - *Fix*: Apply the same `1` primary/common anchor reading default (or `any_one` option for multi-reading vocab!) that kanji already use, and avoid forcing archaic/rare alternate readings unless explicitly enabled.
4. **DE `Guides` tab wraps at `1056px` (`66rem`)** *(Responsive Bug)*:
   - In EN at `1280px` & `1056px` and DE at `1280px`, all 5 desktop tabs stay on one line. At **`1056px` in DE**, **`Leitfäden`** wraps onto a second row, expanding the header height.
   - *Fix*: Slightly widen the desktop-to-mobile nav breakpoint in `AppShell.css` (e.g., `66rem` → `72rem`) or tighten `.mode-tab` horizontal padding around `66rem`.
5. **Duplicate deck synonyms on kanji prompts** *(Bug)*:
   - `生` displayed `"life, genuine, birth, genuine"` (`"genuine"` duplicated) on *On'yomi* and *Writing* prompts because a deck synonym matched an existing canonical meaning without deduplication.
   - *Fix*: Deduplicate normalized meanings/synonyms when building card prompt strings.

### Polish, Data Quality & Bilingual Rough Edges (P2)
1. **DE Wadoku gloss ranking produces noisy/unusable prompts**:
   - Examples observed live: `生` writing prompt showed **9 senses** starting with `"roh, frisch, unvermischt, live, aus erster Hand, Bargeld (Abk.)…"`; `木` = `"Schlaghölzer"`; `林` = `"Hayashi"` (surname); `森` = `"Mori"` (surname); `生きる` = `"Ikiru - Einmal wirklich leben…"`; `飲` untranslated (`"drink"`); `日本` = `"Japan (Inselstaat in Ostasien; ca. 127 Mio. Einwohner)"`.
   - *Fix*: Cap prompt glosses cleanly (e.g., top 2–3 concise senses, strip encyclopedic parentheticals), prefer non-proper-noun/non-film-title senses in Wadoku import, and let authors quickly override primary gloss in deck overlays.
2. **EN `校` primary gloss is `"exam"`** instead of `"school"` (despite attached `学校`/`高校`) — same core gloss-ranking/curation lesson.
3. **DE terminology consistency**: Primary study button reads `"Deck üben"` while nav/breadcrumbs/placeholders read `"Stapel"` (`"Zurück zu Stapel"`, `"Stapeleinträge filtern"`). Align on one term.
4. **Practice launch modal vertical scrolling at `800px` height**: `Grading & strictness` falls below the fold inside the modal. Tighten spacing or move secondary toggles into compact rows so the CTA + strictness fit calmly.
5. **Inline `Add yours` mnemonic hides curated mnemonic**: Keep the deck/canonical mnemonic visible above or beside the textarea while writing a personal variation.

### Backlog / Future Ideas (P3)
- Course-level **author-editable localized titles/descriptions** (`en`/`de`) so deck headers switch language seamlessly alongside item overlays (currently root/child titles & `deckNote` remain single-language).
- **Subtle `"component"` / `"built from"` visual grouping** (or nesting under parent kanji per Section 3) plus Kangxi-only deduplication (`母` vs. `毋` on `海`).
- Optional **unauthenticated top-header `Guides` link** if guests on private-lexicon instances should discover `/guides` before scrolling to the footer.

---

## 6. Senior Web Designer & Deck Creator Visual Audit (2026-12-22)

Follow-up visual and interaction audit after landing hybrid KanjiVG component extraction (`81ba167`), backend `parent_role` nesting & preview contract (`0ac7235`), Quick Add preview chips (`3700acb`), and nested `Built from` / `Vocabulary` sub-bands (`92cd40c`).

### Verified Alignment Wins
- **Unified specimen rail & row centering**: Vertically centered `.reorder-controls` (`align-self: center; align-items: center`), tightened `.deck-kanji-main-col` / `.deck-kanji-title-btn`, and paired `.deck-flat-lead` + `.deck-rail-spacer` so Kanji, Radical, and standalone Vocab rows share a single vertical specimen rail in both Edit and mixed View modes.
- **Calm sub-band separation**: Nested `Built from` (`Matsu-Ba` Forest Olive) and `Vocabulary` (`Aizome` Slate Blue) sub-bands read cleanly beneath their introducing kanji without losing study-order prerequisite semantics.

### P1/P2 Fixes Landed in This Pass
1. **P1 — Invisible closed `KanjiReadingsPopover` occluding clicks**: Removed unconditional `display: grid;` on `.deck-readings-popover` (which overrode `.momiji-popover-panel { display: none; }`) and scoped `display: grid;` strictly to `:where(:popover-open, .\:popover-open, [data-open="true"])`, matching `AppShell.css`. Added defense-in-depth `pointer-events: none;` on closed `.momiji-popover-panel` and `.momiji-combobox-popover` panels (enabled with `pointer-events: auto;` only when open).
2. **P2 — Border semantics respecting `DESIGN.md`**: Kept `:disabled` controls (`Move up` / `Move down`, etc.) at `opacity: 1` with `1.5px dashed var(--color-border-strong)` per `DESIGN.md`. Updated interactive `.btn-suggest, .token-suggest-btn` rims from `1.5px dashed` to a solid subtle rim (`color-mix(in srgb, var(--entity-border, var(--color-border-strong)) 85%, transparent)` — clearing `>= 3.0:1` across all light/dark surfaces and entity tints, while keeping `1.5px dashed` exclusively for `:disabled`).
3. **P2 — Mobile toast & bottom-nav clearance**: Nudged mobile `.toast[popover]` (`<= 66rem`) `inset-block-start` to `calc(4.5rem + env(safe-area-inset-top, 0px) + var(--toast-offset, 0px))` so toasts clear the sticky header controls. Increased mobile `.site-main` bottom padding (`var(--space-12)`), `scroll-padding-block-end` (`6rem` + safe area), and `.site-footer` bottom clearance (`6.5rem` + safe area) above the fixed `.mobile-bottom-nav`.
4. **P2 — Guides prose polish**: Replaced raw `` `skipEarlierItems` `` in `en/deck-authoring.mdx` and `de/deck-authoring.mdx` with the creator-facing setting label (*Skip items from earlier decks* / *Einträge aus früheren Stapeln überspringen*) while preserving identical EN/DE heading anchor IDs.
5. **Companion Quick Add UX fixes** (tracked separately on `@quickadd-ux-fix`): `All`-scope component preview for exact kanji matches, wider desktop popover bounds, responsive toolbar wrapping at `1056×800`, shorter EN/DE search placeholders, and comfortable mobile preview-chip tap heights.

### Minor Follow-Up Notes
- **Dark-mode muted monospace contrast**: Double-check muted monospace metadata (counts, slugs, version strings) against `--color-surface-elevated` / `--color-surface` under dark mode if any small-size glyphs appear visually soft.
- **Guide `"Loading guide…"` flash**: Lazy-loaded MDX guide chunks briefly show `"Loading guide…"` on cold navigation; consider keeping the previous article visible or adding a quiet transition if users notice it during rapid switching.

### P3 Creator Workflow Upgrades
- **20+ kanji lesson organization**: Add lightweight section dividers or a quick *"Collapse others"* action inside `CollectionEditPage` so long lessons remain calm to scan and curate without excessive scrolling.

---

## 7. UHH Semester 1 (Unit 1 & 2) Live Validation & Backlog (2026-12-23)

Live kanji-only, multi-reading validation of the Universität Hamburg 1. Semester Kanji PDFs (42 syllabus kanji + auto-pulled `寺`, `交`, `可`; zero vocab). Built under `momiji_curator` (`de`, `private`, `direct`, `skipEarlierItems: true`), shared with `admin` (`editor`):

- **Root:** `UHH Kanji 1. Semester — Unit 1 & 2 (Kanji-Only Validation)` (`ImR4UkxXDuk3B0Hk`)
  - **Unit 1 (`IKeff6D5a4rlPRfi`)**: 20 kanji + 6 auto-pulled radicals (`囗`, `儿`, `亠`, `乙`, `白`, `冂`; unchecked `丿`, `干`) — `83` practice cards
  - **Unit 2 (`eOrkp2kh6LelkcEe`)**: 22 syllabus kanji + 3 auto-pulled sub-kanji (`寺`, `交`, `可`) + 12 radicals (unchecked `王`, `𠆢`, `丷`, `丶`) — `105` practice cards

Custom syllabus readings (`百`: `ピャク`, `生`: `ジョウ` / `い.きます` / `う.まれます`, `田`: `テン` / `だ`, `日`: `ニ`, `中`: `ジュウ`, `分`: `プン`) all saved cleanly (`HTTP 200`) and graded properly in typed Practice mode with zero console, CSP, or `>= 400` errors.

### P1 Bug Fixes (All Section 7 P1 bugs resolved across `fix/deck-authoring-overlay-bugs`, `fix/deck-resolved-meanings`, and `feat/wadoku-de-gloss-quality`)
1. ~~**Deck-overlay radical meaning override**~~ *(Fixed)*: Populate `entry.Meanings` from `radical_translations.name` in `internal/collections/service_items.go` (`loadRadicalMeaningsByID` wired into `hydrateCollectionItemRows` and `loadLexiconSummariesByID`, matching `loadCanonicalEntryForOverlay`) so `CollectionItemOverlayDialog.tsx` renders toggleable canonical radical pills in the default locale tab. Backend + Practice already hide canonical names when `meaningSelectionMode: "selected_only"` is saved (`又` verified live: `"rechte Hand"` graded `Richtig`, `"Nochmals"` hidden), and standalone Lexicon (`RadicalDetailPage.tsx:92`) already allows toggling it off.
2. ~~**Deck-resolved meanings in deck rows & card-back chips**~~ *(Fixed)*: Added `entryoverlay.PrimaryDisplayMeaning` / `ConciseDisplayMeanings`, exposed `effectiveDisplayName` / `effectiveMeanings` on `CollectionItemOverlaySummaryDTO` (while keeping `entry.*` strictly canonical for the overlay editor), resolved deck-overridden meanings (including `orderedCols` → `earlierCols` DFS precedence and `primaryLocale` fallback) across all 3 study chip types (`Bestandteile`, `Ursprungs-Kanji`, vocab constituent kanji), and wired `getDeckItemDisplayName` / `getDeckVocabGloss` into `UnifiedDeckRows.tsx` and `DeckAuthoringDndList.tsx`.
3. ~~**Quick Add 20-match paste cap**~~ *(Fixed)*: Raised multi-kanji paste lookup cap in `packages/react/src/collections/quickAddQueries.ts` from `20` to `COLLECTION_LIMITS.maxBatchAddEntries` (`100`) with bounded concurrency (`8`, short-circuiting on abort or rejection), added `>128`-rune/`>120`-title long-paste guards and truncation notice in `QuickAddBar.tsx`, and matched the batch subtitle to addable entries.
4. ~~**Overlay modal `Enter` key submit**~~ *(Fixed)*: Hardened inline composer Enter/IME/Escape handling with `stopPropagation()` and `NumpadEnter` support (`OverlayMeaningsSection.tsx`, `OverlayReadingsSection.tsx`, `EntryOverlayControls.tsx`) and attached `preventImplicitOverlayFormSubmit` to all three overlay `<form>` wrappers (`CollectionItemOverlayDialog.tsx`, `EntryOverlayControls.tsx`, `EntryOverlayEditor.tsx`).
5. ~~**German Wadoku gloss quality (P0/P1 for DE)**~~ *(Fixed)*: Integrated official WaDoku XML (`wadoku-xml-latest.tar.xz` via pure-Go `github.com/ulikunitz/xz`) with exact `(form, reading)` POS-aware matching, structured proper-noun/title domain filtering, `<def>`/`<expl>` skipping, and shared German gloss cleaning/ranking + okurigana-stem JMdict fallback (`de_gloss_quality.go`, `jmdict.go`, `wadoku.go`), plus `buildWaDokuAttribution` and `THIRD_PARTY_NOTICES.md` / `README.md` / `BACKEND.md` attribution updates. Live re-sync raised DE kanji coverage from `1,556` (52.9%) to `2,470` (84.0%) and DE vocab coverage from `29,071` to `29,570` / `30,206` (97.9%), fixing `二`/`三`/`四`/`五`/`八`/`九`/`生`/`自`/`木`/`円`/`何`/`林`/`森`/`飲`/`校` and `三つ`/`十分`/`一分`/`生きる`/`飲む`/`日本`.

### P1/P2 Overall Improvements & Roadmap
1. **Bulk deck creation / import (JSON/CSV)**: Fast multi-unit course authoring without dozens of modal cycles.
2. **Counter & number vocab + Counting Drill**: Support common textbook counter compounds missing from JMdict (`一分 [いっぷん]`, `六百`, `百円`, `一万円`) so vocab can reinforce tricky multi-reading kanji (`分`, `百`, `日`), paired with a dedicated interactive Counting Drill.
3. ~~**Extended Markdown editor (with toolbar) for mnemonics & future Learn cards**~~ *(Slices 1 & 2 implemented)*: Replaced plain textareas with the CSP-safe **`RichDoc` v1** JSON AST pipeline — strict Go `pkg/richtext` validation & anti-DoS ceilings, FTS5 plain-text extraction, hardened `json_tree` LIKE search, 0 KB React `<RichTextRenderer />` AST renderer on read-only views, and lazy-loaded headless TipTap v3 (MIT) `<RichTextEditor />` (`full` and `compact` variants) across descriptions, mnemonics, and notes. Slice 2 added semantic `termHighlight` (`radical`/`kanji`/`vocab`/`reading`), inline atomic `ruby` furigana (`base`/`rt`), and `callout` blocks (`note`/`tip`/`warning` with optional title). *Deferred*: `entryRef` lexicon links and optional image upload/embed (pending storage/security/CSP review).
4. **1-click entry editing / inline meaning quick-editor**: In edit mode (`CollectionEditPage`), clicking an entry row opens `CollectionItemOverlayDialog` directly (keeping expand/collapse on the chevron) instead of burying editing behind the `⋮` overflow menu — optionally paired with or replacing a separate inline meaning popover parallel to `KanjiReadingsPopover`.
5. **Practice launch card-count preview**: Show total and per-facet card counts in `Stapel üben` before launching.
6. **Prerequisite-aware shuffling (`Gemischt`)**: Option to keep `Built from` radicals/sub-kanji ahead of their parent kanji even in shuffled mode (`校` currently appeared before `交` in `Gemischt`; `Stapel-Reihenfolge` orders `寺 → 時`, `交 → 校`, `可 → 何` cleanly).
7. **Phonetic (`形声`) & composition-type data**: Populate upstream `composition_type` and `kanji_components.role = 'phonetic'` (currently `NULL` / `'component'` across all 42 kanji) so River Prussian Indigo phonetic badges surface naturally.
8. **Guide updates (`deck-authoring.mdx`)**: Cover kanji-only multi-reading ad-hoc flow, two-pass kanji→vocab authoring, keeping auto-pulled sub-kanji as real kanji, rendaku/polite-stem guidance, and `Stapel-Reihenfolge` vs `Gemischt`.

### Explicitly Excluded (User Decision)
- **No "component-only" half-kanji mode** — keep auto-pulled sub-kanji as full kanji (or exclude them in preview / model as radicals).
- **No dedicated stroke-order exception field** — stroke-order exceptions stay in the course PDF / concise notes.
- **No long lesson preamble** — decks remain focused supplements to the course rather than full textbook articles.

---

## 8. Large-Course Authoring & UI Parity Findings (2026-12-30)

Evergreen product, UX, data-model, and lexicon learnings from authoring and live-testing a full multi-unit German (`de`) N5 kanji course (`127` syllabus kanji, `13` nested sub-kanji, `70` recursive radicals, `361` everyday vocab) via `momiji.deck.v1` and exercising equivalent flows in the web UI.

### P1 — Primary Meaning vs. Synonyms
- **Root cause:** `web/src/features/overlays/OverlayMeaningsSection.tsx` labels the deck `synonyms` array *"Custom meanings"* (EN) / *"Eigene Bedeutungen"* (DE), while `internal/entryoverlay/deck.go` (`ResolveDeck`) always marks deck `synonyms` as `IsPrimary: false`. Meanwhile `PrimaryDisplayMeaning` prefers active canonical meanings ahead of deck `synonyms`.
- **Impact:** Authors cannot promote a custom meaning *or* a secondary canonical gloss to **Primary** while keeping other canonical/custom meanings as accepted **Synonyms**. For core kanji whose primary German gloss is missing or ranked behind a literal/archaic sense (`本`, `社`, `雨`, `円`, `先`, `日`, `月`, `強`, `歩`, `早`), the only workaround is hiding **all** canonical meanings (`meaningRules: []`) and placing both primary and secondary meanings inside `synonyms`.
- **Design direction:** Separate **Primary meaning** selection (selectable from any active canonical gloss *or* a custom meaning) from **Accepted synonyms** (both additional checked canonical glosses and extra custom synonyms). Clarify EN/DE labels (`Primary meaning` / `Canonical meanings` / `Synonyms`) and let `PrimaryDisplayMeaning` honor the explicit primary override.

### P1 — Adding Own / Custom Vocabulary & Deployment Portability
- **Root cause:** `collection_items.entry_id` requires an existing canonical `lexicon_entries` row. There is no frontend UI for `POST /api/v1/vocab`, the endpoint is restricted to `curator`/`admin`, and it mandates an `"en"` gloss even for German-only decks.
- **Portability constraint:** Mutating the canonical lexicon directly on a single instance breaks `momiji.deck.v1` export/import across other deployments when `unresolvedEntryPolicy: "fail"`.
- **Notable everyday vocabulary missing from the local JMdict lexicon:**
  - **Minutes & time:** `三分 [さんぷん]`, `四分 [よんぷん]`, `六分 [ろっぷん]`, `二時間 [にじかん]`, `半時間 [はんじかん]`, `二時 [にじ]`; additionally `一分`/`二分`/`五分`/`十分` exist *without* their minute readings (`いっぷん`/`にふん`/`ごふん`/`じゅっぷん`, carrying only `いちぶ`/`にぶん`/`ごぶ`/`じゅうぶん`).
  - **Money & hundreds/thousands:** `百円`, `千円`, `一万円`, `三百`, `六百`, `八百`, `三千`, `何円`.
  - **Calendar dates & months:** `二日`–`十日`, `二十日`, `二月`/`三月`/`四月`/`七月`/`九月`/`十月`.
  - **Other core beginner words:** `分かる` (plus `解る`/`判る`), `お寺`, `お水`, `小犬`, `一年生`, `日本茶`, `音楽会`, `東京駅`, `東京都`, `本町`, `雨音`, `ご免`, `六本`.
- **Two-track design direction:**
  1. **Shared upstream counter/date pack + curator/admin canonical vocab UI** (with locale-flexible glosses) so universal everyday compounds share canonical IDs across all deployments.
  2. **Portable deck-local custom vocab** (embedded directly inside `momiji.deck.v1` payloads rather than requiring a local `lexicon_entries` row) for course-specific words outside the global dictionary.

### P1 — German (`de`) Wadoku Kanji & Vocab Gloss Quality Gaps
Even after the WaDoku XML integration, **28 core N5 kanji** and several high-frequency vocab entries still lack clean everyday German glosses in the local lexicon:
- **0 canonical `de` meanings:** `電` (*Elektrizität, Strom*), `料` (*Gebühr, Stoff*).
- **Only misleading/narrow WaDoku senses:** `永` (only `Münze`), `来` (only `Rückkehr`), `寒` (only `Mittwinter / 30 Tage vor Frühlingsanfang`), `室` (only `Keller / Trockenraum / Miete / Gewächshaus`), `花` (only `Pflaumenblüte / Kirschblüte / Zierde`), `英` (only `Blütenkrone / Kelchblatt`).
- **Missing bare primary German meaning:** `犬` (`Hund`), `大` (`groß`), `小` (`klein`), `下` (`unten`), `楽` (`Musik / fröhlich`), `気` (`Geist / Stimmung`), `見` (`sehen`), `読` (`lesen`), `行` (`gehen`), `日` (`Tag`), `月` (`Mond`), `本` (`Buch`), `分` (`teilen`), `円` (`Yen`), `先` (`vor`), `社` (`Firma`), `強` (`stark`), `歩` (`zu Fuß gehen`), `雨` (`Regen`), `早` (`früh`), plus secondary core senses on `高` (`teuer`), `安` (`Frieden`), `聞` (`fragen`).
- **Vocab gloss issues:** `好き` (missing `mögen`), `有名` (`Berühmtheit` instead of `berühmt`), `上手`/`下手` (missing `geschickt`/`ungeschickt`), `音読み` (long phrase only), `日中` (`Mittagszeit` vs `tagsüber`), `夜中` (`Mitternacht` vs `mitten in der Nacht`), `有料` (noun `Gebührenpflicht` ahead of adjective), `売` (intransitive `sich verkaufen`), `年生` (empty DE glosses).

### P1/P2 — Live UI Authoring Parity & Editor Friction
- **`QuickAddBar` `Alle` hides exact 2+ kanji vocab matches:** Searching `今日` under the default `Alle` filter triggers multi-kanji batch add (`今 · 日`) instead of surfacing the `今日` vocabulary entry until manually switching to `Vokabeln`.
- **Overlay modal header ignores custom DE meaning on EN-fallback kanji:** After saving German `"Elektrizität"` on `電`, the deck row updates correctly while the reopened modal header still shows the EN fallback `electricity`.
- **Misleading `SmartVocabPicker` empty state under scope `Alle`:** When a compound does not exist in JMdict (e.g., `百円`, `三百`), the empty state still suggests kanji may lie outside the current scope even when scope is already `Alle`.
- **Depth-1 `attachedItems` limit:** `role: "component"` nests sub-kanji cleanly under `Aufgebaut aus`, but a sub-kanji's own radicals (`寸` inside `寺`) must sit flat alongside `寺` under `時` rather than nested at depth 2.
- **Minor editor/dialog polish:** Adding a callout title in `RichTextToolbar` requires two passes (`Warnung` → reopen → `Titel bearbeiten…`); `CollectionItemOverlayDialog` renders two `Hinzufügen` buttons when both custom composers are open; `SmartVocabPicker` renders two `Alle` buttons (reading filter vs. kanji scope); deleting a deck logs a transient `net::ERR_ABORTED` on redirect (deletion succeeds).
- **Description ceiling:** `LimitsDescription.MaxVisibleRunes = 2000` is tight for course descriptions that include a reference table.

### Authoring Hygiene Lessons Confirmed
- **Sub-kanji as `role: "component"`:** Nesting productive sub-kanji (`寺`, `交`, `可`, etc.) inside `Aufgebaut aus` keeps top-level unit lists clean while preserving prerequisite order in `Stapel-Reihenfolge`.
- **1 core meaning + synonyms (2 only when distinct):** Sharpens recall anchors and keeps strict grading fair without forcing near-synonym bloat; German noun capitalization must be preserved in custom `synonyms` since they display verbatim.
- **De-clustering & source-agnostic guidance:** Spreading out tightly related groups (numbers, days, colors, antonyms) reduces beginner interference regardless of whether deck items originate from a course, book, or media mining.
- **Aphantasia-inclusive mnemonics:** Framing mnemonics around short causal micro-stories, spatial structure, phonetic components (*keisei*), and motor cues avoids assuming visual imagery ("mind's eye").
