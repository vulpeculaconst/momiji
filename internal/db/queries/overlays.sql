-- name: GetOwnOverlayByEntryID :one
SELECT
    user_id,
    entry_id,
    meaning_mnemonic,
    reading_mnemonic,
    personal_note,
    bookmarked,
    reading_selection_mode,
    meaning_selection_mode,
    created_at,
    updated_at
FROM user_overlays
WHERE user_id = ?
  AND entry_id = ?;

-- name: ListOwnOverlaysByEntryIDs :many
SELECT
    user_id,
    entry_id,
    meaning_mnemonic,
    reading_mnemonic,
    personal_note,
    bookmarked,
    reading_selection_mode,
    meaning_selection_mode,
    created_at,
    updated_at
FROM user_overlays
WHERE user_id = ?
  AND entry_id IN (sqlc.slice('entry_ids'))
ORDER BY entry_id ASC;

-- name: UpsertOwnOverlay :one
INSERT INTO user_overlays (
    user_id,
    entry_id,
    meaning_mnemonic,
    reading_mnemonic,
    personal_note,
    bookmarked,
    reading_selection_mode,
    meaning_selection_mode,
    created_at,
    updated_at
)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT (user_id, entry_id) DO UPDATE SET
    meaning_mnemonic = excluded.meaning_mnemonic,
    reading_mnemonic = excluded.reading_mnemonic,
    personal_note = excluded.personal_note,
    bookmarked = excluded.bookmarked,
    reading_selection_mode = excluded.reading_selection_mode,
    meaning_selection_mode = excluded.meaning_selection_mode,
    updated_at = excluded.updated_at
RETURNING
    user_id,
    entry_id,
    meaning_mnemonic,
    reading_mnemonic,
    personal_note,
    bookmarked,
    reading_selection_mode,
    meaning_selection_mode,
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

-- name: ListOwnOverlayReadingRules :many
SELECT
    user_id,
    entry_id,
    reading_type,
    reading,
    okurigana,
    created_at
FROM user_overlay_reading_rules
WHERE user_id = ?
  AND entry_id = ?
ORDER BY reading_type ASC, reading ASC, okurigana ASC;

-- name: ListOwnOverlayReadingRulesByEntryIDs :many
SELECT
    user_id,
    entry_id,
    reading_type,
    reading,
    okurigana,
    created_at
FROM user_overlay_reading_rules
WHERE user_id = ?
  AND entry_id IN (sqlc.slice('entry_ids'))
ORDER BY entry_id ASC, reading_type ASC, reading ASC, okurigana ASC;

-- name: InsertOwnOverlayReadingRule :exec
INSERT INTO user_overlay_reading_rules (
    user_id, entry_id, reading_type, reading, okurigana, created_at
)
VALUES (?, ?, ?, ?, ?, ?);

-- name: DeleteOwnOverlayReadingRules :execrows
DELETE FROM user_overlay_reading_rules
WHERE user_id = ?
  AND entry_id = ?;

-- name: ListOwnOverlayCustomReadings :many
SELECT
    user_id,
    entry_id,
    reading_type,
    reading,
    okurigana,
    is_primary,
    sort_order,
    created_at
FROM user_overlay_custom_readings
WHERE user_id = ?
  AND entry_id = ?
ORDER BY sort_order ASC, reading_type ASC, reading ASC, okurigana ASC;

-- name: ListOwnOverlayCustomReadingsByEntryIDs :many
SELECT
    user_id,
    entry_id,
    reading_type,
    reading,
    okurigana,
    is_primary,
    sort_order,
    created_at
FROM user_overlay_custom_readings
WHERE user_id = ?
  AND entry_id IN (sqlc.slice('entry_ids'))
ORDER BY entry_id ASC, sort_order ASC, reading_type ASC, reading ASC, okurigana ASC;

-- name: InsertOwnOverlayCustomReading :exec
INSERT INTO user_overlay_custom_readings (
    user_id, entry_id, reading_type, reading, okurigana, is_primary, sort_order, created_at
)
VALUES (?, ?, ?, ?, ?, ?, ?, ?);

-- name: DeleteOwnOverlayCustomReadings :execrows
DELETE FROM user_overlay_custom_readings
WHERE user_id = ?
  AND entry_id = ?;

-- name: ListOwnOverlayMeaningRules :many
SELECT
    user_id,
    entry_id,
    locale,
    meaning_norm,
    created_at
FROM user_overlay_meaning_rules
WHERE user_id = ?
  AND entry_id = ?
ORDER BY locale ASC, meaning_norm ASC;

-- name: ListOwnOverlayMeaningRulesByEntryIDs :many
SELECT
    user_id,
    entry_id,
    locale,
    meaning_norm,
    created_at
FROM user_overlay_meaning_rules
WHERE user_id = ?
  AND entry_id IN (sqlc.slice('entry_ids'))
ORDER BY entry_id ASC, locale ASC, meaning_norm ASC;

-- name: InsertOwnOverlayMeaningRule :exec
INSERT INTO user_overlay_meaning_rules (
    user_id, entry_id, locale, meaning_norm, created_at
)
VALUES (?, ?, ?, ?, ?);

