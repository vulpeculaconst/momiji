# Structured Logging (`log/slog`)
> App-wide operational standard for *when* and *where* to log, *at what level*, *with which `snake_case` fields*, and *how* to keep logs debuggable without PII or duplicate noise.

**Read when:** Adding or reviewing any `slog` call across HTTP handlers/middleware, domain services, background jobs/ETL, SQLite/migration lifecycle, CLI subcommands, or startup/shutdown paths.

## Rules

| Do | Don't |
|---|---|
| Use the configured logging format and level (`internal/config`, [config.md](./config.md)) and `*Context` methods exclusively. | Call non-context `slog.Info`/`Warn`/`Error`, `fmt.Print*`, or `log.Print*`. |
| Propagate correlation IDs via context: `request_id` at HTTP edges (e.g., `httpapi.EnsureContextLogger`) and `job_id` for background jobs/CLI runs. | Trust arbitrary client `X-Request-ID` headers without allowlisting `[A-Za-z0-9_-]{1,64}` (else generate fresh). |
| Pass typed `sloglint` attrs (`slog.String`, `slog.Int`, `slog.Duration`, `slog.Any("err", err)`) with static lowercase event names. | Use untyped key/value pairs, `fmt.Sprintf` interpolation, or raw CRLF/control bytes from untrusted input. |
| Emit `Debug` decision traces inside services/schedulers/stores for non-obvious branches so enabling `debug` makes bugs immediately diagnosable. | Rely on ad-hoc temporary prints or silence all domain logic (handle-or-return applies to *errors*, not events or `Debug` traces). |
| Log route patterns (`r.Pattern`, e.g., `"/api/v1/collections/{id}"`, or `"<unmatched>"`) and opaque IDs (`session_id`/`api_key_id`, distinct from `lookup_id`). | Log `r.URL.RawQuery`, raw URLs, `lookup_id`, emails, passwords, cookies, OIDC codes, `state`, `sub`, SQL bind args, operator-supplied bootstrap secrets, or request tokens (e.g., setup, invite, reset tokens; only an auto-generated first-run bootstrap token may be printed once to startup stdout/stderr). |
| Rate-limit repetitive unauthenticated `Warn` logs (auth/CSRF/rate-limit floods). | Emit unbounded per-request `Warn` lines or spam `Info` with routine reads, `/healthz` polls, static assets, or empty maintenance ticks. |
| Implement value-receiver `LogValue()`, `String()`, and `GoString()` returning `"[REDACTED]"` on secret wrappers. | Rely on `LogValue()` alone (`fmt.Errorf("%v", tok)` bypasses `LogValuer`). |

### Where to Log & Level Rubric
- **Errors (handle-or-return):** return wrapped errors upward; log once at the HTTP, background-job, or CLI boundary ([errors.md](./errors.md)).
- **`Debug` (inside services, schedulers, stores):** decision traces explaining *why* a branch was taken (e.g., item skipped/gated, cache/throttle hit, query/retry diagnostics), high-frequency per-item work, and empty maintenance ticks.
- **`Info` (where the action completes):** startup summary (redacted config), migrations applied, shutdown drain, auth/role transitions, structural domain mutations, and background job/ETL start, phase transitions, and completion with `count` and `duration_ms`. **Never** routine reads, `/healthz`, or static assets.
- **`Warn` (recoverable / degraded / security signals):** expected `401`/`403`/`429` denials (incl. CSRF `origin_mismatch` / `sec_fetch_site_rejected`, scope denials, OIDC state mismatch; rate-limit unauth floods), recoverable item skips/retries, slow SQLite lock waits / `SQLITE_BUSY` retries, and best-effort non-fatal failures.
- **`Error` (boundary once):** unexpected DB/crypto/IO failures, violated invariants, failed jobs, and unhandled `5xx`.

### Canonical `snake_case` Field Vocabulary

| Group | Fields | Notes |
|---|---|---|
| Correlation & identity (zero PII) | `request_id`, `job_id`, `user_id`, `session_id`, `api_key_id`, `auth_method`, `provider` | `request_id` for HTTP, `job_id` for jobs/CLI; `session_id`/`api_key_id` are internal UUIDs—**distinct from `lookup_id`**. |
| Execution & batch/jobs | `component`, `operation`, `duration_ms`, `count`, `attempt` | `attempt` for retries; `count` for batch/job/migration rows. |
| HTTP (boundary only) | `route`, `method`, `status` | `route` is `r.Pattern` or `"<unmatched>"`, never raw URL/query. |
| Domain & failure | `resource_type`, `resource_id`, `reason`, `err` | `reason` is a stable short enum (e.g., `invalid_state`, `origin_mismatch`, `throttled`). |

### Canonical Secret Wrapper & Event Examples

```go
type RedactedToken string

// Value receivers prevent fmt.Errorf("%v") or slog.Any from leaking the secret.
func (RedactedToken) LogValue() slog.Value { return slog.StringValue("[REDACTED]") }
func (RedactedToken) String() string       { return "[REDACTED]" }
func (RedactedToken) GoString() string     { return "[REDACTED]" }

// Domain decision trace (Debug), job/batch phase (Info), and boundary error (Error):
slog.DebugContext(ctx, "candidate skipped", slog.String("component", "srs"), slog.String("operation", "select_lessons"), slog.String("resource_id", itemID), slog.String("reason", "prereq_locked"))
slog.InfoContext(ctx, "job phase completed", slog.String("component", "jobs"), slog.String("job_id", jobID), slog.String("operation", "import_batch"), slog.Int("count", n), slog.Int64("duration_ms", elapsed.Milliseconds()))
slog.ErrorContext(ctx, "request failed", slog.String("component", "httpapi"), slog.String("operation", "rotate_session"), slog.String("route", routePattern), slog.String("method", r.Method), slog.String("session_id", sessionID), slog.Any("err", err))
```

**See also:** [errors.md](./errors.md) · [security-hardening.md](./security-hardening.md) · [BACKEND.md](../../../../docs/architecture/BACKEND.md)
