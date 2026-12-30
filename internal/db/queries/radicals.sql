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

-- name: ListRadicalOriginKanjiByRadicalIDs :many
SELECT
    rok.radical_id,
    rok.kanji_id,
    kle.public_id AS kanji_public_id,
    k.character,
    CAST(COALESCE(
        (
            SELECT km.meaning
            FROM kanji_meanings km
            WHERE km.kanji_id = k.id AND km.locale = CAST(sqlc.arg('active_locale') AS TEXT)
            ORDER BY km.is_primary DESC, km.sort_order ASC, km.id ASC
            LIMIT 1
        ),
        (
            SELECT km.meaning
            FROM kanji_meanings km
            WHERE km.kanji_id = k.id AND km.locale = 'en'
            ORDER BY km.is_primary DESC, km.sort_order ASC, km.id ASC
            LIMIT 1
        ),
        ''
    ) AS TEXT) AS primary_meaning
FROM radical_origin_kanji rok
JOIN kanji k ON k.id = rok.kanji_id
JOIN lexicon_entries kle ON kle.id = k.id AND kle.kind = k.kind
WHERE rok.radical_id IN (sqlc.slice('radical_ids'))
ORDER BY rok.radical_id ASC;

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

-- ListRadicalsSorted supports sort_by IN ('kangxi', 'strokes', 'id') and sort_dir IN ('asc', 'desc') with keyset cursor pagination.
-- When sort_dir is NULL/empty, all sorts default to 'asc'. Nullable kangxi_number always sorts NULLS LAST regardless of sort_dir.
-- name: ListRadicalsSorted :many
WITH sort_opt AS (
    SELECT
        CAST(sqlc.arg('sort_by') AS TEXT) AS sort_by,
        COALESCE(NULLIF(CAST(sqlc.narg('sort_dir') AS TEXT), ''), 'asc') AS sort_dir
)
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
CROSS JOIN sort_opt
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
    AND (
        CAST(sqlc.narg('cursor_public_id') AS TEXT) IS NULL
        OR (
            sort_opt.sort_by = 'id'
            AND (
                (sort_opt.sort_dir = 'asc' AND le.public_id > CAST(sqlc.narg('cursor_public_id') AS TEXT))
                OR (sort_opt.sort_dir = 'desc' AND le.public_id < CAST(sqlc.narg('cursor_public_id') AS TEXT))
            )
        )
        OR (
            sort_opt.sort_by = 'strokes'
            AND (
                (sort_opt.sort_dir = 'asc' AND r.stroke_count > CAST(sqlc.narg('cursor_int') AS INTEGER))
                OR (sort_opt.sort_dir = 'desc' AND r.stroke_count < CAST(sqlc.narg('cursor_int') AS INTEGER))
                OR (
                    r.stroke_count = CAST(sqlc.narg('cursor_int') AS INTEGER)
                    AND le.public_id > CAST(sqlc.narg('cursor_public_id') AS TEXT)
                )
            )
        )
        OR (
            sort_opt.sort_by = 'kangxi'
            AND (
                (
                    CAST(sqlc.narg('cursor_int') AS INTEGER) IS NOT NULL
                    AND (
                        r.kangxi_number IS NULL
                        OR (sort_opt.sort_dir = 'asc' AND r.kangxi_number > CAST(sqlc.narg('cursor_int') AS INTEGER))
                        OR (sort_opt.sort_dir = 'desc' AND r.kangxi_number < CAST(sqlc.narg('cursor_int') AS INTEGER))
                        OR (
                            r.kangxi_number = CAST(sqlc.narg('cursor_int') AS INTEGER)
                            AND (
                                r.stroke_count > CAST(sqlc.narg('cursor_int2') AS INTEGER)
                                OR (
                                    r.stroke_count = CAST(sqlc.narg('cursor_int2') AS INTEGER)
                                    AND le.public_id > CAST(sqlc.narg('cursor_public_id') AS TEXT)
                                )
                            )
                        )
                    )
                )
                OR (
                    CAST(sqlc.narg('cursor_int') AS INTEGER) IS NULL
                    AND r.kangxi_number IS NULL
                    AND (
                        r.stroke_count > CAST(sqlc.narg('cursor_int2') AS INTEGER)
                        OR (
                            r.stroke_count = CAST(sqlc.narg('cursor_int2') AS INTEGER)
                            AND le.public_id > CAST(sqlc.narg('cursor_public_id') AS TEXT)
                        )
                    )
                )
            )
        )
    )
