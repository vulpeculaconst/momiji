-- +goose Up
-- =============================================================================
-- SRS (FSRS-6) schema: 9 normalized STRICT tables, Unix epoch INTEGER times,
-- user_id on every user-owned table for automatic tenant isolation.
-- =============================================================================

CREATE TABLE IF NOT EXISTS srs_user_settings (
    user_id INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    fsrs_version INTEGER NOT NULL DEFAULT 6 CHECK (fsrs_version >= 6),
    fsrs_weights_json TEXT NOT NULL CHECK (
        json_valid(fsrs_weights_json)
        AND json_type(fsrs_weights_json) = 'array'
        AND json_array_length(fsrs_weights_json) = 21
    ),
    weights_optimized_at INTEGER,
    desired_retention REAL NOT NULL DEFAULT 0.90 CHECK (desired_retention >= 0.70 AND desired_retention <= 0.97),
    max_interval_days INTEGER NOT NULL DEFAULT 36500 CHECK (max_interval_days >= 1 AND max_interval_days <= 36500),
    enable_fuzz INTEGER NOT NULL DEFAULT 1 CHECK (enable_fuzz IN (0, 1)),
    learning_step_minutes INTEGER NOT NULL DEFAULT 15 CHECK (learning_step_minutes >= 0 AND learning_step_minutes <= 30),
    default_lesson_facet_budget INTEGER NOT NULL DEFAULT 10 CHECK (default_lesson_facet_budget >= 4 AND default_lesson_facet_budget <= 30),
    prereq_threshold_days REAL NOT NULL DEFAULT 0.0 CHECK (prereq_threshold_days >= 0.0 AND prereq_threshold_days <= 3650.0),
    bury_siblings INTEGER NOT NULL DEFAULT 0 CHECK (bury_siblings IN (0, 1)),
    show_grade_tuning INTEGER NOT NULL DEFAULT 0 CHECK (show_grade_tuning IN (0, 1)),
    flip_four_buttons INTEGER NOT NULL DEFAULT 0 CHECK (flip_four_buttons IN (0, 1)),
    rollover_hour INTEGER NOT NULL DEFAULT 4 CHECK (rollover_hour >= 0 AND rollover_hour <= 23),
    timezone TEXT NOT NULL DEFAULT 'UTC' CHECK (length(trim(timezone)) BETWEEN 1 AND 64 AND timezone = trim(timezone)),
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    updated_at INTEGER NOT NULL DEFAULT (unixepoch())
) STRICT;

CREATE TABLE IF NOT EXISTS srs_user_card_types (
    user_id INTEGER NOT NULL REFERENCES srs_user_settings(user_id) ON DELETE CASCADE,
    card_type TEXT NOT NULL CHECK (
        card_type IN (
            'radical_naming',
            'kanji_meaning',
            'kanji_reading',
            'kanji_writing',
            'vocab_meaning',
            'vocab_reading'
        )
    ),
    PRIMARY KEY (user_id, card_type)
) STRICT;

CREATE TABLE IF NOT EXISTS srs_deck_enrollments (
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    root_collection_id INTEGER NOT NULL REFERENCES collections(id) ON DELETE CASCADE,
    status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'paused')),
    priority INTEGER NOT NULL DEFAULT 0 CHECK (priority >= 0),
    override_card_types INTEGER NOT NULL DEFAULT 0 CHECK (override_card_types IN (0, 1)),
    daily_new_facets_limit INTEGER CHECK (
        daily_new_facets_limit IS NULL
        OR (daily_new_facets_limit >= 0 AND daily_new_facets_limit <= 500)
    ),
    locale_override TEXT CHECK (
        locale_override IS NULL
        OR (length(trim(locale_override)) BETWEEN 2 AND 16 AND locale_override = lower(trim(locale_override)))
    ),
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    updated_at INTEGER NOT NULL DEFAULT (unixepoch()),
    PRIMARY KEY (user_id, root_collection_id),
    UNIQUE (user_id, root_collection_id, override_card_types)
) STRICT;

CREATE INDEX IF NOT EXISTS idx_srs_deck_enrollments_user_status_priority
    ON srs_deck_enrollments (user_id, status, priority ASC, created_at ASC, root_collection_id ASC);
CREATE INDEX IF NOT EXISTS idx_srs_deck_enrollments_root_col
    ON srs_deck_enrollments (root_collection_id);

