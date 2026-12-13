-- name: CreateJobRun :one
INSERT INTO job_runs (
    public_id,
    job_type,
    trigger,
    status,
    progress_stage,
    progress_current,
    progress_total,
    params_json,
    owner_user_id
)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
RETURNING id, public_id, job_type, trigger, status, progress_stage, progress_current, progress_total, params_json, result_json, error_message, started_at, finished_at, owner_user_id;

-- name: UpdateJobProgress :execrows
UPDATE job_runs
SET
    progress_stage = ?,
    progress_current = ?,
    progress_total = ?
WHERE id = ? AND status = 'running';

-- name: UpdateJobProgressByPublicID :execrows
UPDATE job_runs
SET
    progress_stage = ?,
    progress_current = ?,
    progress_total = ?
WHERE public_id = ? AND status = 'running';

-- name: CompleteJobRun :execrows
UPDATE job_runs
SET
    status = ?,
    result_json = ?,
    error_message = ?,
    progress_stage = ?,
    progress_current = ?,
    progress_total = ?,
    finished_at = unixepoch()
WHERE id = ? AND status = 'running';

-- name: CompleteJobRunByPublicID :execrows
UPDATE job_runs
SET
    status = ?,
    result_json = ?,
    error_message = ?,
    progress_stage = ?,
    progress_current = ?,
    progress_total = ?,
    finished_at = unixepoch()
WHERE public_id = ? AND status = 'running';

-- name: FailStaleRunningJobRuns :execrows
UPDATE job_runs
SET
    status = 'failed',
    error_message = ?,
    finished_at = unixepoch()
WHERE status = 'running';

-- name: GetJobRunByPublicID :one
SELECT id, public_id, job_type, trigger, status, progress_stage, progress_current, progress_total, params_json, result_json, error_message, started_at, finished_at, owner_user_id
FROM job_runs
WHERE public_id = ?;

-- name: ListAllJobRuns :many
SELECT id, public_id, job_type, trigger, status, progress_stage, progress_current, progress_total, params_json, result_json, error_message, started_at, finished_at, owner_user_id
FROM job_runs
WHERE
    (CAST(sqlc.narg('job_type') AS TEXT) IS NULL OR job_type = CAST(sqlc.narg('job_type') AS TEXT))
    AND (CAST(sqlc.narg('status') AS TEXT) IS NULL OR status = CAST(sqlc.narg('status') AS TEXT))
ORDER BY started_at DESC, id DESC
LIMIT CAST(sqlc.arg('limit') AS INTEGER);

-- name: CountAllJobRuns :one
SELECT COUNT(*) AS total
FROM job_runs
WHERE
    (CAST(sqlc.narg('job_type') AS TEXT) IS NULL OR job_type = CAST(sqlc.narg('job_type') AS TEXT))
    AND (CAST(sqlc.narg('status') AS TEXT) IS NULL OR status = CAST(sqlc.narg('status') AS TEXT));

-- name: ListJobRunsByOwner :many
SELECT id, public_id, job_type, trigger, status, progress_stage, progress_current, progress_total, params_json, result_json, error_message, started_at, finished_at, owner_user_id
FROM job_runs
WHERE
    owner_user_id = ?
    AND (CAST(sqlc.narg('job_type') AS TEXT) IS NULL OR job_type = CAST(sqlc.narg('job_type') AS TEXT))
    AND (CAST(sqlc.narg('status') AS TEXT) IS NULL OR status = CAST(sqlc.narg('status') AS TEXT))
ORDER BY started_at DESC, id DESC
LIMIT CAST(sqlc.arg('limit') AS INTEGER);

-- name: CountJobRunsByOwner :one
SELECT COUNT(*) AS total
FROM job_runs
WHERE
    owner_user_id = ?
    AND (CAST(sqlc.narg('job_type') AS TEXT) IS NULL OR job_type = CAST(sqlc.narg('job_type') AS TEXT))
    AND (CAST(sqlc.narg('status') AS TEXT) IS NULL OR status = CAST(sqlc.narg('status') AS TEXT));
