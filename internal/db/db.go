// Package db manages SQLite read/write connection pools and embedded schema migrations.
package db

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/pressly/goose/v3"
	// Register the pure-Go sqlite database/sql driver.
	_ "modernc.org/sqlite"

	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

const (
	writerPragmas = "_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)&_pragma=temp_store(MEMORY)&_pragma=trusted_schema(0)&_pragma=cell_size_check(1)&_pragma=secure_delete(1)&_txlock=immediate"
	readerPragmas = "_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)&_pragma=temp_store(MEMORY)&_pragma=trusted_schema(0)&_pragma=cell_size_check(1)&_pragma=query_only(1)"
	memoryPragmas = "_pragma=foreign_keys(1)&_pragma=trusted_schema(0)&_pragma=cell_size_check(1)&_txlock=immediate"
)

// DB wraps writer and reader SQLite connection pools configured for hardened WAL mode.
type DB struct {
	writer *sql.DB
	reader *sql.DB
	path   string
}

// Open opens hardened writer and reader SQLite pools for path, rejects raw file: URIs,
// secures file permissions (0700 dir, 0600 db/wal/shm files), and pings both pools.
func Open(ctx context.Context, path string) (*DB, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return nil, errors.New("db: path must not be empty")
	}
	if strings.HasPrefix(strings.ToLower(path), "file:") {
		return nil, errors.New("db: file: URIs are not permitted; pass ':memory:' or a filesystem path")
	}

	if path == ":memory:" {
		return openMemory(ctx)
	}

	absPath, err := filepath.Abs(filepath.Clean(path))
	if err != nil {
		return nil, fmt.Errorf("db: resolve path: %w", err)
	}

	parentDir := filepath.Dir(absPath)
	if err := os.MkdirAll(parentDir, 0o700); err != nil {
		return nil, fmt.Errorf("db: create parent directory: %w", err)
	}
	if parentDir != filepath.Clean(os.TempDir()) {
		//nolint:gosec // G302: directories require owner execute bit (0o700) to traverse.
		if err := os.Chmod(parentDir, 0o700); err != nil {
			return nil, fmt.Errorf("db: chmod parent directory: %w", err)
		}
	}

	//nolint:gosec // G304: absPath is operator-configured, cleaned, and validated against file: URIs above.
	f, err := os.OpenFile(absPath, os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, fmt.Errorf("db: create database file: %w", err)
	}
	if closeErr := f.Close(); closeErr != nil {
		return nil, fmt.Errorf("db: close initialized database file: %w", closeErr)
	}
	if err := os.Chmod(absPath, 0o600); err != nil {
		return nil, fmt.Errorf("db: chmod database file: %w", err)
	}

	uriPath := escapeSQLiteURIPath(filepath.ToSlash(absPath))
	writerDSN := fmt.Sprintf("file:%s?%s", uriPath, writerPragmas)
	readerDSN := fmt.Sprintf("file:%s?%s", uriPath, readerPragmas)

	writer, err := sql.Open("sqlite", writerDSN)
	if err != nil {
		return nil, fmt.Errorf("db: open writer: %w", err)
	}
	writer.SetMaxOpenConns(1)
	writer.SetMaxIdleConns(1)

	if err := writer.PingContext(ctx); err != nil {
		_ = writer.Close()
		return nil, fmt.Errorf("db: ping writer: %w", err)
	}

	reader, err := sql.Open("sqlite", readerDSN)
	if err != nil {
		_ = writer.Close()
		return nil, fmt.Errorf("db: open reader: %w", err)
	}
	readerConns := max(4, runtime.NumCPU())
	reader.SetMaxOpenConns(readerConns)
	reader.SetMaxIdleConns(readerConns)

	if err := reader.PingContext(ctx); err != nil {
		_ = reader.Close()
		_ = writer.Close()
		return nil, fmt.Errorf("db: ping reader: %w", err)
	}

	if err := chmodSidecars(absPath); err != nil {
		_ = reader.Close()
		_ = writer.Close()
		return nil, err
	}

	return &DB{
		writer: writer,
		reader: reader,
		path:   absPath,
	}, nil
}

func openMemory(ctx context.Context) (*DB, error) {
	dsn := ":memory:?" + memoryPragmas
	pool, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("db: open memory pool: %w", err)
	}
	pool.SetMaxOpenConns(1)
	pool.SetMaxIdleConns(1)

	if err := pool.PingContext(ctx); err != nil {
		_ = pool.Close()
		return nil, fmt.Errorf("db: ping memory pool: %w", err)
	}

	return &DB{
		writer: pool,
		reader: pool,
	}, nil
}

func escapeSQLiteURIPath(p string) string {
	r := strings.NewReplacer("%", "%25", "?", "%3F", "#", "%23")
	return r.Replace(p)
}

func chmodSidecars(dbPath string) error {
	if dbPath == "" {
		return nil
	}
	for _, suffix := range []string{"-wal", "-shm"} {
		sidecar := dbPath + suffix
		if err := os.Chmod(sidecar, 0o600); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("db: chmod %s: %w", filepath.Base(sidecar), err)
		}
	}
	return nil
}

