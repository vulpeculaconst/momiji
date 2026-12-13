-- name: CreateRadical :one
INSERT INTO radicals (
    id, slug, character, kangxi_number, canonical_radical_id, stroke_count, japanese_name
)
VALUES (?, ?, ?, ?, ?, ?, ?)
RETURNING id, kind, slug, character, kangxi_number, canonical_radical_id, stroke_count, japanese_name;

-- name: UpdateRadical :execrows
UPDATE radicals
SET
    slug = ?,
    character = ?,
    kangxi_number = ?,
    canonical_radical_id = ?,
    stroke_count = ?,
    japanese_name = ?
WHERE id = ?;

-- name: GetRadicalByPublicID :one
SELECT
    le.id,
    le.public_id,
    le.kind,
    le.created_at,
    le.updated_at,
    r.slug,
    r.character,
    r.kangxi_number,
    r.canonical_radical_id,
    cle.public_id AS canonical_radical_public_id,
    r.stroke_count,
    r.japanese_name
FROM radicals r
JOIN lexicon_entries le ON le.id = r.id AND le.kind = r.kind
LEFT JOIN lexicon_entries cle ON cle.id = r.canonical_radical_id
WHERE le.public_id = ?;

-- name: GetRadicalByID :one
SELECT
    le.id,
    le.public_id,
    le.kind,
    le.created_at,
    le.updated_at,
    r.slug,
    r.character,
    r.kangxi_number,
    r.canonical_radical_id,
    cle.public_id AS canonical_radical_public_id,
    r.stroke_count,
    r.japanese_name
FROM radicals r
JOIN lexicon_entries le ON le.id = r.id AND le.kind = r.kind
LEFT JOIN lexicon_entries cle ON cle.id = r.canonical_radical_id
WHERE r.id = ?;

-- name: ListRadicals :many
SELECT
    le.id,
    le.public_id,
    le.kind,
    le.created_at,
    le.updated_at,
    r.slug,
    r.character,
    r.kangxi_number,
    r.canonical_radical_id,
    cle.public_id AS canonical_radical_public_id,
    r.stroke_count,
    r.japanese_name