-- name: DeleteOwnOverlayMeaningRules :execrows
DELETE FROM user_overlay_meaning_rules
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
reading_rule_counts AS (
    SELECT uorr.entry_id, COUNT(*) AS reading_rule_count
    FROM user_overlay_reading_rules uorr
    JOIN target_entries te ON te.id = uorr.entry_id
    CROSS JOIN target_user tu
    WHERE uorr.user_id = tu.user_id
    GROUP BY uorr.entry_id
),
custom_reading_counts AS (
    SELECT uocr.entry_id, COUNT(*) AS custom_reading_count
    FROM user_overlay_custom_readings uocr
    JOIN target_entries te ON te.id = uocr.entry_id
    CROSS JOIN target_user tu
    WHERE uocr.user_id = tu.user_id
    GROUP BY uocr.entry_id
),
meaning_rule_counts AS (
    SELECT uomr.entry_id, COUNT(*) AS meaning_rule_count
    FROM user_overlay_meaning_rules uomr
    JOIN target_entries te ON te.id = uomr.entry_id
    CROSS JOIN target_user tu
    WHERE uomr.user_id = tu.user_id
    GROUP BY uomr.entry_id
)
SELECT
    uo.entry_id,
    te.public_id AS entry_public_id,
    uo.bookmarked,
    uo.reading_selection_mode,
    uo.meaning_selection_mode,
    CAST((uo.personal_note != '') AS INTEGER) AS has_note,
    CAST((uo.meaning_mnemonic != '' OR uo.reading_mnemonic != '') AS INTEGER) AS has_mnemonic,
    CAST(COALESCE(sc.synonym_count, 0) AS INTEGER) AS synonym_count,
    CAST(COALESCE(rrc.reading_rule_count, 0) AS INTEGER) AS reading_rule_count,
    CAST(COALESCE(crc.custom_reading_count, 0) AS INTEGER) AS custom_reading_count,
    CAST(COALESCE(mrc.meaning_rule_count, 0) AS INTEGER) AS meaning_rule_count
FROM user_overlays uo
JOIN target_entries te ON te.id = uo.entry_id
CROSS JOIN target_user tu
LEFT JOIN syn_counts sc ON sc.entry_id = uo.entry_id
LEFT JOIN reading_rule_counts rrc ON rrc.entry_id = uo.entry_id
LEFT JOIN custom_reading_counts crc ON crc.entry_id = uo.entry_id
LEFT JOIN meaning_rule_counts mrc ON mrc.entry_id = uo.entry_id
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
    uo.reading_selection_mode,
    uo.meaning_selection_mode,
    uo.created_at,
    uo.updated_at
