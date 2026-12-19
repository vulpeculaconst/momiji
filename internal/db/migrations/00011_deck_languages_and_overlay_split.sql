-- +goose NO TRANSACTION
-- +goose Up
PRAGMA foreign_keys = OFF;
BEGIN IMMEDIATE;

-- =============================================================================
-- 1. Rebuild collections: drop allow_learner_* policy columns, add root primary_locale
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
    CASE WHEN parent_collection_id IS NULL THEN 'en' ELSE NULL END,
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
-- 2. Root collection enabled locales (normalized for arbitrary future locales)
-- =============================================================================

CREATE TABLE IF NOT EXISTS collection_locales (
    collection_id INTEGER NOT NULL REFERENCES collections(id) ON DELETE CASCADE,
    locale TEXT NOT NULL CHECK (length(trim(locale)) BETWEEN 2 AND 16 AND locale = lower(trim(locale))),
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    PRIMARY KEY (collection_id, locale)
) STRICT;

INSERT INTO collection_locales (collection_id, locale, created_at)
SELECT id, primary_locale, created_at
FROM collections
WHERE parent_collection_id IS NULL;

-- =============================================================================
-- 3. Per-locale deck-item overlay translations + rebuild collection_items
-- =============================================================================

CREATE TABLE IF NOT EXISTS collection_item_overlay_translations (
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

INSERT INTO collection_item_overlay_translations (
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
    collection_id,
    entry_id,
    'en',
    meaning_selection_mode,
    meaning_mnemonic,
    reading_mnemonic,
    created_at,
    updated_at
FROM collection_items
WHERE meaning_selection_mode != 'all_except_hidden'
   OR meaning_mnemonic != ''
   OR reading_mnemonic != '';

CREATE TABLE collection_items_new (
    collection_id INTEGER NOT NULL REFERENCES collections(id) ON DELETE CASCADE,
    entry_id INTEGER NOT NULL REFERENCES lexicon_entries(id) ON DELETE CASCADE,
    sort_order INTEGER NOT NULL CHECK (sort_order >= 0),
    note TEXT NOT NULL DEFAULT '' CHECK (length(note) <= 8000),
    reading_selection_mode TEXT NOT NULL DEFAULT 'all_except_hidden' CHECK (reading_selection_mode IN ('all_except_hidden', 'selected_only')),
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
    reading_selection_mode,
    added_by_user_id,
    created_at,
    updated_at
)
SELECT
    collection_id,
    entry_id,
    sort_order,
    note,
    reading_selection_mode,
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
-- 4. Rebuild collection_item_overlay_synonyms with locale scope
-- =============================================================================

CREATE TABLE collection_item_overlay_synonyms_new (
    collection_id INTEGER NOT NULL,
    entry_id INTEGER NOT NULL,
    locale TEXT NOT NULL CHECK (length(trim(locale)) BETWEEN 2 AND 16 AND locale = lower(trim(locale))),
    synonym_norm TEXT NOT NULL CHECK (length(trim(synonym_norm)) BETWEEN 1 AND 80 AND synonym_norm = lower(trim(synonym_norm))),
    synonym TEXT NOT NULL CHECK (length(trim(synonym)) BETWEEN 1 AND 80 AND synonym = trim(synonym)),
    sort_order INTEGER NOT NULL DEFAULT 0 CHECK (sort_order >= 0),
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    PRIMARY KEY (collection_id, entry_id, locale, synonym_norm),
    UNIQUE (collection_id, entry_id, locale, sort_order),
    FOREIGN KEY (collection_id, entry_id) REFERENCES collection_items(collection_id, entry_id) ON DELETE CASCADE
) STRICT;

INSERT INTO collection_item_overlay_synonyms_new (
    collection_id,
    entry_id,
    locale,
    synonym_norm,
    synonym,
    sort_order,
    created_at
)
SELECT
    collection_id,
    entry_id,
    'en',
    synonym_norm,
    synonym,
    sort_order,
    created_at
FROM collection_item_overlay_synonyms;

DROP TABLE collection_item_overlay_synonyms;
ALTER TABLE collection_item_overlay_synonyms_new RENAME TO collection_item_overlay_synonyms;

-- =============================================================================
-- 4b. Rebuild collection_item_overlay_meaning_rules with extensible locale CHECK
-- =============================================================================

CREATE TABLE collection_item_overlay_meaning_rules_new (
    collection_id INTEGER NOT NULL,
    entry_id INTEGER NOT NULL,
    locale TEXT NOT NULL CHECK (length(trim(locale)) BETWEEN 2 AND 16 AND locale = lower(trim(locale))),
    meaning_norm TEXT NOT NULL CHECK (length(trim(meaning_norm)) BETWEEN 1 AND 256 AND meaning_norm = lower(trim(meaning_norm))),
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    PRIMARY KEY (collection_id, entry_id, locale, meaning_norm),
    FOREIGN KEY (collection_id, entry_id) REFERENCES collection_items(collection_id, entry_id) ON DELETE CASCADE
) STRICT;

INSERT INTO collection_item_overlay_meaning_rules_new (
    collection_id,
    entry_id,
    locale,
    meaning_norm,
    created_at
)
SELECT
    collection_id,
    entry_id,
    locale,
    meaning_norm,
    created_at
FROM collection_item_overlay_meaning_rules;

DROP TABLE collection_item_overlay_meaning_rules;
ALTER TABLE collection_item_overlay_meaning_rules_new RENAME TO collection_item_overlay_meaning_rules;

-- =============================================================================
-- 5. Drop unused user_collection_preferences table
-- =============================================================================

DROP TABLE IF EXISTS user_collection_preferences;

COMMIT;
PRAGMA foreign_keys = ON;
PRAGMA foreign_key_check;

-- +goose Down
PRAGMA foreign_keys = OFF;
BEGIN IMMEDIATE;

CREATE TABLE IF NOT EXISTS user_collection_preferences (
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    collection_id INTEGER NOT NULL REFERENCES collections(id) ON DELETE CASCADE,
    apply_personal_overlays INTEGER NOT NULL DEFAULT 1 CHECK (apply_personal_overlays IN (0, 1)),
    updated_at INTEGER NOT NULL DEFAULT (unixepoch()),
    PRIMARY KEY (user_id, collection_id)
) STRICT;

CREATE INDEX IF NOT EXISTS idx_user_collection_preferences_collection
    ON user_collection_preferences (collection_id);

CREATE TABLE collection_item_overlay_synonyms_old (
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

INSERT INTO collection_item_overlay_synonyms_old (
    collection_id,
    entry_id,
    synonym_norm,
    synonym,
    sort_order,
    created_at
)
SELECT
    collection_id,
    entry_id,
    synonym_norm,
    synonym,
    ROW_NUMBER() OVER (PARTITION BY collection_id, entry_id ORDER BY locale ASC, sort_order ASC, synonym_norm ASC) - 1,
    created_at
FROM (
    SELECT
        collection_id,
        entry_id,
        locale,
        synonym_norm,
        synonym,
        sort_order,
        created_at,
        ROW_NUMBER() OVER (PARTITION BY collection_id, entry_id, synonym_norm ORDER BY CASE WHEN locale = 'en' THEN 0 ELSE 1 END, locale ASC) AS rn
    FROM collection_item_overlay_synonyms
)
WHERE rn = 1;

DROP TABLE collection_item_overlay_synonyms;
ALTER TABLE collection_item_overlay_synonyms_old RENAME TO collection_item_overlay_synonyms;

CREATE TABLE collection_items_old (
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

INSERT INTO collection_items_old (
    collection_id,
    entry_id,
    sort_order,
    note,
    reading_selection_mode,
    meaning_selection_mode,
    meaning_mnemonic,
    reading_mnemonic,
    added_by_user_id,
    created_at,
    updated_at
)
SELECT
    ci.collection_id,
    ci.entry_id,
    ci.sort_order,
    ci.note,
    ci.reading_selection_mode,
    COALESCE(tr.meaning_selection_mode, 'all_except_hidden'),
    COALESCE(tr.meaning_mnemonic, ''),
    COALESCE(tr.reading_mnemonic, ''),
    ci.added_by_user_id,
    ci.created_at,
    ci.updated_at
FROM collection_items ci
LEFT JOIN (
    SELECT
        collection_id,
        entry_id,
        meaning_selection_mode,
        meaning_mnemonic,
        reading_mnemonic,
        ROW_NUMBER() OVER (PARTITION BY collection_id, entry_id ORDER BY CASE WHEN locale = 'en' THEN 0 ELSE 1 END, locale ASC) AS rn
    FROM collection_item_overlay_translations
) tr ON tr.collection_id = ci.collection_id AND tr.entry_id = ci.entry_id AND tr.rn = 1;

DROP TABLE collection_item_overlay_translations;
DROP TABLE collection_items;
ALTER TABLE collection_items_old RENAME TO collection_items;

CREATE INDEX IF NOT EXISTS idx_collection_items_entry
    ON collection_items (entry_id, collection_id);
CREATE INDEX IF NOT EXISTS idx_collection_items_added_by
    ON collection_items (added_by_user_id)
    WHERE added_by_user_id IS NOT NULL;

DROP TABLE IF EXISTS collection_locales;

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
    allow_learner_overlays INTEGER CHECK (allow_learner_overlays IS NULL OR allow_learner_overlays IN (0, 1)),
    allow_learner_readings INTEGER CHECK (allow_learner_readings IS NULL OR allow_learner_readings IN (0, 1)),
    allow_learner_meanings INTEGER CHECK (allow_learner_meanings IS NULL OR allow_learner_meanings IN (0, 1)),
    allow_learner_mnemonics INTEGER CHECK (allow_learner_mnemonics IS NULL OR allow_learner_mnemonics IN (0, 1)),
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
    default_include_components,
    default_skip_earlier_items,
    CASE WHEN parent_collection_id IS NULL THEN 1 ELSE NULL END,
    CASE WHEN parent_collection_id IS NULL THEN 1 ELSE NULL END,
    CASE WHEN parent_collection_id IS NULL THEN 1 ELSE NULL END,
    CASE WHEN parent_collection_id IS NULL THEN 1 ELSE NULL END,
    created_at,
    updated_at
FROM collections;

DROP TABLE collections;
ALTER TABLE collections_old RENAME TO collections;

CREATE TABLE collection_item_overlay_meaning_rules_old (
    collection_id INTEGER NOT NULL,
    entry_id INTEGER NOT NULL,
    locale TEXT NOT NULL CHECK (locale IN ('en', 'de')),
    meaning_norm TEXT NOT NULL CHECK (length(trim(meaning_norm)) BETWEEN 1 AND 256 AND meaning_norm = lower(trim(meaning_norm))),
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    PRIMARY KEY (collection_id, entry_id, locale, meaning_norm),
    FOREIGN KEY (collection_id, entry_id) REFERENCES collection_items(collection_id, entry_id) ON DELETE CASCADE
) STRICT;

INSERT INTO collection_item_overlay_meaning_rules_old (
    collection_id,
    entry_id,
    locale,
    meaning_norm,
    created_at
)
SELECT
    collection_id,
    entry_id,
    locale,
    meaning_norm,
    created_at
FROM collection_item_overlay_meaning_rules
WHERE locale IN ('en', 'de');

DROP TABLE collection_item_overlay_meaning_rules;
ALTER TABLE collection_item_overlay_meaning_rules_old RENAME TO collection_item_overlay_meaning_rules;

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

COMMIT;
PRAGMA foreign_keys = ON;
PRAGMA foreign_key_check;
