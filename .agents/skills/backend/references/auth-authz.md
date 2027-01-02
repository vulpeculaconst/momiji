# AuthN, AuthZ & Identity Separation
> Least-privilege authorization model, 4-way identity schema, typed route policies, and drop-in OIDC contract for Momiji.

**Read when:** Implementing `internal/authz`, `internal/auth`, `internal/oidc`, route registration in `internal/httpapi`, or user-owned queries.

## Rules

| Do | Don't |
|---|---|
| Keep `internal/authz` a pure leaf package: stdlib-only, zero internal imports, zero PII, central `Scope` constants. | Import `http`, `sql`, feature packages, or scatter `Scope` strings across features. |
| Construct immutable `Actor` (unexported fields) via `NewSessionActor` (full interactive scopes) or `NewAPIKeyActor`. | Export mutable `Actor` fields or forge actors from raw headers/claims. |
| Reject zero-value `authz.Actor{}` and empty `userID`/`ownerID` in every `internal/authz` check helper (e.g., `RequireScope`, `RequireOwner`); see `internal/authz` for the live API. | Compare `actor.userID == ownerID` without emptiness checks (`"" == ""` bypass). |
| Pass `actor authz.Actor` explicitly into every feature service method. | Pull actors from `context.Context` outside `internal/httpapi`'s unexported key. |
| Enforce `Allowed = Authenticated ∧ HasScope ∧ (RoleGrants ∨ Owns ∨ ResourceGrant)` using the live DB role every request. | Cache roles in tokens/cookies or authorize by role or scope alone. |
| Fail closed on `ScopeSet` (no `*` wildcards) and on malformed/unknown DB `scopes` JSON. | Treat unknown/empty/malformed scopes as allowed or mint admin scopes onto API keys. |
| Register every route through one of the five typed policy tiers (public, interactive user, curator-or-admin, user-or-API-key with non-admin scope, interactive admin); see `internal/httpapi` and `internal/authz` for exact wrapper/helper identifiers. | Use path-prefix middleware (e.g., `/api/v1/admin/*`) or an API-key blocklist. |
| Enforce two-layer tenant isolation: service AuthZ + SQL `AND user_id = @user_id`. | Omit `user_id` predicates on tenant rows or return `403` for foreign private IDs. |

### `internal/authz` Core & Default-Deny Route Policy
- **Types & errors:** `Role` (`user`, `curator`, `admin`), `AuthMethod` (`cookie`, `bearer`, `api_key`), central `Scope` constants (`resource:action`, no `*`), and fail-closed `ScopeSet`. Define authz sentinel errors and a typed missing-scope error for HTTP translation; see `internal/authz`.
- **Global roles matrix (`user` | `curator` | `admin`):**
  - `user` creates/edits/nests/shares own **private** resources, subscribes/enrolls/clones visible decks, writes personal overlays, and manages own profile/sessions/SRS.
  - `curator` adds **publishing decks** (`visibility: "published"`) and canonical lexicon writes (without admin privileges).
  - `admin` adds instance administration capabilities (user, role, credential, session, invite, and config management; live contract in `api/openapi.yaml`) guarded by self-modification and atomic last-admin protections. Invites can **never** grant `admin` (non-admin roles only, e.g., `user | curator`).
- **Per-deck sharing & visibility (root collection only; children inherit):** `visibility: private | published` (root only; `published` requires `curator`/`admin`); members `viewer | editor` (root only; `owner` is stored separately and cannot be added as a member or self-subscribe; `editor`/`viewer` can self-leave; `move` requires the same owner; `owner` manages members and deletes; personal overlays are canonical-entry-scoped and never mutate deck content). Per-deck grants feed `ResourceGrant` checks without changing `Actor` or API keys; see `internal/collections` and `api/openapi.yaml` for exact rules and wire codes.
- **Five architectural policy tiers (default-deny):**
  1. **Public:** unauthenticated endpoints.
  2. **Interactive user:** authenticated interactive session only.
  3. **Curator-or-admin:** interactive session holding `curator` or `admin` role.
  4. **User-or-API-key (non-admin scope):** interactive session or API key holding the required non-admin `Scope`.
  5. **Interactive admin:** interactive session holding `admin` role.
  API keys can never be minted with admin scopes and never reach interactive or admin tiers. See `internal/httpapi` and `internal/authz` for exact wrapper/helper identifiers.
