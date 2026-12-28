-- =============================================================================
-- SRS Settings
-- =============================================================================

-- name: GetOwnSRSSettings :one
SELECT
    user_id,
    fsrs_version,
    fsrs_weights_json,
    weights_optimized_at,
    desired_retention,
    max_interval_days,
    enable_fuzz,
    learning_step_minutes,
    default_lesson_facet_budget,
    prereq_threshold_days,
    bury_siblings,
    show_grade_tuning,
    flip_four_buttons,
    rollover_hour,
    timezone,
    created_at,
    updated_at
FROM srs_user_settings
WHERE user_id = sqlc.arg('user_id');

-- name: UpsertOwnSRSSettings :one
INSERT INTO srs_user_settings (
    user_id,
    fsrs_version,
    fsrs_weights_json,
    weights_optimized_at,
    desired_retention,
    max_interval_days,
    enable_fuzz,
    learning_step_minutes,
    default_lesson_facet_budget,
    prereq_threshold_days,
    bury_siblings,
    show_grade_tuning,
    flip_four_buttons,
    rollover_hour,
    timezone,
    created_at,
    updated_at
)
VALUES (
    sqlc.arg('user_id'),
    sqlc.arg('fsrs_version'),
    sqlc.arg('fsrs_weights_json'),
    sqlc.narg('weights_optimized_at'),
    sqlc.arg('desired_retention'),
    sqlc.arg('max_interval_days'),
    sqlc.arg('enable_fuzz'),
    sqlc.arg('learning_step_minutes'),
    sqlc.arg('default_lesson_facet_budget'),
    sqlc.arg('prereq_threshold_days'),
    sqlc.arg('bury_siblings'),
    sqlc.arg('show_grade_tuning'),
    sqlc.arg('flip_four_buttons'),
    sqlc.arg('rollover_hour'),
    sqlc.arg('timezone'),
    sqlc.arg('created_at'),
    sqlc.arg('updated_at')
)
ON CONFLICT (user_id) DO UPDATE SET
    fsrs_version = excluded.fsrs_version,
    fsrs_weights_json = excluded.fsrs_weights_json,
    weights_optimized_at = excluded.weights_optimized_at,
    desired_retention = excluded.desired_retention,
    max_interval_days = excluded.max_interval_days,
    enable_fuzz = excluded.enable_fuzz,
    learning_step_minutes = excluded.learning_step_minutes,
    default_lesson_facet_budget = excluded.default_lesson_facet_budget,
    prereq_threshold_days = excluded.prereq_threshold_days,
    bury_siblings = excluded.bury_siblings,
    show_grade_tuning = excluded.show_grade_tuning,
    flip_four_buttons = excluded.flip_four_buttons,
    rollover_hour = excluded.rollover_hour,
    timezone = excluded.timezone,
    updated_at = excluded.updated_at
RETURNING
    user_id,
    fsrs_version,
    fsrs_weights_json,
    weights_optimized_at,
    desired_retention,
    max_interval_days,
    enable_fuzz,
    learning_step_minutes,
    default_lesson_facet_budget,
    prereq_threshold_days,
    bury_siblings,
    show_grade_tuning,
    flip_four_buttons,
    rollover_hour,
    timezone,
    created_at,
    updated_at;

-- name: ListOwnSRSUserCardTypes :many
SELECT card_type
FROM srs_user_card_types
WHERE user_id = sqlc.arg('user_id')
ORDER BY card_type ASC;

-- name: DeleteOwnSRSUserCardTypes :execrows
DELETE FROM srs_user_card_types
WHERE user_id = sqlc.arg('user_id');

-- name: InsertOwnSRSUserCardType :exec
INSERT INTO srs_user_card_types (user_id, card_type)
VALUES (sqlc.arg('user_id'), sqlc.arg('card_type'));

-- =============================================================================
-- SRS Deck Enrollments
-- =============================================================================

-- name: ListOwnSRSEnrollments :many
SELECT
    e.user_id,
    e.root_collection_id,
    c.public_id AS root_collection_public_id,
    c.title AS root_collection_title,
    c.primary_locale AS root_collection_primary_locale,
    c.visibility AS root_collection_visibility,
    c.owner_user_id,
    c.parent_collection_id,
    CAST(COALESCE(cm.role, '') AS TEXT) AS member_role,
    e.status,
    e.priority,
    e.override_card_types,
    e.daily_new_facets_limit,
    e.locale_override,
    e.created_at,
    e.updated_at
FROM srs_deck_enrollments e
JOIN collections c ON c.id = e.root_collection_id
LEFT JOIN collection_members cm ON cm.collection_id = c.id AND cm.user_id = e.user_id
WHERE e.user_id = sqlc.arg('user_id')
ORDER BY e.priority ASC, e.created_at ASC, e.root_collection_id ASC;

-- name: GetOwnSRSEnrollment :one
SELECT
    e.user_id,
    e.root_collection_id,
    c.public_id AS root_collection_public_id,
    c.title AS root_collection_title,
    c.primary_locale AS root_collection_primary_locale,
    c.visibility AS root_collection_visibility,
    c.owner_user_id,
    c.parent_collection_id,
    CAST(COALESCE(cm.role, '') AS TEXT) AS member_role,
    e.status,
    e.priority,
    e.override_card_types,
    e.daily_new_facets_limit,
    e.locale_override,
    e.created_at,
    e.updated_at
FROM srs_deck_enrollments e
JOIN collections c ON c.id = e.root_collection_id
LEFT JOIN collection_members cm ON cm.collection_id = c.id AND cm.user_id = e.user_id
WHERE e.user_id = sqlc.arg('user_id')
  AND e.root_collection_id = sqlc.arg('root_collection_id');

-- name: UpsertOwnSRSEnrollment :one
INSERT INTO srs_deck_enrollments (
    user_id,
    root_collection_id,
    status,
    priority,
    override_card_types,
    daily_new_facets_limit,
    locale_override,
    created_at,
    updated_at
)
VALUES (
    sqlc.arg('user_id'),
    sqlc.arg('root_collection_id'),
    sqlc.arg('status'),
    sqlc.arg('priority'),
    sqlc.arg('override_card_types'),
    sqlc.narg('daily_new_facets_limit'),
    sqlc.narg('locale_override'),
    sqlc.arg('created_at'),
    sqlc.arg('updated_at')
)
ON CONFLICT (user_id, root_collection_id) DO UPDATE SET
    status = excluded.status,
    priority = excluded.priority,
    override_card_types = excluded.override_card_types,
    daily_new_facets_limit = excluded.daily_new_facets_limit,
    locale_override = excluded.locale_override,
    updated_at = excluded.updated_at
