# Backend Gotchas
> Unique Go and SQLite footguns plus a symptom index to canonical Momiji backend rules.

**Read when:** Reviewing subtle backend bugs or checking whether a failure matches a known Momiji hazard.

## Unique Footguns

| Do | Don't |
|---|---|
| Return literal `nil` for absent errors when the return type is `error`. | Return a typed nil (`var err *MyError = nil; return err`), which evaluates to `err != nil`. |
| Always `defer rows.Close()` and check `rows.Err()` after every `rows.Next()` loop. | Skip either, leaking pooled connections or silently truncating slices. |
| Extract loop bodies into a helper before calling `defer`. | Put `defer rows.Close()` or `defer mu.Unlock()` inside a `for` loop (defers run at function exit). |
| Use `time.NewTimer` + `Stop` (modern Go handles channel drain cleanly on `Reset`). | Call `time.After(...)` inside long-running `select` loops (timer leak). |

## Symptom Index

| Symptom | Root Cause / Rule | Canonical Home |
|---|---|---|
| `depguard` missed a `sqlcgen` import | Go `:=` type inference bypasses import-only checks; isolate under `internal/sqlite/internal/sqlcgen` | [architecture-boundaries.md](./architecture-boundaries.md) |
| Unexpected `err != nil` with empty message | Typed nil error pointer returned as `error` | Above |
| `SQLITE_BUSY` spikes on reads | Unthrottled `last_seen_at`, missing `rows.Close()`, or write tx spanning Argon2id/HTTP I/O | [sqlite-storage.md](./sqlite-storage.md) |
| Duplicate local accounts, orphaned OIDC rows, or unbounded list query | `auth_identities` `NULL != NULL` (`issuer` must be `''` `NOT NULL`), keying OIDC on mutable config slug instead of `(provider='oidc', issuer, subject)`, or unvalidated `LIMIT -1` | [auth-authz.md](./auth-authz.md) · [sqlite-storage.md](./sqlite-storage.md) |
| OIDC handoff blocked only in browser | Cross-origin `<form method="POST">` `302` vs CSP `form-action 'self'`; use a `POST` start route (e.g., `POST /api/v1/auth/oidc/{provider}/start`) | [auth-authz.md](./auth-authz.md) |
| Second tab breaks first OIDC login or callback mixes up IdPs | Overwriting a single per-flow cookie or omitting `provider_id`/`?iss=` checks; reuse one `__Host-momiji_oidc` (`Path=/`) binding cookie across rows keyed by `state_hash` + `provider_id` | [auth-authz.md](./auth-authz.md) · [security-hardening.md](./security-hardening.md) |
| External CDN asset or secret in `422` response | Huma `/docs` CDN enabled or `422` `ErrorDetail` value echo | [http-transport.md](./http-transport.md) |
| CSRF bypassed on invalid Bearer token | Invalid `Authorization` fell back to cookies instead of returning `401` | [security-hardening.md](./security-hardening.md) |
| High-cardinality paths or OIDC `code`/`state` in logs | Logging `r.URL.Path`, raw unknown `{provider}`, or `r.URL.RawQuery` instead of `r.Pattern` / `"<unmatched>"` | [logging.md](./logging.md) |
| Login bursts OOM, stall, or leak timers | Unbounded Argon2id, missing acquire timeout, or `time.After` in `select` loop | [concurrency-lifecycle.md](./concurrency-lifecycle.md) |

**See also:** [architecture-boundaries.md](./architecture-boundaries.md) · [sqlite-storage.md](./sqlite-storage.md) · [BACKEND.md](../../../../docs/architecture/BACKEND.md)
