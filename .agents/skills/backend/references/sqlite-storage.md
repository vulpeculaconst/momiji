# SQLite Storage
> Rules for `internal/sqlite/`: split reader/writer pools, DSN pragmas, `STRICT` schema invariants, Goose provider migrations, `sqlc` hygiene, and atomic transactions.

**Read when:** Designing schemas or ER models, creating or editing Goose migrations, `.sql` query files, `internal/sqlite/` stores, connection pools, DSN pragmas, row mappers, or cross-table transactions.

Keep `sqlc` output compiler-private inside `internal/sqlite/internal/sqlcgen/` and enforce layer boundaries per [architecture-boundaries.md](./architecture-boundaries.md).

## Pool Setup, DSN Pragmas & File Permissions

Use pure-Go `modernc.org/sqlite` (`CGO_ENABLED=0`) with this base DSN on every connection:

```text
file:<path>?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_pragma=synchronous(NORMAL)&_pragma=trusted_schema(0)&_pragma=temp_store(MEMORY)&_pragma=cell_size_check(1)&_pragma=secure_delete(1)
```

Startup sequence:
1. Pre-create and `chmod 0700` the DB parent directory before opening SQLite.
2. Open **writer** first (`SetMaxOpenConns(1)`, `SetMaxIdleConns(1)`) with `&_txlock=immediate`.
3. Execute `PRAGMA journal_mode = WAL;` once on the writer before opening readers (avoids cold-open `SQLITE_BUSY`).
4. Open **reader** pool (`n = max(4, runtime.NumCPU())`, matching `SetMaxIdleConns(n)` to `SetMaxOpenConns(n)`) with `&_pragma=query_only(1)`.
5. Run migrations, `chmod 0600` on `.db`/`-wal`/`-shm` (and online backups) post-open/migrate, and assert critical pragmas took effect at startup.

Note: `synchronous(NORMAL)` balances WAL throughput against a narrow OS power-loss durability window (recent commits such as auth revocations could roll back on sudden power loss).

## Schema & Goose Provider Migrations

- **ER modeling & normalization:** normalize schemas to **3NF by default** (one table per entity, explicit join tables for M:N relationships, `REFERENCES` foreign keys with deliberate `ON DELETE` actions, zero duplicated mutable attributes or comma-separated IDs). Denormalize or store structured JSON columns only when intentionally justified (e.g., nested document ASTs, small closed value lists, or FTS5 search projections) with clear ownership/sync invariants.
- **Table definitions:** mark new tables **`STRICT`**; use opaque `TEXT` IDs (UUIDv7/ULID/CSPRNG) and UTC Unix epoch **`INTEGER`** timestamps (mapped to `time.Time` in `internal/sqlite` and ISO 8601 UTC on the HTTP wire).
- **Indexes & uniqueness:** enforce active subsets with partial indexes (`WHERE revoked_at IS NULL`) and login identifiers with a **case-insensitive `UNIQUE` index** on the normalized value.
- **Goose provider:** create forward-only migrations with `make migrate-create NAME=add_kanji`, embed via `//go:embed migrations/*.sql`, and execute via `goose.NewProvider(goose.DialectSQLite3, writerDB, migrationsFS)` (zero package globals) before binding listeners. Never edit already-applied migrations.

## `sqlc` Query Hygiene & Error Mapping

- **Keyset pagination:** write a separate indexed query per `(sort_by, direction)` matching every tuple comparison column and `ORDER BY` direction identically.
- **Full-text & JSON search:** index extracted plain text (e.g., via `pkg/richtext`) in FTS5 virtual tables for text search, and harden any `json_tree` `LIKE` fallback with bound parameters and `ESCAPE '\'`.
- **Tenant mutations:** use `:execrows` and verify `RowsAffected() == 1` on tenant-scoped `UPDATE`/`DELETE` statements (`AND user_id = @user_id`), returning domain `ErrNotFound` when `0`.
- **Regeneration:** run `make generate` after any migration or `.sql` change.

| Trap | Rule |
|---|---|
| `LIMIT -1` is unbounded | Validate `1 <= limit <= maxLimit` in Go before querying. |
| `NULL != NULL` in `UNIQUE` | Avoid `NULL` in `UNIQUE` indexes; use `''` or `COALESCE` expression indexes. |
| `CASE WHEN` in `ORDER BY` | Defeats indexes; write one indexed query per `(sort_by, direction)`. |
| Unescaped `LIKE` wildcards | Escape `%`, `_`, and `\` in Go and specify `ESCAPE '\'` (including `json_tree` fallbacks). |
| FK rebuild in a transaction | Add `-- +goose NO TRANSACTION` (`PRAGMA foreign_keys = OFF` requires running outside a transaction). |

Translate SQLite failures to domain errors inside `internal/sqlite/`, inspecting `*sqlite.Error` extended codes from `modernc.org/sqlite/lib`:

| SQLite Error | Domain Error |
|---|---|
| `errors.Is(err, sql.ErrNoRows)` | `ErrNotFound` |
| `SQLITE_CONSTRAINT_UNIQUE` | Domain conflict error |
| `SQLITE_CONSTRAINT_FOREIGNKEY` | Domain conflict / validation error |
| `SQLITE_CONSTRAINT_CHECK` | Domain validation error |

## Atomic Transactions, Throttling & Pruning

- **Preferred (compute-pure → atomic write):** compute FSRS state, invariants, and Argon2id hashes *before* acquiring the writer lock, then invoke one port method (`RecordReview(ctx, outcome)`). Inside `internal/sqlite/`, run `BeginTx` → `q.WithTx(tx)` → `Commit`.
- **Fallback (`WithinTx`):** run on the **writer pool only**, never pass `*sql.Tx` across goroutines or in `context.Context`, and always register `defer func() { _ = tx.Rollback() }()` right after `BeginTx`.
- **Write throttling & TTL pruning:** throttle session/API-key updates with `WHERE id = @id AND (last_seen_at IS NULL OR last_seen_at <= @cutoff)` (≥ 15 min window). Periodically prune expired transient tables (e.g., expired sessions/handshakes; see `internal/sqlite/migrations/`) in bounded batches.

**See also:** [domain-service.md](./domain-service.md) · [concurrency-lifecycle.md](./concurrency-lifecycle.md) · [BACKEND.md](../../../../docs/architecture/BACKEND.md)
