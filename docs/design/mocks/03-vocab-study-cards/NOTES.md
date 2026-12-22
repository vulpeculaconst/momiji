# Vocabulary Study Cards (`vocab_reading`, `vocab_meaning`) — Design Loop Notes

> **Status:** Design Loop Phase (Step 2–3 complete — awaiting user lock-in before promoting into `web/src/features/study/`).
>
> Built directly on Momiji's locked `P2 · Autumn Nature` tokens (`web/src/styles/tokens.css`), `Variant D` carved recall sheet grammar (`docs/design/mocks/01-study-cards/variant-d.html`), production `packages/icons/src/*.svg` marks (`entity-vocab-hanko.svg`, `entity-kanji-seal-sm.svg`, `entity-vocab-seal-sm.svg`, `home.svg`), and self-hosted `@fontsource` typography. Open [`index.html`](index.html) to switch live across variants, words, facets, states, modes, viewports, and Light/Dark themes.

---

## 1. Shared Front & Session Shell Contract

All three variants share one calm **Variant D Carved Recall Front** (`data-entity="vocab"`, *Aizome* Slate Blue) and distraction-free session shell:

- **Topbar (`study-topbar`)**: WaniKani-style **Home** icon button (`home.svg`, `44×44px` hit target) on top-left to exit practice without visual clutter; tabular monospace progress count (`04 / 18`) centered; `Typed` / `Flip` modality switch and `(i)` Top-Layer `popover="auto"` **Practice Legend & Keys** (gated CSS Anchor Positioning via `@supports (position-area: block-end)` with fixed fallback) on top-right.
- **Minimal Aizome Front Cap**: Borderless `--entity-tint` cap + flat-pressed `entity-vocab-hanko.svg` (`0°`, zero drop-shadow, zero `"Vocabulary"` corner text label) + Zen Old Mincho headword scaled by length tier (`short` 1–2 chars, `medium` 3–4 chars, `long` 5+ chars with `white-space: nowrap`) so `自動販売機` and `ありがとう` stay crisp on one line down to `390px` mobile without ugly mid-word wraps.
- **Input Zone & Virtual-Keyboard Clearance**: Quiet flat `Reading` / `Meaning` pill anchored above Option B2 flat-carved (`0px` detent) inputs — single centered input (`かな` / `Answer`), Hard-mode multi-item chip box with explicit soft-keyboard **`Add`** button, calm solid-carved non-penalizing input guards (distinct from dashed `:disabled` and danger red), and `Flip` mode (`I don't know` leading before primary Momiji Vermilion `Submit` / `Reveal Answer`). At `<= 560px` viewport height (`390×480` Phone + KB), the entire card (including Hard chips or Guard notice + action buttons) fits without scrolling (`cardFitsViewportHeight: true`).
- **Pure-Kana & Consistent Practice Naming**: Pure-kana words (`ありがとう`) disable `vocab_reading` automatically (`vocab_meaning` only) and omit the Constituent Kanji section cleanly on every Back. Copy uses the consistent **Practice** family (`Practice deck`, `Resume practice`, `Practice complete`, `Practice again`, `Back to deck`).

---

## 2. Three Distinct Vocab Back Architectures — Comparison & Trade-Offs

