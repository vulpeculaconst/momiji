-- +goose Up
CREATE TABLE IF NOT EXISTS job_runs (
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

CREATE INDEX IF NOT EXISTS idx_job_runs_type_started
    ON job_runs (job_type, started_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_job_runs_started
    ON job_runs (started_at DESC, id DESC);
CREATE UNIQUE INDEX IF NOT EXISTS idx_job_runs_single_running_per_type
    ON job_runs (job_type) WHERE status = 'running';

-- +goose Down
DROP TABLE IF EXISTS job_runs;
