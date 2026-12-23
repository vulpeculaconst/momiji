# Third-Party Notices & Lexicon Data Attribution

Momiji does **not** redistribute upstream dictionary or stroke-order files inside this repository or its OCI container image. Operators either fetch them at runtime via `momiji sync` / `MOMIJI_SYNC_ON_STARTUP` or supply local files via `MOMIJI_SYNC_SOURCE_DIR` / `--source-dir`.

## External Lexicon Data Sources

### KANJIDIC2

- **Copyright / Attribution**: Compiled by James William Breen and the **Electronic Dictionary Research and Development Group (EDRDG)**.
- **Acknowledgement**: *"Uses the KANJIDIC2 dictionary file. This file is the property of the Electronic Dictionary Research and Development Group, and is used in conformance with the Group's licence."*
- **License**: [Creative Commons Attribution-ShareAlike 4.0 International (CC BY-SA 4.0)](https://creativecommons.org/licenses/by-sa/4.0/) in accordance with the [EDRDG Licence](https://www.edrdg.org/edrdg/licence.html).
- **Default Upstream Source**: `https://www.edrdg.org/kanjidic/kanjidic2.xml.gz`
- **Momiji Adaptations**:
  - Unicode NFC normalization of kanji literals, readings, and meanings.
  - Okurigana `.` splitting into reading stem and okurigana suffix (with leading/trailing `-` markers stripped).
  - Jōyō grade (`1`–`6`, `8`) and Jinmeiyō (`9`–`10`) category tag mapping, plus legacy JLPT level mapping (`4→5`, `3→4`, `2→2`, `1→1`).
  - Scope filtering (`joyo`, `standard`, or `all`).
  - Relational normalization into Momiji's SQLite `kanji`, `kanji_readings`, `kanji_meanings`, and `lexicon_entry_tags` tables while preserving curated `public_id` identifiers, mnemonics, `etymology_note`, `composition_type`, and custom tags.

### KRADFILE / RADKFILE

- **Copyright / Attribution**: Compiled by James William Breen and the **Electronic Dictionary Research and Development Group (EDRDG)**.
- **Acknowledgement**: *"Uses the KRADFILE / RADKFILE kanji-radical decomposition file. This file is the property of the Electronic Dictionary Research and Development Group, and is used in conformance with the Group's licence."*
- **License**: [Creative Commons Attribution-ShareAlike 4.0 International (CC BY-SA 4.0)](https://creativecommons.org/licenses/by-sa/4.0/) in accordance with the [EDRDG Licence](https://www.edrdg.org/edrdg/licence.html).
- **Default Upstream Source**: `https://www.edrdg.org/pub/Nihongo/kradfile.gz`
- **Momiji Adaptations**:
  - Automatic EUC-JP to UTF-8 Unicode NFC transcoding when upstream files are EUC-JP encoded.
  - KRADFILE stand-in glyph aliasing (e.g., `汁`→`氵`, `化`→`亻`, `込`→`⻌`) to Momiji's canonical and positional radical slugs.
  - Relational normalization into `kanji_components` (`role = 'component'`) as a structural component fallback when KanjiVG lacks an entry, while preserving curated `phonetic` and `semantic` component annotations.

### JMdict

- **Copyright / Attribution**: Compiled by the **Electronic Dictionary Research and Development Group (EDRDG)**, incorporating German translations originating from **Ulrich Apel / WaDokuJT** contributors.
- **Acknowledgement**: *"Uses vocabulary entries (English and German glosses) and single-kanji German glosses from the JMdict dictionary file (Electronic Dictionary Research and Development Group, incorporating German translations originating from Ulrich Apel / WaDokuJT). Used in conformance with the EDRDG licence (CC BY-SA 4.0)."*
- **License**: [Creative Commons Attribution-ShareAlike 4.0 International (CC BY-SA 4.0)](https://creativecommons.org/licenses/by-sa/4.0/) in accordance with the [EDRDG Licence](https://www.edrdg.org/edrdg/licence.html).
- **Default Upstream Source**: `https://www.edrdg.org/pub/Nihongo/JMdict.gz` (enabled by default with `MOMIJI_SYNC_VOCAB_SCOPE=common`; override or disable with an empty `MOMIJI_SYNC_JMDICT_URL` / `--jmdict-url`, or supply `JMdict.gz` in `--source-dir`).
- **Momiji Adaptations**:
  - Subsetted vocabulary sync (common priority entries or full dictionary) into Momiji SQLite tables.
  - Single-kanji and okurigana-stem German gloss extraction cross-matched against KANJIDIC2 readings as a fallback when WaDoku is disabled or lacks an entry.
  - Priority ranking by common-word tags, primary form position, `nf` frequency buckets, POS tags, and concise German gloss scoring while preserving canonical POS/misc/field/dialect metadata.
  - Unicode NFC normalization, stripping verbose encyclopedic parentheticals and demoting reading-echo/biographical citations in German glosses, case-insensitive deduplication, and search-only form separation.

### WaDoku

- **Copyright / Attribution**: Initiated by **Ulrich Apel** and maintained by **WaDoku e.V. & WaDoku contributors** (`https://www.wadoku.de/`).
- **Acknowledgement**: *"Uses German dictionary entries from the WaDoku Japanese–German dictionary XML export (Ulrich Apel & WaDoku e.V. / WaDoku contributors, https://www.wadoku.de/), used in conformance with the Wadoku.de-Daten Lizenz 1.0."*
- **License**: [Wadoku.de-Daten Lizenz 1.0](https://www.wadoku.de/wiki/display/WAD/Wadoku.de-Daten+Lizenz) (see also the `LICENSE` file inside the upstream XML dump archive).
- **Default Upstream Source**: `https://www.wadoku.de/downloads/xml-export/wadoku-xml-latest.tar.xz` (override or disable with an empty `MOMIJI_SYNC_WADOKU_URL` / `--wadoku-url`, or supply `wadoku-xml-*.tar.xz` / `wadoku.xml(.gz)` in `--source-dir`).
- **Momiji Adaptations**:
  - Normalized orthographies, readings, and glosses to Unicode NFC; excluded irregular/mistake spellings (`type="irreg"`, `type="mistake"`) and stripped editorial orthography markers (`×`, `△`, `▽`, `·`, `･`).
  - Filtered or demoted proper-noun/title domain entries (e.g., `Familienn.`, `Persönlichk.`, `Filmtitel`, `Werktitel`) and omitted auxiliary fields (`<def>`, `<expl>`, `<birthdeath>`, `<ref>`, pitch accent, and etymology).
  - Flattened nested `<sense>` hierarchies, stripped verbose encyclopedic parentheticals, deduplicated case-insensitively, ranked concise glosses first, and capped outputs (up to 6 meanings per kanji; up to 8 senses × 6 glosses per vocabulary entry).
  - Subsetted to synced JMdict vocabulary and KANJIDIC2 kanji/okurigana readings via POS-aware `(form, reading)` matching into Momiji SQLite tables (`kanji_meanings` and `vocab_sense_glosses` with `locale = 'de'`).

### JmdictFurigana

- **Copyright / Attribution**: **Doublevil** & JmdictFurigana contributors (derived from EDRDG JMdict).
- **Acknowledgement**: *"Uses furigana segmentation mappings from JmdictFurigana (derived from EDRDG JMdict), licensed under Creative Commons Attribution-ShareAlike 4.0 (CC BY-SA 4.0)."*
- **License**: [Creative Commons Attribution-ShareAlike 4.0 International (CC BY-SA 4.0)](https://creativecommons.org/licenses/by-sa/4.0/).
- **Default Upstream Source**: `https://github.com/Doublevil/JmdictFurigana/releases/latest/download/JmdictFurigana.json.tar.gz` (override or disable with an empty `MOMIJI_SYNC_JMDICT_FURIGANA_URL` / `--jmdict-furigana-url`, or supply `JmdictFurigana.json(.tar.gz|.gz|.zip)` in `--source-dir`).
- **Momiji Adaptations**:
  - Filtered to active kanji-bearing `(form, reading)` vocabulary pairs in Momiji SQLite tables.
  - Per-kanji reading extraction with rendaku, handakuon, sokuonbin, okurigana, and reduplication resolution.
  - Heuristic DP alignment fallback for pairs absent from JmdictFurigana.

### KanjiVG

- **Copyright / Attribution**: Copyright © 2009–2022 **Ulrich Apel** (`https://kanjivg.tagaini.net/`).
- **Acknowledgement**: *"Kanji stroke order diagrams are based on data from KanjiVG (Copyright © 2009–2022 Ulrich Apel, https://kanjivg.tagaini.net/), licensed under Creative Commons Attribution-ShareAlike 3.0 (CC BY-SA 3.0)."*
- **License**: [Creative Commons Attribution-ShareAlike 3.0 Unported (CC BY-SA 3.0)](https://creativecommons.org/licenses/by-sa/3.0/).
- **Default Upstream Source**: `https://github.com/KanjiVG/kanjivg/releases/download/r20220427/kanjivg-20220427-main.zip` (override or disable with an empty `MOMIJI_SYNC_KANJIVG_URL` / `--kanjivg-url`, or supply `kanjivg-*.zip` in `--source-dir`).
- **Momiji Adaptations**:
  - Extracted ordered SVG path geometry (`<path d="...">`) per Unicode codepoint on the original `109x109` viewBox.
  - Extracted direct structural component links and positional roles from `<g kvg:element>` trees, with KRADFILE fallback.
  - Excluded non-canonical calligraphic variant files (e.g., Kaisho variants).
  - Subsetting to synced lexicon kanji in Momiji SQLite tables.
  - Runtime Tatsutagawa Folio stroke styling (ink colors, rounded caps/joins, start-point marker, and squircle guide frames) without altering underlying path geometry.

### Optional German Kanji Gloss Overlay (`kanji_glosses_de.json`)

- Operators may optionally supply a curated German kanji gloss overlay via `MOMIJI_SYNC_KANJI_DE_URL` / `--kanji-de-url` or `kanji_glosses_de.json(.gz)` inside `--source-dir`.
- Declared `source` attribution metadata (`name`, `holder`, `license`, `licenseUrl`, `sourceUrl`, `notice`) is persisted in `lexicon_sync_sources.metadata_json` and surfaced via `GET /api/v1/lexicon/attributions`.

## Note for Self-Hosters (ShareAlike & UI Attribution)

- **User-Facing Attribution**: Any Momiji deployment serving synced lexicon entries to end users should surface the active attribution notices returned by `GET /api/v1/lexicon/attributions` (where `active == true`), including links to the [EDRDG Licence](https://www.edrdg.org/edrdg/licence.html), [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/), [CC BY-SA 3.0](https://creativecommons.org/licenses/by-sa/3.0/) (for KanjiVG), and the [Wadoku.de-Daten Lizenz 1.0](https://www.wadoku.de/wiki/display/WAD/Wadoku.de-Daten+Lizenz) (for WaDoku).
- **ShareAlike & WaDoku Redistribution**: If you redistribute or publish an adapted dictionary export or database snapshot derived from EDRDG/JmdictFurigana or KanjiVG data, that adapted lexicon data must be shared under **CC BY-SA 4.0** / **CC BY-SA 3.0** respectively (or a compatible license); WaDoku data remains governed by the [Wadoku.de-Daten Lizenz 1.0](https://www.wadoku.de/wiki/display/WAD/Wadoku.de-Daten+Lizenz). These terms apply to adapted third-party dictionary/stroke-order data—not to Momiji's own source code or separate user study/overlay data.

## Built-in Project Data

### Built-in Kangxi Radical & Variant Catalog

- **Path**: `internal/lexiconsync/data/radicals_catalog.json`
- **Author / Holder**: Momiji
- **License**: [CC0 1.0 Universal (Public Domain Dedication)](https://creativecommons.org/publicdomain/zero/1.0/)
- **Description**: Original curated catalog covering all 214 Kangxi radicals, major positional variants, bilingual English/German names, Japanese radical names, positions, and origin-kanji mappings.

## Frontend Rich-Text Editor Libraries

### TipTap v3 (MIT Core & Extensions)

- **Packages**: `@tiptap/core`, `@tiptap/pm`, `@tiptap/react`, `@tiptap/extensions`, `@tiptap/extension-blockquote`, `@tiptap/extension-bold`, `@tiptap/extension-code`, `@tiptap/extension-code-block`, `@tiptap/extension-document`, `@tiptap/extension-hard-break`, `@tiptap/extension-heading`, `@tiptap/extension-horizontal-rule`, `@tiptap/extension-italic`, `@tiptap/extension-link`, `@tiptap/extension-list`, `@tiptap/extension-paragraph`, `@tiptap/extension-strike`, `@tiptap/extension-table`, `@tiptap/extension-text` (version `3.35.3`, zero `@tiptap-pro/*` packages)
- **Copyright / Attribution**: Copyright © überdosis GmbH / Tiptap contributors (`https://tiptap.dev/`)
- **License**: [MIT License](https://opensource.org/licenses/MIT)

### ProseMirror

- **Packages**: `prosemirror-changeset`, `prosemirror-commands`, `prosemirror-dropcursor`, `prosemirror-gapcursor`, `prosemirror-history`, `prosemirror-inputrules`, `prosemirror-keymap`, `prosemirror-model`, `prosemirror-schema-list`, `prosemirror-state`, `prosemirror-tables`, `prosemirror-transform`, `prosemirror-view` (transitive dependencies via `@tiptap/pm`)
- **Copyright / Attribution**: Copyright © Marijn Haverbeke and ProseMirror contributors (`https://prosemirror.net/`)
- **License**: [MIT License](https://opensource.org/licenses/MIT)
