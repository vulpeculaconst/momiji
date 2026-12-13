-- name: CountUsers :one
SELECT COUNT(*) AS total
FROM users;

-- name: CountActiveUsableAdmins :one
SELECT COUNT(*) AS total
FROM users
WHERE global_role = 'admin'
  AND disabled_at IS NULL
  AND password_hash IS NOT NULL;

-- name: GetUserByID :one
SELECT
    id, public_id, username, username_norm, email, email_norm, email_verified_at,
    display_name, global_role, password_updated_at, must_change_password,
    disabled_at, last_login_at, created_at, updated_at
FROM users
WHERE id = ?;

-- name: GetUserByPublicID :one
SELECT
    id, public_id, username, username_norm, email, email_norm, email_verified_at,
    display_name, global_role, CAST((password_hash IS NOT NULL) AS INTEGER) AS has_password, password_updated_at, must_change_password,
    disabled_at, last_login_at, created_at, updated_at
FROM users
WHERE public_id = ?;

-- name: GetUserForLoginByUsernameNorm :one
SELECT
    id, public_id, username, email, display_name, global_role,
    password_hash, must_change_password, disabled_at, created_at
FROM users
WHERE username_norm = ?;

-- name: GetUserForLoginByEmailNorm :one
SELECT
    id, public_id, username, email, display_name, global_role,
    password_hash, must_change_password, disabled_at, created_at
FROM users
WHERE email_norm = ?;

-- name: GetUserSummaryByUsernameNorm :one
SELECT
    id, public_id, username, display_name, disabled_at
FROM users
WHERE username_norm = ?;

-- name: GetUserSummaryByPublicID :one
SELECT
    id, public_id, username, display_name, disabled_at
FROM users
WHERE public_id = ?;

-- name: ListUsers :many
SELECT
    id, public_id, username, email, email_verified_at, display_name,
    global_role, must_change_password, disabled_at, last_login_at,
    created_at, updated_at
FROM users
WHERE
    (
        CAST(sqlc.narg('q') AS TEXT) IS NULL
        OR CAST(sqlc.narg('q') AS TEXT) = ''
        OR (username LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
        OR (username_norm LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
        OR (display_name LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
        OR (email_norm IS NOT NULL AND (email_norm LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\'))
    )
    AND (
        CAST(sqlc.narg('role') AS TEXT) IS NULL
        OR global_role = CAST(sqlc.narg('role') AS TEXT)
    )
    AND (
        CAST(sqlc.narg('status') AS TEXT) IS NULL
        OR (CAST(sqlc.narg('status') AS TEXT) = 'active' AND disabled_at IS NULL)
        OR (CAST(sqlc.narg('status') AS TEXT) = 'disabled' AND disabled_at IS NOT NULL)
    )
    AND (
        CAST(sqlc.narg('cursor') AS TEXT) IS NULL
        OR public_id > CAST(sqlc.narg('cursor') AS TEXT)
    )
ORDER BY public_id ASC
LIMIT CAST(sqlc.arg('limit') AS INTEGER);

-- name: CountUsersFiltered :one
SELECT COUNT(*) AS total
FROM users
WHERE
    (
        CAST(sqlc.narg('q') AS TEXT) IS NULL
        OR CAST(sqlc.narg('q') AS TEXT) = ''
        OR (username LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
        OR (username_norm LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
        OR (display_name LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
        OR (email_norm IS NOT NULL AND (email_norm LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\'))
    )
    AND (
        CAST(sqlc.narg('role') AS TEXT) IS NULL
        OR global_role = CAST(sqlc.narg('role') AS TEXT)
    )
    AND (
        CAST(sqlc.narg('status') AS TEXT) IS NULL
        OR (CAST(sqlc.narg('status') AS TEXT) = 'active' AND disabled_at IS NULL)
        OR (CAST(sqlc.narg('status') AS TEXT) = 'disabled' AND disabled_at IS NOT NULL)
    );

-- name: CreateUser :one
INSERT INTO users (
    public_id, username, username_norm, email, email_norm,
    display_name, global_role, password_hash, password_updated_at,
    must_change_password
)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
RETURNING
    id, public_id, username, username_norm, email, email_norm, email_verified_at,
    display_name, global_role, password_updated_at, must_change_password,
    disabled_at, last_login_at, created_at, updated_at;

-- name: UpdateUserLastLogin :execrows
UPDATE users
SET last_login_at = ?, updated_at = ?
WHERE id = ?
  AND disabled_at IS NULL;

-- name: AdminUpdateUser :execrows
UPDATE users
SET
    global_role = ?,
    display_name = ?,
    email = ?,
    email_norm = ?,
    email_verified_at = ?,
    must_change_password = ?,
    disabled_at = ?,
    updated_at = ?
WHERE id = ?;

-- name: UpdateUserPasswordByID :execrows
UPDATE users
SET
    password_hash = ?,
    password_updated_at = ?,
    must_change_password = 0,
    updated_at = ?
WHERE id = ?;

-- name: AdminUpdateUserPassword :execrows
UPDATE users
SET
    password_hash = ?,
    password_updated_at = ?,
    must_change_password = ?,
    updated_at = ?
WHERE id = ?;

-- name: GetOwnProfile :one
SELECT
    id, public_id, username, email, email_verified_at, display_name,
    global_role, must_change_password, last_login_at, created_at, updated_at
FROM users
WHERE id = ?;

-- name: GetOwnPasswordHash :one
SELECT password_hash
FROM users
WHERE id = ?;

-- name: UpdateOwnProfile :execrows
UPDATE users
SET
    display_name = ?,
    email = ?,
    email_norm = ?,
    email_verified_at = ?,
    updated_at = ?
WHERE id = ?
  AND disabled_at IS NULL;

-- name: UpdateOwnPassword :execrows
UPDATE users
SET
    password_hash = ?,
    password_updated_at = ?,
    must_change_password = 0,
    updated_at = ?
WHERE id = ?
  AND disabled_at IS NULL;
