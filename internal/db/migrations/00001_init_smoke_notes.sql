-- +goose Up
CREATE TABLE IF NOT EXISTS smoke_notes (
    id INTEGER PRIMARY KEY,
    body TEXT NOT NULL CHECK (length(trim(body)) > 0),
    created_at INTEGER NOT NULL DEFAULT (unixepoch())
) STRICT;

-- +goose Down
DROP TABLE IF EXISTS smoke_notes;
