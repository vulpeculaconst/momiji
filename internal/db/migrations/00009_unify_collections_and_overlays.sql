-- +goose NO TRANSACTION
-- +goose Up
PRAGMA foreign_keys = OFF;
BEGIN IMMEDIATE;

-- =============================================================================
-- 1. Rebuild collections: arbitrary-depth tree, drop kind, add 6 settings
-- =============================================================================

CREATE TABLE collections_new (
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
    allow_learner_overlays INTEGER CHECK (allow_learner_overlays IS NULL OR allow_learner_overlays IN (0, 1)),
    allow_learner_readings INTEGER CHECK (allow_learner_readings IS NULL OR allow_learner_readings IN (0, 1)),
    allow_learner_meanings INTEGER CHECK (allow_learner_meanings IS NULL OR allow_learner_meanings IN (0, 1)),
    allow_learner_mnemonics INTEGER CHECK (allow_learner_mnemonics IS NULL OR allow_learner_mnemonics IN (0, 1)),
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
            AND allow_learner_overlays IS NOT NULL
            AND allow_learner_readings IS NOT NULL
            AND allow_learner_meanings IS NOT NULL
            AND allow_learner_mnemonics IS NOT NULL
        )
        OR (
            parent_collection_id IS NOT NULL
            AND sort_order IS NOT NULL
            AND visibility IS NULL
            AND published_at IS NULL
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
    allow_learner_overlays,
    allow_learner_readings,
    allow_learner_meanings,
    allow_learner_mnemonics,
    created_at,
    updated_at
)
SELECT
    id,
    public_id,
    owner_user_id,
    parent_collection_id,
    sort_order,
    title,
    description,
    visibility,
    published_at,
    CASE WHEN parent_collection_id IS NULL THEN 'none' ELSE NULL END,
    CASE WHEN parent_collection_id IS NULL THEN 1 ELSE NULL END,
    CASE WHEN parent_collection_id IS NULL THEN 1 ELSE NULL END,
    CASE WHEN parent_collection_id IS NULL THEN 1 ELSE NULL END,
    CASE WHEN parent_collection_id IS NULL THEN 1 ELSE NULL END,
    CASE WHEN parent_collection_id IS NULL THEN 1 ELSE NULL END,
    created_at,
    updated_at
FROM collections;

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

-- =============================================================================
-- 2. Rebuild collection_items: drop collection_kind, add overlay columns
-- =============================================================================

CREATE TABLE collection_items_new (
    collection_id INTEGER NOT NULL REFERENCES collections(id) ON DELETE CASCADE,
    entry_id INTEGER NOT NULL REFERENCES lexicon_entries(id) ON DELETE CASCADE,
    sort_order INTEGER NOT NULL CHECK (sort_order >= 0),
    note TEXT NOT NULL DEFAULT '' CHECK (length(note) <= 8000),
    reading_selection_mode TEXT NOT NULL DEFAULT 'all_except_hidden' CHECK (reading_selection_mode IN ('all_except_hidden', 'selected_only')),
    meaning_selection_mode TEXT NOT NULL DEFAULT 'all_except_hidden' CHECK (meaning_selection_mode IN ('all_except_hidden', 'selected_only')),
    meaning_mnemonic TEXT NOT NULL DEFAULT '' CHECK (length(meaning_mnemonic) <= 4000),
    reading_mnemonic TEXT NOT NULL DEFAULT '' CHECK (length(reading_mnemonic) <= 4000),
    added_by_user_id INTEGER REFERENCES users(id) ON DELETE SET NULL,
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    updated_at INTEGER NOT NULL DEFAULT (unixepoch()),
    PRIMARY KEY (collection_id, entry_id),
    UNIQUE (collection_id, sort_order)
) STRICT;

INSERT INTO collection_items_new (
    collection_id,
    entry_id,
    sort_order,
    note,
    added_by_user_id,
    created_at,
    updated_at
)
SELECT
    collection_id,
    entry_id,
    sort_order,
    note,
    added_by_user_id,
    created_at,
    updated_at
FROM collection_items;

DROP TABLE collection_items;
ALTER TABLE collection_items_new RENAME TO collection_items;

