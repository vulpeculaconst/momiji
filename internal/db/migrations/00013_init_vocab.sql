-- +goose NO TRANSACTION
-- +goose Up
PRAGMA foreign_keys = OFF;
BEGIN IMMEDIATE;

-- =============================================================================
-- 1. Rebuild lexicon_entries: allow kind = 'vocab'
--    (Never rename lexicon_entries to _old first; drop then rename _new so
--     all 7 FK-referencing tables keep pointing at lexicon_entries.)
-- =============================================================================

CREATE TABLE lexicon_entries_new (
    id INTEGER PRIMARY KEY,
    public_id TEXT NOT NULL UNIQUE CHECK (length(trim(public_id)) > 0 AND public_id = trim(public_id)),
    kind TEXT NOT NULL CHECK (kind IN ('radical', 'kanji', 'vocab')),
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    updated_at INTEGER NOT NULL DEFAULT (unixepoch()),
    UNIQUE (id, kind)
) STRICT;

INSERT INTO lexicon_entries_new (id, public_id, kind, created_at, updated_at)
SELECT id, public_id, kind, created_at, updated_at
FROM lexicon_entries;

DROP TABLE lexicon_entries;
ALTER TABLE lexicon_entries_new RENAME TO lexicon_entries;

CREATE INDEX IF NOT EXISTS idx_lexicon_entries_kind_public_id
    ON lexicon_entries (kind, public_id, id);

-- =============================================================================
-- 2. Rebuild lexicon_sync_sources: add 'jmdict_vocab'
-- =============================================================================

CREATE TABLE lexicon_sync_sources_new (
    source_key TEXT PRIMARY KEY CHECK (source_key IN ('kanjidic2', 'kradfile', 'radicals_builtin', 'jmdict', 'jmdict_vocab', 'kanji_de_overlay', 'kanjivg')),
    source_url TEXT NOT NULL DEFAULT '',
    etag TEXT NOT NULL DEFAULT '',
    last_modified TEXT NOT NULL DEFAULT '',
    content_sha256 TEXT NOT NULL DEFAULT '',
    metadata_json TEXT NOT NULL DEFAULT '',
    synced_at INTEGER NOT NULL DEFAULT (unixepoch())
) STRICT;

INSERT INTO lexicon_sync_sources_new (
    source_key, source_url, etag, last_modified, content_sha256, metadata_json, synced_at
)
SELECT
    source_key, source_url, etag, last_modified, content_sha256, metadata_json, synced_at
FROM lexicon_sync_sources;

DROP TABLE lexicon_sync_sources;
ALTER TABLE lexicon_sync_sources_new RENAME TO lexicon_sync_sources;

-- =============================================================================
-- 3. Rebuild the 4 overlay reading tables: allow reading_type = 'vocab'
--    (Preserves exact column names: zero user_id on collection_item_overlay_*,
--     user_id kept on user_overlay_*.)
-- =============================================================================

CREATE TABLE collection_item_overlay_reading_rules_new (
    collection_id INTEGER NOT NULL,
    entry_id INTEGER NOT NULL,
    reading_type TEXT NOT NULL CHECK (reading_type IN ('on', 'kun', 'nanori', 'vocab')),
    reading TEXT NOT NULL CHECK (length(trim(reading)) BETWEEN 1 AND 64 AND reading = trim(reading)),
    okurigana TEXT NOT NULL DEFAULT '' CHECK (length(okurigana) <= 64 AND okurigana = trim(okurigana)),
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    PRIMARY KEY (collection_id, entry_id, reading_type, reading, okurigana),
    FOREIGN KEY (collection_id, entry_id) REFERENCES collection_items(collection_id, entry_id) ON DELETE CASCADE
) STRICT;

INSERT INTO collection_item_overlay_reading_rules_new (
    collection_id, entry_id, reading_type, reading, okurigana, created_at
)
SELECT collection_id, entry_id, reading_type, reading, okurigana, created_at
FROM collection_item_overlay_reading_rules;

