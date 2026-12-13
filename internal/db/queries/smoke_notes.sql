-- name: ListSmokeNotes :many
SELECT id, body, created_at
FROM smoke_notes
ORDER BY id DESC
LIMIT 50;

-- name: CreateSmokeNote :one
INSERT INTO smoke_notes (body)
VALUES (?)
RETURNING id, body, created_at;

-- name: DeleteSmokeNote :execrows
DELETE FROM smoke_notes
WHERE id = ?;
