# Structured Logging (`log/slog`)
> App-wide operational standard for *when* and *where* to log, *at what level*, *with which `snake_case` fields*, and *how* to keep logs debuggable without PII or duplicate noise.

**Read when:** Adding or reviewing any `slog` call across HTTP handlers/middleware, domain services, background jobs/ETL, SQLite/migration lifecycle, CLI subcommands, or startup/shutdown paths.

## Rules

- **Use `*Context` methods and configured format:** Emit logs using the configured logging format and level (`internal/config`, [config.md](./config.md)) via `*Context` methods exclusively; avoid non-context `slog.Info`/`Warn`/`Error`, `fmt.Print*`, or `log.Print*`, which drop correlation IDs and bypass structured output.
- **Propagate validated correlation IDs:** Propagate `request_id` at HTTP edges (e.g., `httpapi.EnsureContextLogger`) and `job_id` for background jobs/CLI runs. Allowlist client `X-Request-ID` headers against `[A-Za-z0-9_-]{1,64}` and generate a fresh ID otherwise so untrusted headers cannot inject forged or control-character values.
- **Pass typed attrs with static messages:** Pass typed `sloglint` attrs (`slog.String`, `slog.Int`, `slog.Duration`, `slog.Any("err", err)`) with static lowercase event names—never untyped key/value pairs, `fmt.Sprintf` interpolation, or raw CRLF/control bytes from untrusted input (keeps logs machine-parseable and prevents log injection).
- **Redact secrets across all formatters:** Implement value-receiver `LogValue()`, `String()`, and `GoString()` returning `"[REDACTED]"` on secret wrappers—relying on `LogValue()` alone is bypassed by `fmt.Errorf("%v", tok)`.
- **Rate-limit repetitive denials:** Bound unauthenticated auth, CSRF, and rate-limit `Warn` floods at the auth/HTTP boundary rather than emitting unbounded per-request `Warn` lines.

### Where to Log & Level Rubric

Handle-or-return applies to *errors*, not events or `Debug` traces—return wrapped errors upward and log once at the boundary ([errors.md](./errors.md)).

| Level | Emit when | Where | Never |
|---|---|---|---|
| `Debug` | Decision traces explaining *why* a branch was taken (item skipped/gated, cache/throttle hit, query/retry diagnostics), high-frequency per-item work, empty maintenance ticks | Inside services, schedulers, stores | Rely on ad-hoc temporary prints or silence all domain logic |
| `Info` | Startup summary (redacted config), migrations applied, shutdown drain, auth/role transitions, structural domain mutations, background job/ETL start, phase transitions, and completion with `count` and `duration_ms` | Where the action completes | Routine reads, `/healthz` polls, static assets, or empty maintenance ticks |
| `Warn` | Expected `401`/`403`/`429` denials (incl. CSRF `origin_mismatch` / `sec_fetch_site_rejected`, scope denials, OIDC state mismatch), recoverable item skips/retries, slow SQLite lock waits / `SQLITE_BUSY` retries, best-effort non-fatal failures | Auth/HTTP boundary or owning loop (rate-limit repetitive unauthenticated auth/CSRF/rate-limit floods) | Emit unbounded per-request `Warn` lines |
| `Error` | Unexpected DB/crypto/IO failures, violated invariants, failed jobs, unhandled `5xx` | Once at the HTTP, background-job, or CLI boundary | Log in a repo/service and also return the error upward |

### Canonical `snake_case` Field Vocabulary

| Group | Fields | Notes |
|---|---|---|
| Correlation & identity (zero PII) | `request_id`, `job_id`, `user_id`, `session_id`, `api_key_id`, `auth_method`, `provider` | `request_id` for HTTP, `job_id` for jobs/CLI; `session_id`/`api_key_id` are internal UUIDs—**distinct from `lookup_id`**. |
| Execution & batch/jobs | `component`, `operation`, `duration_ms`, `count`, `attempt` | `attempt` for retries; `count` for batch/job/migration rows. |
| HTTP (boundary only) | `route`, `method`, `status` | `route` is `r.Pattern` (e.g., `"/api/v1/collections/{id}"`) or `"<unmatched>"`, never raw URL/query. |
| Domain & failure | `resource_type`, `resource_id`, `reason`, `err` | `reason` is a stable short enum (e.g., `invalid_state`, `origin_mismatch`, `throttled`). |

**Never log:** `r.URL.RawQuery`, raw URLs, `lookup_id`, emails, passwords, cookies, OIDC codes, `state`, `sub`, SQL bind args, operator-supplied bootstrap secrets, or request tokens (e.g., setup, invite, reset tokens; only an auto-generated first-run bootstrap token may be printed once to startup stdout/stderr).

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
