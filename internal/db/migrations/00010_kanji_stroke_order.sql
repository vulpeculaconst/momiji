-- +goose Up
CREATE TABLE lexicon_sync_sources_new (
    source_key TEXT PRIMARY KEY CHECK (source_key IN ('kanjidic2', 'kradfile', 'radicals_builtin', 'jmdict', 'kanji_de_overlay', 'kanjivg')),
    source_url TEXT NOT NULL DEFAULT '',
    etag TEXT NOT NULL DEFAULT '',
    last_modified TEXT NOT NULL DEFAULT '',
    content_sha256 TEXT NOT NULL DEFAULT '',
    metadata_json TEXT NOT NULL DEFAULT '',
    synced_at INTEGER NOT NULL DEFAULT (unixepoch())
) STRICT;

INSERT INTO lexicon_sync_sources_new (
    source_key,
    source_url,
    etag,
    last_modified,
    content_sha256,
    metadata_json,
    synced_at
)
SELECT
    source_key,
    source_url,
    etag,
    last_modified,
    content_sha256,
    metadata_json,
    synced_at
FROM lexicon_sync_sources;

DROP TABLE lexicon_sync_sources;
ALTER TABLE lexicon_sync_sources_new RENAME TO lexicon_sync_sources;

CREATE TABLE IF NOT EXISTS kanji_strokes (
    kanji_id INTEGER NOT NULL REFERENCES kanji(id) ON DELETE CASCADE,
    stroke_index INTEGER NOT NULL CHECK (stroke_index BETWEEN 1 AND 64),
    svg_path TEXT NOT NULL CHECK (length(trim(svg_path)) > 0 AND svg_path = trim(svg_path)),
    PRIMARY KEY (kanji_id, stroke_index)
) STRICT;

-- +goose Down
DROP TABLE IF EXISTS kanji_strokes;

CREATE TABLE lexicon_sync_sources_old (
    source_key TEXT PRIMARY KEY CHECK (source_key IN ('kanjidic2', 'kradfile', 'radicals_builtin', 'jmdict', 'kanji_de_overlay')),
    source_url TEXT NOT NULL DEFAULT '',
    etag TEXT NOT NULL DEFAULT '',
    last_modified TEXT NOT NULL DEFAULT '',
    content_sha256 TEXT NOT NULL DEFAULT '',
    metadata_json TEXT NOT NULL DEFAULT '',
    synced_at INTEGER NOT NULL DEFAULT (unixepoch())
) STRICT;

INSERT INTO lexicon_sync_sources_old (
    source_key,
    source_url,
    etag,
    last_modified,
    content_sha256,
    metadata_json,
    synced_at
)
SELECT
    source_key,
    source_url,
    etag,
    last_modified,
    content_sha256,
    metadata_json,
    synced_at
FROM lexicon_sync_sources
WHERE source_key IN ('kanjidic2', 'kradfile', 'radicals_builtin', 'jmdict', 'kanji_de_overlay');

DROP TABLE lexicon_sync_sources;
ALTER TABLE lexicon_sync_sources_old RENAME TO lexicon_sync_sources;
