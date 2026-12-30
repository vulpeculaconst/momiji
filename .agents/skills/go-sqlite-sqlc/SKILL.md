---
name: go-sqlite-sqlc
description: Runbook for creating hardened SQLite migrations with goose, writing sqlc queries, generating Go code, and using Momiji's split reader/writer connection pools safely. Use when adding or modifying database tables, queries, or internal/db code.
---

# Go + Hardened SQLite (WAL) + sqlc + goose Runbook

Follow this workflow for all database schema and query changes in Momiji.

## 1. Create a SQL Migration

Create a new timestamped migration in `internal/db/migrations/`:

```bash
make migrate-create NAME=describe_change
```

Edit the generated `.sql` file with both `-- +goose Up` and `-- +goose Down` sections:
- **Always use `STRICT` tables**: `CREATE TABLE IF NOT EXISTS ... (...) STRICT;`.
- **Store timestamps as Unix epoch `INTEGER`s**: `created_at INTEGER NOT NULL DEFAULT (unixepoch())` (never `DATETIME` / `TEXT` timestamps unless explicitly justified).
- Enforce `CHECK`, `NOT NULL`, and `FOREIGN KEY ... ON DELETE CASCADE` constraints (`foreign_keys(1)` is enabled on all pools).
- **Index `ON DELETE SET NULL` foreign keys & avoid composite `SET NULL`**: Add partial indexes (`WHERE col IS NOT NULL`) on nullable FK columns so parent deletes don't full-scan child tables under `foreign_keys(1)`. SQLite does not support column-targeted `ON DELETE SET NULL (col)` on composite FKs (it tries to NULL `NOT NULL`/PK columns); use a Dual-FK pattern (single-column `ON DELETE SET NULL` + composite `ON DELETE NO ACTION`) and detach children explicitly in `WriteTx` before deleting parent rows.
- **Rebuilding FK-referenced tables**: SQLite ignores `PRAGMA foreign_keys = OFF` inside transactions, and `ALTER TABLE t RENAME TO t_old` rewrites child FKs to point at `t_old`. Always use `-- +goose NO TRANSACTION` with `PRAGMA foreign_keys = OFF; BEGIN IMMEDIATE; CREATE TABLE t_new ...; INSERT ...; DROP TABLE t; ALTER TABLE t_new RENAME TO t; COMMIT; PRAGMA foreign_keys = ON;`.
- **Keep forward migrations in alpha**: Prefer forward numbered migrations over editing already-applied migrations so local dev DBs and synced lexicons upgrade cleanly without manual DB wipes.
- **Keep `main` buildable across schema changes**: Land `sqlcgen` schema changes together with their Go caller updates (or on a stacked feature branch) so `make dev` stays compilable at every commit on `main`.

## 2. Write `sqlc` Queries

Add or update `.sql` files in `internal/db/queries/` using `sqlc` annotations:
- Use `:one` / `:many` for reads.
- Use **`:execrows`** on `UPDATE` and `DELETE` mutations (so callers fail closed when `rows == 0`, especially for `AND user_id = ?` multi-tenant checks).
- **Never mix anonymous `?` with named `sqlc.arg(...)` in one query**: SQLite advances positional `?` indices past numbered `?N` placeholders emitted by `sqlc.arg`, silently swapping parameter bindings at runtime. Once a query uses any `sqlc.arg(...)`, use `sqlc.arg(...)` for *all* parameters in that query. Also chunk `sqlc.slice(...)` inputs (e.g., `slices.Chunk(..., 400)`) to stay under `SQLITE_MAX_VARIABLE_NUMBER`.
- Note `sqlc.yaml` sets `engine: "sqlite"`, `out: "internal/db/sqlcgen"`, `sql_package: "database/sql"`, and `emit_empty_slices: true`.

## 3. Regenerate Go Code

Never hand-edit files inside `internal/db/sqlcgen/`. Regenerate with:

```bash
make generate
```

## 4. Use Split Hardened Pools Correctly

`internal/db` enforces separate hardened DSNs and pools:
- **Writer Pool (`db.WriteQueries()`, `db.WriteTx(ctx, fn)`)**: `MaxOpenConns(1)` with `_txlock=immediate`, `journal_mode(WAL)`, `synchronous(NORMAL)`, `busy_timeout(5000)`, `foreign_keys(1)`, `temp_store(MEMORY)`, `trusted_schema(0)`, `cell_size_check(1)`, and `secure_delete(1)`. Use `WriteTx` for all multi-statement or read-then-write mutations.
- **Reader Pool (`db.ReadQueries()`, `db.ReadTx(ctx, fn)`)**: `MaxOpenConns(max(4, NumCPU))` with `query_only(1)` enforced inside SQLite itself. Never run mutations on `ReadQueries()`. Use `ReadTx` for multi-query read fan-outs so reads share a single consistent WAL snapshot without TOCTOU tears.
- **Migrations & File Hardening**: `internal/db` uses non-global `goose.NewProvider(...)`, rejects `file:` URI paths, and enforces `0o700` dir / `0o600` DB/WAL/SHM permissions.

## 5. Verification & Fast DB Testing

- **Clone pre-migrated templates instead of re-running `Migrate` per test**: Use `dbtest.Open(t)` outside `internal/db` and `openTemplateDB(t)` inside `internal/db`. Both clone a WAL-checkpointed snapshot (cached by `db.MigrationsDigest()`) into `t.TempDir()` and open real split WAL reader/writer pools (`foreign_keys(1)`, `query_only(1)`, `0o700`/`0o600` perms) in ~1ms instead of ~6s under `-race`.
- **Forward-only immutable migrations**: Treat shipped SQLite migrations as forward-only. `TestOpenAndMigratePragmasAndPermissions` (with `MigrateApplied` filenames, `PRAGMA foreign_key_check`, and `PRAGMA integrity_check`) plus `TestOpenMemorySinglePool` always verify clean `0 → HEAD` migration. Put all permanent HEAD `CHECK`, `UNIQUE`, composite FK, trigger, cascade, index, and sqlc assertions in dedicated `openTemplateDB(t)` tests — never bury them inside historical `Down` round-trip tests. When authoring a *new* complex table-rebuild or data-backfill migration, verify the `N-1 → N` forward upgrade on populated data with `QueryContext(ctx, "PRAGMA foreign_key_check")` during development.
- **Parallelize & batch seeds**: Add `t.Parallel()` to isolated DB tests and wrap bulk seed loops in a single `database.WriteTx(...)` rather than per-row autocommit loops.

```bash
go test -race ./internal/db/...
make check
```
