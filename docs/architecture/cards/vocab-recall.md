# Card Spec: Vocabulary Recall (`vocab_reading`, `vocab_meaning`)

> **Status:** **Locked — Variant D (Stationary Cap + In-Place Verdict Bar) + `P2 · Autumn Nature`** (promoted to `web/src/features/study/`; audio, pitch accent, and verb conjugation deferred).  
> Reference mocks: [`docs/design/mocks/03-vocab-study-cards/`](../../design/mocks/03-vocab-study-cards/). See [CARD_DESIGN.md](../CARD_DESIGN.md) for shared principles, platform layout, and auto-grading escape hatches.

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

Both cards share the distraction-free `/study/:sessionId` shell (WaniKani-style `Home` topbar outside `AppShell`, `auto 1fr auto` grid, consistent **`Practice`** naming family: `Practice deck`, `Resume practice`, `Practice again`) and reuse the Variant D **Stationary Cap** carved-sheet layout (`Tier 3A`) scoped to **`data-entity="vocab"` (*Aizome* Slate Blue + flat *Hanko* entity stamp)**:
- **Option A borderless top-right cap cue**: Flat-pressed `entity-vocab-hanko.svg` stamp top-left paired with quiet, borderless tracked **`Reading`** / **`Meaning`** text top-right in `--entity-ink` — zero redundant corner `"Vocabulary"` label, zero front instructions, and **zero input-zone floating pill**.
- **True stationary cap physics**: Unified `min(100%, 48rem)` desktop card width across Front and Back (front input column centered at `max-inline-size: 30rem`), identical hero font scales Front vs Back (`short`: `clamp(2.65rem, 6vw, 3.6rem)`, `medium`: `clamp(2.25rem, 5vw, 3.05rem)`, `long`: `clamp(1.75rem, 4.4vw, 2.45rem)` in Zen Old Mincho without awkward mid-word wraps), and reserved vertical clearance (`min-block-size: 11.25rem` desktop, matching `<rt>` clearance and a reserved `1.5rem` bottom meta track kept empty on Front; zero answer `<rt>` in Front DOM).
- Flat-carved Option B2 answer input anchored below the cap:
  - **Unambiguous script placeholders**: `ひらがな` for non-katakana `vocab_reading` (and `カタカナ` for all-katakana targets), localized **`Meaning`** for `vocab_meaning` — never ambiguous `かな` or generic `Answer`.
  - **`vocab_reading`**: Romaji auto-converts to **Hiragana** (accepting Katakana for katakana readings); native OS IME works directly.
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
  - **Escape hatches**: Pre-submit `I don't know`; post-wrong `Mark correct / Undo` (with 1-tap synonym addition saving strictly to personal `user_overlays` on every deck); post-right `Mark incorrect`.

---

## Back (Reveal)

**3-zone stack** (stationary cap → flush in-place verdict/self-grade bar → 2-pane Desktop reference desk, stacked cleanly on mobile; **no 4th beige escape strip**):

1. **In-Place Furigana Cap & Whisper-Quiet Metadata**:
   - The stationary `48rem` Aizome cap reveals exact **`<ruby>` furigana segments** powered by **`JmdictFurigana`** (e.g., `<ruby>生<rt>う</rt></ruby>まれる`, `<ruby>学<rt>がく</rt></ruby><ruby>生<rt>せい</rt></ruby>`, whole-span `<ruby>今日<rt>きょう</rt></ruby>`), preserving `DESIGN.md` `<ruby>` clearance (`line-height: 2.35`, `padding-inline: 0.12em` on `<rt>`, dakuten never clipped), omitted on pure-kana entries.
   - **Zero duplicate readings**: `<ruby>` furigana in the cap is the **sole primary reading** (never repeat plain kana below it). An `Also:` line appears only for alternate readings when `readings.length > 1`.
   - Quiet cap-tinted learner POS chips (`color-mix(in srgb, var(--entity-ink) 8%, transparent)` ground, `42%` border) populate the reserved `1.5rem` meta track without competing with interactive controls.
2. **Flush In-Place Verdict / Flip Self-Grade Bar**:
   - **Typed Correct**: Flush Moss Pine (`--color-success-bg` / `--color-success`) band showing `✓` + typed answer (plus quiet `Close match` badge when typo-tolerated), with **`Mark incorrect`** inline left of trailing primary **`Next →`** (stacks quietly inside the same band on `<= 30rem`).
   - **Typed Wrong / Missed / Hard Diff**: Flush Oxblood (`--color-danger-bg` / `--color-danger`) band showing `✗` + typed answer (or `Skipped`) and trailing **`Next →`** (sharing a row on mobile when space allows via `margin-inline-start: auto`, never forced `100%` width). Hard-mode `.study-diff-chip` items (`hit` / `wrong` / `missing`) lift onto `--color-surface-elevated` with a **solid** hairline `var(--color-border-strong)` border on `missing` (never dashed). Escape controls (`Mark correct / Undo` `.btn-secondary` and deck-editable `+ Add synonym` `.token-suggest-btn`) sit on the elevated desk (`--color-surface-elevated`) above a tapered `<Divider variant="inset" />`.
   - **Flip Mode**: **`Missed`** (`.btn-secondary`) and **`Got it`** (`.btn-primary`) sit in place directly below the cap where `I don't know` and `Reveal Answer` appeared on the Front.
3. **Active Senses & Learner-Friendly POS**:
   - Numbered active senses using approachable learner labels (e.g., `Noun`, `ru-verb (Ichidan)`, `u-verb (Godan)`, `i-adjective`, `Transitive` / `Intransitive`), never raw JMdict XML codes.
   - **Zero `Active:` echo** below numbered senses; show read-only `Deck synonyms:` only when non-sense deck synonyms (`source === "collection"`) exist. Editable **Your synonyms** (`user_overlays`) sit inline below senses on `vocab_meaning` cards without inflating Strict/Hard required counts.
4. **Constituent Kanji Chips**:
   - Interactive chips scoped to **`data-entity="kanji"` (*Kaki* Persimmon Clay)** by **color context only**, displaying strictly `{ character, primaryMeaning }` with **zero inline entity seal icons** and **zero `Parent` badge** (only `rikusho-phonetic` is permitted on phonetic kanji component chips). Each chip opens `/lexicon/kanji/{id}?deck=...` in a new tab (`target="_blank" rel="noopener noreferrer"`).
5. **Always-Present Mnemonic & Decoupled Deck Note**:
   - Plain text in Core ad-hoc study (rich inline formatting planned later).
   - **Deck study**: Personal `user_overlays` mnemonic displays by default when set (with a footer toggle to switch to the deck/canonical mnemonic when one exists). When unset, shows the resolved reference mnemonic with `Add yours`, or a bare `+ Add mnemonic` trigger: `Deck[active] → Deck[primary] → Deck[other enabled] → Canonical[active] → Canonical[primary] → Canonical[en]` (showing a locale badge on fallback). `Deck note` renders in its own sibling section below.
   - **Lexicon study**: `User → Canonical`.

---

## Deferred Follow-Ups

- **Word audio playback & pitch accent diagrams**: Scoped to a dedicated media/phonetics slice once audio assets and pitch-accent data are integrated.
- **Verb conjugation acceptance (`ます`-form) & conjugation drills**: Requires the shared JMdict-backed conjugator in `packages/core`.
- **Vocab-based kanji reading cloze**: Optional future card variant asking for a single target kanji's reading *inside* a word context.