RETURNING
    user_id,
    root_collection_id,
    status,
    priority,
    override_card_types,
    daily_new_facets_limit,
    locale_override,
    created_at,
    updated_at;

-- name: UpdateOwnSRSEnrollment :execrows
UPDATE srs_deck_enrollments
SET status = sqlc.arg('status'),
    priority = sqlc.arg('priority'),
    override_card_types = sqlc.arg('override_card_types'),
    daily_new_facets_limit = sqlc.narg('daily_new_facets_limit'),
    locale_override = sqlc.narg('locale_override'),
    updated_at = sqlc.arg('updated_at')
WHERE user_id = sqlc.arg('user_id')
  AND root_collection_id = sqlc.arg('root_collection_id');

-- name: DeleteOwnSRSEnrollment :execrows
DELETE FROM srs_deck_enrollments
WHERE user_id = sqlc.arg('user_id')
  AND root_collection_id = sqlc.arg('root_collection_id');

-- name: ListOwnSRSEnrollmentCardTypes :many
SELECT card_type
FROM srs_deck_enrollment_card_types
WHERE user_id = sqlc.arg('user_id')
  AND root_collection_id = sqlc.arg('root_collection_id')
ORDER BY card_type ASC;

-- name: ListOwnSRSEnrollmentCardTypesByRootIDs :many
SELECT root_collection_id, card_type
FROM srs_deck_enrollment_card_types
WHERE user_id = sqlc.arg('user_id')
  AND root_collection_id IN (sqlc.slice('root_collection_ids'))
ORDER BY root_collection_id ASC, card_type ASC;

-- name: DeleteOwnSRSEnrollmentCardTypes :execrows
DELETE FROM srs_deck_enrollment_card_types
WHERE user_id = sqlc.arg('user_id')
  AND root_collection_id = sqlc.arg('root_collection_id');

-- name: InsertOwnSRSEnrollmentCardType :exec
INSERT INTO srs_deck_enrollment_card_types (
    user_id,
    root_collection_id,
    override_card_types,
    card_type
)
VALUES (
    sqlc.arg('user_id'),
    sqlc.arg('root_collection_id'),
    1,
    sqlc.arg('card_type')
);

-- name: GetMaxOwnSRSEnrollmentPriority :one
SELECT CAST(COALESCE(MAX(priority), -1) AS INTEGER) AS max_priority
FROM srs_deck_enrollments
WHERE user_id = sqlc.arg('user_id');

-- =============================================================================
-- SRS Cards
-- =============================================================================

-- name: GetOwnSRSCardByPublicID :one
SELECT
    sc.id,
    sc.public_id,
    sc.user_id,
    sc.entry_id,
    le.public_id AS entry_public_id,
    le.kind AS entry_kind,
    sc.card_type,
    sc.facet_key,
    sc.status,
    sc.fsrs_state,
    sc.stability,
    sc.difficulty,
    sc.elapsed_days,
    sc.scheduled_days,
    sc.reps,
    sc.lapses,
    sc.step,
    sc.due_at,
    sc.last_review_at,
    sc.buried_until,
    sc.graduated_at,
    sc.card_generation,
    sc.version,
    sc.origin_collection_id,
    col.public_id AS origin_collection_public_id,
    sc.origin_locale,
    sc.learned_targets_json,
    sc.created_at,
    sc.updated_at
FROM srs_cards sc
JOIN lexicon_entries le ON le.id = sc.entry_id
LEFT JOIN collections col ON col.id = sc.origin_collection_id
WHERE sc.user_id = sqlc.arg('user_id')
  AND sc.public_id = sqlc.arg('public_id');

-- name: GetOwnSRSCardByEntryFacet :one
SELECT
    sc.id,
    sc.public_id,
    sc.user_id,
    sc.entry_id,
    le.public_id AS entry_public_id,
    le.kind AS entry_kind,
    sc.card_type,
    sc.facet_key,
    sc.status,
    sc.fsrs_state,
    sc.stability,
    sc.difficulty,
    sc.elapsed_days,
    sc.scheduled_days,
    sc.reps,
    sc.lapses,
    sc.step,
    sc.due_at,
    sc.last_review_at,
    sc.buried_until,
    sc.graduated_at,
    sc.card_generation,
    sc.version,
    sc.origin_collection_id,
    sc.origin_locale,
    sc.learned_targets_json,
    sc.created_at,
    sc.updated_at
FROM srs_cards sc
JOIN lexicon_entries le ON le.id = sc.entry_id
WHERE sc.user_id = sqlc.arg('user_id')
  AND sc.entry_id = sqlc.arg('entry_id')
  AND sc.facet_key = sqlc.arg('facet_key');

-- name: ListOwnSRSCardsByEntryIDs :many
SELECT
    sc.id,
    sc.public_id,
    sc.user_id,
    sc.entry_id,
    le.public_id AS entry_public_id,
    le.kind AS entry_kind,
    sc.card_type,
    sc.facet_key,
    sc.status,
    sc.fsrs_state,
    sc.stability,
    sc.difficulty,
    sc.elapsed_days,
    sc.scheduled_days,
    sc.reps,
    sc.lapses,
    sc.step,
    sc.due_at,
    sc.last_review_at,
    sc.buried_until,
    sc.graduated_at,
    sc.card_generation,
    sc.version,
    sc.origin_collection_id,
    sc.origin_locale,
    sc.learned_targets_json,
    sc.created_at,
    sc.updated_at
FROM srs_cards sc
JOIN lexicon_entries le ON le.id = sc.entry_id
WHERE sc.user_id = sqlc.arg('user_id')
  AND sc.entry_id IN (sqlc.slice('entry_ids'))
ORDER BY sc.entry_id ASC, sc.facet_key ASC;

-- name: ListOwnDueSRSCards :many
SELECT
    sc.id,
    sc.public_id,
    sc.user_id,
    sc.entry_id,
    le.public_id AS entry_public_id,
    le.kind AS entry_kind,
    sc.card_type,
    sc.facet_key,
    sc.status,
    sc.fsrs_state,
    sc.stability,
    sc.difficulty,
    sc.elapsed_days,
    sc.scheduled_days,
    sc.reps,
    sc.lapses,
    sc.step,
    sc.due_at,
    sc.last_review_at,
    sc.buried_until,
    sc.graduated_at,
    sc.card_generation,
    sc.version,
    sc.origin_collection_id,
    col.public_id AS origin_collection_public_id,
    sc.origin_locale,
    sc.learned_targets_json,
    sc.created_at,
    sc.updated_at