FROM user_overlays uo
JOIN lexicon_entries le ON le.id = uo.entry_id
LEFT JOIN kanji k ON k.id = le.id AND le.kind = 'kanji'
LEFT JOIN radicals r ON r.id = le.id AND le.kind = 'radical'
LEFT JOIN vocab v ON v.id = le.id AND le.kind = 'vocab'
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
      OR (uo.meaning_mnemonic != '' AND (COALESCE((SELECT trim(group_concat(CASE WHEN jt.key = 'text' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' THEN jt.value WHEN jt.key = 'base' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN jt.value WHEN jt.key = 'rt' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN '(' || jt.value || ')' WHEN jt.key = 'title' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN jt.value || char(10) || char(10) WHEN jt.key = 'type' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' AND jt.value = 'hardBreak' THEN char(10) WHEN jt.key = 'type' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' AND jt.value IN ('paragraph', 'heading', 'codeBlock', 'tableRow', 'callout') THEN char(10) || char(10) ELSE '' END, ''), char(10)) FROM json_tree(uo.meaning_mnemonic) AS jt WHERE jt.type = 'text' AND jt.key IN ('text', 'base', 'rt', 'title', 'type')), '') LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\'))
      OR (uo.reading_mnemonic != '' AND (COALESCE((SELECT trim(group_concat(CASE WHEN jt.key = 'text' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' THEN jt.value WHEN jt.key = 'base' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN jt.value WHEN jt.key = 'rt' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN '(' || jt.value || ')' WHEN jt.key = 'title' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN jt.value || char(10) || char(10) WHEN jt.key = 'type' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' AND jt.value = 'hardBreak' THEN char(10) WHEN jt.key = 'type' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' AND jt.value IN ('paragraph', 'heading', 'codeBlock', 'tableRow', 'callout') THEN char(10) || char(10) ELSE '' END, ''), char(10)) FROM json_tree(uo.reading_mnemonic) AS jt WHERE jt.type = 'text' AND jt.key IN ('text', 'base', 'rt', 'title', 'type')), '') LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\'))
      OR (uo.personal_note != '' AND (COALESCE((SELECT trim(group_concat(CASE WHEN jt.key = 'text' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' THEN jt.value WHEN jt.key = 'base' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN jt.value WHEN jt.key = 'rt' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN '(' || jt.value || ')' WHEN jt.key = 'title' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN jt.value || char(10) || char(10) WHEN jt.key = 'type' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' AND jt.value = 'hardBreak' THEN char(10) WHEN jt.key = 'type' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' AND jt.value IN ('paragraph', 'heading', 'codeBlock', 'tableRow', 'callout') THEN char(10) || char(10) ELSE '' END, ''), char(10)) FROM json_tree(uo.personal_note) AS jt WHERE jt.type = 'text' AND jt.key IN ('text', 'base', 'rt', 'title', 'type')), '') LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\'))
      OR (k.character IS NOT NULL AND (k.character LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\'))
      OR (r.character IS NOT NULL AND (r.character LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\'))
      OR (r.slug IS NOT NULL AND (r.slug LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\'))
      OR (v.display_form IS NOT NULL AND (v.display_form LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\'))
      OR (v.primary_reading IS NOT NULL AND (v.primary_reading LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\'))
      OR EXISTS (
          SELECT 1
          FROM vocab_forms vf
          WHERE vf.vocab_id = uo.entry_id
            AND (vf.form LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
      )
      OR EXISTS (
          SELECT 1
          FROM vocab_readings vr
          WHERE vr.vocab_id = uo.entry_id
            AND (vr.reading LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
      )
      OR EXISTS (
          SELECT 1
          FROM vocab_senses vs
          JOIN vocab_sense_glosses vsg ON vsg.sense_id = vs.id
          WHERE vs.vocab_id = uo.entry_id
            AND (vsg.gloss LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
      )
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
LEFT JOIN vocab v ON v.id = le.id AND le.kind = 'vocab'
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
      OR (uo.meaning_mnemonic != '' AND (COALESCE((SELECT trim(group_concat(CASE WHEN jt.key = 'text' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' THEN jt.value WHEN jt.key = 'base' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN jt.value WHEN jt.key = 'rt' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN '(' || jt.value || ')' WHEN jt.key = 'title' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN jt.value || char(10) || char(10) WHEN jt.key = 'type' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' AND jt.value = 'hardBreak' THEN char(10) WHEN jt.key = 'type' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' AND jt.value IN ('paragraph', 'heading', 'codeBlock', 'tableRow', 'callout') THEN char(10) || char(10) ELSE '' END, ''), char(10)) FROM json_tree(uo.meaning_mnemonic) AS jt WHERE jt.type = 'text' AND jt.key IN ('text', 'base', 'rt', 'title', 'type')), '') LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\'))
      OR (uo.reading_mnemonic != '' AND (COALESCE((SELECT trim(group_concat(CASE WHEN jt.key = 'text' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' THEN jt.value WHEN jt.key = 'base' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN jt.value WHEN jt.key = 'rt' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN '(' || jt.value || ')' WHEN jt.key = 'title' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN jt.value || char(10) || char(10) WHEN jt.key = 'type' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' AND jt.value = 'hardBreak' THEN char(10) WHEN jt.key = 'type' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' AND jt.value IN ('paragraph', 'heading', 'codeBlock', 'tableRow', 'callout') THEN char(10) || char(10) ELSE '' END, ''), char(10)) FROM json_tree(uo.reading_mnemonic) AS jt WHERE jt.type = 'text' AND jt.key IN ('text', 'base', 'rt', 'title', 'type')), '') LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\'))
      OR (uo.personal_note != '' AND (COALESCE((SELECT trim(group_concat(CASE WHEN jt.key = 'text' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' THEN jt.value WHEN jt.key = 'base' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN jt.value WHEN jt.key = 'rt' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN '(' || jt.value || ')' WHEN jt.key = 'title' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN jt.value || char(10) || char(10) WHEN jt.key = 'type' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' AND jt.value = 'hardBreak' THEN char(10) WHEN jt.key = 'type' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' AND jt.value IN ('paragraph', 'heading', 'codeBlock', 'tableRow', 'callout') THEN char(10) || char(10) ELSE '' END, ''), char(10)) FROM json_tree(uo.personal_note) AS jt WHERE jt.type = 'text' AND jt.key IN ('text', 'base', 'rt', 'title', 'type')), '') LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\'))
      OR (k.character IS NOT NULL AND (k.character LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\'))
      OR (r.character IS NOT NULL AND (r.character LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\'))
      OR (r.slug IS NOT NULL AND (r.slug LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\'))
      OR (v.display_form IS NOT NULL AND (v.display_form LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\'))
      OR (v.primary_reading IS NOT NULL AND (v.primary_reading LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\'))
      OR EXISTS (
          SELECT 1
          FROM vocab_forms vf
          WHERE vf.vocab_id = uo.entry_id
            AND (vf.form LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
      )
      OR EXISTS (
          SELECT 1
          FROM vocab_readings vr
          WHERE vr.vocab_id = uo.entry_id
            AND (vr.reading LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
      )
      OR EXISTS (
          SELECT 1
          FROM vocab_senses vs
          JOIN vocab_sense_glosses vsg ON vsg.sense_id = vs.id
          WHERE vs.vocab_id = uo.entry_id
            AND (vsg.gloss LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
      )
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