DROP TABLE collection_item_overlay_reading_rules;
ALTER TABLE collection_item_overlay_reading_rules_new RENAME TO collection_item_overlay_reading_rules;

CREATE TABLE collection_item_overlay_custom_readings_new (
    collection_id INTEGER NOT NULL,
    entry_id INTEGER NOT NULL,
    reading_type TEXT NOT NULL CHECK (reading_type IN ('on', 'kun', 'nanori', 'vocab')),
    reading TEXT NOT NULL CHECK (length(trim(reading)) BETWEEN 1 AND 64 AND reading = trim(reading)),
    okurigana TEXT NOT NULL DEFAULT '' CHECK (length(okurigana) <= 64 AND okurigana = trim(okurigana)),
    is_primary INTEGER NOT NULL DEFAULT 0 CHECK (is_primary IN (0, 1)),
    sort_order INTEGER NOT NULL DEFAULT 0 CHECK (sort_order >= 0),
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    PRIMARY KEY (collection_id, entry_id, reading_type, reading, okurigana),
    FOREIGN KEY (collection_id, entry_id) REFERENCES collection_items(collection_id, entry_id) ON DELETE CASCADE
) STRICT;

INSERT INTO collection_item_overlay_custom_readings_new (
    collection_id, entry_id, reading_type, reading, okurigana, is_primary, sort_order, created_at
)
SELECT collection_id, entry_id, reading_type, reading, okurigana, is_primary, sort_order, created_at
FROM collection_item_overlay_custom_readings;

DROP TABLE collection_item_overlay_custom_readings;
ALTER TABLE collection_item_overlay_custom_readings_new RENAME TO collection_item_overlay_custom_readings;

CREATE TABLE user_overlay_reading_rules_new (
    user_id INTEGER NOT NULL,
    entry_id INTEGER NOT NULL,
    reading_type TEXT NOT NULL CHECK (reading_type IN ('on', 'kun', 'nanori', 'vocab')),
    reading TEXT NOT NULL CHECK (length(trim(reading)) BETWEEN 1 AND 64 AND reading = trim(reading)),
    okurigana TEXT NOT NULL DEFAULT '' CHECK (length(okurigana) <= 64 AND okurigana = trim(okurigana)),
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    PRIMARY KEY (user_id, entry_id, reading_type, reading, okurigana),
    FOREIGN KEY (user_id, entry_id) REFERENCES user_overlays(user_id, entry_id) ON DELETE CASCADE
) STRICT;

INSERT INTO user_overlay_reading_rules_new (
    user_id, entry_id, reading_type, reading, okurigana, created_at
)
SELECT user_id, entry_id, reading_type, reading, okurigana, created_at
FROM user_overlay_reading_rules;

DROP TABLE user_overlay_reading_rules;
ALTER TABLE user_overlay_reading_rules_new RENAME TO user_overlay_reading_rules;

CREATE TABLE user_overlay_custom_readings_new (
    user_id INTEGER NOT NULL,
    entry_id INTEGER NOT NULL,
    reading_type TEXT NOT NULL CHECK (reading_type IN ('on', 'kun', 'nanori', 'vocab')),
    reading TEXT NOT NULL CHECK (length(trim(reading)) BETWEEN 1 AND 64 AND reading = trim(reading)),
    okurigana TEXT NOT NULL DEFAULT '' CHECK (length(okurigana) <= 64 AND okurigana = trim(okurigana)),
    is_primary INTEGER NOT NULL DEFAULT 0 CHECK (is_primary IN (0, 1)),
    sort_order INTEGER NOT NULL DEFAULT 0 CHECK (sort_order >= 0),
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    PRIMARY KEY (user_id, entry_id, reading_type, reading, okurigana),
    FOREIGN KEY (user_id, entry_id) REFERENCES user_overlays(user_id, entry_id) ON DELETE CASCADE
) STRICT;

INSERT INTO user_overlay_custom_readings_new (
    user_id, entry_id, reading_type, reading, okurigana, is_primary, sort_order, created_at
)
SELECT user_id, entry_id, reading_type, reading, okurigana, is_primary, sort_order, created_at
FROM user_overlay_custom_readings;