ORDER BY
    CASE WHEN sort_opt.sort_by = 'kangxi' THEN (r.kangxi_number IS NULL) END ASC,
    CASE WHEN sort_opt.sort_by = 'kangxi' AND sort_opt.sort_dir = 'asc' THEN r.kangxi_number END ASC,
    CASE WHEN sort_opt.sort_by = 'kangxi' AND sort_opt.sort_dir = 'desc' THEN r.kangxi_number END DESC,
    CASE WHEN sort_opt.sort_by = 'kangxi' OR (sort_opt.sort_by = 'strokes' AND sort_opt.sort_dir = 'asc') THEN r.stroke_count END ASC,
    CASE WHEN sort_opt.sort_by = 'strokes' AND sort_opt.sort_dir = 'desc' THEN r.stroke_count END DESC,
    CASE WHEN sort_opt.sort_by = 'id' AND sort_opt.sort_dir = 'desc' THEN le.public_id END DESC,
    le.public_id ASC
LIMIT CAST(sqlc.arg('limit') AS INTEGER);

-- SearchRadicals performs FTS5-backed radical search with match_tier ranking and keyset pagination.
-- Supports sort_by IN ('relevance', 'kangxi', 'strokes', 'id') and sort_dir IN ('asc', 'desc').
-- Relevance always ranks best-first (ignoring sort_dir); nullable kangxi_number always sorts NULLS LAST.
-- name: SearchRadicals :many
WITH sort_opt AS (
    SELECT
        CAST(sqlc.arg('sort_by') AS TEXT) AS sort_by,
        COALESCE(NULLIF(CAST(sqlc.narg('sort_dir') AS TEXT), ''), 'asc') AS sort_dir
),
matched AS (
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
        r.japanese_name,
        CAST(CASE
            WHEN CAST(sqlc.arg('exact_text') AS TEXT) != ''
                 AND r.character = CAST(sqlc.arg('exact_text') AS TEXT)
                THEN 0
            WHEN (
                    CAST(sqlc.arg('exact_lower') AS TEXT) != ''
                    AND (
                        LOWER(r.slug) = CAST(sqlc.arg('exact_lower') AS TEXT)
                        OR EXISTS (
                            SELECT 1
                            FROM radical_translations rt
                            WHERE rt.radical_id = r.id
                              AND LOWER(rt.name) = CAST(sqlc.arg('exact_lower') AS TEXT)
                        )
                    )
                )
                OR (
                    CAST(sqlc.arg('exact_kun_kana') AS TEXT) != ''
                    AND r.japanese_name = CAST(sqlc.arg('exact_kun_kana') AS TEXT)
                )
                THEN 1
            WHEN (
                    CAST(sqlc.arg('prefix_lower') AS TEXT) != ''
                    AND (
                        (LOWER(r.slug) LIKE (replace(replace(replace(CAST(sqlc.arg('prefix_lower') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
                        OR EXISTS (
                            SELECT 1
                            FROM radical_translations rt
                            WHERE rt.radical_id = r.id
                              AND (LOWER(rt.name) LIKE (replace(replace(replace(CAST(sqlc.arg('prefix_lower') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
                        )
                    )
                )
                OR (
                    CAST(sqlc.arg('prefix_kun_kana') AS TEXT) != ''
                    AND (r.japanese_name LIKE (replace(replace(replace(CAST(sqlc.arg('prefix_kun_kana') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
                )
                THEN 2
            ELSE 3
        END AS INTEGER) AS match_tier
    FROM radicals r
    JOIN lexicon_entries le ON le.id = r.id AND le.kind = r.kind
    JOIN radicals_fts ON radicals_fts.rowid = r.id
    LEFT JOIN lexicon_entries cle ON cle.id = r.canonical_radical_id
    WHERE
        le.kind = 'radical'
        AND radicals_fts MATCH CAST(sqlc.arg('fts_query') AS TEXT)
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
)
SELECT
    m.id,
    m.public_id,
    m.kind,
    m.created_at,
    m.updated_at,
    m.slug,
    m.character,
    m.kangxi_number,
    m.canonical_radical_id,
    m.canonical_radical_public_id,
    m.stroke_count,
    m.japanese_name,
    m.match_tier
FROM matched m
CROSS JOIN sort_opt
WHERE
    CAST(sqlc.narg('cursor_public_id') AS TEXT) IS NULL
    OR (
        sort_opt.sort_by = 'relevance'
        AND (
            m.match_tier > CAST(sqlc.narg('cursor_tier') AS INTEGER)
            OR (
                m.match_tier = CAST(sqlc.narg('cursor_tier') AS INTEGER)
                AND (
                    (
                        CAST(sqlc.narg('cursor_int') AS INTEGER) IS NOT NULL
                        AND (
                            m.kangxi_number IS NULL
                            OR m.kangxi_number > CAST(sqlc.narg('cursor_int') AS INTEGER)
                            OR (
                                m.kangxi_number = CAST(sqlc.narg('cursor_int') AS INTEGER)
                                AND (
                                    m.stroke_count > CAST(sqlc.narg('cursor_int2') AS INTEGER)
                                    OR (
                                        m.stroke_count = CAST(sqlc.narg('cursor_int2') AS INTEGER)
                                        AND m.public_id > CAST(sqlc.narg('cursor_public_id') AS TEXT)
                                    )
                                )
                            )
                        )
                    )
                    OR (
                        CAST(sqlc.narg('cursor_int') AS INTEGER) IS NULL
                        AND m.kangxi_number IS NULL
                        AND (
                            m.stroke_count > CAST(sqlc.narg('cursor_int2') AS INTEGER)
                            OR (
                                m.stroke_count = CAST(sqlc.narg('cursor_int2') AS INTEGER)
                                AND m.public_id > CAST(sqlc.narg('cursor_public_id') AS TEXT)
                            )
                        )
                    )
                )
            )
        )
    )
    OR (
        sort_opt.sort_by = 'id'
        AND (
            (sort_opt.sort_dir = 'asc' AND m.public_id > CAST(sqlc.narg('cursor_public_id') AS TEXT))
            OR (sort_opt.sort_dir = 'desc' AND m.public_id < CAST(sqlc.narg('cursor_public_id') AS TEXT))
        )
    )
    OR (
        sort_opt.sort_by = 'strokes'
        AND (
            (sort_opt.sort_dir = 'asc' AND m.stroke_count > CAST(sqlc.narg('cursor_int') AS INTEGER))
            OR (sort_opt.sort_dir = 'desc' AND m.stroke_count < CAST(sqlc.narg('cursor_int') AS INTEGER))
            OR (
                m.stroke_count = CAST(sqlc.narg('cursor_int') AS INTEGER)
                AND m.public_id > CAST(sqlc.narg('cursor_public_id') AS TEXT)
            )
        )
    )
    OR (
        sort_opt.sort_by = 'kangxi'
        AND (
            (
                CAST(sqlc.narg('cursor_int') AS INTEGER) IS NOT NULL
                AND (
                    m.kangxi_number IS NULL
                    OR (sort_opt.sort_dir = 'asc' AND m.kangxi_number > CAST(sqlc.narg('cursor_int') AS INTEGER))
                    OR (sort_opt.sort_dir = 'desc' AND m.kangxi_number < CAST(sqlc.narg('cursor_int') AS INTEGER))
                    OR (
                        m.kangxi_number = CAST(sqlc.narg('cursor_int') AS INTEGER)
                        AND (
                            m.stroke_count > CAST(sqlc.narg('cursor_int2') AS INTEGER)
                            OR (
                                m.stroke_count = CAST(sqlc.narg('cursor_int2') AS INTEGER)
                                AND m.public_id > CAST(sqlc.narg('cursor_public_id') AS TEXT)
                            )
                        )
                    )
                )
            )
            OR (
                CAST(sqlc.narg('cursor_int') AS INTEGER) IS NULL
                AND m.kangxi_number IS NULL
                AND (
                    m.stroke_count > CAST(sqlc.narg('cursor_int2') AS INTEGER)
                    OR (
                        m.stroke_count = CAST(sqlc.narg('cursor_int2') AS INTEGER)
                        AND m.public_id > CAST(sqlc.narg('cursor_public_id') AS TEXT)
                    )
                )
            )
        )
    )
ORDER BY
    CASE WHEN sort_opt.sort_by = 'relevance' THEN m.match_tier END ASC,
    CASE WHEN sort_opt.sort_by IN ('relevance', 'kangxi') THEN (m.kangxi_number IS NULL) END ASC,
    CASE WHEN sort_opt.sort_by = 'relevance' OR (sort_opt.sort_by = 'kangxi' AND sort_opt.sort_dir = 'asc') THEN m.kangxi_number END ASC,
    CASE WHEN sort_opt.sort_by = 'kangxi' AND sort_opt.sort_dir = 'desc' THEN m.kangxi_number END DESC,
    CASE WHEN sort_opt.sort_by IN ('relevance', 'kangxi') OR (sort_opt.sort_by = 'strokes' AND sort_opt.sort_dir = 'asc') THEN m.stroke_count END ASC,
    CASE WHEN sort_opt.sort_by = 'strokes' AND sort_opt.sort_dir = 'desc' THEN m.stroke_count END DESC,
    CASE WHEN sort_opt.sort_by = 'id' AND sort_opt.sort_dir = 'desc' THEN m.public_id END DESC,
    m.public_id ASC
LIMIT CAST(sqlc.arg('limit') AS INTEGER);

-- name: CountSearchRadicals :one
SELECT COUNT(*) AS total
FROM radicals r
JOIN lexicon_entries le ON le.id = r.id AND le.kind = r.kind
JOIN radicals_fts ON radicals_fts.rowid = r.id
WHERE
    le.kind = 'radical'
    AND radicals_fts MATCH CAST(sqlc.arg('fts_query') AS TEXT)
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

-- name: ListRadicalsBySlugs :many
SELECT id, slug, character
FROM radicals
WHERE slug IN (sqlc.slice('slugs'))
ORDER BY id ASC;

-- name: ListRadicalsByCharacters :many
SELECT id, slug, character
FROM radicals
WHERE character IN (sqlc.slice('characters'))
ORDER BY id ASC;