- **Demoted admin & last-admin protection:** live DB role re-check immediately denies admin operations with `403` (never escalates), and revoking an admin role leaves existing sessions/keys strictly scoped to current-role authority. Guard admin demotion/disable atomically in one writer tx so the last active `admin` cannot be removed (`RowsAffected() == 1`).

### AuthN & Admin Lifecycle Invariants
Concrete paths, error subcodes, and flags live in `api/openapi.yaml` and `internal/config`:
- **First-admin bootstrap:** active only at `0` users plus an explicit enable flag (`internal/config`); requires a one-time bootstrap token (auto-generated token printed once to startup stdout/stderr — never log operator-supplied secrets or emit in request logs). Host CLI fallback (e.g., `momiji user create`).
- **Registration & invite gating:** registration modes are configured in `internal/config` (e.g., `closed | invite | open`); invites cannot escalate to `admin`, enforce atomic `maxUses`, store hashes only, and are shown once via SPA `#fragment`.
- **Admin-issued reset links:** no self-service email reset; mutually exclusive with temp password; hash-only SPA `#fragment`; supersedes prior active links; confirm revokes **all** sessions.
- **Forced credential-change gate:** fails closed with `403` until the credential is rotated, allowlisting only minimal self-read, credential-change, and logout routes (live allowlist and wire code in `api/openapi.yaml`).
- **Public non-tenant content access:** gated by an explicit fail-closed capability flag (`internal/config`; e.g., unauthenticated canonical lexicon reads).

```go
// Pure leaf check: owner-scoped SQL ensures missing or foreign IDs return ErrNotFound -> 404.
func (s *Service) Rename(ctx context.Context, actor authz.Actor, req RenameRequest) error {
	if err := authz.RequireScope(actor, authz.ScopeResourcesWrite); err != nil {
		return err
	}
	item, err := s.store.GetForUser(ctx, actor.UserID(), req.ID) // SQL: AND user_id = @user_id
	if err != nil {
		return err
	}
	if err := authz.RequireOwner(actor, item.UserID); err != nil {
		return err
	}
	return s.store.UpdateTitle(ctx, actor.UserID(), item.ID, req.Title)
}
```

### 4-Way Identity Separation

Schema constraints and SQL statements live in `internal/sqlite/migrations/` and `internal/sqlite/queries/`.

| Table | Purpose | Key Invariants |
|---|---|---|
| `users` | Account record, live `role` (`user`\|`curator`\|`admin`), disabled state | Checked on local login, OIDC callback, session auth, and API key auth; live `role` authoritative every request. |
| `auth_identities` | Linked login factors | Keyed uniquely by `(provider, issuer, subject)`: local factor uses non-null empty string `''` for `issuer` and the user ID for `subject`; OIDC factor uses the canonical pinned non-empty `issuer` and non-empty `sub` (never mutable config slugs). |
| `sessions` | Interactive web/bearer logins | `client_kind` is `web` or `bearer` (mobile & CLI both use `bearer`); independent revocation and expiry. |
| `api_keys` | Programmatic creds | Separate lifecycle, explicit non-admin `ScopeSet` JSON, never interactive. |

- **Last-factor unlink:** execute atomically in one writer tx guarded by remaining factor count (`> 1` remaining for the user) and require `RowsAffected() == 1` (see `internal/sqlite/queries/`).
- **Password change:** self-service change revokes all *other* sessions while keeping the rotated current session (reset-link confirm revokes **all** sessions). API keys remain valid only for non-admin user scopes while the user is not disabled.

