-- +goose Up
-- =============================================================================
-- User Overlays (strictly private per user, locale-agnostic)
-- =============================================================================

CREATE TABLE IF NOT EXISTS user_overlays (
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

CREATE INDEX IF NOT EXISTS idx_user_overlays_user_updated
    ON user_overlays (user_id, updated_at DESC, entry_id);
CREATE INDEX IF NOT EXISTS idx_user_overlays_user_bookmarked
    ON user_overlays (user_id, updated_at DESC, entry_id)
    WHERE bookmarked = 1;
CREATE INDEX IF NOT EXISTS idx_user_overlays_entry_id
    ON user_overlays (entry_id);

CREATE TABLE IF NOT EXISTS user_overlay_synonyms (
    user_id INTEGER NOT NULL,
    entry_id INTEGER NOT NULL,
    synonym TEXT NOT NULL CHECK (length(trim(synonym)) BETWEEN 1 AND 80 AND synonym = trim(synonym)),
    synonym_norm TEXT NOT NULL CHECK (length(trim(synonym_norm)) BETWEEN 1 AND 80 AND synonym_norm = lower(trim(synonym_norm))),
    sort_order INTEGER NOT NULL DEFAULT 0 CHECK (sort_order >= 0),
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    PRIMARY KEY (user_id, entry_id, synonym_norm),
    UNIQUE (user_id, entry_id, sort_order),
    FOREIGN KEY (user_id, entry_id) REFERENCES user_overlays(user_id, entry_id) ON DELETE CASCADE
) STRICT;

CREATE INDEX IF NOT EXISTS idx_user_overlay_synonyms_user_norm
    ON user_overlay_synonyms (user_id, synonym_norm, entry_id);

CREATE TABLE IF NOT EXISTS user_overlay_tags (
    user_id INTEGER NOT NULL,
    entry_id INTEGER NOT NULL,
    tag TEXT NOT NULL CHECK (length(trim(tag)) BETWEEN 1 AND 48 AND tag = trim(tag)),
    tag_norm TEXT NOT NULL CHECK (length(trim(tag_norm)) BETWEEN 1 AND 48 AND tag_norm = lower(trim(tag_norm))),
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    PRIMARY KEY (user_id, entry_id, tag_norm),
    FOREIGN KEY (user_id, entry_id) REFERENCES user_overlays(user_id, entry_id) ON DELETE CASCADE
) STRICT;

CREATE INDEX IF NOT EXISTS idx_user_overlay_tags_user_tag
    ON user_overlay_tags (user_id, tag_norm, entry_id);

-- Natural reading identity matching kanji_readings UNIQUE (kanji_id, reading_type, reading, okurigana).
-- Intentionally NO FK to kanji_readings so DeleteKanjiReadingsForSync replace syncs never wipe user data.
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

-- =============================================================================
-- Unified Collections / Courses (owned 2-level hierarchy + ReBAC + subscriptions)
-- =============================================================================

CREATE TABLE IF NOT EXISTS collections (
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
    FOREIGN KEY (parent_collection_id, owner_user_id) REFERENCES collections(id, owner_user_id) ON DELETE CASCADE,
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

-- Non-partial index serves both owner root listing (parent_collection_id IS NULL) and users(id) ON DELETE RESTRICT.
CREATE INDEX IF NOT EXISTS idx_collections_owner_parent_updated
    ON collections (owner_user_id, parent_collection_id, updated_at DESC, public_id ASC);
CREATE INDEX IF NOT EXISTS idx_collections_published_updated
    ON collections (published_at DESC, public_id ASC)
    WHERE parent_collection_id IS NULL AND visibility = 'published';
CREATE INDEX IF NOT EXISTS idx_collections_root_updated
    ON collections (updated_at DESC, public_id ASC)
    WHERE parent_collection_id IS NULL;

CREATE TABLE IF NOT EXISTS collection_members (
    collection_id INTEGER NOT NULL REFERENCES collections(id) ON DELETE CASCADE,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role TEXT NOT NULL CHECK (role IN ('viewer', 'editor')),
    added_by_user_id INTEGER REFERENCES users(id) ON DELETE SET NULL,
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    updated_at INTEGER NOT NULL DEFAULT (unixepoch()),
    PRIMARY KEY (collection_id, user_id)
) STRICT;

CREATE INDEX IF NOT EXISTS idx_collection_members_user
    ON collection_members (user_id, created_at DESC, collection_id);
CREATE INDEX IF NOT EXISTS idx_collection_members_added_by
    ON collection_members (added_by_user_id)
    WHERE added_by_user_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS collection_subscriptions (
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    collection_id INTEGER NOT NULL REFERENCES collections(id) ON DELETE CASCADE,
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    PRIMARY KEY (user_id, collection_id)
) STRICT;

CREATE INDEX IF NOT EXISTS idx_collection_subscriptions_collection
    ON collection_subscriptions (collection_id);

CREATE TABLE IF NOT EXISTS collection_items (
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

CREATE INDEX IF NOT EXISTS idx_collection_items_entry
    ON collection_items (entry_id, collection_id);
CREATE INDEX IF NOT EXISTS idx_collection_items_added_by
    ON collection_items (added_by_user_id)
    WHERE added_by_user_id IS NOT NULL;

-- +goose Down
DROP TABLE IF EXISTS collection_items;
DROP TABLE IF EXISTS collection_subscriptions;
DROP TABLE IF EXISTS collection_members;
DELETE FROM collections WHERE parent_collection_id IS NOT NULL;
DROP TABLE IF EXISTS collections;
DROP TABLE IF EXISTS user_overlay_hidden_readings;
DROP TABLE IF EXISTS user_overlay_tags;
DROP TABLE IF EXISTS user_overlay_synonyms;
DROP TABLE IF EXISTS user_overlays;
