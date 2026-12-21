-- +goose NO TRANSACTION
-- +goose Up
PRAGMA foreign_keys = OFF;
BEGIN IMMEDIATE;

-- =============================================================================
-- 1. Rebuild collection_items: add nullable parent_entry_id with Dual-FK
--    (Never rename collection_items to _old first; drop then rename _new so
--     all 5 collection_item_overlay_* FKs stay bound to collection_items.)
-- =============================================================================

CREATE TABLE collection_items_new (
    collection_id INTEGER NOT NULL REFERENCES collections(id) ON DELETE CASCADE,
    entry_id INTEGER NOT NULL REFERENCES lexicon_entries(id) ON DELETE CASCADE,
    parent_entry_id INTEGER REFERENCES kanji(id) ON DELETE SET NULL,
    sort_order INTEGER NOT NULL CHECK (sort_order >= 0),
    note TEXT NOT NULL DEFAULT '' CHECK (length(note) <= 8000),
    reading_selection_mode TEXT NOT NULL DEFAULT 'all_except_hidden'
        CHECK (reading_selection_mode IN ('all_except_hidden', 'selected_only')),
    added_by_user_id INTEGER REFERENCES users(id) ON DELETE SET NULL,
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    updated_at INTEGER NOT NULL DEFAULT (unixepoch()),
    PRIMARY KEY (collection_id, entry_id),
    UNIQUE (collection_id, sort_order),
    CHECK (parent_entry_id IS NULL OR parent_entry_id != entry_id),
    FOREIGN KEY (collection_id, parent_entry_id)
        REFERENCES collection_items_new(collection_id, entry_id) ON DELETE NO ACTION
) STRICT;

INSERT INTO collection_items_new (
    collection_id,
    entry_id,
    parent_entry_id,
    sort_order,
    note,
    reading_selection_mode,
    added_by_user_id,
    created_at,
    updated_at
)
SELECT
    collection_id,
    entry_id,
    NULL,
    sort_order,
    note,
    reading_selection_mode,
    added_by_user_id,
    created_at,
    updated_at
FROM collection_items;

DROP TABLE collection_items;
ALTER TABLE collection_items_new RENAME TO collection_items;

CREATE INDEX IF NOT EXISTS idx_collection_items_entry
    ON collection_items (entry_id, collection_id);
CREATE INDEX IF NOT EXISTS idx_collection_items_added_by
    ON collection_items (added_by_user_id)
    WHERE added_by_user_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_collection_items_collection_parent_sort
    ON collection_items (collection_id, parent_entry_id, sort_order)
    WHERE parent_entry_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_collection_items_parent_entry
    ON collection_items (parent_entry_id)
    WHERE parent_entry_id IS NOT NULL;

-- =============================================================================
-- 2. Rebuild lexicon_sync_sources: add 'jmdict_furigana'
-- =============================================================================

