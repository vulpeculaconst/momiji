-- name: GetSyncSource :one
SELECT source_key, source_url, etag, last_modified, content_sha256, metadata_json, synced_at
FROM lexicon_sync_sources
WHERE source_key = ?;

-- name: ListSyncSources :many
SELECT source_key, source_url, etag, last_modified, content_sha256, metadata_json, synced_at
FROM lexicon_sync_sources
ORDER BY source_key ASC;

-- name: UpsertSyncSource :exec
INSERT INTO lexicon_sync_sources (
    source_key,
    source_url,
    etag,
    last_modified,
    content_sha256,
    metadata_json,
    synced_at
)
VALUES (?, ?, ?, ?, ?, ?, unixepoch())
ON CONFLICT (source_key) DO UPDATE SET
    source_url = excluded.source_url,
    etag = excluded.etag,
    last_modified = excluded.last_modified,
    content_sha256 = excluded.content_sha256,
    metadata_json = excluded.metadata_json,
    synced_at = unixepoch();

-- name: DeleteSyncSource :execrows
DELETE FROM lexicon_sync_sources
WHERE source_key = ?;

-- name: ListAllRadicalSlugIDs :many
SELECT r.id, le.public_id, r.slug
FROM radicals r
JOIN lexicon_entries le ON le.id = r.id AND le.kind = r.kind
ORDER BY r.id ASC;

-- name: ListAllKanjiCharIDs :many
SELECT k.id, le.public_id, k.character
FROM kanji k
JOIN lexicon_entries le ON le.id = k.id AND le.kind = k.kind
ORDER BY k.id ASC;

-- name: CountRadicalsTotal :one
SELECT COUNT(*) AS total
FROM radicals;

-- name: CountKanjiTotal :one
SELECT COUNT(*) AS total
FROM kanji;

-- name: UpdateSyncedRadical :execrows
UPDATE radicals
SET
    character = ?,
    kangxi_number = ?,
    canonical_radical_id = ?,
    stroke_count = ?,
    japanese_name = ?
WHERE id = ?;

-- name: InsertRadicalPositionIgnore :exec
INSERT OR IGNORE INTO radical_positions (radical_id, position)
VALUES (?, ?);

-- name: DeleteRadicalPositionsForSync :execrows
DELETE FROM radical_positions
WHERE radical_id = ?;

-- name: UpsertRadicalTranslationName :exec
INSERT INTO radical_translations (radical_id, locale, name, mnemonic)
VALUES (?, ?, ?, '')
ON CONFLICT (radical_id, locale) DO UPDATE SET
    name = excluded.name;

-- name: InsertRadicalTranslationIgnore :exec
INSERT OR IGNORE INTO radical_translations (radical_id, locale, name, mnemonic)
VALUES (?, ?, ?, '');

-- name: InsertRadicalOriginKanjiIgnore :exec
INSERT OR IGNORE INTO radical_origin_kanji (radical_id, kanji_id)
VALUES (?, ?);

-- name: UpdateSyncedKanji :execrows
UPDATE kanji
SET
    stroke_count = ?,
    kangxi_radical_id = ?,
    jlpt_level = ?,
    joyo_grade = ?,
    frequency_rank = ?
WHERE id = ?;

-- name: InsertKanjiReadingIgnore :exec
INSERT OR IGNORE INTO kanji_readings (
    kanji_id, reading_type, reading, okurigana, is_primary, is_joyo, sort_order
)
VALUES (?, ?, ?, ?, ?, ?, ?);

-- name: DeleteKanjiReadingsForSync :execrows
DELETE FROM kanji_readings
WHERE kanji_id = ?;

-- name: InsertKanjiMeaningIgnore :exec
INSERT OR IGNORE INTO kanji_meanings (
    kanji_id, locale, meaning, is_primary, sort_order
)
VALUES (?, ?, ?, ?, ?);

-- name: DeleteKanjiMeaningsByLocaleForSync :execrows
DELETE FROM kanji_meanings
WHERE kanji_id = ? AND locale = ?;

-- name: InsertKanjiComponentIgnore :exec
INSERT OR IGNORE INTO kanji_components (
    kanji_id, component_id, role, position, sort_order
)
VALUES (?, ?, ?, ?, ?);

-- name: DeleteKanjiComponentsByRole :execrows
DELETE FROM kanji_components
WHERE kanji_id = ? AND role = ?;

-- name: InsertEntryTagIgnore :exec
INSERT OR IGNORE INTO lexicon_entry_tags (entry_id, key, value)
VALUES (?, ?, ?);

-- name: InsertKanjiStrokeIgnore :exec
INSERT OR IGNORE INTO kanji_strokes (kanji_id, stroke_index, svg_path)
VALUES (?, ?, ?);

-- name: DeleteKanjiStrokesForSync :execrows
DELETE FROM kanji_strokes
WHERE kanji_id = ?;

-- name: DeleteAllKanjiStrokesForSync :execrows
DELETE FROM kanji_strokes;

-- name: ListEntrySourcesByExternalIDs :many
SELECT les.external_id, les.entry_id, le.public_id
FROM lexicon_entry_sources les
JOIN lexicon_entries le ON le.id = les.entry_id
WHERE les.source_key = sqlc.arg('source_key')
  AND les.external_id IN (sqlc.slice('external_ids'))
ORDER BY les.entry_id ASC;

-- name: ListEntrySourcesByEntryIDs :many
SELECT entry_id, source_key, external_id
FROM lexicon_entry_sources
WHERE entry_id IN (sqlc.slice('entry_ids'))
ORDER BY entry_id ASC, source_key ASC, external_id ASC;

-- name: UpsertLexiconEntrySource :exec
INSERT INTO lexicon_entry_sources (source_key, external_id, entry_id)
VALUES (sqlc.arg('source_key'), sqlc.arg('external_id'), sqlc.arg('entry_id'))
ON CONFLICT (source_key, external_id) DO UPDATE SET
    entry_id = excluded.entry_id;

-- name: DeleteLexiconEntrySourcesByEntryID :execrows
DELETE FROM lexicon_entry_sources
WHERE entry_id = sqlc.arg('entry_id');

-- name: ListAllKanjiReadingsForSync :many
SELECT
    kr.kanji_id,
    k.character,
    kr.reading_type,
    kr.reading,
    kr.okurigana
FROM kanji_readings kr
JOIN kanji k ON k.id = kr.kanji_id
ORDER BY kr.kanji_id ASC, kr.reading_type ASC, kr.sort_order ASC, kr.id ASC;