// MigrationsDigest returns a deterministic SHA-256 hex digest over all embedded
// SQL migration filenames and contents.
func MigrationsDigest() string {
	entries, err := fs.ReadDir(migrationsFS, "migrations")
	if err != nil {
		return ""
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}
		names = append(names, entry.Name())
	}
	slices.Sort(names)

	h := sha256.New()
	for _, name := range names {
		data, readErr := fs.ReadFile(migrationsFS, "migrations/"+name)
		if readErr != nil {
			continue
		}
		_, _ = fmt.Fprintf(h, "%s\x00%d\x00", name, len(data))
		_, _ = h.Write(data)
		_, _ = h.Write([]byte{'\x00'})
	}
	return hex.EncodeToString(h.Sum(nil))
}

// Migrate runs embedded SQL migrations against the writer pool using a concurrent-safe provider.
func (d *DB) Migrate(ctx context.Context) error {
	_, err := d.MigrateApplied(ctx)
	return err
}

// MigrateApplied runs embedded SQL migrations against the writer pool and returns
// the filenames (or version strings) of migrations applied during this call.
func (d *DB) MigrateApplied(ctx context.Context) ([]string, error) {
	if d == nil || d.writer == nil {
		return nil, errors.New("db: nil database")
	}

	subFS, err := fs.Sub(migrationsFS, "migrations")
	if err != nil {
		return nil, fmt.Errorf("db: open embedded migrations fs: %w", err)
	}

	provider, err := goose.NewProvider(goose.DialectSQLite3, d.writer, subFS)
	if err != nil {
		return nil, fmt.Errorf("db: create migration provider: %w", err)
	}
	results, err := provider.Up(ctx)
	if err != nil {
		return nil, fmt.Errorf("db: migrate up: %w", err)
	}
	if err := chmodSidecars(d.path); err != nil {
		return nil, err
	}

	applied := make([]string, 0, len(results))
	for _, res := range results {
		if res == nil || res.Source == nil {
			continue
		}
		if name := filepath.Base(res.Source.Path); name != "" && name != "." {
			applied = append(applied, name)
		} else {
			applied = append(applied, fmt.Sprintf("%05d", res.Source.Version))
		}
	}
	return applied, nil
}

// Close runs best-effort PRAGMA optimize and closes reader and writer pools without double-closing.
func (d *DB) Close() error {
	if d == nil {
		return nil
	}

	if d.writer != nil {
		optCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		_, _ = d.writer.ExecContext(optCtx, "PRAGMA optimize")
		cancel()
	}

	var errs []error
	if d.reader != nil && d.reader != d.writer {
		if err := d.reader.Close(); err != nil {
			errs = append(errs, fmt.Errorf("close reader: %w", err))
		}
	}
	if d.writer != nil {
		if err := d.writer.Close(); err != nil {
			errs = append(errs, fmt.Errorf("close writer: %w", err))
		}
	}
	return errors.Join(errs...)
}

// Ping verifies both writer and reader pools are reachable.
func (d *DB) Ping(ctx context.Context) error {
	if d == nil || d.writer == nil || d.reader == nil {
		return errors.New("db: nil database")
	}
	if err := d.writer.PingContext(ctx); err != nil {
		return fmt.Errorf("db: ping writer: %w", err)
	}
	if d.reader != d.writer {
		if err := d.reader.PingContext(ctx); err != nil {
			return fmt.Errorf("db: ping reader: %w", err)
		}
	}
	return nil
}

// PingReader verifies the reader pool is reachable.
func (d *DB) PingReader(ctx context.Context) error {
	if d == nil || d.reader == nil {
		return errors.New("db: nil database")
	}
	if err := d.reader.PingContext(ctx); err != nil {
		return fmt.Errorf("db: ping reader: %w", err)
	}
	return nil
}

// ReadQueries returns a sqlc query runner backed by the read-only concurrent reader pool.
func (d *DB) ReadQueries() *sqlcgen.Queries {
	return sqlcgen.New(d.reader)
}

// WriteQueries returns a sqlc query runner backed by the serialized writer pool.
func (d *DB) WriteQueries() *sqlcgen.Queries {
	return sqlcgen.New(d.writer)
}

// ReadTx executes fn inside an atomic read-only transaction on the reader pool.
func (d *DB) ReadTx(ctx context.Context, fn func(q *sqlcgen.Queries) error) error {
	if d == nil || d.reader == nil {
		return errors.New("db: nil database")
	}
	return runTx(ctx, d.reader, &sql.TxOptions{ReadOnly: true}, "read", fn)
}

// WriteTx executes fn inside an atomic immediate transaction on the serialized writer pool.
func (d *DB) WriteTx(ctx context.Context, fn func(q *sqlcgen.Queries) error) error {
	if d == nil || d.writer == nil {
		return errors.New("db: nil database")
	}
	return runTx(ctx, d.writer, nil, "write", fn)
}

func runTx(
	ctx context.Context,
	pool *sql.DB,
	opts *sql.TxOptions,
	label string,
	fn func(q *sqlcgen.Queries) error,
) error {
	if fn == nil {
		return errors.New("db: nil transaction function")
	}

	tx, err := pool.BeginTx(ctx, opts)
	if err != nil {
		return fmt.Errorf("db: begin %s tx: %w", label, err)
	}
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			panic(p)
		}
	}()

	if err := fn(sqlcgen.New(tx)); err != nil {
		if rbErr := tx.Rollback(); rbErr != nil && !errors.Is(rbErr, sql.ErrTxDone) {
			return errors.Join(err, fmt.Errorf("db: rollback %s tx: %w", label, rbErr))
		}
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("db: commit %s tx: %w", label, err)
	}
	return nil
}