FROM srs_cards sc
JOIN lexicon_entries le ON le.id = sc.entry_id
LEFT JOIN collections col ON col.id = sc.origin_collection_id
WHERE sc.user_id = sqlc.arg('user_id')
  AND sc.status = 'active'
  AND sc.graduated_at IS NOT NULL
  AND sc.due_at <= CAST(sqlc.arg('now') AS INTEGER)
  AND (sc.buried_until IS NULL OR sc.buried_until <= CAST(sqlc.arg('now') AS INTEGER))
ORDER BY
    CASE WHEN sc.fsrs_state IN ('learning', 'relearning') THEN 0 ELSE 1 END ASC,
    sc.due_at ASC,
    sc.id ASC
LIMIT CAST(sqlc.arg('limit') AS INTEGER);

-- name: ListOwnDueSRSCardsByEntryIDs :many
SELECT
    sc.id,
    sc.public_id,
    sc.user_id,
    sc.entry_id,
    le.public_id AS entry_public_id,
    le.kind AS entry_kind,
    sc.card_type,
    sc.facet_key,
    sc.status,
    sc.fsrs_state,
    sc.stability,
    sc.difficulty,
    sc.elapsed_days,
    sc.scheduled_days,
    sc.reps,
    sc.lapses,
    sc.step,
    sc.due_at,
    sc.last_review_at,
    sc.buried_until,
    sc.graduated_at,
    sc.card_generation,
    sc.version,
    sc.origin_collection_id,
    col.public_id AS origin_collection_public_id,
    sc.origin_locale,
    sc.learned_targets_json,
    sc.created_at,
    sc.updated_at
FROM srs_cards sc
JOIN lexicon_entries le ON le.id = sc.entry_id
LEFT JOIN collections col ON col.id = sc.origin_collection_id
WHERE sc.user_id = sqlc.arg('user_id')
  AND sc.status = 'active'
  AND sc.graduated_at IS NOT NULL
  AND sc.due_at <= CAST(sqlc.arg('now') AS INTEGER)
  AND (sc.buried_until IS NULL OR sc.buried_until <= CAST(sqlc.arg('now') AS INTEGER))
  AND sc.entry_id IN (sqlc.slice('entry_ids'))
ORDER BY
    CASE WHEN sc.fsrs_state IN ('learning', 'relearning') THEN 0 ELSE 1 END ASC,
    sc.due_at ASC,
    sc.id ASC;

-- name: CountOwnDueSRSCards :one
SELECT CAST(COUNT(*) AS INTEGER) AS count
FROM srs_cards
WHERE user_id = sqlc.arg('user_id')
  AND status = 'active'
  AND graduated_at IS NOT NULL
  AND due_at <= CAST(sqlc.arg('now') AS INTEGER)
  AND (buried_until IS NULL OR buried_until <= CAST(sqlc.arg('now') AS INTEGER));

-- name: CountOwnDueSRSCardsByState :one
SELECT
    CAST(COALESCE(SUM(CASE WHEN fsrs_state = 'learning' THEN 1 ELSE 0 END), 0) AS INTEGER) AS learning_count,
    CAST(COALESCE(SUM(CASE WHEN fsrs_state = 'relearning' THEN 1 ELSE 0 END), 0) AS INTEGER) AS relearning_count,
    CAST(COALESCE(SUM(CASE WHEN fsrs_state = 'review' THEN 1 ELSE 0 END), 0) AS INTEGER) AS review_count
FROM srs_cards
WHERE user_id = sqlc.arg('user_id')
  AND status = 'active'
  AND graduated_at IS NOT NULL
  AND due_at <= CAST(sqlc.arg('now') AS INTEGER)
  AND (buried_until IS NULL OR buried_until <= CAST(sqlc.arg('now') AS INTEGER));

-- name: CountOwnDueSRSCardsByEntryIDs :one
SELECT CAST(COUNT(*) AS INTEGER) AS count
FROM srs_cards
WHERE user_id = sqlc.arg('user_id')
  AND status = 'active'
  AND graduated_at IS NOT NULL
  AND due_at <= CAST(sqlc.arg('now') AS INTEGER)
  AND (buried_until IS NULL OR buried_until <= CAST(sqlc.arg('now') AS INTEGER))
  AND entry_id IN (sqlc.slice('entry_ids'));

-- name: CountOwnBuriedDueSRSCards :one
SELECT CAST(COUNT(*) AS INTEGER) AS count
FROM srs_cards
WHERE user_id = sqlc.arg('user_id')
  AND status = 'active'
  AND graduated_at IS NOT NULL
  AND due_at <= CAST(sqlc.arg('now') AS INTEGER)
  AND buried_until IS NOT NULL
  AND buried_until > CAST(sqlc.arg('now') AS INTEGER);

-- name: CountOwnBuriedDueSRSCardsByEntryIDs :one
SELECT CAST(COUNT(*) AS INTEGER) AS count
FROM srs_cards
WHERE user_id = sqlc.arg('user_id')
  AND status = 'active'
  AND graduated_at IS NOT NULL
  AND due_at <= CAST(sqlc.arg('now') AS INTEGER)
  AND buried_until IS NOT NULL
  AND buried_until > CAST(sqlc.arg('now') AS INTEGER)
  AND entry_id IN (sqlc.slice('entry_ids'));

-- name: GetOwnNextDueSRSCardAt :one
SELECT due_at
FROM srs_cards
WHERE user_id = sqlc.arg('user_id')
  AND status = 'active'
  AND graduated_at IS NOT NULL
  AND due_at > CAST(sqlc.arg('now') AS INTEGER)
  AND (buried_until IS NULL OR buried_until <= CAST(sqlc.arg('now') AS INTEGER))
ORDER BY due_at ASC, id ASC
LIMIT 1;

-- name: GetOwnNextDueSRSCardAtByEntryIDs :one
SELECT due_at
FROM srs_cards
WHERE user_id = sqlc.arg('user_id')
  AND status = 'active'
  AND graduated_at IS NOT NULL
  AND due_at > CAST(sqlc.arg('now') AS INTEGER)
  AND (buried_until IS NULL OR buried_until <= CAST(sqlc.arg('now') AS INTEGER))
  AND entry_id IN (sqlc.slice('entry_ids'))
ORDER BY due_at ASC, id ASC
LIMIT 1;

