# Backend Testing
> Backend testing pyramid using stdlib `testing` with zero mock frameworks.

**Read when:** Adding or modifying Go tests, fixing a backend bug, implementing a new domain service, SQLite repository, HTTP route, or reviewing PR test coverage.

## Rules

- **Prioritize edge and adversarial cases:** Write edge, failure, and adversarial ("evil") tests first across both unit and integration layers—boundary values `0`/`-1`/`max+1`, empty/malformed/oversized/unicode input, forged/cross-tenant IDs, invalid state transitions, and races/replays—then bug regressions, then a lean happy path. Skip redundant happy-path assertions mirroring compiler/framework guarantees, and never confine security tests to unit tests alone.
- **Use stdlib `testing` and hand-written fakes:** Use small hand-written fakes for consumer-defined ports and allow `github.com/google/go-cmp/cmp` (when installed) for readable deep struct diffs where `==` / `errors.Is` falls short. Do not introduce mocking frameworks (`mockery`, `gomock`, `testify/mock`), `testify`, or generated mock packages.
- **Test redaction and plumbing, not log wording:** Test logs **only** for negative redaction invariants (secrets/PII never appear; `SecretString`/`RedactedToken` emit `"[REDACTED]"`) and logging plumbing itself (e.g., `request_id` allowlist/propagation). Never assert specific log messages, wording, or log presence in business/feature tests.
- **Keep tests deterministic and leak-free:** Inject deterministic clocks/IDs and use `t.Context()` + `t.Cleanup()` rather than `time.Sleep`, `time.Now()`, or `context.Background()` in test bodies (`t.Context()` cancels *before* `t.Cleanup` runs—use a fresh bounded context inside cleanup if needed).
- **Run with `-race` and fuzz parsers:** Run `go test -race ./...` (never rely on non-race runs for concurrent cache, semaphore, unlink, or pool code) and add targeted `testing.F` fuzz targets when adding or changing parsers or validators.

### Testing Pyramid

| Layer | Package | Setup | Focus |
|---|---|---|---|
| **Unit** | `internal/<feature>/`, `internal/authz/` | Hand-written fakes, fixed clock/IDs, `t.Parallel()` | State transitions, domain sentinel errors (e.g., `ErrConflict`), zero-value `Actor{}` rejection, policy matrix |
| **SQLite** | `internal/sqlite/` | `t.TempDir()` + full Goose migrations (or cloned template DB), split pools | Runtime pragma assertions, `0600` file perms, schema integrity constraints (e.g., identity uniqueness and non-empty OIDC issuer/subject; [auth-authz.md](./auth-authz.md)), slug-rename/opaque-ID unlink, pagination bounds ([sqlite-storage.md](./sqlite-storage.md)), tx rollback, tenant-scoped predicates, last-factor concurrent unlink race, throttled session-activity updates (unchanged within window AND updated past threshold) |
| **HTTP & Security** | `internal/httpapi/` | Stubbed services, `httptest`, capturing `slog.Handler` | `APIError` (`code`, `message`, `requestId`, `issues`), `422` non-echo, root mux + OpenAPI audit, AuthN/CSRF/IDOR/OIDC, log scrubbing |
| **Fuzz** | Parsers/validators | `testing.F` (when adding/changing parsers) | Security-sensitive parsers and validators (e.g., OIDC `{provider}` slug validator, `returnTo` URL validator; see [oidc.md](./oidc.md) and [sqlite-storage.md](./sqlite-storage.md)) |

### Mandatory HTTP Contract & Security Matrix

