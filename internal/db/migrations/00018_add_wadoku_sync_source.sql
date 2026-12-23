-- +goose NO TRANSACTION
-- +goose Up
PRAGMA foreign_keys = OFF;
BEGIN IMMEDIATE;

CREATE TABLE lexicon_sync_sources_new (
    source_key TEXT PRIMARY KEY CHECK (source_key IN ('kanjidic2', 'kradfile', 'radicals_builtin', 'jmdict', 'jmdict_vocab', 'jmdict_furigana', 'kanji_de_overlay', 'kanjivg', 'wadoku')),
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

COMMIT;
PRAGMA foreign_keys = ON;
PRAGMA foreign_key_check;

-- +goose Down
PRAGMA foreign_keys = OFF;
BEGIN IMMEDIATE;

CREATE TABLE lexicon_sync_sources_old (
    source_key TEXT PRIMARY KEY CHECK (source_key IN ('kanjidic2', 'kradfile', 'radicals_builtin', 'jmdict', 'jmdict_vocab', 'jmdict_furigana', 'kanji_de_overlay', 'kanjivg')),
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
WHERE source_key != 'wadoku';

DROP TABLE lexicon_sync_sources;
ALTER TABLE lexicon_sync_sources_old RENAME TO lexicon_sync_sources;

COMMIT;
PRAGMA foreign_keys = ON;
PRAGMA foreign_key_check;