DROP TABLE user_overlay_custom_readings;
ALTER TABLE user_overlay_custom_readings_new RENAME TO user_overlay_custom_readings;

-- =============================================================================
-- 4. Vocabulary tables (JMdict-aligned, extensible locales, composite FKs)
-- =============================================================================

CREATE TABLE IF NOT EXISTS lexicon_entry_sources (
    source_key TEXT NOT NULL CHECK (length(trim(source_key)) > 0 AND source_key = trim(source_key)),
    external_id TEXT NOT NULL CHECK (length(trim(external_id)) > 0 AND external_id = trim(external_id)),
    entry_id INTEGER NOT NULL REFERENCES lexicon_entries(id) ON DELETE CASCADE,
    PRIMARY KEY (source_key, external_id)
) STRICT;

CREATE INDEX IF NOT EXISTS idx_lexicon_entry_sources_entry
    ON lexicon_entry_sources (entry_id, source_key);

CREATE TABLE IF NOT EXISTS vocab (
    id INTEGER PRIMARY KEY,
    kind TEXT NOT NULL DEFAULT 'vocab' CHECK (kind = 'vocab'),
    display_form TEXT NOT NULL CHECK (length(trim(display_form)) > 0 AND display_form = trim(display_form)),
    primary_reading TEXT NOT NULL CHECK (length(trim(primary_reading)) > 0 AND primary_reading = trim(primary_reading)),
    is_common INTEGER NOT NULL DEFAULT 0 CHECK (is_common IN (0, 1)),
    usually_kana INTEGER NOT NULL DEFAULT 0 CHECK (usually_kana IN (0, 1)),
    frequency_rank INTEGER CHECK (frequency_rank IS NULL OR frequency_rank >= 1),
    frequency_sort_key INTEGER NOT NULL DEFAULT 2147483647 CHECK (frequency_sort_key >= 1),
    jlpt_level INTEGER CHECK (jlpt_level IS NULL OR jlpt_level BETWEEN 1 AND 5),
    pos_mask INTEGER NOT NULL DEFAULT 0 CHECK (pos_mask >= 0),
    FOREIGN KEY (id, kind) REFERENCES lexicon_entries(id, kind) ON DELETE CASCADE
) STRICT;

CREATE INDEX IF NOT EXISTS idx_vocab_common_freq
    ON vocab (is_common DESC, frequency_sort_key ASC, id ASC);
CREATE INDEX IF NOT EXISTS idx_vocab_jlpt_freq
    ON vocab (jlpt_level, is_common DESC, frequency_sort_key ASC, id ASC)
    WHERE jlpt_level IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_vocab_display_form
    ON vocab (display_form, id);
CREATE INDEX IF NOT EXISTS idx_vocab_primary_reading
    ON vocab (primary_reading, id);

CREATE TABLE IF NOT EXISTS vocab_forms (
    id INTEGER PRIMARY KEY,
    vocab_id INTEGER NOT NULL REFERENCES vocab(id) ON DELETE CASCADE,
    form TEXT NOT NULL CHECK (length(trim(form)) > 0 AND form = trim(form)),
    is_primary INTEGER NOT NULL DEFAULT 0 CHECK (is_primary IN (0, 1)),
    is_common INTEGER NOT NULL DEFAULT 0 CHECK (is_common IN (0, 1)),
    is_search_only INTEGER NOT NULL DEFAULT 0 CHECK (is_search_only IN (0, 1)),
    info_tags TEXT NOT NULL DEFAULT '[]' CHECK (json_valid(info_tags) AND json_type(info_tags) = 'array'),
    priority_tags TEXT NOT NULL DEFAULT '[]' CHECK (json_valid(priority_tags) AND json_type(priority_tags) = 'array'),
    sort_order INTEGER NOT NULL DEFAULT 0 CHECK (sort_order >= 0),
    UNIQUE (vocab_id, form),
    UNIQUE (vocab_id, id)
) STRICT;

