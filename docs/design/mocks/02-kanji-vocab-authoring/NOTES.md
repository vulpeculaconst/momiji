# Kanji → Vocabulary Deck Composition — Design Loop Notes

> **Status: Locked — `hybrid.html` (Hybrid A + B Unified Deck List) + `P2 · Autumn Nature` (Phase 0 complete; ready for Phase 1 implementation).**
>
> **Draft caveat:** **Vocab card layouts — specifically card backs — are NOT locked yet.** The Card Previews tab illustrates pedagogical direction only; a dedicated card design loop will run before implementing study card UI.
>
> Promoted architecture specs live in [`docs/architecture/LEARNING_MODEL.md`](../../../architecture/LEARNING_MODEL.md), [`docs/architecture/CARD_DESIGN.md`](../../../architecture/CARD_DESIGN.md), and [`docs/architecture/cards/vocab-recall.md`](../../../architecture/cards/vocab-recall.md). Retain this directory until implementation promotes the components into `web/`.

---

## 1. Locked Direction

| Area | Locked Decision |
| --- | --- |
| **Layout (`hybrid.html`)** | **Responsive Hybrid (A + B)** — collapsed spine on load with `Expand all` and auto-expand on add. Wide desktop (`>= 74rem` / `1184px`) opens a sticky docked split workbench; below `74rem` opens a Tier 3B carved modal `<dialog closedby="any">`. |
| **Deck structure** | **One unified ordered deck list** matching `collection_items.sort_order` — Radicals, Kanji (expandable with attached Vocab indented beneath via nullable `parent_entry_id`), and Standalone Vocab (kana-only, irregular/jukujikun, extra words) coexist on one vertical specimen rail. Attach/detach/re-parenting is non-destructive (detach inserts directly below the former parent kanji). |
| **Kanji reading model** | Newly added Kanji default to **all canonical meanings** + **1 anchor reading** (`reading_selection_mode = 'selected_only'`: primary *on'yomi*, fallback primary *kun'yomi*). Authors can toggle **multi-reading** (2–4+ active readings) or **0 isolated readings (`Via vocab only`)** anytime via the inline readings popover. |
| **Kanji reading display** | **`Plain 、`** Japanese comma text (`セイ、ショウ、い.きる`) with a single inline `pencil` icon button (`44×44px` hit target) when `>= 1` reading, or italic `Via vocab only` + dashed `+ Readings` button when `0`. Learner View omits edit chrome. |
| **Vocab reading display** | **`Plain`** reading subline (`がくせい`, `うまれる`, `きょう`) matching `VocabResultList.tsx`, suppressed automatically on kana-only words (`ありがとう`). Pure headword inside a compact Aizome specimen (`2.65rem` tall). |
| **Smart Vocab Picker (`+ Vocab`)** | Powered by `JmdictFurigana` alignment (with heuristic fallback). 3-way scope `SegmentedControl`: **`Deck`** *(default: current deck + earlier collections in pre-order tree traversal, strictly self-contained)* \| **`Learned`** *(opt-in: deck/tree kanji ∪ SRS-learned kanji; warns on share/publish)* \| **`All`** *(warns inline on missing kanji with 1-click `Add word + <kanji>` vs. `Add word only`)*. Frequency-sorted (`is_common DESC, frequency_sort_key ASC, id ASC`), `usually_kana` hidden by default with opt-in checkbox. |
| **Row density & actions** | Single `⋮` Top-Layer `popover="auto"` menu per row (`Attach under <kanji>`, `Detach to top-level`, `Edit card overlay…`, `Remove`). Dictionary metadata (Kangxi `#`, position strings, JLPT, `#freq`, POS pills, duplicate reading tags, `0 vocab`, `3/8 readings`, `Standalone`/`Kana-only`/`Irregular` badges) stays out of curated deck rows; `#freq`, plain reading, and `Usually kana` (when checked) live in the Smart Picker decision surface. |
| **Intro ("Learn") cards** | WaniKani-style stepped direction documented (Kanji: Components → Meaning → Anchor Reading → Attached Vocab Preview; Vocab: Constituent Kanji → Meaning → Reading). Build deferred to the SRS/Lesson slice. |

---

## 2. Rejected Alternatives

| Alternative | Why Rejected |
| --- | --- |
| **Variant C (inline accordion picker)** | Expands row height unpredictably, breaks vertical scan rhythm, and lacks space for side-by-side deck context. |
| **Fake dropdown pill (`[セイ・ショウ・い.きる ▾]`)** | Misleads as a single-value select control and collides visually with okurigana dots (`.`) via the `・` separator. |
| **Bordered Kaki reading chips in Dark mode** | Adds noisy pill borders across multi-reading rows; `Plain 、` scans calmer and avoids repeating reading-chip chrome already inside the popover. |
| **Split Kanji Spine vs. Standalone list** | Breaks the single pedagogical study order (`collection_items.sort_order`) and hides radicals/standalone words from their surrounding context. |
| **`<ruby>` furigana inside compact specimens** | Duplicates reading chrome, crowds the specimen box height, and pushes `<rt>` glyphs too small to read comfortably. |

---

## 3. Variant Index

- **[hybrid.html](hybrid.html)** — Locked unified A + B workbench direction (Creator, Learner, and Draft Card Previews tabs).
- **[variant-a.html](variant-a.html)** — Early docked split workbench exploration.
- **[variant-b.html](variant-b.html)** — Early carved modal `<dialog>` exploration.
- **[variant-c.html](variant-c.html)** — Rejected inline accordion exploration.
- **[index.html](index.html)** — Design loop gallery index.
