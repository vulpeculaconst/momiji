# Security Hardening
> Credential resolution, token formats, CSRF/cookies, password hashing, rate limiting, and strict CSP.

**Read when:** Editing auth middleware, credential/session flows, token/API-key generation, CSRF or cookie logic, password flows, rate limiters, security headers, or CSP.

## Rules

- **Single-header precedence:** Enforce `len(r.Header.Values("Authorization")) <= 1` (`> 1` → `401`) and check `Authorization` strictly before cookies (never fall back to cookies on invalid/revoked Bearer tokens, and never accept `X-API-Key`, query params, or body tokens).
- **Constant-time digest checks:** Verify token digests with `subtle.ConstantTimeCompare` (not `==` or `bytes.Equal`).
- **Domain-separated token hashing:** Hash high-entropy tokens with domain-separated `sha256.New()` (`momiji:v1:<prefix>:`) and look up by `lookup_id` (never hash high-entropy tokens with Argon2id, store plaintext tokens, or scan tables by digest).
- **Normalized `Origin` checks:** Compare `Origin` against the exact normalized configured public base URL and trusted origins (`internal/config`) — not raw `Host` or URLs with trailing `/` or path — and never add broad `AddInsecureBypassPattern` or bypass CSRF before valid Bearer auth.
- **Static secure cookies:** Drive secure-cookie mode and the `__Host-` prefix from static config (never toggle `Secure` via `X-Forwarded-Proto`, accept both `__Host-` and plain cookie names, or mint unbounded per-flow cookie names).
- **Accurate auth error status:** Return `401` only for `ErrNotFound` or failed credential checks; propagate DB errors as `500`/`503` (never map DB failures to `401`).

### Credential Matrix

| Prefix | Transport | `client_kind` | Storage / Digest |
|---|---|---|---|
| `mmj_s_<lookup_id>.<secret>` | Cookie (`__Host-momiji_session`) | `web` | `lookup_id` (≠ `sessions.id`) + `sha256("momiji:v1:mmj_s:" \|\| secret)`; ≥ 256-bit `crypto/rand` secret; reject as Bearer |
| `mmj_s_<lookup_id>.<secret>` | `Authorization: Bearer` | `bearer` (mobile & CLI) | `lookup_id` (≠ `sessions.id`) + `sha256("momiji:v1:mmj_s:" \|\| secret)`; ≥ 256-bit `crypto/rand` secret; reject in cookies |
| `mmj_k_<lookup_id>.<secret>` | `Authorization: Bearer` | API key (non-interactive) | `lookup_id` (≠ `api_keys.id`) + `sha256("momiji:v1:mmj_k:" \|\| secret)`; ≥ 256-bit `crypto/rand` secret; reject in cookies |
| Setup / invite / reset token | Delivered once via SPA `#fragment` | One-time link | Hash-only storage; never plaintext |

### Token & Session Verification Flow

```go
// expectedPrefix is "mmj_s" (sessions) or "mmj_k" (API keys); lookup_id != row primary key id.
prefix, lookupID, secret, ok := splitPrefixedToken(raw)
if !ok || prefix != expectedPrefix {
	return authz.ErrUnauthenticated
}
rec, err := s.repo.LookupByID(ctx, lookupID)
if errors.Is(err, ErrNotFound) {
	return authz.ErrUnauthenticated
}
if err != nil {
	return err // propagate DB failures as 500/503, never mask as 401
}
if rec.RevokedAt != nil || rec.UserDisabledAt != nil || rec.ClientKind != expectedClientKind ||
	now.After(rec.ExpiresAt) || now.After(rec.LastSeenAt.Add(idleTTL)) {
	return authz.ErrUnauthenticated
}
h := sha256.New()
h.Write([]byte("momiji:v1:" + expectedPrefix + ":"))
h.Write(secret)
if subtle.ConstantTimeCompare(h.Sum(nil), rec.Digest) != 1 {
	return authz.ErrUnauthenticated
}
```

### Security Parameters & Controls