CREATE UNIQUE INDEX IF NOT EXISTS idx_vocab_forms_primary
    ON vocab_forms (vocab_id) WHERE is_primary = 1;
CREATE INDEX IF NOT EXISTS idx_vocab_forms_vocab_order
    ON vocab_forms (vocab_id, sort_order, id);
CREATE INDEX IF NOT EXISTS idx_vocab_forms_form
    ON vocab_forms (form, vocab_id);

CREATE TABLE IF NOT EXISTS vocab_readings (
    id INTEGER PRIMARY KEY,
    vocab_id INTEGER NOT NULL REFERENCES vocab(id) ON DELETE CASCADE,
    reading TEXT NOT NULL CHECK (length(trim(reading)) > 0 AND reading = trim(reading)),
    is_primary INTEGER NOT NULL DEFAULT 0 CHECK (is_primary IN (0, 1)),
    is_common INTEGER NOT NULL DEFAULT 0 CHECK (is_common IN (0, 1)),
    is_search_only INTEGER NOT NULL DEFAULT 0 CHECK (is_search_only IN (0, 1)),
    no_kanji INTEGER NOT NULL DEFAULT 0 CHECK (no_kanji IN (0, 1)),
    info_tags TEXT NOT NULL DEFAULT '[]' CHECK (json_valid(info_tags) AND json_type(info_tags) = 'array'),
    priority_tags TEXT NOT NULL DEFAULT '[]' CHECK (json_valid(priority_tags) AND json_type(priority_tags) = 'array'),
    sort_order INTEGER NOT NULL DEFAULT 0 CHECK (sort_order >= 0),
    UNIQUE (vocab_id, reading),
    UNIQUE (vocab_id, id)
) STRICT;

CREATE UNIQUE INDEX IF NOT EXISTS idx_vocab_readings_primary
    ON vocab_readings (vocab_id) WHERE is_primary = 1;
CREATE INDEX IF NOT EXISTS idx_vocab_readings_vocab_order
    ON vocab_readings (vocab_id, sort_order, id);
CREATE INDEX IF NOT EXISTS idx_vocab_readings_reading
    ON vocab_readings (reading, vocab_id);

CREATE TABLE IF NOT EXISTS vocab_reading_restrictions (
    vocab_id INTEGER NOT NULL,
    reading_id INTEGER NOT NULL,
    form_id INTEGER NOT NULL,
    PRIMARY KEY (reading_id, form_id),
    FOREIGN KEY (vocab_id, reading_id) REFERENCES vocab_readings(vocab_id, id) ON DELETE CASCADE,
    FOREIGN KEY (vocab_id, form_id) REFERENCES vocab_forms(vocab_id, id) ON DELETE CASCADE
) STRICT;

CREATE INDEX IF NOT EXISTS idx_vocab_reading_restrictions_form
    ON vocab_reading_restrictions (vocab_id, form_id);

CREATE TABLE IF NOT EXISTS vocab_senses (
    id INTEGER PRIMARY KEY,
    vocab_id INTEGER NOT NULL REFERENCES vocab(id) ON DELETE CASCADE,
    sort_order INTEGER NOT NULL DEFAULT 0 CHECK (sort_order >= 0),
    UNIQUE (vocab_id, sort_order),
    UNIQUE (vocab_id, id)
) STRICT;

CREATE TABLE IF NOT EXISTS vocab_sense_glosses (
    id INTEGER PRIMARY KEY,
    sense_id INTEGER NOT NULL REFERENCES vocab_senses(id) ON DELETE CASCADE,
    locale TEXT NOT NULL CHECK (length(trim(locale)) BETWEEN 2 AND 16 AND locale = lower(trim(locale))),
    gloss TEXT NOT NULL CHECK (length(trim(gloss)) > 0 AND gloss = trim(gloss)),
    gloss_norm TEXT NOT NULL CHECK (length(trim(gloss_norm)) > 0 AND gloss_norm = lower(trim(gloss_norm))),
    is_expl INTEGER NOT NULL DEFAULT 0 CHECK (is_expl IN (0, 1)),
    sort_order INTEGER NOT NULL DEFAULT 0 CHECK (sort_order >= 0),
    UNIQUE (sense_id, locale, gloss_norm)
) STRICT;

