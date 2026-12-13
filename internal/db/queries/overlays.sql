-- name: GetOwnOverlayByEntryID :one
SELECT
    user_id,
    entry_id,
    meaning_mnemonic,
    reading_mnemonic,
    personal_note,
    bookmarked,
    created_at,
    updated_at
FROM user_overlays
WHERE user_id = ?
  AND entry_id = ?;

-- name: UpsertOwnOverlay :one
INSERT INTO user_overlays (
    user_id,
    entry_id,
    meaning_mnemonic,
    reading_mnemonic,
    personal_note,
    bookmarked,
    created_at,
    updated_at
)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT (user_id, entry_id) DO UPDATE SET
    meaning_mnemonic = excluded.meaning_mnemonic,
    reading_mnemonic = excluded.reading_mnemonic,
    personal_note = excluded.personal_note,
    bookmarked = excluded.bookmarked,
    updated_at = excluded.updated_at
RETURNING
    user_id,
    entry_id,
    meaning_mnemonic,
    reading_mnemonic,
    personal_note,
    bookmarked,
    created_at,
    updated_at;

-- name: DeleteOwnOverlay :execrows
DELETE FROM user_overlays
WHERE user_id = ?
  AND entry_id = ?;

-- name: ListOwnOverlaySynonyms :many
SELECT
    user_id,
    entry_id,
    synonym,
    synonym_norm,
    sort_order,
    created_at
FROM user_overlay_synonyms
WHERE user_id = ?
  AND entry_id = ?
ORDER BY sort_order ASC, synonym_norm ASC;

-- name: ListOwnOverlaySynonymsByEntryIDs :many
SELECT
    user_id,
    entry_id,
    synonym,
    synonym_norm,
    sort_order,
    created_at
FROM user_overlay_synonyms
WHERE user_id = ?
  AND entry_id IN (sqlc.slice('entry_ids'))
ORDER BY entry_id ASC, sort_order ASC, synonym_norm ASC;

-- name: InsertOwnOverlaySynonym :exec
INSERT INTO user_overlay_synonyms (
    user_id, entry_id, synonym, synonym_norm, sort_order, created_at
)
VALUES (?, ?, ?, ?, ?, ?);

-- name: DeleteOwnOverlaySynonyms :execrows
DELETE FROM user_overlay_synonyms
WHERE user_id = ?
  AND entry_id = ?;

-- name: ListOwnOverlayTags :many
SELECT
    user_id,
    entry_id,
    tag,
    tag_norm,
    created_at
FROM user_overlay_tags
WHERE user_id = ?
  AND entry_id = ?
ORDER BY tag_norm ASC;

-- name: ListOwnOverlayTagsByEntryIDs :many
SELECT
    user_id,
    entry_id,
    tag,
    tag_norm,
    created_at
FROM user_overlay_tags
WHERE user_id = ?
  AND entry_id IN (sqlc.slice('entry_ids'))
ORDER BY entry_id ASC, tag_norm ASC;

-- name: InsertOwnOverlayTag :exec
INSERT INTO user_overlay_tags (
    user_id, entry_id, tag, tag_norm, created_at
)
VALUES (?, ?, ?, ?, ?);

-- name: DeleteOwnOverlayTags :execrows
DELETE FROM user_overlay_tags
WHERE user_id = ?
  AND entry_id = ?;

-- name: ListOwnOverlayHiddenReadings :many
SELECT
    user_id,
    entry_id,
    reading_type,
    reading,
    okurigana,
    created_at
FROM user_overlay_hidden_readings
WHERE user_id = ?
  AND entry_id = ?
ORDER BY reading_type ASC, reading ASC, okurigana ASC;

-- name: ListOwnOverlayHiddenReadingsByEntryIDs :many
SELECT
    user_id,
    entry_id,
    reading_type,
    reading,
    okurigana,
    created_at
FROM user_overlay_hidden_readings
WHERE user_id = ?
  AND entry_id IN (sqlc.slice('entry_ids'))
ORDER BY entry_id ASC, reading_type ASC, reading ASC, okurigana ASC;

-- name: InsertOwnOverlayHiddenReading :exec
INSERT INTO user_overlay_hidden_readings (
    user_id, entry_id, reading_type, reading, okurigana, created_at
)
VALUES (?, ?, ?, ?, ?, ?);

-- name: DeleteOwnOverlayHiddenReadings :execrows
DELETE FROM user_overlay_hidden_readings
WHERE user_id = ?
  AND entry_id = ?;

