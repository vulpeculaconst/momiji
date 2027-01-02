# Security Hardening
> Credential resolution, token formats, CSRF/cookies, password hashing, rate limiting, and strict CSP.

**Read when:** Editing auth middleware, credential/session flows, token/API-key generation, CSRF or cookie logic, password flows, rate limiters, security headers, or CSP.

## Rules

| Do | Don't |
|---|---|
| Enforce `len(r.Header.Values("Authorization")) <= 1` (`> 1` → `401`), checking `Authorization` strictly before cookies. | Fall back to cookies on invalid/revoked Bearer tokens or accept `X-API-Key`, query params, or body tokens. |
| Restrict cookie auth to `mmj_s_` (`client_kind=web`) and Bearer auth to `mmj_s_` (`client_kind=bearer`, used by mobile & CLI) or `mmj_k_` (API keys). | Accept `mmj_k_` in cookies, `mmj_s_` (`web`) as Bearer, or reuse `lookup_id` as `sessions.id`/`api_keys.id`. |
| Format tokens as `mmj_s_<lookup_id>.<secret>` / `mmj_k_<lookup_id>.<secret>` (≥ 256-bit `crypto/rand` secret). Store setup/invite/reset tokens hash-only and deliver once via SPA `#fragment`. | Store plaintext tokens, hash high-entropy tokens with Argon2id, or scan tables by digest. |
| Hash with domain-separated `sha256.New()` (`momiji:v1:<prefix>:`) and verify with `subtle.ConstantTimeCompare`. | Compare digests with `==`/`bytes.Equal` or map DB errors to `401` (only `ErrNotFound` → `401`). |
| Rotate sessions on login/privilege change; enforce idle, absolute `expires_at`, `revoked_at`, and `user.disabled_at`. | Reuse pre-auth session IDs or rely on a single idle-only expiration. |
| Apply `http.CrossOriginProtection` + normalized origin match against the configured public base URL and trusted origins (`internal/config`) + strict `mime.ParseMediaType("application/json")` on all unsafe cookie-auth routes and all unauthenticated/pre-auth state-changing or session-creating auth routes (incl. bodyless `POST`s and unknown/disabled OIDC slugs; e.g., login, OIDC start; live routes in `api/openapi.yaml`, [auth-authz.md](./auth-authz.md)). | Compare `Origin` to raw `Host` or unnormalized URLs with trailing `/`/path, add broad `AddInsecureBypassPattern`, or bypass CSRF before valid Bearer auth. |
| Default cookies to `__Host-momiji_session` and `__Host-momiji_oidc` (`HttpOnly; Path=/; SameSite=Lax; Secure`; `Path=/` satisfies `__Host-` and spans all `{provider}` callbacks); reuse one `__Host-momiji_oidc` browser-binding token across concurrent tabs (cap pending rows per binding) and clear on logout or last pending row. Clear session cookie with identical flags on logout. | Toggle `Secure` via `X-Forwarded-Proto`, accept both `__Host-` and plain cookie names, overwrite a single per-flow cookie across tabs, or mint unbounded per-flow cookie names. |
| Guard Argon2id (OWASP baseline) with password bounds (min **12** / max **128** on write; max **512** on login/current-password), PHC upper caps, dummy verify, CAS rehash, and bounded concurrency ([concurrency-lifecycle.md](./concurrency-lifecycle.md)). | Allow unbounded passwords/concurrency or skip dummy hash on unknown users. |
| Bucket rate limits with right-to-left `X-Forwarded-For` peeling configured trusted proxy CIDRs (`internal/config`), IPv6 `/64`, keyed `HMAC-SHA256` account keys, and fail-closed eviction. | Trust unconfigured forwarded headers, leak map memory, or omit unauthenticated, recovery, OIDC, or credential-issuance limits (see `api/openapi.yaml`). |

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

### CSRF & `CrossOriginProtection` Edge Cases
- `net/http.CrossOriginProtection` allows `GET`/`HEAD`/`OPTIONS`, allows requests missing **both** `Sec-Fetch-Site` and `Origin`, compares `Origin` against `r.Host` (not the configured public base URL), and rejects `Origin: null`.
- When `Origin` is present, compare against the exact normalized origin (`scheme://host[:port]`, no trailing `/` or path) of the configured public base URL and any validated trusted origins (`internal/config`), and enforce strict `mime.ParseMediaType(ct) == "application/json"` on all unsafe cookie-auth routes and all unauthenticated/pre-auth state-changing or session-creating auth routes (including bodyless `POST`s and unknown/disabled OIDC slugs; live routes in `api/openapi.yaml`).

### Argon2id & Rate-Limiting Invariants
- **Argon2id:** OWASP baseline (`m=64 MiB`, `t=1–3`, `p=1–4`, 32-byte key, 16-byte salt), enforce min **12** / max **128** bytes on write (all password-write endpoints, e.g., registration, password reset; see `api/openapi.yaml`) and max **512** bytes on login/current-password before hashing, enforce PHC `m`/`t`/`p` upper-bound caps on verify, compare with `subtle.ConstantTimeCompare`, precompute a startup dummy hash, rehash-on-login with CAS (`WHERE id = @id AND password_hash = @old_hash`), and gate calls behind a bounded semaphore returning `503` + `Retry-After` ([concurrency-lifecycle.md](./concurrency-lifecycle.md)).
- **Rate limits:** bounded/evicting `golang.org/x/time/rate` (fail-closed eviction when saturated) returning `429` + `Retry-After`; peel `X-Forwarded-For` right-to-left stopping at the first CIDR outside configured trusted proxies (`internal/config`); normalize IPv6 to `/64`; key accounts with server-secret `HMAC-SHA256`. Cover all unauthenticated/credential endpoints, password-change and recovery flows, token/API-key issuance, expensive/fan-out mutations (e.g., cloning, bulk enrollment), and per-provider OIDC start/callback routes (IP limits plus isolated per-provider buckets so flooding one IdP cannot starve others; live routes in `api/openapi.yaml`).

### Security Headers & Static CSP

| Surface | Header / Policy |
|---|---|
| HTML | `Content-Security-Policy: default-src 'self'; script-src 'self'; style-src 'self'; font-src 'self'; connect-src 'self'; manifest-src 'self'; worker-src 'self'; form-action 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'` (zero `'unsafe-inline'`/`'unsafe-eval'`/CDNs). |
| JSON API | `Content-Security-Policy: default-src 'none'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'`; CORS disabled by default. |
| All / Sensitive | `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`, `X-Frame-Options: DENY`, `Cross-Origin-Opener-Policy: same-origin`, `Cross-Origin-Resource-Policy: same-origin`, `Permissions-Policy: camera=(), microphone=(), geolocation=(), payment=(), usb=()`, `Cache-Control: no-store` on auth/private/error responses. |
| HTTPS only | `Strict-Transport-Security: max-age=31536000; includeSubDomains` emitted only when secure cookies are required (insecure-cookie override disabled). |

Layered configuration, `MOMIJI_*` env derivation, `*_FILE` secret handling, `SecretString`, and fail-closed startup guards live in [config.md](./config.md).

**See also:** [auth-authz.md](./auth-authz.md) · [config.md](./config.md) · [http-transport.md](./http-transport.md)
