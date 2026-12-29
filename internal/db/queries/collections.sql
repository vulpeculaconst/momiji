-- =============================================================================
-- Collections - Unified Arbitrary-Depth Tree Metadata CRUD
-- =============================================================================

-- name: CreateCollection :one
INSERT INTO collections (
    public_id,
    owner_user_id,
    parent_collection_id,
    sort_order,
    title,
    description,
    visibility,
    published_at,
    default_include_components,
    default_skip_earlier_items,
    primary_locale,
    created_at,
    updated_at
)
VALUES (
    sqlc.arg('public_id'),
    sqlc.arg('owner_user_id'),
    NULL,
    NULL,
    sqlc.arg('title'),
    sqlc.arg('description'),
    sqlc.arg('visibility'),
    sqlc.narg('published_at'),
    sqlc.arg('default_include_components'),
    sqlc.arg('default_skip_earlier_items'),
    sqlc.arg('primary_locale'),
    sqlc.arg('created_at'),
    sqlc.arg('updated_at')
)
RETURNING
    id,
    public_id,
    owner_user_id,
    parent_collection_id,
    sort_order,
    title,
    description,
    visibility,
    published_at,
    default_include_components,
    default_skip_earlier_items,
    primary_locale,
    created_at,
    updated_at;

-- name: CreateChildCollection :one
INSERT INTO collections (
    public_id,
    owner_user_id,
    parent_collection_id,
    sort_order,
    title,
    description,
    visibility,
    published_at,
    default_include_components,
    default_skip_earlier_items,
    primary_locale,
    created_at,
    updated_at
)
VALUES (
    sqlc.arg('public_id'),
    sqlc.arg('owner_user_id'),
    CAST(sqlc.arg('parent_collection_id') AS INTEGER),
    CAST(sqlc.arg('sort_order') AS INTEGER),
    sqlc.arg('title'),
    sqlc.arg('description'),
    NULL,
    NULL,
    sqlc.narg('default_include_components'),
    sqlc.narg('default_skip_earlier_items'),
    NULL,
    sqlc.arg('created_at'),
    sqlc.arg('updated_at')
)
RETURNING
    id,
    public_id,
    owner_user_id,
    parent_collection_id,
    sort_order,
    title,
    description,
    visibility,
    published_at,
    default_include_components,
    default_skip_earlier_items,
    primary_locale,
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
    c.parent_collection_id,
    c.sort_order,
    c.title,
    c.description,
    c.visibility,
    c.published_at,
    c.default_include_components,
    c.default_skip_earlier_items,
    c.primary_locale,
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
    c.parent_collection_id,
    c.sort_order,
    c.title,
    c.description,
    c.visibility,
    c.published_at,
    c.default_include_components,
    c.default_skip_earlier_items,
    c.primary_locale,
    c.created_at,
    c.updated_at
FROM collections c
JOIN users u ON u.id = c.owner_user_id
WHERE c.id = ?;

-- UpdateCollection intentionally never mutates parent_collection_id or owner_user_id.
-- name: UpdateCollection :execrows
UPDATE collections
SET
    title = sqlc.arg('title'),
    description = sqlc.arg('description'),
    visibility = sqlc.narg('visibility'),
    published_at = sqlc.narg('published_at'),
    default_include_components = sqlc.narg('default_include_components'),
    default_skip_earlier_items = sqlc.narg('default_skip_earlier_items'),
    primary_locale = sqlc.narg('primary_locale'),
    updated_at = sqlc.arg('updated_at')
WHERE id = sqlc.arg('id');

-- UpdateCollectionParent moves a collection within the tree (or promotes/demotes root status)
-- while updating sort_order, visibility/published_at, and settings to satisfy root/child CHECK constraints.
-- name: UpdateCollectionParent :execrows
UPDATE collections
SET
    parent_collection_id = sqlc.narg('parent_collection_id'),
    sort_order = sqlc.narg('sort_order'),
    visibility = sqlc.narg('visibility'),
    published_at = sqlc.narg('published_at'),
    default_include_components = sqlc.narg('default_include_components'),
    default_skip_earlier_items = sqlc.narg('default_skip_earlier_items'),
    primary_locale = sqlc.narg('primary_locale'),
    updated_at = sqlc.arg('updated_at')
WHERE id = sqlc.arg('id');

-- name: ListCollectionLocales :many
SELECT locale
FROM collection_locales
WHERE collection_id = ?
ORDER BY locale ASC;

-- name: ListCollectionLocalesByCollectionIDs :many
SELECT collection_id, locale
FROM collection_locales
WHERE collection_id IN (sqlc.slice('collection_ids'))
ORDER BY collection_id ASC, locale ASC;

-- name: InsertCollectionLocale :exec
INSERT INTO collection_locales (collection_id, locale, created_at)
VALUES (?, ?, ?);

-- name: DeleteCollectionLocales :execrows
DELETE FROM collection_locales
WHERE collection_id = ?;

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
    c.title,
    c.description,
    c.visibility,
    c.published_at,
    c.default_include_components,
    c.default_skip_earlier_items,
    c.primary_locale,
    c.created_at,
    c.updated_at