-- name: ListOwnOverlayTagCounts :many
SELECT
    tag_norm,
    CAST(MIN(tag) AS TEXT) AS tag,
    COUNT(*) AS entry_count
FROM user_overlay_tags
WHERE user_id = ?
GROUP BY tag_norm
ORDER BY entry_count DESC, tag_norm ASC;

-- name: LookupOwnOverlayBadgesByEntryIDs :many
WITH target_user AS (
    SELECT CAST(sqlc.arg('user_id') AS INTEGER) AS user_id
),
target_entries AS (
    SELECT id, public_id
    FROM lexicon_entries
    WHERE id IN (sqlc.slice('entry_ids'))
),
syn_counts AS (
    SELECT uos.entry_id, COUNT(*) AS synonym_count
    FROM user_overlay_synonyms uos
    JOIN target_entries te ON te.id = uos.entry_id
    CROSS JOIN target_user tu
    WHERE uos.user_id = tu.user_id
    GROUP BY uos.entry_id
),
hidden_counts AS (
    SELECT uohr.entry_id, COUNT(*) AS hidden_reading_count
    FROM user_overlay_hidden_readings uohr
    JOIN target_entries te ON te.id = uohr.entry_id
    CROSS JOIN target_user tu
    WHERE uohr.user_id = tu.user_id
    GROUP BY uohr.entry_id
)
SELECT
    uo.entry_id,
    te.public_id AS entry_public_id,
    uo.bookmarked,
    CAST((uo.personal_note != '') AS INTEGER) AS has_note,
    CAST((uo.meaning_mnemonic != '' OR uo.reading_mnemonic != '') AS INTEGER) AS has_mnemonic,
    CAST(COALESCE(sc.synonym_count, 0) AS INTEGER) AS synonym_count,
    CAST(COALESCE(hc.hidden_reading_count, 0) AS INTEGER) AS hidden_reading_count
FROM user_overlays uo
JOIN target_entries te ON te.id = uo.entry_id
CROSS JOIN target_user tu
LEFT JOIN syn_counts sc ON sc.entry_id = uo.entry_id
LEFT JOIN hidden_counts hc ON hc.entry_id = uo.entry_id
WHERE uo.user_id = tu.user_id
ORDER BY uo.entry_id ASC;

-- ListOwnOverlays supports sort_by IN ('updated_desc', 'updated_asc').
-- All sorts tie-break on le.public_id ASC so cursors never expose internal integer IDs.
-- name: ListOwnOverlays :many
WITH sort_opt AS (
    SELECT CAST(sqlc.arg('sort_by') AS TEXT) AS sort_by
)
SELECT
    uo.user_id,
    uo.entry_id,
    le.public_id AS entry_public_id,
    le.kind AS entry_kind,
    uo.meaning_mnemonic,
    uo.reading_mnemonic,
    uo.personal_note,
    uo.bookmarked,
    uo.created_at,
    uo.updated_at
