-- name: InsertKanjiFTS :exec
INSERT INTO kanji_fts (
    rowid,
    character,
    meanings_primary,
    meanings_secondary,
    on_kana,
    on_romaji,
    kun_kana,
    kun_romaji,
    nanori_kana,
    nanori_romaji,
    mnemonics,
    etymology,
    tags
)
VALUES (
    CAST(sqlc.arg('rowid') AS INTEGER),
    CAST(sqlc.arg('character') AS TEXT),
    CAST(sqlc.arg('meanings_primary') AS TEXT),
    CAST(sqlc.arg('meanings_secondary') AS TEXT),
    CAST(sqlc.arg('on_kana') AS TEXT),
    CAST(sqlc.arg('on_romaji') AS TEXT),
    CAST(sqlc.arg('kun_kana') AS TEXT),
    CAST(sqlc.arg('kun_romaji') AS TEXT),
    CAST(sqlc.arg('nanori_kana') AS TEXT),
    CAST(sqlc.arg('nanori_romaji') AS TEXT),
    CAST(sqlc.arg('mnemonics') AS TEXT),
    CAST(sqlc.arg('etymology') AS TEXT),
    CAST(sqlc.arg('tags') AS TEXT)
);

-- name: DeleteKanjiFTS :execrows
DELETE FROM kanji_fts
WHERE rowid = CAST(sqlc.arg('rowid') AS INTEGER);

-- name: InsertRadicalFTS :exec
INSERT INTO radicals_fts (
    rowid,
    character,
    slug,
    names,
    japanese_name,
    japanese_name_romaji,
    mnemonics,
    tags
)
VALUES (
    CAST(sqlc.arg('rowid') AS INTEGER),
    CAST(sqlc.arg('character') AS TEXT),
    CAST(sqlc.arg('slug') AS TEXT),
    CAST(sqlc.arg('names') AS TEXT),
    CAST(sqlc.arg('japanese_name') AS TEXT),
    CAST(sqlc.arg('japanese_name_romaji') AS TEXT),
    CAST(sqlc.arg('mnemonics') AS TEXT),
    CAST(sqlc.arg('tags') AS TEXT)
);

-- name: DeleteRadicalFTS :execrows
DELETE FROM radicals_fts
WHERE rowid = CAST(sqlc.arg('rowid') AS INTEGER);

-- name: CountKanjiFTS :one
SELECT COUNT(*) AS total
FROM kanji_fts;

-- name: CountRadicalsFTS :one
SELECT COUNT(*) AS total
FROM radicals_fts;

-- name: ListAllKanjiIDs :many
SELECT id
FROM kanji
ORDER BY id ASC;

-- name: ListAllRadicalIDs :many
SELECT id
FROM radicals
ORDER BY id ASC;

-- name: ListKanjiCoreByIDs :many
SELECT id, character
FROM kanji
WHERE id IN (sqlc.slice('kanji_ids'))
ORDER BY id ASC;

-- name: ListKanjiTranslationsByKanjiIDs :many
SELECT kanji_id, locale, meaning_mnemonic, reading_mnemonic, etymology_note
FROM kanji_translations
WHERE kanji_id IN (sqlc.slice('kanji_ids'))
ORDER BY kanji_id ASC, locale ASC;

-- name: ListRadicalsCoreByIDs :many
SELECT id, slug, character, japanese_name
FROM radicals
WHERE id IN (sqlc.slice('radical_ids'))
ORDER BY id ASC;