CREATE INDEX IF NOT EXISTS idx_vocab_sense_glosses_sense_order
    ON vocab_sense_glosses (sense_id, locale, sort_order, id);
CREATE INDEX IF NOT EXISTS idx_vocab_sense_glosses_locale_norm
    ON vocab_sense_glosses (locale, gloss_norm, sense_id);

CREATE TABLE IF NOT EXISTS vocab_sense_tags (
    sense_id INTEGER NOT NULL REFERENCES vocab_senses(id) ON DELETE CASCADE,
    tag_kind TEXT NOT NULL CHECK (tag_kind IN ('pos', 'misc', 'field', 'dialect')),
    code TEXT NOT NULL CHECK (length(trim(code)) > 0 AND code = trim(code)),
    sort_order INTEGER NOT NULL DEFAULT 0 CHECK (sort_order >= 0),
    PRIMARY KEY (sense_id, tag_kind, code)
) STRICT;

CREATE INDEX IF NOT EXISTS idx_vocab_sense_tags_kind_code
    ON vocab_sense_tags (tag_kind, code, sense_id);

CREATE TABLE IF NOT EXISTS vocab_sense_form_restrictions (
    vocab_id INTEGER NOT NULL,
    sense_id INTEGER NOT NULL,
    form_id INTEGER NOT NULL,
    PRIMARY KEY (sense_id, form_id),
    FOREIGN KEY (vocab_id, sense_id) REFERENCES vocab_senses(vocab_id, id) ON DELETE CASCADE,
    FOREIGN KEY (vocab_id, form_id) REFERENCES vocab_forms(vocab_id, id) ON DELETE CASCADE
) STRICT;

CREATE INDEX IF NOT EXISTS idx_vocab_sense_form_restrictions_form
    ON vocab_sense_form_restrictions (vocab_id, form_id);

CREATE TABLE IF NOT EXISTS vocab_sense_reading_restrictions (
    vocab_id INTEGER NOT NULL,
    sense_id INTEGER NOT NULL,
    reading_id INTEGER NOT NULL,
    PRIMARY KEY (sense_id, reading_id),
    FOREIGN KEY (vocab_id, sense_id) REFERENCES vocab_senses(vocab_id, id) ON DELETE CASCADE,
    FOREIGN KEY (vocab_id, reading_id) REFERENCES vocab_readings(vocab_id, id) ON DELETE CASCADE
) STRICT;

CREATE INDEX IF NOT EXISTS idx_vocab_sense_reading_restrictions_reading
    ON vocab_sense_reading_restrictions (vocab_id, reading_id);

CREATE TABLE IF NOT EXISTS vocab_translations (
    vocab_id INTEGER NOT NULL REFERENCES vocab(id) ON DELETE CASCADE,
    locale TEXT NOT NULL CHECK (length(trim(locale)) BETWEEN 2 AND 16 AND locale = lower(trim(locale))),
    meaning_mnemonic TEXT NOT NULL DEFAULT '' CHECK (length(meaning_mnemonic) <= 4000),
    reading_mnemonic TEXT NOT NULL DEFAULT '' CHECK (length(reading_mnemonic) <= 4000),
    usage_note TEXT NOT NULL DEFAULT '' CHECK (length(usage_note) <= 8000),
    PRIMARY KEY (vocab_id, locale)
) STRICT;

-- ON DELETE CASCADE removes only the derived cross-reference link so deleting
-- a kanji is never blocked by JMdict vocabulary entries referencing it.
CREATE TABLE IF NOT EXISTS vocab_kanji (
    vocab_id INTEGER NOT NULL REFERENCES vocab(id) ON DELETE CASCADE,
    kanji_id INTEGER NOT NULL REFERENCES kanji(id) ON DELETE CASCADE,
    in_primary_form INTEGER NOT NULL DEFAULT 0 CHECK (in_primary_form IN (0, 1)),
    sort_order INTEGER NOT NULL DEFAULT 0 CHECK (sort_order >= 0),
    PRIMARY KEY (vocab_id, kanji_id)
) STRICT;