| Variant | File | Back Architecture | Best Strength | Main Trade-Off |
| --- | --- | --- | --- | --- |
| **A · 2-Pane Desk** | [variant-a.html](variant-a.html) | Direct sibling of `01-study-cards/variant-d.html`: compact headword-hugging Aizome mini-specimen + verdict/escape band in `--color-surface` above a 2-pane desktop desk (`<ruby>` Reading + Active Senses left; Constituent Kanji + Recessed Notes right). | Maximum structural symmetry with Kanji/Radical backs (`01-study-cards/variant-d.html`); mini-specimen hugs word length (`fit-content`) per `DESIGN.md`. | **Duplicates the headword** on the back (once un-furigana'd in the mini-specimen, once with `<ruby>` in the Reading block), costing ~110px of vertical height on `390×844` mobile and pushing the Mnemonic near the fold. |
| **B · Integrated `<ruby>` Tonal Cap Back** | [variant-b.html](variant-b.html) | Stationary Verdict/Escape band at top → **full-width Aizome tonal cap** displaying the `<ruby>` furigana headword (`line-height: 2.35` + flat `entity-vocab-hanko.svg` + Aizome-tinted `<rt>` + inline reading/POS) → 2-column Senses \| Constituent Kanji + Recessed Notes desk. | **Zero headword duplication** and strongest Front → Back visual continuity (the front's Aizome cap transforms in-place into the furigana reveal); saves ~110px on mobile so Senses, Constituent Kanji, and Mnemonic all appear comfortably on `390×844`; zero-scroll on `1280×900` desktop. | Full-width Aizome tonal band sits mid-card below the neutral verdict strip (a slightly larger colored surface than Variant C, though soft low-glare `#E6EFF4` / `#18242C` stays calm for 60-minute sessions). |
| **C · Single-Column Editorial Sheet** | [variant-c.html](variant-c.html) | Book-measure (`42rem`) single-column carved sheet: Verdict/Escape band → `<ruby>` hero line (`entity-vocab-hanko` aligned via `:has(ruby)`) + inline POS chips → Tapered Sumi Ink divider → Numbered Active Senses → Constituent Kanji rail → Recessed Mnemonic & Deck Note well. | Calmest long-session reading rhythm (smallest pigment footprint, zero horizontal eye-jump, exact 1:1 layout parity between mobile and desktop); pure-kana `ありがとう` looks effortless with zero asymmetric empty column. | On long 5-kanji compounds (`自動販売機`) with Hard-mode diff chips + Deck Note, vertical height on `1280×900` is ~40–60px taller than Variant B's 2-column desk (slight vertical scroll on laptops when notes are long). |

---

## 3. Realistic Dataset Coverage

All 5 vocabulary fixtures exercise real pedagogical and typographic edge cases (zero Lorem Ipsum):

1. **`学生` (`がくせい`, `student`)** — Short 2-char compound, `Noun`, parent kanji marker on `生` (`Parent`).
2. **`生まれる` (`うまれる`, `to be born` / `to come into being`)** — Multi-sense `ru-verb (Ichidan)` + `Intransitive`, okurigana + `<ruby>生<rt>う</rt></ruby>まれる`, parent kanji `生`.
3. **`今日` (`きょう`, `today`)** — Whole-span jukujikun `<ruby>今日<rt>きょう</rt></ruby>` (`ruby-align: center`), `Jukujikun` static chip, and `EN fallback` locale badge on canonical mnemonic.
4. **`自動販売機` (`じどうはんばいき`, `vending machine`)** — 5-char compound with voiced dakuten (`じ`, `ど`, `ば`), 5 interactive Kaki Persimmon Clay constituent kanji chips (`機` marked `Parent`), single-line headword scaling on `390px` mobile.
5. **`ありがとう` (`thank you`, `Expression`)** — Pure-kana entry: `vocab_reading` disabled (`vocab_meaning` only), zero `<ruby>`, zero Constituent Kanji block, `:has(ruby)` hanko alignment.

---

## 4. WCAG 2.1 Contrast & Technical Audit Notes

All colors come verbatim from locked `web/src/styles/tokens.css` (`P2 · Autumn Nature` + Warm Washi Light / Neutral Charcoal Dark):

| Pair | Light Mode | Dark Mode | Standard |
| --- | --- | --- | --- |
| Vocab Aizome ink on tint (`#1B4D6E` / `#E6EFF4`, `#7ABAE0` / `#18242C`) — Front cap & Variant B `<ruby>`/`<rt>` | **7.64:1** | **7.89:1** | AAA (`>= 7.0:1`) |
| Vocab Aizome ink on elevated card (`#1B4D6E` / `#FFFDF9`, `#7ABAE0` / `#252422`) — Variant C `<ruby>` hero | **8.79:1** | **7.73:1** | AAA (`>= 7.0:1`) |
| Vocab Aizome border on elevated card (`#3D6E8F` / `#FFFDF9`, `#4F8BAE` / `#252422`) | **5.41:1** | **4.32:1** | AA UI (`>= 3.0:1`) |
| Kanji Kaki ink on tint (`#8A3512` / `#F7EAE3`, `#EE9C76` / `#2D1F18`) — Constituent Kanji chips | **7.21:1** | **7.46:1** | AAA (`>= 7.0:1`) |
| Kanji Kaki border on elevated card (`#A8532F` / `#FFFDF9`, `#BD6F4D` / `#252422`) | **5.48:1** | **4.27:1** | AA UI (`>= 3.0:1`) |
| Primary ink on recessed well (`#1A1918` / `#F1ECE1`, `#F2EFE8` / `#141413`) — Mnemonic & Notes | **14.99:1** | **16.21:1** | AAA |
| Secondary ink on recessed well (`#5A5349` / `#F1ECE1`, `#B5AFA4` / `#141413`) — Deck Note & source | **6.55:1** | **8.73:1** | AA / AAA |
| Vocab *Hanko* seal cutout (`#FAF7F0` / `#1B4D6E`, `#141413` / `#7ABAE0`) | **8.44:1** | **9.31:1** | AAA |

### Headless Chromium DOM Audit (`15/15` captures)
- **Horizontal overflow**: `0` across `1280×900`, `390×844`, and `390×480` (including 5-char `自動販売機` and 5 constituent kanji chips).
- **Touch targets**: `0` interactive elements under `44×44px` (`smallHitboxes: []`, `clippedControls: []`).
- **Fonts & Console**: `0` broken `@fontsource` faces, `0` JS/console exceptions.
- **Phone + Keyboard (`390×480`)**: Both Default/Guard and Hard-mode chip box fronts fit completely within `480px` height (`cardFitsViewportHeight: true`).

---

## 5. Critique Against `DESIGN.md` & `impeccable` Craft Floor

### Defects Caught & Fixed During Visual Inspection
1. **`:lang(ja)` cascade override on `<ruby>` base**: Production `base.css` applies `font-family: var(--font-ja)` to `:lang(ja)`, which matched `<ruby>` directly and downgraded the hero `<ruby>` base characters from `Zen Old Mincho` to `BIZ UDPGothic`. Fixed by declaring `font-family: var(--font-ja-display)` on `.vocab-ruby-hero ruby` while keeping `var(--font-ja)` on `ruby rt`.
2. **Duplicate POS chip clutter**: Multi-sense `生まれる` repeated `ru-verb (Ichidan)` + `Intransitive` in both the hero and each identical sense. Fixed via `dedupeHeroPos` so POS appears once at the hero level and only re-appears on senses whose POS differs.
3. **Excessive bottom `<ruby>` leading & `:has(ruby)` hanko alignment**: `line-height: 2.35` on `<ruby>` preserves strict dakuten clearance (`じ`, `ど`, `ば`), while trimming `.vocab-ruby-hero[data-has-ruby="true"]` bottom margin (`-0.35em`) removes dead whitespace below the word without touching upper dakuten room; `:has(ruby)` aligns Variant C's leading *Hanko* seal cleanly for both kanji+furigana words and pure-kana `ありがとう`.
4. **Colored-surface secondary ink & duplicate placeholder copy**: On Variant B's Aizome tonal cap and inside Kaki kanji chips, secondary `<rt>` / reading text is tinted from `--entity-ink` rather than neutral gray; Front reading inputs use placeholder `かな` (and `Answer` for meaning) so the quiet `Reading` pill never stacks above an identical `Reading` placeholder.
5. **Zero SaaS Slop Verification**: Zero gradients (aside from locked `--divider-fade`), zero `#FFFFFF`/`#000000`, zero purple/ochre, zero emoji icons, zero one-sided accent bars, zero nested bordered card cages (`notes-well` is borderless recessed `--color-surface-recessed`), full `@media (forced-colors: active)` & `prefers-reduced-motion` safety.

---

## 6. Recommendation

**Recommend locking Variant B (Integrated `<ruby>` Tonal Cap Back) as the primary Vocab Back architecture** — with **Variant C** as the close runner-up if preferring an even quieter monograph canvas:

1. **Best Front → Back continuity**: The learner's eye stays locked on the exact Aizome tonal band where the headword appeared on the front, now revealed in-place with `<ruby>` furigana (`line-height: 2.35` dakuten clearance) and zero repeated headword box.
2. **Best Desktop + Mobile ergonomics simultaneously**: Saves ~110px on `390×844` mobile over Variant A (bringing Senses, Constituent Kanji, and Mnemonic above the fold), while preserving Variant D's zero-scroll 2-column desktop desk (`1280×900`) that Variant C loses on multi-kanji compounds with long deck notes.
3. **Seamless coexistence with Kanji/Radical Variant D**: Keeps the exact same carved card geometry, stationary top Verdict/Escape bar, Kaki Persimmon Clay constituent kanji chips, and recessed Mnemonic/Deck Note well.
