-- =============================================================================
-- Collections / Courses - Root & Unit Metadata CRUD
-- =============================================================================

-- name: CreateCollection :one
INSERT INTO collections (
    public_id,
    owner_user_id,
    kind,
    parent_collection_id,
    sort_order,
    title,
    description,
    visibility,
    published_at,
    created_at,
    updated_at
)
VALUES (?, ?, ?, NULL, NULL, ?, ?, ?, ?, ?, ?)
RETURNING
    id,
    public_id,
    owner_user_id,
    kind,
    parent_collection_id,
    sort_order,
    title,
    description,
    visibility,
    published_at,
    created_at,
    updated_at;

-- name: CreateCollectionUnit :one
INSERT INTO collections (
    public_id,
    owner_user_id,
    kind,
    parent_collection_id,
    sort_order,
    title,
    description,
    visibility,
    published_at,
    created_at,
    updated_at
)
VALUES (
    sqlc.arg('public_id'),
    sqlc.arg('owner_user_id'),
    'deck',
    CAST(sqlc.arg('parent_collection_id') AS INTEGER),
    CAST(sqlc.arg('sort_order') AS INTEGER),
    sqlc.arg('title'),
    sqlc.arg('description'),
    NULL,
    NULL,
    sqlc.arg('created_at'),
    sqlc.arg('updated_at')
)
RETURNING
    id,
    public_id,
    owner_user_id,
    kind,
    parent_collection_id,
    sort_order,
    title,
    description,
    visibility,
    published_at,
    created_at,
    updated_at;

-- name: CountOwnedRootCollections :one
SELECT COUNT(*) AS total
FROM collections
WHERE owner_user_id = ?
  AND parent_collection_id IS NULL;

-- name: GetCollectionByPublicID :one
SELECT
    c.id,
    c.public_id,
    c.owner_user_id,
    u.public_id AS owner_public_id,
    u.username AS owner_username,
    u.display_name AS owner_display_name,
    c.kind,
    c.parent_collection_id,
    c.sort_order,
    c.title,
    c.description,
    c.visibility,
    c.published_at,
    c.created_at,
    c.updated_at
FROM collections c
JOIN users u ON u.id = c.owner_user_id
WHERE c.public_id = ?;

-- name: GetCollectionByID :one
SELECT
    c.id,
    c.public_id,
    c.owner_user_id,
    u.public_id AS owner_public_id,
    u.username AS owner_username,
    u.display_name AS owner_display_name,
    c.kind,
    c.parent_collection_id,
    c.sort_order,
    c.title,
    c.description,
    c.visibility,
    c.published_at,
    c.created_at,
    c.updated_at
FROM collections c
JOIN users u ON u.id = c.owner_user_id
WHERE c.id = ?;

-- UpdateCollection intentionally never mutates kind, parent_collection_id, or owner_user_id.
-- name: UpdateCollection :execrows
UPDATE collections
SET
    title = ?,
    description = ?,
    visibility = ?,
    published_at = ?,
    updated_at = ?
WHERE id = ?;

-- name: TouchCollectionUpdatedAt :execrows
UPDATE collections
SET updated_at = ?
WHERE id = ?;

-- name: DeleteCollectionByID :execrows
DELETE FROM collections
WHERE id = ?;

-- =============================================================================
-- Root Collection Listings & Counts (parent_collection_id IS NULL)
-- =============================================================================

-- name: ListOwnedCollections :many
SELECT
    c.id,
    c.public_id,
    c.owner_user_id,
    u.public_id AS owner_public_id,
    u.username AS owner_username,
    u.display_name AS owner_display_name,
    c.kind,
    c.title,
    c.description,
    c.visibility,
    c.published_at,
    c.created_at,
    c.updated_at