-- +goose StatementBegin
CREATE TRIGGER trg_srs_deck_enrollments_root_only_insert
BEFORE INSERT ON srs_deck_enrollments
FOR EACH ROW
WHEN EXISTS (
    SELECT 1
    FROM collections
    WHERE id = NEW.root_collection_id
      AND parent_collection_id IS NOT NULL
)
BEGIN
    SELECT RAISE(ABORT, 'srs_deck_enrollments requires a root collection');
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER trg_srs_deck_enrollments_root_only_update
BEFORE UPDATE OF root_collection_id ON srs_deck_enrollments
FOR EACH ROW
WHEN EXISTS (
    SELECT 1
    FROM collections
    WHERE id = NEW.root_collection_id
      AND parent_collection_id IS NOT NULL
)
BEGIN
    SELECT RAISE(ABORT, 'srs_deck_enrollments requires a root collection');
END;
-- +goose StatementEnd

CREATE TABLE IF NOT EXISTS srs_deck_enrollment_card_types (
    user_id INTEGER NOT NULL,
    root_collection_id INTEGER NOT NULL,
    override_card_types INTEGER NOT NULL DEFAULT 1 CHECK (override_card_types = 1),
    card_type TEXT NOT NULL CHECK (
        card_type IN (
            'radical_naming',
            'kanji_meaning',
            'kanji_reading',
            'kanji_writing',
            'vocab_meaning',
            'vocab_reading'
        )
    ),
    PRIMARY KEY (user_id, root_collection_id, card_type),
    FOREIGN KEY (user_id, root_collection_id, override_card_types)
        REFERENCES srs_deck_enrollments (user_id, root_collection_id, override_card_types)
        ON DELETE CASCADE
) STRICT;

CREATE TABLE IF NOT EXISTS srs_cards (
    id INTEGER PRIMARY KEY,
    public_id TEXT NOT NULL UNIQUE CHECK (length(trim(public_id)) > 0 AND public_id = trim(public_id)),
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    entry_id INTEGER NOT NULL REFERENCES lexicon_entries(id) ON DELETE CASCADE,
    card_type TEXT NOT NULL CHECK (
        card_type IN (
            'radical_naming',
            'kanji_meaning',
            'kanji_reading',
            'kanji_writing',
            'vocab_meaning',
            'vocab_reading'
        )
    ),
    facet_key TEXT NOT NULL CHECK (length(trim(facet_key)) > 0 AND facet_key = trim(facet_key)),
    status TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'suspended', 'known')),
    fsrs_state TEXT NOT NULL DEFAULT 'new' CHECK (fsrs_state IN ('new', 'learning', 'review', 'relearning')),
    stability REAL NOT NULL DEFAULT 0.0 CHECK (stability >= 0.0),
    difficulty REAL NOT NULL DEFAULT 0.0 CHECK (difficulty >= 0.0 AND difficulty <= 10.0),
    elapsed_days REAL NOT NULL DEFAULT 0.0 CHECK (elapsed_days >= 0.0),
    scheduled_days REAL NOT NULL DEFAULT 0.0 CHECK (scheduled_days >= 0.0),
    reps INTEGER NOT NULL DEFAULT 0 CHECK (reps >= 0),
    lapses INTEGER NOT NULL DEFAULT 0 CHECK (lapses >= 0),
    step INTEGER NOT NULL DEFAULT 0 CHECK (step >= 0),
    due_at INTEGER,
    last_review_at INTEGER,
    buried_until INTEGER,
    graduated_at INTEGER,
    card_generation INTEGER NOT NULL DEFAULT 1 CHECK (card_generation >= 1),
    version INTEGER NOT NULL DEFAULT 1 CHECK (version >= 1),
    origin_collection_id INTEGER REFERENCES collections(id) ON DELETE SET NULL,
    origin_locale TEXT NOT NULL DEFAULT '' CHECK (
        origin_locale = ''
        OR (length(trim(origin_locale)) BETWEEN 2 AND 16 AND origin_locale = lower(trim(origin_locale)))
    ),
    learned_targets_json TEXT NOT NULL DEFAULT '{}' CHECK (
        json_valid(learned_targets_json)
        AND json_type(learned_targets_json) = 'object'
    ),
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    updated_at INTEGER NOT NULL DEFAULT (unixepoch()),
    UNIQUE (user_id, entry_id, facet_key),
    UNIQUE (id, user_id),
    CHECK (
        (card_type = 'radical_naming' AND facet_key = 'name')
        OR (card_type = 'kanji_meaning' AND facet_key = 'meaning')
        OR (card_type = 'kanji_reading' AND facet_key IN ('reading:on', 'reading:kun', 'reading:nanori'))
        OR (card_type = 'kanji_writing' AND facet_key = 'writing')
        OR (card_type = 'vocab_meaning' AND facet_key = 'meaning')
        OR (card_type = 'vocab_reading' AND facet_key = 'reading:vocab')
    ),
    CHECK (
        (graduated_at IS NULL AND due_at IS NULL AND fsrs_state = 'new')
        OR (graduated_at IS NOT NULL AND due_at IS NOT NULL)
    )
) STRICT;

