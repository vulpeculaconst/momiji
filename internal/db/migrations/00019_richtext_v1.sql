-- +goose NO TRANSACTION
-- +goose Up
PRAGMA foreign_keys = OFF;
BEGIN IMMEDIATE;

-- =============================================================================
-- 1. Collect all distinct non-empty prose strings and convert plain text to
--    canonical RichDoc v1 JSON (preserving values already in RichDoc v1 shape).
-- =============================================================================

CREATE TEMP TABLE _rt_up_src (
    id INTEGER PRIMARY KEY,
    raw TEXT NOT NULL UNIQUE
);

INSERT OR IGNORE INTO _rt_up_src (raw)
SELECT description FROM collections WHERE description != ''
UNION
SELECT note FROM collection_items WHERE note != ''
UNION
SELECT meaning_mnemonic FROM collection_item_overlay_translations WHERE meaning_mnemonic != ''
UNION
SELECT reading_mnemonic FROM collection_item_overlay_translations WHERE reading_mnemonic != ''
UNION
SELECT meaning_mnemonic FROM user_overlays WHERE meaning_mnemonic != ''
UNION
SELECT reading_mnemonic FROM user_overlays WHERE reading_mnemonic != ''
UNION
SELECT personal_note FROM user_overlays WHERE personal_note != ''
UNION
SELECT meaning_mnemonic FROM vocab_translations WHERE meaning_mnemonic != ''
UNION
SELECT reading_mnemonic FROM vocab_translations WHERE reading_mnemonic != ''
UNION
SELECT usage_note FROM vocab_translations WHERE usage_note != ''
UNION
SELECT meaning_mnemonic FROM kanji_translations WHERE meaning_mnemonic != ''
UNION
SELECT reading_mnemonic FROM kanji_translations WHERE reading_mnemonic != ''
UNION
SELECT etymology_note FROM kanji_translations WHERE etymology_note != ''
UNION
SELECT mnemonic FROM radical_translations WHERE mnemonic != '';

CREATE TEMP TABLE _rt_up_map (
    raw TEXT PRIMARY KEY,
    converted TEXT NOT NULL
);

INSERT INTO _rt_up_map (raw, converted)
SELECT raw, raw
FROM _rt_up_src
WHERE CASE
    WHEN json_valid(raw) THEN
        CASE
            WHEN json_type(raw) = 'object'
                 AND json_extract(raw, '$.version') = 1
                 AND json_extract(raw, '$.type') = 'doc'
            THEN 1 ELSE 0
        END
    ELSE 0
END = 1;

INSERT INTO _rt_up_map (raw, converted)
SELECT raw, ''
FROM _rt_up_src s
WHERE NOT EXISTS (SELECT 1 FROM _rt_up_map m WHERE m.raw = s.raw)
  AND trim(
      replace(
          replace(
              replace(s.raw, char(13) || char(10), char(10)),
              char(13), char(10)
          ),
          char(9), ' '
      ),
      ' ' || char(10)
  ) = '';

CREATE TEMP TABLE _rt_up_inlines (
    id INTEGER NOT NULL,
    para_id INTEGER NOT NULL,
    line_idx INTEGER NOT NULL,
    sub_idx INTEGER NOT NULL,
    node_json TEXT NOT NULL,
    PRIMARY KEY (id, para_id, line_idx, sub_idx)
) WITHOUT ROWID;

CREATE TEMP TABLE _rt_up_paragraphs (
    id INTEGER NOT NULL,
    para_id INTEGER NOT NULL,
    para_json TEXT NOT NULL,
    PRIMARY KEY (id, para_id)
) WITHOUT ROWID;

WITH RECURSIVE
    to_convert(id, raw, norm) AS (
        SELECT
            s.id,
            s.raw,
            trim(
                replace(
                    replace(
                        replace(s.raw, char(13) || char(10), char(10)),
                        char(13), char(10)
                    ),
                    char(9), ' '
                ),
                ' ' || char(10)
            )
        FROM _rt_up_src s
        LEFT JOIN _rt_up_map m ON m.raw = s.raw
        WHERE m.raw IS NULL
    ),
    lines(id, line_no, line, rest) AS (
        SELECT
            tc.id,
            0,
            CASE
                WHEN instr(tc.norm, char(10)) > 0
                THEN substr(tc.norm, 1, instr(tc.norm, char(10)) - 1)
                ELSE tc.norm
            END,
            CASE
                WHEN instr(tc.norm, char(10)) > 0
                THEN substr(tc.norm, instr(tc.norm, char(10)) + 1)
                ELSE NULL
            END
        FROM to_convert tc
        WHERE tc.norm != ''
        UNION ALL
        SELECT
            l.id,
            l.line_no + 1,
            CASE
                WHEN instr(l.rest, char(10)) > 0
                THEN substr(l.rest, 1, instr(l.rest, char(10)) - 1)
                ELSE l.rest
            END,
            CASE
                WHEN instr(l.rest, char(10)) > 0
                THEN substr(l.rest, instr(l.rest, char(10)) + 1)
                ELSE NULL
            END
        FROM lines l
        WHERE l.rest IS NOT NULL
    ),
    marked(id, line_no, line, is_blank, para_id) AS (
        SELECT
            id,
            line_no,
            line,
            CASE WHEN trim(line, ' ') = '' THEN 1 ELSE 0 END,
            SUM(CASE WHEN trim(line, ' ') = '' THEN 1 ELSE 0 END)
                OVER (PARTITION BY id ORDER BY line_no)
        FROM lines
    ),
    numbered(id, para_id, line_idx, line) AS (
        SELECT
            id,
            para_id,
            ROW_NUMBER() OVER (PARTITION BY id, para_id ORDER BY line_no) - 1,
            line
        FROM marked
        WHERE is_blank = 0 AND line != ''
    )
INSERT INTO _rt_up_inlines (id, para_id, line_idx, sub_idx, node_json)
SELECT id, para_id, line_idx, 0, json_object('type', 'hardBreak')
FROM numbered
WHERE line_idx > 0
UNION ALL
SELECT id, para_id, line_idx, 1, json_object('type', 'text', 'text', line)
FROM numbered;