FROM collections c
JOIN users u ON u.id = c.owner_user_id
WHERE c.owner_user_id = sqlc.arg('user_id')
  AND c.parent_collection_id IS NULL
  AND (
      CAST(sqlc.narg('kind') AS TEXT) IS NULL
      OR c.kind = CAST(sqlc.narg('kind') AS TEXT)
  )
  AND (
      CAST(sqlc.narg('q') AS TEXT) IS NULL
      OR CAST(sqlc.narg('q') AS TEXT) = ''
      OR (c.title LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
      OR (c.description LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
  )
  AND (
      CAST(sqlc.narg('cursor_public_id') AS TEXT) IS NULL
      OR c.updated_at < CAST(sqlc.narg('cursor_updated_at') AS INTEGER)
      OR (
          c.updated_at = CAST(sqlc.narg('cursor_updated_at') AS INTEGER)
          AND c.public_id > CAST(sqlc.narg('cursor_public_id') AS TEXT)
      )
  )
ORDER BY c.updated_at DESC, c.public_id ASC
LIMIT CAST(sqlc.arg('limit') AS INTEGER);

-- name: CountOwnedCollections :one
SELECT COUNT(*) AS total
FROM collections c
WHERE c.owner_user_id = sqlc.arg('user_id')
  AND c.parent_collection_id IS NULL
  AND (
      CAST(sqlc.narg('kind') AS TEXT) IS NULL
      OR c.kind = CAST(sqlc.narg('kind') AS TEXT)
  )
  AND (
      CAST(sqlc.narg('q') AS TEXT) IS NULL
      OR CAST(sqlc.narg('q') AS TEXT) = ''
      OR (c.title LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
      OR (c.description LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
  );

-- name: ListSharedCollections :many
SELECT
    c.id,
    c.public_id,
    c.owner_user_id,
    u.public_id AS owner_public_id,
    u.username AS owner_username,
    u.display_name AS owner_display_name,
    c.kind,
    c.title,
    c.description,
    c.visibility,
    c.published_at,
    c.created_at,
    c.updated_at
FROM collections c
JOIN collection_members cm ON cm.collection_id = c.id
JOIN users u ON u.id = c.owner_user_id
WHERE cm.user_id = sqlc.arg('user_id')
  AND c.parent_collection_id IS NULL
  AND (
      CAST(sqlc.narg('kind') AS TEXT) IS NULL
      OR c.kind = CAST(sqlc.narg('kind') AS TEXT)
  )
  AND (
      CAST(sqlc.narg('editable_only') AS INTEGER) IS NULL
      OR CAST(sqlc.narg('editable_only') AS INTEGER) = 0
      OR cm.role = 'editor'
      OR (CAST(sqlc.arg('is_admin') AS INTEGER) = 1 AND c.visibility = 'published')
  )
  AND (
      CAST(sqlc.narg('q') AS TEXT) IS NULL
      OR CAST(sqlc.narg('q') AS TEXT) = ''
      OR (c.title LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
      OR (c.description LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
  )
  AND (
      CAST(sqlc.narg('cursor_public_id') AS TEXT) IS NULL
      OR c.updated_at < CAST(sqlc.narg('cursor_updated_at') AS INTEGER)
      OR (
          c.updated_at = CAST(sqlc.narg('cursor_updated_at') AS INTEGER)
          AND c.public_id > CAST(sqlc.narg('cursor_public_id') AS TEXT)
      )
  )
ORDER BY c.updated_at DESC, c.public_id ASC
LIMIT CAST(sqlc.arg('limit') AS INTEGER);

-- name: CountSharedCollections :one
SELECT COUNT(*) AS total
FROM collections c
JOIN collection_members cm ON cm.collection_id = c.id
WHERE cm.user_id = sqlc.arg('user_id')
  AND c.parent_collection_id IS NULL
  AND (
      CAST(sqlc.narg('kind') AS TEXT) IS NULL
      OR c.kind = CAST(sqlc.narg('kind') AS TEXT)
  )
  AND (
      CAST(sqlc.narg('editable_only') AS INTEGER) IS NULL
      OR CAST(sqlc.narg('editable_only') AS INTEGER) = 0
      OR cm.role = 'editor'
      OR (CAST(sqlc.arg('is_admin') AS INTEGER) = 1 AND c.visibility = 'published')
  )
  AND (
      CAST(sqlc.narg('q') AS TEXT) IS NULL
      OR CAST(sqlc.narg('q') AS TEXT) = ''
      OR (c.title LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
      OR (c.description LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
  );

-- name: ListSubscribedCollections :many
SELECT
    c.id,
    c.public_id,
    c.owner_user_id,
    u.public_id AS owner_public_id,
    u.username AS owner_username,
    u.display_name AS owner_display_name,
    c.kind,
    c.title,
    c.description,
    c.visibility,
    c.published_at,
    c.created_at,
    c.updated_at
FROM collections c
JOIN collection_subscriptions cs ON cs.collection_id = c.id
JOIN users u ON u.id = c.owner_user_id
LEFT JOIN collection_members cm ON cm.collection_id = c.id AND cm.user_id = cs.user_id
WHERE cs.user_id = sqlc.arg('user_id')
  AND c.parent_collection_id IS NULL
  AND (
      c.visibility = 'published'
      OR c.owner_user_id = cs.user_id
      OR cm.user_id IS NOT NULL
  )
  AND (
      CAST(sqlc.narg('kind') AS TEXT) IS NULL
      OR c.kind = CAST(sqlc.narg('kind') AS TEXT)
  )
  AND (
      CAST(sqlc.narg('editable_only') AS INTEGER) IS NULL
      OR CAST(sqlc.narg('editable_only') AS INTEGER) = 0
      OR c.owner_user_id = cs.user_id
      OR cm.role = 'editor'
      OR (CAST(sqlc.arg('is_admin') AS INTEGER) = 1 AND c.visibility = 'published')
  )
  AND (
      CAST(sqlc.narg('q') AS TEXT) IS NULL
      OR CAST(sqlc.narg('q') AS TEXT) = ''
      OR (c.title LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
      OR (c.description LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
  )
  AND (
      CAST(sqlc.narg('cursor_public_id') AS TEXT) IS NULL
      OR c.updated_at < CAST(sqlc.narg('cursor_updated_at') AS INTEGER)
      OR (
          c.updated_at = CAST(sqlc.narg('cursor_updated_at') AS INTEGER)
          AND c.public_id > CAST(sqlc.narg('cursor_public_id') AS TEXT)
      )
  )
ORDER BY c.updated_at DESC, c.public_id ASC
LIMIT CAST(sqlc.arg('limit') AS INTEGER);

-- name: CountSubscribedCollections :one
SELECT COUNT(*) AS total
FROM collections c
JOIN collection_subscriptions cs ON cs.collection_id = c.id
LEFT JOIN collection_members cm ON cm.collection_id = c.id AND cm.user_id = cs.user_id
WHERE cs.user_id = sqlc.arg('user_id')
  AND c.parent_collection_id IS NULL
  AND (
      c.visibility = 'published'
      OR c.owner_user_id = cs.user_id
      OR cm.user_id IS NOT NULL
  )
  AND (
      CAST(sqlc.narg('kind') AS TEXT) IS NULL
      OR c.kind = CAST(sqlc.narg('kind') AS TEXT)
  )
  AND (
      CAST(sqlc.narg('editable_only') AS INTEGER) IS NULL
      OR CAST(sqlc.narg('editable_only') AS INTEGER) = 0
      OR c.owner_user_id = cs.user_id
      OR cm.role = 'editor'
      OR (CAST(sqlc.arg('is_admin') AS INTEGER) = 1 AND c.visibility = 'published')
  )
  AND (
      CAST(sqlc.narg('q') AS TEXT) IS NULL
      OR CAST(sqlc.narg('q') AS TEXT) = ''
      OR (c.title LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
      OR (c.description LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
  );

-- name: ListPublishedCollections :many
SELECT
    c.id,
    c.public_id,
    c.owner_user_id,
    u.public_id AS owner_public_id,
    u.username AS owner_username,
    u.display_name AS owner_display_name,
    c.kind,
    c.title,
    c.description,
    c.visibility,
    c.published_at,
    c.created_at,
    c.updated_at
FROM collections c
JOIN users u ON u.id = c.owner_user_id
LEFT JOIN collection_members cm ON cm.collection_id = c.id AND cm.user_id = CAST(sqlc.arg('user_id') AS INTEGER)
WHERE c.parent_collection_id IS NULL
  AND c.visibility = 'published'
  AND (
      CAST(sqlc.narg('kind') AS TEXT) IS NULL
      OR c.kind = CAST(sqlc.narg('kind') AS TEXT)
  )
  AND (
      CAST(sqlc.narg('editable_only') AS INTEGER) IS NULL
      OR CAST(sqlc.narg('editable_only') AS INTEGER) = 0
      OR CAST(sqlc.arg('is_admin') AS INTEGER) = 1
      OR c.owner_user_id = CAST(sqlc.arg('user_id') AS INTEGER)
      OR cm.role = 'editor'
  )
  AND (
      CAST(sqlc.narg('q') AS TEXT) IS NULL
      OR CAST(sqlc.narg('q') AS TEXT) = ''
      OR (c.title LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
      OR (c.description LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
  )
  AND (
      CAST(sqlc.narg('cursor_public_id') AS TEXT) IS NULL
      OR c.published_at < CAST(sqlc.narg('cursor_published_at') AS INTEGER)
      OR (
          c.published_at = CAST(sqlc.narg('cursor_published_at') AS INTEGER)
          AND c.public_id > CAST(sqlc.narg('cursor_public_id') AS TEXT)
      )
  )
ORDER BY c.published_at DESC, c.public_id ASC
LIMIT CAST(sqlc.arg('limit') AS INTEGER);

-- name: CountPublishedCollections :one
SELECT COUNT(*) AS total
FROM collections c
LEFT JOIN collection_members cm ON cm.collection_id = c.id AND cm.user_id = CAST(sqlc.arg('user_id') AS INTEGER)
WHERE c.parent_collection_id IS NULL
  AND c.visibility = 'published'
  AND (
      CAST(sqlc.narg('kind') AS TEXT) IS NULL
      OR c.kind = CAST(sqlc.narg('kind') AS TEXT)
  )
  AND (
      CAST(sqlc.narg('editable_only') AS INTEGER) IS NULL
      OR CAST(sqlc.narg('editable_only') AS INTEGER) = 0
      OR CAST(sqlc.arg('is_admin') AS INTEGER) = 1
      OR c.owner_user_id = CAST(sqlc.arg('user_id') AS INTEGER)
      OR cm.role = 'editor'
  )
  AND (
      CAST(sqlc.narg('q') AS TEXT) IS NULL
      OR CAST(sqlc.narg('q') AS TEXT) = ''
      OR (c.title LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
      OR (c.description LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
  );

-- name: ListAccessibleCollections :many
SELECT
    c.id,
    c.public_id,
    c.owner_user_id,
    u.public_id AS owner_public_id,
    u.username AS owner_username,
    u.display_name AS owner_display_name,
    c.kind,
    c.title,
    c.description,
    c.visibility,
    c.published_at,
    c.created_at,
    c.updated_at
FROM collections c
JOIN users u ON u.id = c.owner_user_id
LEFT JOIN collection_members cm ON cm.collection_id = c.id AND cm.user_id = sqlc.arg('user_id')
WHERE c.parent_collection_id IS NULL
  AND (
      c.owner_user_id = sqlc.arg('user_id')
      OR cm.user_id = sqlc.arg('user_id')
      OR c.visibility = 'published'
  )
  AND (
      CAST(sqlc.narg('kind') AS TEXT) IS NULL
      OR c.kind = CAST(sqlc.narg('kind') AS TEXT)
  )
  AND (
      CAST(sqlc.narg('editable_only') AS INTEGER) IS NULL
      OR CAST(sqlc.narg('editable_only') AS INTEGER) = 0
      OR c.owner_user_id = sqlc.arg('user_id')
      OR cm.role = 'editor'
      OR (CAST(sqlc.arg('is_admin') AS INTEGER) = 1 AND c.visibility = 'published')
  )
  AND (
      CAST(sqlc.narg('q') AS TEXT) IS NULL
      OR CAST(sqlc.narg('q') AS TEXT) = ''
      OR (c.title LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
      OR (c.description LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
  )
  AND (
      CAST(sqlc.narg('cursor_public_id') AS TEXT) IS NULL
      OR c.updated_at < CAST(sqlc.narg('cursor_updated_at') AS INTEGER)
      OR (
          c.updated_at = CAST(sqlc.narg('cursor_updated_at') AS INTEGER)
          AND c.public_id > CAST(sqlc.narg('cursor_public_id') AS TEXT)
      )
  )
ORDER BY c.updated_at DESC, c.public_id ASC
LIMIT CAST(sqlc.arg('limit') AS INTEGER);

-- name: CountAccessibleCollections :one
SELECT COUNT(*) AS total
FROM collections c
LEFT JOIN collection_members cm ON cm.collection_id = c.id AND cm.user_id = sqlc.arg('user_id')
WHERE c.parent_collection_id IS NULL
  AND (
      c.owner_user_id = sqlc.arg('user_id')
      OR cm.user_id = sqlc.arg('user_id')
      OR c.visibility = 'published'
  )
  AND (
      CAST(sqlc.narg('kind') AS TEXT) IS NULL
      OR c.kind = CAST(sqlc.narg('kind') AS TEXT)
  )
  AND (
      CAST(sqlc.narg('editable_only') AS INTEGER) IS NULL
      OR CAST(sqlc.narg('editable_only') AS INTEGER) = 0
      OR c.owner_user_id = sqlc.arg('user_id')
      OR cm.role = 'editor'
      OR (CAST(sqlc.arg('is_admin') AS INTEGER) = 1 AND c.visibility = 'published')
  )
  AND (
      CAST(sqlc.narg('q') AS TEXT) IS NULL
      OR CAST(sqlc.narg('q') AS TEXT) = ''
      OR (c.title LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
      OR (c.description LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
  );

-- =============================================================================
-- Course Units & Batched Rollups (authorized via effective root in service)
-- =============================================================================

-- name: ListCourseUnits :many
SELECT
    id,
    public_id,
    owner_user_id,
    kind,
    CAST(parent_collection_id AS INTEGER) AS parent_collection_id,
    CAST(sort_order AS INTEGER) AS sort_order,
    title,
    description,
    created_at,
    updated_at
FROM collections
WHERE parent_collection_id = CAST(sqlc.arg('parent_collection_id') AS INTEGER)
ORDER BY sort_order ASC, public_id ASC;

-- name: ListCourseUnitsByParentIDs :many
SELECT
    c.id,
    c.public_id,
    c.owner_user_id,
    c.kind,
    p.id AS parent_collection_id,
    CAST(c.sort_order AS INTEGER) AS sort_order,
    c.title,
    c.description,
    c.created_at,
    c.updated_at
FROM collections c
JOIN collections p ON p.id = c.parent_collection_id
WHERE p.id IN (sqlc.slice('parent_ids'))
ORDER BY p.id ASC, c.sort_order ASC, c.public_id ASC;

-- name: CountCourseUnits :one
SELECT COUNT(*) AS total
FROM collections
WHERE parent_collection_id = CAST(sqlc.arg('parent_collection_id') AS INTEGER);

-- name: CountCourseUnitsByParentIDs :many
SELECT
    p.id AS parent_collection_id,
    COUNT(*) AS unit_count
FROM collections c
JOIN collections p ON p.id = c.parent_collection_id
WHERE p.id IN (sqlc.slice('parent_ids'))
GROUP BY p.id
ORDER BY p.id ASC;

-- name: GetMaxCourseUnitSortOrder :one
SELECT CAST(COALESCE(MAX(sort_order), -1) AS INTEGER) AS max_sort_order
FROM collections
WHERE parent_collection_id = CAST(sqlc.arg('parent_collection_id') AS INTEGER);

-- name: ListEarlierCourseUnits :many
SELECT
    id,
    public_id,
    title,
    CAST(sort_order AS INTEGER) AS sort_order
FROM collections
WHERE parent_collection_id = CAST(sqlc.arg('parent_collection_id') AS INTEGER)
  AND sort_order < CAST(sqlc.arg('sort_order') AS INTEGER)
ORDER BY sort_order ASC, public_id ASC;

-- name: CountCourseTotalItems :one
SELECT COUNT(*) AS total
FROM collection_items ci
JOIN collections c ON c.id = ci.collection_id
WHERE c.parent_collection_id = CAST(sqlc.arg('parent_collection_id') AS INTEGER);

-- name: CountCourseTotalItemsByParentIDs :many
SELECT
    p.id AS parent_collection_id,
    COUNT(*) AS total_items
FROM collection_items ci
JOIN collections c ON c.id = ci.collection_id
JOIN collections p ON p.id = c.parent_collection_id
WHERE p.id IN (sqlc.slice('parent_ids'))
GROUP BY p.id
ORDER BY p.id ASC;

-- name: CountUnitItemsByParentIDs :many
SELECT
    c.id AS unit_id,
    p.id AS parent_collection_id,
    COUNT(ci.entry_id) AS item_count
FROM collections c
JOIN collections p ON p.id = c.parent_collection_id
LEFT JOIN collection_items ci ON ci.collection_id = c.id
WHERE p.id IN (sqlc.slice('parent_ids'))
GROUP BY c.id, p.id
ORDER BY p.id ASC, c.sort_order ASC, c.public_id ASC;

-- name: ListCourseIDsContainingEntry :many
SELECT DISTINCT p.id AS course_id
FROM collection_items ci
JOIN collections c ON c.id = ci.collection_id
JOIN collections p ON p.id = c.parent_collection_id
WHERE p.id IN (sqlc.slice('course_ids'))
  AND ci.entry_id = ?
ORDER BY p.id ASC;

-- name: ListUnitIDsContainingEntryByParentIDs :many
SELECT
    ci.collection_id AS unit_id,
    p.id AS course_id
FROM collection_items ci
JOIN collections c ON c.id = ci.collection_id
JOIN collections p ON p.id = c.parent_collection_id
WHERE p.id IN (sqlc.slice('parent_ids'))
  AND ci.entry_id = ?
ORDER BY p.id ASC, ci.collection_id ASC;

-- name: ShiftAllCourseUnitSortOrders :execrows
UPDATE collections
SET sort_order = sort_order + CAST(sqlc.arg('delta') AS INTEGER)
WHERE parent_collection_id = CAST(sqlc.arg('parent_collection_id') AS INTEGER);

-- name: ShiftCourseUnitSortOrderRange :execrows
UPDATE collections
SET sort_order = sort_order + CAST(sqlc.arg('delta') AS INTEGER)
WHERE parent_collection_id = CAST(sqlc.arg('parent_collection_id') AS INTEGER)
  AND sort_order >= CAST(sqlc.arg('min_sort_order') AS INTEGER)
  AND sort_order <= CAST(sqlc.arg('max_sort_order') AS INTEGER);

-- name: UpdateCourseUnitSortOrder :execrows
UPDATE collections
SET
    sort_order = CAST(sqlc.arg('sort_order') AS INTEGER),
    updated_at = CAST(sqlc.arg('updated_at') AS INTEGER)
WHERE id = CAST(sqlc.arg('id') AS INTEGER)
  AND parent_collection_id = CAST(sqlc.arg('parent_collection_id') AS INTEGER);

-- =============================================================================
-- Collection Members (ReBAC on effective root)
-- =============================================================================

-- name: GetCollectionMemberRole :one
SELECT role
FROM collection_members
WHERE collection_id = ?
  AND user_id = ?;

-- name: ListCollectionMemberRolesByCollectionIDs :many
SELECT collection_id, role
FROM collection_members
WHERE user_id = ?
  AND collection_id IN (sqlc.slice('collection_ids'))
ORDER BY collection_id ASC;

-- name: ListCollectionMembers :many
SELECT
    cm.collection_id,
    cm.user_id,
    u.public_id AS user_public_id,
    u.username,
    u.display_name,
    cm.role,
    cm.added_by_user_id,
    cm.created_at,
    cm.updated_at
FROM collection_members cm
JOIN users u ON u.id = cm.user_id
WHERE cm.collection_id = ?
ORDER BY cm.created_at ASC, u.public_id ASC;

-- name: CountCollectionMembers :one
SELECT COUNT(*) AS total
FROM collection_members
WHERE collection_id = ?;

-- name: InsertCollectionMember :one
INSERT INTO collection_members (
    collection_id, user_id, role, added_by_user_id, created_at, updated_at
)
VALUES (?, ?, ?, ?, ?, ?)
RETURNING
    collection_id, user_id, role, added_by_user_id, created_at, updated_at;

-- name: UpdateCollectionMemberRole :execrows
UPDATE collection_members
SET role = ?, updated_at = ?
WHERE collection_id = ?
  AND user_id = ?;

-- name: DeleteCollectionMember :execrows
DELETE FROM collection_members
WHERE collection_id = ?
  AND user_id = ?;

-- =============================================================================
-- Collection Subscriptions (root collections only)
-- =============================================================================

-- name: GetOwnCollectionSubscription :one
SELECT user_id, collection_id, created_at
FROM collection_subscriptions
WHERE user_id = ?
  AND collection_id = ?;

-- name: UpsertCollectionSubscription :one
INSERT INTO collection_subscriptions (user_id, collection_id, created_at)
VALUES (?, ?, ?)
ON CONFLICT (user_id, collection_id) DO UPDATE SET
    created_at = collection_subscriptions.created_at
RETURNING user_id, collection_id, created_at;

-- name: DeleteOwnCollectionSubscription :execrows
DELETE FROM collection_subscriptions
WHERE user_id = ?
  AND collection_id = ?;

-- name: DeleteCollectionSubscriptionForUser :execrows
DELETE FROM collection_subscriptions
WHERE user_id = ?
  AND collection_id = ?;

-- name: ListSubscribedCollectionIDsByCollectionIDs :many
SELECT collection_id
FROM collection_subscriptions
WHERE user_id = ?
  AND collection_id IN (sqlc.slice('collection_ids'))
ORDER BY collection_id ASC;

-- name: CountCollectionSubscribers :one
SELECT COUNT(*) AS total
FROM collection_subscriptions
WHERE collection_id = ?;

-- name: CountCollectionSubscribersByCollectionIDs :many
SELECT
    collection_id,
    COUNT(*) AS subscriber_count
FROM collection_subscriptions
WHERE collection_id IN (sqlc.slice('collection_ids'))
GROUP BY collection_id
ORDER BY collection_id ASC;

-- name: PruneInaccessibleSubscriptionsOnUnpublish :execrows
DELETE FROM collection_subscriptions
WHERE collection_subscriptions.collection_id = ?
  AND collection_subscriptions.user_id != ?
  AND NOT EXISTS (
      SELECT 1
      FROM collection_members cm
      WHERE cm.collection_id = collection_subscriptions.collection_id
        AND cm.user_id = collection_subscriptions.user_id
  );

-- =============================================================================
-- Collection Items (decks & course units; parent-authorized via collection_id)
-- =============================================================================

-- name: ListCollectionItems :many
SELECT
    ci.collection_id,
    ci.entry_id,
    le.public_id AS entry_public_id,
    le.kind AS entry_kind,
    ci.sort_order,
    ci.note,
    ci.added_by_user_id,
    ci.created_at,
    ci.updated_at
FROM collection_items ci
JOIN lexicon_entries le ON le.id = ci.entry_id
LEFT JOIN kanji k ON k.id = le.id AND le.kind = 'kanji'
LEFT JOIN radicals r ON r.id = le.id AND le.kind = 'radical'
WHERE ci.collection_id = sqlc.arg('collection_id')
  AND (
      CAST(sqlc.narg('kind') AS TEXT) IS NULL
      OR le.kind = CAST(sqlc.narg('kind') AS TEXT)
  )
  AND (
      CAST(sqlc.narg('q') AS TEXT) IS NULL
      OR CAST(sqlc.narg('q') AS TEXT) = ''
      OR (ci.note LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
      OR (k.character IS NOT NULL AND (k.character LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\'))
      OR (r.character IS NOT NULL AND (r.character LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\'))
      OR (r.slug IS NOT NULL AND (r.slug LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\'))
      OR EXISTS (
          SELECT 1
          FROM kanji_meanings km
          WHERE km.kanji_id = ci.entry_id
            AND (km.meaning LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
      )
      OR EXISTS (
          SELECT 1
          FROM radical_translations rt
          WHERE rt.radical_id = ci.entry_id
            AND (rt.name LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
      )
  )
  AND (
      CAST(sqlc.narg('cursor_public_id') AS TEXT) IS NULL
      OR ci.sort_order > CAST(sqlc.narg('cursor_sort_order') AS INTEGER)
      OR (
          ci.sort_order = CAST(sqlc.narg('cursor_sort_order') AS INTEGER)
          AND le.public_id > CAST(sqlc.narg('cursor_public_id') AS TEXT)
      )
  )
ORDER BY ci.sort_order ASC, le.public_id ASC
LIMIT CAST(sqlc.arg('limit') AS INTEGER);

-- name: CountCollectionItems :one
SELECT COUNT(*) AS total
FROM collection_items
WHERE collection_id = ?;

-- name: CountCollectionItemsFiltered :one
SELECT COUNT(*) AS total
FROM collection_items ci
JOIN lexicon_entries le ON le.id = ci.entry_id
LEFT JOIN kanji k ON k.id = le.id AND le.kind = 'kanji'
LEFT JOIN radicals r ON r.id = le.id AND le.kind = 'radical'
WHERE ci.collection_id = sqlc.arg('collection_id')
  AND (
      CAST(sqlc.narg('kind') AS TEXT) IS NULL
      OR le.kind = CAST(sqlc.narg('kind') AS TEXT)
  )
  AND (
      CAST(sqlc.narg('q') AS TEXT) IS NULL
      OR CAST(sqlc.narg('q') AS TEXT) = ''
      OR (ci.note LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
      OR (k.character IS NOT NULL AND (k.character LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\'))
      OR (r.character IS NOT NULL AND (r.character LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\'))
      OR (r.slug IS NOT NULL AND (r.slug LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\'))
      OR EXISTS (
          SELECT 1
          FROM kanji_meanings km
          WHERE km.kanji_id = ci.entry_id
            AND (km.meaning LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
      )
      OR EXISTS (
          SELECT 1
          FROM radical_translations rt
          WHERE rt.radical_id = ci.entry_id
            AND (rt.name LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
      )
  );

-- name: CountCollectionItemsByCollectionIDs :many
SELECT
    collection_id,
    COUNT(*) AS item_count
FROM collection_items
WHERE collection_id IN (sqlc.slice('collection_ids'))
GROUP BY collection_id
ORDER BY collection_id ASC;

-- name: GetCollectionItem :one
SELECT
    collection_id,
    entry_id,
    sort_order,
    note,
    added_by_user_id,
    created_at,
    updated_at
FROM collection_items
WHERE collection_id = ?
  AND entry_id = ?;

-- name: ListCollectionItemEntryIDs :many
SELECT
    ci.entry_id,
    le.public_id AS entry_public_id,
    ci.sort_order
FROM collection_items ci
JOIN lexicon_entries le ON le.id = ci.entry_id
WHERE ci.collection_id = ?
ORDER BY ci.sort_order ASC, le.public_id ASC;

-- name: ListCollectionItemsForClone :many
SELECT
    entry_id,
    sort_order,
    note
FROM collection_items
WHERE collection_id = ?
ORDER BY sort_order ASC, entry_id ASC;

-- name: ListCoveredEntriesInEarlierUnits :many
SELECT
    ci.collection_id,
    ci.entry_id
FROM collection_items ci
WHERE ci.collection_id IN (sqlc.slice('earlier_unit_ids'))
  AND ci.entry_id IN (sqlc.slice('entry_ids'))
ORDER BY ci.collection_id ASC, ci.entry_id ASC;

-- name: ListCollectionIDsContainingEntry :many
SELECT collection_id
FROM collection_items
WHERE collection_id IN (sqlc.slice('collection_ids'))
  AND entry_id = ?
ORDER BY collection_id ASC;

-- name: GetMaxCollectionItemSortOrder :one
SELECT CAST(COALESCE(MAX(sort_order), -1) AS INTEGER) AS max_sort_order
FROM collection_items
WHERE collection_id = ?;

-- name: InsertCollectionItem :one
INSERT INTO collection_items (
    collection_id,
    collection_kind,
    entry_id,
    sort_order,
    note,
    added_by_user_id,
    created_at,
    updated_at
)
VALUES (?, 'deck', ?, ?, ?, ?, ?, ?)
RETURNING
    collection_id,
    collection_kind,
    entry_id,
    sort_order,
    note,
    added_by_user_id,
    created_at,
    updated_at;

-- name: UpdateCollectionItemNote :execrows
UPDATE collection_items
SET note = ?, updated_at = ?
WHERE collection_id = ?
  AND entry_id = ?;

-- name: UpdateCollectionItemSortOrder :execrows
UPDATE collection_items
SET sort_order = ?, updated_at = ?
WHERE collection_id = ?
  AND entry_id = ?;

-- name: ShiftAllCollectionItemSortOrders :execrows
UPDATE collection_items
SET sort_order = sort_order + CAST(sqlc.arg('delta') AS INTEGER)
WHERE collection_id = sqlc.arg('collection_id');

-- name: ShiftCollectionItemSortOrderRange :execrows
UPDATE collection_items
SET sort_order = sort_order + CAST(sqlc.arg('delta') AS INTEGER)
WHERE collection_id = sqlc.arg('collection_id')
  AND sort_order >= CAST(sqlc.arg('min_sort_order') AS INTEGER)
  AND sort_order <= CAST(sqlc.arg('max_sort_order') AS INTEGER);

-- name: DeleteCollectionItem :execrows
DELETE FROM collection_items
WHERE collection_id = ?
  AND entry_id = ?;