-- name: ListOwnSRSCardsPage :many
SELECT
    sc.id,
    sc.public_id,
    sc.user_id,
    sc.entry_id,
    le.public_id AS entry_public_id,
    le.kind AS entry_kind,
    CAST(COALESCE(r.character, k.character, v.display_form, r.slug, '') AS TEXT) AS display_glyph,
    CAST(COALESCE(r.slug, '') AS TEXT) AS radical_slug,
    CAST(COALESCE(v.primary_reading, '') AS TEXT) AS vocab_primary_reading,
    sc.card_type,
    sc.facet_key,
    sc.status,
    sc.fsrs_state,
    sc.stability,
    sc.difficulty,
    sc.elapsed_days,
    sc.scheduled_days,
    sc.reps,
    sc.lapses,
    sc.step,
    sc.due_at,
    sc.last_review_at,
    sc.buried_until,
    sc.graduated_at,
    sc.card_generation,
    sc.version,
    sc.origin_collection_id,
    col.public_id AS origin_collection_public_id,
    col.title AS origin_collection_title,
    sc.origin_locale,
    sc.learned_targets_json,
    sc.created_at,
    sc.updated_at
FROM srs_cards sc
JOIN lexicon_entries le ON le.id = sc.entry_id
LEFT JOIN collections col ON col.id = sc.origin_collection_id
LEFT JOIN radicals r ON r.id = le.id AND le.kind = 'radical'
LEFT JOIN kanji k ON k.id = le.id AND le.kind = 'kanji'
LEFT JOIN vocab v ON v.id = le.id AND le.kind = 'vocab'
WHERE sc.user_id = sqlc.arg('user_id')
  AND (CAST(sqlc.arg('status') AS TEXT) = '' OR sc.status = CAST(sqlc.arg('status') AS TEXT))
  AND (
      CAST(sqlc.narg('entry_id') AS INTEGER) IS NULL
      OR sc.entry_id = CAST(sqlc.narg('entry_id') AS INTEGER)
  )
  AND (CAST(sqlc.arg('card_type') AS TEXT) = '' OR sc.card_type = CAST(sqlc.arg('card_type') AS TEXT))
  AND (
      CAST(sqlc.narg('origin_collection_id') AS INTEGER) IS NULL
      OR sc.origin_collection_id = CAST(sqlc.narg('origin_collection_id') AS INTEGER)
  )
  AND (
      CAST(sqlc.narg('cursor_updated_at') AS INTEGER) IS NULL
      OR sc.updated_at < CAST(sqlc.narg('cursor_updated_at') AS INTEGER)
      OR (
          sc.updated_at = CAST(sqlc.narg('cursor_updated_at') AS INTEGER)
          AND sc.public_id > CAST(sqlc.arg('cursor_public_id') AS TEXT)
      )
  )
ORDER BY sc.updated_at DESC, sc.public_id ASC
LIMIT CAST(sqlc.arg('limit') AS INTEGER);

-- name: CountOwnSRSCards :one
SELECT CAST(COUNT(*) AS INTEGER) AS count
FROM srs_cards sc
WHERE sc.user_id = sqlc.arg('user_id')
  AND (CAST(sqlc.arg('status') AS TEXT) = '' OR sc.status = CAST(sqlc.arg('status') AS TEXT))
  AND (
      CAST(sqlc.narg('entry_id') AS INTEGER) IS NULL
      OR sc.entry_id = CAST(sqlc.narg('entry_id') AS INTEGER)
  )
  AND (CAST(sqlc.arg('card_type') AS TEXT) = '' OR sc.card_type = CAST(sqlc.arg('card_type') AS TEXT))
  AND (
      CAST(sqlc.narg('origin_collection_id') AS INTEGER) IS NULL
      OR sc.origin_collection_id = CAST(sqlc.narg('origin_collection_id') AS INTEGER)
  );

-- name: CountOwnSRSCardStatusTotals :one
SELECT
    CAST(COALESCE(SUM(CASE WHEN status = 'active' AND fsrs_state = 'learning' THEN 1 ELSE 0 END), 0) AS INTEGER) AS learning_count,
    CAST(COALESCE(SUM(CASE WHEN status = 'active' AND fsrs_state = 'review' THEN 1 ELSE 0 END), 0) AS INTEGER) AS review_count,
    CAST(COALESCE(SUM(CASE WHEN status = 'active' AND fsrs_state = 'relearning' THEN 1 ELSE 0 END), 0) AS INTEGER) AS relearning_count,
    CAST(COALESCE(SUM(CASE WHEN status = 'known' THEN 1 ELSE 0 END), 0) AS INTEGER) AS known_count,
    CAST(COALESCE(SUM(CASE WHEN status = 'suspended' THEN 1 ELSE 0 END), 0) AS INTEGER) AS suspended_count,
    CAST(COALESCE(SUM(CASE WHEN status = 'active' AND fsrs_state = 'new' THEN 1 ELSE 0 END), 0) AS INTEGER) AS unlearned_count
FROM srs_cards
WHERE user_id = sqlc.arg('user_id');

-- name: CountOwnGraduatedFacetsSinceByOrigin :many
SELECT
    origin_collection_id,
    CAST(COUNT(*) AS INTEGER) AS count
FROM srs_cards
WHERE user_id = sqlc.arg('user_id')
  AND graduated_at IS NOT NULL
  AND graduated_at >= CAST(sqlc.arg('since') AS INTEGER)
GROUP BY origin_collection_id;

-- name: CountOwnGraduatedFacetsSince :one
SELECT CAST(COUNT(*) AS INTEGER) AS count
FROM srs_cards
WHERE user_id = sqlc.arg('user_id')
  AND graduated_at IS NOT NULL
  AND graduated_at >= CAST(sqlc.arg('since') AS INTEGER);

-- name: UpsertOwnSRSCardOnGraduation :execrows
INSERT INTO srs_cards (
    public_id,
    user_id,
    entry_id,
    card_type,
    facet_key,
    status,
    fsrs_state,
    stability,
    difficulty,
    elapsed_days,
    scheduled_days,
    reps,
    lapses,
    step,
    due_at,
    last_review_at,
    buried_until,
    graduated_at,
    card_generation,
    version,
    origin_collection_id,
    origin_locale,
    learned_targets_json,
    created_at,
    updated_at
)
VALUES (
    sqlc.arg('public_id'),
    sqlc.arg('user_id'),
    sqlc.arg('entry_id'),
    sqlc.arg('card_type'),
    sqlc.arg('facet_key'),
    'active',
    sqlc.arg('fsrs_state'),
    sqlc.arg('stability'),
    sqlc.arg('difficulty'),
    sqlc.arg('elapsed_days'),
    sqlc.arg('scheduled_days'),
    sqlc.arg('reps'),
    sqlc.arg('lapses'),
    sqlc.arg('step'),
    sqlc.arg('due_at'),
    sqlc.narg('last_review_at'),
    NULL,
    sqlc.arg('graduated_at'),
    1,
    1,
    sqlc.narg('origin_collection_id'),
    sqlc.arg('origin_locale'),
    sqlc.arg('learned_targets_json'),
    sqlc.arg('now'),
    sqlc.arg('now')
)
ON CONFLICT (user_id, entry_id, facet_key) DO UPDATE SET
    fsrs_state = excluded.fsrs_state,
    stability = excluded.stability,
    difficulty = excluded.difficulty,
    elapsed_days = excluded.elapsed_days,
    scheduled_days = excluded.scheduled_days,
    reps = excluded.reps,
    lapses = excluded.lapses,
    step = excluded.step,
    due_at = excluded.due_at,
    last_review_at = excluded.last_review_at,
    buried_until = NULL,
    graduated_at = excluded.graduated_at,
    version = srs_cards.version + 1,
    origin_collection_id = excluded.origin_collection_id,
    origin_locale = excluded.origin_locale,
    learned_targets_json = excluded.learned_targets_json,
    updated_at = excluded.updated_at
