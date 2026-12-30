-- =============================================================================
-- Vocabulary CRUD & Sync
-- =============================================================================

-- name: CreateVocab :one
INSERT INTO vocab (
    id,
    kind,
    display_form,
    primary_reading,
    is_common,
    usually_kana,
    frequency_rank,
    frequency_sort_key,
    jlpt_level,
    pos_mask
)
VALUES (
    sqlc.arg('id'),
    'vocab',
    sqlc.arg('display_form'),
    sqlc.arg('primary_reading'),
    sqlc.arg('is_common'),
    sqlc.arg('usually_kana'),
    sqlc.narg('frequency_rank'),
    sqlc.arg('frequency_sort_key'),
    sqlc.narg('jlpt_level'),
    sqlc.arg('pos_mask')
)
RETURNING
    id, kind, display_form, primary_reading,
    is_common, usually_kana, frequency_rank, frequency_sort_key, jlpt_level, pos_mask;

-- name: UpdateVocab :execrows
UPDATE vocab
SET
    display_form = sqlc.arg('display_form'),
    primary_reading = sqlc.arg('primary_reading'),
    is_common = sqlc.arg('is_common'),
    usually_kana = sqlc.arg('usually_kana'),
    frequency_rank = sqlc.narg('frequency_rank'),
    frequency_sort_key = sqlc.arg('frequency_sort_key'),
    jlpt_level = sqlc.narg('jlpt_level'),
    pos_mask = sqlc.arg('pos_mask')
WHERE id = sqlc.arg('id');

-- name: UpdateSyncedVocab :execrows
UPDATE vocab
SET
    display_form = sqlc.arg('display_form'),
    primary_reading = sqlc.arg('primary_reading'),
    is_common = sqlc.arg('is_common'),
    usually_kana = sqlc.arg('usually_kana'),
    frequency_rank = sqlc.narg('frequency_rank'),
    frequency_sort_key = sqlc.arg('frequency_sort_key'),
    pos_mask = sqlc.arg('pos_mask')
WHERE id = sqlc.arg('id');

-- name: CountVocabTotal :one
SELECT COUNT(*) AS total
FROM vocab;

-- name: GetVocabByPublicID :one
SELECT
    le.id,
    le.public_id,
    le.kind,
    le.created_at,
    le.updated_at,
    v.display_form,
    v.primary_reading,
    v.is_common,
    v.usually_kana,
    v.frequency_rank,
    v.frequency_sort_key,
    v.jlpt_level,
    v.pos_mask
FROM vocab v
JOIN lexicon_entries le ON le.id = v.id AND le.kind = v.kind
WHERE le.public_id = sqlc.arg('public_id');

-- name: ListVocabByIDs :many
SELECT
    le.id,
    le.public_id,
    le.kind,
    le.created_at,
    le.updated_at,
    v.display_form,
    v.primary_reading,
    v.is_common,
    v.usually_kana,
    v.frequency_rank,
    v.frequency_sort_key,
    v.jlpt_level,
    v.pos_mask
FROM vocab v
JOIN lexicon_entries le ON le.id = v.id AND le.kind = v.kind
WHERE v.id IN (sqlc.slice('vocab_ids'))
ORDER BY v.id ASC;

-- name: InsertVocabForm :one
INSERT INTO vocab_forms (
    vocab_id, form, is_primary, is_common, is_search_only, info_tags, priority_tags, sort_order
)
VALUES (
    sqlc.arg('vocab_id'),
    sqlc.arg('form'),
    sqlc.arg('is_primary'),
    sqlc.arg('is_common'),
    sqlc.arg('is_search_only'),
    sqlc.arg('info_tags'),
    sqlc.arg('priority_tags'),
    sqlc.arg('sort_order')
)
RETURNING id, vocab_id, form, is_primary, is_common, is_search_only, info_tags, priority_tags, sort_order;

-- name: DeleteVocabForms :execrows
DELETE FROM vocab_forms
WHERE vocab_id = sqlc.arg('vocab_id');

-- name: ListVocabFormsByVocabIDs :many
SELECT
    id, vocab_id, form, is_primary, is_common, is_search_only, info_tags, priority_tags, sort_order
FROM vocab_forms
WHERE vocab_id IN (sqlc.slice('vocab_ids'))
ORDER BY vocab_id ASC, sort_order ASC, id ASC;

-- name: InsertVocabReading :one
INSERT INTO vocab_readings (
    vocab_id, reading, is_primary, is_common, is_search_only, no_kanji, info_tags, priority_tags, sort_order
)
VALUES (
    sqlc.arg('vocab_id'),
    sqlc.arg('reading'),
    sqlc.arg('is_primary'),
    sqlc.arg('is_common'),
    sqlc.arg('is_search_only'),
    sqlc.arg('no_kanji'),
    sqlc.arg('info_tags'),
    sqlc.arg('priority_tags'),
    sqlc.arg('sort_order')
)
RETURNING id, vocab_id, reading, is_primary, is_common, is_search_only, no_kanji, info_tags, priority_tags, sort_order;

-- name: DeleteVocabReadings :execrows
DELETE FROM vocab_readings
WHERE vocab_id = sqlc.arg('vocab_id');

-- name: ListVocabReadingsByVocabIDs :many
SELECT
    id, vocab_id, reading, is_primary, is_common, is_search_only, no_kanji, info_tags, priority_tags, sort_order
FROM vocab_readings
WHERE vocab_id IN (sqlc.slice('vocab_ids'))
ORDER BY vocab_id ASC, sort_order ASC, id ASC;

-- name: InsertVocabReadingRestriction :exec
INSERT OR IGNORE INTO vocab_reading_restrictions (vocab_id, reading_id, form_id)
VALUES (sqlc.arg('vocab_id'), sqlc.arg('reading_id'), sqlc.arg('form_id'));

-- name: ListVocabReadingRestrictionsByVocabIDs :many
SELECT
    vrr.vocab_id,
    vrr.reading_id,
    vrr.form_id,
    vf.form
FROM vocab_reading_restrictions vrr
JOIN vocab_forms vf ON vf.vocab_id = vrr.vocab_id AND vf.id = vrr.form_id
WHERE vrr.vocab_id IN (sqlc.slice('vocab_ids'))
ORDER BY vrr.vocab_id ASC, vrr.reading_id ASC, vf.sort_order ASC, vf.id ASC;

-- name: InsertVocabSense :one
INSERT INTO vocab_senses (vocab_id, sort_order)
VALUES (sqlc.arg('vocab_id'), sqlc.arg('sort_order'))
RETURNING id, vocab_id, sort_order;

-- name: DeleteVocabSenses :execrows
DELETE FROM vocab_senses
WHERE vocab_id = sqlc.arg('vocab_id');

-- name: ListVocabSensesByVocabIDs :many
SELECT id, vocab_id, sort_order
FROM vocab_senses
WHERE vocab_id IN (sqlc.slice('vocab_ids'))
ORDER BY vocab_id ASC, sort_order ASC, id ASC;

-- name: InsertVocabSenseGloss :exec
INSERT INTO vocab_sense_glosses (
    sense_id, locale, gloss, gloss_norm, is_expl, sort_order
)
VALUES (
    sqlc.arg('sense_id'),
    sqlc.arg('locale'),
    sqlc.arg('gloss'),
    sqlc.arg('gloss_norm'),
    sqlc.arg('is_expl'),
    sqlc.arg('sort_order')
);

-- name: ListVocabSenseGlossesBySenseIDs :many
SELECT id, sense_id, locale, gloss, gloss_norm, is_expl, sort_order
FROM vocab_sense_glosses
WHERE sense_id IN (sqlc.slice('sense_ids'))
ORDER BY sense_id ASC, locale ASC, sort_order ASC, id ASC;

-- name: ListVocabSenseGlossesByVocabIDs :many
SELECT
    vs.vocab_id,
    vs.sort_order AS sense_sort_order,
    vsg.id,
    vsg.sense_id,
    vsg.locale,
    vsg.gloss,
    vsg.gloss_norm,
    vsg.is_expl,
    vsg.sort_order
FROM vocab_senses vs
JOIN vocab_sense_glosses vsg ON vsg.sense_id = vs.id
WHERE vs.vocab_id IN (sqlc.slice('vocab_ids'))
ORDER BY vs.vocab_id ASC, vs.sort_order ASC, vsg.locale ASC, vsg.sort_order ASC, vsg.id ASC;

-- name: InsertVocabSenseTag :exec
INSERT OR IGNORE INTO vocab_sense_tags (sense_id, tag_kind, code, sort_order)
VALUES (
    sqlc.arg('sense_id'),
    sqlc.arg('tag_kind'),
    sqlc.arg('code'),
    sqlc.arg('sort_order')
);

-- name: ListVocabSenseTagsBySenseIDs :many
SELECT sense_id, tag_kind, code, sort_order
FROM vocab_sense_tags
WHERE sense_id IN (sqlc.slice('sense_ids'))
ORDER BY sense_id ASC, tag_kind ASC, sort_order ASC, code ASC;