### Drop-In Multi-Provider OIDC (`internal/oidc`) & Mobile Invariants
Expose a small consumer-owned `auth.ExternalIdentityProvider` interface implemented per configured provider by `internal/oidc` (`coreos/go-oidc/v3` + `golang.org/x/oauth2`), injected into `auth.Service` via a static immutable registry keyed by validated provider ID (live route paths in `api/openapi.yaml`; handshake schema and atomic consumption queries in `internal/sqlite/migrations/` and `internal/sqlite/queries/`):
- **Provider config & slugs:** validate slugs against `^[a-z0-9][a-z0-9-]{0,31}$` (reserve `"providers"`, lowercase exact match only) at startup and per request; unknown, malformed, or disabled `{provider}` returns `404` (`APIError`). Refuse startup on invalid/duplicate slug, empty `displayName`, missing credentials, non-`https://` issuer (or userinfo/query/fragment), or duplicate/ambiguous issuer (lowercase scheme/host with trailing `/` trimmed for uniqueness; exact string compare at runtime). Never build outbound URLs, SQL identifiers, or log labels from raw `{provider}`.
- **Public discovery:** optional public discovery endpoint (e.g., `GET /api/v1/auth/oidc/providers`, public tier, `Cache-Control: no-store`) returns only each enabled provider's opaque ID and `displayName` (`[]` when none enabled, disabled omitted; zero `client_id`, secrets, `issuer`, endpoints, or upstream status/errors).
- **Start, callback & mix-up defense:** initiate via a CSRF-protected `POST` start route (e.g., `POST /api/v1/auth/oidc/{provider}/start`, avoids CSP `form-action 'self'`; bans `Idempotency-Key`), using `response_mode=query`, PKCE `S256`, and a unique per-provider `redirect_uri` built from the configured public base URL (`internal/config`) + validated provider ID (sent on authorize and token requests). Persist handshake state server-side with validated provider ID, pinned issuer, hashed state, nonce, PKCE verifier, browser-binding hash, and purpose (login vs link). On the callback route (e.g., `GET /api/v1/auth/oidc/{provider}/callback`), reject duplicate `code`/`state`/`iss`; match `iss` exact byte-for-byte when present (and require it when discovery advertises `authorization_response_iss_parameter_supported: true`); assert stored handshake provider ID and pinned issuer match the route provider before token exchange. Atomically consume the unexpired handshake matching hashed state, binding hash, and provider ID **before** token exchange; return one fixed error enum on mismatch (log specific reason at `Warn` with validated provider ID only).
- **Claims, crypto & errors:** pin static issuers; set `SupportedSigningAlgs` to `RS256`/`ES256`/`EdDSA` (never `none`/`HS*`); verify `iss`, `aud`, `azp`, `exp`, `iat`, `nbf`, `nonce`, and `sub`—never skip checks. Map callback errors to fixed enums (never reflect `error_description`).
- **Linking, rename & unlink:** never auto-link by email. Link flows bind the authenticated user, active session, target provider, and link purpose with step-up (`auth_time` ≤ 5–10 min or re-auth); re-verify active session and enabled user on callback. Return `409` without leaking owner if `(provider, issuer, subject)` belongs to another user. Never overwrite local email when `email_verified != true`. Resolve `displayName`/`configured` on reads by canonical issuer (neutral fallback if removed), and unlink strictly by opaque identity record ID so renamed/removed providers remain unlinkable.
- **Isolation, outbound safety & redirects:** give each provider its own JWKS cache, `singleflight.Group`, refresh `rate.Limiter`, and bounded HTTPS-only HTTP client timeouts/size caps (no redirects to non-`https://`). Run discovery lazily per provider with `singleflight` + negative-cache backoff so one down IdP returns `503` + `Retry-After` only for itself without blocking startup or other providers; verify discovered `issuer` matches pinned `issuer` and endpoints use `https://`, and confirm a matching unexpired handshake exists before triggering cold discovery on `/callback`. Validate `returnTo` (wire `camelCase`) with `url.Parse` rejecting `\`, `%2f`, `%5c`, control chars, `Scheme`, `Host`, `User`, and `Opaque`.
- **Expo mobile:** store tokens in `expo-secure-store`, use HTTPS Universal/App Links + PKCE `S256` (no `client_secret`), support per-device session revocation, and disable cookie jar reuse on Bearer requests.

**See also:** [security-hardening.md](./security-hardening.md) · [domain-service.md](./domain-service.md) · [BACKEND.md](../../../../docs/architecture/BACKEND.md)