WHERE srs_cards.status = 'active'
  AND srs_cards.graduated_at IS NULL;

-- name: UpsertOwnSRSCardOnTriage :execrows
INSERT INTO srs_cards (
    public_id,
    user_id,
    entry_id,
    card_type,
    facet_key,
    status,
    fsrs_state,
    stability,
    difficulty,
    elapsed_days,
    scheduled_days,
    reps,
    lapses,
    step,
    due_at,
    last_review_at,
    buried_until,
    graduated_at,
    card_generation,
    version,
    origin_collection_id,
    origin_locale,
    learned_targets_json,
    created_at,
    updated_at
)
VALUES (
    sqlc.arg('public_id'),
    sqlc.arg('user_id'),
    sqlc.arg('entry_id'),
    sqlc.arg('card_type'),
    sqlc.arg('facet_key'),
    sqlc.arg('status'),
    'new',
    0.0,
    0.0,
    0.0,
    0.0,
    0,
    0,
    0,
    NULL,
    NULL,
    NULL,
    NULL,
    1,
    1,
    sqlc.narg('origin_collection_id'),
    sqlc.arg('origin_locale'),
    '{}',
    sqlc.arg('now'),
    sqlc.arg('now')
)
ON CONFLICT (user_id, entry_id, facet_key) DO UPDATE SET
    status = excluded.status,
    buried_until = NULL,
    version = srs_cards.version + 1,
    origin_collection_id = excluded.origin_collection_id,
    origin_locale = excluded.origin_locale,
    updated_at = excluded.updated_at
WHERE srs_cards.graduated_at IS NULL;

-- name: UpsertOwnSRSCardOnTriageIncludingGraduated :execrows
INSERT INTO srs_cards (
    public_id,
    user_id,
    entry_id,
    card_type,
    facet_key,
    status,
    fsrs_state,
    stability,
    difficulty,
    elapsed_days,
    scheduled_days,
    reps,
    lapses,
    step,
    due_at,
    last_review_at,
    buried_until,
    graduated_at,
    card_generation,
    version,
    origin_collection_id,
    origin_locale,
    learned_targets_json,
    created_at,
    updated_at
)
VALUES (
    sqlc.arg('public_id'),
    sqlc.arg('user_id'),
    sqlc.arg('entry_id'),
    sqlc.arg('card_type'),
    sqlc.arg('facet_key'),
    sqlc.arg('status'),
    'new',
    0.0,
    0.0,
    0.0,
    0.0,
    0,
    0,
    0,
    NULL,
    NULL,
    NULL,
    NULL,
    1,
    1,
    sqlc.narg('origin_collection_id'),
    sqlc.arg('origin_locale'),
    '{}',
    sqlc.arg('now'),
    sqlc.arg('now')
)
ON CONFLICT (user_id, entry_id, facet_key) DO UPDATE SET
    status = excluded.status,
    buried_until = NULL,
    version = srs_cards.version + 1,
    origin_collection_id = CASE
        WHEN srs_cards.graduated_at IS NULL THEN excluded.origin_collection_id
        ELSE srs_cards.origin_collection_id
    END,
    origin_locale = CASE
        WHEN srs_cards.graduated_at IS NULL THEN excluded.origin_locale
        ELSE srs_cards.origin_locale
    END,
    updated_at = excluded.updated_at;

-- name: UpdateOwnSRSCardAfterGrade :execrows
UPDATE srs_cards
SET fsrs_state = sqlc.arg('fsrs_state'),
    stability = sqlc.arg('stability'),
    difficulty = sqlc.arg('difficulty'),
    elapsed_days = sqlc.arg('elapsed_days'),
    scheduled_days = sqlc.arg('scheduled_days'),
    reps = sqlc.arg('reps'),
    lapses = sqlc.arg('lapses'),
    step = sqlc.arg('step'),
    due_at = sqlc.arg('due_at'),
    last_review_at = sqlc.arg('last_review_at'),
    buried_until = sqlc.narg('buried_until'),
    version = version + 1,
    updated_at = sqlc.arg('updated_at')
WHERE id = sqlc.arg('id')
  AND user_id = sqlc.arg('user_id')
  AND status = 'active'
  AND graduated_at IS NOT NULL
  AND version = sqlc.arg('expected_version');

-- name: UpdateOwnSRSCardStatus :execrows
UPDATE srs_cards
SET status = sqlc.arg('status'),
    buried_until = sqlc.narg('buried_until'),
    version = version + 1,
    updated_at = sqlc.arg('updated_at')
WHERE id = sqlc.arg('id')
  AND user_id = sqlc.arg('user_id');

-- name: ResetOwnSRSCard :execrows
UPDATE srs_cards
SET status = 'active',
    fsrs_state = 'new',
    stability = 0.0,
    difficulty = 0.0,
    elapsed_days = 0.0,
    scheduled_days = 0.0,
    reps = 0,
    lapses = 0,
    step = 0,
    due_at = NULL,
    last_review_at = NULL,
    buried_until = NULL,
    graduated_at = NULL,
    card_generation = card_generation + 1,
    version = version + 1,
    updated_at = sqlc.arg('updated_at')
WHERE id = sqlc.arg('id')
  AND user_id = sqlc.arg('user_id');

-- name: BuryOwnSiblingSRSCards :execrows
UPDATE srs_cards
SET buried_until = sqlc.arg('buried_until'),
    updated_at = sqlc.arg('updated_at')
WHERE user_id = sqlc.arg('user_id')
  AND status = 'active'
  AND graduated_at IS NOT NULL
  AND fsrs_state = 'review'
  AND entry_id = sqlc.arg('entry_id')
  AND id != sqlc.arg('exclude_card_id')
  AND due_at <= CAST(sqlc.arg('due_before') AS INTEGER)
  AND (buried_until IS NULL OR buried_until < CAST(sqlc.arg('buried_until') AS INTEGER));

