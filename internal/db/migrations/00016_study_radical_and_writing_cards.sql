-- +goose NO TRANSACTION
-- +goose Up
PRAGMA foreign_keys = OFF;
BEGIN IMMEDIATE;

-- Rebuild study_session_cards to allow 'radical_naming' and 'kanji_writing'.
-- (Never rename to _old first; drop then rename _new so FKs stay bound to study_session_cards.)
CREATE TABLE study_session_cards_new (
    id INTEGER PRIMARY KEY,
    public_id TEXT NOT NULL UNIQUE CHECK (length(trim(public_id)) > 0 AND public_id = trim(public_id)),
    session_id INTEGER NOT NULL,
    user_id INTEGER NOT NULL,
    queue_position INTEGER NOT NULL CHECK (queue_position >= 0),
    card_type TEXT NOT NULL CHECK (card_type IN ('radical_naming', 'kanji_meaning', 'kanji_reading', 'kanji_writing', 'vocab_meaning', 'vocab_reading')),
    facet_key TEXT NOT NULL CHECK (length(trim(facet_key)) > 0),
    entry_id INTEGER REFERENCES lexicon_entries(id) ON DELETE SET NULL,
    entry_public_id TEXT NOT NULL CHECK (length(trim(entry_public_id)) > 0),
    entry_kind TEXT NOT NULL CHECK (entry_kind IN ('kanji', 'radical', 'vocab')),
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

INSERT INTO study_session_cards_new (
    id,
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
    payload_json,
    status,
    attempt_count,
    wrong_count,
    last_outcome,
    last_overridden,
    last_attempt_key,
    last_answered_at,
    cleared_at
)
SELECT
    id,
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
    payload_json,
    status,
    attempt_count,
    wrong_count,
    last_outcome,
    last_overridden,
    last_attempt_key,
    last_answered_at,
    cleared_at
FROM study_session_cards;

DROP TABLE study_session_cards;
ALTER TABLE study_session_cards_new RENAME TO study_session_cards;

CREATE INDEX IF NOT EXISTS idx_study_session_cards_queue
    ON study_session_cards (session_id, user_id, status, queue_position ASC, id ASC);
CREATE INDEX IF NOT EXISTS idx_study_session_cards_session_public
    ON study_session_cards (session_id, user_id, public_id);
CREATE INDEX IF NOT EXISTS idx_study_session_cards_entry_id
    ON study_session_cards (entry_id) WHERE entry_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_study_session_cards_source_col
    ON study_session_cards (source_collection_id) WHERE source_collection_id IS NOT NULL;

COMMIT;
PRAGMA foreign_keys = ON;
PRAGMA foreign_key_check;

-- +goose Down
PRAGMA foreign_keys = OFF;
BEGIN IMMEDIATE;

-- Drop any sessions containing radical_naming or kanji_writing cards so parent progress counters stay consistent.
DELETE FROM study_sessions
WHERE id IN (
    SELECT DISTINCT session_id
    FROM study_session_cards
    WHERE card_type IN ('radical_naming', 'kanji_writing')
);

DELETE FROM study_session_cards
WHERE NOT EXISTS (
    SELECT 1
    FROM study_sessions s
    WHERE s.id = study_session_cards.session_id
      AND s.user_id = study_session_cards.user_id
)
   OR card_type IN ('radical_naming', 'kanji_writing');

CREATE TABLE study_session_cards_new (
    id INTEGER PRIMARY KEY,
    public_id TEXT NOT NULL UNIQUE CHECK (length(trim(public_id)) > 0 AND public_id = trim(public_id)),
    session_id INTEGER NOT NULL,
    user_id INTEGER NOT NULL,
    queue_position INTEGER NOT NULL CHECK (queue_position >= 0),
    card_type TEXT NOT NULL CHECK (card_type IN ('kanji_meaning', 'kanji_reading', 'vocab_meaning', 'vocab_reading')),
    facet_key TEXT NOT NULL CHECK (length(trim(facet_key)) > 0),
    entry_id INTEGER REFERENCES lexicon_entries(id) ON DELETE SET NULL,
    entry_public_id TEXT NOT NULL CHECK (length(trim(entry_public_id)) > 0),
    entry_kind TEXT NOT NULL CHECK (entry_kind IN ('kanji', 'radical', 'vocab')),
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

INSERT INTO study_session_cards_new (
    id,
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
    payload_json,
    status,
    attempt_count,
    wrong_count,
    last_outcome,
    last_overridden,
    last_attempt_key,
    last_answered_at,
    cleared_at
)
SELECT
    id,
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
    payload_json,
    status,
    attempt_count,
    wrong_count,
    last_outcome,
    last_overridden,
    last_attempt_key,
    last_answered_at,
    cleared_at
FROM study_session_cards;

DROP TABLE study_session_cards;
ALTER TABLE study_session_cards_new RENAME TO study_session_cards;

CREATE INDEX IF NOT EXISTS idx_study_session_cards_queue
    ON study_session_cards (session_id, user_id, status, queue_position ASC, id ASC);
CREATE INDEX IF NOT EXISTS idx_study_session_cards_session_public
    ON study_session_cards (session_id, user_id, public_id);
CREATE INDEX IF NOT EXISTS idx_study_session_cards_entry_id
    ON study_session_cards (entry_id) WHERE entry_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_study_session_cards_source_col
    ON study_session_cards (source_collection_id) WHERE source_collection_id IS NOT NULL;

COMMIT;
PRAGMA foreign_keys = ON;
PRAGMA foreign_key_check;
