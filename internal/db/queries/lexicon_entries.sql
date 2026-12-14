-- name: ListKanjiByIDs :many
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
WHERE k.id IN (sqlc.slice('kanji_ids'))
ORDER BY k.id ASC;

-- name: ListRadicalsByIDs :many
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
WHERE r.id IN (sqlc.slice('radical_ids'))
ORDER BY r.id ASC;

-- name: CountLexiconRadicals :one
SELECT COUNT(*) AS total
FROM radicals r
JOIN lexicon_entries le ON le.id = r.id AND le.kind = r.kind
WHERE
    le.kind = 'radical'
    AND (
        CAST(sqlc.narg('kangxi_number') AS INTEGER) IS NULL
        OR r.kangxi_number = CAST(sqlc.narg('kangxi_number') AS INTEGER)
    )
    AND (
        CAST(sqlc.narg('min_strokes') AS INTEGER) IS NULL
        OR r.stroke_count >= CAST(sqlc.narg('min_strokes') AS INTEGER)
    )
    AND (
        CAST(sqlc.narg('max_strokes') AS INTEGER) IS NULL
        OR r.stroke_count <= CAST(sqlc.narg('max_strokes') AS INTEGER)
    )
    AND (
        CAST(sqlc.narg('position') AS TEXT) IS NULL
        OR EXISTS (
            SELECT 1
            FROM radical_positions rp
            WHERE rp.radical_id = r.id
              AND rp.position = CAST(sqlc.narg('position') AS TEXT)
        )
    );

-- name: CountSearchLexiconRadicals :one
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
        CAST(sqlc.narg('min_strokes') AS INTEGER) IS NULL
        OR r.stroke_count >= CAST(sqlc.narg('min_strokes') AS INTEGER)
    )
    AND (
        CAST(sqlc.narg('max_strokes') AS INTEGER) IS NULL
        OR r.stroke_count <= CAST(sqlc.narg('max_strokes') AS INTEGER)
    )
    AND (
        CAST(sqlc.narg('position') AS TEXT) IS NULL
        OR EXISTS (
            SELECT 1
            FROM radical_positions rp
            WHERE rp.radical_id = r.id
              AND rp.position = CAST(sqlc.narg('position') AS TEXT)
        )
    );

-- ListLexiconEntries returns a unified browse/filter page of kanji and radicals without FTS.
-- Supports sort_by IN ('strokes', 'id') and sort_dir IN ('asc', 'desc').
-- name: ListLexiconEntries :many
WITH sort_opt AS (
    SELECT
        CAST(sqlc.arg('sort_by') AS TEXT) AS sort_by,
        COALESCE(NULLIF(CAST(sqlc.narg('sort_dir') AS TEXT), ''), 'asc') AS sort_dir
),
combined AS (
    SELECT
        CAST(le.id AS INTEGER) AS id,
        CAST(le.public_id AS TEXT) AS public_id,
        CAST(le.kind AS TEXT) AS kind,
        CAST(k.stroke_count AS INTEGER) AS stroke_count,
        k.frequency_rank AS sort_rank
    FROM kanji k
    JOIN lexicon_entries le ON le.id = k.id AND le.kind = k.kind
    WHERE
        CAST(sqlc.arg('include_kanji') AS INTEGER) = 1
        AND le.kind = 'kanji'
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
            CAST(sqlc.narg('kanji_min_strokes') AS INTEGER) IS NULL
            OR k.stroke_count >= CAST(sqlc.narg('kanji_min_strokes') AS INTEGER)
        )
        AND (
            CAST(sqlc.narg('kanji_max_strokes') AS INTEGER) IS NULL
            OR k.stroke_count <= CAST(sqlc.narg('kanji_max_strokes') AS INTEGER)
        )
        AND (
            CAST(sqlc.narg('composition_type') AS TEXT) IS NULL
            OR k.composition_type = CAST(sqlc.narg('composition_type') AS TEXT)
        )

    UNION ALL

    SELECT
        CAST(le.id AS INTEGER) AS id,
        CAST(le.public_id AS TEXT) AS public_id,
        CAST(le.kind AS TEXT) AS kind,
        CAST(r.stroke_count AS INTEGER) AS stroke_count,
        r.kangxi_number AS sort_rank
    FROM radicals r
    JOIN lexicon_entries le ON le.id = r.id AND le.kind = r.kind
    WHERE
        CAST(sqlc.arg('include_radicals') AS INTEGER) = 1
        AND le.kind = 'radical'
        AND (
            CAST(sqlc.narg('kangxi_number') AS INTEGER) IS NULL
            OR r.kangxi_number = CAST(sqlc.narg('kangxi_number') AS INTEGER)
        )
        AND (
            CAST(sqlc.narg('radical_min_strokes') AS INTEGER) IS NULL
            OR r.stroke_count >= CAST(sqlc.narg('radical_min_strokes') AS INTEGER)
        )
        AND (
            CAST(sqlc.narg('radical_max_strokes') AS INTEGER) IS NULL
            OR r.stroke_count <= CAST(sqlc.narg('radical_max_strokes') AS INTEGER)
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
)
SELECT
    c.id,
    c.public_id,
    c.kind,
    c.stroke_count,
    c.sort_rank
