-- name: CreateKanji :one
INSERT INTO kanji (
    id, character, stroke_count, kangxi_radical_id, jlpt_level, joyo_grade, frequency_rank, composition_type
)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)
RETURNING id, kind, character, stroke_count, kangxi_radical_id, jlpt_level, joyo_grade, frequency_rank, composition_type;

-- name: UpdateKanji :execrows
UPDATE kanji
SET
    character = ?,
    stroke_count = ?,
    kangxi_radical_id = ?,
    jlpt_level = ?,
    joyo_grade = ?,
    frequency_rank = ?,
    composition_type = ?
WHERE id = ?;

-- name: ListKanjiByCharacters :many
SELECT id, character
FROM kanji
WHERE character IN (sqlc.slice('characters'));

-- name: GetKanjiByPublicID :one
SELECT
    le.id,
    le.public_id,
    le.kind,
    le.created_at,
    le.updated_at,
    k.character,
    k.stroke_count,
    k.kangxi_radical_id,
    krle.public_id AS kangxi_radical_public_id,
    k.jlpt_level,
    k.joyo_grade,
    k.frequency_rank,
    k.composition_type
FROM kanji k
JOIN lexicon_entries le ON le.id = k.id AND le.kind = k.kind
LEFT JOIN lexicon_entries krle ON krle.id = k.kangxi_radical_id
WHERE le.public_id = ?;

-- name: GetKanjiByID :one
SELECT
    le.id,
    le.public_id,
    le.kind,
    le.created_at,
    le.updated_at,
    k.character,
    k.stroke_count,
    k.kangxi_radical_id,
    krle.public_id AS kangxi_radical_public_id,
    k.jlpt_level,
    k.joyo_grade,
    k.frequency_rank,
    k.composition_type
FROM kanji k
JOIN lexicon_entries le ON le.id = k.id AND le.kind = k.kind
LEFT JOIN lexicon_entries krle ON krle.id = k.kangxi_radical_id
WHERE k.id = ?;

-- ListKanji supports sort_by IN ('id', 'strokes', 'jlpt', 'frequency') and sort_dir IN ('asc', 'desc').
-- When sort_dir is NULL/empty, jlpt defaults to 'desc' (N5=5 .. N1=1); id, strokes, and frequency default to 'asc'.
-- Nullable sort keys (jlpt_level, frequency_rank) always sort NULLS LAST regardless of sort_dir.
-- Non-id sorts tie-break on le.public_id ASC so cursors never expose internal integer IDs.
-- name: ListKanji :many
WITH sort_opt AS (
    SELECT
        CAST(sqlc.arg('sort_by') AS TEXT) AS sort_by,
        COALESCE(
            NULLIF(CAST(sqlc.narg('sort_dir') AS TEXT), ''),
            CASE WHEN CAST(sqlc.arg('sort_by') AS TEXT) = 'jlpt' THEN 'desc' ELSE 'asc' END
        ) AS sort_dir
)
SELECT
    le.id,
    le.public_id,
    le.kind,
    le.created_at,
    le.updated_at,
    k.character,
    k.stroke_count,
    k.kangxi_radical_id,
    krle.public_id AS kangxi_radical_public_id,
    k.jlpt_level,
    k.joyo_grade,
    k.frequency_rank,
    k.composition_type