CREATE INDEX IF NOT EXISTS idx_vocab_kanji_kanji
    ON vocab_kanji (kanji_id, in_primary_form DESC, vocab_id);

CREATE VIRTUAL TABLE IF NOT EXISTS vocab_fts USING fts5(
    forms,
    forms_chars,
    search_forms,
    readings_kana,
    readings_romaji,
    glosses_primary,
    glosses_secondary,
    mnemonics,
    usage_notes,
    tags,
    tokenize='unicode61 remove_diacritics 2'
);

COMMIT;
PRAGMA foreign_keys = ON;
PRAGMA foreign_key_check;

-- +goose Down
PRAGMA foreign_keys = OFF;
BEGIN IMMEDIATE;

-- Clean all vocab references across the 7 tables referencing lexicon_entries
-- because PRAGMA foreign_keys = OFF suppresses ON DELETE CASCADE / SET NULL.
DELETE FROM collection_item_overlay_translations
WHERE entry_id IN (SELECT id FROM lexicon_entries WHERE kind = 'vocab');
DELETE FROM collection_item_overlay_synonyms
WHERE entry_id IN (SELECT id FROM lexicon_entries WHERE kind = 'vocab');
DELETE FROM collection_item_overlay_reading_rules
WHERE entry_id IN (SELECT id FROM lexicon_entries WHERE kind = 'vocab');
DELETE FROM collection_item_overlay_custom_readings
WHERE entry_id IN (SELECT id FROM lexicon_entries WHERE kind = 'vocab');
DELETE FROM collection_item_overlay_meaning_rules
WHERE entry_id IN (SELECT id FROM lexicon_entries WHERE kind = 'vocab');
DELETE FROM collection_items
WHERE entry_id IN (SELECT id FROM lexicon_entries WHERE kind = 'vocab');

DELETE FROM user_overlay_synonyms
WHERE entry_id IN (SELECT id FROM lexicon_entries WHERE kind = 'vocab');
DELETE FROM user_overlay_tags
WHERE entry_id IN (SELECT id FROM lexicon_entries WHERE kind = 'vocab');
DELETE FROM user_overlay_reading_rules
WHERE entry_id IN (SELECT id FROM lexicon_entries WHERE kind = 'vocab');
DELETE FROM user_overlay_custom_readings
WHERE entry_id IN (SELECT id FROM lexicon_entries WHERE kind = 'vocab');
DELETE FROM user_overlay_meaning_rules
WHERE entry_id IN (SELECT id FROM lexicon_entries WHERE kind = 'vocab');
DELETE FROM user_overlays
WHERE entry_id IN (SELECT id FROM lexicon_entries WHERE kind = 'vocab');

DELETE FROM lexicon_entry_tags
WHERE entry_id IN (SELECT id FROM lexicon_entries WHERE kind = 'vocab');
DELETE FROM kanji_components
WHERE component_id IN (SELECT id FROM lexicon_entries WHERE kind = 'vocab');

UPDATE study_session_cards
SET entry_id = NULL
WHERE entry_id IN (SELECT id FROM lexicon_entries WHERE kind = 'vocab');

-- Drop vocab FTS and tables.
DROP TABLE IF EXISTS vocab_fts;
DROP TABLE IF EXISTS vocab_kanji;
DROP TABLE IF EXISTS vocab_translations;
DROP TABLE IF EXISTS vocab_sense_reading_restrictions;
DROP TABLE IF EXISTS vocab_sense_form_restrictions;
DROP TABLE IF EXISTS vocab_sense_tags;
DROP TABLE IF EXISTS vocab_sense_glosses;
DROP TABLE IF EXISTS vocab_senses;
DROP TABLE IF EXISTS vocab_reading_restrictions;
DROP TABLE IF EXISTS vocab_readings;
DROP TABLE IF EXISTS vocab_forms;
DROP TABLE IF EXISTS vocab;
DROP TABLE IF EXISTS lexicon_entry_sources;

