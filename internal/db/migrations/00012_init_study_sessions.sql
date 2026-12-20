-- +goose Up
CREATE TABLE IF NOT EXISTS study_sessions (
    id INTEGER PRIMARY KEY,
    public_id TEXT NOT NULL UNIQUE CHECK (length(trim(public_id)) > 0 AND public_id = trim(public_id)),
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    kind TEXT NOT NULL CHECK (kind IN ('adhoc')),
    status TEXT NOT NULL CHECK (status IN ('active', 'completed', 'abandoned')),
    source_kind TEXT NOT NULL CHECK (source_kind IN ('collection')),
    source_collection_id INTEGER REFERENCES collections(id) ON DELETE SET NULL,
    source_meta_json TEXT NOT NULL,
    config_json TEXT NOT NULL,
    total_cards INTEGER NOT NULL CHECK (total_cards > 0),
    cleared_cards INTEGER NOT NULL DEFAULT 0 CHECK (cleared_cards >= 0 AND cleared_cards <= total_cards),
    failed_cards INTEGER NOT NULL DEFAULT 0 CHECK (failed_cards >= 0 AND failed_cards <= total_cards),
    first_try_correct_cards INTEGER NOT NULL DEFAULT 0 CHECK (first_try_correct_cards >= 0 AND first_try_correct_cards <= total_cards),
    total_attempts INTEGER NOT NULL DEFAULT 0 CHECK (total_attempts >= 0),
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    updated_at INTEGER NOT NULL DEFAULT (unixepoch()),
    last_activity_at INTEGER NOT NULL DEFAULT (unixepoch()),
    completed_at INTEGER,
    expires_at INTEGER NOT NULL CHECK (expires_at >= created_at),
    CHECK (cleared_cards + failed_cards <= total_cards),
    CHECK (first_try_correct_cards <= cleared_cards),
    UNIQUE (id, user_id)
) STRICT;

CREATE INDEX IF NOT EXISTS idx_study_sessions_user_status_activity
    ON study_sessions (user_id, status, last_activity_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_study_sessions_expires_at
    ON study_sessions (expires_at);
CREATE INDEX IF NOT EXISTS idx_study_sessions_user_source_col
    ON study_sessions (user_id, source_collection_id) WHERE source_collection_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_study_sessions_source_col
    ON study_sessions (source_collection_id) WHERE source_collection_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS study_session_cards (
    id INTEGER PRIMARY KEY,
    public_id TEXT NOT NULL UNIQUE CHECK (length(trim(public_id)) > 0 AND public_id = trim(public_id)),
    session_id INTEGER NOT NULL,
    user_id INTEGER NOT NULL,
    queue_position INTEGER NOT NULL CHECK (queue_position >= 0),
    card_type TEXT NOT NULL CHECK (card_type IN ('kanji_meaning', 'kanji_reading')),
    facet_key TEXT NOT NULL CHECK (length(trim(facet_key)) > 0),
    entry_id INTEGER REFERENCES lexicon_entries(id) ON DELETE SET NULL,
    entry_public_id TEXT NOT NULL CHECK (length(trim(entry_public_id)) > 0),
    entry_kind TEXT NOT NULL CHECK (entry_kind IN ('kanji', 'radical')),
    source_collection_id INTEGER REFERENCES collections(id) ON DELETE SET NULL,
    source_collection_public_id TEXT,
    payload_version INTEGER NOT NULL DEFAULT 1 CHECK (payload_version >= 1),
    payload_json TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'cleared', 'failed')),
    attempt_count INTEGER NOT NULL DEFAULT 0 CHECK (attempt_count >= 0),
    wrong_count INTEGER NOT NULL DEFAULT 0 CHECK (wrong_count >= 0),
    last_outcome TEXT CHECK (last_outcome IS NULL OR last_outcome IN ('correct', 'incorrect', 'dont_know')),
    last_overridden INTEGER NOT NULL DEFAULT 0 CHECK (last_overridden IN (0, 1)),
    last_attempt_key TEXT,
    last_answered_at INTEGER,
    cleared_at INTEGER,
    CHECK (wrong_count <= attempt_count),
    FOREIGN KEY (session_id, user_id) REFERENCES study_sessions (id, user_id) ON DELETE CASCADE
) STRICT;

-- Non-unique queue index so in-tx re-insertion shifts never collide on transient positions.
CREATE INDEX IF NOT EXISTS idx_study_session_cards_queue
    ON study_session_cards (session_id, user_id, status, queue_position ASC, id ASC);
CREATE INDEX IF NOT EXISTS idx_study_session_cards_session_public
    ON study_session_cards (session_id, user_id, public_id);
CREATE INDEX IF NOT EXISTS idx_study_session_cards_entry_id
    ON study_session_cards (entry_id) WHERE entry_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_study_session_cards_source_col
    ON study_session_cards (source_collection_id) WHERE source_collection_id IS NOT NULL;

-- +goose Down
DROP INDEX IF EXISTS idx_study_session_cards_source_col;
DROP INDEX IF EXISTS idx_study_session_cards_entry_id;
DROP INDEX IF EXISTS idx_study_session_cards_session_public;
DROP INDEX IF EXISTS idx_study_session_cards_queue;
DROP TABLE IF EXISTS study_session_cards;

DROP INDEX IF EXISTS idx_study_sessions_source_col;
DROP INDEX IF EXISTS idx_study_sessions_user_source_col;
DROP INDEX IF EXISTS idx_study_sessions_expires_at;
DROP INDEX IF EXISTS idx_study_sessions_user_status_activity;
DROP TABLE IF EXISTS study_sessions;