-- name: SuspendOwnUniqueSRSCardsByEntryIDs :execrows
UPDATE srs_cards
SET status = 'suspended',
    buried_until = NULL,
    version = version + 1,
    updated_at = sqlc.arg('updated_at')
WHERE user_id = sqlc.arg('user_id')
  AND status = 'active'
  AND graduated_at IS NOT NULL
  AND entry_id IN (sqlc.slice('entry_ids'));

-- name: ListOwnActiveCardEntryIDsByOrigin :many
SELECT DISTINCT entry_id
FROM srs_cards
WHERE user_id = sqlc.arg('user_id')
  AND origin_collection_id = sqlc.arg('origin_collection_id')
  AND status = 'active'
  AND graduated_at IS NOT NULL
ORDER BY entry_id ASC;

-- =============================================================================
-- SRS Review Logs (append-only)
-- =============================================================================

-- name: InsertOwnSRSReviewLog :one
INSERT INTO srs_review_logs (
    public_id,
    srs_card_id,
    user_id,
    card_generation,
    rating,
    elapsed_days,
    scheduled_days,
    pre_state,
    pre_stability,
    pre_difficulty,
    pre_step,
    post_state,
    post_stability,
    post_difficulty,
    post_step,
    overridden,
    modality,
    duration_ms,
    source_collection_id,
    attempt_key,
    reviewed_at
)
VALUES (
    sqlc.arg('public_id'),
    sqlc.arg('srs_card_id'),
    sqlc.arg('user_id'),
    sqlc.arg('card_generation'),
    sqlc.arg('rating'),
    sqlc.arg('elapsed_days'),
    sqlc.arg('scheduled_days'),
    sqlc.arg('pre_state'),
    sqlc.arg('pre_stability'),
    sqlc.arg('pre_difficulty'),
    sqlc.arg('pre_step'),
    sqlc.arg('post_state'),
    sqlc.arg('post_stability'),
    sqlc.arg('post_difficulty'),
    sqlc.arg('post_step'),
    sqlc.arg('overridden'),
    sqlc.arg('modality'),
    sqlc.narg('duration_ms'),
    sqlc.narg('source_collection_id'),
    sqlc.narg('attempt_key'),
    sqlc.arg('reviewed_at')
)
RETURNING
    id,
    public_id,
    srs_card_id,
    user_id,
    card_generation,
    rating,
    elapsed_days,
    scheduled_days,
    pre_state,
    pre_stability,
    pre_difficulty,
    pre_step,
    post_state,
    post_stability,
    post_difficulty,
    post_step,
    overridden,
    modality,
    duration_ms,
    source_collection_id,
    attempt_key,
    reviewed_at;

-- name: GetOwnSRSReviewLogByAttemptKey :one
SELECT
    id,
    public_id,
    srs_card_id,
    user_id,
    card_generation,
    rating,
    elapsed_days,
    scheduled_days,
    pre_state,
    pre_stability,
    pre_difficulty,
    pre_step,
    post_state,
    post_stability,
    post_difficulty,
    post_step,
    overridden,
    modality,
    duration_ms,
    source_collection_id,
    attempt_key,
    reviewed_at
FROM srs_review_logs
WHERE user_id = sqlc.arg('user_id')
  AND srs_card_id = sqlc.arg('srs_card_id')
  AND attempt_key = sqlc.arg('attempt_key');

-- name: CountOwnReviewsSince :one
SELECT CAST(COUNT(*) AS INTEGER) AS count
FROM srs_review_logs
WHERE user_id = sqlc.arg('user_id')
  AND reviewed_at >= CAST(sqlc.arg('since') AS INTEGER);

-- =============================================================================
-- SRS Lesson Sessions
-- =============================================================================

-- name: CreateOwnSRSLessonSession :one
INSERT INTO srs_lesson_sessions (
    public_id,
    user_id,
    status,
    phase,
    source_collection_id,
    facet_budget,
    locale,
    intro_index,
    modality,
    meaning_strictness,
    reading_strictness,
    okurigana_mode,
    created_at,
    updated_at,
    last_activity_at,
    expires_at
)
VALUES (
    sqlc.arg('public_id'),
    sqlc.arg('user_id'),
    sqlc.arg('status'),
    sqlc.arg('phase'),
    sqlc.narg('source_collection_id'),
    sqlc.arg('facet_budget'),
    sqlc.arg('locale'),
    sqlc.arg('intro_index'),
    sqlc.arg('modality'),
    sqlc.arg('meaning_strictness'),
    sqlc.arg('reading_strictness'),
    sqlc.arg('okurigana_mode'),
    sqlc.arg('created_at'),
    sqlc.arg('updated_at'),
    sqlc.arg('last_activity_at'),
    sqlc.arg('expires_at')
)
RETURNING
    id,
    public_id,
    user_id,
    status,
    phase,
    source_collection_id,
    facet_budget,
    locale,
    intro_index,
    modality,
    meaning_strictness,
    reading_strictness,
    okurigana_mode,
    created_at,
    updated_at,
    last_activity_at,
    completed_at,
    expires_at;

-- name: GetOwnSRSLessonSessionByPublicID :one
SELECT
    id,
    public_id,
    user_id,
    status,
    phase,
    source_collection_id,
    facet_budget,
    locale,
    intro_index,
    modality,
    meaning_strictness,
    reading_strictness,
    okurigana_mode,
    created_at,
    updated_at,
    last_activity_at,
    completed_at,
    expires_at
FROM srs_lesson_sessions
WHERE user_id = sqlc.arg('user_id')
  AND public_id = sqlc.arg('public_id');

-- name: ListOwnSRSLessonSessions :many
SELECT
    id,
    public_id,
    user_id,
    status,
    phase,
    source_collection_id,
    facet_budget,
    locale,
    intro_index,
    modality,
    meaning_strictness,
    reading_strictness,
    okurigana_mode,
    created_at,
    updated_at,
    last_activity_at,
    completed_at,
    expires_at
FROM srs_lesson_sessions
WHERE user_id = sqlc.arg('user_id')
  AND expires_at > CAST(sqlc.arg('now') AS INTEGER)
  AND (CAST(sqlc.arg('status') AS TEXT) = '' OR status = CAST(sqlc.arg('status') AS TEXT))
  AND (
      CAST(sqlc.narg('source_collection_id') AS INTEGER) IS NULL
      OR source_collection_id = CAST(sqlc.narg('source_collection_id') AS INTEGER)
  )
ORDER BY last_activity_at DESC, id DESC
LIMIT CAST(sqlc.arg('limit') AS INTEGER);

