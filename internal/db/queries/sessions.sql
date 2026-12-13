-- name: CreateSession :one
INSERT INTO sessions (
    public_id, user_id, token_hash, kind, auth_method,
    label, created_at, last_seen_at, idle_expires_at, expires_at
)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
RETURNING id, public_id, user_id, kind, auth_method, label, created_at, last_seen_at, idle_expires_at, expires_at;

-- name: GetSessionWithUserByTokenHash :one
SELECT
    s.id AS session_id,
    s.public_id AS session_public_id,
    s.user_id,
    s.kind AS session_kind,
    s.auth_method,
    s.label,
    s.created_at AS session_created_at,
    s.last_seen_at,
    s.idle_expires_at,
    s.expires_at,
    u.public_id AS user_public_id,
    u.username,
    u.email,
    u.display_name,
    u.global_role,
    u.must_change_password,
    u.disabled_at
FROM sessions s
JOIN users u ON u.id = s.user_id
WHERE s.token_hash = ?;

-- name: TouchSessionByID :execrows
UPDATE sessions
SET
    last_seen_at = ?,
    idle_expires_at = ?
WHERE id = ?
  AND expires_at > ?
  AND idle_expires_at > ?;

-- name: DeleteSessionByTokenHash :execrows
DELETE FROM sessions
WHERE token_hash = ?;

-- name: DeleteAllSessionsByUserID :execrows
DELETE FROM sessions
WHERE user_id = ?;

-- name: DeleteExpiredSessions :execrows
DELETE FROM sessions
WHERE expires_at <= ? OR idle_expires_at <= ?;

-- name: ListOwnSessions :many
SELECT
    id, public_id, kind, auth_method, label,
    created_at, last_seen_at, idle_expires_at, expires_at
FROM sessions
WHERE user_id = ?
  AND expires_at > ?
  AND idle_expires_at > ?
ORDER BY last_seen_at DESC, id DESC
LIMIT 100;

-- name: DeleteOwnSessionByPublicID :execrows
DELETE FROM sessions
WHERE public_id = ? AND user_id = ?;

-- name: DeleteOwnOtherSessions :execrows
DELETE FROM sessions
WHERE user_id = ? AND id != ?;

-- name: PruneExcessSessionsForUser :execrows
DELETE FROM sessions
WHERE sessions.user_id = ?
  AND sessions.id NOT IN (
      SELECT s2.id
      FROM sessions AS s2
      WHERE s2.user_id = ?
      ORDER BY s2.last_seen_at DESC, s2.id DESC
      LIMIT CAST(sqlc.arg('keep') AS INTEGER)
  );