FROM kanji k
JOIN lexicon_entries le ON le.id = k.id AND le.kind = k.kind
LEFT JOIN lexicon_entries krle ON krle.id = k.kangxi_radical_id
CROSS JOIN sort_opt
WHERE
    le.kind = 'kanji'
    AND (
        CAST(sqlc.narg('q') AS TEXT) IS NULL
        OR CAST(sqlc.narg('q') AS TEXT) = ''
        OR (k.character LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
        OR EXISTS (
            SELECT 1
            FROM kanji_meanings km
            WHERE km.kanji_id = k.id
              AND (km.meaning LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
        )
        OR EXISTS (
            SELECT 1
            FROM kanji_readings kr
            WHERE kr.kanji_id = k.id
              AND (
                  (kr.reading LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
                  OR ((kr.reading || kr.okurigana) LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
              )
        )
    )
    AND (
        CAST(sqlc.narg('character') AS TEXT) IS NULL
        OR k.character = CAST(sqlc.narg('character') AS TEXT)
    )
    AND (
        CAST(sqlc.narg('radical_id') AS INTEGER) IS NULL
        OR k.kangxi_radical_id = CAST(sqlc.narg('radical_id') AS INTEGER)
        OR EXISTS (
            SELECT 1
            FROM radicals rv
            WHERE rv.id = k.kangxi_radical_id
              AND rv.canonical_radical_id = CAST(sqlc.narg('radical_id') AS INTEGER)
        )
        OR EXISTS (
            SELECT 1
            FROM kanji_components kc
            LEFT JOIN radicals rv ON rv.id = kc.component_id
            WHERE kc.kanji_id = k.id
              AND (
                  kc.component_id = CAST(sqlc.narg('radical_id') AS INTEGER)
                  OR rv.canonical_radical_id = CAST(sqlc.narg('radical_id') AS INTEGER)
              )
        )
    )
    AND (
        CAST(sqlc.narg('component_id') AS INTEGER) IS NULL
        OR EXISTS (
            SELECT 1
            FROM kanji_components kc
            WHERE kc.kanji_id = k.id
              AND kc.component_id = CAST(sqlc.narg('component_id') AS INTEGER)
        )
    )
    AND (
        CAST(sqlc.narg('phonetic_id') AS INTEGER) IS NULL
        OR EXISTS (
            SELECT 1
            FROM kanji_components kc
            WHERE kc.kanji_id = k.id
              AND kc.component_id = CAST(sqlc.narg('phonetic_id') AS INTEGER)
              AND kc.role = 'phonetic'
        )
    )
    AND (
        CAST(sqlc.narg('jlpt_mask') AS INTEGER) IS NULL
        OR (
            k.jlpt_level IS NOT NULL
            AND (CAST(sqlc.narg('jlpt_mask') AS INTEGER) & (1 << (k.jlpt_level - 1))) != 0
        )
    )
    AND (
        CAST(sqlc.narg('joyo_grade') AS INTEGER) IS NULL
        OR k.joyo_grade = CAST(sqlc.narg('joyo_grade') AS INTEGER)
    )
    AND (
        CAST(sqlc.narg('min_strokes') AS INTEGER) IS NULL
        OR k.stroke_count >= CAST(sqlc.narg('min_strokes') AS INTEGER)
    )
    AND (
        CAST(sqlc.narg('max_strokes') AS INTEGER) IS NULL
        OR k.stroke_count <= CAST(sqlc.narg('max_strokes') AS INTEGER)
    )
    AND (
        CAST(sqlc.narg('composition_type') AS TEXT) IS NULL
        OR k.composition_type = CAST(sqlc.narg('composition_type') AS TEXT)
    )
    AND (
        (CAST(sqlc.narg('tag_key') AS TEXT) IS NULL AND CAST(sqlc.narg('tag_value') AS TEXT) IS NULL)
        OR EXISTS (
            SELECT 1
            FROM lexicon_entry_tags let
            WHERE let.entry_id = k.id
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
                (sort_opt.sort_dir = 'asc' AND k.stroke_count > CAST(sqlc.narg('cursor_int') AS INTEGER))
                OR (sort_opt.sort_dir = 'desc' AND k.stroke_count < CAST(sqlc.narg('cursor_int') AS INTEGER))
                OR (
                    k.stroke_count = CAST(sqlc.narg('cursor_int') AS INTEGER)
                    AND le.public_id > CAST(sqlc.narg('cursor_public_id') AS TEXT)
                )
            )
        )
        OR (
            sort_opt.sort_by = 'jlpt'
            AND (
                (
                    CAST(sqlc.narg('cursor_int') AS INTEGER) IS NOT NULL
                    AND (
                        k.jlpt_level IS NULL
                        OR (sort_opt.sort_dir = 'asc' AND k.jlpt_level > CAST(sqlc.narg('cursor_int') AS INTEGER))
                        OR (sort_opt.sort_dir = 'desc' AND k.jlpt_level < CAST(sqlc.narg('cursor_int') AS INTEGER))
                        OR (
                            k.jlpt_level = CAST(sqlc.narg('cursor_int') AS INTEGER)
                            AND le.public_id > CAST(sqlc.narg('cursor_public_id') AS TEXT)
                        )
                    )
                )
                OR (
                    CAST(sqlc.narg('cursor_int') AS INTEGER) IS NULL
                    AND k.jlpt_level IS NULL
                    AND le.public_id > CAST(sqlc.narg('cursor_public_id') AS TEXT)
                )
            )
        )
        OR (
            sort_opt.sort_by = 'frequency'
            AND (
                (
                    CAST(sqlc.narg('cursor_int') AS INTEGER) IS NOT NULL
                    AND (
                        k.frequency_rank IS NULL
                        OR (sort_opt.sort_dir = 'asc' AND k.frequency_rank > CAST(sqlc.narg('cursor_int') AS INTEGER))
                        OR (sort_opt.sort_dir = 'desc' AND k.frequency_rank < CAST(sqlc.narg('cursor_int') AS INTEGER))
                        OR (
                            k.frequency_rank = CAST(sqlc.narg('cursor_int') AS INTEGER)
                            AND le.public_id > CAST(sqlc.narg('cursor_public_id') AS TEXT)
                        )
                    )
                )
                OR (
                    CAST(sqlc.narg('cursor_int') AS INTEGER) IS NULL
                    AND k.frequency_rank IS NULL
                    AND le.public_id > CAST(sqlc.narg('cursor_public_id') AS TEXT)
                )
            )
        )
    )
ORDER BY
    CASE WHEN sort_opt.sort_by = 'strokes' AND sort_opt.sort_dir = 'asc' THEN k.stroke_count END ASC,
    CASE WHEN sort_opt.sort_by = 'strokes' AND sort_opt.sort_dir = 'desc' THEN k.stroke_count END DESC,
    CASE WHEN sort_opt.sort_by = 'jlpt' THEN (k.jlpt_level IS NULL) END ASC,
    CASE WHEN sort_opt.sort_by = 'jlpt' AND sort_opt.sort_dir = 'asc' THEN k.jlpt_level END ASC,
    CASE WHEN sort_opt.sort_by = 'jlpt' AND sort_opt.sort_dir = 'desc' THEN k.jlpt_level END DESC,
    CASE WHEN sort_opt.sort_by = 'frequency' THEN (k.frequency_rank IS NULL) END ASC,
    CASE WHEN sort_opt.sort_by = 'frequency' AND sort_opt.sort_dir = 'asc' THEN k.frequency_rank END ASC,
    CASE WHEN sort_opt.sort_by = 'frequency' AND sort_opt.sort_dir = 'desc' THEN k.frequency_rank END DESC,
    CASE WHEN sort_opt.sort_by = 'id' AND sort_opt.sort_dir = 'desc' THEN le.public_id END DESC,
    le.public_id ASC
LIMIT CAST(sqlc.arg('limit') AS INTEGER);

-- name: CountKanji :one
SELECT COUNT(*) AS total
FROM kanji k
JOIN lexicon_entries le ON le.id = k.id AND le.kind = k.kind
WHERE
    le.kind = 'kanji'
    AND (
        CAST(sqlc.narg('q') AS TEXT) IS NULL
        OR CAST(sqlc.narg('q') AS TEXT) = ''
        OR (k.character LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
        OR EXISTS (
            SELECT 1
            FROM kanji_meanings km
            WHERE km.kanji_id = k.id
              AND (km.meaning LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
        )
        OR EXISTS (
            SELECT 1
            FROM kanji_readings kr
            WHERE kr.kanji_id = k.id
              AND (
                  (kr.reading LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
                  OR ((kr.reading || kr.okurigana) LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
              )
        )
    )
    AND (
        CAST(sqlc.narg('character') AS TEXT) IS NULL
        OR k.character = CAST(sqlc.narg('character') AS TEXT)
    )
    AND (
        CAST(sqlc.narg('radical_id') AS INTEGER) IS NULL
        OR k.kangxi_radical_id = CAST(sqlc.narg('radical_id') AS INTEGER)
        OR EXISTS (
            SELECT 1
            FROM radicals rv
            WHERE rv.id = k.kangxi_radical_id
              AND rv.canonical_radical_id = CAST(sqlc.narg('radical_id') AS INTEGER)
        )
        OR EXISTS (
            SELECT 1
            FROM kanji_components kc
            LEFT JOIN radicals rv ON rv.id = kc.component_id
            WHERE kc.kanji_id = k.id
              AND (
                  kc.component_id = CAST(sqlc.narg('radical_id') AS INTEGER)
                  OR rv.canonical_radical_id = CAST(sqlc.narg('radical_id') AS INTEGER)
              )
        )
    )
    AND (
        CAST(sqlc.narg('component_id') AS INTEGER) IS NULL
        OR EXISTS (
            SELECT 1
            FROM kanji_components kc
            WHERE kc.kanji_id = k.id
              AND kc.component_id = CAST(sqlc.narg('component_id') AS INTEGER)
        )
    )
    AND (
        CAST(sqlc.narg('phonetic_id') AS INTEGER) IS NULL
        OR EXISTS (
            SELECT 1
            FROM kanji_components kc
            WHERE kc.kanji_id = k.id
              AND kc.component_id = CAST(sqlc.narg('phonetic_id') AS INTEGER)
              AND kc.role = 'phonetic'
        )
    )
    AND (
        CAST(sqlc.narg('jlpt_mask') AS INTEGER) IS NULL
        OR (
            k.jlpt_level IS NOT NULL
            AND (CAST(sqlc.narg('jlpt_mask') AS INTEGER) & (1 << (k.jlpt_level - 1))) != 0
        )
    )
    AND (
        CAST(sqlc.narg('joyo_grade') AS INTEGER) IS NULL
        OR k.joyo_grade = CAST(sqlc.narg('joyo_grade') AS INTEGER)
    )
    AND (
        CAST(sqlc.narg('min_strokes') AS INTEGER) IS NULL
        OR k.stroke_count >= CAST(sqlc.narg('min_strokes') AS INTEGER)
    )
    AND (
        CAST(sqlc.narg('max_strokes') AS INTEGER) IS NULL
        OR k.stroke_count <= CAST(sqlc.narg('max_strokes') AS INTEGER)
    )
    AND (
        CAST(sqlc.narg('composition_type') AS TEXT) IS NULL
        OR k.composition_type = CAST(sqlc.narg('composition_type') AS TEXT)
    )
    AND (
        (CAST(sqlc.narg('tag_key') AS TEXT) IS NULL AND CAST(sqlc.narg('tag_value') AS TEXT) IS NULL)
        OR EXISTS (
            SELECT 1
            FROM lexicon_entry_tags let
            WHERE let.entry_id = k.id
              AND (CAST(sqlc.narg('tag_key') AS TEXT) IS NULL OR let.key = CAST(sqlc.narg('tag_key') AS TEXT))
              AND (CAST(sqlc.narg('tag_value') AS TEXT) IS NULL OR let.value = CAST(sqlc.narg('tag_value') AS TEXT))
        )
    );

-- name: ListKanjiReadings :many
SELECT id, kanji_id, reading_type, reading, okurigana, is_primary, is_joyo, sort_order
FROM kanji_readings
WHERE kanji_id = ?
ORDER BY reading_type ASC, sort_order ASC, id ASC;

-- name: ListKanjiReadingsByKanjiIDs :many
SELECT id, kanji_id, reading_type, reading, okurigana, is_primary, is_joyo, sort_order
FROM kanji_readings
WHERE kanji_id IN (sqlc.slice('kanji_ids'))
ORDER BY kanji_id ASC, reading_type ASC, sort_order ASC, id ASC;

-- name: InsertKanjiReading :one
INSERT INTO kanji_readings (
    kanji_id, reading_type, reading, okurigana, is_primary, is_joyo, sort_order
)
VALUES (?, ?, ?, ?, ?, ?, ?)
RETURNING id, kanji_id, reading_type, reading, okurigana, is_primary, is_joyo, sort_order;

-- name: DeleteKanjiReadings :execrows
DELETE FROM kanji_readings
WHERE kanji_id = ?;

-- name: ListKanjiTranslations :many
SELECT kanji_id, locale, meaning_mnemonic, reading_mnemonic, etymology_note
FROM kanji_translations
WHERE kanji_id = ?
ORDER BY locale ASC;

-- name: UpsertKanjiTranslation :one
INSERT INTO kanji_translations (
    kanji_id, locale, meaning_mnemonic, reading_mnemonic, etymology_note
)
VALUES (?, ?, ?, ?, ?)
ON CONFLICT (kanji_id, locale) DO UPDATE SET
    meaning_mnemonic = excluded.meaning_mnemonic,
    reading_mnemonic = excluded.reading_mnemonic,
    etymology_note = excluded.etymology_note
RETURNING kanji_id, locale, meaning_mnemonic, reading_mnemonic, etymology_note;

-- name: DeleteKanjiTranslations :execrows
DELETE FROM kanji_translations
WHERE kanji_id = ?;

-- name: ListKanjiMeanings :many
SELECT id, kanji_id, locale, meaning, is_primary, sort_order
FROM kanji_meanings
WHERE kanji_id = ?
ORDER BY locale ASC, sort_order ASC, id ASC;

-- name: ListKanjiMeaningsByKanjiIDs :many
SELECT id, kanji_id, locale, meaning, is_primary, sort_order
FROM kanji_meanings
WHERE kanji_id IN (sqlc.slice('kanji_ids'))
ORDER BY kanji_id ASC, locale ASC, sort_order ASC, id ASC;

-- name: InsertKanjiMeaning :one
INSERT INTO kanji_meanings (
    kanji_id, locale, meaning, is_primary, sort_order
)
VALUES (?, ?, ?, ?, ?)
RETURNING id, kanji_id, locale, meaning, is_primary, sort_order;

-- name: DeleteKanjiMeanings :execrows
DELETE FROM kanji_meanings
WHERE kanji_id = ?;

-- name: InsertKanjiComponent :exec
INSERT INTO kanji_components (
    kanji_id, component_id, role, position, sort_order
)
VALUES (?, ?, ?, ?, ?);

-- name: DeleteKanjiComponents :execrows
DELETE FROM kanji_components
WHERE kanji_id = ?;

-- name: GetKanjiKangxiRadicalResolved :one
SELECT
    r.id,
    le.public_id,
    r.slug,
    r.character,
    r.kangxi_number,
    r.stroke_count,
    r.japanese_name,
    rt_en.name AS name_en,
    rt_de.name AS name_de
FROM kanji k
JOIN radicals r ON r.id = k.kangxi_radical_id
JOIN lexicon_entries le ON le.id = r.id AND le.kind = r.kind
LEFT JOIN radical_translations rt_en ON rt_en.radical_id = r.id AND rt_en.locale = 'en'
LEFT JOIN radical_translations rt_de ON rt_de.radical_id = r.id AND rt_de.locale = 'de'
WHERE k.id = ?;

-- name: ListKanjiComponentsResolved :many
SELECT
    kc.kanji_id,
    kc.component_id,
    cle.public_id AS component_public_id,
    cle.kind AS component_kind,
    kc.role,
    kc.position,
    kc.sort_order,
    r.slug AS radical_slug,
    r.character AS radical_character,
    r.stroke_count AS radical_stroke_count,
    rt_en.name AS radical_name_en,
    rt_de.name AS radical_name_de,
    ck.character AS kanji_character,
    ck.stroke_count AS kanji_stroke_count,
    CAST(COALESCE((
        SELECT km.meaning
        FROM kanji_meanings km
        WHERE km.kanji_id = ck.id AND km.locale = 'en'
        ORDER BY km.is_primary DESC, km.sort_order ASC, km.id ASC
        LIMIT 1
    ), '') AS TEXT) AS kanji_primary_meaning_en,
    CAST(COALESCE((
        SELECT km.meaning
        FROM kanji_meanings km
        WHERE km.kanji_id = ck.id AND km.locale = 'de'
        ORDER BY km.is_primary DESC, km.sort_order ASC, km.id ASC
        LIMIT 1
    ), '') AS TEXT) AS kanji_primary_meaning_de
FROM kanji_components kc
JOIN lexicon_entries cle ON cle.id = kc.component_id
LEFT JOIN radicals r ON r.id = cle.id AND cle.kind = 'radical'
LEFT JOIN radical_translations rt_en ON rt_en.radical_id = r.id AND rt_en.locale = 'en'
LEFT JOIN radical_translations rt_de ON rt_de.radical_id = r.id AND rt_de.locale = 'de'
LEFT JOIN kanji ck ON ck.id = cle.id AND cle.kind = 'kanji'
WHERE kc.kanji_id = ?
ORDER BY kc.sort_order ASC, cle.public_id ASC;

-- name: ListKanjiComponentsResolvedByKanjiIDs :many
SELECT
    kc.kanji_id,
    kc.component_id,
    cle.public_id AS component_public_id,
    cle.kind AS component_kind,
    kc.role,
    kc.position,
    kc.sort_order,
    r.slug AS radical_slug,
    r.character AS radical_character,
    r.stroke_count AS radical_stroke_count,
    rt_en.name AS radical_name_en,
    rt_de.name AS radical_name_de,
    ck.character AS kanji_character,
    ck.stroke_count AS kanji_stroke_count,
    CAST(COALESCE((
        SELECT km.meaning
        FROM kanji_meanings km
        WHERE km.kanji_id = ck.id AND km.locale = 'en'
        ORDER BY km.is_primary DESC, km.sort_order ASC, km.id ASC
        LIMIT 1
    ), '') AS TEXT) AS kanji_primary_meaning_en,
    CAST(COALESCE((
        SELECT km.meaning
        FROM kanji_meanings km
        WHERE km.kanji_id = ck.id AND km.locale = 'de'
        ORDER BY km.is_primary DESC, km.sort_order ASC, km.id ASC
        LIMIT 1
    ), '') AS TEXT) AS kanji_primary_meaning_de
FROM kanji_components kc
JOIN lexicon_entries cle ON cle.id = kc.component_id
LEFT JOIN radicals r ON r.id = cle.id AND cle.kind = 'radical'
LEFT JOIN radical_translations rt_en ON rt_en.radical_id = r.id AND rt_en.locale = 'en'
LEFT JOIN radical_translations rt_de ON rt_de.radical_id = r.id AND rt_de.locale = 'de'
LEFT JOIN kanji ck ON ck.id = cle.id AND cle.kind = 'kanji'
WHERE kc.kanji_id IN (sqlc.slice('kanji_ids'))
ORDER BY kc.kanji_id ASC, kc.sort_order ASC, cle.public_id ASC;

-- name: ListKanjiDerivedRadicals :many
SELECT
    r.id,
    le.public_id,
    r.slug,
    r.character,
    r.kangxi_number,
    r.stroke_count,
    r.japanese_name,
    rt_en.name AS name_en,
    rt_de.name AS name_de
FROM radical_origin_kanji rok
JOIN radicals r ON r.id = rok.radical_id
JOIN lexicon_entries le ON le.id = r.id AND le.kind = r.kind
LEFT JOIN radical_translations rt_en ON rt_en.radical_id = r.id AND rt_en.locale = 'en'
LEFT JOIN radical_translations rt_de ON rt_de.radical_id = r.id AND rt_de.locale = 'de'
WHERE rok.kanji_id = ?
ORDER BY r.stroke_count ASC, le.public_id ASC;

-- name: CountKanjiUsedAsComponent :one
SELECT COUNT(*) AS count
FROM kanji_components
WHERE component_id = ?;

-- SearchKanji performs FTS5-backed kanji search with match_tier ranking and keyset pagination.
-- Supports sort_by IN ('relevance', 'frequency', 'strokes', 'jlpt', 'id') and sort_dir IN ('asc', 'desc').
-- Relevance always ranks best-first (ignoring sort_dir); nullable sort keys always sort NULLS LAST.
-- name: SearchKanji :many
WITH sort_opt AS (
    SELECT
        CAST(sqlc.arg('sort_by') AS TEXT) AS sort_by,
        COALESCE(
            NULLIF(CAST(sqlc.narg('sort_dir') AS TEXT), ''),
            CASE WHEN CAST(sqlc.arg('sort_by') AS TEXT) = 'jlpt' THEN 'desc' ELSE 'asc' END
        ) AS sort_dir
),
matched AS (
    SELECT
        le.id,
        le.public_id,
        le.kind,
        le.created_at,
        le.updated_at,
        k.character,
        k.stroke_count,
        k.kangxi_radical_id,
        krle.public_id AS kangxi_radical_public_id,
        k.jlpt_level,
        k.joyo_grade,
        k.frequency_rank,
        k.composition_type,
        CAST(CASE
            WHEN CAST(sqlc.arg('exact_text') AS TEXT) != ''
                 AND k.character = CAST(sqlc.arg('exact_text') AS TEXT)
                THEN 0
            WHEN (
                    CAST(sqlc.arg('exact_lower') AS TEXT) != ''
                    AND EXISTS (
                        SELECT 1
                        FROM kanji_meanings km
                        WHERE km.kanji_id = k.id
                          AND km.is_primary = 1
                          AND LOWER(km.meaning) = CAST(sqlc.arg('exact_lower') AS TEXT)
                    )
                )
                OR (
                    CAST(sqlc.arg('exact_on_kana') AS TEXT) != ''
                    AND EXISTS (
                        SELECT 1
                        FROM kanji_readings kr
                        WHERE kr.kanji_id = k.id
                          AND kr.reading_type = 'on'
                          AND kr.is_primary = 1
                          AND kr.reading = CAST(sqlc.arg('exact_on_kana') AS TEXT)
                    )
                )
                OR (
                    CAST(sqlc.arg('exact_kun_kana') AS TEXT) != ''
                    AND EXISTS (
                        SELECT 1
                        FROM kanji_readings kr
                        WHERE kr.kanji_id = k.id
                          AND kr.reading_type = 'kun'
                          AND kr.is_primary = 1
                          AND (
                              kr.reading = CAST(sqlc.arg('exact_kun_kana') AS TEXT)
                              OR (kr.reading || kr.okurigana) = CAST(sqlc.arg('exact_kun_kana') AS TEXT)
                          )
                    )
                )
                THEN 1
            WHEN (
                    CAST(sqlc.arg('exact_lower') AS TEXT) != ''
                    AND EXISTS (
                        SELECT 1
                        FROM kanji_meanings km
                        WHERE km.kanji_id = k.id
                          AND LOWER(km.meaning) = CAST(sqlc.arg('exact_lower') AS TEXT)
                    )
                )
                OR (
                    CAST(sqlc.arg('exact_on_kana') AS TEXT) != ''
                    AND EXISTS (
                        SELECT 1
                        FROM kanji_readings kr
                        WHERE kr.kanji_id = k.id
                          AND kr.reading_type = 'on'
                          AND kr.reading = CAST(sqlc.arg('exact_on_kana') AS TEXT)
                    )
                )
                OR (
                    CAST(sqlc.arg('exact_kun_kana') AS TEXT) != ''
                    AND EXISTS (
                        SELECT 1
                        FROM kanji_readings kr
                        WHERE kr.kanji_id = k.id
                          AND kr.reading_type = 'kun'
                          AND (
                              kr.reading = CAST(sqlc.arg('exact_kun_kana') AS TEXT)
                              OR (kr.reading || kr.okurigana) = CAST(sqlc.arg('exact_kun_kana') AS TEXT)
                          )
                    )
                )
                THEN 2
            WHEN (
                    (
                        CAST(sqlc.arg('exact_kun_kana') AS TEXT) != ''
                        OR CAST(sqlc.arg('exact_on_kana') AS TEXT) != ''
                    )
                    AND EXISTS (
                        SELECT 1
                        FROM kanji_readings kr
                        WHERE kr.kanji_id = k.id
                          AND kr.reading_type = 'nanori'
                          AND (
                              (
                                  CAST(sqlc.arg('exact_kun_kana') AS TEXT) != ''
                                  AND (
                                      kr.reading = CAST(sqlc.arg('exact_kun_kana') AS TEXT)
                                      OR (kr.reading || kr.okurigana) = CAST(sqlc.arg('exact_kun_kana') AS TEXT)
                                  )
                              )
                              OR (
                                  CAST(sqlc.arg('exact_on_kana') AS TEXT) != ''
                                  AND kr.reading = CAST(sqlc.arg('exact_on_kana') AS TEXT)
                              )
                          )
                    )
                )
                OR (
                    CAST(sqlc.arg('prefix_lower') AS TEXT) != ''
                    AND EXISTS (
                        SELECT 1
                        FROM kanji_meanings km
                        WHERE km.kanji_id = k.id
                          AND (LOWER(km.meaning) LIKE (replace(replace(replace(CAST(sqlc.arg('prefix_lower') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
                    )
                )
                OR (
                    CAST(sqlc.arg('prefix_on_kana') AS TEXT) != ''
                    AND EXISTS (
                        SELECT 1
                        FROM kanji_readings kr
                        WHERE kr.kanji_id = k.id
                          AND kr.reading_type = 'on'
                          AND (kr.reading LIKE (replace(replace(replace(CAST(sqlc.arg('prefix_on_kana') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
                    )
                )
                OR (
                    CAST(sqlc.arg('prefix_kun_kana') AS TEXT) != ''
                    AND EXISTS (
                        SELECT 1
                        FROM kanji_readings kr
                        WHERE kr.kanji_id = k.id
                          AND kr.reading_type = 'kun'
                          AND (
                              (kr.reading LIKE (replace(replace(replace(CAST(sqlc.arg('prefix_kun_kana') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
                              OR ((kr.reading || kr.okurigana) LIKE (replace(replace(replace(CAST(sqlc.arg('prefix_kun_kana') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
                          )
                    )
                )
                THEN 3
            ELSE 4
        END AS INTEGER) AS match_tier
    FROM kanji k
    JOIN lexicon_entries le ON le.id = k.id AND le.kind = k.kind
    JOIN kanji_fts ON kanji_fts.rowid = k.id
    LEFT JOIN lexicon_entries krle ON krle.id = k.kangxi_radical_id
    WHERE
        le.kind = 'kanji'
        AND kanji_fts MATCH CAST(sqlc.arg('fts_query') AS TEXT)
        AND (
            CAST(sqlc.narg('character') AS TEXT) IS NULL
            OR k.character = CAST(sqlc.narg('character') AS TEXT)
        )
        AND (
            CAST(sqlc.narg('radical_id') AS INTEGER) IS NULL
            OR k.kangxi_radical_id = CAST(sqlc.narg('radical_id') AS INTEGER)
            OR EXISTS (
                SELECT 1
                FROM radicals rv
                WHERE rv.id = k.kangxi_radical_id
                  AND rv.canonical_radical_id = CAST(sqlc.narg('radical_id') AS INTEGER)
            )
            OR EXISTS (
                SELECT 1
                FROM kanji_components kc
                LEFT JOIN radicals rv ON rv.id = kc.component_id
                WHERE kc.kanji_id = k.id
                  AND (
                      kc.component_id = CAST(sqlc.narg('radical_id') AS INTEGER)
                      OR rv.canonical_radical_id = CAST(sqlc.narg('radical_id') AS INTEGER)
                  )
            )
        )
        AND (
            CAST(sqlc.narg('component_id') AS INTEGER) IS NULL
            OR EXISTS (
                SELECT 1
                FROM kanji_components kc
                WHERE kc.kanji_id = k.id
                  AND kc.component_id = CAST(sqlc.narg('component_id') AS INTEGER)
            )
        )
        AND (
            CAST(sqlc.narg('phonetic_id') AS INTEGER) IS NULL
            OR EXISTS (
                SELECT 1
                FROM kanji_components kc
                WHERE kc.kanji_id = k.id
                  AND kc.component_id = CAST(sqlc.narg('phonetic_id') AS INTEGER)
                  AND kc.role = 'phonetic'
            )
        )
        AND (
            CAST(sqlc.narg('jlpt_mask') AS INTEGER) IS NULL
            OR (
                k.jlpt_level IS NOT NULL
                AND (CAST(sqlc.narg('jlpt_mask') AS INTEGER) & (1 << (k.jlpt_level - 1))) != 0
            )
        )
        AND (
            CAST(sqlc.narg('joyo_grade') AS INTEGER) IS NULL
            OR k.joyo_grade = CAST(sqlc.narg('joyo_grade') AS INTEGER)
        )
        AND (
            CAST(sqlc.narg('min_strokes') AS INTEGER) IS NULL
            OR k.stroke_count >= CAST(sqlc.narg('min_strokes') AS INTEGER)
        )
        AND (
            CAST(sqlc.narg('max_strokes') AS INTEGER) IS NULL
            OR k.stroke_count <= CAST(sqlc.narg('max_strokes') AS INTEGER)
        )
        AND (
            CAST(sqlc.narg('composition_type') AS TEXT) IS NULL
            OR k.composition_type = CAST(sqlc.narg('composition_type') AS TEXT)
        )
        AND (
            (CAST(sqlc.narg('tag_key') AS TEXT) IS NULL AND CAST(sqlc.narg('tag_value') AS TEXT) IS NULL)
            OR EXISTS (
                SELECT 1
                FROM lexicon_entry_tags let
                WHERE let.entry_id = k.id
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
    m.character,
    m.stroke_count,
    m.kangxi_radical_id,
    m.kangxi_radical_public_id,
    m.jlpt_level,
    m.joyo_grade,
    m.frequency_rank,
    m.composition_type,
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
                            m.frequency_rank IS NULL
                            OR m.frequency_rank > CAST(sqlc.narg('cursor_int') AS INTEGER)
                            OR (
                                m.frequency_rank = CAST(sqlc.narg('cursor_int') AS INTEGER)
                                AND m.public_id > CAST(sqlc.narg('cursor_public_id') AS TEXT)
                            )
                        )
                    )
                    OR (
                        CAST(sqlc.narg('cursor_int') AS INTEGER) IS NULL
                        AND m.frequency_rank IS NULL
                        AND m.public_id > CAST(sqlc.narg('cursor_public_id') AS TEXT)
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
        sort_opt.sort_by = 'jlpt'
        AND (
            (
                CAST(sqlc.narg('cursor_int') AS INTEGER) IS NOT NULL
                AND (
                    m.jlpt_level IS NULL
                    OR (sort_opt.sort_dir = 'asc' AND m.jlpt_level > CAST(sqlc.narg('cursor_int') AS INTEGER))
                    OR (sort_opt.sort_dir = 'desc' AND m.jlpt_level < CAST(sqlc.narg('cursor_int') AS INTEGER))
                    OR (
                        m.jlpt_level = CAST(sqlc.narg('cursor_int') AS INTEGER)
                        AND m.public_id > CAST(sqlc.narg('cursor_public_id') AS TEXT)
                    )
                )
            )
            OR (
                CAST(sqlc.narg('cursor_int') AS INTEGER) IS NULL
                AND m.jlpt_level IS NULL
                AND m.public_id > CAST(sqlc.narg('cursor_public_id') AS TEXT)
            )
        )
    )
    OR (
        sort_opt.sort_by = 'frequency'
        AND (
            (
                CAST(sqlc.narg('cursor_int') AS INTEGER) IS NOT NULL
                AND (
                    m.frequency_rank IS NULL
                    OR (sort_opt.sort_dir = 'asc' AND m.frequency_rank > CAST(sqlc.narg('cursor_int') AS INTEGER))
                    OR (sort_opt.sort_dir = 'desc' AND m.frequency_rank < CAST(sqlc.narg('cursor_int') AS INTEGER))
                    OR (
                        m.frequency_rank = CAST(sqlc.narg('cursor_int') AS INTEGER)
                        AND m.public_id > CAST(sqlc.narg('cursor_public_id') AS TEXT)
                    )
                )
            )
            OR (
                CAST(sqlc.narg('cursor_int') AS INTEGER) IS NULL
                AND m.frequency_rank IS NULL
                AND m.public_id > CAST(sqlc.narg('cursor_public_id') AS TEXT)
            )
        )
    )
ORDER BY
    CASE WHEN sort_opt.sort_by = 'relevance' THEN m.match_tier END ASC,
    CASE WHEN sort_opt.sort_by = 'relevance' THEN (m.frequency_rank IS NULL) END ASC,
    CASE WHEN sort_opt.sort_by = 'relevance' THEN m.frequency_rank END ASC,
    CASE WHEN sort_opt.sort_by = 'strokes' AND sort_opt.sort_dir = 'asc' THEN m.stroke_count END ASC,
    CASE WHEN sort_opt.sort_by = 'strokes' AND sort_opt.sort_dir = 'desc' THEN m.stroke_count END DESC,
    CASE WHEN sort_opt.sort_by = 'jlpt' THEN (m.jlpt_level IS NULL) END ASC,
    CASE WHEN sort_opt.sort_by = 'jlpt' AND sort_opt.sort_dir = 'asc' THEN m.jlpt_level END ASC,
    CASE WHEN sort_opt.sort_by = 'jlpt' AND sort_opt.sort_dir = 'desc' THEN m.jlpt_level END DESC,
    CASE WHEN sort_opt.sort_by = 'frequency' THEN (m.frequency_rank IS NULL) END ASC,
    CASE WHEN sort_opt.sort_by = 'frequency' AND sort_opt.sort_dir = 'asc' THEN m.frequency_rank END ASC,
    CASE WHEN sort_opt.sort_by = 'frequency' AND sort_opt.sort_dir = 'desc' THEN m.frequency_rank END DESC,
    CASE WHEN sort_opt.sort_by = 'id' AND sort_opt.sort_dir = 'desc' THEN m.public_id END DESC,
    m.public_id ASC
LIMIT CAST(sqlc.arg('limit') AS INTEGER);

-- name: CountSearchKanji :one
SELECT COUNT(*) AS total
FROM kanji k
JOIN lexicon_entries le ON le.id = k.id AND le.kind = k.kind
JOIN kanji_fts ON kanji_fts.rowid = k.id
WHERE
    le.kind = 'kanji'
    AND kanji_fts MATCH CAST(sqlc.arg('fts_query') AS TEXT)
    AND (
        CAST(sqlc.narg('character') AS TEXT) IS NULL
        OR k.character = CAST(sqlc.narg('character') AS TEXT)
    )
    AND (
        CAST(sqlc.narg('radical_id') AS INTEGER) IS NULL
        OR k.kangxi_radical_id = CAST(sqlc.narg('radical_id') AS INTEGER)
        OR EXISTS (
            SELECT 1
            FROM radicals rv
            WHERE rv.id = k.kangxi_radical_id
              AND rv.canonical_radical_id = CAST(sqlc.narg('radical_id') AS INTEGER)
        )
        OR EXISTS (
            SELECT 1
            FROM kanji_components kc
            LEFT JOIN radicals rv ON rv.id = kc.component_id
            WHERE kc.kanji_id = k.id
              AND (
                  kc.component_id = CAST(sqlc.narg('radical_id') AS INTEGER)
                  OR rv.canonical_radical_id = CAST(sqlc.narg('radical_id') AS INTEGER)
              )
        )
    )
    AND (
        CAST(sqlc.narg('component_id') AS INTEGER) IS NULL
        OR EXISTS (
            SELECT 1
            FROM kanji_components kc
            WHERE kc.kanji_id = k.id
              AND kc.component_id = CAST(sqlc.narg('component_id') AS INTEGER)
        )
    )
    AND (
        CAST(sqlc.narg('phonetic_id') AS INTEGER) IS NULL
        OR EXISTS (
            SELECT 1
            FROM kanji_components kc
            WHERE kc.kanji_id = k.id
              AND kc.component_id = CAST(sqlc.narg('phonetic_id') AS INTEGER)
              AND kc.role = 'phonetic'
        )
    )
    AND (
        CAST(sqlc.narg('jlpt_mask') AS INTEGER) IS NULL
        OR (
            k.jlpt_level IS NOT NULL
            AND (CAST(sqlc.narg('jlpt_mask') AS INTEGER) & (1 << (k.jlpt_level - 1))) != 0
        )
    )
    AND (
        CAST(sqlc.narg('joyo_grade') AS INTEGER) IS NULL
        OR k.joyo_grade = CAST(sqlc.narg('joyo_grade') AS INTEGER)
    )
    AND (
        CAST(sqlc.narg('min_strokes') AS INTEGER) IS NULL
        OR k.stroke_count >= CAST(sqlc.narg('min_strokes') AS INTEGER)
    )
    AND (
        CAST(sqlc.narg('max_strokes') AS INTEGER) IS NULL
        OR k.stroke_count <= CAST(sqlc.narg('max_strokes') AS INTEGER)
    )
    AND (
        CAST(sqlc.narg('composition_type') AS TEXT) IS NULL
        OR k.composition_type = CAST(sqlc.narg('composition_type') AS TEXT)
    )
    AND (
        (CAST(sqlc.narg('tag_key') AS TEXT) IS NULL AND CAST(sqlc.narg('tag_value') AS TEXT) IS NULL)
        OR EXISTS (
            SELECT 1
            FROM lexicon_entry_tags let
            WHERE let.entry_id = k.id
              AND (CAST(sqlc.narg('tag_key') AS TEXT) IS NULL OR let.key = CAST(sqlc.narg('tag_key') AS TEXT))
              AND (CAST(sqlc.narg('tag_value') AS TEXT) IS NULL OR let.value = CAST(sqlc.narg('tag_value') AS TEXT))
        )
    );

-- name: ListKanjiStrokes :many
SELECT stroke_index, svg_path
FROM kanji_strokes
WHERE kanji_id = ?
ORDER BY stroke_index ASC;

-- name: ListKanjiStrokesByKanjiIDs :many
SELECT kanji_id, stroke_index, svg_path
FROM kanji_strokes
WHERE kanji_id IN (sqlc.slice('kanji_ids'))
ORDER BY kanji_id ASC, stroke_index ASC;
