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
