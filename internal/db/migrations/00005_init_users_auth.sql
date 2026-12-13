-- +goose Up
CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY,
    public_id TEXT NOT NULL UNIQUE CHECK (length(trim(public_id)) > 0 AND public_id = trim(public_id)),
    username TEXT NOT NULL CHECK (length(trim(username)) BETWEEN 1 AND 64 AND username = trim(username) AND instr(username, '@') = 0),
    username_norm TEXT NOT NULL UNIQUE CHECK (length(trim(username_norm)) BETWEEN 1 AND 64 AND username_norm = lower(trim(username_norm)) AND instr(username_norm, '@') = 0),
    email TEXT CHECK (email IS NULL OR (length(trim(email)) BETWEEN 3 AND 254 AND email = trim(email))),
    email_norm TEXT CHECK (email_norm IS NULL OR (length(trim(email_norm)) BETWEEN 3 AND 254 AND email_norm = lower(trim(email_norm)))),
    email_verified_at INTEGER,
    display_name TEXT NOT NULL DEFAULT '' CHECK (length(display_name) <= 120 AND display_name = trim(display_name)),
    global_role TEXT NOT NULL DEFAULT 'user' CHECK (global_role IN ('user', 'curator', 'admin')),
    password_hash TEXT CHECK (password_hash IS NULL OR (length(trim(password_hash)) BETWEEN 1 AND 512)),
    password_updated_at INTEGER,
    must_change_password INTEGER NOT NULL DEFAULT 0 CHECK (must_change_password IN (0, 1)),
    disabled_at INTEGER,
    last_login_at INTEGER,
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    updated_at INTEGER NOT NULL DEFAULT (unixepoch()),
    CHECK ((email IS NULL AND email_norm IS NULL) OR (email IS NOT NULL AND email_norm IS NOT NULL))
) STRICT;

CREATE UNIQUE INDEX IF NOT EXISTS idx_users_email_norm
    ON users (email_norm) WHERE email_norm IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_users_global_role_active
    ON users (global_role, id) WHERE disabled_at IS NULL;

CREATE TABLE IF NOT EXISTS sessions (
    id INTEGER PRIMARY KEY,
    public_id TEXT NOT NULL UNIQUE CHECK (length(trim(public_id)) > 0 AND public_id = trim(public_id)),
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash BLOB NOT NULL UNIQUE CHECK (length(token_hash) = 32),
    kind TEXT NOT NULL CHECK (kind IN ('web', 'bearer')),
    auth_method TEXT NOT NULL CHECK (auth_method IN ('password', 'oidc', 'passkey', 'setup', 'invite')),
    label TEXT NOT NULL DEFAULT '' CHECK (length(label) <= 200),
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    last_seen_at INTEGER NOT NULL DEFAULT (unixepoch()),
    idle_expires_at INTEGER NOT NULL CHECK (idle_expires_at >= created_at),
    expires_at INTEGER NOT NULL CHECK (expires_at >= idle_expires_at)
) STRICT;