| Control | Bounds / Rule | On Failure |
|---|---|---|
| **Session lifecycle** | Rotate session IDs on login/privilege change (never reuse pre-auth IDs); enforce idle, absolute `expires_at`, `revoked_at`, and `user.disabled_at` (never idle-only). | `401` |
| **Cookies** | Default `__Host-momiji_session` and `__Host-momiji_oidc` (`HttpOnly; Path=/; SameSite=Lax; Secure`; `Path=/` satisfies `__Host-` and spans all `{provider}` callbacks). Reuse one `__Host-momiji_oidc` browser-binding token across concurrent tabs (cap pending rows per binding; never overwrite a single per-flow cookie across tabs); clear on logout or last pending row. Clear session cookie with identical flags on logout. | Reject mismatched cookie |
| **CSRF & Origin** | `http.CrossOriginProtection` (allows `GET`/`HEAD`/`OPTIONS`, allows requests missing both `Sec-Fetch-Site` and `Origin`, compares `Origin` against `r.Host` rather than public base URL, rejects `Origin: null`) + exact normalized origin match (`scheme://host[:port]`, no trailing `/` or path) against configured public base URL and validated trusted origins (`internal/config`) + strict `mime.ParseMediaType(ct) == "application/json"` on all unsafe cookie-auth routes and all unauthenticated/pre-auth state-changing or session-creating auth routes (incl. bodyless `POST`s and unknown/disabled OIDC slugs; live routes in `api/openapi.yaml`, [auth-authz.md](./auth-authz.md)). | `403` / `415` |
| **Argon2id & passwords** | OWASP baseline (`m=64 MiB`, `t=1–3`, `p=1–4`, 32-byte key, 16-byte salt). Password bounds: min **12** / max **128** bytes on write (all password-write endpoints, e.g., registration, password reset; `api/openapi.yaml`); max **512** bytes on login/current-password before hashing. Enforce PHC `m`/`t`/`p` upper-bound caps on verify; `subtle.ConstantTimeCompare`; precomputed startup dummy hash for unknown users; CAS rehash-on-login (`WHERE id = @id AND password_hash = @old_hash`); bounded semaphore ([concurrency-lifecycle.md](./concurrency-lifecycle.md)). | Validation error / `503` + `Retry-After` on saturation |
| **Rate limits** | Bounded/evicting `golang.org/x/time/rate` (fail-closed eviction when saturated; never leak map memory). Peel `X-Forwarded-For` right-to-left stopping at the first CIDR outside configured trusted proxies (`internal/config`; never trust unconfigured headers). Normalize IPv6 to `/64`; key accounts with server-secret `HMAC-SHA256`. Cover all unauthenticated/credential endpoints, password-change and recovery flows, token/API-key issuance, expensive/fan-out mutations (e.g., cloning, bulk enrollment), and per-provider OIDC start/callback routes (IP limits + isolated per-provider buckets so flooding one IdP cannot starve others; live routes in `api/openapi.yaml`). | `429` + `Retry-After` |

### Security Headers & Static CSP

| Surface | Header / Policy |
|---|---|
| HTML | `Content-Security-Policy: default-src 'self'; script-src 'self'; style-src 'self'; font-src 'self'; connect-src 'self'; manifest-src 'self'; worker-src 'self'; form-action 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'` (zero `'unsafe-inline'`/`'unsafe-eval'`/CDNs). |
| JSON API | `Content-Security-Policy: default-src 'none'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'`; CORS disabled by default. |
| All / Sensitive | `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`, `X-Frame-Options: DENY`, `Cross-Origin-Opener-Policy: same-origin`, `Cross-Origin-Resource-Policy: same-origin`, `Permissions-Policy: camera=(), microphone=(), geolocation=(), payment=(), usb=()`, `Cache-Control: no-store` on auth/private/error responses. |
| HTTPS only | `Strict-Transport-Security: max-age=31536000; includeSubDomains` emitted only when secure cookies are required (insecure-cookie override disabled). |

Layered configuration, `MOMIJI_*` env derivation, `*_FILE` secret handling, `SecretString`, and fail-closed startup guards live in [config.md](./config.md).

**See also:** [auth-authz.md](./auth-authz.md) · [config.md](./config.md) · [http-transport.md](./http-transport.md)
