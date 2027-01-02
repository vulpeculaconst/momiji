# REST API DX
> Contract rules for Momiji's `/api/v1` endpoints, `camelCase` JSON/query casing, `APIError` envelopes, cursor pagination, idempotency, and OpenAPI 3.1 schemas.

**Read when:** Designing or evolving `/api/v1` routes, status codes, error envelopes, list endpoints, offline-sync mutations, or OpenAPI 3.1 DTO contracts consumed by `@momiji/core`, future Expo clients, or API keys.

## Routing, Casing & Status Deltas

- **Wire casing:** use **`camelCase`** for **all** JSON request/response keys and query parameters (e.g., `requestId`, `nextCursor`, `displayName`). Only enum values use `snake_case`, and error `code` values use dot-namespaced `snake_case`.
- **Resource layout:** version under `/api/v1` with plural nouns and prefer shallow paths (≤ 1 level of nesting by default, e.g., `/collections/{id}`, `/cards/{id}`); nest deeper only when a child resource is strictly parent-scoped with no standalone identity (avoid gratuitous nesting when a flat ID route is cleaner), and never use RPC verbs (e.g., `/getCollection`). Inspect `api/openapi.yaml` as the source of truth for live routes and any legacy body-key exceptions. Multi-provider OIDC discovery/callback rules live in [auth-authz.md](./auth-authz.md).

| When | Method & Status | Notes |
|---|---|---|
| Idempotent state placement | `PUT` | e.g., `PUT /api/v1/srs/enrollments/{collectionId}` |
| State transition / action | `POST` sub-resource | e.g., `POST /api/v1/collections/{id}/clone` |
| Targeted removal | `DELETE` | Keep distinct from bulk `POST` revoke sub-resources (e.g., `DELETE /api/v1/me/sessions/{id}`; see `api/openapi.yaml`) |
| Resource created | `201` | Include `Location` header |
| Delete or bodyless action | `204` | No response body |
| Malformed JSON, syntax error, or invalid/mismatched cursor | `400` | Request cannot be parsed or cursor mismatches `sort` |
| Well-formed input failing domain or field validation | `422` | Includes unknown `sort` keys |
| Body exceeds size cap | `413` | Rejected before parsing |
| Wrong `Content-Type` | `415` | Unsupported media type |
| Rate limited or overloaded | `429` / `503` | Include `Retry-After` header |

## Canonical `APIError` Envelope

Return `application/json` using Momiji's canonical `APIError` envelope (matching `@momiji/core` `parseApiError`: required `code` + `message`, optional `requestId` + `issues[{ field, code, params }]`) and the dot-namespaced codes in [errors.md](./errors.md):

```json
{
  "code": "validation.failed",
  "message": "One or more fields are invalid.",
  "requestId": "01J...K9",
  "issues": [
    { "field": "limit", "code": "validation.out_of_range", "params": { "max": 100 } }
  ]
}
```

Clients own copy translation (`packages/core/src/i18n/errors.ts` resolves `err.code` and each `issue.code` + `issue.params`). Keep `code` dot-namespaced `snake_case` and stable across releases, and format `issues[].field` and `issues[].params` keys in **`camelCase`** for ICU interpolation across `@momiji/core`.

## Cursor Pagination, Sorting & Idempotency

- **Pagination:** cursor-only (`cursor` opaque base64url encoding sort key + tie-breaker ID, plus `limit` with default e.g. `25`, hard cap e.g. `100`; no unbounded lists or SQL `OFFSET`). Validate that `cursor` is length-capped, decodes cleanly, and matches the active `sort` key—return `400` on any mismatch or malformed token. Omit `nextCursor` at end of list (never `null`); bounded/short lists return `{ items, total }`:

```json
{
  "items": [],
  "total": 42,
  "nextCursor": "eyJ..."
}
```

- **Filtering & sorting:** explicit `camelCase` query params (e.g., `status`, `collectionId`) and allowlisted `sort` enum (`snake_case` values) mapped via `switch`. Reject unknown sort keys with `422`.
- **Idempotency:** use the bounded `Idempotency-Key` header (e.g., ≤ 128 ASCII chars) for new retry-sensitive non-credential mutations (e.g., offline review sync)—**banned** on credential/token-issuance endpoints (e.g., OIDC start). Consult `api/openapi.yaml` for legacy body-key idempotency exceptions (e.g., `attemptKey`). Scope keys to `(user_id, route_pattern, key)` with a SHA-256 hash of the canonical request body:
  1. Atomically claim the row inside a transaction (`in_progress` → `completed`); reject concurrent duplicate claims with `409`.
  2. Return `409` (`resource.conflict`) if the same key is reused with a different body hash.
  3. Re-check live AuthZ before replaying any stored response.
  4. Do **not** cache `429` or `5xx` responses; prune expired records on a TTL schedule.

## OpenAPI 3.1 Evolution & DTO Hygiene

- Use deterministic `operationId` (e.g., `listCollections`, `setEnrollment`, `recordReview`) and concise summaries.
- Format wire timestamps as ISO 8601 / RFC 3339 UTC (`2027-01-01T12:00:00Z`).
- Set `additionalProperties: false` on write DTOs and omit server-owned fields (e.g., `userId`, `ownerId`, `role`, and computed fields) for mass-assignment defense.
- Use a tri-state `Optional[T]` wrapper (tracks present vs `null` vs value) on `PATCH` DTOs—plain Go `*T` + `omitempty` cannot distinguish omitted from explicit `null`.
- Evolve additively (optional fields, new endpoints); reserve breaking changes for `/api/v2`. Never hand-edit `api/openapi.yaml` or `packages/core/src/api/schema.d.ts`.

**See also:** [http-transport.md](./http-transport.md) · [errors.md](./errors.md) · [BACKEND.md](../../../../docs/architecture/BACKEND.md)