-- name: ListVocabSenseTagsByVocabIDs :many
SELECT
    vs.vocab_id,
    vs.sort_order AS sense_sort_order,
    vst.sense_id,
    vst.tag_kind,
    vst.code,
    vst.sort_order
FROM vocab_senses vs
JOIN vocab_sense_tags vst ON vst.sense_id = vs.id
WHERE vs.vocab_id IN (sqlc.slice('vocab_ids'))
ORDER BY vs.vocab_id ASC, vs.sort_order ASC, vst.tag_kind ASC, vst.sort_order ASC, vst.code ASC;

-- name: InsertVocabSenseFormRestriction :exec
INSERT OR IGNORE INTO vocab_sense_form_restrictions (vocab_id, sense_id, form_id)
VALUES (sqlc.arg('vocab_id'), sqlc.arg('sense_id'), sqlc.arg('form_id'));

-- name: ListVocabSenseFormRestrictionsByVocabIDs :many
SELECT
    vsfr.vocab_id,
    vsfr.sense_id,
    vsfr.form_id,
    vf.form
FROM vocab_sense_form_restrictions vsfr
JOIN vocab_forms vf ON vf.vocab_id = vsfr.vocab_id AND vf.id = vsfr.form_id
WHERE vsfr.vocab_id IN (sqlc.slice('vocab_ids'))
ORDER BY vsfr.vocab_id ASC, vsfr.sense_id ASC, vf.sort_order ASC, vf.id ASC;

-- name: InsertVocabSenseReadingRestriction :exec
INSERT OR IGNORE INTO vocab_sense_reading_restrictions (vocab_id, sense_id, reading_id)
VALUES (sqlc.arg('vocab_id'), sqlc.arg('sense_id'), sqlc.arg('reading_id'));

-- name: ListVocabSenseReadingRestrictionsByVocabIDs :many
SELECT
    vsrr.vocab_id,
    vsrr.sense_id,
    vsrr.reading_id,
    vr.reading
FROM vocab_sense_reading_restrictions vsrr
JOIN vocab_readings vr ON vr.vocab_id = vsrr.vocab_id AND vr.id = vsrr.reading_id
WHERE vsrr.vocab_id IN (sqlc.slice('vocab_ids'))
ORDER BY vsrr.vocab_id ASC, vsrr.sense_id ASC, vr.sort_order ASC, vr.id ASC;

-- name: UpsertVocabTranslation :exec
INSERT INTO vocab_translations (vocab_id, locale, meaning_mnemonic, reading_mnemonic, usage_note)
VALUES (
    sqlc.arg('vocab_id'),
    sqlc.arg('locale'),
    sqlc.arg('meaning_mnemonic'),
    sqlc.arg('reading_mnemonic'),
    sqlc.arg('usage_note')
)
ON CONFLICT (vocab_id, locale) DO UPDATE SET
    meaning_mnemonic = excluded.meaning_mnemonic,
    reading_mnemonic = excluded.reading_mnemonic,
    usage_note = excluded.usage_note;

-- name: DeleteVocabTranslations :execrows
DELETE FROM vocab_translations
WHERE vocab_id = sqlc.arg('vocab_id');

-- name: ListVocabTranslationsByVocabIDs :many
SELECT vocab_id, locale, meaning_mnemonic, reading_mnemonic, usage_note
FROM vocab_translations
WHERE vocab_id IN (sqlc.slice('vocab_ids'))
ORDER BY vocab_id ASC, locale ASC;

-- name: InsertVocabKanji :exec
INSERT OR IGNORE INTO vocab_kanji (vocab_id, kanji_id, in_primary_form, sort_order)
VALUES (
    sqlc.arg('vocab_id'),
    sqlc.arg('kanji_id'),
    sqlc.arg('in_primary_form'),
    sqlc.arg('sort_order')
);

-- name: DeleteVocabKanji :execrows
DELETE FROM vocab_kanji
WHERE vocab_id = sqlc.arg('vocab_id');