CREATE INDEX IF NOT EXISTS idx_srs_cards_due
    ON srs_cards (user_id, status, due_at ASC, id ASC)
    WHERE status = 'active' AND graduated_at IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_srs_cards_user_entry_status
    ON srs_cards (user_id, entry_id, status);
CREATE INDEX IF NOT EXISTS idx_srs_cards_daily_graduated
    ON srs_cards (user_id, origin_collection_id, graduated_at)
    WHERE graduated_at IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_srs_cards_origin_col
    ON srs_cards (origin_collection_id)
    WHERE origin_collection_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_srs_cards_entry_id
    ON srs_cards (entry_id);
CREATE INDEX IF NOT EXISTS idx_srs_cards_user_updated_pub
    ON srs_cards (user_id, updated_at DESC, public_id ASC);

CREATE TABLE IF NOT EXISTS srs_review_logs (
    id INTEGER PRIMARY KEY,
    public_id TEXT NOT NULL UNIQUE CHECK (length(trim(public_id)) > 0 AND public_id = trim(public_id)),
    srs_card_id INTEGER NOT NULL,
    user_id INTEGER NOT NULL,
    card_generation INTEGER NOT NULL CHECK (card_generation >= 1),
    rating TEXT NOT NULL CHECK (rating IN ('again', 'hard', 'good', 'easy')),
    elapsed_days REAL NOT NULL CHECK (elapsed_days >= 0.0),
    scheduled_days REAL NOT NULL CHECK (scheduled_days >= 0.0),
    pre_state TEXT NOT NULL CHECK (pre_state IN ('new', 'learning', 'review', 'relearning')),
    pre_stability REAL NOT NULL CHECK (pre_stability >= 0.0),
    pre_difficulty REAL NOT NULL CHECK (pre_difficulty >= 0.0 AND pre_difficulty <= 10.0),
    pre_step INTEGER NOT NULL CHECK (pre_step >= 0),
    post_state TEXT NOT NULL CHECK (post_state IN ('new', 'learning', 'review', 'relearning')),
    post_stability REAL NOT NULL CHECK (post_stability >= 0.0),
    post_difficulty REAL NOT NULL CHECK (post_difficulty >= 0.0 AND post_difficulty <= 10.0),
    post_step INTEGER NOT NULL CHECK (post_step >= 0),
    overridden INTEGER NOT NULL DEFAULT 0 CHECK (overridden IN (0, 1)),
    modality TEXT NOT NULL CHECK (modality IN ('typed', 'writing', 'flip')),
    duration_ms INTEGER CHECK (duration_ms IS NULL OR (duration_ms >= 0 AND duration_ms <= 86400000)),
    source_collection_id INTEGER REFERENCES collections(id) ON DELETE SET NULL,
    attempt_key TEXT CHECK (
        attempt_key IS NULL
        OR (length(trim(attempt_key)) BETWEEN 1 AND 64 AND attempt_key = trim(attempt_key))
    ),
    reviewed_at INTEGER NOT NULL DEFAULT (unixepoch()),
    FOREIGN KEY (srs_card_id, user_id) REFERENCES srs_cards (id, user_id) ON DELETE CASCADE
) STRICT;

CREATE UNIQUE INDEX IF NOT EXISTS idx_srs_review_logs_attempt_key
    ON srs_review_logs (user_id, srs_card_id, attempt_key)
    WHERE attempt_key IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_srs_review_logs_card_time
    ON srs_review_logs (srs_card_id, user_id, reviewed_at ASC, id ASC);
