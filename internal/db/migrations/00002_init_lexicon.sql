-- +goose Up
CREATE TABLE IF NOT EXISTS lexicon_entries (
    id INTEGER PRIMARY KEY,
    public_id TEXT NOT NULL UNIQUE CHECK (length(trim(public_id)) > 0 AND public_id = trim(public_id)),
    kind TEXT NOT NULL CHECK (kind IN ('radical', 'kanji')),
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    updated_at INTEGER NOT NULL DEFAULT (unixepoch()),
    UNIQUE (id, kind)
) STRICT;

CREATE INDEX IF NOT EXISTS idx_lexicon_entries_kind_public_id
    ON lexicon_entries (kind, public_id, id);

CREATE TABLE IF NOT EXISTS radicals (
    id INTEGER PRIMARY KEY,
    kind TEXT NOT NULL DEFAULT 'radical' CHECK (kind = 'radical'),
    slug TEXT NOT NULL UNIQUE CHECK (length(trim(slug)) > 0 AND slug = trim(slug)),
    character TEXT CHECK (character IS NULL OR (length(trim(character)) > 0 AND character = trim(character))),
    kangxi_number INTEGER CHECK (kangxi_number IS NULL OR kangxi_number BETWEEN 1 AND 214),
    canonical_radical_id INTEGER REFERENCES radicals(id) ON DELETE RESTRICT CHECK (canonical_radical_id IS NULL OR canonical_radical_id != id),
    stroke_count INTEGER NOT NULL CHECK (stroke_count BETWEEN 1 AND 32),
    japanese_name TEXT NOT NULL DEFAULT '',
    FOREIGN KEY (id, kind) REFERENCES lexicon_entries(id, kind) ON DELETE CASCADE
) STRICT;

CREATE UNIQUE INDEX IF NOT EXISTS idx_radicals_character
    ON radicals (character) WHERE character IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_radicals_kangxi_number
    ON radicals (kangxi_number, id) WHERE kangxi_number IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_radicals_canonical_radical_id
    ON radicals (canonical_radical_id) WHERE canonical_radical_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_radicals_stroke_count
    ON radicals (stroke_count, id);

CREATE TABLE IF NOT EXISTS radical_positions (
    radical_id INTEGER NOT NULL REFERENCES radicals(id) ON DELETE CASCADE,
    position TEXT NOT NULL CHECK (position IN ('hen', 'tsukuri', 'kanmuri', 'ashi', 'tare', 'nyou', 'kamae', 'standalone')),
    PRIMARY KEY (radical_id, position)
) STRICT;

CREATE INDEX IF NOT EXISTS idx_radical_positions_position
    ON radical_positions (position, radical_id);

CREATE TABLE IF NOT EXISTS radical_translations (
    radical_id INTEGER NOT NULL REFERENCES radicals(id) ON DELETE CASCADE,
    locale TEXT NOT NULL CHECK (locale IN ('en', 'de')),
    name TEXT NOT NULL CHECK (length(trim(name)) > 0),
    mnemonic TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (radical_id, locale)
) STRICT;

CREATE INDEX IF NOT EXISTS idx_radical_translations_locale_name
    ON radical_translations (locale, name);

CREATE TABLE IF NOT EXISTS kanji (
    id INTEGER PRIMARY KEY,
    kind TEXT NOT NULL DEFAULT 'kanji' CHECK (kind = 'kanji'),
    character TEXT NOT NULL UNIQUE CHECK (length(trim(character)) > 0 AND character = trim(character)),
    stroke_count INTEGER NOT NULL CHECK (stroke_count BETWEEN 1 AND 64),
    kangxi_radical_id INTEGER REFERENCES radicals(id) ON DELETE RESTRICT,
    jlpt_level INTEGER CHECK (jlpt_level IS NULL OR jlpt_level BETWEEN 1 AND 5),
    joyo_grade INTEGER CHECK (joyo_grade IS NULL OR joyo_grade BETWEEN 1 AND 8),
    frequency_rank INTEGER CHECK (frequency_rank IS NULL OR frequency_rank >= 1),
    composition_type TEXT CHECK (composition_type IS NULL OR composition_type IN ('pictograph', 'ideograph', 'compound_ideograph', 'phono_semantic', 'derivative', 'borrowing')),
    FOREIGN KEY (id, kind) REFERENCES lexicon_entries(id, kind) ON DELETE CASCADE
) STRICT;

CREATE INDEX IF NOT EXISTS idx_kanji_kangxi_radical_id
    ON kanji (kangxi_radical_id, id) WHERE kangxi_radical_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_kanji_stroke_count
    ON kanji (stroke_count, id);
CREATE INDEX IF NOT EXISTS idx_kanji_jlpt_level
    ON kanji (jlpt_level, id) WHERE jlpt_level IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_kanji_joyo_grade
    ON kanji (joyo_grade, id) WHERE joyo_grade IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_kanji_frequency_rank
    ON kanji (frequency_rank, id) WHERE frequency_rank IS NOT NULL;