FROM user_overlays uo
JOIN lexicon_entries le ON le.id = uo.entry_id
LEFT JOIN kanji k ON k.id = le.id AND le.kind = 'kanji'
LEFT JOIN radicals r ON r.id = le.id AND le.kind = 'radical'
CROSS JOIN sort_opt
WHERE uo.user_id = sqlc.arg('user_id')
  AND (
      CAST(sqlc.narg('kind') AS TEXT) IS NULL
      OR le.kind = CAST(sqlc.narg('kind') AS TEXT)
  )
  AND (
      CAST(sqlc.narg('bookmarked') AS INTEGER) IS NULL
      OR uo.bookmarked = CAST(sqlc.narg('bookmarked') AS INTEGER)
  )
  AND (
      CAST(sqlc.narg('tag_norm') AS TEXT) IS NULL
      OR EXISTS (
          SELECT 1
          FROM user_overlay_tags uot
          WHERE uot.user_id = uo.user_id
            AND uot.entry_id = uo.entry_id
            AND uot.tag_norm = CAST(sqlc.narg('tag_norm') AS TEXT)
      )
  )
  AND (
      CAST(sqlc.narg('q') AS TEXT) IS NULL
      OR CAST(sqlc.narg('q') AS TEXT) = ''
      OR (uo.meaning_mnemonic LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
      OR (uo.reading_mnemonic LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
      OR (uo.personal_note LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
      OR (k.character IS NOT NULL AND (k.character LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\'))
      OR (r.character IS NOT NULL AND (r.character LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\'))
      OR (r.slug IS NOT NULL AND (r.slug LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\'))
      OR EXISTS (
          SELECT 1
          FROM user_overlay_synonyms uos
          WHERE uos.user_id = uo.user_id
            AND uos.entry_id = uo.entry_id
            AND (uos.synonym LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
      )
      OR EXISTS (
          SELECT 1
          FROM user_overlay_tags uot
          WHERE uot.user_id = uo.user_id
            AND uot.entry_id = uo.entry_id
            AND (uot.tag LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
      )
      OR EXISTS (
          SELECT 1
          FROM kanji_meanings km
          WHERE km.kanji_id = uo.entry_id
            AND (km.meaning LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
      )
      OR EXISTS (
          SELECT 1
          FROM radical_translations rt
          WHERE rt.radical_id = uo.entry_id
            AND (rt.name LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
      )
  )
  AND (
      CAST(sqlc.narg('cursor_public_id') AS TEXT) IS NULL
      OR (
          sort_opt.sort_by = 'updated_asc'
          AND (
              uo.updated_at > CAST(sqlc.narg('cursor_updated_at') AS INTEGER)
              OR (
                  uo.updated_at = CAST(sqlc.narg('cursor_updated_at') AS INTEGER)
                  AND le.public_id > CAST(sqlc.narg('cursor_public_id') AS TEXT)
              )
          )
      )
      OR (
          sort_opt.sort_by != 'updated_asc'
          AND (
              uo.updated_at < CAST(sqlc.narg('cursor_updated_at') AS INTEGER)
              OR (
                  uo.updated_at = CAST(sqlc.narg('cursor_updated_at') AS INTEGER)
                  AND le.public_id > CAST(sqlc.narg('cursor_public_id') AS TEXT)
              )
          )
      )
  )
ORDER BY
    CASE WHEN sort_opt.sort_by = 'updated_asc' THEN uo.updated_at END ASC,
    CASE WHEN sort_opt.sort_by != 'updated_asc' THEN uo.updated_at END DESC,
    le.public_id ASC
LIMIT CAST(sqlc.arg('limit') AS INTEGER);

-- name: CountOwnOverlays :one
SELECT COUNT(*) AS total
FROM user_overlays uo
JOIN lexicon_entries le ON le.id = uo.entry_id
LEFT JOIN kanji k ON k.id = le.id AND le.kind = 'kanji'
LEFT JOIN radicals r ON r.id = le.id AND le.kind = 'radical'
WHERE uo.user_id = sqlc.arg('user_id')
  AND (
      CAST(sqlc.narg('kind') AS TEXT) IS NULL
      OR le.kind = CAST(sqlc.narg('kind') AS TEXT)
  )
  AND (
      CAST(sqlc.narg('bookmarked') AS INTEGER) IS NULL
      OR uo.bookmarked = CAST(sqlc.narg('bookmarked') AS INTEGER)
  )
  AND (
      CAST(sqlc.narg('tag_norm') AS TEXT) IS NULL
      OR EXISTS (
          SELECT 1
          FROM user_overlay_tags uot
          WHERE uot.user_id = uo.user_id
            AND uot.entry_id = uo.entry_id
            AND uot.tag_norm = CAST(sqlc.narg('tag_norm') AS TEXT)
      )
  )
  AND (
      CAST(sqlc.narg('q') AS TEXT) IS NULL
      OR CAST(sqlc.narg('q') AS TEXT) = ''
      OR (uo.meaning_mnemonic LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
      OR (uo.reading_mnemonic LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
      OR (uo.personal_note LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
      OR (k.character IS NOT NULL AND (k.character LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\'))
      OR (r.character IS NOT NULL AND (r.character LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\'))
      OR (r.slug IS NOT NULL AND (r.slug LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\'))
      OR EXISTS (
          SELECT 1
          FROM user_overlay_synonyms uos
          WHERE uos.user_id = uo.user_id
            AND uos.entry_id = uo.entry_id
            AND (uos.synonym LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
      )
      OR EXISTS (
          SELECT 1
          FROM user_overlay_tags uot
          WHERE uot.user_id = uo.user_id
            AND uot.entry_id = uo.entry_id
            AND (uot.tag LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
      )
      OR EXISTS (
          SELECT 1
          FROM kanji_meanings km
          WHERE km.kanji_id = uo.entry_id
            AND (km.meaning LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
      )
      OR EXISTS (
          SELECT 1
          FROM radical_translations rt
          WHERE rt.radical_id = uo.entry_id
            AND (rt.name LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
      )
  );