FROM combined c
CROSS JOIN sort_opt
WHERE
    CAST(sqlc.narg('cursor_public_id') AS TEXT) IS NULL
    OR (
        sort_opt.sort_by = 'id'
        AND (
            (sort_opt.sort_dir = 'asc' AND c.public_id > CAST(sqlc.narg('cursor_public_id') AS TEXT))
            OR (sort_opt.sort_dir = 'desc' AND c.public_id < CAST(sqlc.narg('cursor_public_id') AS TEXT))
        )
    )
    OR (
        sort_opt.sort_by = 'strokes'
        AND (
            (sort_opt.sort_dir = 'asc' AND c.stroke_count > CAST(sqlc.narg('cursor_strokes') AS INTEGER))
            OR (sort_opt.sort_dir = 'desc' AND c.stroke_count < CAST(sqlc.narg('cursor_strokes') AS INTEGER))
            OR (
                c.stroke_count = CAST(sqlc.narg('cursor_strokes') AS INTEGER)
                AND (
                    (
                        CAST(sqlc.narg('cursor_rank') AS INTEGER) IS NOT NULL
                        AND (
                            c.sort_rank IS NULL
                            OR c.sort_rank > CAST(sqlc.narg('cursor_rank') AS INTEGER)
                            OR (
                                c.sort_rank = CAST(sqlc.narg('cursor_rank') AS INTEGER)
                                AND c.public_id > CAST(sqlc.narg('cursor_public_id') AS TEXT)
                            )
                        )
                    )
                    OR (
                        CAST(sqlc.narg('cursor_rank') AS INTEGER) IS NULL
                        AND c.sort_rank IS NULL
                        AND c.public_id > CAST(sqlc.narg('cursor_public_id') AS TEXT)
                    )
                )
            )
        )
    )
ORDER BY
    CASE WHEN sort_opt.sort_by = 'strokes' AND sort_opt.sort_dir = 'asc' THEN c.stroke_count END ASC,
    CASE WHEN sort_opt.sort_by = 'strokes' AND sort_opt.sort_dir = 'desc' THEN c.stroke_count END DESC,
    CASE WHEN sort_opt.sort_by = 'strokes' THEN (c.sort_rank IS NULL) END ASC,
    CASE WHEN sort_opt.sort_by = 'strokes' THEN c.sort_rank END ASC,
    CASE WHEN sort_opt.sort_by = 'id' AND sort_opt.sort_dir = 'desc' THEN c.public_id END DESC,
    c.public_id ASC
LIMIT CAST(sqlc.arg('limit') AS INTEGER);