-- name: ListVocabKanjiResolvedByVocabIDs :many
SELECT
    vk.vocab_id,
    vk.kanji_id,
    kle.public_id AS kanji_public_id,
    k.character,
    k.stroke_count,
    k.jlpt_level,
    k.joyo_grade,
    vk.in_primary_form,
    vk.sort_order,
    CAST(COALESCE(
        (
            SELECT km.meaning
            FROM kanji_meanings km
            WHERE km.kanji_id = k.id AND km.locale = CAST(sqlc.arg('locale') AS TEXT)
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
FROM vocab_kanji vk
JOIN kanji k ON k.id = vk.kanji_id
JOIN lexicon_entries kle ON kle.id = k.id AND kle.kind = 'kanji'
WHERE vk.vocab_id IN (sqlc.slice('vocab_ids'))
ORDER BY vk.vocab_id ASC, vk.sort_order ASC, vk.kanji_id ASC;

-- name: CountVocabByKanjiID :one
SELECT COUNT(DISTINCT vocab_id) AS total
FROM vocab_kanji
WHERE kanji_id = sqlc.arg('kanji_id');

-- name: ListVocabPrimaryKanjiByVocabIDs :many
SELECT
    vk.vocab_id,
    vk.kanji_id,
    vk.sort_order
FROM vocab_kanji vk
JOIN vocab v ON v.id = vk.vocab_id
WHERE vk.vocab_id IN (sqlc.slice('vocab_ids'))
  AND v.usually_kana = 0
  AND vk.in_primary_form = 1
ORDER BY vk.vocab_id ASC, vk.sort_order ASC, vk.kanji_id ASC;

-- =============================================================================
-- Vocabulary Filtering, Dedicated Sort Browse Queries & Exact/FTS Search
-- =============================================================================

-- name: CountVocab :one
SELECT COUNT(*) AS total
FROM vocab v
WHERE
    (
        CAST(sqlc.narg('common_only') AS INTEGER) IS NULL
        OR v.is_common = 1
    )
    AND (
        CAST(sqlc.narg('pos_mask') AS INTEGER) IS NULL
        OR (v.pos_mask & CAST(sqlc.narg('pos_mask') AS INTEGER)) != 0
    )
    AND (
        CAST(sqlc.narg('jlpt_mask') AS INTEGER) IS NULL
        OR (
            v.jlpt_level IS NOT NULL
            AND (CAST(sqlc.narg('jlpt_mask') AS INTEGER) & (1 << (v.jlpt_level - 1))) != 0
        )
    )
    AND (
        CAST(sqlc.narg('kanji_id') AS INTEGER) IS NULL
        OR EXISTS (
            SELECT 1
            FROM vocab_kanji vk
            WHERE vk.vocab_id = v.id
              AND vk.kanji_id = CAST(sqlc.narg('kanji_id') AS INTEGER)
        )
    )
    AND (
        CAST(sqlc.narg('tag_key') AS TEXT) IS NULL
        OR EXISTS (
            SELECT 1
            FROM lexicon_entry_tags t
            WHERE t.entry_id = v.id
              AND t.key = CAST(sqlc.narg('tag_key') AS TEXT)
              AND (
                  CAST(sqlc.narg('tag_value') AS TEXT) IS NULL
                  OR t.value = CAST(sqlc.narg('tag_value') AS TEXT)
              )
        )
    );

-- name: ListVocabByFrequencyAsc :many
SELECT
    v.id,
    v.is_common,
    v.frequency_sort_key,
    v.jlpt_level
FROM vocab v
WHERE
    (
        CAST(sqlc.narg('common_only') AS INTEGER) IS NULL
        OR v.is_common = 1
    )
    AND (
        CAST(sqlc.narg('pos_mask') AS INTEGER) IS NULL
        OR (v.pos_mask & CAST(sqlc.narg('pos_mask') AS INTEGER)) != 0
    )
    AND (
        CAST(sqlc.narg('jlpt_mask') AS INTEGER) IS NULL
        OR (
            v.jlpt_level IS NOT NULL
            AND (CAST(sqlc.narg('jlpt_mask') AS INTEGER) & (1 << (v.jlpt_level - 1))) != 0
        )
    )
    AND (
        CAST(sqlc.narg('kanji_id') AS INTEGER) IS NULL
        OR EXISTS (
            SELECT 1
            FROM vocab_kanji vk
            WHERE vk.vocab_id = v.id
              AND vk.kanji_id = CAST(sqlc.narg('kanji_id') AS INTEGER)
        )
    )
    AND (
        CAST(sqlc.narg('tag_key') AS TEXT) IS NULL
        OR EXISTS (
            SELECT 1
            FROM lexicon_entry_tags t
            WHERE t.entry_id = v.id
              AND t.key = CAST(sqlc.narg('tag_key') AS TEXT)
              AND (
                  CAST(sqlc.narg('tag_value') AS TEXT) IS NULL
                  OR t.value = CAST(sqlc.narg('tag_value') AS TEXT)
              )
        )
    )
    AND (
        CAST(sqlc.narg('cursor_id') AS INTEGER) IS NULL
        OR v.is_common < CAST(sqlc.narg('cursor_is_common') AS INTEGER)
        OR (
            v.is_common = CAST(sqlc.narg('cursor_is_common') AS INTEGER)
            AND (
                v.frequency_sort_key > CAST(sqlc.narg('cursor_freq_key') AS INTEGER)
                OR (
                    v.frequency_sort_key = CAST(sqlc.narg('cursor_freq_key') AS INTEGER)
                    AND v.id > CAST(sqlc.narg('cursor_id') AS INTEGER)
                )
            )
        )
    )
ORDER BY v.is_common DESC, v.frequency_sort_key ASC, v.id ASC
LIMIT CAST(sqlc.arg('limit') AS INTEGER);

-- name: ListVocabByFrequencyDesc :many
SELECT
    v.id,
    v.is_common,
    v.frequency_sort_key,
    v.jlpt_level
FROM vocab v
WHERE
    (
        CAST(sqlc.narg('common_only') AS INTEGER) IS NULL
        OR v.is_common = 1
    )
    AND (
        CAST(sqlc.narg('pos_mask') AS INTEGER) IS NULL
        OR (v.pos_mask & CAST(sqlc.narg('pos_mask') AS INTEGER)) != 0
    )
    AND (
        CAST(sqlc.narg('jlpt_mask') AS INTEGER) IS NULL
        OR (
            v.jlpt_level IS NOT NULL
            AND (CAST(sqlc.narg('jlpt_mask') AS INTEGER) & (1 << (v.jlpt_level - 1))) != 0
        )
    )
    AND (
        CAST(sqlc.narg('kanji_id') AS INTEGER) IS NULL
        OR EXISTS (
            SELECT 1
            FROM vocab_kanji vk
            WHERE vk.vocab_id = v.id
              AND vk.kanji_id = CAST(sqlc.narg('kanji_id') AS INTEGER)
        )
    )
    AND (
        CAST(sqlc.narg('tag_key') AS TEXT) IS NULL
        OR EXISTS (
            SELECT 1
            FROM lexicon_entry_tags t
            WHERE t.entry_id = v.id
              AND t.key = CAST(sqlc.narg('tag_key') AS TEXT)
              AND (
                  CAST(sqlc.narg('tag_value') AS TEXT) IS NULL
                  OR t.value = CAST(sqlc.narg('tag_value') AS TEXT)
              )
        )
    )
    AND (
        CAST(sqlc.narg('cursor_id') AS INTEGER) IS NULL
        OR v.is_common < CAST(sqlc.narg('cursor_is_common') AS INTEGER)
        OR (
            v.is_common = CAST(sqlc.narg('cursor_is_common') AS INTEGER)
            AND (
                (v.frequency_rank IS NOT NULL) < CAST(sqlc.narg('cursor_has_freq') AS INTEGER)
                OR (
                    (v.frequency_rank IS NOT NULL) = CAST(sqlc.narg('cursor_has_freq') AS INTEGER)
                    AND (
                        (
                            v.frequency_rank IS NOT NULL
                            AND (
                                v.frequency_rank < CAST(sqlc.narg('cursor_freq_key') AS INTEGER)
                                OR (
                                    v.frequency_rank = CAST(sqlc.narg('cursor_freq_key') AS INTEGER)
                                    AND v.id > CAST(sqlc.narg('cursor_id') AS INTEGER)
                                )
                            )
                        )
                        OR (
                            v.frequency_rank IS NULL
                            AND v.id > CAST(sqlc.narg('cursor_id') AS INTEGER)
                        )
                    )
                )
            )
        )
    )
ORDER BY v.is_common DESC, (v.frequency_rank IS NOT NULL) DESC, v.frequency_rank DESC, v.id ASC
LIMIT CAST(sqlc.arg('limit') AS INTEGER);

-- name: ListVocabByJLPTDesc :many
SELECT
    v.id,
    v.is_common,
    v.frequency_sort_key,
    v.jlpt_level
FROM vocab v
WHERE
    (
        CAST(sqlc.narg('common_only') AS INTEGER) IS NULL
        OR v.is_common = 1
    )
    AND (
        CAST(sqlc.narg('pos_mask') AS INTEGER) IS NULL
        OR (v.pos_mask & CAST(sqlc.narg('pos_mask') AS INTEGER)) != 0
    )
    AND (
        CAST(sqlc.narg('jlpt_mask') AS INTEGER) IS NULL
        OR (
            v.jlpt_level IS NOT NULL
            AND (CAST(sqlc.narg('jlpt_mask') AS INTEGER) & (1 << (v.jlpt_level - 1))) != 0
        )
    )
    AND (
        CAST(sqlc.narg('kanji_id') AS INTEGER) IS NULL
        OR EXISTS (
            SELECT 1
            FROM vocab_kanji vk
            WHERE vk.vocab_id = v.id
              AND vk.kanji_id = CAST(sqlc.narg('kanji_id') AS INTEGER)
        )
    )
    AND (
        CAST(sqlc.narg('tag_key') AS TEXT) IS NULL
        OR EXISTS (
            SELECT 1
            FROM lexicon_entry_tags t
            WHERE t.entry_id = v.id
              AND t.key = CAST(sqlc.narg('tag_key') AS TEXT)
              AND (
                  CAST(sqlc.narg('tag_value') AS TEXT) IS NULL
                  OR t.value = CAST(sqlc.narg('tag_value') AS TEXT)
              )
        )
    )
    AND (
        CAST(sqlc.narg('cursor_id') AS INTEGER) IS NULL
        OR (v.jlpt_level IS NOT NULL) < CAST(sqlc.narg('cursor_has_jlpt') AS INTEGER)
        OR (
            (v.jlpt_level IS NOT NULL) = CAST(sqlc.narg('cursor_has_jlpt') AS INTEGER)
            AND (
                COALESCE(v.jlpt_level, 0) < CAST(sqlc.narg('cursor_jlpt') AS INTEGER)
                OR (
                    COALESCE(v.jlpt_level, 0) = CAST(sqlc.narg('cursor_jlpt') AS INTEGER)
                    AND (
                        v.is_common < CAST(sqlc.narg('cursor_is_common') AS INTEGER)
                        OR (
                            v.is_common = CAST(sqlc.narg('cursor_is_common') AS INTEGER)
                            AND (
                                v.frequency_sort_key > CAST(sqlc.narg('cursor_freq_key') AS INTEGER)
                                OR (
                                    v.frequency_sort_key = CAST(sqlc.narg('cursor_freq_key') AS INTEGER)
                                    AND v.id > CAST(sqlc.narg('cursor_id') AS INTEGER)
                                )
                            )
                        )
                    )
                )
            )
        )
    )
ORDER BY (v.jlpt_level IS NOT NULL) DESC, COALESCE(v.jlpt_level, 0) DESC, v.is_common DESC, v.frequency_sort_key ASC, v.id ASC
LIMIT CAST(sqlc.arg('limit') AS INTEGER);

-- name: ListVocabByJLPTAsc :many
SELECT
    v.id,
    v.is_common,
    v.frequency_sort_key,
    v.jlpt_level
FROM vocab v
WHERE
    (
        CAST(sqlc.narg('common_only') AS INTEGER) IS NULL
        OR v.is_common = 1
    )
    AND (
        CAST(sqlc.narg('pos_mask') AS INTEGER) IS NULL
        OR (v.pos_mask & CAST(sqlc.narg('pos_mask') AS INTEGER)) != 0
    )
    AND (
        CAST(sqlc.narg('jlpt_mask') AS INTEGER) IS NULL
        OR (
            v.jlpt_level IS NOT NULL
            AND (CAST(sqlc.narg('jlpt_mask') AS INTEGER) & (1 << (v.jlpt_level - 1))) != 0
        )
    )
    AND (
        CAST(sqlc.narg('kanji_id') AS INTEGER) IS NULL
        OR EXISTS (
            SELECT 1
            FROM vocab_kanji vk
            WHERE vk.vocab_id = v.id
              AND vk.kanji_id = CAST(sqlc.narg('kanji_id') AS INTEGER)
        )
    )
    AND (
        CAST(sqlc.narg('tag_key') AS TEXT) IS NULL
        OR EXISTS (
            SELECT 1
            FROM lexicon_entry_tags t
            WHERE t.entry_id = v.id
              AND t.key = CAST(sqlc.narg('tag_key') AS TEXT)
              AND (
                  CAST(sqlc.narg('tag_value') AS TEXT) IS NULL
                  OR t.value = CAST(sqlc.narg('tag_value') AS TEXT)
              )
        )
    )
    AND (
        CAST(sqlc.narg('cursor_id') AS INTEGER) IS NULL
        OR (v.jlpt_level IS NOT NULL) < CAST(sqlc.narg('cursor_has_jlpt') AS INTEGER)
        OR (
            (v.jlpt_level IS NOT NULL) = CAST(sqlc.narg('cursor_has_jlpt') AS INTEGER)
            AND (
                COALESCE(v.jlpt_level, 99) > CAST(sqlc.narg('cursor_jlpt') AS INTEGER)
                OR (
                    COALESCE(v.jlpt_level, 99) = CAST(sqlc.narg('cursor_jlpt') AS INTEGER)
                    AND (
                        v.is_common < CAST(sqlc.narg('cursor_is_common') AS INTEGER)
                        OR (
                            v.is_common = CAST(sqlc.narg('cursor_is_common') AS INTEGER)
                            AND (
                                v.frequency_sort_key > CAST(sqlc.narg('cursor_freq_key') AS INTEGER)
                                OR (
                                    v.frequency_sort_key = CAST(sqlc.narg('cursor_freq_key') AS INTEGER)
                                    AND v.id > CAST(sqlc.narg('cursor_id') AS INTEGER)
                                )
                            )
                        )
                    )
                )
            )
        )
    )
ORDER BY (v.jlpt_level IS NOT NULL) DESC, COALESCE(v.jlpt_level, 99) ASC, v.is_common DESC, v.frequency_sort_key ASC, v.id ASC
LIMIT CAST(sqlc.arg('limit') AS INTEGER);

-- name: ListVocabByIDAsc :many
SELECT
    v.id,
    le.public_id,
    v.is_common,
    v.frequency_sort_key,
    v.jlpt_level
FROM vocab v
JOIN lexicon_entries le ON le.id = v.id AND le.kind = v.kind
WHERE
    (
        CAST(sqlc.narg('common_only') AS INTEGER) IS NULL
        OR v.is_common = 1
    )
    AND (
        CAST(sqlc.narg('pos_mask') AS INTEGER) IS NULL
        OR (v.pos_mask & CAST(sqlc.narg('pos_mask') AS INTEGER)) != 0
    )
    AND (
        CAST(sqlc.narg('jlpt_mask') AS INTEGER) IS NULL
        OR (
            v.jlpt_level IS NOT NULL
            AND (CAST(sqlc.narg('jlpt_mask') AS INTEGER) & (1 << (v.jlpt_level - 1))) != 0
        )
    )
    AND (
        CAST(sqlc.narg('kanji_id') AS INTEGER) IS NULL
        OR EXISTS (
            SELECT 1
            FROM vocab_kanji vk
            WHERE vk.vocab_id = v.id
              AND vk.kanji_id = CAST(sqlc.narg('kanji_id') AS INTEGER)
        )
    )
    AND (
        CAST(sqlc.narg('tag_key') AS TEXT) IS NULL
        OR EXISTS (
            SELECT 1
            FROM lexicon_entry_tags t
            WHERE t.entry_id = v.id
              AND t.key = CAST(sqlc.narg('tag_key') AS TEXT)
              AND (
                  CAST(sqlc.narg('tag_value') AS TEXT) IS NULL
                  OR t.value = CAST(sqlc.narg('tag_value') AS TEXT)
              )
        )
    )
    AND (
        CAST(sqlc.narg('cursor_public_id') AS TEXT) IS NULL
        OR le.public_id > CAST(sqlc.narg('cursor_public_id') AS TEXT)
    )
ORDER BY le.public_id ASC
LIMIT CAST(sqlc.arg('limit') AS INTEGER);

-- name: ListVocabByIDDesc :many
SELECT
    v.id,
    le.public_id,
    v.is_common,
    v.frequency_sort_key,
    v.jlpt_level
FROM vocab v
JOIN lexicon_entries le ON le.id = v.id AND le.kind = v.kind
WHERE
    (
        CAST(sqlc.narg('common_only') AS INTEGER) IS NULL
        OR v.is_common = 1
    )
    AND (
        CAST(sqlc.narg('pos_mask') AS INTEGER) IS NULL
        OR (v.pos_mask & CAST(sqlc.narg('pos_mask') AS INTEGER)) != 0
    )
    AND (
        CAST(sqlc.narg('jlpt_mask') AS INTEGER) IS NULL
        OR (
            v.jlpt_level IS NOT NULL
            AND (CAST(sqlc.narg('jlpt_mask') AS INTEGER) & (1 << (v.jlpt_level - 1))) != 0
        )
    )
    AND (
        CAST(sqlc.narg('kanji_id') AS INTEGER) IS NULL
        OR EXISTS (
            SELECT 1
            FROM vocab_kanji vk
            WHERE vk.vocab_id = v.id
              AND vk.kanji_id = CAST(sqlc.narg('kanji_id') AS INTEGER)
        )
    )
    AND (
        CAST(sqlc.narg('tag_key') AS TEXT) IS NULL
        OR EXISTS (
            SELECT 1
            FROM lexicon_entry_tags t
            WHERE t.entry_id = v.id
              AND t.key = CAST(sqlc.narg('tag_key') AS TEXT)
              AND (
                  CAST(sqlc.narg('tag_value') AS TEXT) IS NULL
                  OR t.value = CAST(sqlc.narg('tag_value') AS TEXT)
              )
        )
    )
    AND (
        CAST(sqlc.narg('cursor_public_id') AS TEXT) IS NULL
        OR le.public_id < CAST(sqlc.narg('cursor_public_id') AS TEXT)
    )
ORDER BY le.public_id DESC
LIMIT CAST(sqlc.arg('limit') AS INTEGER);

-- name: CountSearchVocab :one
SELECT COUNT(*) AS total
FROM vocab v
JOIN vocab_fts ON vocab_fts.rowid = v.id
WHERE
    vocab_fts MATCH CAST(sqlc.arg('fts_query') AS TEXT)
    AND (
        CAST(sqlc.narg('common_only') AS INTEGER) IS NULL
        OR v.is_common = 1
    )
    AND (
        CAST(sqlc.narg('pos_mask') AS INTEGER) IS NULL
        OR (v.pos_mask & CAST(sqlc.narg('pos_mask') AS INTEGER)) != 0
    )
    AND (
        CAST(sqlc.narg('jlpt_mask') AS INTEGER) IS NULL
        OR (
            v.jlpt_level IS NOT NULL
            AND (CAST(sqlc.narg('jlpt_mask') AS INTEGER) & (1 << (v.jlpt_level - 1))) != 0
        )
    )
    AND (
        CAST(sqlc.narg('kanji_id') AS INTEGER) IS NULL
        OR EXISTS (
            SELECT 1
            FROM vocab_kanji vk
            WHERE vk.vocab_id = v.id
              AND vk.kanji_id = CAST(sqlc.narg('kanji_id') AS INTEGER)
        )
    )
    AND (
        CAST(sqlc.narg('tag_key') AS TEXT) IS NULL
        OR EXISTS (
            SELECT 1
            FROM lexicon_entry_tags t
            WHERE t.entry_id = v.id
              AND t.key = CAST(sqlc.narg('tag_key') AS TEXT)
              AND (
                  CAST(sqlc.narg('tag_value') AS TEXT) IS NULL
                  OR t.value = CAST(sqlc.narg('tag_value') AS TEXT)
              )
        )
    );

-- SearchVocabRelevance ranks FTS5 matches using only columns on vocab + bm25(vocab_fts)
-- (zero correlated EXISTS into senses/glosses across large FTS hit sets).
-- name: SearchVocabRelevance :many
WITH scored AS (
    SELECT
        v.id,
        CAST(CASE
            WHEN CAST(sqlc.arg('exact_text') AS TEXT) != ''
                 AND (
                     v.display_form = CAST(sqlc.arg('exact_text') AS TEXT)
                     OR v.primary_reading = CAST(sqlc.arg('exact_text') AS TEXT)
                 )
                THEN 0
            WHEN CAST(sqlc.arg('exact_kana') AS TEXT) != ''
                 AND v.primary_reading = CAST(sqlc.arg('exact_kana') AS TEXT)
                THEN 0
            WHEN CAST(sqlc.arg('exact_text') AS TEXT) != ''
                 AND (
                     substr(v.display_form, 1, length(CAST(sqlc.arg('exact_text') AS TEXT))) = CAST(sqlc.arg('exact_text') AS TEXT)
                     OR substr(v.primary_reading, 1, length(CAST(sqlc.arg('exact_text') AS TEXT))) = CAST(sqlc.arg('exact_text') AS TEXT)
                 )
                THEN 1
            WHEN CAST(sqlc.arg('exact_kana') AS TEXT) != ''
                 AND substr(v.primary_reading, 1, length(CAST(sqlc.arg('exact_kana') AS TEXT))) = CAST(sqlc.arg('exact_kana') AS TEXT)
                THEN 1
            ELSE 2
        END AS INTEGER) AS match_tier,
        v.is_common,
        v.frequency_sort_key,
        CAST(bm25(vocab_fts, 12.0, 2.0, 1.5, 10.0, 6.0, 8.0, 3.0, 1.0, 1.0, 1.5) AS REAL) AS bm25_score
    FROM vocab_fts
    JOIN vocab v ON v.id = vocab_fts.rowid
    WHERE
        vocab_fts MATCH CAST(sqlc.arg('fts_query') AS TEXT)
        AND (
            CAST(sqlc.narg('common_only') AS INTEGER) IS NULL
            OR v.is_common = 1
        )
        AND (
            CAST(sqlc.narg('pos_mask') AS INTEGER) IS NULL
            OR (v.pos_mask & CAST(sqlc.narg('pos_mask') AS INTEGER)) != 0
        )
        AND (
            CAST(sqlc.narg('jlpt_mask') AS INTEGER) IS NULL
            OR (
                v.jlpt_level IS NOT NULL
                AND (CAST(sqlc.narg('jlpt_mask') AS INTEGER) & (1 << (v.jlpt_level - 1))) != 0
            )
        )
        AND (
            CAST(sqlc.narg('kanji_id') AS INTEGER) IS NULL
            OR EXISTS (
                SELECT 1
                FROM vocab_kanji vk
                WHERE vk.vocab_id = v.id
                  AND vk.kanji_id = CAST(sqlc.narg('kanji_id') AS INTEGER)
            )
        )
        AND (
            CAST(sqlc.narg('tag_key') AS TEXT) IS NULL
            OR EXISTS (
                SELECT 1
                FROM lexicon_entry_tags t
                WHERE t.entry_id = v.id
                  AND t.key = CAST(sqlc.narg('tag_key') AS TEXT)
                  AND (
                      CAST(sqlc.narg('tag_value') AS TEXT) IS NULL
                      OR t.value = CAST(sqlc.narg('tag_value') AS TEXT)
                  )
            )
        )
)
SELECT
    s.id,
    s.match_tier,
    s.is_common,
    s.frequency_sort_key,
    s.bm25_score
FROM scored s
WHERE
    CAST(sqlc.narg('cursor_id') AS INTEGER) IS NULL
    OR s.match_tier > CAST(sqlc.narg('cursor_tier') AS INTEGER)
    OR (
        s.match_tier = CAST(sqlc.narg('cursor_tier') AS INTEGER)
        AND (
            s.is_common < CAST(sqlc.narg('cursor_is_common') AS INTEGER)
            OR (
                s.is_common = CAST(sqlc.narg('cursor_is_common') AS INTEGER)
                AND (
                    s.frequency_sort_key > CAST(sqlc.narg('cursor_freq_key') AS INTEGER)
                    OR (
                        s.frequency_sort_key = CAST(sqlc.narg('cursor_freq_key') AS INTEGER)
                        AND s.id > CAST(sqlc.narg('cursor_id') AS INTEGER)
                    )
                )
            )
        )
    )
ORDER BY s.match_tier ASC, s.is_common DESC, s.frequency_sort_key ASC, s.id ASC
LIMIT CAST(sqlc.arg('limit') AS INTEGER);

-- name: SearchVocabByFrequencyAsc :many
SELECT
    v.id,
    v.is_common,
    v.frequency_sort_key,
    v.jlpt_level
FROM vocab_fts
JOIN vocab v ON v.id = vocab_fts.rowid
WHERE
    vocab_fts MATCH CAST(sqlc.arg('fts_query') AS TEXT)
    AND (
        CAST(sqlc.narg('common_only') AS INTEGER) IS NULL
        OR v.is_common = 1
    )
    AND (
        CAST(sqlc.narg('pos_mask') AS INTEGER) IS NULL
        OR (v.pos_mask & CAST(sqlc.narg('pos_mask') AS INTEGER)) != 0
    )
    AND (
        CAST(sqlc.narg('jlpt_mask') AS INTEGER) IS NULL
        OR (
            v.jlpt_level IS NOT NULL
            AND (CAST(sqlc.narg('jlpt_mask') AS INTEGER) & (1 << (v.jlpt_level - 1))) != 0
        )
    )
    AND (
        CAST(sqlc.narg('kanji_id') AS INTEGER) IS NULL
        OR EXISTS (
            SELECT 1
            FROM vocab_kanji vk
            WHERE vk.vocab_id = v.id
              AND vk.kanji_id = CAST(sqlc.narg('kanji_id') AS INTEGER)
        )
    )
    AND (
        CAST(sqlc.narg('tag_key') AS TEXT) IS NULL
        OR EXISTS (
            SELECT 1
            FROM lexicon_entry_tags t
            WHERE t.entry_id = v.id
              AND t.key = CAST(sqlc.narg('tag_key') AS TEXT)
              AND (
                  CAST(sqlc.narg('tag_value') AS TEXT) IS NULL
                  OR t.value = CAST(sqlc.narg('tag_value') AS TEXT)
              )
        )
    )
    AND (
        CAST(sqlc.narg('cursor_id') AS INTEGER) IS NULL
        OR v.is_common < CAST(sqlc.narg('cursor_is_common') AS INTEGER)
        OR (
            v.is_common = CAST(sqlc.narg('cursor_is_common') AS INTEGER)
            AND (
                v.frequency_sort_key > CAST(sqlc.narg('cursor_freq_key') AS INTEGER)
                OR (
                    v.frequency_sort_key = CAST(sqlc.narg('cursor_freq_key') AS INTEGER)
                    AND v.id > CAST(sqlc.narg('cursor_id') AS INTEGER)
                )
            )
        )
    )
ORDER BY v.is_common DESC, v.frequency_sort_key ASC, v.id ASC
LIMIT CAST(sqlc.arg('limit') AS INTEGER);

-- name: SearchVocabByFrequencyDesc :many
SELECT
    v.id,
    v.is_common,
    v.frequency_sort_key,
    v.jlpt_level
FROM vocab_fts
JOIN vocab v ON v.id = vocab_fts.rowid
WHERE
    vocab_fts MATCH CAST(sqlc.arg('fts_query') AS TEXT)
    AND (
        CAST(sqlc.narg('common_only') AS INTEGER) IS NULL
        OR v.is_common = 1
    )
    AND (
        CAST(sqlc.narg('pos_mask') AS INTEGER) IS NULL
        OR (v.pos_mask & CAST(sqlc.narg('pos_mask') AS INTEGER)) != 0
    )
    AND (
        CAST(sqlc.narg('jlpt_mask') AS INTEGER) IS NULL
        OR (
            v.jlpt_level IS NOT NULL
            AND (CAST(sqlc.narg('jlpt_mask') AS INTEGER) & (1 << (v.jlpt_level - 1))) != 0
        )
    )
    AND (
        CAST(sqlc.narg('kanji_id') AS INTEGER) IS NULL
        OR EXISTS (
            SELECT 1
            FROM vocab_kanji vk
            WHERE vk.vocab_id = v.id
              AND vk.kanji_id = CAST(sqlc.narg('kanji_id') AS INTEGER)
        )
    )
    AND (
        CAST(sqlc.narg('tag_key') AS TEXT) IS NULL
        OR EXISTS (
            SELECT 1
            FROM lexicon_entry_tags t
            WHERE t.entry_id = v.id
              AND t.key = CAST(sqlc.narg('tag_key') AS TEXT)
              AND (
                  CAST(sqlc.narg('tag_value') AS TEXT) IS NULL
                  OR t.value = CAST(sqlc.narg('tag_value') AS TEXT)
              )
        )
    )
    AND (
        CAST(sqlc.narg('cursor_id') AS INTEGER) IS NULL
        OR v.is_common < CAST(sqlc.narg('cursor_is_common') AS INTEGER)
        OR (
            v.is_common = CAST(sqlc.narg('cursor_is_common') AS INTEGER)
            AND (
                (v.frequency_rank IS NOT NULL) < CAST(sqlc.narg('cursor_has_freq') AS INTEGER)
                OR (
                    (v.frequency_rank IS NOT NULL) = CAST(sqlc.narg('cursor_has_freq') AS INTEGER)
                    AND (
                        (
                            v.frequency_rank IS NOT NULL
                            AND (
                                v.frequency_rank < CAST(sqlc.narg('cursor_freq_key') AS INTEGER)
                                OR (
                                    v.frequency_rank = CAST(sqlc.narg('cursor_freq_key') AS INTEGER)
                                    AND v.id > CAST(sqlc.narg('cursor_id') AS INTEGER)
                                )
                            )
                        )
                        OR (
                            v.frequency_rank IS NULL
                            AND v.id > CAST(sqlc.narg('cursor_id') AS INTEGER)
                        )
                    )
                )
            )
        )
    )
ORDER BY v.is_common DESC, (v.frequency_rank IS NULL) ASC, v.frequency_rank DESC, v.id ASC
LIMIT CAST(sqlc.arg('limit') AS INTEGER);

-- name: SearchVocabByJLPTAsc :many
SELECT
    v.id,
    v.is_common,
    v.frequency_sort_key,
    v.jlpt_level
FROM vocab_fts
JOIN vocab v ON v.id = vocab_fts.rowid
WHERE
    vocab_fts MATCH CAST(sqlc.arg('fts_query') AS TEXT)
    AND (
        CAST(sqlc.narg('common_only') AS INTEGER) IS NULL
        OR v.is_common = 1
    )
    AND (
        CAST(sqlc.narg('pos_mask') AS INTEGER) IS NULL
        OR (v.pos_mask & CAST(sqlc.narg('pos_mask') AS INTEGER)) != 0
    )
    AND (
        CAST(sqlc.narg('jlpt_mask') AS INTEGER) IS NULL
        OR (
            v.jlpt_level IS NOT NULL
            AND (CAST(sqlc.narg('jlpt_mask') AS INTEGER) & (1 << (v.jlpt_level - 1))) != 0
        )
    )
    AND (
        CAST(sqlc.narg('kanji_id') AS INTEGER) IS NULL
        OR EXISTS (
            SELECT 1
            FROM vocab_kanji vk
            WHERE vk.vocab_id = v.id
              AND vk.kanji_id = CAST(sqlc.narg('kanji_id') AS INTEGER)
        )
    )
    AND (
        CAST(sqlc.narg('tag_key') AS TEXT) IS NULL
        OR EXISTS (
            SELECT 1
            FROM lexicon_entry_tags t
            WHERE t.entry_id = v.id
              AND t.key = CAST(sqlc.narg('tag_key') AS TEXT)
              AND (
                  CAST(sqlc.narg('tag_value') AS TEXT) IS NULL
                  OR t.value = CAST(sqlc.narg('tag_value') AS TEXT)
              )
        )
    )
    AND (
        CAST(sqlc.narg('cursor_id') AS INTEGER) IS NULL
        OR (v.jlpt_level IS NOT NULL) < CAST(sqlc.narg('cursor_has_jlpt') AS INTEGER)
        OR (
            (v.jlpt_level IS NOT NULL) = CAST(sqlc.narg('cursor_has_jlpt') AS INTEGER)
            AND (
                COALESCE(v.jlpt_level, 99) > CAST(sqlc.narg('cursor_jlpt') AS INTEGER)
                OR (
                    COALESCE(v.jlpt_level, 99) = CAST(sqlc.narg('cursor_jlpt') AS INTEGER)
                    AND (
                        v.is_common < CAST(sqlc.narg('cursor_is_common') AS INTEGER)
                        OR (
                            v.is_common = CAST(sqlc.narg('cursor_is_common') AS INTEGER)
                            AND (
                                v.frequency_sort_key > CAST(sqlc.narg('cursor_freq_key') AS INTEGER)
                                OR (
                                    v.frequency_sort_key = CAST(sqlc.narg('cursor_freq_key') AS INTEGER)
                                    AND v.id > CAST(sqlc.narg('cursor_id') AS INTEGER)
                                )
                            )
                        )
                    )
                )
            )
        )
    )
ORDER BY (v.jlpt_level IS NULL) ASC, v.jlpt_level ASC, v.is_common DESC, v.frequency_sort_key ASC, v.id ASC
LIMIT CAST(sqlc.arg('limit') AS INTEGER);

-- name: SearchVocabByJLPTDesc :many
SELECT
    v.id,
    v.is_common,
    v.frequency_sort_key,
    v.jlpt_level
FROM vocab_fts
JOIN vocab v ON v.id = vocab_fts.rowid
WHERE
    vocab_fts MATCH CAST(sqlc.arg('fts_query') AS TEXT)
    AND (
        CAST(sqlc.narg('common_only') AS INTEGER) IS NULL
        OR v.is_common = 1
    )
    AND (
        CAST(sqlc.narg('pos_mask') AS INTEGER) IS NULL
        OR (v.pos_mask & CAST(sqlc.narg('pos_mask') AS INTEGER)) != 0
    )
    AND (
        CAST(sqlc.narg('jlpt_mask') AS INTEGER) IS NULL
        OR (
            v.jlpt_level IS NOT NULL
            AND (CAST(sqlc.narg('jlpt_mask') AS INTEGER) & (1 << (v.jlpt_level - 1))) != 0
        )
    )
    AND (
        CAST(sqlc.narg('kanji_id') AS INTEGER) IS NULL
        OR EXISTS (
            SELECT 1
            FROM vocab_kanji vk
            WHERE vk.vocab_id = v.id
              AND vk.kanji_id = CAST(sqlc.narg('kanji_id') AS INTEGER)
        )
    )
    AND (
        CAST(sqlc.narg('tag_key') AS TEXT) IS NULL
        OR EXISTS (
            SELECT 1
            FROM lexicon_entry_tags t
            WHERE t.entry_id = v.id
              AND t.key = CAST(sqlc.narg('tag_key') AS TEXT)
              AND (
                  CAST(sqlc.narg('tag_value') AS TEXT) IS NULL
                  OR t.value = CAST(sqlc.narg('tag_value') AS TEXT)
              )
        )
    )
    AND (
        CAST(sqlc.narg('cursor_id') AS INTEGER) IS NULL
        OR (v.jlpt_level IS NOT NULL) < CAST(sqlc.narg('cursor_has_jlpt') AS INTEGER)
        OR (
            (v.jlpt_level IS NOT NULL) = CAST(sqlc.narg('cursor_has_jlpt') AS INTEGER)
            AND (
                COALESCE(v.jlpt_level, 0) < CAST(sqlc.narg('cursor_jlpt') AS INTEGER)
                OR (
                    COALESCE(v.jlpt_level, 0) = CAST(sqlc.narg('cursor_jlpt') AS INTEGER)
                    AND (
                        v.is_common < CAST(sqlc.narg('cursor_is_common') AS INTEGER)
                        OR (
                            v.is_common = CAST(sqlc.narg('cursor_is_common') AS INTEGER)
                            AND (
                                v.frequency_sort_key > CAST(sqlc.narg('cursor_freq_key') AS INTEGER)
                                OR (
                                    v.frequency_sort_key = CAST(sqlc.narg('cursor_freq_key') AS INTEGER)
                                    AND v.id > CAST(sqlc.narg('cursor_id') AS INTEGER)
                                )
                            )
                        )
                    )
                )
            )
        )
    )
ORDER BY (v.jlpt_level IS NULL) ASC, v.jlpt_level DESC, v.is_common DESC, v.frequency_sort_key ASC, v.id ASC
LIMIT CAST(sqlc.arg('limit') AS INTEGER);

-- name: SearchVocabByIDAsc :many
SELECT
    v.id,
    le.public_id,
    v.is_common,
    v.frequency_sort_key
FROM vocab_fts
JOIN vocab v ON v.id = vocab_fts.rowid
JOIN lexicon_entries le ON le.id = v.id
WHERE
    vocab_fts MATCH CAST(sqlc.arg('fts_query') AS TEXT)
    AND (
        CAST(sqlc.narg('common_only') AS INTEGER) IS NULL
        OR v.is_common = 1
    )
    AND (
        CAST(sqlc.narg('pos_mask') AS INTEGER) IS NULL
        OR (v.pos_mask & CAST(sqlc.narg('pos_mask') AS INTEGER)) != 0
    )
    AND (
        CAST(sqlc.narg('jlpt_mask') AS INTEGER) IS NULL
        OR (
            v.jlpt_level IS NOT NULL
            AND (CAST(sqlc.narg('jlpt_mask') AS INTEGER) & (1 << (v.jlpt_level - 1))) != 0
        )
    )
    AND (
        CAST(sqlc.narg('kanji_id') AS INTEGER) IS NULL
        OR EXISTS (
            SELECT 1
            FROM vocab_kanji vk
            WHERE vk.vocab_id = v.id
              AND vk.kanji_id = CAST(sqlc.narg('kanji_id') AS INTEGER)
        )
    )
    AND (
        CAST(sqlc.narg('tag_key') AS TEXT) IS NULL
        OR EXISTS (
            SELECT 1
            FROM lexicon_entry_tags t
            WHERE t.entry_id = v.id
              AND t.key = CAST(sqlc.narg('tag_key') AS TEXT)
              AND (
                  CAST(sqlc.narg('tag_value') AS TEXT) IS NULL
                  OR t.value = CAST(sqlc.narg('tag_value') AS TEXT)
              )
        )
    )
    AND (
        CAST(sqlc.narg('cursor_public_id') AS TEXT) IS NULL
        OR le.public_id > CAST(sqlc.narg('cursor_public_id') AS TEXT)
    )
ORDER BY le.public_id ASC
LIMIT CAST(sqlc.arg('limit') AS INTEGER);

-- name: SearchVocabByIDDesc :many
SELECT
    v.id,
    le.public_id,
    v.is_common,
    v.frequency_sort_key
FROM vocab_fts
JOIN vocab v ON v.id = vocab_fts.rowid
JOIN lexicon_entries le ON le.id = v.id
WHERE
    vocab_fts MATCH CAST(sqlc.arg('fts_query') AS TEXT)
    AND (
        CAST(sqlc.narg('common_only') AS INTEGER) IS NULL
        OR v.is_common = 1
    )
    AND (
        CAST(sqlc.narg('pos_mask') AS INTEGER) IS NULL
        OR (v.pos_mask & CAST(sqlc.narg('pos_mask') AS INTEGER)) != 0
    )
    AND (
        CAST(sqlc.narg('jlpt_mask') AS INTEGER) IS NULL
        OR (
            v.jlpt_level IS NOT NULL
            AND (CAST(sqlc.narg('jlpt_mask') AS INTEGER) & (1 << (v.jlpt_level - 1))) != 0
        )
    )
    AND (
        CAST(sqlc.narg('kanji_id') AS INTEGER) IS NULL
        OR EXISTS (
            SELECT 1
            FROM vocab_kanji vk
            WHERE vk.vocab_id = v.id
              AND vk.kanji_id = CAST(sqlc.narg('kanji_id') AS INTEGER)
        )
    )
    AND (
        CAST(sqlc.narg('tag_key') AS TEXT) IS NULL
        OR EXISTS (
            SELECT 1
            FROM lexicon_entry_tags t
            WHERE t.entry_id = v.id
              AND t.key = CAST(sqlc.narg('tag_key') AS TEXT)
              AND (
                  CAST(sqlc.narg('tag_value') AS TEXT) IS NULL
                  OR t.value = CAST(sqlc.narg('tag_value') AS TEXT)
              )
        )
    )
    AND (
        CAST(sqlc.narg('cursor_public_id') AS TEXT) IS NULL
        OR le.public_id < CAST(sqlc.narg('cursor_public_id') AS TEXT)
    )
ORDER BY le.public_id DESC
LIMIT CAST(sqlc.arg('limit') AS INTEGER);

-- name: FindExactVocabIDsByForm :many
SELECT vf.vocab_id
FROM vocab_forms vf
JOIN vocab v ON v.id = vf.vocab_id
WHERE vf.form = sqlc.arg('form')
  AND vf.is_search_only = 0
ORDER BY v.is_common DESC, v.frequency_sort_key ASC, v.id ASC
LIMIT CAST(sqlc.arg('limit') AS INTEGER);

-- name: FindExactVocabIDsByReading :many
SELECT vr.vocab_id
FROM vocab_readings vr
JOIN vocab v ON v.id = vr.vocab_id
WHERE vr.reading = sqlc.arg('reading')
  AND vr.is_search_only = 0
ORDER BY v.is_common DESC, v.frequency_sort_key ASC, v.id ASC
LIMIT CAST(sqlc.arg('limit') AS INTEGER);

-- name: FindExactVocabIDsByGloss :many
SELECT DISTINCT vs.vocab_id
FROM vocab_sense_glosses vsg
JOIN vocab_senses vs ON vs.id = vsg.sense_id
JOIN vocab v ON v.id = vs.vocab_id
WHERE vsg.gloss_norm = sqlc.arg('gloss_norm')
ORDER BY v.is_common DESC, v.frequency_sort_key ASC, v.id ASC
LIMIT CAST(sqlc.arg('limit') AS INTEGER);

-- =============================================================================
-- Furigana & Per-Kanji Reading Alignments
-- =============================================================================

-- name: DeleteVocabFuriganaByVocabID :execrows
DELETE FROM vocab_furigana
WHERE vocab_id = sqlc.arg('vocab_id');

-- name: UpsertVocabFurigana :exec
INSERT INTO vocab_furigana (
    vocab_id,
    form_id,
    reading_id,
    segments_json,
    source,
    is_irregular
)
VALUES (
    sqlc.arg('vocab_id'),
    sqlc.arg('form_id'),
    sqlc.arg('reading_id'),
    sqlc.arg('segments_json'),
    sqlc.arg('source'),
    sqlc.arg('is_irregular')
)
ON CONFLICT (vocab_id, form_id, reading_id) DO UPDATE SET
    segments_json = excluded.segments_json,
    source = excluded.source,
    is_irregular = excluded.is_irregular;

-- name: InsertVocabKanjiReading :exec
INSERT INTO vocab_kanji_readings (
    vocab_id,
    form_id,
    reading_id,
    kanji_id,
    char_index,
    reading_kana,
    reading_norm,
    okurigana,
    reading_type,
    is_irregular,
    in_primary_pair,
    source
)
VALUES (
    sqlc.arg('vocab_id'),
    sqlc.arg('form_id'),
    sqlc.arg('reading_id'),
    sqlc.arg('kanji_id'),
    sqlc.arg('char_index'),
    sqlc.arg('reading_kana'),
    sqlc.arg('reading_norm'),
    sqlc.arg('okurigana'),
    sqlc.narg('reading_type'),
    sqlc.arg('is_irregular'),
    sqlc.arg('in_primary_pair'),
    sqlc.arg('source')
);

-- name: CountVocabFuriganaTotal :one
SELECT COUNT(*) AS total
FROM vocab_furigana;

-- name: ListVocabIDsWithKanjiPage :many
SELECT DISTINCT vk.vocab_id
FROM vocab_kanji vk
WHERE vk.vocab_id > CAST(sqlc.arg('after_vocab_id') AS INTEGER)
ORDER BY vk.vocab_id ASC
LIMIT CAST(sqlc.arg('limit') AS INTEGER);

-- name: ListVocabAlignmentPairsByVocabIDs :many
SELECT
    vf.vocab_id,
    vf.id AS form_id,
    vf.form,
    vr.id AS reading_id,
    vr.reading,
    CAST(CASE WHEN vf.is_primary = 1 AND vr.is_primary = 1 THEN 1 ELSE 0 END AS INTEGER) AS in_primary_pair
FROM vocab_forms vf
JOIN vocab_readings vr
  ON vr.vocab_id = vf.vocab_id
 AND vr.is_search_only = 0
 AND vr.no_kanji = 0
WHERE vf.vocab_id IN (sqlc.slice('vocab_ids'))
  AND vf.is_search_only = 0
  AND (
      NOT EXISTS (
          SELECT 1
          FROM vocab_reading_restrictions vrr
          WHERE vrr.vocab_id = vr.vocab_id
            AND vrr.reading_id = vr.id
      )
      OR EXISTS (
          SELECT 1
          FROM vocab_reading_restrictions vrr
          WHERE vrr.vocab_id = vr.vocab_id
            AND vrr.reading_id = vr.id
            AND vrr.form_id = vf.id
      )
  )
ORDER BY vf.vocab_id ASC, vf.sort_order ASC, vr.sort_order ASC, vf.id ASC, vr.id ASC;

-- name: ListVocabFuriganaByVocabIDs :many
SELECT
    vocab_id,
    form_id,
    reading_id,
    segments_json,
    source,
    is_irregular
FROM vocab_furigana
WHERE vocab_id IN (sqlc.slice('vocab_ids'))
ORDER BY vocab_id ASC, form_id ASC, reading_id ASC;

-- name: ListVocabKanjiReadingsByVocabIDs :many
SELECT
    vkr.vocab_id,
    vkr.form_id,
    vkr.reading_id,
    vkr.kanji_id,
    kle.public_id AS kanji_public_id,
    k.character AS kanji_character,
    vkr.char_index,
    vkr.reading_kana,
    vkr.reading_norm,
    vkr.okurigana,
    vkr.reading_type,
    vkr.is_irregular,
    vkr.in_primary_pair,
    vkr.source
FROM vocab_kanji_readings vkr
JOIN kanji k ON k.id = vkr.kanji_id
JOIN lexicon_entries kle ON kle.id = k.id AND kle.kind = 'kanji'
WHERE vkr.vocab_id IN (sqlc.slice('vocab_ids'))
ORDER BY vkr.vocab_id ASC, vkr.in_primary_pair DESC, vkr.char_index ASC, vkr.form_id ASC, vkr.reading_id ASC;

-- =============================================================================
-- Smart Vocab Suggestions (scope = 'all', reusable on standalone Kanji pages)
-- =============================================================================

-- name: CountKanjiVocabSuggestions :one
SELECT COUNT(*) AS total
FROM vocab_kanji vk
JOIN vocab v ON v.id = vk.vocab_id
WHERE vk.kanji_id = CAST(sqlc.arg('kanji_id') AS INTEGER)
  AND vk.in_primary_form = 1
  AND (
      CAST(sqlc.narg('include_usually_kana') AS INTEGER) = 1
      OR v.usually_kana = 0
  )
  AND (
      CAST(sqlc.narg('irregular_only') AS INTEGER) IS NULL
      OR CAST(sqlc.narg('irregular_only') AS INTEGER) = 0
      OR EXISTS (
          SELECT 1
          FROM vocab_kanji_readings vkr
          WHERE vkr.kanji_id = CAST(sqlc.arg('kanji_id') AS INTEGER)
            AND vkr.vocab_id = v.id
            AND vkr.in_primary_pair = 1
            AND vkr.is_irregular = 1
      )
  )
  AND (
      CAST(sqlc.narg('reading_norm') AS TEXT) IS NULL
      OR CAST(sqlc.narg('reading_norm') AS TEXT) = ''
      OR EXISTS (
          SELECT 1
          FROM vocab_kanji_readings vkr
          WHERE vkr.kanji_id = CAST(sqlc.arg('kanji_id') AS INTEGER)
            AND vkr.vocab_id = v.id
            AND vkr.in_primary_pair = 1
            AND vkr.reading_norm = CAST(sqlc.narg('reading_norm') AS TEXT)
            AND (
                CAST(sqlc.narg('okurigana') AS TEXT) IS NULL
                OR vkr.okurigana = CAST(sqlc.narg('okurigana') AS TEXT)
            )
      )
  );

-- name: ListKanjiVocabSuggestions :many
SELECT
    v.id,
    v.is_common,
    v.frequency_sort_key,
    v.usually_kana
FROM vocab_kanji vk
JOIN vocab v ON v.id = vk.vocab_id
WHERE vk.kanji_id = CAST(sqlc.arg('kanji_id') AS INTEGER)
  AND vk.in_primary_form = 1
  AND (
      CAST(sqlc.narg('include_usually_kana') AS INTEGER) = 1
      OR v.usually_kana = 0
  )
  AND (
      CAST(sqlc.narg('irregular_only') AS INTEGER) IS NULL
      OR CAST(sqlc.narg('irregular_only') AS INTEGER) = 0
      OR EXISTS (
          SELECT 1
          FROM vocab_kanji_readings vkr
          WHERE vkr.kanji_id = CAST(sqlc.arg('kanji_id') AS INTEGER)
            AND vkr.vocab_id = v.id
            AND vkr.in_primary_pair = 1
            AND vkr.is_irregular = 1
      )
  )
  AND (
      CAST(sqlc.narg('reading_norm') AS TEXT) IS NULL
      OR CAST(sqlc.narg('reading_norm') AS TEXT) = ''
      OR EXISTS (
          SELECT 1
          FROM vocab_kanji_readings vkr
          WHERE vkr.kanji_id = CAST(sqlc.arg('kanji_id') AS INTEGER)
            AND vkr.vocab_id = v.id
            AND vkr.in_primary_pair = 1
            AND vkr.reading_norm = CAST(sqlc.narg('reading_norm') AS TEXT)
            AND (
                CAST(sqlc.narg('okurigana') AS TEXT) IS NULL
                OR vkr.okurigana = CAST(sqlc.narg('okurigana') AS TEXT)
            )
      )
  )
  AND (
      CAST(sqlc.narg('cursor_id') AS INTEGER) IS NULL
      OR v.is_common < CAST(sqlc.narg('cursor_is_common') AS INTEGER)
      OR (
          v.is_common = CAST(sqlc.narg('cursor_is_common') AS INTEGER)
          AND (
              v.frequency_sort_key > CAST(sqlc.narg('cursor_freq_key') AS INTEGER)
              OR (
                  v.frequency_sort_key = CAST(sqlc.narg('cursor_freq_key') AS INTEGER)
                  AND v.id > CAST(sqlc.narg('cursor_id') AS INTEGER)
              )
          )
      )
  )
ORDER BY v.is_common DESC, v.frequency_sort_key ASC, v.id ASC
LIMIT CAST(sqlc.arg('limit') AS INTEGER);

-- name: CountSearchKanjiVocabSuggestions :one
SELECT COUNT(*) AS total
FROM vocab_fts
JOIN vocab v ON v.id = vocab_fts.rowid
JOIN vocab_kanji vk ON vk.vocab_id = v.id
WHERE vocab_fts MATCH CAST(sqlc.arg('fts_query') AS TEXT)
  AND vk.kanji_id = CAST(sqlc.arg('kanji_id') AS INTEGER)
  AND vk.in_primary_form = 1
  AND (
      CAST(sqlc.narg('include_usually_kana') AS INTEGER) = 1
      OR v.usually_kana = 0
  )
  AND (
      CAST(sqlc.narg('irregular_only') AS INTEGER) IS NULL
      OR CAST(sqlc.narg('irregular_only') AS INTEGER) = 0
      OR EXISTS (
          SELECT 1
          FROM vocab_kanji_readings vkr
          WHERE vkr.kanji_id = CAST(sqlc.arg('kanji_id') AS INTEGER)
            AND vkr.vocab_id = v.id
            AND vkr.in_primary_pair = 1
            AND vkr.is_irregular = 1
      )
  )
  AND (
      CAST(sqlc.narg('reading_norm') AS TEXT) IS NULL
      OR CAST(sqlc.narg('reading_norm') AS TEXT) = ''
      OR EXISTS (
          SELECT 1
          FROM vocab_kanji_readings vkr
          WHERE vkr.kanji_id = CAST(sqlc.arg('kanji_id') AS INTEGER)
            AND vkr.vocab_id = v.id
            AND vkr.in_primary_pair = 1
            AND vkr.reading_norm = CAST(sqlc.narg('reading_norm') AS TEXT)
            AND (
                CAST(sqlc.narg('okurigana') AS TEXT) IS NULL
                OR vkr.okurigana = CAST(sqlc.narg('okurigana') AS TEXT)
            )
      )
  );

-- name: SearchKanjiVocabSuggestions :many
SELECT
    v.id,
    v.is_common,
    v.frequency_sort_key,
    v.usually_kana
FROM vocab_fts
JOIN vocab v ON v.id = vocab_fts.rowid
JOIN vocab_kanji vk ON vk.vocab_id = v.id
WHERE vocab_fts MATCH CAST(sqlc.arg('fts_query') AS TEXT)
  AND vk.kanji_id = CAST(sqlc.arg('kanji_id') AS INTEGER)
  AND vk.in_primary_form = 1
  AND (
      CAST(sqlc.narg('include_usually_kana') AS INTEGER) = 1
      OR v.usually_kana = 0
  )
  AND (
      CAST(sqlc.narg('irregular_only') AS INTEGER) IS NULL
      OR CAST(sqlc.narg('irregular_only') AS INTEGER) = 0
      OR EXISTS (
          SELECT 1
          FROM vocab_kanji_readings vkr
          WHERE vkr.kanji_id = CAST(sqlc.arg('kanji_id') AS INTEGER)
            AND vkr.vocab_id = v.id
            AND vkr.in_primary_pair = 1
            AND vkr.is_irregular = 1
      )
  )
  AND (
      CAST(sqlc.narg('reading_norm') AS TEXT) IS NULL
      OR CAST(sqlc.narg('reading_norm') AS TEXT) = ''
      OR EXISTS (
          SELECT 1
          FROM vocab_kanji_readings vkr
          WHERE vkr.kanji_id = CAST(sqlc.arg('kanji_id') AS INTEGER)
            AND vkr.vocab_id = v.id
            AND vkr.in_primary_pair = 1
            AND vkr.reading_norm = CAST(sqlc.narg('reading_norm') AS TEXT)
            AND (
                CAST(sqlc.narg('okurigana') AS TEXT) IS NULL
                OR vkr.okurigana = CAST(sqlc.narg('okurigana') AS TEXT)
            )
      )
  )
  AND (
      CAST(sqlc.narg('cursor_id') AS INTEGER) IS NULL
      OR v.is_common < CAST(sqlc.narg('cursor_is_common') AS INTEGER)
      OR (
          v.is_common = CAST(sqlc.narg('cursor_is_common') AS INTEGER)
          AND (
              v.frequency_sort_key > CAST(sqlc.narg('cursor_freq_key') AS INTEGER)
              OR (
                  v.frequency_sort_key = CAST(sqlc.narg('cursor_freq_key') AS INTEGER)
                  AND v.id > CAST(sqlc.narg('cursor_id') AS INTEGER)
              )
          )
      )
  )
ORDER BY v.is_common DESC, v.frequency_sort_key ASC, v.id ASC
LIMIT CAST(sqlc.arg('limit') AS INTEGER);

-- name: ListKanjiVocabReadingCounts :many
SELECT
    vkr.reading_norm,
    vkr.okurigana,
    vkr.is_irregular,
    COUNT(DISTINCT v.id) AS vocab_count
FROM vocab_kanji vk
JOIN vocab v ON v.id = vk.vocab_id
JOIN vocab_kanji_readings vkr
  ON vkr.kanji_id = vk.kanji_id
 AND vkr.vocab_id = v.id
 AND vkr.in_primary_pair = 1
WHERE vk.kanji_id = CAST(sqlc.arg('kanji_id') AS INTEGER)
  AND vk.in_primary_form = 1
  AND (
      CAST(sqlc.narg('include_usually_kana') AS INTEGER) = 1
      OR v.usually_kana = 0
  )
GROUP BY vkr.reading_norm, vkr.okurigana, vkr.is_irregular
ORDER BY vkr.is_irregular ASC, vocab_count DESC, vkr.reading_norm ASC, vkr.okurigana ASC;

-- name: ListVocabByDisplayForms :many
SELECT id, display_form, primary_reading
FROM vocab
WHERE display_form IN (sqlc.slice('display_forms'))
ORDER BY id ASC;