CREATE INDEX IF NOT EXISTS idx_sessions_user_last_seen
    ON sessions (user_id, last_seen_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_sessions_expires_at
    ON sessions (expires_at);
CREATE INDEX IF NOT EXISTS idx_sessions_idle_expires_at
    ON sessions (idle_expires_at);

CREATE TABLE IF NOT EXISTS registration_invites (
    id INTEGER PRIMARY KEY,
    public_id TEXT NOT NULL UNIQUE CHECK (length(trim(public_id)) > 0 AND public_id = trim(public_id)),
    token_hash BLOB NOT NULL UNIQUE CHECK (length(token_hash) = 32),
    granted_role TEXT NOT NULL DEFAULT 'user' CHECK (granted_role IN ('user', 'curator')),
    note TEXT NOT NULL DEFAULT '' CHECK (length(note) <= 500),
    max_uses INTEGER CHECK (max_uses IS NULL OR max_uses >= 1),
    use_count INTEGER NOT NULL DEFAULT 0 CHECK (use_count >= 0 AND (max_uses IS NULL OR use_count <= max_uses)),
    expires_at INTEGER CHECK (expires_at IS NULL OR expires_at > created_at),
    created_by_user_id INTEGER REFERENCES users(id) ON DELETE SET NULL,
    revoked_at INTEGER,
    revoked_by_user_id INTEGER REFERENCES users(id) ON DELETE SET NULL,
    created_at INTEGER NOT NULL DEFAULT (unixepoch())
) STRICT;

CREATE INDEX IF NOT EXISTS idx_registration_invites_created
    ON registration_invites (created_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_registration_invites_active_exp
    ON registration_invites (expires_at) WHERE revoked_at IS NULL;

CREATE TABLE IF NOT EXISTS password_reset_tokens (
    id INTEGER PRIMARY KEY,
    public_id TEXT NOT NULL UNIQUE CHECK (length(trim(public_id)) > 0 AND public_id = trim(public_id)),
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash BLOB NOT NULL UNIQUE CHECK (length(token_hash) = 32),
    source TEXT NOT NULL CHECK (source IN ('admin_ui', 'cli', 'self_service')),
    created_by_user_id INTEGER REFERENCES users(id) ON DELETE SET NULL,
    expires_at INTEGER NOT NULL CHECK (expires_at > created_at),
    used_at INTEGER,
    revoked_at INTEGER,
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    CHECK (NOT (used_at IS NOT NULL AND revoked_at IS NOT NULL))
) STRICT;

CREATE INDEX IF NOT EXISTS idx_password_reset_tokens_user_active
    ON password_reset_tokens (user_id, expires_at) WHERE used_at IS NULL AND revoked_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_password_reset_tokens_expires
    ON password_reset_tokens (expires_at);

CREATE TABLE IF NOT EXISTS user_identities (
    id INTEGER PRIMARY KEY,
    public_id TEXT NOT NULL UNIQUE CHECK (length(trim(public_id)) > 0 AND public_id = trim(public_id)),
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    provider TEXT NOT NULL CHECK (length(trim(provider)) > 0 AND provider = trim(provider)),
    issuer TEXT NOT NULL CHECK (length(trim(issuer)) > 0 AND issuer = trim(issuer)),
    subject TEXT NOT NULL CHECK (length(trim(subject)) > 0 AND subject = trim(subject)),
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    last_used_at INTEGER,
    UNIQUE (issuer, subject),
    UNIQUE (user_id, issuer)
) STRICT;

CREATE INDEX IF NOT EXISTS idx_user_identities_user_id
    ON user_identities (user_id);

CREATE TABLE IF NOT EXISTS webauthn_credentials (
    id INTEGER PRIMARY KEY,
    public_id TEXT NOT NULL UNIQUE CHECK (length(trim(public_id)) > 0 AND public_id = trim(public_id)),
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    credential_id BLOB NOT NULL UNIQUE CHECK (length(credential_id) > 0),
    public_key BLOB NOT NULL CHECK (length(public_key) > 0),
    attestation_type TEXT NOT NULL DEFAULT 'none',
    aaguid BLOB NOT NULL DEFAULT X'' CHECK (length(aaguid) IN (0, 16)),
    sign_count INTEGER NOT NULL DEFAULT 0 CHECK (sign_count >= 0),
    backup_eligible INTEGER NOT NULL DEFAULT 0 CHECK (backup_eligible IN (0, 1)),
    backup_state INTEGER NOT NULL DEFAULT 0 CHECK (backup_state IN (0, 1)),
    transports_json TEXT NOT NULL DEFAULT '[]',
    label TEXT NOT NULL DEFAULT '' CHECK (length(label) <= 200),
    created_at INTEGER NOT NULL DEFAULT (unixepoch()),
    last_used_at INTEGER
) STRICT;

CREATE INDEX IF NOT EXISTS idx_webauthn_credentials_user_id
    ON webauthn_credentials (user_id);

ALTER TABLE job_runs ADD COLUMN owner_user_id INTEGER REFERENCES users(id) ON DELETE CASCADE;

DROP INDEX IF EXISTS idx_job_runs_single_running_per_type;
CREATE UNIQUE INDEX IF NOT EXISTS idx_job_runs_single_running_system_type
    ON job_runs (job_type) WHERE status = 'running' AND owner_user_id IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS idx_job_runs_single_running_user_type
    ON job_runs (owner_user_id, job_type) WHERE status = 'running' AND owner_user_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_job_runs_owner_started
    ON job_runs (owner_user_id, started_at DESC, id DESC) WHERE owner_user_id IS NOT NULL;

-- +goose Down
DROP INDEX IF EXISTS idx_job_runs_owner_started;
DROP INDEX IF EXISTS idx_job_runs_single_running_user_type;
DROP INDEX IF EXISTS idx_job_runs_single_running_system_type;
DROP INDEX IF EXISTS idx_job_runs_started;
DROP INDEX IF EXISTS idx_job_runs_type_started;

CREATE TABLE job_runs_old (
    id INTEGER PRIMARY KEY,
    public_id TEXT NOT NULL UNIQUE CHECK (length(trim(public_id)) > 0 AND public_id = trim(public_id)),
    job_type TEXT NOT NULL CHECK (length(trim(job_type)) > 0 AND job_type = trim(job_type)),
    trigger TEXT NOT NULL CHECK (trigger IN ('cli', 'api', 'startup', 'schedule')),
    status TEXT NOT NULL CHECK (status IN ('running', 'succeeded', 'failed', 'canceled')),
    progress_stage TEXT NOT NULL DEFAULT '',
    progress_current INTEGER NOT NULL DEFAULT 0 CHECK (progress_current >= 0),
    progress_total INTEGER NOT NULL DEFAULT 0 CHECK (progress_total >= 0),
    params_json TEXT NOT NULL DEFAULT '{}',
    result_json TEXT NOT NULL DEFAULT '{}',
    error_message TEXT NOT NULL DEFAULT '',
    started_at INTEGER NOT NULL DEFAULT (unixepoch()),
    finished_at INTEGER
) STRICT;

INSERT INTO job_runs_old (
    id, public_id, job_type, trigger, status, progress_stage, progress_current,
    progress_total, params_json, result_json, error_message, started_at, finished_at
)
SELECT
    id, public_id, job_type, trigger, status, progress_stage, progress_current,
    progress_total, params_json, result_json, error_message, started_at, finished_at
FROM job_runs
WHERE owner_user_id IS NULL;

DROP TABLE job_runs;
ALTER TABLE job_runs_old RENAME TO job_runs;

CREATE INDEX IF NOT EXISTS idx_job_runs_type_started
    ON job_runs (job_type, started_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_job_runs_started
    ON job_runs (started_at DESC, id DESC);
CREATE UNIQUE INDEX IF NOT EXISTS idx_job_runs_single_running_per_type
    ON job_runs (job_type) WHERE status = 'running';

DROP TABLE IF EXISTS webauthn_credentials;
DROP TABLE IF EXISTS user_identities;
DROP TABLE IF EXISTS password_reset_tokens;
DROP TABLE IF EXISTS registration_invites;
DROP TABLE IF EXISTS sessions;
DROP TABLE IF EXISTS users;
