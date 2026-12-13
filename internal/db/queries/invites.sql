-- name: CreateRegistrationInvite :one
INSERT INTO registration_invites (
    public_id, token_hash, granted_role, note, max_uses,
    expires_at, created_by_user_id, created_at
)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)
RETURNING id, public_id, granted_role, note, max_uses, use_count, expires_at, created_by_user_id, revoked_at, revoked_by_user_id, created_at;

-- name: GetRegistrationInviteByTokenHash :one
SELECT
    id, public_id, granted_role, note, max_uses, use_count,
    expires_at, created_by_user_id, revoked_at, revoked_by_user_id, created_at
FROM registration_invites
WHERE token_hash = ?;

-- name: GetRegistrationInviteByPublicID :one
SELECT
    id, public_id, granted_role, note, max_uses, use_count,
    expires_at, created_by_user_id, revoked_at, revoked_by_user_id, created_at
FROM registration_invites
WHERE public_id = ?;

-- name: ListRegistrationInvites :many
SELECT
    ri.id, ri.public_id, ri.granted_role, ri.note, ri.max_uses, ri.use_count,
    ri.expires_at, ri.revoked_at, ri.created_at,
    cu.public_id AS created_by_public_id,
    cu.username AS created_by_username
FROM registration_invites ri
LEFT JOIN users cu ON cu.id = ri.created_by_user_id
ORDER BY ri.created_at DESC, ri.id DESC
LIMIT CAST(sqlc.arg('limit') AS INTEGER);

-- name: CountRegistrationInvites :one
SELECT COUNT(*) AS total
FROM registration_invites;

-- name: IncrementInviteUseCount :execrows
UPDATE registration_invites
SET use_count = use_count + 1
WHERE id = ?
  AND revoked_at IS NULL
  AND (expires_at IS NULL OR expires_at > ?)
  AND (max_uses IS NULL OR use_count < max_uses);

-- name: RevokeRegistrationInviteByPublicID :execrows
UPDATE registration_invites
SET
    revoked_at = ?,
    revoked_by_user_id = ?
WHERE public_id = ?
  AND revoked_at IS NULL;
