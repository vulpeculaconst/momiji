-- +goose Up
CREATE VIRTUAL TABLE IF NOT EXISTS kanji_fts USING fts5(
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
    tags,
    tokenize='unicode61 remove_diacritics 2'
);

CREATE VIRTUAL TABLE IF NOT EXISTS radicals_fts USING fts5(
    character,
    slug,
    names,
    japanese_name,
    japanese_name_romaji,
    mnemonics,
    tags,
    tokenize='unicode61 remove_diacritics 2'
);

-- +goose Down
DROP TABLE IF EXISTS radicals_fts;
DROP TABLE IF EXISTS kanji_fts;
