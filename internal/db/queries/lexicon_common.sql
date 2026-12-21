-- name: CreateLexiconEntry :one
INSERT INTO lexicon_entries (public_id, kind)
VALUES (?, ?)
RETURNING id, public_id, kind, created_at, updated_at;

-- name: TouchLexiconEntry :execrows
UPDATE lexicon_entries
SET updated_at = unixepoch()
WHERE id = ?;

-- name: DeleteLexiconEntryByPublicID :execrows
DELETE FROM lexicon_entries
WHERE public_id = ? AND kind = ?;

-- name: GetLexiconEntryByPublicID :one
SELECT id, public_id, kind, created_at, updated_at
FROM lexicon_entries
WHERE public_id = ?;

-- name: ListEntryTags :many
SELECT entry_id, key, value
FROM lexicon_entry_tags
WHERE entry_id = ?
ORDER BY key ASC, value ASC;

-- name: ListEntryTagsByEntryIDs :many
SELECT entry_id, key, value
FROM lexicon_entry_tags
WHERE entry_id IN (sqlc.slice('entry_ids'))
ORDER BY entry_id ASC, key ASC, value ASC;

-- name: InsertEntryTag :exec
INSERT INTO lexicon_entry_tags (entry_id, key, value)
VALUES (?, ?, ?);

-- name: DeleteEntryTags :execrows
DELETE FROM lexicon_entry_tags
WHERE entry_id = ?;

-- name: ListLexiconEntriesByPublicIDs :many
SELECT id, public_id, kind, created_at, updated_at
FROM lexicon_entries
WHERE public_id IN (sqlc.slice('public_ids'))
ORDER BY id ASC;

-- name: ListLexiconEntrySummariesByIDs :many
SELECT
    le.id,
    le.public_id,
    le.kind,
    r.slug AS radical_slug,
    r.character AS radical_character,
    r.kangxi_number AS radical_kangxi_number,
    r.stroke_count AS radical_stroke_count,
    r.japanese_name AS radical_japanese_name,
    rt_en.name AS radical_name_en,
    rt_de.name AS radical_name_de,
    k.character AS kanji_character,
    k.stroke_count AS kanji_stroke_count,
    k.jlpt_level AS kanji_jlpt_level,
    k.joyo_grade AS kanji_joyo_grade,
    CAST(COALESCE((
        SELECT km.meaning
        FROM kanji_meanings km
        WHERE km.kanji_id = k.id AND km.locale = 'en'
        ORDER BY km.is_primary DESC, km.sort_order ASC, km.id ASC
        LIMIT 1
    ), '') AS TEXT) AS kanji_primary_meaning_en,
    CAST(COALESCE((
        SELECT km.meaning
        FROM kanji_meanings km
        WHERE km.kanji_id = k.id AND km.locale = 'de'
        ORDER BY km.is_primary DESC, km.sort_order ASC, km.id ASC
        LIMIT 1
    ), '') AS TEXT) AS kanji_primary_meaning_de,
    v.display_form AS vocab_display_form,
    v.primary_reading AS vocab_primary_reading,
    v.is_common AS vocab_is_common,
    v.usually_kana AS vocab_usually_kana,
    v.frequency_rank AS vocab_frequency_rank,
    v.jlpt_level AS vocab_jlpt_level,
    CAST(COALESCE((
        SELECT vsg.gloss
        FROM vocab_senses vs
        JOIN vocab_sense_glosses vsg ON vsg.sense_id = vs.id AND vsg.locale = 'en'
        WHERE vs.vocab_id = v.id
        ORDER BY vs.sort_order ASC, vsg.is_expl ASC, vsg.sort_order ASC, vsg.id ASC
        LIMIT 1
    ), '') AS TEXT) AS vocab_primary_gloss_en,
    CAST(COALESCE((
        SELECT vsg.gloss
        FROM vocab_senses vs
        JOIN vocab_sense_glosses vsg ON vsg.sense_id = vs.id AND vsg.locale = 'de'
        WHERE vs.vocab_id = v.id
        ORDER BY vs.sort_order ASC, vsg.is_expl ASC, vsg.sort_order ASC, vsg.id ASC
        LIMIT 1
    ), '') AS TEXT) AS vocab_primary_gloss_de
FROM lexicon_entries le
LEFT JOIN radicals r ON r.id = le.id AND le.kind = 'radical'
LEFT JOIN radical_translations rt_en ON rt_en.radical_id = r.id AND rt_en.locale = 'en'
LEFT JOIN radical_translations rt_de ON rt_de.radical_id = r.id AND rt_de.locale = 'de'
LEFT JOIN kanji k ON k.id = le.id AND le.kind = 'kanji'
LEFT JOIN vocab v ON v.id = le.id AND le.kind = 'vocab'
WHERE le.id IN (sqlc.slice('entry_ids'))
ORDER BY le.id ASC;

-- name: ListKanjiKangxiRadicalsByIDs :many
SELECT k.id AS kanji_id, k.kangxi_radical_id
FROM kanji k
JOIN radicals r ON r.id = k.kangxi_radical_id
WHERE k.id IN (sqlc.slice('kanji_ids'))
  AND k.kangxi_radical_id IS NOT NULL
  AND NOT EXISTS (
      SELECT 1 FROM radical_origin_kanji rok
      WHERE rok.radical_id = r.id AND rok.kanji_id = k.id
  )
  AND (r.character IS NULL OR r.character != k.character)
ORDER BY k.id ASC;

-- name: ListKanjiComponentsByKanjiIDs :many
SELECT kc.kanji_id, kc.component_id, cle.kind AS component_kind, kc.sort_order
FROM kanji_components kc
JOIN kanji k ON k.id = kc.kanji_id
JOIN lexicon_entries cle ON cle.id = kc.component_id
LEFT JOIN radicals r ON r.id = kc.component_id AND cle.kind = 'radical'
WHERE kc.kanji_id IN (sqlc.slice('kanji_ids'))
  AND (
      cle.kind != 'radical'
      OR (
          NOT EXISTS (
              SELECT 1 FROM radical_origin_kanji rok
              WHERE rok.radical_id = kc.component_id AND rok.kanji_id = k.id
          )
          AND (r.character IS NULL OR r.character != k.character)
      )
  )
ORDER BY kc.kanji_id ASC, kc.sort_order ASC, kc.component_id ASC;

-- name: ListIdenticalGlyphKanjiByRadicalIDs :many
SELECT r.id AS radical_id, k.id AS kanji_id
FROM radicals r
JOIN kanji k ON k.character = r.character
WHERE r.id IN (sqlc.slice('radical_ids'))
  AND r.character IS NOT NULL
ORDER BY r.id ASC;