| Area | Required Edge / Adversarial Cases |
|---|---|
| **Route & OpenAPI audit** | Enumerate **all** root `http.ServeMux` handlers (incl. non-Huma) and OpenAPI ops; verify explicit auth policy; disabled OpenAPI/docs return `404` ([http-transport.md](./http-transport.md)); bare `/api` and `/assets/.env` fail closed. |
| **Contract & envelope** | `APIError` (`code`, `message`, `requestId`, `issues`); Huma `422` non-echo of secrets; reject unknown JSON fields (`additionalProperties: false`); `413` body-size limit; `TRACE` rejection; `Idempotency-Key` race & cross-user isolation. |
| **AuthN & Actor** | Duplicate `Authorization` headers (`401`); bad Bearer + cookie (`401`, no fallback); API key rejected in cookie; `client_kind` mismatch (`web` vs `bearer`); session fixation, idle/absolute expiry, revocation, disabled account, rehash-CAS; zero-value `authz.Actor{}`; malformed/unknown DB `scopes` JSON; role boundaries (`user`/`curator`/`admin`, publishing/canonical writes, admin denials); shared `viewer`/`editor` deck grants; atomic last-active-admin guard; demoted-admin live denial. |
| **Config & startup UX** | `momiji config check` reports aggregated errors (never stopping at first); `SecretString` redacts across `LogValue`/`String`/`GoString`/`MarshalJSON`/`MarshalYAML`; setting both direct secret and `*_FILE` fails startup ([config.md](./config.md)). |
| **AuthN Lifecycle & Sharing** | First-admin bootstrap (locked/non-empty rejection, bad token, single-admin race); registration/invite gating (closed mode, expired/revoked/exhausted invite, `maxUses` race, cannot grant `admin`); reset-link confirm revoking *all* sessions; forced credential-change gate (minimal allowlist vs `403` blocklist); admin self-modification guard; deck sharing/visibility (private `404`, published read/subscribe/clone, member self-leave, self-subscribe / owner-as-member denials, cross-owner move rejection); see [auth-authz.md](./auth-authz.md) and `api/openapi.yaml`. |
| **Tenant isolation (IDOR)** | Strict `404` for direct and indirect cross-tenant private resources (`403` only for intentionally shared/public/system capability denials). |
| **CSRF & proxy/load** | `Sec-Fetch-Site: same-site`; `Origin: null`; all unsafe cookie-auth routes and unauthenticated/pre-auth state-changing or session-creating auth routes (incl. bodyless `POST`s and unknown/disabled OIDC slugs); right-to-left `X-Forwarded-For` peeling against configured trusted proxy CIDRs (`internal/config`); bounded Argon2id concurrency/login saturation rejection; `503` overload shedding ([auth-authz.md](./auth-authz.md), `api/openapi.yaml`). |
| **OIDC: Startup & Config** | Unknown/malformed/disabled/reserved `{provider}` slug (`404`); duplicate/ambiguous issuer startup rejection ([oidc.md](./oidc.md)). |
| **OIDC: Mix-up & Handshake** | Cross-provider mix-up (callback on another provider without consuming original handshake); `iss` mismatch/duplicate/missing when issuer-parameter enforcement is advertised; duplicate `code`/`state`; `state`/`nonce`/binding mismatch; dual-tab concurrent login (per-binding handshake cap enforced) ([oidc.md](./oidc.md)). |
| **OIDC: Claims & Crypto** | Full ID token claim checks (`aud`/`azp`/`iss`/`exp`/`iat`/`nbf`/`sub`); disallowed signing algs (`none`/`HS*`); fixed error enums (no `error_description` reflection); JWKS refresh throttling ([oidc.md](./oidc.md)). |
| **OIDC: Link & CSRF** | Missing user/session/link-purpose binding; cross-provider link; revoked session or disabled user; stale `auth_time`; `409` duplicate link without leaking owner; `returnTo` open-redirect variants (`\`, `%2f`, `%5c`, `//evil.com`) ([oidc.md](./oidc.md)). |
| **OIDC: Discovery & Cookies** | Per-provider JWKS/refresh/discovery isolation (failing IdP doesn't starve others or block startup); unauthenticated random-`state` callback not triggering cold discovery; handshake cookie flags (`__Host-` with `Path=/` when secure; strict non-`__Host-` switch when insecure cookies enabled); public discovery non-secret hygiene (allowlisted public fields only, `[]` when empty, zero secrets/issuers/endpoints) ([oidc.md](./oidc.md)). |
| **Log-capture scrubbing** | Zero raw unknown `{provider}` slugs, raw query strings, lookup identifiers, CRLF control chars, `*url.Error` leaks, one-time/secret tokens (request/error logs only; bootstrap stdout/stderr carve-out applies only to an auto-generated first-run token), authorization codes, `state`, `sub`, or emails in `slog` output or error bodies ([logging.md](./logging.md)). |

**See also:** [http-transport.md](./http-transport.md) · [security-hardening.md](./security-hardening.md) · [BACKEND.md](../../../../docs/architecture/BACKEND.md)
