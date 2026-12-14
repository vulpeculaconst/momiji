# Third-Party Notices & Lexicon Data Attribution

Momiji does **not** redistribute upstream EDRDG dictionary files inside this repository or its OCI container image. Operators either fetch them at runtime via `momiji sync` / `MOMIJI_SYNC_ON_STARTUP` or supply local files via `MOMIJI_SYNC_SOURCE_DIR` / `--source-dir`.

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
  - Relational normalization into `kanji_components` (`role = 'component'`) while preserving curated `phonetic` and `semantic` component annotations.

### JMdict (Optional German Glosses)

- **Copyright / Attribution**: Compiled by the **Electronic Dictionary Research and Development Group (EDRDG)**, incorporating German translations originating from **Ulrich Apel / WaDokuJT** contributors.
- **Acknowledgement**: *"Uses optional German glosses from the JMdict dictionary file (Electronic Dictionary Research and Development Group, incorporating German translations originating from Ulrich Apel / WaDokuJT). Used in conformance with the EDRDG licence."*
- **License**: [Creative Commons Attribution-ShareAlike 4.0 International (CC BY-SA 4.0)](https://creativecommons.org/licenses/by-sa/4.0/) in accordance with the [EDRDG Licence](https://www.edrdg.org/edrdg/licence.html).
- **Opt-In Upstream Source**: `https://www.edrdg.org/pub/Nihongo/JMdict.gz` (configured via `MOMIJI_SYNC_JMDICT_URL` / `--jmdict-url`, or placed in `--source-dir` as `JMdict.gz`).
- **Momiji Adaptations**:
  - Single-kanji `<keb>` filtering and KANJIDIC2 reading cross-matching (`on`/`kun`).
  - Priority ranking by common-word tags (`ichi1`/`news1`/`spec1` first) and exclusion of archaic, obscure, vulgar, and irregular/search-only forms.
  - Unicode NFC normalization and case-insensitive gloss deduplication (capped at 8 glosses per kanji).

### Optional German Kanji Gloss Overlay (`kanji_glosses_de.json`)

- Operators may optionally supply a curated German kanji gloss overlay via `MOMIJI_SYNC_KANJI_DE_URL` / `--kanji-de-url` or `kanji_glosses_de.json(.gz)` inside `--source-dir`.
- Declared `source` attribution metadata (`name`, `holder`, `license`, `licenseUrl`, `sourceUrl`, `notice`) is persisted in `lexicon_sync_sources.metadata_json` and surfaced via `GET /api/v1/lexicon/attributions`.

## Note for Self-Hosters (ShareAlike & UI Attribution)

- **User-Facing Attribution**: Any Momiji deployment serving synced EDRDG lexicon entries to end users should surface the active attribution notices returned by `GET /api/v1/lexicon/attributions` (where `active == true`), including links to the [EDRDG Licence](https://www.edrdg.org/edrdg/licence.html) and [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/).
- **ShareAlike**: If you redistribute or publish an adapted dictionary export or database snapshot derived from EDRDG data, that adapted lexicon data must be shared under **CC BY-SA 4.0** (or a compatible license). This ShareAlike requirement applies to adapted EDRDG dictionary data—not to Momiji's own source code or separate user study/overlay data.

## Built-in Project Data

### Built-in Kangxi Radical & Variant Catalog

- **Path**: `internal/lexiconsync/data/radicals_catalog.json`
- **Author / Holder**: Momiji
- **License**: [CC0 1.0 Universal (Public Domain Dedication)](https://creativecommons.org/publicdomain/zero/1.0/)
- **Description**: Original curated catalog covering all 214 Kangxi radicals, major positional variants, bilingual English/German names, Japanese radical names, positions, and origin-kanji mappings.