FROM collections c
JOIN users u ON u.id = c.owner_user_id
WHERE c.owner_user_id = sqlc.arg('user_id')
  AND c.parent_collection_id IS NULL
  AND (
      CAST(sqlc.narg('q') AS TEXT) IS NULL
      OR CAST(sqlc.narg('q') AS TEXT) = ''
      OR (c.title LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
      OR (c.description != '' AND (COALESCE((SELECT trim(group_concat(CASE WHEN jt.key = 'text' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' THEN jt.value WHEN jt.key = 'base' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN jt.value WHEN jt.key = 'rt' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN '(' || jt.value || ')' WHEN jt.key = 'title' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN jt.value || char(10) || char(10) WHEN jt.key = 'type' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' AND jt.value = 'hardBreak' THEN char(10) WHEN jt.key = 'type' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' AND jt.value IN ('paragraph', 'heading', 'codeBlock', 'tableRow', 'callout') THEN char(10) || char(10) ELSE '' END, ''), char(10)) FROM json_tree(c.description) AS jt WHERE jt.type = 'text' AND jt.key IN ('text', 'base', 'rt', 'title', 'type')), '') LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\'))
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
      CAST(sqlc.narg('q') AS TEXT) IS NULL
      OR CAST(sqlc.narg('q') AS TEXT) = ''
      OR (c.title LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
      OR (c.description != '' AND (COALESCE((SELECT trim(group_concat(CASE WHEN jt.key = 'text' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' THEN jt.value WHEN jt.key = 'base' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN jt.value WHEN jt.key = 'rt' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN '(' || jt.value || ')' WHEN jt.key = 'title' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN jt.value || char(10) || char(10) WHEN jt.key = 'type' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' AND jt.value = 'hardBreak' THEN char(10) WHEN jt.key = 'type' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' AND jt.value IN ('paragraph', 'heading', 'codeBlock', 'tableRow', 'callout') THEN char(10) || char(10) ELSE '' END, ''), char(10)) FROM json_tree(c.description) AS jt WHERE jt.type = 'text' AND jt.key IN ('text', 'base', 'rt', 'title', 'type')), '') LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\'))
  );

-- name: ListSharedCollections :many
SELECT
    c.id,
    c.public_id,
    c.owner_user_id,
    u.public_id AS owner_public_id,
    u.username AS owner_username,
    u.display_name AS owner_display_name,
    c.title,
    c.description,
    c.visibility,
    c.published_at,
    c.default_include_components,
    c.default_skip_earlier_items,
    c.primary_locale,
    c.created_at,
    c.updated_at
FROM collections c
JOIN collection_members cm ON cm.collection_id = c.id
JOIN users u ON u.id = c.owner_user_id
WHERE cm.user_id = sqlc.arg('user_id')
  AND c.parent_collection_id IS NULL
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
      OR (c.description != '' AND (COALESCE((SELECT trim(group_concat(CASE WHEN jt.key = 'text' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' THEN jt.value WHEN jt.key = 'base' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN jt.value WHEN jt.key = 'rt' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN '(' || jt.value || ')' WHEN jt.key = 'title' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN jt.value || char(10) || char(10) WHEN jt.key = 'type' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' AND jt.value = 'hardBreak' THEN char(10) WHEN jt.key = 'type' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' AND jt.value IN ('paragraph', 'heading', 'codeBlock', 'tableRow', 'callout') THEN char(10) || char(10) ELSE '' END, ''), char(10)) FROM json_tree(c.description) AS jt WHERE jt.type = 'text' AND jt.key IN ('text', 'base', 'rt', 'title', 'type')), '') LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\'))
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
      CAST(sqlc.narg('editable_only') AS INTEGER) IS NULL
      OR CAST(sqlc.narg('editable_only') AS INTEGER) = 0
      OR cm.role = 'editor'
      OR (CAST(sqlc.arg('is_admin') AS INTEGER) = 1 AND c.visibility = 'published')
  )
  AND (
      CAST(sqlc.narg('q') AS TEXT) IS NULL
      OR CAST(sqlc.narg('q') AS TEXT) = ''
      OR (c.title LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
      OR (c.description != '' AND (COALESCE((SELECT trim(group_concat(CASE WHEN jt.key = 'text' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' THEN jt.value WHEN jt.key = 'base' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN jt.value WHEN jt.key = 'rt' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN '(' || jt.value || ')' WHEN jt.key = 'title' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN jt.value || char(10) || char(10) WHEN jt.key = 'type' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' AND jt.value = 'hardBreak' THEN char(10) WHEN jt.key = 'type' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' AND jt.value IN ('paragraph', 'heading', 'codeBlock', 'tableRow', 'callout') THEN char(10) || char(10) ELSE '' END, ''), char(10)) FROM json_tree(c.description) AS jt WHERE jt.type = 'text' AND jt.key IN ('text', 'base', 'rt', 'title', 'type')), '') LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\'))
  );

-- name: ListSubscribedCollections :many
SELECT
    c.id,
    c.public_id,
    c.owner_user_id,
    u.public_id AS owner_public_id,
    u.username AS owner_username,
    u.display_name AS owner_display_name,
    c.title,
    c.description,
    c.visibility,
    c.published_at,
    c.default_include_components,
    c.default_skip_earlier_items,
    c.primary_locale,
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
      OR (c.description != '' AND (COALESCE((SELECT trim(group_concat(CASE WHEN jt.key = 'text' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' THEN jt.value WHEN jt.key = 'base' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN jt.value WHEN jt.key = 'rt' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN '(' || jt.value || ')' WHEN jt.key = 'title' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN jt.value || char(10) || char(10) WHEN jt.key = 'type' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' AND jt.value = 'hardBreak' THEN char(10) WHEN jt.key = 'type' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' AND jt.value IN ('paragraph', 'heading', 'codeBlock', 'tableRow', 'callout') THEN char(10) || char(10) ELSE '' END, ''), char(10)) FROM json_tree(c.description) AS jt WHERE jt.type = 'text' AND jt.key IN ('text', 'base', 'rt', 'title', 'type')), '') LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\'))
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
      OR (c.description != '' AND (COALESCE((SELECT trim(group_concat(CASE WHEN jt.key = 'text' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' THEN jt.value WHEN jt.key = 'base' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN jt.value WHEN jt.key = 'rt' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN '(' || jt.value || ')' WHEN jt.key = 'title' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN jt.value || char(10) || char(10) WHEN jt.key = 'type' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' AND jt.value = 'hardBreak' THEN char(10) WHEN jt.key = 'type' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' AND jt.value IN ('paragraph', 'heading', 'codeBlock', 'tableRow', 'callout') THEN char(10) || char(10) ELSE '' END, ''), char(10)) FROM json_tree(c.description) AS jt WHERE jt.type = 'text' AND jt.key IN ('text', 'base', 'rt', 'title', 'type')), '') LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\'))
  );

-- name: ListPublishedCollections :many
SELECT
    c.id,
    c.public_id,
    c.owner_user_id,
    u.public_id AS owner_public_id,
    u.username AS owner_username,
    u.display_name AS owner_display_name,
    c.title,
    c.description,
    c.visibility,
    c.published_at,
    c.default_include_components,
    c.default_skip_earlier_items,
    c.primary_locale,
    c.created_at,
    c.updated_at
FROM collections c
JOIN users u ON u.id = c.owner_user_id
LEFT JOIN collection_members cm ON cm.collection_id = c.id AND cm.user_id = CAST(sqlc.arg('user_id') AS INTEGER)
WHERE c.parent_collection_id IS NULL
  AND c.visibility = 'published'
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
      OR (c.description != '' AND (COALESCE((SELECT trim(group_concat(CASE WHEN jt.key = 'text' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' THEN jt.value WHEN jt.key = 'base' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN jt.value WHEN jt.key = 'rt' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN '(' || jt.value || ')' WHEN jt.key = 'title' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN jt.value || char(10) || char(10) WHEN jt.key = 'type' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' AND jt.value = 'hardBreak' THEN char(10) WHEN jt.key = 'type' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' AND jt.value IN ('paragraph', 'heading', 'codeBlock', 'tableRow', 'callout') THEN char(10) || char(10) ELSE '' END, ''), char(10)) FROM json_tree(c.description) AS jt WHERE jt.type = 'text' AND jt.key IN ('text', 'base', 'rt', 'title', 'type')), '') LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\'))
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
      OR (c.description != '' AND (COALESCE((SELECT trim(group_concat(CASE WHEN jt.key = 'text' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' THEN jt.value WHEN jt.key = 'base' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN jt.value WHEN jt.key = 'rt' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN '(' || jt.value || ')' WHEN jt.key = 'title' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN jt.value || char(10) || char(10) WHEN jt.key = 'type' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' AND jt.value = 'hardBreak' THEN char(10) WHEN jt.key = 'type' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' AND jt.value IN ('paragraph', 'heading', 'codeBlock', 'tableRow', 'callout') THEN char(10) || char(10) ELSE '' END, ''), char(10)) FROM json_tree(c.description) AS jt WHERE jt.type = 'text' AND jt.key IN ('text', 'base', 'rt', 'title', 'type')), '') LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\'))
  );

-- name: ListAccessibleCollections :many
SELECT
    c.id,
    c.public_id,
    c.owner_user_id,
    u.public_id AS owner_public_id,
    u.username AS owner_username,
    u.display_name AS owner_display_name,
    c.title,
    c.description,
    c.visibility,
    c.published_at,
    c.default_include_components,
    c.default_skip_earlier_items,
    c.primary_locale,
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
      OR (c.description != '' AND (COALESCE((SELECT trim(group_concat(CASE WHEN jt.key = 'text' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' THEN jt.value WHEN jt.key = 'base' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN jt.value WHEN jt.key = 'rt' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN '(' || jt.value || ')' WHEN jt.key = 'title' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN jt.value || char(10) || char(10) WHEN jt.key = 'type' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' AND jt.value = 'hardBreak' THEN char(10) WHEN jt.key = 'type' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' AND jt.value IN ('paragraph', 'heading', 'codeBlock', 'tableRow', 'callout') THEN char(10) || char(10) ELSE '' END, ''), char(10)) FROM json_tree(c.description) AS jt WHERE jt.type = 'text' AND jt.key IN ('text', 'base', 'rt', 'title', 'type')), '') LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\'))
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
      OR (c.description != '' AND (COALESCE((SELECT trim(group_concat(CASE WHEN jt.key = 'text' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' THEN jt.value WHEN jt.key = 'base' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN jt.value WHEN jt.key = 'rt' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN '(' || jt.value || ')' WHEN jt.key = 'title' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN jt.value || char(10) || char(10) WHEN jt.key = 'type' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' AND jt.value = 'hardBreak' THEN char(10) WHEN jt.key = 'type' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' AND jt.value IN ('paragraph', 'heading', 'codeBlock', 'tableRow', 'callout') THEN char(10) || char(10) ELSE '' END, ''), char(10)) FROM json_tree(c.description) AS jt WHERE jt.type = 'text' AND jt.key IN ('text', 'base', 'rt', 'title', 'type')), '') LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\'))
  );

-- =============================================================================
-- Recursive Tree & Child Collections (authorized via effective root in service)
-- =============================================================================

-- ListCollectionAncestors walks from target collection_id (depth = 0) up to root (max depth 32).
-- name: ListCollectionAncestors :many
WITH RECURSIVE ancestors(id, parent_collection_id, depth) AS (
    SELECT id, parent_collection_id, 0
    FROM collections
    WHERE id = CAST(sqlc.arg('collection_id') AS INTEGER)
    UNION ALL
    SELECT p.id, p.parent_collection_id, a.depth + 1
    FROM collections p
    JOIN ancestors a ON p.id = a.parent_collection_id
    WHERE a.depth < 32
)
SELECT
    c.id,
    c.public_id,
    c.owner_user_id,
    c.parent_collection_id,
    c.sort_order,
    c.title,
    c.description,
    c.visibility,
    c.published_at,
    c.default_include_components,
    c.default_skip_earlier_items,
    c.primary_locale,
    c.created_at,
    c.updated_at,
    CAST(a.depth AS INTEGER) AS depth
FROM ancestors a
JOIN collections c ON c.id = a.id
ORDER BY a.depth ASC;

-- ListCollectionSubtree walks all nodes under root_collection_id (depth = 0 is the node itself).
-- name: ListCollectionSubtree :many
WITH RECURSIVE subtree(id, depth) AS (
    SELECT id, 0
    FROM collections
    WHERE id = CAST(sqlc.arg('root_collection_id') AS INTEGER)
    UNION ALL
    SELECT c.id, s.depth + 1
    FROM collections c
    JOIN subtree s ON c.parent_collection_id = s.id
    WHERE s.depth < 32
)
SELECT
    c.id,
    c.public_id,
    c.owner_user_id,
    c.parent_collection_id,
    c.sort_order,
    c.title,
    c.description,
    c.visibility,
    c.published_at,
    c.default_include_components,
    c.default_skip_earlier_items,
    c.primary_locale,
    c.created_at,
    c.updated_at,
    CAST(s.depth AS INTEGER) AS depth
FROM subtree s
JOIN collections c ON c.id = s.id
ORDER BY s.depth ASC, c.sort_order ASC, c.public_id ASC;

-- name: ListChildCollections :many
SELECT
    id,
    public_id,
    owner_user_id,
    CAST(parent_collection_id AS INTEGER) AS parent_collection_id,
    CAST(sort_order AS INTEGER) AS sort_order,
    title,
    description,
    default_include_components,
    default_skip_earlier_items,
    created_at,
    updated_at
FROM collections
WHERE parent_collection_id = CAST(sqlc.arg('parent_collection_id') AS INTEGER)
ORDER BY sort_order ASC, public_id ASC;

-- name: ListChildCollectionsByParentIDs :many
SELECT
    c.id,
    c.public_id,
    c.owner_user_id,
    p.id AS parent_collection_id,
    CAST(c.sort_order AS INTEGER) AS sort_order,
    c.title,
    c.description,
    c.default_include_components,
    c.default_skip_earlier_items,
    c.created_at,
    c.updated_at
FROM collections c
JOIN collections p ON p.id = c.parent_collection_id
WHERE p.id IN (sqlc.slice('parent_ids'))
ORDER BY p.id ASC, c.sort_order ASC, c.public_id ASC;

-- name: CountChildCollections :one
SELECT COUNT(*) AS total
FROM collections
WHERE parent_collection_id = CAST(sqlc.arg('parent_collection_id') AS INTEGER);

-- name: CountChildCollectionsByParentIDs :many
SELECT
    p.id AS parent_collection_id,
    COUNT(*) AS child_count
FROM collections c
JOIN collections p ON p.id = c.parent_collection_id
WHERE p.id IN (sqlc.slice('parent_ids'))
GROUP BY p.id
ORDER BY p.id ASC;

-- name: GetMaxChildCollectionSortOrder :one
SELECT CAST(COALESCE(MAX(sort_order), -1) AS INTEGER) AS max_sort_order
FROM collections
WHERE parent_collection_id = CAST(sqlc.arg('parent_collection_id') AS INTEGER);

-- ListEarlierTreeCollections returns all collections that appear strictly before collection_id
-- in depth-first pre-order traversal from its root (ancestors, earlier siblings, and their subtrees).
-- name: ListEarlierTreeCollections :many
WITH RECURSIVE
ancestors(id, depth) AS (
    SELECT id, 0
    FROM collections
    WHERE id = CAST(sqlc.arg('collection_id') AS INTEGER)
    UNION ALL
    SELECT c.parent_collection_id, a.depth + 1
    FROM collections c
    JOIN ancestors a ON c.id = a.id
    WHERE c.parent_collection_id IS NOT NULL
      AND a.depth < 32
),
root_node(id) AS (
    SELECT c.id
    FROM collections c
    JOIN ancestors a ON a.id = c.id
    WHERE c.parent_collection_id IS NULL
    LIMIT 1
),
tree(id, public_id, title, parent_collection_id, sort_order, depth, tree_path) AS (
    SELECT
        c.id,
        c.public_id,
        c.title,
        c.parent_collection_id,
        c.sort_order,
        0 AS depth,
        '' AS tree_path
    FROM collections c
    JOIN root_node r ON r.id = c.id
    UNION ALL
    SELECT
        c.id,
        c.public_id,
        c.title,
        c.parent_collection_id,
        c.sort_order,
        t.depth + 1,
        CASE
            WHEN t.tree_path = '' THEN printf('%012d', COALESCE(c.sort_order, 0))
            ELSE t.tree_path || '/' || printf('%012d', COALESCE(c.sort_order, 0))
        END
    FROM collections c
    JOIN tree t ON c.parent_collection_id = t.id
    WHERE t.depth < 32
),
target(target_path) AS (
    SELECT tr.tree_path
    FROM tree tr
    WHERE tr.id = CAST(sqlc.arg('collection_id') AS INTEGER)
)
SELECT
    t.id,
    t.public_id,
    t.title,
    t.parent_collection_id,
    t.sort_order,
    CAST(t.depth AS INTEGER) AS depth,
    CAST(t.tree_path AS TEXT) AS tree_path
FROM tree t
CROSS JOIN target
WHERE t.tree_path < target.target_path
ORDER BY t.tree_path ASC, t.public_id ASC;

-- name: CountCollectionSubtreeItems :one
WITH RECURSIVE subtree(node_id, depth) AS (
    SELECT c.id, 0
    FROM collections c
    WHERE c.id = CAST(sqlc.arg('collection_id') AS INTEGER)
    UNION ALL
    SELECT c.id, s.depth + 1
    FROM collections c
    JOIN subtree s ON c.parent_collection_id = s.node_id
    WHERE s.depth < 32
)
SELECT COUNT(*) AS total
FROM collection_items ci
JOIN subtree s ON s.node_id = ci.collection_id;

-- name: CountCollectionSubtreeItemsByRootIDs :many
WITH RECURSIVE subtree(root_id, node_id, depth) AS (
    SELECT c.id AS root_id, c.id AS node_id, 0
    FROM collections c
    WHERE c.id IN (sqlc.slice('root_ids'))
    UNION ALL
    SELECT s.root_id, c.id, s.depth + 1
    FROM collections c
    JOIN subtree s ON c.parent_collection_id = s.node_id
    WHERE s.depth < 32
)
SELECT
    CAST(s.root_id AS INTEGER) AS collection_id,
    COUNT(ci.entry_id) AS total_items
FROM subtree s
LEFT JOIN collection_items ci ON ci.collection_id = s.node_id
GROUP BY s.root_id
ORDER BY s.root_id ASC;

-- name: ListRootIDsContainingEntry :many
WITH RECURSIVE subtree(root_id, node_id, depth) AS (
    SELECT c.id AS root_id, c.id AS node_id, 0
    FROM collections c
    WHERE c.id IN (sqlc.slice('root_ids'))
    UNION ALL
    SELECT s.root_id, c.id, s.depth + 1
    FROM collections c
    JOIN subtree s ON c.parent_collection_id = s.node_id
    WHERE s.depth < 32
)
SELECT DISTINCT CAST(s.root_id AS INTEGER) AS root_id
FROM subtree s
JOIN collection_items ci ON ci.collection_id = s.node_id
WHERE ci.entry_id = ?
ORDER BY s.root_id ASC;

-- name: ListChildIDsContainingEntryByParentIDs :many
WITH RECURSIVE child_subtree(parent_id, child_id, node_id, depth) AS (
    SELECT p.id AS parent_id, c.id AS child_id, c.id AS node_id, 0
    FROM collections c
    JOIN collections p ON p.id = c.parent_collection_id
    WHERE p.id IN (sqlc.slice('parent_ids'))
    UNION ALL
    SELECT cs.parent_id, cs.child_id, c.id, cs.depth + 1
    FROM collections c
    JOIN child_subtree cs ON c.parent_collection_id = cs.node_id
    WHERE cs.depth < 32
)
SELECT DISTINCT
    CAST(cs.child_id AS INTEGER) AS child_id,
    CAST(cs.parent_id AS INTEGER) AS parent_id
FROM child_subtree cs
JOIN collection_items ci ON ci.collection_id = cs.node_id
WHERE ci.entry_id = ?
ORDER BY cs.parent_id ASC, cs.child_id ASC;

-- name: ShiftAllChildCollectionSortOrders :execrows
UPDATE collections
SET sort_order = sort_order + CAST(sqlc.arg('delta') AS INTEGER)
WHERE parent_collection_id = CAST(sqlc.arg('parent_collection_id') AS INTEGER);

-- name: ShiftChildCollectionSortOrderRange :execrows
UPDATE collections
SET sort_order = sort_order + CAST(sqlc.arg('delta') AS INTEGER)
WHERE parent_collection_id = CAST(sqlc.arg('parent_collection_id') AS INTEGER)
  AND sort_order >= CAST(sqlc.arg('min_sort_order') AS INTEGER)
  AND sort_order <= CAST(sqlc.arg('max_sort_order') AS INTEGER);

-- name: UpdateChildCollectionSortOrder :execrows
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

-- name: DeleteCollectionMembersByCollectionID :execrows
DELETE FROM collection_members
WHERE collection_id = ?;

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

-- name: DeleteCollectionSubscriptionsByCollectionID :execrows
DELETE FROM collection_subscriptions
WHERE collection_id = ?;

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
-- Collection Items & Deck-Item Overlays (parent-authorized via collection_id)
-- =============================================================================

-- name: ListCollectionItems :many
SELECT
    ci.collection_id,
    ci.entry_id,
    le.public_id AS entry_public_id,
    le.kind AS entry_kind,
    ci.parent_entry_id,
    ple.public_id AS parent_entry_public_id,
    ci.parent_role,
    ci.sort_order,
    ci.note,
    ci.reading_selection_mode,
    ci.added_by_user_id,
    ci.created_at,
    ci.updated_at,
    k.character AS kanji_character,
    k.stroke_count AS kanji_stroke_count,
    k.jlpt_level AS kanji_jlpt_level,
    k.joyo_grade AS kanji_joyo_grade,
    CAST(COALESCE(
        (
            SELECT km.meaning
            FROM kanji_meanings km
            WHERE km.kanji_id = k.id
              AND km.locale = CAST(sqlc.arg('locale') AS TEXT)
            ORDER BY km.is_primary DESC, km.sort_order ASC, km.id ASC
            LIMIT 1
        ),
        (
            SELECT km.meaning
            FROM kanji_meanings km
            WHERE km.kanji_id = k.id
              AND km.locale = CAST(sqlc.arg('primary_locale') AS TEXT)
            ORDER BY km.is_primary DESC, km.sort_order ASC, km.id ASC
            LIMIT 1
        ),
        (
            SELECT km.meaning
            FROM kanji_meanings km
            WHERE km.kanji_id = k.id
              AND km.locale = 'en'
            ORDER BY km.is_primary DESC, km.sort_order ASC, km.id ASC
            LIMIT 1
        ),
        ''
    ) AS TEXT) AS kanji_primary_meaning,
    r.slug AS radical_slug,
    r.character AS radical_character,
    r.kangxi_number AS radical_kangxi_number,
    r.stroke_count AS radical_stroke_count,
    r.japanese_name AS radical_japanese_name,
    CAST(COALESCE(rt_req.name, rt_pri.name, rt_en.name, '') AS TEXT) AS radical_name,
    CAST(COALESCE((
        SELECT GROUP_CONCAT(rp.position, ',')
        FROM (
            SELECT position
            FROM radical_positions
            WHERE radical_id = r.id
            ORDER BY position ASC
        ) rp
    ), '') AS TEXT) AS radical_positions,
    v.display_form AS vocab_display_form,
    v.primary_reading AS vocab_primary_reading,
    v.is_common AS vocab_is_common,
    v.usually_kana AS vocab_usually_kana,
    v.frequency_rank AS vocab_frequency_rank,
    v.jlpt_level AS vocab_jlpt_level,
    CAST(COALESCE(
        (
            SELECT vsg.gloss
            FROM vocab_senses vs
            JOIN vocab_sense_glosses vsg ON vsg.sense_id = vs.id AND vsg.locale = CAST(sqlc.arg('locale') AS TEXT)
            WHERE vs.vocab_id = v.id
            ORDER BY vs.sort_order ASC, vsg.is_expl ASC, vsg.sort_order ASC, vsg.id ASC
            LIMIT 1
        ),
        (
            SELECT vsg.gloss
            FROM vocab_senses vs
            JOIN vocab_sense_glosses vsg ON vsg.sense_id = vs.id AND vsg.locale = CAST(sqlc.arg('primary_locale') AS TEXT)
            WHERE vs.vocab_id = v.id
            ORDER BY vs.sort_order ASC, vsg.is_expl ASC, vsg.sort_order ASC, vsg.id ASC
            LIMIT 1
        ),
        (
            SELECT vsg.gloss
            FROM vocab_senses vs
            JOIN vocab_sense_glosses vsg ON vsg.sense_id = vs.id AND vsg.locale = 'en'
            WHERE vs.vocab_id = v.id
            ORDER BY vs.sort_order ASC, vsg.is_expl ASC, vsg.sort_order ASC, vsg.id ASC
            LIMIT 1
        ),
        ''
    ) AS TEXT) AS vocab_primary_gloss,
    CAST((
        SELECT COUNT(*)
        FROM collection_item_overlay_synonyms cios
        WHERE cios.collection_id = ci.collection_id
          AND cios.entry_id = ci.entry_id
          AND EXISTS (
              SELECT 1
              FROM collection_locales cl
              WHERE cl.collection_id = sqlc.arg('root_collection_id')
                AND cl.locale = cios.locale
          )
    ) AS INTEGER) AS synonym_count,
    CAST((
        SELECT COUNT(*)
        FROM collection_item_overlay_reading_rules ciorr
        WHERE ciorr.collection_id = ci.collection_id
          AND ciorr.entry_id = ci.entry_id
    ) AS INTEGER) AS reading_rule_count,
    CAST((
        SELECT COUNT(*)
        FROM collection_item_overlay_custom_readings ciocr
        WHERE ciocr.collection_id = ci.collection_id
          AND ciocr.entry_id = ci.entry_id
    ) AS INTEGER) AS custom_reading_count,
    CAST((
        SELECT COUNT(*)
        FROM collection_item_overlay_meaning_rules ciomr
        WHERE ciomr.collection_id = ci.collection_id
          AND ciomr.entry_id = ci.entry_id
          AND EXISTS (
              SELECT 1
              FROM collection_locales cl
              WHERE cl.collection_id = sqlc.arg('root_collection_id')
                AND cl.locale = ciomr.locale
          )
    ) AS INTEGER) AS meaning_rule_count,
    CAST(EXISTS (
        SELECT 1
        FROM collection_item_overlay_translations ciot
        WHERE ciot.collection_id = ci.collection_id
          AND ciot.entry_id = ci.entry_id
          AND (ciot.meaning_mnemonic != '' OR ciot.reading_mnemonic != '')
          AND EXISTS (
              SELECT 1
              FROM collection_locales cl
              WHERE cl.collection_id = sqlc.arg('root_collection_id')
                AND cl.locale = ciot.locale
          )
    ) AS INTEGER) AS has_mnemonic,
    CAST((ci.note != '') AS INTEGER) AS has_note
FROM collection_items ci
JOIN lexicon_entries le ON le.id = ci.entry_id
LEFT JOIN lexicon_entries ple ON ple.id = ci.parent_entry_id
LEFT JOIN kanji k ON k.id = le.id AND le.kind = 'kanji'
LEFT JOIN radicals r ON r.id = le.id AND le.kind = 'radical'
LEFT JOIN vocab v ON v.id = le.id AND le.kind = 'vocab'
LEFT JOIN radical_translations rt_req ON rt_req.radical_id = r.id AND rt_req.locale = CAST(sqlc.arg('locale') AS TEXT)
LEFT JOIN radical_translations rt_pri ON rt_pri.radical_id = r.id AND rt_pri.locale = CAST(sqlc.arg('primary_locale') AS TEXT)
LEFT JOIN radical_translations rt_en ON rt_en.radical_id = r.id AND rt_en.locale = 'en'
WHERE ci.collection_id = sqlc.arg('collection_id')
  AND (
      CAST(sqlc.narg('kind') AS TEXT) IS NULL
      OR le.kind = CAST(sqlc.narg('kind') AS TEXT)
  )
  AND (
      CAST(sqlc.narg('q') AS TEXT) IS NULL
      OR CAST(sqlc.narg('q') AS TEXT) = ''
      OR (ci.note != '' AND (COALESCE((SELECT trim(group_concat(CASE WHEN jt.key = 'text' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' THEN jt.value WHEN jt.key = 'base' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN jt.value WHEN jt.key = 'rt' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN '(' || jt.value || ')' WHEN jt.key = 'title' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN jt.value || char(10) || char(10) WHEN jt.key = 'type' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' AND jt.value = 'hardBreak' THEN char(10) WHEN jt.key = 'type' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' AND jt.value IN ('paragraph', 'heading', 'codeBlock', 'tableRow', 'callout') THEN char(10) || char(10) ELSE '' END, ''), char(10)) FROM json_tree(ci.note) AS jt WHERE jt.type = 'text' AND jt.key IN ('text', 'base', 'rt', 'title', 'type')), '') LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\'))
      OR EXISTS (
          SELECT 1
          FROM collection_item_overlay_translations ciot
          WHERE ciot.collection_id = ci.collection_id
            AND ciot.entry_id = ci.entry_id
            AND EXISTS (
                SELECT 1
                FROM collection_locales cl
                WHERE cl.collection_id = sqlc.arg('root_collection_id')
                  AND cl.locale = ciot.locale
            )
            AND (
                (ciot.meaning_mnemonic != '' AND (COALESCE((SELECT trim(group_concat(CASE WHEN jt.key = 'text' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' THEN jt.value WHEN jt.key = 'base' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN jt.value WHEN jt.key = 'rt' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN '(' || jt.value || ')' WHEN jt.key = 'title' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN jt.value || char(10) || char(10) WHEN jt.key = 'type' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' AND jt.value = 'hardBreak' THEN char(10) WHEN jt.key = 'type' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' AND jt.value IN ('paragraph', 'heading', 'codeBlock', 'tableRow', 'callout') THEN char(10) || char(10) ELSE '' END, ''), char(10)) FROM json_tree(ciot.meaning_mnemonic) AS jt WHERE jt.type = 'text' AND jt.key IN ('text', 'base', 'rt', 'title', 'type')), '') LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\'))
                OR (ciot.reading_mnemonic != '' AND (COALESCE((SELECT trim(group_concat(CASE WHEN jt.key = 'text' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' THEN jt.value WHEN jt.key = 'base' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN jt.value WHEN jt.key = 'rt' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN '(' || jt.value || ')' WHEN jt.key = 'title' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN jt.value || char(10) || char(10) WHEN jt.key = 'type' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' AND jt.value = 'hardBreak' THEN char(10) WHEN jt.key = 'type' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' AND jt.value IN ('paragraph', 'heading', 'codeBlock', 'tableRow', 'callout') THEN char(10) || char(10) ELSE '' END, ''), char(10)) FROM json_tree(ciot.reading_mnemonic) AS jt WHERE jt.type = 'text' AND jt.key IN ('text', 'base', 'rt', 'title', 'type')), '') LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\'))
            )
      )
      OR (k.character IS NOT NULL AND (k.character LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\'))
      OR (r.character IS NOT NULL AND (r.character LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\'))
      OR (r.slug IS NOT NULL AND (r.slug LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\'))
      OR (v.display_form IS NOT NULL AND (v.display_form LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\'))
      OR (v.primary_reading IS NOT NULL AND (v.primary_reading LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\'))
      OR EXISTS (
          SELECT 1
          FROM vocab_forms vf
          WHERE vf.vocab_id = ci.entry_id
            AND (vf.form LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
      )
      OR EXISTS (
          SELECT 1
          FROM vocab_readings vr
          WHERE vr.vocab_id = ci.entry_id
            AND (vr.reading LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
      )
      OR EXISTS (
          SELECT 1
          FROM vocab_senses vs
          JOIN vocab_sense_glosses vsg ON vsg.sense_id = vs.id
          WHERE vs.vocab_id = ci.entry_id
            AND (vsg.gloss LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
      )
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
      OR EXISTS (
          SELECT 1
          FROM collection_item_overlay_synonyms cios
          WHERE cios.collection_id = ci.collection_id
            AND cios.entry_id = ci.entry_id
            AND EXISTS (
                SELECT 1
                FROM collection_locales cl
                WHERE cl.collection_id = sqlc.arg('root_collection_id')
                  AND cl.locale = cios.locale
            )
            AND (cios.synonym LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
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
LEFT JOIN lexicon_entries ple ON ple.id = ci.parent_entry_id
LEFT JOIN kanji k ON k.id = le.id AND le.kind = 'kanji'
LEFT JOIN radicals r ON r.id = le.id AND le.kind = 'radical'
LEFT JOIN vocab v ON v.id = le.id AND le.kind = 'vocab'
WHERE ci.collection_id = sqlc.arg('collection_id')
  AND (
      CAST(sqlc.narg('kind') AS TEXT) IS NULL
      OR le.kind = CAST(sqlc.narg('kind') AS TEXT)
  )
  AND (
      CAST(sqlc.narg('q') AS TEXT) IS NULL
      OR CAST(sqlc.narg('q') AS TEXT) = ''
      OR (ci.note != '' AND (COALESCE((SELECT trim(group_concat(CASE WHEN jt.key = 'text' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' THEN jt.value WHEN jt.key = 'base' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN jt.value WHEN jt.key = 'rt' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN '(' || jt.value || ')' WHEN jt.key = 'title' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN jt.value || char(10) || char(10) WHEN jt.key = 'type' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' AND jt.value = 'hardBreak' THEN char(10) WHEN jt.key = 'type' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' AND jt.value IN ('paragraph', 'heading', 'codeBlock', 'tableRow', 'callout') THEN char(10) || char(10) ELSE '' END, ''), char(10)) FROM json_tree(ci.note) AS jt WHERE jt.type = 'text' AND jt.key IN ('text', 'base', 'rt', 'title', 'type')), '') LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\'))
      OR EXISTS (
          SELECT 1
          FROM collection_item_overlay_translations ciot
          WHERE ciot.collection_id = ci.collection_id
            AND ciot.entry_id = ci.entry_id
            AND EXISTS (
                SELECT 1
                FROM collection_locales cl
                WHERE cl.collection_id = sqlc.arg('root_collection_id')
                  AND cl.locale = ciot.locale
            )
            AND (
                (ciot.meaning_mnemonic != '' AND (COALESCE((SELECT trim(group_concat(CASE WHEN jt.key = 'text' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' THEN jt.value WHEN jt.key = 'base' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN jt.value WHEN jt.key = 'rt' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN '(' || jt.value || ')' WHEN jt.key = 'title' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN jt.value || char(10) || char(10) WHEN jt.key = 'type' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' AND jt.value = 'hardBreak' THEN char(10) WHEN jt.key = 'type' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' AND jt.value IN ('paragraph', 'heading', 'codeBlock', 'tableRow', 'callout') THEN char(10) || char(10) ELSE '' END, ''), char(10)) FROM json_tree(ciot.meaning_mnemonic) AS jt WHERE jt.type = 'text' AND jt.key IN ('text', 'base', 'rt', 'title', 'type')), '') LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\'))
                OR (ciot.reading_mnemonic != '' AND (COALESCE((SELECT trim(group_concat(CASE WHEN jt.key = 'text' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' THEN jt.value WHEN jt.key = 'base' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN jt.value WHEN jt.key = 'rt' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN '(' || jt.value || ')' WHEN jt.key = 'title' AND jt.path LIKE '%.attrs' AND jt.path NOT LIKE '%.marks%' THEN jt.value || char(10) || char(10) WHEN jt.key = 'type' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' AND jt.value = 'hardBreak' THEN char(10) WHEN jt.key = 'type' AND jt.path NOT LIKE '%.attrs%' AND jt.path NOT LIKE '%.marks%' AND jt.value IN ('paragraph', 'heading', 'codeBlock', 'tableRow', 'callout') THEN char(10) || char(10) ELSE '' END, ''), char(10)) FROM json_tree(ciot.reading_mnemonic) AS jt WHERE jt.type = 'text' AND jt.key IN ('text', 'base', 'rt', 'title', 'type')), '') LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\'))
            )
      )
      OR (k.character IS NOT NULL AND (k.character LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\'))
      OR (r.character IS NOT NULL AND (r.character LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\'))
      OR (r.slug IS NOT NULL AND (r.slug LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\'))
      OR (v.display_form IS NOT NULL AND (v.display_form LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\'))
      OR (v.primary_reading IS NOT NULL AND (v.primary_reading LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\'))
      OR EXISTS (
          SELECT 1
          FROM vocab_forms vf
          WHERE vf.vocab_id = ci.entry_id
            AND (vf.form LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
      )
      OR EXISTS (
          SELECT 1
          FROM vocab_readings vr
          WHERE vr.vocab_id = ci.entry_id
            AND (vr.reading LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
      )
      OR EXISTS (
          SELECT 1
          FROM vocab_senses vs
          JOIN vocab_sense_glosses vsg ON vsg.sense_id = vs.id
          WHERE vs.vocab_id = ci.entry_id
            AND (vsg.gloss LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
      )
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
      OR EXISTS (
          SELECT 1
          FROM collection_item_overlay_synonyms cios
          WHERE cios.collection_id = ci.collection_id
            AND cios.entry_id = ci.entry_id
            AND EXISTS (
                SELECT 1
                FROM collection_locales cl
                WHERE cl.collection_id = sqlc.arg('root_collection_id')
                  AND cl.locale = cios.locale
            )
            AND (cios.synonym LIKE ('%' || replace(replace(replace(CAST(sqlc.narg('q') AS TEXT), '\', '\\'), '%', '\%'), '_', '\_') || '%') ESCAPE '\')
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
    parent_entry_id,
    parent_role,
    sort_order,
    note,
    reading_selection_mode,
    added_by_user_id,
    created_at,
    updated_at
FROM collection_items
WHERE collection_id = ?
  AND entry_id = ?;

-- name: ListCollectionItemsByEntryIDs :many
SELECT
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
FROM collection_items
WHERE collection_id = ?
  AND entry_id IN (sqlc.slice('entry_ids'))
ORDER BY sort_order ASC, entry_id ASC;

-- name: ListCollectionItemEntryIDs :many
SELECT
    ci.entry_id,
    le.public_id AS entry_public_id,
    le.kind AS entry_kind,
    ci.parent_entry_id,
    ci.parent_role,
    ci.sort_order
FROM collection_items ci
JOIN lexicon_entries le ON le.id = ci.entry_id
WHERE ci.collection_id = ?
ORDER BY ci.sort_order ASC, le.public_id ASC;

-- name: ListCollectionEntryPresence :many
SELECT entry_id
FROM collection_items
WHERE collection_id = CAST(sqlc.arg('collection_id') AS INTEGER)
  AND entry_id IN (sqlc.slice('entry_ids'))
ORDER BY entry_id ASC;

-- name: ListCollectionItemsForClone :many
SELECT
    entry_id,
    parent_entry_id,
    parent_role,
    sort_order,
    note,
    reading_selection_mode
FROM collection_items
WHERE collection_id = ?
ORDER BY sort_order ASC, entry_id ASC;

-- name: ListCoveredEntriesInEarlierCollections :many
SELECT
    ci.collection_id,
    ci.entry_id
FROM collection_items ci
WHERE ci.collection_id IN (sqlc.slice('earlier_collection_ids'))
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
VALUES (
    sqlc.arg('collection_id'),
    sqlc.arg('entry_id'),
    sqlc.narg('parent_entry_id'),
    CASE
        WHEN CAST(sqlc.narg('parent_entry_id') AS INTEGER) IS NOT NULL
        THEN COALESCE(CAST(sqlc.narg('parent_role') AS TEXT), 'vocab')
        ELSE CAST(sqlc.narg('parent_role') AS TEXT)
    END,
    sqlc.arg('sort_order'),
    sqlc.arg('note'),
    sqlc.arg('reading_selection_mode'),
    sqlc.narg('added_by_user_id'),
    sqlc.arg('created_at'),
    sqlc.arg('updated_at')
)
RETURNING
    collection_id,
    entry_id,
    parent_entry_id,
    parent_role,
    sort_order,
    note,
    reading_selection_mode,
    added_by_user_id,
    created_at,
    updated_at;

-- name: UpdateCollectionItemParent :execrows
UPDATE collection_items
SET parent_entry_id = sqlc.narg('parent_entry_id'),
    parent_role = CASE
        WHEN CAST(sqlc.narg('parent_entry_id') AS INTEGER) IS NOT NULL
        THEN COALESCE(CAST(sqlc.narg('parent_role') AS TEXT), 'vocab')
        ELSE CAST(sqlc.narg('parent_role') AS TEXT)
    END,
    updated_at = sqlc.arg('updated_at')
WHERE collection_id = sqlc.arg('collection_id')
  AND entry_id = sqlc.arg('entry_id');

-- name: DetachCollectionItemChildren :execrows
UPDATE collection_items
SET parent_entry_id = NULL,
    parent_role = NULL,
    updated_at = sqlc.arg('updated_at')
WHERE collection_id = sqlc.arg('collection_id')
  AND parent_entry_id = sqlc.arg('parent_entry_id');

-- name: ListCollectionItemChildren :many
SELECT
    ci.collection_id,
    ci.entry_id,
    le.public_id AS entry_public_id,
    le.kind AS entry_kind,
    ci.parent_entry_id,
    ci.parent_role,
    ci.sort_order,
    ci.note,
    ci.reading_selection_mode,
    ci.added_by_user_id,
    ci.created_at,
    ci.updated_at
FROM collection_items ci
JOIN lexicon_entries le ON le.id = ci.entry_id
WHERE ci.collection_id = sqlc.arg('collection_id')
  AND ci.parent_entry_id = sqlc.arg('parent_entry_id')
ORDER BY ci.sort_order ASC, le.public_id ASC;

-- name: CountCollectionItemChildrenByParentIDs :many
SELECT
    CAST(parent_entry_id AS INTEGER) AS parent_entry_id,
    COUNT(*) AS child_count
FROM collection_items
WHERE collection_id = sqlc.arg('collection_id')
  AND parent_entry_id IN (sqlc.slice('parent_entry_ids'))
GROUP BY parent_entry_id
ORDER BY parent_entry_id ASC;

-- name: UpdateCollectionItemNote :execrows
UPDATE collection_items
SET note = ?, updated_at = ?
WHERE collection_id = ?
  AND entry_id = ?;

-- name: UpdateCollectionItemOverlay :execrows
UPDATE collection_items
SET
    note = ?,
    reading_selection_mode = ?,
    updated_at = ?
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

-- =============================================================================
-- Deck-Item Overlay Child Tables (parent-authorized via collection_items)
-- =============================================================================

-- name: ListCollectionItemOverlayTranslations :many
SELECT
    collection_id,
    entry_id,
    locale,
    meaning_selection_mode,
    meaning_mnemonic,
    reading_mnemonic,
    created_at,
    updated_at
FROM collection_item_overlay_translations
WHERE collection_id = ?
  AND entry_id = ?
ORDER BY locale ASC;

-- name: ListCollectionItemOverlayTranslationsByEntryIDs :many
SELECT
    collection_id,
    entry_id,
    locale,
    meaning_selection_mode,
    meaning_mnemonic,
    reading_mnemonic,
    created_at,
    updated_at
FROM collection_item_overlay_translations
WHERE collection_id = ?
  AND entry_id IN (sqlc.slice('entry_ids'))
ORDER BY entry_id ASC, locale ASC;

-- name: ListCollectionItemOverlayTranslationsByCollectionID :many
SELECT
    collection_id,
    entry_id,
    locale,
    meaning_selection_mode,
    meaning_mnemonic,
    reading_mnemonic,
    created_at,
    updated_at
FROM collection_item_overlay_translations
WHERE collection_id = ?
ORDER BY entry_id ASC, locale ASC;

-- name: UpsertCollectionItemOverlayTranslation :exec
INSERT INTO collection_item_overlay_translations (
    collection_id,
    entry_id,
    locale,
    meaning_selection_mode,
    meaning_mnemonic,
    reading_mnemonic,
    created_at,
    updated_at
)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT (collection_id, entry_id, locale) DO UPDATE SET
    meaning_selection_mode = excluded.meaning_selection_mode,
    meaning_mnemonic = excluded.meaning_mnemonic,
    reading_mnemonic = excluded.reading_mnemonic,
    updated_at = excluded.updated_at;

-- name: DeleteCollectionItemOverlayTranslations :execrows
DELETE FROM collection_item_overlay_translations
WHERE collection_id = ?
  AND entry_id = ?;

-- name: DeleteCollectionItemOverlayTranslationByLocale :execrows
DELETE FROM collection_item_overlay_translations
WHERE collection_id = ?
  AND entry_id = ?
  AND locale = ?;

-- name: ListCollectionItemOverlaySynonyms :many
SELECT collection_id, entry_id, locale, synonym_norm, synonym, sort_order, created_at
FROM collection_item_overlay_synonyms
WHERE collection_id = ?
  AND entry_id = ?
ORDER BY locale ASC, sort_order ASC, synonym_norm ASC;

-- name: ListCollectionItemOverlaySynonymsByEntryIDs :many
SELECT collection_id, entry_id, locale, synonym_norm, synonym, sort_order, created_at
FROM collection_item_overlay_synonyms
WHERE collection_id = ?
  AND entry_id IN (sqlc.slice('entry_ids'))
ORDER BY entry_id ASC, locale ASC, sort_order ASC, synonym_norm ASC;

-- name: ListCollectionItemOverlaySynonymsByCollectionID :many
SELECT collection_id, entry_id, locale, synonym_norm, synonym, sort_order, created_at
FROM collection_item_overlay_synonyms
WHERE collection_id = ?
ORDER BY entry_id ASC, locale ASC, sort_order ASC, synonym_norm ASC;

-- name: InsertCollectionItemOverlaySynonym :exec
INSERT INTO collection_item_overlay_synonyms (
    collection_id, entry_id, locale, synonym_norm, synonym, sort_order, created_at
)
VALUES (?, ?, ?, ?, ?, ?, ?);

-- name: DeleteCollectionItemOverlaySynonyms :execrows
DELETE FROM collection_item_overlay_synonyms
WHERE collection_id = ?
  AND entry_id = ?;

-- name: DeleteCollectionItemOverlaySynonymsByLocale :execrows
DELETE FROM collection_item_overlay_synonyms
WHERE collection_id = ?
  AND entry_id = ?
  AND locale = ?;

-- name: ListCollectionItemOverlayReadingRules :many
SELECT collection_id, entry_id, reading_type, reading, okurigana, created_at
FROM collection_item_overlay_reading_rules
WHERE collection_id = ?
  AND entry_id = ?
ORDER BY reading_type ASC, reading ASC, okurigana ASC;

-- name: ListCollectionItemOverlayReadingRulesByEntryIDs :many
SELECT collection_id, entry_id, reading_type, reading, okurigana, created_at
FROM collection_item_overlay_reading_rules
WHERE collection_id = ?
  AND entry_id IN (sqlc.slice('entry_ids'))
ORDER BY entry_id ASC, reading_type ASC, reading ASC, okurigana ASC;

-- name: ListCollectionItemOverlayReadingRulesByCollectionID :many
SELECT collection_id, entry_id, reading_type, reading, okurigana, created_at
FROM collection_item_overlay_reading_rules
WHERE collection_id = ?
ORDER BY entry_id ASC, reading_type ASC, reading ASC, okurigana ASC;

-- name: InsertCollectionItemOverlayReadingRule :exec
INSERT INTO collection_item_overlay_reading_rules (
    collection_id, entry_id, reading_type, reading, okurigana, created_at
)
VALUES (?, ?, ?, ?, ?, ?);

-- name: DeleteCollectionItemOverlayReadingRules :execrows
DELETE FROM collection_item_overlay_reading_rules
WHERE collection_id = ?
  AND entry_id = ?;

-- name: ListCollectionItemOverlayCustomReadings :many
SELECT collection_id, entry_id, reading_type, reading, okurigana, is_primary, sort_order, created_at
FROM collection_item_overlay_custom_readings
WHERE collection_id = ?
  AND entry_id = ?
ORDER BY sort_order ASC, reading_type ASC, reading ASC, okurigana ASC;

-- name: ListCollectionItemOverlayCustomReadingsByEntryIDs :many
SELECT collection_id, entry_id, reading_type, reading, okurigana, is_primary, sort_order, created_at
FROM collection_item_overlay_custom_readings
WHERE collection_id = ?
  AND entry_id IN (sqlc.slice('entry_ids'))
ORDER BY entry_id ASC, sort_order ASC, reading_type ASC, reading ASC, okurigana ASC;

-- name: ListCollectionItemOverlayCustomReadingsByCollectionID :many
SELECT collection_id, entry_id, reading_type, reading, okurigana, is_primary, sort_order, created_at
FROM collection_item_overlay_custom_readings
WHERE collection_id = ?
ORDER BY entry_id ASC, sort_order ASC, reading_type ASC, reading ASC, okurigana ASC;

-- name: InsertCollectionItemOverlayCustomReading :exec
INSERT INTO collection_item_overlay_custom_readings (
    collection_id, entry_id, reading_type, reading, okurigana, is_primary, sort_order, created_at
)
VALUES (?, ?, ?, ?, ?, ?, ?, ?);

-- name: DeleteCollectionItemOverlayCustomReadings :execrows
DELETE FROM collection_item_overlay_custom_readings
WHERE collection_id = ?
  AND entry_id = ?;

-- name: ListCollectionItemOverlayMeaningRules :many
SELECT collection_id, entry_id, locale, meaning_norm, created_at
FROM collection_item_overlay_meaning_rules
WHERE collection_id = ?
  AND entry_id = ?
ORDER BY locale ASC, meaning_norm ASC;

-- name: ListCollectionItemOverlayMeaningRulesByEntryIDs :many
SELECT collection_id, entry_id, locale, meaning_norm, created_at
FROM collection_item_overlay_meaning_rules
WHERE collection_id = ?
  AND entry_id IN (sqlc.slice('entry_ids'))
ORDER BY entry_id ASC, locale ASC, meaning_norm ASC;

-- name: ListCollectionItemOverlayMeaningRulesByCollectionID :many
SELECT collection_id, entry_id, locale, meaning_norm, created_at
FROM collection_item_overlay_meaning_rules
WHERE collection_id = ?
ORDER BY entry_id ASC, locale ASC, meaning_norm ASC;

-- name: InsertCollectionItemOverlayMeaningRule :exec
INSERT INTO collection_item_overlay_meaning_rules (
    collection_id, entry_id, locale, meaning_norm, created_at
)
VALUES (?, ?, ?, ?, ?);

-- name: DeleteCollectionItemOverlayMeaningRules :execrows
DELETE FROM collection_item_overlay_meaning_rules
WHERE collection_id = ?
  AND entry_id = ?;

-- name: DeleteCollectionItemOverlayMeaningRulesByLocale :execrows
DELETE FROM collection_item_overlay_meaning_rules
WHERE collection_id = ?
  AND entry_id = ?
  AND locale = ?;

-- =============================================================================
-- Deck-Tree Scope & Smart Vocab Suggestions (authorized via effective root)
-- =============================================================================

-- ListDeckTreeScopeKanjiIDs returns all distinct kanji entry IDs present in collection_id
-- or any collection strictly earlier in depth-first pre-order traversal from its root.
-- name: ListDeckTreeScopeKanjiIDs :many
WITH RECURSIVE
ancestors(id, depth) AS (
    SELECT id, 0
    FROM collections
    WHERE id = CAST(sqlc.arg('collection_id') AS INTEGER)
    UNION ALL
    SELECT c.parent_collection_id, a.depth + 1
    FROM collections c
    JOIN ancestors a ON c.id = a.id
    WHERE c.parent_collection_id IS NOT NULL
      AND a.depth < 32
),
root_node(id) AS (
    SELECT c.id
    FROM collections c
    JOIN ancestors a ON a.id = c.id
    WHERE c.parent_collection_id IS NULL
    LIMIT 1
),
tree(id, tree_path, depth) AS (
    SELECT c.id, '' AS tree_path, 0 AS depth
    FROM collections c
    JOIN root_node r ON r.id = c.id
    UNION ALL
    SELECT
        c.id,
        CASE
            WHEN t.tree_path = '' THEN printf('%012d', COALESCE(c.sort_order, 0))
            ELSE t.tree_path || '/' || printf('%012d', COALESCE(c.sort_order, 0))
        END AS tree_path,
        t.depth + 1 AS depth
    FROM collections c
    JOIN tree t ON c.parent_collection_id = t.id
    WHERE t.depth < 32
),
target(target_path) AS (
    SELECT tr.tree_path
    FROM tree tr
    WHERE tr.id = CAST(sqlc.arg('collection_id') AS INTEGER)
)
SELECT DISTINCT CAST(ci.entry_id AS INTEGER) AS kanji_id
FROM tree t
CROSS JOIN target
JOIN collection_items ci ON ci.collection_id = t.id
JOIN lexicon_entries le ON le.id = ci.entry_id AND le.kind = 'kanji'
WHERE t.tree_path <= target.target_path
ORDER BY kanji_id ASC;

-- name: CountDeckKanjiVocabSuggestions :one
WITH RECURSIVE
ancestors(id, depth) AS (
    SELECT id, 0
    FROM collections
    WHERE id = CAST(sqlc.arg('collection_id') AS INTEGER)
    UNION ALL
    SELECT c.parent_collection_id, a.depth + 1
    FROM collections c
    JOIN ancestors a ON c.id = a.id
    WHERE c.parent_collection_id IS NOT NULL
      AND a.depth < 32
),
root_node(id) AS (
    SELECT c.id
    FROM collections c
    JOIN ancestors a ON a.id = c.id
    WHERE c.parent_collection_id IS NULL
    LIMIT 1
),
tree(id, tree_path, depth) AS (
    SELECT c.id, '' AS tree_path, 0 AS depth
    FROM collections c
    JOIN root_node r ON r.id = c.id
    UNION ALL
    SELECT
        c.id,
        CASE
            WHEN t.tree_path = '' THEN printf('%012d', COALESCE(c.sort_order, 0))
            ELSE t.tree_path || '/' || printf('%012d', COALESCE(c.sort_order, 0))
        END AS tree_path,
        t.depth + 1 AS depth
    FROM collections c
    JOIN tree t ON c.parent_collection_id = t.id
    WHERE t.depth < 32
),
target(target_path) AS (
    SELECT tr.tree_path
    FROM tree tr
    WHERE tr.id = CAST(sqlc.arg('collection_id') AS INTEGER)
),
allowed_kanji(kanji_id) AS (
    SELECT CAST(sqlc.arg('kanji_id') AS INTEGER)
    UNION
    SELECT ci.entry_id
    FROM tree t
    CROSS JOIN target
    JOIN collection_items ci ON ci.collection_id = t.id
    JOIN lexicon_entries le ON le.id = ci.entry_id AND le.kind = 'kanji'
    WHERE t.tree_path <= target.target_path
)
SELECT COUNT(*) AS total
FROM vocab_kanji vk
JOIN vocab v ON v.id = vk.vocab_id
WHERE vk.kanji_id = CAST(sqlc.arg('kanji_id') AS INTEGER)
  AND vk.in_primary_form = 1
  AND (
      CAST(sqlc.narg('include_usually_kana') AS INTEGER) = 1
      OR v.usually_kana = 0
  )
  AND (
      CAST(sqlc.narg('irregular_only') AS INTEGER) IS NULL
      OR CAST(sqlc.narg('irregular_only') AS INTEGER) = 0
      OR EXISTS (
          SELECT 1
          FROM vocab_kanji_readings vkr
          WHERE vkr.kanji_id = CAST(sqlc.arg('kanji_id') AS INTEGER)
            AND vkr.vocab_id = v.id
            AND vkr.in_primary_pair = 1
            AND vkr.is_irregular = 1
      )
  )
  AND (
      CAST(sqlc.narg('reading_norm') AS TEXT) IS NULL
      OR CAST(sqlc.narg('reading_norm') AS TEXT) = ''
      OR EXISTS (
          SELECT 1
          FROM vocab_kanji_readings vkr
          WHERE vkr.kanji_id = CAST(sqlc.arg('kanji_id') AS INTEGER)
            AND vkr.vocab_id = v.id
            AND vkr.in_primary_pair = 1
            AND vkr.reading_norm = CAST(sqlc.narg('reading_norm') AS TEXT)
            AND (
                CAST(sqlc.narg('okurigana') AS TEXT) IS NULL
                OR vkr.okurigana = CAST(sqlc.narg('okurigana') AS TEXT)
            )
      )
  )
  AND NOT EXISTS (
      SELECT 1
      FROM vocab_kanji vk_req
      WHERE vk_req.vocab_id = v.id
        AND vk_req.in_primary_form = 1
        AND vk_req.kanji_id NOT IN (SELECT ak.kanji_id FROM allowed_kanji ak)
  );

-- name: ListDeckKanjiVocabSuggestions :many
WITH RECURSIVE
ancestors(id, depth) AS (
    SELECT id, 0
    FROM collections
    WHERE id = CAST(sqlc.arg('collection_id') AS INTEGER)
    UNION ALL
    SELECT c.parent_collection_id, a.depth + 1
    FROM collections c
    JOIN ancestors a ON c.id = a.id
    WHERE c.parent_collection_id IS NOT NULL
      AND a.depth < 32
),
root_node(id) AS (
    SELECT c.id
    FROM collections c
    JOIN ancestors a ON a.id = c.id
    WHERE c.parent_collection_id IS NULL
    LIMIT 1
),
tree(id, tree_path, depth) AS (
    SELECT c.id, '' AS tree_path, 0 AS depth
    FROM collections c
    JOIN root_node r ON r.id = c.id
    UNION ALL
    SELECT
        c.id,
        CASE
            WHEN t.tree_path = '' THEN printf('%012d', COALESCE(c.sort_order, 0))
            ELSE t.tree_path || '/' || printf('%012d', COALESCE(c.sort_order, 0))
        END AS tree_path,
        t.depth + 1 AS depth
    FROM collections c
    JOIN tree t ON c.parent_collection_id = t.id
    WHERE t.depth < 32
),
target(target_path) AS (
    SELECT tr.tree_path
    FROM tree tr
    WHERE tr.id = CAST(sqlc.arg('collection_id') AS INTEGER)
),
allowed_kanji(kanji_id) AS (
    SELECT CAST(sqlc.arg('kanji_id') AS INTEGER)
    UNION
    SELECT ci.entry_id
    FROM tree t
    CROSS JOIN target
    JOIN collection_items ci ON ci.collection_id = t.id
    JOIN lexicon_entries le ON le.id = ci.entry_id AND le.kind = 'kanji'
    WHERE t.tree_path <= target.target_path
)
SELECT
    v.id,
    v.is_common,
    v.frequency_sort_key,
    v.usually_kana
FROM vocab_kanji vk
JOIN vocab v ON v.id = vk.vocab_id
WHERE vk.kanji_id = CAST(sqlc.arg('kanji_id') AS INTEGER)
  AND vk.in_primary_form = 1
  AND (
      CAST(sqlc.narg('include_usually_kana') AS INTEGER) = 1
      OR v.usually_kana = 0
  )
  AND (
      CAST(sqlc.narg('irregular_only') AS INTEGER) IS NULL
      OR CAST(sqlc.narg('irregular_only') AS INTEGER) = 0
      OR EXISTS (
          SELECT 1
          FROM vocab_kanji_readings vkr
          WHERE vkr.kanji_id = CAST(sqlc.arg('kanji_id') AS INTEGER)
            AND vkr.vocab_id = v.id
            AND vkr.in_primary_pair = 1
            AND vkr.is_irregular = 1
      )
  )
  AND (
      CAST(sqlc.narg('reading_norm') AS TEXT) IS NULL
      OR CAST(sqlc.narg('reading_norm') AS TEXT) = ''
      OR EXISTS (
          SELECT 1
          FROM vocab_kanji_readings vkr
          WHERE vkr.kanji_id = CAST(sqlc.arg('kanji_id') AS INTEGER)
            AND vkr.vocab_id = v.id
            AND vkr.in_primary_pair = 1
            AND vkr.reading_norm = CAST(sqlc.narg('reading_norm') AS TEXT)
            AND (
                CAST(sqlc.narg('okurigana') AS TEXT) IS NULL
                OR vkr.okurigana = CAST(sqlc.narg('okurigana') AS TEXT)
            )
      )
  )
  AND NOT EXISTS (
      SELECT 1
      FROM vocab_kanji vk_req
      WHERE vk_req.vocab_id = v.id
        AND vk_req.in_primary_form = 1
        AND vk_req.kanji_id NOT IN (SELECT ak.kanji_id FROM allowed_kanji ak)
  )
  AND (
      CAST(sqlc.narg('cursor_id') AS INTEGER) IS NULL
      OR v.is_common < CAST(sqlc.narg('cursor_is_common') AS INTEGER)
      OR (
          v.is_common = CAST(sqlc.narg('cursor_is_common') AS INTEGER)
          AND (
              v.frequency_sort_key > CAST(sqlc.narg('cursor_freq_key') AS INTEGER)
              OR (
                  v.frequency_sort_key = CAST(sqlc.narg('cursor_freq_key') AS INTEGER)
                  AND v.id > CAST(sqlc.narg('cursor_id') AS INTEGER)
              )
          )
      )
  )
ORDER BY v.is_common DESC, v.frequency_sort_key ASC, v.id ASC
LIMIT CAST(sqlc.arg('limit') AS INTEGER);

-- name: CountSearchDeckKanjiVocabSuggestions :one
WITH RECURSIVE
ancestors(id, depth) AS (
    SELECT id, 0
    FROM collections
    WHERE id = CAST(sqlc.arg('collection_id') AS INTEGER)
    UNION ALL
    SELECT c.parent_collection_id, a.depth + 1
    FROM collections c
    JOIN ancestors a ON c.id = a.id
    WHERE c.parent_collection_id IS NOT NULL
      AND a.depth < 32
),
root_node(id) AS (
    SELECT c.id
    FROM collections c
    JOIN ancestors a ON a.id = c.id
    WHERE c.parent_collection_id IS NULL
    LIMIT 1
),
tree(id, tree_path, depth) AS (
    SELECT c.id, '' AS tree_path, 0 AS depth
    FROM collections c
    JOIN root_node r ON r.id = c.id
    UNION ALL
    SELECT
        c.id,
        CASE
            WHEN t.tree_path = '' THEN printf('%012d', COALESCE(c.sort_order, 0))
            ELSE t.tree_path || '/' || printf('%012d', COALESCE(c.sort_order, 0))
        END AS tree_path,
        t.depth + 1 AS depth
    FROM collections c
    JOIN tree t ON c.parent_collection_id = t.id
    WHERE t.depth < 32
),
target(target_path) AS (
    SELECT tr.tree_path
    FROM tree tr
    WHERE tr.id = CAST(sqlc.arg('collection_id') AS INTEGER)
),
allowed_kanji(kanji_id) AS (
    SELECT CAST(sqlc.arg('kanji_id') AS INTEGER)
    UNION
    SELECT ci.entry_id
    FROM tree t
    CROSS JOIN target
    JOIN collection_items ci ON ci.collection_id = t.id
    JOIN lexicon_entries le ON le.id = ci.entry_id AND le.kind = 'kanji'
    WHERE t.tree_path <= target.target_path
)
SELECT COUNT(*) AS total
FROM vocab_fts
JOIN vocab v ON v.id = vocab_fts.rowid
JOIN vocab_kanji vk ON vk.vocab_id = v.id
WHERE vocab_fts MATCH CAST(sqlc.arg('fts_query') AS TEXT)
  AND vk.kanji_id = CAST(sqlc.arg('kanji_id') AS INTEGER)
  AND vk.in_primary_form = 1
  AND (
      CAST(sqlc.narg('include_usually_kana') AS INTEGER) = 1
      OR v.usually_kana = 0
  )
  AND (
      CAST(sqlc.narg('irregular_only') AS INTEGER) IS NULL
      OR CAST(sqlc.narg('irregular_only') AS INTEGER) = 0
      OR EXISTS (
          SELECT 1
          FROM vocab_kanji_readings vkr
          WHERE vkr.kanji_id = CAST(sqlc.arg('kanji_id') AS INTEGER)
            AND vkr.vocab_id = v.id
            AND vkr.in_primary_pair = 1
            AND vkr.is_irregular = 1
      )
  )
  AND (
      CAST(sqlc.narg('reading_norm') AS TEXT) IS NULL
      OR CAST(sqlc.narg('reading_norm') AS TEXT) = ''
      OR EXISTS (
          SELECT 1
          FROM vocab_kanji_readings vkr
          WHERE vkr.kanji_id = CAST(sqlc.arg('kanji_id') AS INTEGER)
            AND vkr.vocab_id = v.id
            AND vkr.in_primary_pair = 1
            AND vkr.reading_norm = CAST(sqlc.narg('reading_norm') AS TEXT)
            AND (
                CAST(sqlc.narg('okurigana') AS TEXT) IS NULL
                OR vkr.okurigana = CAST(sqlc.narg('okurigana') AS TEXT)
            )
      )
  )
  AND NOT EXISTS (
      SELECT 1
      FROM vocab_kanji vk_req
      WHERE vk_req.vocab_id = v.id
        AND vk_req.in_primary_form = 1
        AND vk_req.kanji_id NOT IN (SELECT ak.kanji_id FROM allowed_kanji ak)
  );

-- name: SearchDeckKanjiVocabSuggestions :many
WITH RECURSIVE
ancestors(id, depth) AS (
    SELECT id, 0
    FROM collections
    WHERE id = CAST(sqlc.arg('collection_id') AS INTEGER)
    UNION ALL
    SELECT c.parent_collection_id, a.depth + 1
    FROM collections c
    JOIN ancestors a ON c.id = a.id
    WHERE c.parent_collection_id IS NOT NULL
      AND a.depth < 32
),
root_node(id) AS (
    SELECT c.id
    FROM collections c
    JOIN ancestors a ON a.id = c.id
    WHERE c.parent_collection_id IS NULL
    LIMIT 1
),
tree(id, tree_path, depth) AS (
    SELECT c.id, '' AS tree_path, 0 AS depth
    FROM collections c
    JOIN root_node r ON r.id = c.id
    UNION ALL
    SELECT
        c.id,
        CASE
            WHEN t.tree_path = '' THEN printf('%012d', COALESCE(c.sort_order, 0))
            ELSE t.tree_path || '/' || printf('%012d', COALESCE(c.sort_order, 0))
        END AS tree_path,
        t.depth + 1 AS depth
    FROM collections c
    JOIN tree t ON c.parent_collection_id = t.id
    WHERE t.depth < 32
),
target(target_path) AS (
    SELECT tr.tree_path
    FROM tree tr
    WHERE tr.id = CAST(sqlc.arg('collection_id') AS INTEGER)
),
allowed_kanji(kanji_id) AS (
    SELECT CAST(sqlc.arg('kanji_id') AS INTEGER)
    UNION
    SELECT ci.entry_id
    FROM tree t
    CROSS JOIN target
    JOIN collection_items ci ON ci.collection_id = t.id
    JOIN lexicon_entries le ON le.id = ci.entry_id AND le.kind = 'kanji'
    WHERE t.tree_path <= target.target_path
)
SELECT
    v.id,
    v.is_common,
    v.frequency_sort_key,
    v.usually_kana
FROM vocab_fts
JOIN vocab v ON v.id = vocab_fts.rowid
JOIN vocab_kanji vk ON vk.vocab_id = v.id
WHERE vocab_fts MATCH CAST(sqlc.arg('fts_query') AS TEXT)
  AND vk.kanji_id = CAST(sqlc.arg('kanji_id') AS INTEGER)
  AND vk.in_primary_form = 1
  AND (
      CAST(sqlc.narg('include_usually_kana') AS INTEGER) = 1
      OR v.usually_kana = 0
  )
  AND (
      CAST(sqlc.narg('irregular_only') AS INTEGER) IS NULL
      OR CAST(sqlc.narg('irregular_only') AS INTEGER) = 0
      OR EXISTS (
          SELECT 1
          FROM vocab_kanji_readings vkr
          WHERE vkr.kanji_id = CAST(sqlc.arg('kanji_id') AS INTEGER)
            AND vkr.vocab_id = v.id
            AND vkr.in_primary_pair = 1
            AND vkr.is_irregular = 1
      )
  )
  AND (
      CAST(sqlc.narg('reading_norm') AS TEXT) IS NULL
      OR CAST(sqlc.narg('reading_norm') AS TEXT) = ''
      OR EXISTS (
          SELECT 1
          FROM vocab_kanji_readings vkr
          WHERE vkr.kanji_id = CAST(sqlc.arg('kanji_id') AS INTEGER)
            AND vkr.vocab_id = v.id
            AND vkr.in_primary_pair = 1
            AND vkr.reading_norm = CAST(sqlc.narg('reading_norm') AS TEXT)
            AND (
                CAST(sqlc.narg('okurigana') AS TEXT) IS NULL
                OR vkr.okurigana = CAST(sqlc.narg('okurigana') AS TEXT)
            )
      )
  )
  AND NOT EXISTS (
      SELECT 1
      FROM vocab_kanji vk_req
      WHERE vk_req.vocab_id = v.id
        AND vk_req.in_primary_form = 1
        AND vk_req.kanji_id NOT IN (SELECT ak.kanji_id FROM allowed_kanji ak)
  )
  AND (
      CAST(sqlc.narg('cursor_id') AS INTEGER) IS NULL
      OR v.is_common < CAST(sqlc.narg('cursor_is_common') AS INTEGER)
      OR (
          v.is_common = CAST(sqlc.narg('cursor_is_common') AS INTEGER)
          AND (
              v.frequency_sort_key > CAST(sqlc.narg('cursor_freq_key') AS INTEGER)
              OR (
                  v.frequency_sort_key = CAST(sqlc.narg('cursor_freq_key') AS INTEGER)
                  AND v.id > CAST(sqlc.narg('cursor_id') AS INTEGER)
              )
          )
      )
  )
ORDER BY v.is_common DESC, v.frequency_sort_key ASC, v.id ASC
LIMIT CAST(sqlc.arg('limit') AS INTEGER);

-- name: ListDeckKanjiVocabReadingCounts :many
WITH RECURSIVE
ancestors(id, depth) AS (
    SELECT id, 0
    FROM collections
    WHERE id = CAST(sqlc.arg('collection_id') AS INTEGER)
    UNION ALL
    SELECT c.parent_collection_id, a.depth + 1
    FROM collections c
    JOIN ancestors a ON c.id = a.id
    WHERE c.parent_collection_id IS NOT NULL
      AND a.depth < 32
),
root_node(id) AS (
    SELECT c.id
    FROM collections c
    JOIN ancestors a ON a.id = c.id
    WHERE c.parent_collection_id IS NULL
    LIMIT 1
),
tree(id, tree_path, depth) AS (
    SELECT c.id, '' AS tree_path, 0 AS depth
    FROM collections c
    JOIN root_node r ON r.id = c.id
    UNION ALL
    SELECT
        c.id,
        CASE
            WHEN t.tree_path = '' THEN printf('%012d', COALESCE(c.sort_order, 0))
            ELSE t.tree_path || '/' || printf('%012d', COALESCE(c.sort_order, 0))
        END AS tree_path,
        t.depth + 1 AS depth
    FROM collections c
    JOIN tree t ON c.parent_collection_id = t.id
    WHERE t.depth < 32
),
target(target_path) AS (
    SELECT tr.tree_path
    FROM tree tr
    WHERE tr.id = CAST(sqlc.arg('collection_id') AS INTEGER)
),
allowed_kanji(kanji_id) AS (
    SELECT CAST(sqlc.arg('kanji_id') AS INTEGER)
    UNION
    SELECT ci.entry_id
    FROM tree t
    CROSS JOIN target
    JOIN collection_items ci ON ci.collection_id = t.id
    JOIN lexicon_entries le ON le.id = ci.entry_id AND le.kind = 'kanji'
    WHERE t.tree_path <= target.target_path
)
SELECT
    vkr.reading_norm,
    vkr.okurigana,
    vkr.is_irregular,
    COUNT(DISTINCT v.id) AS vocab_count
FROM vocab_kanji vk
JOIN vocab v ON v.id = vk.vocab_id
JOIN vocab_kanji_readings vkr
  ON vkr.kanji_id = vk.kanji_id
 AND vkr.vocab_id = v.id
 AND vkr.in_primary_pair = 1
WHERE vk.kanji_id = CAST(sqlc.arg('kanji_id') AS INTEGER)
  AND vk.in_primary_form = 1
  AND (
      CAST(sqlc.narg('include_usually_kana') AS INTEGER) = 1
      OR v.usually_kana = 0
  )
  AND NOT EXISTS (
      SELECT 1
      FROM vocab_kanji vk_req
      WHERE vk_req.vocab_id = v.id
        AND vk_req.in_primary_form = 1
        AND vk_req.kanji_id NOT IN (SELECT ak.kanji_id FROM allowed_kanji ak)
  )
GROUP BY vkr.reading_norm, vkr.okurigana, vkr.is_irregular
ORDER BY vkr.is_irregular ASC, vocab_count DESC, vkr.reading_norm ASC, vkr.okurigana ASC;
