# Backend Gotchas
> Unique Go and SQLite footguns plus a symptom index to canonical Momiji backend rules.

**Read when:** Reviewing subtle backend bugs or checking whether a failure matches a known Momiji hazard.

## Unique Footguns

| Footgun | Cause | Fix |
|---|---|---|
| Typed nil returned as `error` | `var err *MyError = nil; return err` carries a non-nil type descriptor, so `err != nil` evaluates true. | Return literal `nil` for absent errors when the return type is `error`. |
| Leaked connections or truncated slices | Skipping `defer rows.Close()` or `rows.Err()` after a `rows.Next()` loop. | Always `defer rows.Close()` and check `rows.Err()` after every `rows.Next()` loop. |
| Deferred cleanup piles up in loops | `defer` runs at function exit rather than per iteration, holding `defer rows.Close()` or `defer mu.Unlock()` inside a `for` loop. | Extract loop bodies into a helper before calling `defer`. |
| Timer leak in `select` loops | Calling `time.After(...)` inside long-running `select` loops retains timers until expiry. | Use `time.NewTimer` + `Stop` (modern Go handles channel drain cleanly on `Reset`). |

## Symptom Index

| Symptom | Cause → Fix | Canonical Home |
|---|---|---|
| `depguard` missed a `sqlcgen` import | Go `:=` type inference bypasses import-only checks → isolate under `internal/sqlite/internal/sqlcgen`. | [architecture-boundaries.md](./architecture-boundaries.md) |
| Unexpected `err != nil` with empty message | Typed nil error pointer returned as `error` → return literal `nil`. | Above |
| `SQLITE_BUSY` spikes on reads | Unthrottled `last_seen_at`, missing `rows.Close()`, or write tx spanning Argon2id/HTTP I/O → throttle writes, close rows, compute before `BeginTx`. | [sqlite-storage.md](./sqlite-storage.md) |
| Duplicate local accounts | `auth_identities` `NULL != NULL` in `UNIQUE` → make `issuer` `''` `NOT NULL`. | [auth-authz.md](./auth-authz.md) · [sqlite-storage.md](./sqlite-storage.md) |
| Orphaned OIDC rows after config rename | Keying OIDC on mutable config slug → key on `(provider='oidc', issuer, subject)`. | [oidc.md](./oidc.md) |
| Unbounded list query | Unvalidated `LIMIT -1` → validate `1 <= limit <= maxLimit` in Go before querying. | [sqlite-storage.md](./sqlite-storage.md) |
| OIDC handoff blocked only in browser | Cross-origin `<form method="POST">` `302` vs CSP `form-action 'self'` → use a `POST` start route (e.g., `POST /api/v1/auth/oidc/{provider}/start`). | [oidc.md](./oidc.md) |
| Second tab breaks first OIDC login or callback mixes up IdPs | Overwriting a single per-flow cookie or omitting `provider_id`/`?iss=` checks → reuse one `__Host-momiji_oidc` (`Path=/`) binding cookie across rows keyed by `state_hash` + `provider_id`. | [oidc.md](./oidc.md) · [security-hardening.md](./security-hardening.md) |
| External CDN asset or secret in `422` response | Huma `/docs` CDN enabled or `422` `ErrorDetail` value echo → disable `/docs` and strip raw values from `422` details. | [http-transport.md](./http-transport.md) |
| CSRF bypassed on invalid Bearer token | Invalid `Authorization` fell back to cookies → return `401` immediately. | [security-hardening.md](./security-hardening.md) |
| High-cardinality paths or OIDC `code`/`state` in logs | Logging `r.URL.Path`, raw unknown `{provider}`, or `r.URL.RawQuery` → log `r.Pattern` / `"<unmatched>"` only. | [logging.md](./logging.md) |
| Login bursts OOM, stall, or leak timers | Unbounded Argon2id, missing acquire timeout, or `time.After` in `select` loop → bound concurrency, add timeouts, use `time.NewTimer` + `Stop`. | [concurrency-lifecycle.md](./concurrency-lifecycle.md) |

**See also:** [architecture-boundaries.md](./architecture-boundaries.md) · [sqlite-storage.md](./sqlite-storage.md) · [BACKEND.md](../../../../docs/architecture/BACKEND.md)