CREATE INDEX IF NOT EXISTS idx_collection_items_entry
    ON collection_items (entry_id, collection_id);
CREATE INDEX IF NOT EXISTS idx_collection_items_added_by
    ON collection_items (added_by_user_id)
    WHERE added_by_user_id IS NOT NULL;

-- =============================================================================
-- 3. Parent-authorized deck-item overlay child tables (zero user_id column)
-- =============================================================================

CREATE TABLE IF NOT EXISTS collection_item_overlay_synonyms (
    collection_id INTEGER NOT NULL,
    entry_id INTEGER NOT NULL,
    synonym_norm TEXT NOT NULL CHECK (length(trim(synonym_norm)) BETWEEN 1 AND 80 AND synonym_norm = lower(trim(synonym_norm))),
    synonym TEXT NOT NULL CHECK (length(trim(synonym)) BETWEEN 1 AND 80 AND synonym = trim(synonym)),
    sort_order INTEGER NOT NULL DEFAULT 0 CHECK (sort_order >= 0),
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    PRIMARY KEY (collection_id, entry_id, synonym_norm),
    UNIQUE (collection_id, entry_id, sort_order),
    FOREIGN KEY (collection_id, entry_id) REFERENCES collection_items(collection_id, entry_id) ON DELETE CASCADE
) STRICT;

CREATE TABLE IF NOT EXISTS collection_item_overlay_reading_rules (
    collection_id INTEGER NOT NULL,
    entry_id INTEGER NOT NULL,
    reading_type TEXT NOT NULL CHECK (reading_type IN ('on', 'kun', 'nanori')),
    reading TEXT NOT NULL CHECK (length(trim(reading)) BETWEEN 1 AND 64 AND reading = trim(reading)),
    okurigana TEXT NOT NULL DEFAULT '' CHECK (length(okurigana) <= 64 AND okurigana = trim(okurigana)),
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    PRIMARY KEY (collection_id, entry_id, reading_type, reading, okurigana),
    FOREIGN KEY (collection_id, entry_id) REFERENCES collection_items(collection_id, entry_id) ON DELETE CASCADE
) STRICT;

CREATE TABLE IF NOT EXISTS collection_item_overlay_custom_readings (
    collection_id INTEGER NOT NULL,
    entry_id INTEGER NOT NULL,
    reading_type TEXT NOT NULL CHECK (reading_type IN ('on', 'kun', 'nanori')),
    reading TEXT NOT NULL CHECK (length(trim(reading)) BETWEEN 1 AND 64 AND reading = trim(reading)),
    okurigana TEXT NOT NULL DEFAULT '' CHECK (length(okurigana) <= 64 AND okurigana = trim(okurigana)),
    is_primary INTEGER NOT NULL DEFAULT 0 CHECK (is_primary IN (0, 1)),
    sort_order INTEGER NOT NULL DEFAULT 0 CHECK (sort_order >= 0),
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    PRIMARY KEY (collection_id, entry_id, reading_type, reading, okurigana),
    FOREIGN KEY (collection_id, entry_id) REFERENCES collection_items(collection_id, entry_id) ON DELETE CASCADE
) STRICT;

CREATE TABLE IF NOT EXISTS collection_item_overlay_meaning_rules (
    collection_id INTEGER NOT NULL,
    entry_id INTEGER NOT NULL,
    locale TEXT NOT NULL CHECK (locale IN ('en', 'de')),
    meaning_norm TEXT NOT NULL CHECK (length(trim(meaning_norm)) BETWEEN 1 AND 256 AND meaning_norm = lower(trim(meaning_norm))),
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    PRIMARY KEY (collection_id, entry_id, locale, meaning_norm),
    FOREIGN KEY (collection_id, entry_id) REFERENCES collection_items(collection_id, entry_id) ON DELETE CASCADE
) STRICT;

-- =============================================================================
-- 4. Extend user_overlays and user_id-scoped child tables
-- =============================================================================

