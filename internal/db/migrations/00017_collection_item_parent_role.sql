-- +goose NO TRANSACTION
-- +goose Up
PRAGMA foreign_keys = OFF;
BEGIN IMMEDIATE;

-- =============================================================================
-- Rebuild collection_items: add nullable parent_role ('vocab' | 'component')
-- (Never rename collection_items to _old first; drop then rename _new so
--  all 5 collection_item_overlay_* FKs stay bound to collection_items.)
-- =============================================================================

CREATE TABLE collection_items_new (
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
    collection_id,
    entry_id,
    parent_entry_id,
    CASE WHEN parent_entry_id IS NOT NULL THEN 'vocab' ELSE NULL END,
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
CREATE INDEX IF NOT EXISTS idx_collection_items_collection_parent_sort
    ON collection_items (collection_id, parent_entry_id, sort_order)
    WHERE parent_entry_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_collection_items_parent_entry
    ON collection_items (parent_entry_id)
    WHERE parent_entry_id IS NOT NULL;

-- Ensure canonical kanji deletion clears both parent_entry_id and parent_role atomically
-- before ON DELETE SET NULL runs so the (parent_entry_id, parent_role) CHECK never fails.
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

COMMIT;
PRAGMA foreign_keys = ON;
PRAGMA foreign_key_check;

-- +goose Down
PRAGMA foreign_keys = OFF;
BEGIN IMMEDIATE;

DROP TRIGGER IF EXISTS trg_lexicon_entries_before_delete_detach_collection_items;
DROP TRIGGER IF EXISTS trg_kanji_before_delete_detach_collection_items;

-- Rebuild collection_items without parent_role (detaching non-vocab component children
-- while preserving vocab parent_entry_id and all 5 overlay FKs).
CREATE TABLE collection_items_old (
    collection_id INTEGER NOT NULL REFERENCES collections(id) ON DELETE CASCADE,
    entry_id INTEGER NOT NULL REFERENCES lexicon_entries(id) ON DELETE CASCADE,
    parent_entry_id INTEGER REFERENCES kanji(id) ON DELETE SET NULL,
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
    CASE WHEN parent_role = 'vocab' THEN parent_entry_id ELSE NULL END,
    sort_order,
    note,
    reading_selection_mode,
    added_by_user_id,
    created_at,
    updated_at
FROM collection_items;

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

COMMIT;
PRAGMA foreign_keys = ON;
PRAGMA foreign_key_check;