-- name: CountOwnSRSLessonSessions :one
SELECT CAST(COUNT(*) AS INTEGER) AS count
FROM srs_lesson_sessions
WHERE user_id = sqlc.arg('user_id')
  AND expires_at > CAST(sqlc.arg('now') AS INTEGER)
  AND (CAST(sqlc.arg('status') AS TEXT) = '' OR status = CAST(sqlc.arg('status') AS TEXT))
  AND (
      CAST(sqlc.narg('source_collection_id') AS INTEGER) IS NULL
      OR source_collection_id = CAST(sqlc.narg('source_collection_id') AS INTEGER)
  );

-- name: UpdateOwnSRSLessonSession :execrows
UPDATE srs_lesson_sessions
SET intro_index = sqlc.arg('intro_index'),
    modality = sqlc.arg('modality'),
    meaning_strictness = sqlc.arg('meaning_strictness'),
    reading_strictness = sqlc.arg('reading_strictness'),
    okurigana_mode = sqlc.arg('okurigana_mode'),
    updated_at = sqlc.arg('updated_at'),
    last_activity_at = sqlc.arg('last_activity_at'),
    expires_at = sqlc.arg('expires_at')
WHERE id = sqlc.arg('id')
  AND user_id = sqlc.arg('user_id')
  AND status = 'active'
  AND expires_at > CAST(sqlc.arg('now') AS INTEGER);

-- name: StartOwnSRSLessonQuiz :execrows
UPDATE srs_lesson_sessions
SET phase = 'quiz',
    updated_at = sqlc.arg('updated_at'),
    last_activity_at = sqlc.arg('last_activity_at'),
    expires_at = sqlc.arg('expires_at')
WHERE id = sqlc.arg('id')
  AND user_id = sqlc.arg('user_id')
  AND status = 'active'
  AND phase = 'intro'
  AND expires_at > CAST(sqlc.arg('now') AS INTEGER);

-- name: CompleteOwnSRSLessonSession :execrows
UPDATE srs_lesson_sessions
SET status = 'completed',
    completed_at = sqlc.arg('completed_at'),
    updated_at = sqlc.arg('updated_at'),
    last_activity_at = sqlc.arg('last_activity_at'),
    expires_at = sqlc.arg('expires_at')
WHERE id = sqlc.arg('id')
  AND user_id = sqlc.arg('user_id')
  AND status = 'active'
  AND expires_at > CAST(sqlc.arg('now') AS INTEGER);

-- name: AbandonOwnSRSLessonSession :execrows
UPDATE srs_lesson_sessions
SET status = 'abandoned',
    completed_at = sqlc.arg('completed_at'),
    updated_at = sqlc.arg('updated_at'),
    last_activity_at = sqlc.arg('last_activity_at'),
    expires_at = sqlc.arg('expires_at')
WHERE id = sqlc.arg('id')
  AND user_id = sqlc.arg('user_id')
  AND status = 'active'
  AND expires_at > CAST(sqlc.arg('now') AS INTEGER);

-- name: DeleteOwnSRSLessonSessionByPublicID :execrows
DELETE FROM srs_lesson_sessions
WHERE public_id = sqlc.arg('public_id')
  AND user_id = sqlc.arg('user_id');

-- name: PruneExcessActiveSRSLessonSessionsForUser :execrows
DELETE FROM srs_lesson_sessions
WHERE srs_lesson_sessions.user_id = CAST(sqlc.arg('user_id') AS INTEGER)
  AND srs_lesson_sessions.status = 'active'
  AND srs_lesson_sessions.id != CAST(sqlc.arg('keep_id') AS INTEGER)
  AND srs_lesson_sessions.id NOT IN (
      SELECT s2.id
      FROM srs_lesson_sessions AS s2
      WHERE s2.user_id = CAST(sqlc.arg('user_id') AS INTEGER)
        AND s2.status = 'active'
      ORDER BY s2.last_activity_at DESC, s2.id DESC
      LIMIT CAST(sqlc.arg('keep') AS INTEGER)
  );

-- name: PruneExcessTerminalSRSLessonSessionsForUser :execrows
DELETE FROM srs_lesson_sessions
WHERE srs_lesson_sessions.user_id = CAST(sqlc.arg('user_id') AS INTEGER)
  AND srs_lesson_sessions.status IN ('completed', 'abandoned')
  AND srs_lesson_sessions.id != CAST(sqlc.arg('keep_id') AS INTEGER)
  AND srs_lesson_sessions.id NOT IN (
      SELECT s2.id
      FROM srs_lesson_sessions AS s2
      WHERE s2.user_id = CAST(sqlc.arg('user_id') AS INTEGER)
        AND s2.status IN ('completed', 'abandoned')
      ORDER BY s2.last_activity_at DESC, s2.id DESC
      LIMIT CAST(sqlc.arg('keep') AS INTEGER)
  );

-- name: DeleteExpiredSRSLessonSessions :execrows
DELETE FROM srs_lesson_sessions
WHERE expires_at <= CAST(sqlc.arg('now') AS INTEGER);

-- =============================================================================
-- SRS Lesson Session Entries & Cards
-- =============================================================================

-- name: CreateOwnSRSLessonSessionEntry :one
INSERT INTO srs_lesson_session_entries (
    session_id,
    user_id,
    position,
    entry_id,
    entry_public_id,
    entry_kind,
    origin_collection_id,
    origin_locale,
    payload_version,
    intro_payload_json
)
VALUES (
    sqlc.arg('session_id'),
    sqlc.arg('user_id'),
    sqlc.arg('position'),
    sqlc.narg('entry_id'),
    sqlc.arg('entry_public_id'),
    sqlc.arg('entry_kind'),
    sqlc.narg('origin_collection_id'),
    sqlc.arg('origin_locale'),
    sqlc.arg('payload_version'),
    sqlc.arg('intro_payload_json')
)
RETURNING
    id,
    session_id,
    user_id,
    position,
    entry_id,
    entry_public_id,
    entry_kind,
    origin_collection_id,
    origin_locale,
    payload_version,
    intro_payload_json;

-- name: ListOwnSRSLessonSessionEntries :many
SELECT
    id,
    session_id,
    user_id,
    position,
    entry_id,
    entry_public_id,
    entry_kind,
    origin_collection_id,
    origin_locale,
    payload_version,
    intro_payload_json
FROM srs_lesson_session_entries
WHERE session_id = sqlc.arg('session_id')
  AND user_id = sqlc.arg('user_id')
ORDER BY position ASC, id ASC;

