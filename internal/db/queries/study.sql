-- name: CreateStudySession :one
INSERT INTO study_sessions (
    public_id,
    user_id,
    kind,
    status,
    source_kind,
    source_collection_id,
    source_meta_json,
    config_json,
    total_cards,
    created_at,
    updated_at,
    last_activity_at,
    expires_at
)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
RETURNING
    id, public_id, user_id, kind, status, source_kind, source_collection_id,
    source_meta_json, config_json, total_cards, cleared_cards, failed_cards,
    first_try_correct_cards, total_attempts, created_at, updated_at,
    last_activity_at, completed_at, expires_at;

-- name: GetOwnStudySessionByPublicID :one
SELECT
    id, public_id, user_id, kind, status, source_kind, source_collection_id,
    source_meta_json, config_json, total_cards, cleared_cards, failed_cards,
    first_try_correct_cards, total_attempts, created_at, updated_at,
    last_activity_at, completed_at, expires_at
FROM study_sessions
WHERE user_id = ?
  AND public_id = ?;

-- name: ListOwnStudySessions :many
SELECT
    id, public_id, user_id, kind, status, source_kind, source_collection_id,
    source_meta_json, config_json, total_cards, cleared_cards, failed_cards,
    first_try_correct_cards, total_attempts, created_at, updated_at,
    last_activity_at, completed_at, expires_at
FROM study_sessions
WHERE user_id = ?
  AND expires_at > CAST(sqlc.arg('now') AS INTEGER)
  AND (CAST(sqlc.arg('status') AS TEXT) = '' OR status = CAST(sqlc.arg('status') AS TEXT))
  AND (
      CAST(sqlc.narg('source_collection_id') AS INTEGER) IS NULL
      OR source_collection_id = CAST(sqlc.narg('source_collection_id') AS INTEGER)
  )
ORDER BY last_activity_at DESC, id DESC
LIMIT CAST(sqlc.arg('limit') AS INTEGER);

-- name: CountOwnStudySessions :one
SELECT COUNT(*) AS count
FROM study_sessions
WHERE user_id = ?
  AND expires_at > CAST(sqlc.arg('now') AS INTEGER)
  AND (CAST(sqlc.arg('status') AS TEXT) = '' OR status = CAST(sqlc.arg('status') AS TEXT))
  AND (
      CAST(sqlc.narg('source_collection_id') AS INTEGER) IS NULL
      OR source_collection_id = CAST(sqlc.narg('source_collection_id') AS INTEGER)
  );

-- name: UpdateOwnStudySessionConfig :execrows
UPDATE study_sessions
SET config_json = ?,
    updated_at = ?,
    last_activity_at = ?,
    expires_at = ?
WHERE id = ?
  AND user_id = ?
  AND status = 'active'
  AND expires_at > CAST(sqlc.arg('now') AS INTEGER);

-- name: UpdateOwnStudySessionProgress :execrows
UPDATE study_sessions
SET status = ?,
    cleared_cards = ?,
    failed_cards = ?,
    first_try_correct_cards = ?,
    total_attempts = ?,
    updated_at = ?,
    last_activity_at = ?,
    completed_at = ?,
    expires_at = ?
WHERE id = ?
  AND user_id = ?
  AND status = 'active'
  AND expires_at > CAST(sqlc.arg('now') AS INTEGER);

-- name: AbandonOwnStudySession :execrows
UPDATE study_sessions
SET status = 'abandoned',
    updated_at = ?,
    last_activity_at = ?,
    completed_at = ?,
    expires_at = ?
WHERE id = ?
  AND user_id = ?
  AND status = 'active'
  AND expires_at > CAST(sqlc.arg('now') AS INTEGER);

-- name: DeleteOwnStudySessionByPublicID :execrows
DELETE FROM study_sessions
WHERE public_id = ?
  AND user_id = ?;

-- name: PruneExcessActiveStudySessionsForUser :execrows
DELETE FROM study_sessions
WHERE study_sessions.user_id = CAST(sqlc.arg('user_id') AS INTEGER)
  AND study_sessions.status = 'active'
  AND study_sessions.id != CAST(sqlc.arg('keep_id') AS INTEGER)
  AND study_sessions.id NOT IN (
      SELECT s2.id
      FROM study_sessions AS s2
      WHERE s2.user_id = CAST(sqlc.arg('user_id') AS INTEGER)
        AND s2.status = 'active'
      ORDER BY s2.last_activity_at DESC, s2.id DESC
      LIMIT CAST(sqlc.arg('keep') AS INTEGER)
  );

-- name: PruneExcessTerminalStudySessionsForUser :execrows
DELETE FROM study_sessions
WHERE study_sessions.user_id = CAST(sqlc.arg('user_id') AS INTEGER)
  AND study_sessions.status IN ('completed', 'abandoned')
  AND study_sessions.id != CAST(sqlc.arg('keep_id') AS INTEGER)
  AND study_sessions.id NOT IN (
      SELECT s2.id
      FROM study_sessions AS s2
      WHERE s2.user_id = CAST(sqlc.arg('user_id') AS INTEGER)
        AND s2.status IN ('completed', 'abandoned')
      ORDER BY s2.last_activity_at DESC, s2.id DESC
      LIMIT CAST(sqlc.arg('keep') AS INTEGER)
  );