CREATE TABLE IF NOT EXISTS radical_origin_kanji (
    radical_id INTEGER PRIMARY KEY REFERENCES radicals(id) ON DELETE CASCADE,
    kanji_id INTEGER NOT NULL REFERENCES kanji(id) ON DELETE CASCADE
) STRICT;

CREATE INDEX IF NOT EXISTS idx_radical_origin_kanji_kanji_id
    ON radical_origin_kanji (kanji_id, radical_id);

CREATE TABLE IF NOT EXISTS kanji_readings (
    id INTEGER PRIMARY KEY,
    kanji_id INTEGER NOT NULL REFERENCES kanji(id) ON DELETE CASCADE,
    reading_type TEXT NOT NULL CHECK (reading_type IN ('on', 'kun', 'nanori')),
    reading TEXT NOT NULL CHECK (length(trim(reading)) > 0),
    okurigana TEXT NOT NULL DEFAULT '',
    is_primary INTEGER NOT NULL DEFAULT 0 CHECK (is_primary IN (0, 1)),
    is_joyo INTEGER NOT NULL DEFAULT 1 CHECK (is_joyo IN (0, 1)),
    sort_order INTEGER NOT NULL DEFAULT 0 CHECK (sort_order >= 0),
    UNIQUE (kanji_id, reading_type, reading, okurigana)
) STRICT;

CREATE INDEX IF NOT EXISTS idx_kanji_readings_kanji_order
    ON kanji_readings (kanji_id, reading_type, sort_order, id);
CREATE INDEX IF NOT EXISTS idx_kanji_readings_reading
    ON kanji_readings (reading);

CREATE TABLE IF NOT EXISTS kanji_translations (
    kanji_id INTEGER NOT NULL REFERENCES kanji(id) ON DELETE CASCADE,
    locale TEXT NOT NULL CHECK (locale IN ('en', 'de')),
    meaning_mnemonic TEXT NOT NULL DEFAULT '',
    reading_mnemonic TEXT NOT NULL DEFAULT '',
    etymology_note TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (kanji_id, locale)
) STRICT;

CREATE TABLE IF NOT EXISTS kanji_meanings (
    id INTEGER PRIMARY KEY,
    kanji_id INTEGER NOT NULL REFERENCES kanji(id) ON DELETE CASCADE,
    locale TEXT NOT NULL CHECK (locale IN ('en', 'de')),
    meaning TEXT NOT NULL CHECK (length(trim(meaning)) > 0),
    is_primary INTEGER NOT NULL DEFAULT 0 CHECK (is_primary IN (0, 1)),
    sort_order INTEGER NOT NULL DEFAULT 0 CHECK (sort_order >= 0),
    UNIQUE (kanji_id, locale, meaning)
) STRICT;

CREATE INDEX IF NOT EXISTS idx_kanji_meanings_locale_meaning
    ON kanji_meanings (locale, meaning);
CREATE INDEX IF NOT EXISTS idx_kanji_meanings_kanji_order
    ON kanji_meanings (kanji_id, locale, sort_order, id);

CREATE TABLE IF NOT EXISTS kanji_components (
    kanji_id INTEGER NOT NULL REFERENCES kanji(id) ON DELETE CASCADE,
    component_id INTEGER NOT NULL REFERENCES lexicon_entries(id) ON DELETE RESTRICT,
    role TEXT NOT NULL CHECK (role IN ('semantic', 'phonetic', 'component')),
    position TEXT CHECK (position IS NULL OR position IN ('hen', 'tsukuri', 'kanmuri', 'ashi', 'tare', 'nyou', 'kamae', 'inside')),
    sort_order INTEGER NOT NULL DEFAULT 0 CHECK (sort_order >= 0),
    PRIMARY KEY (kanji_id, component_id),
    CHECK (kanji_id != component_id)
) STRICT;

CREATE INDEX IF NOT EXISTS idx_kanji_components_component_role
    ON kanji_components (component_id, role, kanji_id);

CREATE TABLE IF NOT EXISTS lexicon_entry_tags (
    entry_id INTEGER NOT NULL REFERENCES lexicon_entries(id) ON DELETE CASCADE,
    key TEXT NOT NULL CHECK (length(trim(key)) > 0 AND key = trim(key)),
    value TEXT NOT NULL DEFAULT '' CHECK (value = trim(value)),
    PRIMARY KEY (entry_id, key, value)
) STRICT;

CREATE INDEX IF NOT EXISTS idx_lexicon_entry_tags_kv
    ON lexicon_entry_tags (key, value, entry_id);

-- +goose Down
DROP TABLE IF EXISTS lexicon_entry_tags;
DROP TABLE IF EXISTS kanji_components;
DROP TABLE IF EXISTS kanji_meanings;
DROP TABLE IF EXISTS kanji_translations;
DROP TABLE IF EXISTS kanji_readings;
DROP TABLE IF EXISTS radical_origin_kanji;
DROP TABLE IF EXISTS radical_translations;
DROP TABLE IF EXISTS radical_positions;
DROP TABLE IF EXISTS kanji;
UPDATE radicals SET canonical_radical_id = NULL;
DROP TABLE IF EXISTS radicals;
DROP TABLE IF EXISTS lexicon_entries;