-- name: CreateOwnSRSLessonSessionCard :exec
INSERT INTO srs_lesson_session_cards (
    public_id,
    session_id,
    lesson_entry_id,
    user_id,
    queue_position,
    card_type,
    facet_key,
    payload_version,
    payload_json
)
VALUES (
    sqlc.arg('public_id'),
    sqlc.arg('session_id'),
    sqlc.arg('lesson_entry_id'),
    sqlc.arg('user_id'),
    sqlc.arg('queue_position'),
    sqlc.arg('card_type'),
    sqlc.arg('facet_key'),
    sqlc.arg('payload_version'),
    sqlc.arg('payload_json')
);

-- name: GetOwnSRSLessonSessionCardByPublicID :one
SELECT
    c.id,
    c.public_id,
    c.session_id,
    c.lesson_entry_id,
    c.user_id,
    c.queue_position,
    c.card_type,
    c.facet_key,
    c.payload_version,
    c.payload_json,
    c.status,
    c.attempt_count,
    c.wrong_count,
    c.last_outcome,
    c.last_overridden,
    c.last_attempt_key,
    c.last_answered_at,
    c.cleared_at,
    e.entry_id,
    e.entry_public_id,
    e.entry_kind,
    e.origin_collection_id,
    e.origin_locale
FROM srs_lesson_session_cards c
JOIN srs_lesson_session_entries e
    ON e.id = c.lesson_entry_id
   AND e.session_id = c.session_id
   AND e.user_id = c.user_id
WHERE c.session_id = sqlc.arg('session_id')
  AND c.user_id = sqlc.arg('user_id')
  AND c.public_id = sqlc.arg('public_id');

-- name: ListOwnSRSLessonSessionCards :many
SELECT
    c.id,
    c.public_id,
    c.session_id,
    c.lesson_entry_id,
    c.user_id,
    c.queue_position,
    c.card_type,
    c.facet_key,
    c.payload_version,
    c.payload_json,
    c.status,
    c.attempt_count,
    c.wrong_count,
    c.last_outcome,
    c.last_overridden,
    c.last_attempt_key,
    c.last_answered_at,
    c.cleared_at,
    e.entry_id,
    e.entry_public_id,
    e.entry_kind,
    e.origin_collection_id,
    e.origin_locale
FROM srs_lesson_session_cards c
JOIN srs_lesson_session_entries e
    ON e.id = c.lesson_entry_id
   AND e.session_id = c.session_id
   AND e.user_id = c.user_id
WHERE c.session_id = sqlc.arg('session_id')
  AND c.user_id = sqlc.arg('user_id')
ORDER BY c.queue_position ASC, c.id ASC;

-- name: ListOwnPendingSRSLessonSessionCardsWindow :many
SELECT
    c.id,
    c.public_id,
    c.session_id,
    c.lesson_entry_id,
    c.user_id,
    c.queue_position,
    c.card_type,
    c.facet_key,
    c.payload_version,
    c.payload_json,
    c.status,
    c.attempt_count,
    c.wrong_count,
    c.last_outcome,
    c.last_overridden,
    c.last_attempt_key,
    c.last_answered_at,
    c.cleared_at,
    e.entry_id,
    e.entry_public_id,
    e.entry_kind,
    e.origin_collection_id,
    e.origin_locale
FROM srs_lesson_session_cards c
JOIN srs_lesson_session_entries e
    ON e.id = c.lesson_entry_id
   AND e.session_id = c.session_id
   AND e.user_id = c.user_id
WHERE c.session_id = sqlc.arg('session_id')
  AND c.user_id = sqlc.arg('user_id')
  AND c.status = 'pending'
ORDER BY c.queue_position ASC, c.id ASC
LIMIT CAST(sqlc.arg('limit') AS INTEGER);

-- name: ListOwnPendingSRSLessonSessionCardPositions :many
SELECT id, queue_position
FROM srs_lesson_session_cards
WHERE session_id = sqlc.arg('session_id')
  AND user_id = sqlc.arg('user_id')
  AND status = 'pending'
ORDER BY queue_position ASC, id ASC;

-- name: UpdateOwnSRSLessonSessionCardResult :execrows
UPDATE srs_lesson_session_cards
SET status = sqlc.arg('status'),
    attempt_count = sqlc.arg('attempt_count'),
    wrong_count = sqlc.arg('wrong_count'),
    last_outcome = sqlc.narg('last_outcome'),
    last_overridden = sqlc.arg('last_overridden'),
    last_attempt_key = sqlc.narg('last_attempt_key'),
    last_answered_at = sqlc.narg('last_answered_at'),
    cleared_at = sqlc.narg('cleared_at')
WHERE id = sqlc.arg('id')
  AND session_id = sqlc.arg('session_id')
  AND user_id = sqlc.arg('user_id');

-- name: UpdateOwnSRSLessonSessionCardQueuePosition :execrows
UPDATE srs_lesson_session_cards
SET queue_position = sqlc.arg('queue_position')
WHERE id = sqlc.arg('id')
  AND session_id = sqlc.arg('session_id')
  AND user_id = sqlc.arg('user_id');

-- =============================================================================
-- Lightweight Eligibility Helper Queries
-- =============================================================================

-- name: ListKanjiIDsWithStrokes :many
SELECT DISTINCT kanji_id
FROM kanji_strokes
WHERE kanji_id IN (sqlc.slice('kanji_ids'))
ORDER BY kanji_id ASC;

-- name: ListRadicalEligibilityByIDs :many
SELECT
    r.id AS radical_id,
    r.character,
    rt.locale,
    rt.name
FROM radicals r
LEFT JOIN radical_translations rt
    ON rt.radical_id = r.id
   AND (CAST(sqlc.arg('locale') AS TEXT) = '' OR rt.locale = CAST(sqlc.arg('locale') AS TEXT))
WHERE r.id IN (sqlc.slice('radical_ids'))
ORDER BY r.id ASC, rt.locale ASC;

-- name: ListKanjiReadingTypesByIDs :many
SELECT
    kanji_id,
    reading_type,
    reading,
    okurigana
FROM kanji_readings
WHERE kanji_id IN (sqlc.slice('kanji_ids'))
ORDER BY kanji_id ASC, reading_type ASC, sort_order ASC, id ASC;

-- name: ListKanjiMeaningSummaryByIDs :many
SELECT
    kanji_id,
    locale,
    meaning,
    is_primary
FROM kanji_meanings
WHERE kanji_id IN (sqlc.slice('kanji_ids'))
ORDER BY kanji_id ASC, locale ASC, sort_order ASC, id ASC;

-- name: ListVocabEligibilityByIDs :many
SELECT
    id,
    display_form,
    usually_kana
FROM vocab
WHERE id IN (sqlc.slice('vocab_ids'))
ORDER BY id ASC;