-- name: DeleteExpiredStudySessions :execrows
DELETE FROM study_sessions
WHERE expires_at <= ?;

-- name: CreateStudySessionCard :exec
INSERT INTO study_session_cards (
    public_id,
    session_id,
    user_id,
    queue_position,
    card_type,
    facet_key,
    entry_id,
    entry_public_id,
    entry_kind,
    source_collection_id,
    source_collection_public_id,
    payload_version,
    payload_json
)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: GetOwnStudySessionCardByPublicID :one
SELECT
    id, public_id, session_id, user_id, queue_position, card_type, facet_key,
    entry_id, entry_public_id, entry_kind, source_collection_id,
    source_collection_public_id, payload_version, payload_json, status,
    attempt_count, wrong_count, last_outcome, last_overridden,
    last_attempt_key, last_answered_at, cleared_at
FROM study_session_cards
WHERE session_id = ?
  AND user_id = ?
  AND public_id = ?;

-- name: ListOwnPendingStudySessionCardsWindow :many
SELECT
    id, public_id, session_id, user_id, queue_position, card_type, facet_key,
    entry_id, entry_public_id, entry_kind, source_collection_id,
    source_collection_public_id, payload_version, payload_json, status,
    attempt_count, wrong_count, last_outcome, last_overridden,
    last_attempt_key, last_answered_at, cleared_at
FROM study_session_cards
WHERE session_id = ?
  AND user_id = ?
  AND status = 'pending'
ORDER BY queue_position ASC, id ASC
LIMIT CAST(sqlc.arg('limit') AS INTEGER);

-- name: ListOwnPendingStudySessionCardPositions :many
SELECT id, queue_position
FROM study_session_cards
WHERE session_id = ?
  AND user_id = ?
  AND status = 'pending'
ORDER BY queue_position ASC, id ASC;

-- name: UpdateOwnStudySessionCardResult :execrows
UPDATE study_session_cards
SET status = ?,
    attempt_count = ?,
    wrong_count = ?,
    last_outcome = ?,
    last_overridden = ?,
    last_attempt_key = ?,
    last_answered_at = ?,
    cleared_at = ?
WHERE id = ?
  AND session_id = ?
  AND user_id = ?;

-- name: UpdateOwnStudySessionCardQueuePosition :execrows
UPDATE study_session_cards
SET queue_position = ?
WHERE id = ?
  AND session_id = ?
  AND user_id = ?;

-- name: ListCollectionItemsByCollectionIDs :many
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
    ci.reading_selection_mode
FROM collection_items ci
JOIN lexicon_entries le ON le.id = ci.entry_id
LEFT JOIN lexicon_entries ple ON ple.id = ci.parent_entry_id
WHERE ci.collection_id IN (sqlc.slice('collection_ids'))
ORDER BY ci.collection_id ASC, ci.sort_order ASC, le.public_id ASC;

-- name: ListCollectionItemOverlayTranslationsByCollectionIDs :many
SELECT
    collection_id,
    entry_id,
    locale,
    meaning_selection_mode,
    meaning_mnemonic,
    reading_mnemonic
FROM collection_item_overlay_translations
WHERE collection_id IN (sqlc.slice('collection_ids'))
  AND entry_id IN (sqlc.slice('entry_ids'))
ORDER BY collection_id ASC, entry_id ASC, locale ASC;

-- name: ListCollectionItemOverlaySynonymsByCollectionIDs :many
SELECT
    collection_id,
    entry_id,
    locale,
    synonym_norm,
    synonym,
    sort_order
FROM collection_item_overlay_synonyms
WHERE collection_id IN (sqlc.slice('collection_ids'))
  AND entry_id IN (sqlc.slice('entry_ids'))
ORDER BY collection_id ASC, entry_id ASC, locale ASC, sort_order ASC, synonym_norm ASC;

-- name: ListCollectionItemOverlayReadingRulesByCollectionIDs :many
SELECT
    collection_id,
    entry_id,
    reading_type,
    reading,
    okurigana
FROM collection_item_overlay_reading_rules
WHERE collection_id IN (sqlc.slice('collection_ids'))
  AND entry_id IN (sqlc.slice('entry_ids'))
ORDER BY collection_id ASC, entry_id ASC, reading_type ASC, reading ASC, okurigana ASC;

-- name: ListCollectionItemOverlayCustomReadingsByCollectionIDs :many
SELECT
    collection_id,
    entry_id,
    reading_type,
    reading,
    okurigana,
    is_primary,
    sort_order
FROM collection_item_overlay_custom_readings
WHERE collection_id IN (sqlc.slice('collection_ids'))
  AND entry_id IN (sqlc.slice('entry_ids'))
ORDER BY collection_id ASC, entry_id ASC, sort_order ASC, reading_type ASC, reading ASC, okurigana ASC;

-- name: ListCollectionItemOverlayMeaningRulesByCollectionIDs :many
SELECT
    collection_id,
    entry_id,
    locale,
    meaning_norm
FROM collection_item_overlay_meaning_rules
WHERE collection_id IN (sqlc.slice('collection_ids'))
  AND entry_id IN (sqlc.slice('entry_ids'))
ORDER BY collection_id ASC, entry_id ASC, locale ASC, meaning_norm ASC;
