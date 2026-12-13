-- name: CreatePasswordResetToken :one
INSERT INTO password_reset_tokens (
    public_id, user_id, token_hash, source, created_by_user_id, expires_at, created_at
)
VALUES (?, ?, ?, ?, ?, ?, ?)
RETURNING id, public_id, user_id, source, created_by_user_id, expires_at, used_at, revoked_at, created_at;

-- name: GetPasswordResetTokenByHash :one
SELECT
    prt.id,
    prt.public_id,
    prt.user_id,
    prt.source,
    prt.expires_at,
    prt.used_at,
    prt.revoked_at,
    u.public_id AS user_public_id,
    u.disabled_at AS user_disabled_at
FROM password_reset_tokens prt
JOIN users u ON u.id = prt.user_id
WHERE prt.token_hash = ?;

-- name: ConsumePasswordResetToken :execrows
UPDATE password_reset_tokens
SET used_at = ?
WHERE id = ?
  AND used_at IS NULL
  AND revoked_at IS NULL
  AND expires_at > ?;

-- name: RevokeActiveResetTokensForUser :execrows
UPDATE password_reset_tokens
SET revoked_at = ?
WHERE user_id = ?
  AND used_at IS NULL
  AND revoked_at IS NULL;

-- name: DeleteExpiredPasswordResetTokens :execrows
DELETE FROM password_reset_tokens
WHERE expires_at <= ?
  OR (used_at IS NOT NULL AND used_at <= ?)
  OR (revoked_at IS NOT NULL AND revoked_at <= ?);