-- _rt_up_inlines and _rt_up_paragraphs are WITHOUT ROWID tables keyed by their
-- sort order so GROUP BY scans the PK B-tree directly without aggregate ORDER BY
-- (which sqlc's SQLite parser rejects).
INSERT INTO _rt_up_paragraphs (id, para_id, para_json)
SELECT
    id,
    para_id,
    json_object(
        'type', 'paragraph',
        'content', json_group_array(json(node_json))
    )
FROM _rt_up_inlines
GROUP BY id, para_id;

INSERT INTO _rt_up_map (raw, converted)
SELECT s.raw, d.doc_json
FROM _rt_up_src s
JOIN (
    SELECT
        id,
        json_object(
            'version', 1,
            'type', 'doc',
            'content', json_group_array(json(para_json))
        ) AS doc_json
    FROM _rt_up_paragraphs
    GROUP BY id
) d ON d.id = s.id;

-- =============================================================================
-- 2. Rebuild all 7 prose-bearing tables with RichDoc v1 byte-size & json_valid
--    CHECKs, preserving every column, index, FK, STRICT, and non-prose CHECK.
--    (Drop original table then rename _new so referencing FKs stay bound.)
-- =============================================================================

-- 2a. collections
CREATE TABLE collections_new (
    id INTEGER PRIMARY KEY,
    public_id TEXT NOT NULL UNIQUE CHECK (length(trim(public_id)) > 0 AND public_id = trim(public_id)),
    owner_user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    parent_collection_id INTEGER,
    sort_order INTEGER CHECK (sort_order IS NULL OR sort_order >= 0),
    title TEXT NOT NULL CHECK (length(trim(title)) BETWEEN 1 AND 120 AND title = trim(title)),
    description TEXT NOT NULL DEFAULT '' CHECK (description = '' OR (length(CAST(description AS BLOB)) <= 32768 AND json_valid(description))),
    visibility TEXT CHECK (visibility IS NULL OR visibility IN ('private', 'published')),
    published_at INTEGER,
    default_include_components TEXT CHECK (default_include_components IS NULL OR default_include_components IN ('none', 'direct', 'recursive')),
    default_skip_earlier_items INTEGER CHECK (default_skip_earlier_items IS NULL OR default_skip_earlier_items IN (0, 1)),
    primary_locale TEXT CHECK (primary_locale IS NULL OR (length(trim(primary_locale)) BETWEEN 2 AND 16 AND primary_locale = lower(trim(primary_locale)))),
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    updated_at INTEGER NOT NULL DEFAULT (unixepoch()),
    UNIQUE (id, owner_user_id),
    UNIQUE (parent_collection_id, sort_order),
    FOREIGN KEY (parent_collection_id, owner_user_id) REFERENCES collections_new(id, owner_user_id) ON DELETE CASCADE,
    CHECK (parent_collection_id IS NULL OR parent_collection_id != id),
    CHECK (
        (
            parent_collection_id IS NULL
            AND sort_order IS NULL
            AND (
                (visibility = 'private' AND published_at IS NULL)
                OR (visibility = 'published' AND published_at IS NOT NULL)
            )
            AND default_include_components IS NOT NULL
            AND default_skip_earlier_items IS NOT NULL
            AND primary_locale IS NOT NULL
        )
        OR (
            parent_collection_id IS NOT NULL
            AND sort_order IS NOT NULL
            AND visibility IS NULL
            AND published_at IS NULL
            AND primary_locale IS NULL
        )
    )
) STRICT;

INSERT INTO collections_new (
    id,
    public_id,
    owner_user_id,
    parent_collection_id,
    sort_order,
    title,
    description,
    visibility,
    published_at,
    default_include_components,
    default_skip_earlier_items,
    primary_locale,
    created_at,
    updated_at
)
SELECT
    c.id,
    c.public_id,
    c.owner_user_id,
    c.parent_collection_id,
    c.sort_order,
    c.title,
    CASE WHEN c.description = '' THEN '' ELSE COALESCE(m_desc.converted, '') END,
    c.visibility,
    c.published_at,
    c.default_include_components,
    c.default_skip_earlier_items,
    c.primary_locale,
    c.created_at,
    c.updated_at
FROM collections c
LEFT JOIN _rt_up_map m_desc ON m_desc.raw = c.description;

DROP TABLE collections;
ALTER TABLE collections_new RENAME TO collections;

CREATE INDEX IF NOT EXISTS idx_collections_owner_parent_updated
    ON collections (owner_user_id, parent_collection_id, updated_at DESC, public_id ASC);
CREATE INDEX IF NOT EXISTS idx_collections_published_updated
    ON collections (published_at DESC, public_id ASC)
    WHERE parent_collection_id IS NULL AND visibility = 'published';
CREATE INDEX IF NOT EXISTS idx_collections_root_updated
    ON collections (updated_at DESC, public_id ASC)
    WHERE parent_collection_id IS NULL;
CREATE INDEX IF NOT EXISTS idx_collections_parent_sort
    ON collections (parent_collection_id, sort_order, public_id)
    WHERE parent_collection_id IS NOT NULL;

-- 2b. collection_items
-- Drop cross-table triggers referencing collection_items before DROP/RENAME so SQLite
-- does not fail trigger validation during ALTER TABLE ... RENAME TO collection_items.
DROP TRIGGER IF EXISTS trg_lexicon_entries_before_delete_detach_collection_items;
DROP TRIGGER IF EXISTS trg_kanji_before_delete_detach_collection_items;

CREATE TABLE collection_items_new (
    collection_id INTEGER NOT NULL REFERENCES collections(id) ON DELETE CASCADE,
    entry_id INTEGER NOT NULL REFERENCES lexicon_entries(id) ON DELETE CASCADE,
    parent_entry_id INTEGER REFERENCES kanji(id) ON DELETE SET NULL,
    parent_role TEXT CHECK (
        (parent_entry_id IS NULL AND parent_role IS NULL)
        OR (parent_entry_id IS NOT NULL AND parent_role IS NOT NULL AND parent_role IN ('vocab', 'component'))
    ),
    sort_order INTEGER NOT NULL CHECK (sort_order >= 0),
    note TEXT NOT NULL DEFAULT '' CHECK (note = '' OR (length(CAST(note AS BLOB)) <= 131072 AND json_valid(note))),
    reading_selection_mode TEXT NOT NULL DEFAULT 'all_except_hidden'
        CHECK (reading_selection_mode IN ('all_except_hidden', 'selected_only')),
    added_by_user_id INTEGER REFERENCES users(id) ON DELETE SET NULL,
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    updated_at INTEGER NOT NULL DEFAULT (unixepoch()),
    PRIMARY KEY (collection_id, entry_id),
    UNIQUE (collection_id, sort_order),
    CHECK (parent_entry_id IS NULL OR parent_entry_id != entry_id),
    FOREIGN KEY (collection_id, parent_entry_id)
        REFERENCES collection_items_new(collection_id, entry_id) ON DELETE NO ACTION
) STRICT;

INSERT INTO collection_items_new (
    collection_id,
    entry_id,
    parent_entry_id,
    parent_role,
    sort_order,
    note,
    reading_selection_mode,
    added_by_user_id,
    created_at,
    updated_at
)
SELECT
    ci.collection_id,
    ci.entry_id,
    ci.parent_entry_id,
    ci.parent_role,
    ci.sort_order,
    CASE WHEN ci.note = '' THEN '' ELSE COALESCE(m_note.converted, '') END,
    ci.reading_selection_mode,
    ci.added_by_user_id,
    ci.created_at,
    ci.updated_at
FROM collection_items ci
LEFT JOIN _rt_up_map m_note ON m_note.raw = ci.note;

DROP TABLE collection_items;
ALTER TABLE collection_items_new RENAME TO collection_items;

CREATE INDEX IF NOT EXISTS idx_collection_items_entry
    ON collection_items (entry_id, collection_id);
CREATE INDEX IF NOT EXISTS idx_collection_items_added_by
    ON collection_items (added_by_user_id)
    WHERE added_by_user_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_collection_items_collection_parent_sort
    ON collection_items (collection_id, parent_entry_id, sort_order)
    WHERE parent_entry_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_collection_items_parent_entry
    ON collection_items (parent_entry_id)
    WHERE parent_entry_id IS NOT NULL;

-- +goose StatementBegin
CREATE TRIGGER trg_lexicon_entries_before_delete_detach_collection_items
BEFORE DELETE ON lexicon_entries
WHEN OLD.kind = 'kanji'
BEGIN
    UPDATE collection_items
    SET parent_entry_id = NULL, parent_role = NULL
    WHERE parent_entry_id = OLD.id;
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER trg_kanji_before_delete_detach_collection_items
BEFORE DELETE ON kanji
BEGIN
    UPDATE collection_items
    SET parent_entry_id = NULL, parent_role = NULL
    WHERE parent_entry_id = OLD.id;
END;
-- +goose StatementEnd

-- 2c. collection_item_overlay_translations
CREATE TABLE collection_item_overlay_translations_new (
    collection_id INTEGER NOT NULL,
    entry_id INTEGER NOT NULL,
    locale TEXT NOT NULL CHECK (length(trim(locale)) BETWEEN 2 AND 16 AND locale = lower(trim(locale))),
    meaning_selection_mode TEXT NOT NULL DEFAULT 'all_except_hidden' CHECK (meaning_selection_mode IN ('all_except_hidden', 'selected_only')),
    meaning_mnemonic TEXT NOT NULL DEFAULT '' CHECK (meaning_mnemonic = '' OR (length(CAST(meaning_mnemonic AS BLOB)) <= 65536 AND json_valid(meaning_mnemonic))),
    reading_mnemonic TEXT NOT NULL DEFAULT '' CHECK (reading_mnemonic = '' OR (length(CAST(reading_mnemonic AS BLOB)) <= 65536 AND json_valid(reading_mnemonic))),
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    updated_at INTEGER NOT NULL DEFAULT (unixepoch()),
    PRIMARY KEY (collection_id, entry_id, locale),
    FOREIGN KEY (collection_id, entry_id) REFERENCES collection_items(collection_id, entry_id) ON DELETE CASCADE
) STRICT;

INSERT INTO collection_item_overlay_translations_new (
    collection_id,
    entry_id,
    locale,
    meaning_selection_mode,
    meaning_mnemonic,
    reading_mnemonic,
    created_at,
    updated_at
)
SELECT
    t.collection_id,
    t.entry_id,
    t.locale,
    t.meaning_selection_mode,
    CASE WHEN t.meaning_mnemonic = '' THEN '' ELSE COALESCE(m_mm.converted, '') END,
    CASE WHEN t.reading_mnemonic = '' THEN '' ELSE COALESCE(m_rm.converted, '') END,
    t.created_at,
    t.updated_at
FROM collection_item_overlay_translations t
LEFT JOIN _rt_up_map m_mm ON m_mm.raw = t.meaning_mnemonic
LEFT JOIN _rt_up_map m_rm ON m_rm.raw = t.reading_mnemonic;

DROP TABLE collection_item_overlay_translations;
ALTER TABLE collection_item_overlay_translations_new RENAME TO collection_item_overlay_translations;

-- 2d. user_overlays
CREATE TABLE user_overlays_new (
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    entry_id INTEGER NOT NULL REFERENCES lexicon_entries(id) ON DELETE CASCADE,
    meaning_mnemonic TEXT NOT NULL DEFAULT '' CHECK (meaning_mnemonic = '' OR (length(CAST(meaning_mnemonic AS BLOB)) <= 65536 AND json_valid(meaning_mnemonic))),
    reading_mnemonic TEXT NOT NULL DEFAULT '' CHECK (reading_mnemonic = '' OR (length(CAST(reading_mnemonic AS BLOB)) <= 65536 AND json_valid(reading_mnemonic))),
    personal_note TEXT NOT NULL DEFAULT '' CHECK (personal_note = '' OR (length(CAST(personal_note AS BLOB)) <= 131072 AND json_valid(personal_note))),
    bookmarked INTEGER NOT NULL DEFAULT 0 CHECK (bookmarked IN (0, 1)),
    reading_selection_mode TEXT NOT NULL DEFAULT 'all_except_hidden' CHECK (reading_selection_mode IN ('all_except_hidden', 'selected_only')),
    meaning_selection_mode TEXT NOT NULL DEFAULT 'all_except_hidden' CHECK (meaning_selection_mode IN ('all_except_hidden', 'selected_only')),
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    updated_at INTEGER NOT NULL DEFAULT (unixepoch()),
    PRIMARY KEY (user_id, entry_id)
) STRICT;

INSERT INTO user_overlays_new (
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
SELECT
    u.user_id,
    u.entry_id,
    CASE WHEN u.meaning_mnemonic = '' THEN '' ELSE COALESCE(m_mm.converted, '') END,
    CASE WHEN u.reading_mnemonic = '' THEN '' ELSE COALESCE(m_rm.converted, '') END,
    CASE WHEN u.personal_note = '' THEN '' ELSE COALESCE(m_pn.converted, '') END,
    u.bookmarked,
    u.reading_selection_mode,
    u.meaning_selection_mode,
    u.created_at,
    u.updated_at
FROM user_overlays u
LEFT JOIN _rt_up_map m_mm ON m_mm.raw = u.meaning_mnemonic
LEFT JOIN _rt_up_map m_rm ON m_rm.raw = u.reading_mnemonic
LEFT JOIN _rt_up_map m_pn ON m_pn.raw = u.personal_note;

DROP TABLE user_overlays;
ALTER TABLE user_overlays_new RENAME TO user_overlays;

CREATE INDEX IF NOT EXISTS idx_user_overlays_user_updated
    ON user_overlays (user_id, updated_at DESC, entry_id);
CREATE INDEX IF NOT EXISTS idx_user_overlays_user_bookmarked
    ON user_overlays (user_id, updated_at DESC, entry_id)
    WHERE bookmarked = 1;
CREATE INDEX IF NOT EXISTS idx_user_overlays_entry_id
    ON user_overlays (entry_id);

-- 2e. vocab_translations
CREATE TABLE vocab_translations_new (
    vocab_id INTEGER NOT NULL REFERENCES vocab(id) ON DELETE CASCADE,
    locale TEXT NOT NULL CHECK (length(trim(locale)) BETWEEN 2 AND 16 AND locale = lower(trim(locale))),
    meaning_mnemonic TEXT NOT NULL DEFAULT '' CHECK (meaning_mnemonic = '' OR (length(CAST(meaning_mnemonic AS BLOB)) <= 65536 AND json_valid(meaning_mnemonic))),
    reading_mnemonic TEXT NOT NULL DEFAULT '' CHECK (reading_mnemonic = '' OR (length(CAST(reading_mnemonic AS BLOB)) <= 65536 AND json_valid(reading_mnemonic))),
    usage_note TEXT NOT NULL DEFAULT '' CHECK (usage_note = '' OR (length(CAST(usage_note AS BLOB)) <= 131072 AND json_valid(usage_note))),
    PRIMARY KEY (vocab_id, locale)
) STRICT;

INSERT INTO vocab_translations_new (
    vocab_id,
    locale,
    meaning_mnemonic,
    reading_mnemonic,
    usage_note
)
SELECT
    v.vocab_id,
    v.locale,
    CASE WHEN v.meaning_mnemonic = '' THEN '' ELSE COALESCE(m_mm.converted, '') END,
    CASE WHEN v.reading_mnemonic = '' THEN '' ELSE COALESCE(m_rm.converted, '') END,
    CASE WHEN v.usage_note = '' THEN '' ELSE COALESCE(m_un.converted, '') END
FROM vocab_translations v
LEFT JOIN _rt_up_map m_mm ON m_mm.raw = v.meaning_mnemonic
LEFT JOIN _rt_up_map m_rm ON m_rm.raw = v.reading_mnemonic
LEFT JOIN _rt_up_map m_un ON m_un.raw = v.usage_note;

DROP TABLE vocab_translations;
ALTER TABLE vocab_translations_new RENAME TO vocab_translations;

-- 2f. kanji_translations
CREATE TABLE kanji_translations_new (
    kanji_id INTEGER NOT NULL REFERENCES kanji(id) ON DELETE CASCADE,
    locale TEXT NOT NULL CHECK (locale IN ('en', 'de')),
    meaning_mnemonic TEXT NOT NULL DEFAULT '' CHECK (meaning_mnemonic = '' OR (length(CAST(meaning_mnemonic AS BLOB)) <= 65536 AND json_valid(meaning_mnemonic))),
    reading_mnemonic TEXT NOT NULL DEFAULT '' CHECK (reading_mnemonic = '' OR (length(CAST(reading_mnemonic AS BLOB)) <= 65536 AND json_valid(reading_mnemonic))),
    etymology_note TEXT NOT NULL DEFAULT '' CHECK (etymology_note = '' OR (length(CAST(etymology_note AS BLOB)) <= 131072 AND json_valid(etymology_note))),
    PRIMARY KEY (kanji_id, locale)
) STRICT;

INSERT INTO kanji_translations_new (
    kanji_id,
    locale,
    meaning_mnemonic,
    reading_mnemonic,
    etymology_note
)
SELECT
    k.kanji_id,
    k.locale,
    CASE WHEN k.meaning_mnemonic = '' THEN '' ELSE COALESCE(m_mm.converted, '') END,
    CASE WHEN k.reading_mnemonic = '' THEN '' ELSE COALESCE(m_rm.converted, '') END,
    CASE WHEN k.etymology_note = '' THEN '' ELSE COALESCE(m_en.converted, '') END
FROM kanji_translations k
LEFT JOIN _rt_up_map m_mm ON m_mm.raw = k.meaning_mnemonic
LEFT JOIN _rt_up_map m_rm ON m_rm.raw = k.reading_mnemonic
LEFT JOIN _rt_up_map m_en ON m_en.raw = k.etymology_note;

DROP TABLE kanji_translations;
ALTER TABLE kanji_translations_new RENAME TO kanji_translations;

-- 2g. radical_translations
CREATE TABLE radical_translations_new (
    radical_id INTEGER NOT NULL REFERENCES radicals(id) ON DELETE CASCADE,
    locale TEXT NOT NULL CHECK (locale IN ('en', 'de')),
    name TEXT NOT NULL CHECK (length(trim(name)) > 0),
    mnemonic TEXT NOT NULL DEFAULT '' CHECK (mnemonic = '' OR (length(CAST(mnemonic AS BLOB)) <= 65536 AND json_valid(mnemonic))),
    PRIMARY KEY (radical_id, locale)
) STRICT;

INSERT INTO radical_translations_new (
    radical_id,
    locale,
    name,
    mnemonic
)
SELECT
    r.radical_id,
    r.locale,
    r.name,
    CASE WHEN r.mnemonic = '' THEN '' ELSE COALESCE(m_mn.converted, '') END
FROM radical_translations r
LEFT JOIN _rt_up_map m_mn ON m_mn.raw = r.mnemonic;

DROP TABLE radical_translations;
ALTER TABLE radical_translations_new RENAME TO radical_translations;

CREATE INDEX IF NOT EXISTS idx_radical_translations_locale_name
    ON radical_translations (locale, name);

DROP TABLE _rt_up_paragraphs;
DROP TABLE _rt_up_inlines;
DROP TABLE _rt_up_map;
DROP TABLE _rt_up_src;

-- =============================================================================
-- 3. Invalidate FTS5 rows whose entries had non-empty prose so startup
--    Ensure*FTSPopulated cleanly re-indexes via richtext.PlainTextFromStored.
-- =============================================================================

DELETE FROM kanji_fts
WHERE rowid IN (
    SELECT DISTINCT kanji_id
    FROM kanji_translations
    WHERE meaning_mnemonic != '' OR reading_mnemonic != '' OR etymology_note != ''
);

DELETE FROM radicals_fts
WHERE rowid IN (
    SELECT DISTINCT radical_id
    FROM radical_translations
    WHERE mnemonic != ''
);

DELETE FROM vocab_fts
WHERE rowid IN (
    SELECT DISTINCT vocab_id
    FROM vocab_translations
    WHERE meaning_mnemonic != '' OR reading_mnemonic != '' OR usage_note != ''
);

COMMIT;
PRAGMA foreign_keys = ON;
PRAGMA foreign_key_check;

-- +goose Down
PRAGMA foreign_keys = OFF;
BEGIN IMMEDIATE;

-- =============================================================================
-- 1. Convert RichDoc v1 JSON back to plain text (preserving paragraph breaks
--    "\n\n", hardBreak "\n", and table-cell spaces " ").
-- =============================================================================

CREATE TEMP TABLE _rt_down_src (
    id INTEGER PRIMARY KEY,
    raw TEXT NOT NULL UNIQUE
);

INSERT OR IGNORE INTO _rt_down_src (raw)
SELECT description FROM collections WHERE description != ''
UNION
SELECT note FROM collection_items WHERE note != ''
UNION
SELECT meaning_mnemonic FROM collection_item_overlay_translations WHERE meaning_mnemonic != ''
UNION
SELECT reading_mnemonic FROM collection_item_overlay_translations WHERE reading_mnemonic != ''
UNION
SELECT meaning_mnemonic FROM user_overlays WHERE meaning_mnemonic != ''
UNION
SELECT reading_mnemonic FROM user_overlays WHERE reading_mnemonic != ''
UNION
SELECT personal_note FROM user_overlays WHERE personal_note != ''
UNION
SELECT meaning_mnemonic FROM vocab_translations WHERE meaning_mnemonic != ''
UNION
SELECT reading_mnemonic FROM vocab_translations WHERE reading_mnemonic != ''
UNION
SELECT usage_note FROM vocab_translations WHERE usage_note != ''
UNION
SELECT meaning_mnemonic FROM kanji_translations WHERE meaning_mnemonic != ''
UNION
SELECT reading_mnemonic FROM kanji_translations WHERE reading_mnemonic != ''
UNION
SELECT etymology_note FROM kanji_translations WHERE etymology_note != ''
UNION
SELECT mnemonic FROM radical_translations WHERE mnemonic != '';

CREATE TEMP TABLE _rt_down_map (
    raw TEXT PRIMARY KEY,
    plain TEXT NOT NULL
);

INSERT INTO _rt_down_map (raw, plain)
SELECT raw, raw
FROM _rt_down_src
WHERE CASE
    WHEN json_valid(raw) THEN
        CASE
            WHEN json_type(raw) = 'object'
                 AND json_extract(raw, '$.version') = 1
                 AND json_extract(raw, '$.type') = 'doc'
            THEN 1 ELSE 0
        END
    ELSE 0
END = 0;

CREATE TEMP TABLE _rt_down_tree (
    doc_id INTEGER NOT NULL,
    node_id INTEGER NOT NULL,
    parent_id INTEGER,
    node_type TEXT,
    text_val TEXT,
    PRIMARY KEY (doc_id, node_id)
);

INSERT INTO _rt_down_tree (doc_id, node_id, parent_id, node_type, text_val)
SELECT
    s.id,
    jt.id,
    jt.parent,
    CASE
        WHEN jt.type = 'object'
             AND jt.fullkey NOT LIKE '%.marks%'
             AND jt.fullkey NOT LIKE '%.attrs%'
        THEN json_extract(jt.value, '$.type')
        ELSE NULL
    END,
    CASE
        WHEN jt.type = 'object'
             AND jt.fullkey NOT LIKE '%.marks%'
             AND jt.fullkey NOT LIKE '%.attrs%'
             AND json_extract(jt.value, '$.type') = 'text'
        THEN COALESCE(json_extract(jt.value, '$.text'), '')
        WHEN jt.type = 'object'
             AND jt.fullkey NOT LIKE '%.marks%'
             AND jt.fullkey NOT LIKE '%.attrs%'
             AND json_extract(jt.value, '$.type') = 'hardBreak'
        THEN char(10)
        ELSE NULL
    END
FROM _rt_down_src s
LEFT JOIN _rt_down_map m ON m.raw = s.raw
JOIN json_tree(s.raw) jt
WHERE m.raw IS NULL
  AND jt.fullkey NOT LIKE '%.marks%'
  AND jt.fullkey NOT LIKE '%.attrs%';

CREATE TEMP TABLE _rt_down_seq (
    doc_id INTEGER NOT NULL,
    leaf_id INTEGER NOT NULL,
    tok TEXT NOT NULL,
    block_id INTEGER,
    cell_id INTEGER,
    row_id INTEGER,
    prev_block INTEGER,
    prev_cell INTEGER,
    prev_row INTEGER,
    PRIMARY KEY (doc_id, leaf_id)
) WITHOUT ROWID;

WITH RECURSIVE
    anc(doc_id, leaf_id, anc_id, dist) AS (
        SELECT doc_id, node_id, parent_id, 1
        FROM _rt_down_tree
        WHERE node_type IN ('text', 'hardBreak')
          AND COALESCE(text_val, '') != ''
        UNION ALL
        SELECT a.doc_id, a.leaf_id, t.parent_id, a.dist + 1
        FROM anc a
        JOIN _rt_down_tree t ON t.doc_id = a.doc_id AND t.node_id = a.anc_id
        WHERE a.anc_id IS NOT NULL AND a.dist < 40
    ),
    anc_typed(doc_id, leaf_id, anc_id, node_type, dist) AS (
        SELECT a.doc_id, a.leaf_id, a.anc_id, t.node_type, a.dist
        FROM anc a
        JOIN _rt_down_tree t ON t.doc_id = a.doc_id AND t.node_id = a.anc_id
        WHERE t.node_type IN ('paragraph', 'heading', 'codeBlock', 'tableCell', 'tableHeader', 'tableRow')
    ),
    leaf_ctx(doc_id, leaf_id, block_id, cell_id, row_id) AS (
        SELECT
            l.doc_id,
            l.node_id,
            (SELECT a.anc_id FROM anc_typed a
             WHERE a.doc_id = l.doc_id AND a.leaf_id = l.node_id
               AND a.node_type IN ('paragraph', 'heading', 'codeBlock')
             ORDER BY a.dist ASC LIMIT 1),
            (SELECT a.anc_id FROM anc_typed a
             WHERE a.doc_id = l.doc_id AND a.leaf_id = l.node_id
               AND a.node_type IN ('tableCell', 'tableHeader')
             ORDER BY a.dist ASC LIMIT 1),
            (SELECT a.anc_id FROM anc_typed a
             WHERE a.doc_id = l.doc_id AND a.leaf_id = l.node_id
               AND a.node_type = 'tableRow'
             ORDER BY a.dist ASC LIMIT 1)
        FROM _rt_down_tree l
        WHERE l.node_type IN ('text', 'hardBreak')
          AND COALESCE(l.text_val, '') != ''
    )
INSERT INTO _rt_down_seq (doc_id, leaf_id, tok, block_id, cell_id, row_id, prev_block, prev_cell, prev_row)
SELECT
    c.doc_id,
    c.leaf_id,
    l.text_val,
    c.block_id,
    c.cell_id,
    c.row_id,
    LAG(c.block_id) OVER (PARTITION BY c.doc_id ORDER BY c.leaf_id),
    LAG(c.cell_id) OVER (PARTITION BY c.doc_id ORDER BY c.leaf_id),
    LAG(c.row_id) OVER (PARTITION BY c.doc_id ORDER BY c.leaf_id)
FROM leaf_ctx c
JOIN _rt_down_tree l ON l.doc_id = c.doc_id AND l.node_id = c.leaf_id;

-- _rt_down_seq is a WITHOUT ROWID table keyed by (doc_id, leaf_id) so GROUP BY
-- scans leaves in exact document order without aggregate ORDER BY.
INSERT INTO _rt_down_map (raw, plain)
SELECT s.raw, COALESCE(r.plain, '')
FROM _rt_down_src s
LEFT JOIN _rt_down_map m ON m.raw = s.raw
LEFT JOIN (
    SELECT
        doc_id,
        group_concat(
            CASE
                WHEN prev_block IS NULL THEN ''
                WHEN block_id IS NOT NULL AND block_id = prev_block THEN ''
                WHEN row_id IS NOT NULL AND row_id = prev_row AND cell_id != prev_cell THEN ' '
                ELSE char(10) || char(10)
            END || tok,
            ''
        ) AS plain
    FROM _rt_down_seq
    GROUP BY doc_id
) r ON r.doc_id = s.id
WHERE m.raw IS NULL;

-- =============================================================================
-- 2. Restore exact v00018 table definitions, CHECKs (with safe truncation),
--    and indexes.
-- =============================================================================

-- 2a. radical_translations
CREATE TABLE radical_translations_old (
    radical_id INTEGER NOT NULL REFERENCES radicals(id) ON DELETE CASCADE,
    locale TEXT NOT NULL CHECK (locale IN ('en', 'de')),
    name TEXT NOT NULL CHECK (length(trim(name)) > 0),
    mnemonic TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (radical_id, locale)
) STRICT;

INSERT INTO radical_translations_old (radical_id, locale, name, mnemonic)
SELECT
    r.radical_id,
    r.locale,
    r.name,
    CASE WHEN r.mnemonic = '' THEN '' ELSE COALESCE(m_mn.plain, '') END
FROM radical_translations r
LEFT JOIN _rt_down_map m_mn ON m_mn.raw = r.mnemonic;

DROP TABLE radical_translations;
ALTER TABLE radical_translations_old RENAME TO radical_translations;

CREATE INDEX IF NOT EXISTS idx_radical_translations_locale_name
    ON radical_translations (locale, name);

-- 2b. kanji_translations
CREATE TABLE kanji_translations_old (
    kanji_id INTEGER NOT NULL REFERENCES kanji(id) ON DELETE CASCADE,
    locale TEXT NOT NULL CHECK (locale IN ('en', 'de')),
    meaning_mnemonic TEXT NOT NULL DEFAULT '',
    reading_mnemonic TEXT NOT NULL DEFAULT '',
    etymology_note TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (kanji_id, locale)
) STRICT;

INSERT INTO kanji_translations_old (kanji_id, locale, meaning_mnemonic, reading_mnemonic, etymology_note)
SELECT
    k.kanji_id,
    k.locale,
    CASE WHEN k.meaning_mnemonic = '' THEN '' ELSE COALESCE(m_mm.plain, '') END,
    CASE WHEN k.reading_mnemonic = '' THEN '' ELSE COALESCE(m_rm.plain, '') END,
    CASE WHEN k.etymology_note = '' THEN '' ELSE COALESCE(m_en.plain, '') END
FROM kanji_translations k
LEFT JOIN _rt_down_map m_mm ON m_mm.raw = k.meaning_mnemonic
LEFT JOIN _rt_down_map m_rm ON m_rm.raw = k.reading_mnemonic
LEFT JOIN _rt_down_map m_en ON m_en.raw = k.etymology_note;

DROP TABLE kanji_translations;
ALTER TABLE kanji_translations_old RENAME TO kanji_translations;

-- 2c. vocab_translations
CREATE TABLE vocab_translations_old (
    vocab_id INTEGER NOT NULL REFERENCES vocab(id) ON DELETE CASCADE,
    locale TEXT NOT NULL CHECK (length(trim(locale)) BETWEEN 2 AND 16 AND locale = lower(trim(locale))),
    meaning_mnemonic TEXT NOT NULL DEFAULT '' CHECK (length(meaning_mnemonic) <= 4000),
    reading_mnemonic TEXT NOT NULL DEFAULT '' CHECK (length(reading_mnemonic) <= 4000),
    usage_note TEXT NOT NULL DEFAULT '' CHECK (length(usage_note) <= 8000),
    PRIMARY KEY (vocab_id, locale)
) STRICT;

INSERT INTO vocab_translations_old (vocab_id, locale, meaning_mnemonic, reading_mnemonic, usage_note)
SELECT
    v.vocab_id,
    v.locale,
    CASE WHEN v.meaning_mnemonic = '' THEN '' ELSE substr(COALESCE(m_mm.plain, ''), 1, 4000) END,
    CASE WHEN v.reading_mnemonic = '' THEN '' ELSE substr(COALESCE(m_rm.plain, ''), 1, 4000) END,
    CASE WHEN v.usage_note = '' THEN '' ELSE substr(COALESCE(m_un.plain, ''), 1, 8000) END
FROM vocab_translations v
LEFT JOIN _rt_down_map m_mm ON m_mm.raw = v.meaning_mnemonic
LEFT JOIN _rt_down_map m_rm ON m_rm.raw = v.reading_mnemonic
LEFT JOIN _rt_down_map m_un ON m_un.raw = v.usage_note;

DROP TABLE vocab_translations;
ALTER TABLE vocab_translations_old RENAME TO vocab_translations;

-- 2d. user_overlays
CREATE TABLE user_overlays_old (
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    entry_id INTEGER NOT NULL REFERENCES lexicon_entries(id) ON DELETE CASCADE,
    meaning_mnemonic TEXT NOT NULL DEFAULT '' CHECK (length(meaning_mnemonic) <= 4000),
    reading_mnemonic TEXT NOT NULL DEFAULT '' CHECK (length(reading_mnemonic) <= 4000),
    personal_note TEXT NOT NULL DEFAULT '' CHECK (length(personal_note) <= 8000),
    bookmarked INTEGER NOT NULL DEFAULT 0 CHECK (bookmarked IN (0, 1)),
    reading_selection_mode TEXT NOT NULL DEFAULT 'all_except_hidden' CHECK (reading_selection_mode IN ('all_except_hidden', 'selected_only')),
    meaning_selection_mode TEXT NOT NULL DEFAULT 'all_except_hidden' CHECK (meaning_selection_mode IN ('all_except_hidden', 'selected_only')),
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    updated_at INTEGER NOT NULL DEFAULT (unixepoch()),
    PRIMARY KEY (user_id, entry_id)
) STRICT;

INSERT INTO user_overlays_old (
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
SELECT
    u.user_id,
    u.entry_id,
    CASE WHEN u.meaning_mnemonic = '' THEN '' ELSE substr(COALESCE(m_mm.plain, ''), 1, 4000) END,
    CASE WHEN u.reading_mnemonic = '' THEN '' ELSE substr(COALESCE(m_rm.plain, ''), 1, 4000) END,
    CASE WHEN u.personal_note = '' THEN '' ELSE substr(COALESCE(m_pn.plain, ''), 1, 8000) END,
    u.bookmarked,
    u.reading_selection_mode,
    u.meaning_selection_mode,
    u.created_at,
    u.updated_at
FROM user_overlays u
LEFT JOIN _rt_down_map m_mm ON m_mm.raw = u.meaning_mnemonic
LEFT JOIN _rt_down_map m_rm ON m_rm.raw = u.reading_mnemonic
LEFT JOIN _rt_down_map m_pn ON m_pn.raw = u.personal_note;

DROP TABLE user_overlays;
ALTER TABLE user_overlays_old RENAME TO user_overlays;

CREATE INDEX IF NOT EXISTS idx_user_overlays_user_updated
    ON user_overlays (user_id, updated_at DESC, entry_id);
CREATE INDEX IF NOT EXISTS idx_user_overlays_user_bookmarked
    ON user_overlays (user_id, updated_at DESC, entry_id)
    WHERE bookmarked = 1;
CREATE INDEX IF NOT EXISTS idx_user_overlays_entry_id
    ON user_overlays (entry_id);

-- 2e. collection_item_overlay_translations
CREATE TABLE collection_item_overlay_translations_old (
    collection_id INTEGER NOT NULL,
    entry_id INTEGER NOT NULL,
    locale TEXT NOT NULL CHECK (length(trim(locale)) BETWEEN 2 AND 16 AND locale = lower(trim(locale))),
    meaning_selection_mode TEXT NOT NULL DEFAULT 'all_except_hidden' CHECK (meaning_selection_mode IN ('all_except_hidden', 'selected_only')),
    meaning_mnemonic TEXT NOT NULL DEFAULT '' CHECK (length(meaning_mnemonic) <= 4000),
    reading_mnemonic TEXT NOT NULL DEFAULT '' CHECK (length(reading_mnemonic) <= 4000),
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    updated_at INTEGER NOT NULL DEFAULT (unixepoch()),
    PRIMARY KEY (collection_id, entry_id, locale),
    FOREIGN KEY (collection_id, entry_id) REFERENCES collection_items(collection_id, entry_id) ON DELETE CASCADE
) STRICT;

INSERT INTO collection_item_overlay_translations_old (
    collection_id,
    entry_id,
    locale,
    meaning_selection_mode,
    meaning_mnemonic,
    reading_mnemonic,
    created_at,
    updated_at
)
SELECT
    t.collection_id,
    t.entry_id,
    t.locale,
    t.meaning_selection_mode,
    CASE WHEN t.meaning_mnemonic = '' THEN '' ELSE substr(COALESCE(m_mm.plain, ''), 1, 4000) END,
    CASE WHEN t.reading_mnemonic = '' THEN '' ELSE substr(COALESCE(m_rm.plain, ''), 1, 4000) END,
    t.created_at,
    t.updated_at
FROM collection_item_overlay_translations t
LEFT JOIN _rt_down_map m_mm ON m_mm.raw = t.meaning_mnemonic
LEFT JOIN _rt_down_map m_rm ON m_rm.raw = t.reading_mnemonic;

DROP TABLE collection_item_overlay_translations;
ALTER TABLE collection_item_overlay_translations_old RENAME TO collection_item_overlay_translations;

-- 2f. collection_items
DROP TRIGGER IF EXISTS trg_lexicon_entries_before_delete_detach_collection_items;
DROP TRIGGER IF EXISTS trg_kanji_before_delete_detach_collection_items;

CREATE TABLE collection_items_old (
    collection_id INTEGER NOT NULL REFERENCES collections(id) ON DELETE CASCADE,
    entry_id INTEGER NOT NULL REFERENCES lexicon_entries(id) ON DELETE CASCADE,
    parent_entry_id INTEGER REFERENCES kanji(id) ON DELETE SET NULL,
    parent_role TEXT CHECK (
        (parent_entry_id IS NULL AND parent_role IS NULL)
        OR (parent_entry_id IS NOT NULL AND parent_role IS NOT NULL AND parent_role IN ('vocab', 'component'))
    ),
    sort_order INTEGER NOT NULL CHECK (sort_order >= 0),
    note TEXT NOT NULL DEFAULT '' CHECK (length(note) <= 8000),
    reading_selection_mode TEXT NOT NULL DEFAULT 'all_except_hidden'
        CHECK (reading_selection_mode IN ('all_except_hidden', 'selected_only')),
    added_by_user_id INTEGER REFERENCES users(id) ON DELETE SET NULL,
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    updated_at INTEGER NOT NULL DEFAULT (unixepoch()),
    PRIMARY KEY (collection_id, entry_id),
    UNIQUE (collection_id, sort_order),
    CHECK (parent_entry_id IS NULL OR parent_entry_id != entry_id),
    FOREIGN KEY (collection_id, parent_entry_id)
        REFERENCES collection_items_old(collection_id, entry_id) ON DELETE NO ACTION
) STRICT;

INSERT INTO collection_items_old (
    collection_id,
    entry_id,
    parent_entry_id,
    parent_role,
    sort_order,
    note,
    reading_selection_mode,
    added_by_user_id,
    created_at,
    updated_at
)
SELECT
    ci.collection_id,
    ci.entry_id,
    ci.parent_entry_id,
    ci.parent_role,
    ci.sort_order,
    CASE WHEN ci.note = '' THEN '' ELSE substr(COALESCE(m_note.plain, ''), 1, 8000) END,
    ci.reading_selection_mode,
    ci.added_by_user_id,
    ci.created_at,
    ci.updated_at
FROM collection_items ci
LEFT JOIN _rt_down_map m_note ON m_note.raw = ci.note;

DROP TABLE collection_items;
ALTER TABLE collection_items_old RENAME TO collection_items;

CREATE INDEX IF NOT EXISTS idx_collection_items_entry
    ON collection_items (entry_id, collection_id);
CREATE INDEX IF NOT EXISTS idx_collection_items_added_by
    ON collection_items (added_by_user_id)
    WHERE added_by_user_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_collection_items_collection_parent_sort
    ON collection_items (collection_id, parent_entry_id, sort_order)
    WHERE parent_entry_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_collection_items_parent_entry
    ON collection_items (parent_entry_id)
    WHERE parent_entry_id IS NOT NULL;

-- +goose StatementBegin
CREATE TRIGGER trg_lexicon_entries_before_delete_detach_collection_items
BEFORE DELETE ON lexicon_entries
WHEN OLD.kind = 'kanji'
BEGIN
    UPDATE collection_items
    SET parent_entry_id = NULL, parent_role = NULL
    WHERE parent_entry_id = OLD.id;
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER trg_kanji_before_delete_detach_collection_items
BEFORE DELETE ON kanji
BEGIN
    UPDATE collection_items
    SET parent_entry_id = NULL, parent_role = NULL
    WHERE parent_entry_id = OLD.id;
END;
-- +goose StatementEnd

-- 2g. collections
CREATE TABLE collections_old (
    id INTEGER PRIMARY KEY,
    public_id TEXT NOT NULL UNIQUE CHECK (length(trim(public_id)) > 0 AND public_id = trim(public_id)),
    owner_user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    parent_collection_id INTEGER,
    sort_order INTEGER CHECK (sort_order IS NULL OR sort_order >= 0),
    title TEXT NOT NULL CHECK (length(trim(title)) BETWEEN 1 AND 120 AND title = trim(title)),
    description TEXT NOT NULL DEFAULT '' CHECK (length(description) <= 2000),
    visibility TEXT CHECK (visibility IS NULL OR visibility IN ('private', 'published')),
    published_at INTEGER,
    default_include_components TEXT CHECK (default_include_components IS NULL OR default_include_components IN ('none', 'direct', 'recursive')),
    default_skip_earlier_items INTEGER CHECK (default_skip_earlier_items IS NULL OR default_skip_earlier_items IN (0, 1)),
    primary_locale TEXT CHECK (primary_locale IS NULL OR (length(trim(primary_locale)) BETWEEN 2 AND 16 AND primary_locale = lower(trim(primary_locale)))),
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    updated_at INTEGER NOT NULL DEFAULT (unixepoch()),
    UNIQUE (id, owner_user_id),
    UNIQUE (parent_collection_id, sort_order),
    FOREIGN KEY (parent_collection_id, owner_user_id) REFERENCES collections_old(id, owner_user_id) ON DELETE CASCADE,
    CHECK (parent_collection_id IS NULL OR parent_collection_id != id),
    CHECK (
        (
            parent_collection_id IS NULL
            AND sort_order IS NULL
            AND (
                (visibility = 'private' AND published_at IS NULL)
                OR (visibility = 'published' AND published_at IS NOT NULL)
            )
            AND default_include_components IS NOT NULL
            AND default_skip_earlier_items IS NOT NULL
            AND primary_locale IS NOT NULL
        )
        OR (
            parent_collection_id IS NOT NULL
            AND sort_order IS NOT NULL
            AND visibility IS NULL
            AND published_at IS NULL
            AND primary_locale IS NULL
        )
    )
) STRICT;

INSERT INTO collections_old (
    id,
    public_id,
    owner_user_id,
    parent_collection_id,
    sort_order,
    title,
    description,
    visibility,
    published_at,
    default_include_components,
    default_skip_earlier_items,
    primary_locale,
    created_at,
    updated_at
)
SELECT
    c.id,
    c.public_id,
    c.owner_user_id,
    c.parent_collection_id,
    c.sort_order,
    c.title,
    CASE WHEN c.description = '' THEN '' ELSE substr(COALESCE(m_desc.plain, ''), 1, 2000) END,
    c.visibility,
    c.published_at,
    c.default_include_components,
    c.default_skip_earlier_items,
    c.primary_locale,
    c.created_at,
    c.updated_at
FROM collections c
LEFT JOIN _rt_down_map m_desc ON m_desc.raw = c.description;

DROP TABLE collections;
ALTER TABLE collections_old RENAME TO collections;

CREATE INDEX IF NOT EXISTS idx_collections_owner_parent_updated
    ON collections (owner_user_id, parent_collection_id, updated_at DESC, public_id ASC);
CREATE INDEX IF NOT EXISTS idx_collections_published_updated
    ON collections (published_at DESC, public_id ASC)
    WHERE parent_collection_id IS NULL AND visibility = 'published';
CREATE INDEX IF NOT EXISTS idx_collections_root_updated
    ON collections (updated_at DESC, public_id ASC)
    WHERE parent_collection_id IS NULL;
CREATE INDEX IF NOT EXISTS idx_collections_parent_sort
    ON collections (parent_collection_id, sort_order, public_id)
    WHERE parent_collection_id IS NOT NULL;

DROP TABLE _rt_down_seq;
DROP TABLE _rt_down_tree;
DROP TABLE _rt_down_map;
DROP TABLE _rt_down_src;

-- =============================================================================
-- 3. Invalidate FTS5 rows whose entries had non-empty prose so startup
--    re-indexes them cleanly as plain text.
-- =============================================================================

DELETE FROM kanji_fts
WHERE rowid IN (
    SELECT DISTINCT kanji_id
    FROM kanji_translations
    WHERE meaning_mnemonic != '' OR reading_mnemonic != '' OR etymology_note != ''
);

DELETE FROM radicals_fts
WHERE rowid IN (
    SELECT DISTINCT radical_id
    FROM radical_translations
    WHERE mnemonic != ''
);

DELETE FROM vocab_fts
WHERE rowid IN (
    SELECT DISTINCT vocab_id
    FROM vocab_translations
    WHERE meaning_mnemonic != '' OR reading_mnemonic != '' OR usage_note != ''
);

COMMIT;
PRAGMA foreign_keys = ON;
PRAGMA foreign_key_check;