CREATE TABLE lexicon_sync_sources_new (
    source_key TEXT PRIMARY KEY CHECK (source_key IN ('kanjidic2', 'kradfile', 'radicals_builtin', 'jmdict', 'jmdict_vocab', 'jmdict_furigana', 'kanji_de_overlay', 'kanjivg')),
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
-- 3. Furigana & per-kanji reading alignment tables
-- =============================================================================

CREATE TABLE IF NOT EXISTS vocab_furigana (
    vocab_id INTEGER NOT NULL,
    form_id INTEGER NOT NULL,
    reading_id INTEGER NOT NULL,
    segments_json TEXT NOT NULL CHECK (json_valid(segments_json) AND json_type(segments_json) = 'array'),
    source TEXT NOT NULL CHECK (source IN ('jmdict_furigana', 'heuristic')),
    is_irregular INTEGER NOT NULL DEFAULT 0 CHECK (is_irregular IN (0, 1)),
    PRIMARY KEY (vocab_id, form_id, reading_id),
    FOREIGN KEY (vocab_id, form_id) REFERENCES vocab_forms(vocab_id, id) ON DELETE CASCADE,
    FOREIGN KEY (vocab_id, reading_id) REFERENCES vocab_readings(vocab_id, id) ON DELETE CASCADE
) STRICT;

CREATE INDEX IF NOT EXISTS idx_vocab_furigana_vocab_reading
    ON vocab_furigana (vocab_id, reading_id);

CREATE TABLE IF NOT EXISTS vocab_kanji_readings (
    vocab_id INTEGER NOT NULL,
    form_id INTEGER NOT NULL,
    reading_id INTEGER NOT NULL,
    kanji_id INTEGER NOT NULL REFERENCES kanji(id) ON DELETE CASCADE,
    char_index INTEGER NOT NULL CHECK (char_index >= 0),
    reading_kana TEXT NOT NULL CHECK (length(trim(reading_kana)) > 0 AND reading_kana = trim(reading_kana)),
    reading_norm TEXT NOT NULL CHECK (length(trim(reading_norm)) > 0 AND reading_norm = trim(reading_norm)),
    okurigana TEXT NOT NULL DEFAULT '' CHECK (okurigana = trim(okurigana)),
    reading_type TEXT CHECK (reading_type IS NULL OR reading_type IN ('on', 'kun', 'nanori')),
    is_irregular INTEGER NOT NULL DEFAULT 0 CHECK (is_irregular IN (0, 1)),
    in_primary_pair INTEGER NOT NULL DEFAULT 0 CHECK (in_primary_pair IN (0, 1)),
    source TEXT NOT NULL CHECK (source IN ('jmdict_furigana', 'heuristic')),
    PRIMARY KEY (vocab_id, form_id, reading_id, kanji_id, char_index),
    FOREIGN KEY (vocab_id, form_id, reading_id)
        REFERENCES vocab_furigana(vocab_id, form_id, reading_id) ON DELETE CASCADE
) STRICT;

CREATE INDEX IF NOT EXISTS idx_vocab_kanji_readings_kanji_norm_okuri
    ON vocab_kanji_readings (kanji_id, reading_norm, okurigana, in_primary_pair DESC, vocab_id);

CREATE INDEX IF NOT EXISTS idx_vocab_kanji_readings_kanji_irregular
    ON vocab_kanji_readings (kanji_id, in_primary_pair DESC, vocab_id)
    WHERE is_irregular = 1;

COMMIT;
PRAGMA foreign_keys = ON;
PRAGMA foreign_key_check;

-- +goose Down
PRAGMA foreign_keys = OFF;
BEGIN IMMEDIATE;

DROP TABLE IF EXISTS vocab_kanji_readings;
DROP TABLE IF EXISTS vocab_furigana;

CREATE TABLE lexicon_sync_sources_old (
    source_key TEXT PRIMARY KEY CHECK (source_key IN ('kanjidic2', 'kradfile', 'radicals_builtin', 'jmdict', 'jmdict_vocab', 'kanji_de_overlay', 'kanjivg')),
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
WHERE source_key != 'jmdict_furigana';

DROP TABLE lexicon_sync_sources;
ALTER TABLE lexicon_sync_sources_old RENAME TO lexicon_sync_sources;

-- Rebuild collection_items without parent_entry_id (preserving all rows and overlay FKs).
CREATE TABLE collection_items_old (
    collection_id INTEGER NOT NULL REFERENCES collections(id) ON DELETE CASCADE,
    entry_id INTEGER NOT NULL REFERENCES lexicon_entries(id) ON DELETE CASCADE,
    sort_order INTEGER NOT NULL CHECK (sort_order >= 0),
    note TEXT NOT NULL DEFAULT '' CHECK (length(note) <= 8000),
    reading_selection_mode TEXT NOT NULL DEFAULT 'all_except_hidden'
        CHECK (reading_selection_mode IN ('all_except_hidden', 'selected_only')),
    added_by_user_id INTEGER REFERENCES users(id) ON DELETE SET NULL,
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    updated_at INTEGER NOT NULL DEFAULT (unixepoch()),
    PRIMARY KEY (collection_id, entry_id),
    UNIQUE (collection_id, sort_order)
) STRICT;

INSERT INTO collection_items_old (
    collection_id,
    entry_id,
    sort_order,
    note,
    reading_selection_mode,
    added_by_user_id,
    created_at,
    updated_at
)
SELECT
    collection_id,
    entry_id,
    sort_order,
    note,
    reading_selection_mode,
    added_by_user_id,
    created_at,
    updated_at
FROM collection_items;

DROP TABLE collection_items;
ALTER TABLE collection_items_old RENAME TO collection_items;

CREATE INDEX IF NOT EXISTS idx_collection_items_entry
    ON collection_items (entry_id, collection_id);
CREATE INDEX IF NOT EXISTS idx_collection_items_added_by
    ON collection_items (added_by_user_id)
    WHERE added_by_user_id IS NOT NULL;

COMMIT;
PRAGMA foreign_keys = ON;
PRAGMA foreign_key_check;