-- SearchLexiconEntries performs unified FTS5-backed search across both kanji and radicals.
-- Supports sort_by IN ('relevance', 'strokes', 'id') and sort_dir IN ('asc', 'desc').
-- name: SearchLexiconEntries :many
WITH sort_opt AS (
    SELECT
        CAST(sqlc.arg('sort_by') AS TEXT) AS sort_by,
        COALESCE(NULLIF(CAST(sqlc.narg('sort_dir') AS TEXT), ''), 'asc') AS sort_dir
),
matched AS (
    SELECT
        CAST(le.id AS INTEGER) AS id,
        CAST(le.public_id AS TEXT) AS public_id,
        CAST(le.kind AS TEXT) AS kind,
        CAST(k.stroke_count AS INTEGER) AS stroke_count,
        k.frequency_rank AS sort_rank,
        CAST(CASE
            WHEN CAST(sqlc.arg('kanji_exact_text') AS TEXT) != ''
                 AND k.character = CAST(sqlc.arg('kanji_exact_text') AS TEXT)
                THEN 0
            WHEN (
                    CAST(sqlc.arg('kanji_exact_lower') AS TEXT) != ''
                    AND EXISTS (
                        SELECT 1
                        FROM kanji_meanings km
                        WHERE km.kanji_id = k.id
                          AND km.is_primary = 1
                          AND LOWER(km.meaning) = CAST(sqlc.arg('kanji_exact_lower') AS TEXT)
                    )
                )
                OR (
                    CAST(sqlc.arg('kanji_exact_on_kana') AS TEXT) != ''
                    AND EXISTS (
                        SELECT 1
                        FROM kanji_readings kr
                        WHERE kr.kanji_id = k.id
                          AND kr.reading_type = 'on'
                          AND kr.is_primary = 1
                          AND kr.reading = CAST(sqlc.arg('kanji_exact_on_kana') AS TEXT)
                    )
                )
                OR (
                    CAST(sqlc.arg('kanji_exact_kun_kana') AS TEXT) != ''
                    AND EXISTS (
                        SELECT 1
                        FROM kanji_readings kr
                        WHERE kr.kanji_id = k.id
                          AND kr.reading_type = 'kun'
                          AND kr.is_primary = 1
                          AND (
                              kr.reading = CAST(sqlc.arg('kanji_exact_kun_kana') AS TEXT)
                              OR (kr.reading || kr.okurigana) = CAST(sqlc.arg('kanji_exact_kun_kana') AS TEXT)
                          )
                    )
                )
                THEN 1
            WHEN (
                    CAST(sqlc.arg('kanji_exact_lower') AS TEXT) != ''
                    AND EXISTS (
                        SELECT 1
                        FROM kanji_meanings km
                        WHERE km.kanji_id = k.id
                          AND LOWER(km.meaning) = CAST(sqlc.arg('kanji_exact_lower') AS TEXT)
                    )
                )
                OR (
                    CAST(sqlc.arg('kanji_exact_on_kana') AS TEXT) != ''
                    AND EXISTS (
                        SELECT 1
                        FROM kanji_readings kr
                        WHERE kr.kanji_id = k.id
                          AND kr.reading_type = 'on'
                          AND kr.reading = CAST(sqlc.arg('kanji_exact_on_kana') AS TEXT)
                    )
                )
                OR (
                    CAST(sqlc.arg('kanji_exact_kun_kana') AS TEXT) != ''
                    AND EXISTS (
                        SELECT 1
                        FROM kanji_readings kr
                        WHERE kr.kanji_id = k.id
                          AND kr.reading_type = 'kun'
                          AND (
                              kr.reading = CAST(sqlc.arg('kanji_exact_kun_kana') AS TEXT)
                              OR (kr.reading || kr.okurigana) = CAST(sqlc.arg('kanji_exact_kun_kana') AS TEXT)
                          )
                    )
                )
                THEN 2
            WHEN (
                    (
                        CAST(sqlc.arg('kanji_exact_kun_kana') AS TEXT) != ''
                        OR CAST(sqlc.arg('kanji_exact_on_kana') AS TEXT) != ''
                    )
                    AND EXISTS (
                        SELECT 1
                        FROM kanji_readings kr
                        WHERE kr.kanji_id = k.id
                          AND kr.reading_type = 'nanori'
                          AND (
                              (
                                  CAST(sqlc.arg('kanji_exact_kun_kana') AS TEXT) != ''
                                  AND (
                                      kr.reading = CAST(sqlc.arg('kanji_exact_kun_kana') AS TEXT)
                                      OR (kr.reading || kr.okurigana) = CAST(sqlc.arg('kanji_exact_kun_kana') AS TEXT)
                                  )
                              )
                              OR (
                                  CAST(sqlc.arg('kanji_exact_on_kana') AS TEXT) != ''
                                  AND kr.reading = CAST(sqlc.arg('kanji_exact_on_kana') AS TEXT)
                              )
                          )
                    )
                )
                OR (
                    CAST(sqlc.arg('kanji_prefix_lower') AS TEXT) != ''
                    AND EXISTS (
                        SELECT 1
                        FROM kanji_meanings km
                        WHERE km.kanji_id = k.id
                          AND (LOWER(km.meaning) LIKE (replace(replace(replace(CAST(sqlc.arg('kanji_prefix_lower') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
                    )
                )
                OR (
                    CAST(sqlc.arg('kanji_prefix_on_kana') AS TEXT) != ''
                    AND EXISTS (
                        SELECT 1
                        FROM kanji_readings kr
                        WHERE kr.kanji_id = k.id
                          AND kr.reading_type = 'on'
                          AND (kr.reading LIKE (replace(replace(replace(CAST(sqlc.arg('kanji_prefix_on_kana') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
                    )
                )
                OR (
                    CAST(sqlc.arg('kanji_prefix_kun_kana') AS TEXT) != ''
                    AND EXISTS (
                        SELECT 1
                        FROM kanji_readings kr
                        WHERE kr.kanji_id = k.id
                          AND kr.reading_type = 'kun'
                          AND (
                              (kr.reading LIKE (replace(replace(replace(CAST(sqlc.arg('kanji_prefix_kun_kana') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
                              OR ((kr.reading || kr.okurigana) LIKE (replace(replace(replace(CAST(sqlc.arg('kanji_prefix_kun_kana') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
                          )
                    )
                )
                THEN 3
            ELSE 4
        END AS INTEGER) AS match_tier
    FROM kanji k
    JOIN lexicon_entries le ON le.id = k.id AND le.kind = k.kind
    JOIN kanji_fts ON kanji_fts.rowid = k.id
    WHERE
        le.kind = 'kanji'
        AND kanji_fts MATCH CAST(sqlc.arg('kanji_fts_query') AS TEXT)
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
            CAST(sqlc.narg('kanji_min_strokes') AS INTEGER) IS NULL
            OR k.stroke_count >= CAST(sqlc.narg('kanji_min_strokes') AS INTEGER)
        )
        AND (
            CAST(sqlc.narg('kanji_max_strokes') AS INTEGER) IS NULL
            OR k.stroke_count <= CAST(sqlc.narg('kanji_max_strokes') AS INTEGER)
        )
        AND (
            CAST(sqlc.narg('composition_type') AS TEXT) IS NULL
            OR k.composition_type = CAST(sqlc.narg('composition_type') AS TEXT)
        )

    UNION ALL

    SELECT
        CAST(le.id AS INTEGER) AS id,
        CAST(le.public_id AS TEXT) AS public_id,
        CAST(le.kind AS TEXT) AS kind,
        CAST(r.stroke_count AS INTEGER) AS stroke_count,
        r.kangxi_number AS sort_rank,
        CAST(CASE
            WHEN CAST(sqlc.arg('radical_exact_text') AS TEXT) != ''
                 AND r.character = CAST(sqlc.arg('radical_exact_text') AS TEXT)
                THEN 0
            WHEN (
                    CAST(sqlc.arg('radical_exact_lower') AS TEXT) != ''
                    AND (
                        LOWER(r.slug) = CAST(sqlc.arg('radical_exact_lower') AS TEXT)
                        OR EXISTS (
                            SELECT 1
                            FROM radical_translations rt
                            WHERE rt.radical_id = r.id
                              AND LOWER(rt.name) = CAST(sqlc.arg('radical_exact_lower') AS TEXT)
                        )
                    )
                )
                OR (
                    CAST(sqlc.arg('radical_exact_kun_kana') AS TEXT) != ''
                    AND r.japanese_name = CAST(sqlc.arg('radical_exact_kun_kana') AS TEXT)
                )
                THEN 1
            WHEN (
                    CAST(sqlc.arg('radical_prefix_lower') AS TEXT) != ''
                    AND (
                        (LOWER(r.slug) LIKE (replace(replace(replace(CAST(sqlc.arg('radical_prefix_lower') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
                        OR EXISTS (
                            SELECT 1
                            FROM radical_translations rt
                            WHERE rt.radical_id = r.id
                              AND (LOWER(rt.name) LIKE (replace(replace(replace(CAST(sqlc.arg('radical_prefix_lower') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
                        )
                    )
                )
                OR (
                    CAST(sqlc.arg('radical_prefix_kun_kana') AS TEXT) != ''
                    AND (r.japanese_name LIKE (replace(replace(replace(CAST(sqlc.arg('radical_prefix_kun_kana') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
                )
                THEN 3
            ELSE 4
        END AS INTEGER) AS match_tier
    FROM radicals r
    JOIN lexicon_entries le ON le.id = r.id AND le.kind = r.kind
    JOIN radicals_fts ON radicals_fts.rowid = r.id
    WHERE
        le.kind = 'radical'
        AND radicals_fts MATCH CAST(sqlc.arg('radical_fts_query') AS TEXT)
        AND (
            CAST(sqlc.narg('kangxi_number') AS INTEGER) IS NULL
            OR r.kangxi_number = CAST(sqlc.narg('kangxi_number') AS INTEGER)
        )
        AND (
            CAST(sqlc.narg('radical_min_strokes') AS INTEGER) IS NULL
            OR r.stroke_count >= CAST(sqlc.narg('radical_min_strokes') AS INTEGER)
        )
        AND (
            CAST(sqlc.narg('radical_max_strokes') AS INTEGER) IS NULL
            OR r.stroke_count <= CAST(sqlc.narg('radical_max_strokes') AS INTEGER)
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
)
SELECT
    m.id,
    m.public_id,
    m.kind,
    m.stroke_count,
    m.sort_rank,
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
                        CAST(sqlc.narg('cursor_rank') AS INTEGER) IS NOT NULL
                        AND (
                            m.sort_rank IS NULL
                            OR m.sort_rank > CAST(sqlc.narg('cursor_rank') AS INTEGER)
                            OR (
                                m.sort_rank = CAST(sqlc.narg('cursor_rank') AS INTEGER)
                                AND (
                                    m.stroke_count > CAST(sqlc.narg('cursor_strokes') AS INTEGER)
                                    OR (
                                        m.stroke_count = CAST(sqlc.narg('cursor_strokes') AS INTEGER)
                                        AND m.public_id > CAST(sqlc.narg('cursor_public_id') AS TEXT)
                                    )
                                )
                            )
                        )
                    )
                    OR (
                        CAST(sqlc.narg('cursor_rank') AS INTEGER) IS NULL
                        AND m.sort_rank IS NULL
                        AND (
                            m.stroke_count > CAST(sqlc.narg('cursor_strokes') AS INTEGER)
                            OR (
                                m.stroke_count = CAST(sqlc.narg('cursor_strokes') AS INTEGER)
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
            (sort_opt.sort_dir = 'asc' AND m.stroke_count > CAST(sqlc.narg('cursor_strokes') AS INTEGER))
            OR (sort_opt.sort_dir = 'desc' AND m.stroke_count < CAST(sqlc.narg('cursor_strokes') AS INTEGER))
            OR (
                m.stroke_count = CAST(sqlc.narg('cursor_strokes') AS INTEGER)
                AND (
                    (
                        CAST(sqlc.narg('cursor_rank') AS INTEGER) IS NOT NULL
                        AND (
                            m.sort_rank IS NULL
                            OR m.sort_rank > CAST(sqlc.narg('cursor_rank') AS INTEGER)
                            OR (
                                m.sort_rank = CAST(sqlc.narg('cursor_rank') AS INTEGER)
                                AND m.public_id > CAST(sqlc.narg('cursor_public_id') AS TEXT)
                            )
                        )
                    )
                    OR (
                        CAST(sqlc.narg('cursor_rank') AS INTEGER) IS NULL
                        AND m.sort_rank IS NULL
                        AND m.public_id > CAST(sqlc.narg('cursor_public_id') AS TEXT)
                    )
                )
            )
        )
    )
ORDER BY
    CASE WHEN sort_opt.sort_by = 'relevance' THEN m.match_tier END ASC,
    CASE WHEN sort_opt.sort_by = 'relevance' THEN (m.sort_rank IS NULL) END ASC,
    CASE WHEN sort_opt.sort_by = 'relevance' THEN m.sort_rank END ASC,
    CASE WHEN sort_opt.sort_by = 'relevance' OR (sort_opt.sort_by = 'strokes' AND sort_opt.sort_dir = 'asc') THEN m.stroke_count END ASC,
    CASE WHEN sort_opt.sort_by = 'strokes' AND sort_opt.sort_dir = 'desc' THEN m.stroke_count END DESC,
    CASE WHEN sort_opt.sort_by = 'strokes' THEN (m.sort_rank IS NULL) END ASC,
    CASE WHEN sort_opt.sort_by = 'strokes' THEN m.sort_rank END ASC,
    CASE WHEN sort_opt.sort_by = 'id' AND sort_opt.sort_dir = 'desc' THEN m.public_id END DESC,
    m.public_id ASC
LIMIT CAST(sqlc.arg('limit') AS INTEGER);

-- SearchLexiconEntriesKanjiOnly performs FTS5-backed unified search when only the kanji arm is active.
-- name: SearchLexiconEntriesKanjiOnly :many
WITH sort_opt AS (
    SELECT
        CAST(sqlc.arg('sort_by') AS TEXT) AS sort_by,
        COALESCE(NULLIF(CAST(sqlc.narg('sort_dir') AS TEXT), ''), 'asc') AS sort_dir
),
matched AS (
    SELECT
        CAST(le.id AS INTEGER) AS id,
        CAST(le.public_id AS TEXT) AS public_id,
        CAST(le.kind AS TEXT) AS kind,
        CAST(k.stroke_count AS INTEGER) AS stroke_count,
        k.frequency_rank AS sort_rank,
        CAST(CASE
            WHEN CAST(sqlc.arg('kanji_exact_text') AS TEXT) != ''
                 AND k.character = CAST(sqlc.arg('kanji_exact_text') AS TEXT)
                THEN 0
            WHEN (
                    CAST(sqlc.arg('kanji_exact_lower') AS TEXT) != ''
                    AND EXISTS (
                        SELECT 1
                        FROM kanji_meanings km
                        WHERE km.kanji_id = k.id
                          AND km.is_primary = 1
                          AND LOWER(km.meaning) = CAST(sqlc.arg('kanji_exact_lower') AS TEXT)
                    )
                )
                OR (
                    CAST(sqlc.arg('kanji_exact_on_kana') AS TEXT) != ''
                    AND EXISTS (
                        SELECT 1
                        FROM kanji_readings kr
                        WHERE kr.kanji_id = k.id
                          AND kr.reading_type = 'on'
                          AND kr.is_primary = 1
                          AND kr.reading = CAST(sqlc.arg('kanji_exact_on_kana') AS TEXT)
                    )
                )
                OR (
                    CAST(sqlc.arg('kanji_exact_kun_kana') AS TEXT) != ''
                    AND EXISTS (
                        SELECT 1
                        FROM kanji_readings kr
                        WHERE kr.kanji_id = k.id
                          AND kr.reading_type = 'kun'
                          AND kr.is_primary = 1
                          AND (
                              kr.reading = CAST(sqlc.arg('kanji_exact_kun_kana') AS TEXT)
                              OR (kr.reading || kr.okurigana) = CAST(sqlc.arg('kanji_exact_kun_kana') AS TEXT)
                          )
                    )
                )
                THEN 1
            WHEN (
                    CAST(sqlc.arg('kanji_exact_lower') AS TEXT) != ''
                    AND EXISTS (
                        SELECT 1
                        FROM kanji_meanings km
                        WHERE km.kanji_id = k.id
                          AND LOWER(km.meaning) = CAST(sqlc.arg('kanji_exact_lower') AS TEXT)
                    )
                )
                OR (
                    CAST(sqlc.arg('kanji_exact_on_kana') AS TEXT) != ''
                    AND EXISTS (
                        SELECT 1
                        FROM kanji_readings kr
                        WHERE kr.kanji_id = k.id
                          AND kr.reading_type = 'on'
                          AND kr.reading = CAST(sqlc.arg('kanji_exact_on_kana') AS TEXT)
                    )
                )
                OR (
                    CAST(sqlc.arg('kanji_exact_kun_kana') AS TEXT) != ''
                    AND EXISTS (
                        SELECT 1
                        FROM kanji_readings kr
                        WHERE kr.kanji_id = k.id
                          AND kr.reading_type = 'kun'
                          AND (
                              kr.reading = CAST(sqlc.arg('kanji_exact_kun_kana') AS TEXT)
                              OR (kr.reading || kr.okurigana) = CAST(sqlc.arg('kanji_exact_kun_kana') AS TEXT)
                          )
                    )
                )
                THEN 2
            WHEN (
                    (
                        CAST(sqlc.arg('kanji_exact_kun_kana') AS TEXT) != ''
                        OR CAST(sqlc.arg('kanji_exact_on_kana') AS TEXT) != ''
                    )
                    AND EXISTS (
                        SELECT 1
                        FROM kanji_readings kr
                        WHERE kr.kanji_id = k.id
                          AND kr.reading_type = 'nanori'
                          AND (
                              (
                                  CAST(sqlc.arg('kanji_exact_kun_kana') AS TEXT) != ''
                                  AND (
                                      kr.reading = CAST(sqlc.arg('kanji_exact_kun_kana') AS TEXT)
                                      OR (kr.reading || kr.okurigana) = CAST(sqlc.arg('kanji_exact_kun_kana') AS TEXT)
                                  )
                              )
                              OR (
                                  CAST(sqlc.arg('kanji_exact_on_kana') AS TEXT) != ''
                                  AND kr.reading = CAST(sqlc.arg('kanji_exact_on_kana') AS TEXT)
                              )
                          )
                    )
                )
                OR (
                    CAST(sqlc.arg('kanji_prefix_lower') AS TEXT) != ''
                    AND EXISTS (
                        SELECT 1
                        FROM kanji_meanings km
                        WHERE km.kanji_id = k.id
                          AND (LOWER(km.meaning) LIKE (replace(replace(replace(CAST(sqlc.arg('kanji_prefix_lower') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
                    )
                )
                OR (
                    CAST(sqlc.arg('kanji_prefix_on_kana') AS TEXT) != ''
                    AND EXISTS (
                        SELECT 1
                        FROM kanji_readings kr
                        WHERE kr.kanji_id = k.id
                          AND kr.reading_type = 'on'
                          AND (kr.reading LIKE (replace(replace(replace(CAST(sqlc.arg('kanji_prefix_on_kana') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
                    )
                )
                OR (
                    CAST(sqlc.arg('kanji_prefix_kun_kana') AS TEXT) != ''
                    AND EXISTS (
                        SELECT 1
                        FROM kanji_readings kr
                        WHERE kr.kanji_id = k.id
                          AND kr.reading_type = 'kun'
                          AND (
                              (kr.reading LIKE (replace(replace(replace(CAST(sqlc.arg('kanji_prefix_kun_kana') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
                              OR ((kr.reading || kr.okurigana) LIKE (replace(replace(replace(CAST(sqlc.arg('kanji_prefix_kun_kana') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
                          )
                    )
                )
                THEN 3
            ELSE 4
        END AS INTEGER) AS match_tier
    FROM kanji k
    JOIN lexicon_entries le ON le.id = k.id AND le.kind = k.kind
    JOIN kanji_fts ON kanji_fts.rowid = k.id
    WHERE
        le.kind = 'kanji'
        AND kanji_fts MATCH CAST(sqlc.arg('kanji_fts_query') AS TEXT)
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
            CAST(sqlc.narg('kanji_min_strokes') AS INTEGER) IS NULL
            OR k.stroke_count >= CAST(sqlc.narg('kanji_min_strokes') AS INTEGER)
        )
        AND (
            CAST(sqlc.narg('kanji_max_strokes') AS INTEGER) IS NULL
            OR k.stroke_count <= CAST(sqlc.narg('kanji_max_strokes') AS INTEGER)
        )
        AND (
            CAST(sqlc.narg('composition_type') AS TEXT) IS NULL
            OR k.composition_type = CAST(sqlc.narg('composition_type') AS TEXT)
        )
)
SELECT
    m.id,
    m.public_id,
    m.kind,
    m.stroke_count,
    m.sort_rank,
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
                        CAST(sqlc.narg('cursor_rank') AS INTEGER) IS NOT NULL
                        AND (
                            m.sort_rank IS NULL
                            OR m.sort_rank > CAST(sqlc.narg('cursor_rank') AS INTEGER)
                            OR (
                                m.sort_rank = CAST(sqlc.narg('cursor_rank') AS INTEGER)
                                AND (
                                    m.stroke_count > CAST(sqlc.narg('cursor_strokes') AS INTEGER)
                                    OR (
                                        m.stroke_count = CAST(sqlc.narg('cursor_strokes') AS INTEGER)
                                        AND m.public_id > CAST(sqlc.narg('cursor_public_id') AS TEXT)
                                    )
                                )
                            )
                        )
                    )
                    OR (
                        CAST(sqlc.narg('cursor_rank') AS INTEGER) IS NULL
                        AND m.sort_rank IS NULL
                        AND (
                            m.stroke_count > CAST(sqlc.narg('cursor_strokes') AS INTEGER)
                            OR (
                                m.stroke_count = CAST(sqlc.narg('cursor_strokes') AS INTEGER)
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
            (sort_opt.sort_dir = 'asc' AND m.stroke_count > CAST(sqlc.narg('cursor_strokes') AS INTEGER))
            OR (sort_opt.sort_dir = 'desc' AND m.stroke_count < CAST(sqlc.narg('cursor_strokes') AS INTEGER))
            OR (
                m.stroke_count = CAST(sqlc.narg('cursor_strokes') AS INTEGER)
                AND (
                    (
                        CAST(sqlc.narg('cursor_rank') AS INTEGER) IS NOT NULL
                        AND (
                            m.sort_rank IS NULL
                            OR m.sort_rank > CAST(sqlc.narg('cursor_rank') AS INTEGER)
                            OR (
                                m.sort_rank = CAST(sqlc.narg('cursor_rank') AS INTEGER)
                                AND m.public_id > CAST(sqlc.narg('cursor_public_id') AS TEXT)
                            )
                        )
                    )
                    OR (
                        CAST(sqlc.narg('cursor_rank') AS INTEGER) IS NULL
                        AND m.sort_rank IS NULL
                        AND m.public_id > CAST(sqlc.narg('cursor_public_id') AS TEXT)
                    )
                )
            )
        )
    )
ORDER BY
    CASE WHEN sort_opt.sort_by = 'relevance' THEN m.match_tier END ASC,
    CASE WHEN sort_opt.sort_by = 'relevance' THEN (m.sort_rank IS NULL) END ASC,
    CASE WHEN sort_opt.sort_by = 'relevance' THEN m.sort_rank END ASC,
    CASE WHEN sort_opt.sort_by = 'relevance' OR (sort_opt.sort_by = 'strokes' AND sort_opt.sort_dir = 'asc') THEN m.stroke_count END ASC,
    CASE WHEN sort_opt.sort_by = 'strokes' AND sort_opt.sort_dir = 'desc' THEN m.stroke_count END DESC,
    CASE WHEN sort_opt.sort_by = 'strokes' THEN (m.sort_rank IS NULL) END ASC,
    CASE WHEN sort_opt.sort_by = 'strokes' THEN m.sort_rank END ASC,
    CASE WHEN sort_opt.sort_by = 'id' AND sort_opt.sort_dir = 'desc' THEN m.public_id END DESC,
    m.public_id ASC
LIMIT CAST(sqlc.arg('limit') AS INTEGER);

-- SearchLexiconEntriesRadicalOnly performs FTS5-backed unified search when only the radical arm is active.
-- name: SearchLexiconEntriesRadicalOnly :many
WITH sort_opt AS (
    SELECT
        CAST(sqlc.arg('sort_by') AS TEXT) AS sort_by,
        COALESCE(NULLIF(CAST(sqlc.narg('sort_dir') AS TEXT), ''), 'asc') AS sort_dir
),
matched AS (
    SELECT
        CAST(le.id AS INTEGER) AS id,
        CAST(le.public_id AS TEXT) AS public_id,
        CAST(le.kind AS TEXT) AS kind,
        CAST(r.stroke_count AS INTEGER) AS stroke_count,
        r.kangxi_number AS sort_rank,
        CAST(CASE
            WHEN CAST(sqlc.arg('radical_exact_text') AS TEXT) != ''
                 AND r.character = CAST(sqlc.arg('radical_exact_text') AS TEXT)
                THEN 0
            WHEN (
                    CAST(sqlc.arg('radical_exact_lower') AS TEXT) != ''
                    AND (
                        LOWER(r.slug) = CAST(sqlc.arg('radical_exact_lower') AS TEXT)
                        OR EXISTS (
                            SELECT 1
                            FROM radical_translations rt
                            WHERE rt.radical_id = r.id
                              AND LOWER(rt.name) = CAST(sqlc.arg('radical_exact_lower') AS TEXT)
                        )
                    )
                )
                OR (
                    CAST(sqlc.arg('radical_exact_kun_kana') AS TEXT) != ''
                    AND r.japanese_name = CAST(sqlc.arg('radical_exact_kun_kana') AS TEXT)
                )
                THEN 1
            WHEN (
                    CAST(sqlc.arg('radical_prefix_lower') AS TEXT) != ''
                    AND (
                        (LOWER(r.slug) LIKE (replace(replace(replace(CAST(sqlc.arg('radical_prefix_lower') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
                        OR EXISTS (
                            SELECT 1
                            FROM radical_translations rt
                            WHERE rt.radical_id = r.id
                              AND (LOWER(rt.name) LIKE (replace(replace(replace(CAST(sqlc.arg('radical_prefix_lower') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
                        )
                    )
                )
                OR (
                    CAST(sqlc.arg('radical_prefix_kun_kana') AS TEXT) != ''
                    AND (r.japanese_name LIKE (replace(replace(replace(CAST(sqlc.arg('radical_prefix_kun_kana') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
                )
                THEN 3
            ELSE 4
        END AS INTEGER) AS match_tier
    FROM radicals r
    JOIN lexicon_entries le ON le.id = r.id AND le.kind = r.kind
    JOIN radicals_fts ON radicals_fts.rowid = r.id
    WHERE
        le.kind = 'radical'
        AND radicals_fts MATCH CAST(sqlc.arg('radical_fts_query') AS TEXT)
        AND (
            CAST(sqlc.narg('kangxi_number') AS INTEGER) IS NULL
            OR r.kangxi_number = CAST(sqlc.narg('kangxi_number') AS INTEGER)
        )
        AND (
            CAST(sqlc.narg('radical_min_strokes') AS INTEGER) IS NULL
            OR r.stroke_count >= CAST(sqlc.narg('radical_min_strokes') AS INTEGER)
        )
        AND (
            CAST(sqlc.narg('radical_max_strokes') AS INTEGER) IS NULL
            OR r.stroke_count <= CAST(sqlc.narg('radical_max_strokes') AS INTEGER)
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
)
SELECT
    m.id,
    m.public_id,
    m.kind,
    m.stroke_count,
    m.sort_rank,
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
                        CAST(sqlc.narg('cursor_rank') AS INTEGER) IS NOT NULL
                        AND (
                            m.sort_rank IS NULL
                            OR m.sort_rank > CAST(sqlc.narg('cursor_rank') AS INTEGER)
                            OR (
                                m.sort_rank = CAST(sqlc.narg('cursor_rank') AS INTEGER)
                                AND (
                                    m.stroke_count > CAST(sqlc.narg('cursor_strokes') AS INTEGER)
                                    OR (
                                        m.stroke_count = CAST(sqlc.narg('cursor_strokes') AS INTEGER)
                                        AND m.public_id > CAST(sqlc.narg('cursor_public_id') AS TEXT)
                                    )
                                )
                            )
                        )
                    )
                    OR (
                        CAST(sqlc.narg('cursor_rank') AS INTEGER) IS NULL
                        AND m.sort_rank IS NULL
                        AND (
                            m.stroke_count > CAST(sqlc.narg('cursor_strokes') AS INTEGER)
                            OR (
                                m.stroke_count = CAST(sqlc.narg('cursor_strokes') AS INTEGER)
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
            (sort_opt.sort_dir = 'asc' AND m.stroke_count > CAST(sqlc.narg('cursor_strokes') AS INTEGER))
            OR (sort_opt.sort_dir = 'desc' AND m.stroke_count < CAST(sqlc.narg('cursor_strokes') AS INTEGER))
            OR (
                m.stroke_count = CAST(sqlc.narg('cursor_strokes') AS INTEGER)
                AND (
                    (
                        CAST(sqlc.narg('cursor_rank') AS INTEGER) IS NOT NULL
                        AND (
                            m.sort_rank IS NULL
                            OR m.sort_rank > CAST(sqlc.narg('cursor_rank') AS INTEGER)
                            OR (
                                m.sort_rank = CAST(sqlc.narg('cursor_rank') AS INTEGER)
                                AND m.public_id > CAST(sqlc.narg('cursor_public_id') AS TEXT)
                            )
                        )
                    )
                    OR (
                        CAST(sqlc.narg('cursor_rank') AS INTEGER) IS NULL
                        AND m.sort_rank IS NULL
                        AND m.public_id > CAST(sqlc.narg('cursor_public_id') AS TEXT)
                    )
                )
            )
        )
    )
ORDER BY
    CASE WHEN sort_opt.sort_by = 'relevance' THEN m.match_tier END ASC,
    CASE WHEN sort_opt.sort_by = 'relevance' THEN (m.sort_rank IS NULL) END ASC,
    CASE WHEN sort_opt.sort_by = 'relevance' THEN m.sort_rank END ASC,
    CASE WHEN sort_opt.sort_by = 'relevance' OR (sort_opt.sort_by = 'strokes' AND sort_opt.sort_dir = 'asc') THEN m.stroke_count END ASC,
    CASE WHEN sort_opt.sort_by = 'strokes' AND sort_opt.sort_dir = 'desc' THEN m.stroke_count END DESC,
    CASE WHEN sort_opt.sort_by = 'strokes' THEN (m.sort_rank IS NULL) END ASC,
    CASE WHEN sort_opt.sort_by = 'strokes' THEN m.sort_rank END ASC,
    CASE WHEN sort_opt.sort_by = 'id' AND sort_opt.sort_dir = 'desc' THEN m.public_id END DESC,
    m.public_id ASC
LIMIT CAST(sqlc.arg('limit') AS INTEGER);