-- Restore the 4 overlay reading tables without 'vocab'.
CREATE TABLE collection_item_overlay_reading_rules_old (
    collection_id INTEGER NOT NULL,
    entry_id INTEGER NOT NULL,
    reading_type TEXT NOT NULL CHECK (reading_type IN ('on', 'kun', 'nanori')),
    reading TEXT NOT NULL CHECK (length(trim(reading)) BETWEEN 1 AND 64 AND reading = trim(reading)),
    okurigana TEXT NOT NULL DEFAULT '' CHECK (length(okurigana) <= 64 AND okurigana = trim(okurigana)),
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    PRIMARY KEY (collection_id, entry_id, reading_type, reading, okurigana),
    FOREIGN KEY (collection_id, entry_id) REFERENCES collection_items(collection_id, entry_id) ON DELETE CASCADE
) STRICT;

INSERT INTO collection_item_overlay_reading_rules_old (
    collection_id, entry_id, reading_type, reading, okurigana, created_at
)
SELECT collection_id, entry_id, reading_type, reading, okurigana, created_at
FROM collection_item_overlay_reading_rules
WHERE reading_type IN ('on', 'kun', 'nanori');

DROP TABLE collection_item_overlay_reading_rules;
ALTER TABLE collection_item_overlay_reading_rules_old RENAME TO collection_item_overlay_reading_rules;

CREATE TABLE collection_item_overlay_custom_readings_old (
    collection_id INTEGER NOT NULL,
    entry_id INTEGER NOT NULL,
    reading_type TEXT NOT NULL CHECK (reading_type IN ('on', 'kun', 'nanori')),
    reading TEXT NOT NULL CHECK (length(trim(reading)) BETWEEN 1 AND 64 AND reading = trim(reading)),
    okurigana TEXT NOT NULL DEFAULT '' CHECK (length(okurigana) <= 64 AND okurigana = trim(okurigana)),
    is_primary INTEGER NOT NULL DEFAULT 0 CHECK (is_primary IN (0, 1)),
    sort_order INTEGER NOT NULL DEFAULT 0 CHECK (sort_order >= 0),
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    PRIMARY KEY (collection_id, entry_id, reading_type, reading, okurigana),
    FOREIGN KEY (collection_id, entry_id) REFERENCES collection_items(collection_id, entry_id) ON DELETE CASCADE
) STRICT;

INSERT INTO collection_item_overlay_custom_readings_old (
    collection_id, entry_id, reading_type, reading, okurigana, is_primary, sort_order, created_at
)
SELECT collection_id, entry_id, reading_type, reading, okurigana, is_primary, sort_order, created_at
FROM collection_item_overlay_custom_readings
WHERE reading_type IN ('on', 'kun', 'nanori');

DROP TABLE collection_item_overlay_custom_readings;
ALTER TABLE collection_item_overlay_custom_readings_old RENAME TO collection_item_overlay_custom_readings;

CREATE TABLE user_overlay_reading_rules_old (
    user_id INTEGER NOT NULL,
    entry_id INTEGER NOT NULL,
    reading_type TEXT NOT NULL CHECK (reading_type IN ('on', 'kun', 'nanori')),
    reading TEXT NOT NULL CHECK (length(trim(reading)) BETWEEN 1 AND 64 AND reading = trim(reading)),
    okurigana TEXT NOT NULL DEFAULT '' CHECK (length(okurigana) <= 64 AND okurigana = trim(okurigana)),
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    PRIMARY KEY (user_id, entry_id, reading_type, reading, okurigana),
    FOREIGN KEY (user_id, entry_id) REFERENCES user_overlays(user_id, entry_id) ON DELETE CASCADE
) STRICT;

INSERT INTO user_overlay_reading_rules_old (
    user_id, entry_id, reading_type, reading, okurigana, created_at
)
SELECT user_id, entry_id, reading_type, reading, okurigana, created_at
FROM user_overlay_reading_rules
WHERE reading_type IN ('on', 'kun', 'nanori');