CREATE INDEX IF NOT EXISTS idx_srs_review_logs_user_time
    ON srs_review_logs (user_id, reviewed_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_srs_review_logs_source_col
    ON srs_review_logs (source_collection_id)
    WHERE source_collection_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS srs_lesson_sessions (
    id INTEGER PRIMARY KEY,
    public_id TEXT NOT NULL UNIQUE CHECK (length(trim(public_id)) > 0 AND public_id = trim(public_id)),
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    status TEXT NOT NULL CHECK (status IN ('active', 'completed', 'abandoned')),
    phase TEXT NOT NULL CHECK (phase IN ('intro', 'quiz')),
    source_collection_id INTEGER REFERENCES collections(id) ON DELETE SET NULL,
    facet_budget INTEGER NOT NULL CHECK (facet_budget >= 1 AND facet_budget <= 120),
    locale TEXT NOT NULL CHECK (length(trim(locale)) BETWEEN 2 AND 16 AND locale = lower(trim(locale))),
    intro_index INTEGER NOT NULL DEFAULT 0 CHECK (intro_index >= 0),
    modality TEXT NOT NULL DEFAULT 'typed' CHECK (modality IN ('typed', 'flip')),
    meaning_strictness TEXT NOT NULL DEFAULT 'any_one' CHECK (meaning_strictness IN ('any_one', 'all_shown', 'all_hidden')),
    reading_strictness TEXT NOT NULL DEFAULT 'count_shown' CHECK (reading_strictness IN ('count_shown', 'count_hidden')),
    okurigana_mode TEXT NOT NULL DEFAULT 'guided' CHECK (okurigana_mode IN ('guided', 'strict')),
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    updated_at INTEGER NOT NULL DEFAULT (unixepoch()),
    last_activity_at INTEGER NOT NULL DEFAULT (unixepoch()),
    completed_at INTEGER,
    expires_at INTEGER NOT NULL CHECK (expires_at >= created_at),
    UNIQUE (id, user_id)
) STRICT;

CREATE INDEX IF NOT EXISTS idx_srs_lesson_sessions_user_status_activity
    ON srs_lesson_sessions (user_id, status, last_activity_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_srs_lesson_sessions_expires_at
    ON srs_lesson_sessions (expires_at);
CREATE INDEX IF NOT EXISTS idx_srs_lesson_sessions_source_col
    ON srs_lesson_sessions (source_collection_id)
    WHERE source_collection_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS srs_lesson_session_entries (
    id INTEGER PRIMARY KEY,
    session_id INTEGER NOT NULL,
    user_id INTEGER NOT NULL,
    position INTEGER NOT NULL CHECK (position >= 0),
    entry_id INTEGER REFERENCES lexicon_entries(id) ON DELETE SET NULL,
    entry_public_id TEXT NOT NULL CHECK (length(trim(entry_public_id)) > 0 AND entry_public_id = trim(entry_public_id)),
    entry_kind TEXT NOT NULL CHECK (entry_kind IN ('radical', 'kanji', 'vocab')),
    origin_collection_id INTEGER REFERENCES collections(id) ON DELETE SET NULL,
    origin_locale TEXT NOT NULL CHECK (length(trim(origin_locale)) BETWEEN 2 AND 16 AND origin_locale = lower(trim(origin_locale))),
    payload_version INTEGER NOT NULL DEFAULT 1 CHECK (payload_version >= 1),
    intro_payload_json TEXT NOT NULL CHECK (
        json_valid(intro_payload_json)
        AND json_type(intro_payload_json) = 'object'
    ),
    UNIQUE (id, session_id, user_id),
    UNIQUE (session_id, position),
    FOREIGN KEY (session_id, user_id) REFERENCES srs_lesson_sessions (id, user_id) ON DELETE CASCADE
) STRICT;

CREATE UNIQUE INDEX IF NOT EXISTS idx_srs_lesson_session_entries_unique_entry
    ON srs_lesson_session_entries (session_id, entry_id)
    WHERE entry_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_srs_lesson_session_entries_entry_id
    ON srs_lesson_session_entries (entry_id)
    WHERE entry_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_srs_lesson_session_entries_origin_col
    ON srs_lesson_session_entries (origin_collection_id)
    WHERE origin_collection_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS srs_lesson_session_cards (
    id INTEGER PRIMARY KEY,
    public_id TEXT NOT NULL UNIQUE CHECK (length(trim(public_id)) > 0 AND public_id = trim(public_id)),
    session_id INTEGER NOT NULL,
    lesson_entry_id INTEGER NOT NULL,
    user_id INTEGER NOT NULL,
    queue_position INTEGER NOT NULL CHECK (queue_position >= 0),
    card_type TEXT NOT NULL CHECK (
        card_type IN (
            'radical_naming',
            'kanji_meaning',
            'kanji_reading',
            'kanji_writing',
            'vocab_meaning',
            'vocab_reading'
        )
    ),
    facet_key TEXT NOT NULL CHECK (length(trim(facet_key)) > 0 AND facet_key = trim(facet_key)),
    payload_version INTEGER NOT NULL DEFAULT 1 CHECK (payload_version >= 1),
    payload_json TEXT NOT NULL CHECK (
        json_valid(payload_json)
        AND json_type(payload_json) = 'object'
    ),
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'cleared')),
    attempt_count INTEGER NOT NULL DEFAULT 0 CHECK (attempt_count >= 0),
    wrong_count INTEGER NOT NULL DEFAULT 0 CHECK (wrong_count >= 0),
    last_outcome TEXT CHECK (last_outcome IS NULL OR last_outcome IN ('correct', 'incorrect', 'dont_know')),
    last_overridden INTEGER NOT NULL DEFAULT 0 CHECK (last_overridden IN (0, 1)),
    last_attempt_key TEXT CHECK (
        last_attempt_key IS NULL
        OR (length(trim(last_attempt_key)) BETWEEN 1 AND 64 AND last_attempt_key = trim(last_attempt_key))
    ),
    last_answered_at INTEGER,
    cleared_at INTEGER,
    CHECK (wrong_count <= attempt_count),
    CHECK (
        (card_type = 'radical_naming' AND facet_key = 'name')
        OR (card_type = 'kanji_meaning' AND facet_key = 'meaning')
        OR (card_type = 'kanji_reading' AND facet_key IN ('reading:on', 'reading:kun', 'reading:nanori'))
        OR (card_type = 'kanji_writing' AND facet_key = 'writing')
        OR (card_type = 'vocab_meaning' AND facet_key = 'meaning')
        OR (card_type = 'vocab_reading' AND facet_key = 'reading:vocab')
    ),
    UNIQUE (lesson_entry_id, facet_key),
    FOREIGN KEY (lesson_entry_id, session_id, user_id)
        REFERENCES srs_lesson_session_entries (id, session_id, user_id)
        ON DELETE CASCADE
) STRICT;