FROM radicals r
JOIN lexicon_entries le ON le.id = r.id AND le.kind = r.kind
LEFT JOIN lexicon_entries cle ON cle.id = r.canonical_radical_id
WHERE
    le.kind = 'radical'
    AND (
        CAST(sqlc.narg('q') AS TEXT) IS NULL
        OR CAST(sqlc.narg('q') AS TEXT) = ''
        OR (r.slug LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
        OR (r.character LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
        OR (r.japanese_name LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
        OR EXISTS (
            SELECT 1
            FROM radical_translations rt
            WHERE rt.radical_id = r.id
              AND (rt.name LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
        )
    )
    AND (
        CAST(sqlc.narg('kangxi_number') AS INTEGER) IS NULL
        OR r.kangxi_number = CAST(sqlc.narg('kangxi_number') AS INTEGER)
    )
    AND (
        CAST(sqlc.narg('kangxi_only') AS INTEGER) IS NULL
        OR CAST(sqlc.narg('kangxi_only') AS INTEGER) = 0
        OR r.kangxi_number IS NOT NULL
    )
    AND (
        CAST(sqlc.narg('stroke_count') AS INTEGER) IS NULL
        OR r.stroke_count = CAST(sqlc.narg('stroke_count') AS INTEGER)
    )
    AND (
        CAST(sqlc.narg('position') AS TEXT) IS NULL
        OR EXISTS (
            SELECT 1
            FROM radical_positions rp
            WHERE rp.radical_id = r.id
              AND rp.position = CAST(sqlc.narg('position') AS TEXT)
        )
    )
    AND (
        CAST(sqlc.narg('canonical_radical_id') AS INTEGER) IS NULL
        OR r.canonical_radical_id = CAST(sqlc.narg('canonical_radical_id') AS INTEGER)
    )
    AND (
        (CAST(sqlc.narg('tag_key') AS TEXT) IS NULL AND CAST(sqlc.narg('tag_value') AS TEXT) IS NULL)
        OR EXISTS (
            SELECT 1
            FROM lexicon_entry_tags let
            WHERE let.entry_id = r.id
              AND (CAST(sqlc.narg('tag_key') AS TEXT) IS NULL OR let.key = CAST(sqlc.narg('tag_key') AS TEXT))
              AND (CAST(sqlc.narg('tag_value') AS TEXT) IS NULL OR let.value = CAST(sqlc.narg('tag_value') AS TEXT))
        )
    )
    AND le.public_id > COALESCE(CAST(sqlc.narg('cursor_public_id') AS TEXT), '')
ORDER BY le.public_id ASC
LIMIT CAST(sqlc.arg('limit') AS INTEGER);

-- name: CountRadicals :one
SELECT COUNT(*) AS total
FROM radicals r
JOIN lexicon_entries le ON le.id = r.id AND le.kind = r.kind
WHERE
    le.kind = 'radical'
    AND (
        CAST(sqlc.narg('q') AS TEXT) IS NULL
        OR CAST(sqlc.narg('q') AS TEXT) = ''
        OR (r.slug LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
        OR (r.character LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
        OR (r.japanese_name LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
        OR EXISTS (
            SELECT 1
            FROM radical_translations rt
            WHERE rt.radical_id = r.id
              AND (rt.name LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
        )
    )
    AND (
        CAST(sqlc.narg('kangxi_number') AS INTEGER) IS NULL
        OR r.kangxi_number = CAST(sqlc.narg('kangxi_number') AS INTEGER)
    )
    AND (
        CAST(sqlc.narg('kangxi_only') AS INTEGER) IS NULL
        OR CAST(sqlc.narg('kangxi_only') AS INTEGER) = 0
        OR r.kangxi_number IS NOT NULL
    )
    AND (
        CAST(sqlc.narg('stroke_count') AS INTEGER) IS NULL
        OR r.stroke_count = CAST(sqlc.narg('stroke_count') AS INTEGER)
    )
    AND (
        CAST(sqlc.narg('position') AS TEXT) IS NULL
        OR EXISTS (
            SELECT 1
            FROM radical_positions rp
            WHERE rp.radical_id = r.id
              AND rp.position = CAST(sqlc.narg('position') AS TEXT)
        )
    )
    AND (
        CAST(sqlc.narg('canonical_radical_id') AS INTEGER) IS NULL
        OR r.canonical_radical_id = CAST(sqlc.narg('canonical_radical_id') AS INTEGER)
    )
    AND (
        (CAST(sqlc.narg('tag_key') AS TEXT) IS NULL AND CAST(sqlc.narg('tag_value') AS TEXT) IS NULL)
        OR EXISTS (
            SELECT 1
            FROM lexicon_entry_tags let
            WHERE let.entry_id = r.id
              AND (CAST(sqlc.narg('tag_key') AS TEXT) IS NULL OR let.key = CAST(sqlc.narg('tag_key') AS TEXT))
              AND (CAST(sqlc.narg('tag_value') AS TEXT) IS NULL OR let.value = CAST(sqlc.narg('tag_value') AS TEXT))
        )
    );

-- name: ListRadicalPositions :many
SELECT radical_id, position
FROM radical_positions
WHERE radical_id = ?
ORDER BY position ASC;

-- name: ListRadicalPositionsByIDs :many
SELECT radical_id, position
FROM radical_positions
WHERE radical_id IN (sqlc.slice('radical_ids'))
ORDER BY radical_id ASC, position ASC;

-- name: InsertRadicalPosition :exec
INSERT INTO radical_positions (radical_id, position)
VALUES (?, ?);

-- name: DeleteRadicalPositions :execrows
DELETE FROM radical_positions
WHERE radical_id = ?;

-- name: ListRadicalVariants :many
SELECT
    le.id,
    le.public_id,
    le.kind,
    le.created_at,
    le.updated_at,
    r.slug,
    r.character,
    r.kangxi_number,
    r.canonical_radical_id,
    r.stroke_count,
    r.japanese_name
FROM radicals r
JOIN lexicon_entries le ON le.id = r.id AND le.kind = r.kind
WHERE r.canonical_radical_id = CAST(sqlc.arg('canonical_radical_id') AS INTEGER)
ORDER BY r.stroke_count ASC, le.public_id ASC;

-- name: ListRadicalTranslations :many
SELECT radical_id, locale, name, mnemonic
FROM radical_translations
WHERE radical_id = ?
ORDER BY locale ASC;

-- name: ListRadicalTranslationsByIDs :many
SELECT radical_id, locale, name, mnemonic
FROM radical_translations
WHERE radical_id IN (sqlc.slice('radical_ids'))
ORDER BY radical_id ASC, locale ASC;

-- name: UpsertRadicalTranslation :one
INSERT INTO radical_translations (radical_id, locale, name, mnemonic)
VALUES (?, ?, ?, ?)
ON CONFLICT (radical_id, locale) DO UPDATE SET
    name = excluded.name,
    mnemonic = excluded.mnemonic
RETURNING radical_id, locale, name, mnemonic;

-- name: DeleteRadicalTranslations :execrows
DELETE FROM radical_translations
WHERE radical_id = ?;

-- name: GetRadicalOriginKanji :one
SELECT
    k.id,
    le.public_id,
    k.character,
    k.stroke_count
FROM radical_origin_kanji rok
JOIN kanji k ON k.id = rok.kanji_id
JOIN lexicon_entries le ON le.id = k.id AND le.kind = k.kind
WHERE rok.radical_id = ?;

-- name: UpsertRadicalOriginKanji :one
INSERT INTO radical_origin_kanji (radical_id, kanji_id)
VALUES (?, ?)
ON CONFLICT (radical_id) DO UPDATE SET
    kanji_id = excluded.kanji_id
RETURNING radical_id, kanji_id;

-- name: DeleteRadicalOriginKanji :execrows
DELETE FROM radical_origin_kanji
WHERE radical_id = ?;

-- name: CountRadicalUsedInKanji :one
SELECT COUNT(*) AS count
FROM kanji k
WHERE k.kangxi_radical_id = CAST(sqlc.arg('radical_id') AS INTEGER)
   OR EXISTS (
       SELECT 1
       FROM kanji_components kc
       WHERE kc.kanji_id = k.id
         AND kc.component_id = CAST(sqlc.arg('radical_id') AS INTEGER)
   );