DROP TABLE user_overlay_reading_rules;
ALTER TABLE user_overlay_reading_rules_old RENAME TO user_overlay_reading_rules;

CREATE TABLE user_overlay_custom_readings_old (
    user_id INTEGER NOT NULL,
    entry_id INTEGER NOT NULL,
    reading_type TEXT NOT NULL CHECK (reading_type IN ('on', 'kun', 'nanori')),
    reading TEXT NOT NULL CHECK (length(trim(reading)) BETWEEN 1 AND 64 AND reading = trim(reading)),
    okurigana TEXT NOT NULL DEFAULT '' CHECK (length(okurigana) <= 64 AND okurigana = trim(okurigana)),
    is_primary INTEGER NOT NULL DEFAULT 0 CHECK (is_primary IN (0, 1)),
    sort_order INTEGER NOT NULL DEFAULT 0 CHECK (sort_order >= 0),
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    PRIMARY KEY (user_id, entry_id, reading_type, reading, okurigana),
    FOREIGN KEY (user_id, entry_id) REFERENCES user_overlays(user_id, entry_id) ON DELETE CASCADE
) STRICT;

INSERT INTO user_overlay_custom_readings_old (
    user_id, entry_id, reading_type, reading, okurigana, is_primary, sort_order, created_at
)
SELECT user_id, entry_id, reading_type, reading, okurigana, is_primary, sort_order, created_at
FROM user_overlay_custom_readings
WHERE reading_type IN ('on', 'kun', 'nanori');

DROP TABLE user_overlay_custom_readings;
ALTER TABLE user_overlay_custom_readings_old RENAME TO user_overlay_custom_readings;

-- Restore lexicon_sync_sources without 'jmdict_vocab'.
CREATE TABLE lexicon_sync_sources_old (
    source_key TEXT PRIMARY KEY CHECK (source_key IN ('kanjidic2', 'kradfile', 'radicals_builtin', 'jmdict', 'kanji_de_overlay', 'kanjivg')),
    source_url TEXT NOT NULL DEFAULT '',
    etag TEXT NOT NULL DEFAULT '',
    last_modified TEXT NOT NULL DEFAULT '',
    content_sha256 TEXT NOT NULL DEFAULT '',
    metadata_json TEXT NOT NULL DEFAULT '',
    synced_at INTEGER NOT NULL DEFAULT (unixepoch())
) STRICT;

INSERT INTO lexicon_sync_sources_old (
    source_key, source_url, etag, last_modified, content_sha256, metadata_json, synced_at
)
SELECT
    source_key, source_url, etag, last_modified, content_sha256, metadata_json, synced_at
FROM lexicon_sync_sources
WHERE source_key != 'jmdict_vocab';

DROP TABLE lexicon_sync_sources;
ALTER TABLE lexicon_sync_sources_old RENAME TO lexicon_sync_sources;

-- Restore lexicon_entries without 'vocab'.
CREATE TABLE lexicon_entries_old (
    id INTEGER PRIMARY KEY,
    public_id TEXT NOT NULL UNIQUE CHECK (length(trim(public_id)) > 0 AND public_id = trim(public_id)),
    kind TEXT NOT NULL CHECK (kind IN ('radical', 'kanji')),
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    updated_at INTEGER NOT NULL DEFAULT (unixepoch()),
    UNIQUE (id, kind)
) STRICT;

INSERT INTO lexicon_entries_old (id, public_id, kind, created_at, updated_at)
SELECT id, public_id, kind, created_at, updated_at
FROM lexicon_entries
WHERE kind IN ('radical', 'kanji');

DROP TABLE lexicon_entries;
ALTER TABLE lexicon_entries_old RENAME TO lexicon_entries;

CREATE INDEX IF NOT EXISTS idx_lexicon_entries_kind_public_id
    ON lexicon_entries (kind, public_id, id);

COMMIT;
PRAGMA foreign_keys = ON;
PRAGMA foreign_key_check;