CREATE TABLE user_overlays_new (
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

INSERT INTO user_overlays_new (
    user_id,
    entry_id,
    meaning_mnemonic,
    reading_mnemonic,
    personal_note,
    bookmarked,
    created_at,
    updated_at
)
SELECT
    user_id,
    entry_id,
    meaning_mnemonic,
    reading_mnemonic,
    personal_note,
    bookmarked,
    created_at,
    updated_at
FROM user_overlays;

DROP TABLE user_overlays;
ALTER TABLE user_overlays_new RENAME TO user_overlays;

CREATE INDEX IF NOT EXISTS idx_user_overlays_user_updated
    ON user_overlays (user_id, updated_at DESC, entry_id);
CREATE INDEX IF NOT EXISTS idx_user_overlays_user_bookmarked
    ON user_overlays (user_id, updated_at DESC, entry_id)
    WHERE bookmarked = 1;
CREATE INDEX IF NOT EXISTS idx_user_overlays_entry_id
    ON user_overlays (entry_id);

CREATE TABLE IF NOT EXISTS user_overlay_reading_rules (
    user_id INTEGER NOT NULL,
    entry_id INTEGER NOT NULL,
    reading_type TEXT NOT NULL CHECK (reading_type IN ('on', 'kun', 'nanori')),
    reading TEXT NOT NULL CHECK (length(trim(reading)) BETWEEN 1 AND 64 AND reading = trim(reading)),
    okurigana TEXT NOT NULL DEFAULT '' CHECK (length(okurigana) <= 64 AND okurigana = trim(okurigana)),
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    PRIMARY KEY (user_id, entry_id, reading_type, reading, okurigana),
    FOREIGN KEY (user_id, entry_id) REFERENCES user_overlays(user_id, entry_id) ON DELETE CASCADE
) STRICT;

INSERT INTO user_overlay_reading_rules (
    user_id,
    entry_id,
    reading_type,
    reading,
    okurigana,
    created_at
)
SELECT
    user_id,
    entry_id,
    reading_type,
    reading,
    okurigana,
    created_at
FROM user_overlay_hidden_readings;

DROP TABLE user_overlay_hidden_readings;

CREATE TABLE IF NOT EXISTS user_overlay_custom_readings (
    user_id INTEGER NOT NULL,
    entry_id INTEGER NOT NULL,
    reading_type TEXT NOT NULL CHECK (reading_type IN ('on', 'kun', 'nanori')),
    reading TEXT NOT NULL CHECK (length(trim(reading)) BETWEEN 1 AND 64 AND reading = trim(reading)),
    okurigana TEXT NOT NULL DEFAULT '' CHECK (length(okurigana) <= 64 AND okurigana = trim(okurigana)),
    is_primary INTEGER NOT NULL DEFAULT 0 CHECK (is_primary IN (0, 1)),
    sort_order INTEGER NOT NULL DEFAULT 0 CHECK (sort_order >= 0),
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    PRIMARY KEY (user_id, entry_id, reading_type, reading, okurigana),
    FOREIGN KEY (user_id, entry_id) REFERENCES user_overlays(user_id, entry_id) ON DELETE CASCADE
) STRICT;

CREATE TABLE IF NOT EXISTS user_overlay_meaning_rules (
    user_id INTEGER NOT NULL,
    entry_id INTEGER NOT NULL,
    locale TEXT NOT NULL CHECK (locale IN ('en', 'de')),
    meaning_norm TEXT NOT NULL CHECK (length(trim(meaning_norm)) BETWEEN 1 AND 256 AND meaning_norm = lower(trim(meaning_norm))),
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    PRIMARY KEY (user_id, entry_id, locale, meaning_norm),
    FOREIGN KEY (user_id, entry_id) REFERENCES user_overlays(user_id, entry_id) ON DELETE CASCADE
) STRICT;

-- =============================================================================
-- 5. User Collection Preferences
-- =============================================================================

CREATE TABLE IF NOT EXISTS user_collection_preferences (
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    collection_id INTEGER NOT NULL REFERENCES collections(id) ON DELETE CASCADE,
    apply_personal_overlays INTEGER NOT NULL DEFAULT 1 CHECK (apply_personal_overlays IN (0, 1)),
    updated_at INTEGER NOT NULL DEFAULT (unixepoch()),
    PRIMARY KEY (user_id, collection_id)
) STRICT;

CREATE INDEX IF NOT EXISTS idx_user_collection_preferences_collection
    ON user_collection_preferences (collection_id);

COMMIT;
PRAGMA foreign_keys = ON;
PRAGMA foreign_key_check;

-- +goose Down
PRAGMA foreign_keys = OFF;
BEGIN IMMEDIATE;

DROP TABLE IF EXISTS user_collection_preferences;
DROP TABLE IF EXISTS user_overlay_meaning_rules;
DROP TABLE IF EXISTS user_overlay_custom_readings;

CREATE TABLE IF NOT EXISTS user_overlay_hidden_readings (
    user_id INTEGER NOT NULL,
    entry_id INTEGER NOT NULL,
    reading_type TEXT NOT NULL CHECK (reading_type IN ('on', 'kun', 'nanori')),
    reading TEXT NOT NULL CHECK (length(trim(reading)) BETWEEN 1 AND 64 AND reading = trim(reading)),
    okurigana TEXT NOT NULL DEFAULT '' CHECK (length(okurigana) <= 64 AND okurigana = trim(okurigana)),
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    PRIMARY KEY (user_id, entry_id, reading_type, reading, okurigana),
    FOREIGN KEY (user_id, entry_id) REFERENCES user_overlays(user_id, entry_id) ON DELETE CASCADE
) STRICT;

INSERT INTO user_overlay_hidden_readings (
    user_id,
    entry_id,
    reading_type,
    reading,
    okurigana,
    created_at
)
SELECT
    user_id,
    entry_id,
    reading_type,
    reading,
    okurigana,
    created_at
FROM user_overlay_reading_rules;

DROP TABLE IF EXISTS user_overlay_reading_rules;

CREATE TABLE user_overlays_old (
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    entry_id INTEGER NOT NULL REFERENCES lexicon_entries(id) ON DELETE CASCADE,
    meaning_mnemonic TEXT NOT NULL DEFAULT '' CHECK (length(meaning_mnemonic) <= 4000),
    reading_mnemonic TEXT NOT NULL DEFAULT '' CHECK (length(reading_mnemonic) <= 4000),
    personal_note TEXT NOT NULL DEFAULT '' CHECK (length(personal_note) <= 8000),
    bookmarked INTEGER NOT NULL DEFAULT 0 CHECK (bookmarked IN (0, 1)),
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
    created_at,
    updated_at
)
SELECT
    user_id,
    entry_id,
    meaning_mnemonic,
    reading_mnemonic,
    personal_note,
    bookmarked,
    created_at,
    updated_at
FROM user_overlays;

DROP TABLE user_overlays;
ALTER TABLE user_overlays_old RENAME TO user_overlays;

CREATE INDEX IF NOT EXISTS idx_user_overlays_user_updated
    ON user_overlays (user_id, updated_at DESC, entry_id);
CREATE INDEX IF NOT EXISTS idx_user_overlays_user_bookmarked
    ON user_overlays (user_id, updated_at DESC, entry_id)
    WHERE bookmarked = 1;
CREATE INDEX IF NOT EXISTS idx_user_overlays_entry_id
    ON user_overlays (entry_id);

DROP TABLE IF EXISTS collection_item_overlay_meaning_rules;
DROP TABLE IF EXISTS collection_item_overlay_custom_readings;
DROP TABLE IF EXISTS collection_item_overlay_reading_rules;
DROP TABLE IF EXISTS collection_item_overlay_synonyms;

-- Prune nodes deeper than 1 level before restoring the 2-level 00006 collections schema.
DELETE FROM collections
WHERE parent_collection_id IS NOT NULL
  AND parent_collection_id NOT IN (
      SELECT id FROM collections WHERE parent_collection_id IS NULL
  );

DELETE FROM collection_items
WHERE collection_id NOT IN (SELECT id FROM collections);

CREATE TABLE collections_old (
    id INTEGER PRIMARY KEY,
    public_id TEXT NOT NULL UNIQUE CHECK (length(trim(public_id)) > 0 AND public_id = trim(public_id)),
    owner_user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    kind TEXT NOT NULL DEFAULT 'deck' CHECK (kind IN ('deck', 'course')),
    parent_collection_id INTEGER,
    sort_order INTEGER CHECK (sort_order IS NULL OR sort_order >= 0),
    title TEXT NOT NULL CHECK (length(trim(title)) BETWEEN 1 AND 120 AND title = trim(title)),
    description TEXT NOT NULL DEFAULT '' CHECK (length(description) <= 2000),
    visibility TEXT CHECK (visibility IS NULL OR visibility IN ('private', 'published')),
    published_at INTEGER,
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    updated_at INTEGER NOT NULL DEFAULT (unixepoch()),
    UNIQUE (id, owner_user_id),
    UNIQUE (id, kind),
    UNIQUE (parent_collection_id, sort_order),
    FOREIGN KEY (parent_collection_id, owner_user_id) REFERENCES collections_old(id, owner_user_id) ON DELETE CASCADE,
    CHECK (parent_collection_id IS NULL OR parent_collection_id != id),
    CHECK (
        (parent_collection_id IS NULL AND sort_order IS NULL)
        OR (parent_collection_id IS NOT NULL AND kind = 'deck' AND sort_order IS NOT NULL)
    ),
    CHECK (
        (parent_collection_id IS NULL AND visibility = 'private' AND published_at IS NULL)
        OR (parent_collection_id IS NULL AND visibility = 'published' AND published_at IS NOT NULL)
        OR (parent_collection_id IS NOT NULL AND visibility IS NULL AND published_at IS NULL)
    )
) STRICT;

INSERT INTO collections_old (
    id,
    public_id,
    owner_user_id,
    kind,
    parent_collection_id,
    sort_order,
    title,
    description,
    visibility,
    published_at,
    created_at,
    updated_at
)
SELECT
    c.id,
    c.public_id,
    c.owner_user_id,
    CASE
        WHEN c.parent_collection_id IS NOT NULL THEN 'deck'
        WHEN EXISTS (SELECT 1 FROM collections ch WHERE ch.parent_collection_id = c.id) THEN 'course'
        ELSE 'deck'
    END,
    c.parent_collection_id,
    c.sort_order,
    c.title,
    c.description,
    c.visibility,
    c.published_at,
    c.created_at,
    c.updated_at
FROM collections c;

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

CREATE TABLE collection_items_old (
    collection_id INTEGER NOT NULL,
    collection_kind TEXT NOT NULL DEFAULT 'deck' CHECK (collection_kind = 'deck'),
    entry_id INTEGER NOT NULL REFERENCES lexicon_entries(id) ON DELETE CASCADE,
    sort_order INTEGER NOT NULL CHECK (sort_order >= 0),
    note TEXT NOT NULL DEFAULT '' CHECK (length(note) <= 2000),
    added_by_user_id INTEGER REFERENCES users(id) ON DELETE SET NULL,
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    updated_at INTEGER NOT NULL DEFAULT (unixepoch()),
    PRIMARY KEY (collection_id, entry_id),
    UNIQUE (collection_id, sort_order),
    FOREIGN KEY (collection_id, collection_kind) REFERENCES collections(id, kind) ON DELETE CASCADE
) STRICT;

INSERT INTO collection_items_old (
    collection_id,
    collection_kind,
    entry_id,
    sort_order,
    note,
    added_by_user_id,
    created_at,
    updated_at
)
SELECT
    ci.collection_id,
    'deck',
    ci.entry_id,
    ci.sort_order,
    substr(ci.note, 1, 2000),
    ci.added_by_user_id,
    ci.created_at,
    ci.updated_at
FROM collection_items ci
JOIN collections c ON c.id = ci.collection_id AND c.kind = 'deck';

DROP TABLE collection_items;
ALTER TABLE collection_items_old RENAME TO collection_items;

CREATE INDEX IF NOT EXISTS idx_collection_items_entry
    ON collection_items (entry_id, collection_id);
CREATE INDEX IF NOT EXISTS idx_collection_items_added_by
    ON collection_items (added_by_user_id)
    WHERE added_by_user_id IS NOT NULL;

COMMIT;
PRAGMA foreign_keys = ON;
PRAGMA foreign_key_check;