CREATE INDEX IF NOT EXISTS idx_srs_lesson_session_cards_queue
    ON srs_lesson_session_cards (session_id, user_id, status, queue_position ASC, id ASC);
CREATE INDEX IF NOT EXISTS idx_srs_lesson_session_cards_session_public
    ON srs_lesson_session_cards (session_id, user_id, public_id);

-- +goose Down
DROP TRIGGER IF EXISTS trg_srs_deck_enrollments_root_only_update;
DROP TRIGGER IF EXISTS trg_srs_deck_enrollments_root_only_insert;

DROP INDEX IF EXISTS idx_srs_lesson_session_cards_session_public;
DROP INDEX IF EXISTS idx_srs_lesson_session_cards_queue;
DROP TABLE IF EXISTS srs_lesson_session_cards;

DROP INDEX IF EXISTS idx_srs_lesson_session_entries_origin_col;
DROP INDEX IF EXISTS idx_srs_lesson_session_entries_entry_id;
DROP INDEX IF EXISTS idx_srs_lesson_session_entries_unique_entry;
DROP TABLE IF EXISTS srs_lesson_session_entries;

DROP INDEX IF EXISTS idx_srs_lesson_sessions_source_col;
DROP INDEX IF EXISTS idx_srs_lesson_sessions_expires_at;
DROP INDEX IF EXISTS idx_srs_lesson_sessions_user_status_activity;
DROP TABLE IF EXISTS srs_lesson_sessions;

DROP INDEX IF EXISTS idx_srs_review_logs_source_col;
DROP INDEX IF EXISTS idx_srs_review_logs_user_time;
DROP INDEX IF EXISTS idx_srs_review_logs_card_time;
DROP INDEX IF EXISTS idx_srs_review_logs_attempt_key;
DROP TABLE IF EXISTS srs_review_logs;

DROP INDEX IF EXISTS idx_srs_cards_user_updated_pub;
DROP INDEX IF EXISTS idx_srs_cards_entry_id;
DROP INDEX IF EXISTS idx_srs_cards_origin_col;
DROP INDEX IF EXISTS idx_srs_cards_daily_graduated;
DROP INDEX IF EXISTS idx_srs_cards_user_entry_status;
DROP INDEX IF EXISTS idx_srs_cards_due;
DROP TABLE IF EXISTS srs_cards;

DROP TABLE IF EXISTS srs_deck_enrollment_card_types;

DROP INDEX IF EXISTS idx_srs_deck_enrollments_root_col;
DROP INDEX IF EXISTS idx_srs_deck_enrollments_user_status_priority;
DROP TABLE IF EXISTS srs_deck_enrollments;

DROP TABLE IF EXISTS srs_user_card_types;
DROP TABLE IF EXISTS srs_user_settings;
