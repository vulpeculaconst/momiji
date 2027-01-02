# AuthN, AuthZ & Identity Separation
> Least-privilege authorization model, 4-way identity schema, and typed route policies for Momiji.

**Read when:** Implementing `internal/authz`, `internal/auth`, route registration in `internal/httpapi`, or user-owned queries.

## Rules

- **Pure stdlib leaf:** Keep `internal/authz` stdlib-only with zero internal imports, zero PII, and central `Scope` constants (never import `http`, `sql`, or feature packages, or scatter `Scope` strings across features).
- **Immutable `Actor`:** Construct `Actor` with unexported fields only via `NewSessionActor` (full interactive scopes) or `NewAPIKeyActor` (never forge actors from raw headers/claims); reject zero-value `Actor{}` and empty `userID`/`ownerID` in every helper to prevent `"" == ""` bypasses.
- **Explicit `actor` argument:** Pass `actor authz.Actor` explicitly into every feature service method (never pull actors from `context.Context` outside `internal/httpapi`'s unexported key).
- **Live combined check:** Enforce `Allowed = Authenticated ∧ HasScope ∧ (RoleGrants ∨ Owns ∨ ResourceGrant)` against the live DB role on every request (never cache roles in tokens/cookies or authorize by role or scope alone).
- **Fail-closed `ScopeSet`:** Reject `*` wildcards, unknown, empty, or malformed DB `scopes` JSON as denied, and never mint admin scopes onto API keys.
- **Typed route policy tiers:** Register every route through one of the five typed policy tiers below (not `/api/v1/admin/*` path-prefix middleware or an API-key blocklist); see `internal/httpapi` and `internal/authz`.
- **Two-layer tenant isolation:** Enforce service AuthZ plus SQL `AND user_id = @user_id` on every tenant row, and return `404` (not `403`) for foreign private IDs.

### `internal/authz` Core & Role Matrix
- **Types & errors:** `Role` (`user`, `curator`, `admin`), `AuthMethod` (`cookie`, `bearer`, `api_key`), central `Scope` constants (`resource:action`, no `*`), and fail-closed `ScopeSet`. Define authz sentinel errors and a typed missing-scope error for HTTP translation; see `internal/authz`.

| Role / Grant | Scope | Allowed Capabilities | Hard Limits |
|---|---|---|---|
| `user` | Global | Create/edit/nest/share own **private** resources; subscribe/enroll/clone visible decks; personal overlays; own profile/sessions/SRS | Cannot publish decks, write canonical lexicon, or call admin routes |
| `curator` | Global | All `user` capabilities + **publish decks** (`visibility: "published"`) and canonical lexicon writes | No admin privileges |
| `admin` | Global | All `curator` capabilities + instance admin (user, role, credential, session, invite, config management; `api/openapi.yaml`) | Self-modification & atomic last-admin guards apply; invites can **never** grant `admin` (`user \| curator` only) |
| `viewer` / `editor` | Root deck | Resource grant on root collection (`children` inherit); feeds `ResourceGrant` without changing `Actor` or API keys; can self-leave | `owner` is stored separately (cannot be added as member or self-subscribe); `owner` manages members & deletes |

- **Sharing & visibility rules:** `visibility: private | published` applies at root collection only (`published` requires `curator`/`admin`; children inherit); `move` requires the same owner; personal overlays are canonical-entry-scoped and never mutate deck content. See `internal/collections` and `api/openapi.yaml` for exact rules and wire codes.
- **Demoted admin & last-admin protection:** live DB role re-check immediately denies admin operations with `403` (never escalates), and revoking an admin role leaves existing sessions/keys strictly scoped to current-role authority. Guard admin demotion/disable atomically in one writer tx so the last active `admin` cannot be removed (`RowsAffected() == 1`).

### Route Policy Tiers (Default-Deny)

| Tier | Callers | Required Proof | Notes |
|---|---|---|---|
| **1. Public** | Unauthenticated | None | Explicit allowlist only |
| **2. Interactive user** | Web/bearer session | Authenticated interactive session | API keys never reach this tier |
| **3. Curator-or-admin** | Web/bearer session | Interactive session + `curator` or `admin` role | Publishing & canonical lexicon writes |
| **4. User-or-API-key** | Session or API key | Required non-admin `Scope` | API keys cannot hold admin scopes |
| **5. Interactive admin** | Web/bearer session | Interactive session + `admin` role | API keys never reach this tier |

See `internal/httpapi` and `internal/authz` for exact wrapper/helper identifiers.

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

Multi-provider OIDC protocol & open decisions live in [oidc.md](./oidc.md).

**See also:** [oidc.md](./oidc.md) · [security-hardening.md](./security-hardening.md) · [domain-service.md](./domain-service.md)
