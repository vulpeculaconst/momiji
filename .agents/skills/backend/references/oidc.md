# Multi-Provider OIDC
> **Status: Pre-implementation protocol baseline.** Security and protocol invariants below are locked by OAuth2/OIDC standards; product/UX choices (JIT provisioning vs invite/link-only, passwordless accounts, exact route/config shapes, mobile callback UX) remain open until the OIDC design slice.

**Read when:** Designing, implementing, or reviewing `internal/oidc`, multi-provider OIDC endpoints, or OIDC linking/mobile flows.

## Provider & Registry Rules

- **Interface & registry:** Expose a small consumer-owned `auth.ExternalIdentityProvider` interface implemented per configured provider by `internal/oidc` (`coreos/go-oidc/v3` + `golang.org/x/oauth2`), injected into `auth.Service` via a static immutable registry keyed by validated provider ID (live route paths in `api/openapi.yaml`; handshake schema and atomic consumption queries in `internal/sqlite/migrations/` and `internal/sqlite/queries/`).
- **Slug validation:** Validate slugs against `^[a-z0-9][a-z0-9-]{0,31}$` (`"providers"` reserved; lowercase exact match only) at startup and per request. Unknown, malformed, or disabled `{provider}` returns `404` (`APIError`).
- **Startup fail-fast:** Refuse startup on invalid/duplicate slug, empty `displayName`, missing credentials, non-`https://` issuer (or userinfo/query/fragment), or duplicate/ambiguous issuer (lowercase scheme/host with trailing `/` trimmed for uniqueness; exact string compare at runtime).
- **No raw slug interpolation:** Never build outbound URLs, SQL identifiers, or log labels from raw `{provider}`.
- **Public discovery hygiene:** Optional public discovery endpoint (e.g., `GET /api/v1/auth/oidc/providers`, public tier, `Cache-Control: no-store`) returns only each enabled provider's opaque ID and `displayName` (`[]` when none enabled; disabled omitted; zero `client_id`, secrets, `issuer`, endpoints, or upstream status/errors).

## Protocol Pipeline (Start → Callback → Link)

1. **Validate slug & config:** Match `{provider}` against the slug regex and look up the enabled provider in the immutable registry; fail with `404` (`APIError`) on unknown, malformed, reserved, or disabled slugs.
2. **CSRF-protected `POST` start:** Initiate via a CSRF-protected `POST` start route (e.g., `POST /api/v1/auth/oidc/{provider}/start`; avoids CSP `form-action 'self'`, bans `Idempotency-Key`), using `response_mode=query`, PKCE `S256`, and a unique per-provider `redirect_uri` built from the configured public base URL (`internal/config`) + validated provider ID (sent on both authorize and token requests).
3. **Persist handshake state server-side:** Store validated provider ID, pinned issuer, hashed state, nonce, PKCE verifier, browser-binding hash, and purpose (login vs link).
4. **Callback param & RFC 9207 `iss` checks:** On the callback route (e.g., `GET /api/v1/auth/oidc/{provider}/callback`), reject duplicate `code`/`state`/`iss`; match `iss` exact byte-for-byte when present (and require it when discovery advertises `authorization_response_iss_parameter_supported: true`); assert stored handshake provider ID and pinned issuer match the route provider before token exchange.
5. **Pre-discovery handshake check:** Confirm a matching unexpired handshake exists before triggering cold discovery on `/callback`.
6. **Atomic pre-exchange consume:** Atomically consume the unexpired handshake matching hashed state, binding hash, and provider ID **before** token exchange; return one fixed error enum on mismatch (log specific reason at `Warn` with validated provider ID only).
7. **Token exchange & strict claim/alg verification:** Pin static issuers; set `SupportedSigningAlgs` to `RS256`/`ES256`/`EdDSA` (never `none`/`HS*`); verify `iss`, `aud`, `azp`, `exp`, `iat`, `nbf`, `nonce`, and `sub`—never skip checks. Map callback errors to fixed enums (never reflect `error_description`).
8. **Login or step-up link:** Re-verify active session and enabled user on callback before issuing a session or completing a link.

## Linking, Isolation & Redirect Invariants

- **No auto-link by email:** Never match or link an OIDC identity to an existing account by email address.
- **Step-up link binding:** Link flows bind the authenticated user, active session, target provider, and link purpose with step-up (`auth_time` ≤ 5–10 min or re-auth); return `409` without leaking owner if `(provider, issuer, subject)` belongs to another user.
- **Verified email only:** Never overwrite local email when `email_verified != true`.
- **Canonical issuer display & unlink:** Resolve `displayName`/`configured` on reads by canonical issuer (neutral fallback if removed), and unlink strictly by opaque identity record ID so renamed/removed providers remain unlinkable.
- **Per-provider JWKS & HTTP isolation:** Give each provider its own JWKS cache, `singleflight.Group`, refresh `rate.Limiter`, and bounded HTTPS-only HTTP client timeouts/size caps (no redirects to non-`https://`).
- **Lazy isolated discovery:** Run discovery lazily per provider with `singleflight` + negative-cache backoff so one down IdP returns `503` + `Retry-After` only for itself without blocking startup or other providers; verify discovered `issuer` matches pinned `issuer` and endpoints use `https://`.
- **Safe `returnTo` redirects:** Validate `returnTo` (wire `camelCase`) with `url.Parse` rejecting `\`, `%2f`, `%5c`, control chars, `Scheme`, `Host`, `User`, and `Opaque`.
- **Expo mobile clients:** Store tokens in `expo-secure-store`, use HTTPS Universal/App Links + PKCE `S256` (no `client_secret`), support per-device session revocation, and disable cookie jar reuse on Bearer requests.

## Open Product Decisions (Decide Before Coding)

- **Provisioning model:** JIT account creation vs invite-only vs link-only for first-time OIDC logins.
- **Passwordless accounts:** Whether OIDC-only accounts without a local password factor are permitted.
- **Provider configuration UX:** Admin UI management vs config-file/env-only static provider setup.
- **Wire & mobile UX shapes:** Exact API route/DTO shapes, config schema keys, and mobile callback UX.

**See also:** [auth-authz.md](./auth-authz.md) · [security-hardening.md](./security-hardening.md) · [testing.md](./testing.md)
