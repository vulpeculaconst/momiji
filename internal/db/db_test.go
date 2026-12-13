package db

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
)

func openTestDB(t *testing.T) (*DB, string) {
	t.Helper()
	ctx := t.Context()
	dbPath := filepath.Join(t.TempDir(), "nested", "momiji.db")

	database, err := Open(ctx, dbPath)
	if err != nil {
		t.Fatalf("Open(%q): %v", dbPath, err)
	}
	t.Cleanup(func() {
		if err := database.Close(); err != nil {
			t.Errorf("Close(): %v", err)
		}
	})

	if err := database.Migrate(ctx); err != nil {
		t.Fatalf("Migrate(): %v", err)
	}
	return database, dbPath
}

func TestOpenRejectsFileURIs(t *testing.T) {
	ctx := t.Context()
	for _, uri := range []string{
		"file:/tmp/evil.db",
		"FILE:momiji.db?_pragma=trusted_schema(1)",
		"  file::memory:?cache=shared  ",
		"",
		"   ",
	} {
		if _, err := Open(ctx, uri); err == nil {
			t.Fatalf("Open(%q) succeeded, expected rejection", uri)
		}
	}
}

func TestOpenAndMigratePragmasAndPermissions(t *testing.T) {
	ctx := t.Context()
	database, dbPath := openTestDB(t)

	if err := database.Ping(ctx); err != nil {
		t.Fatalf("Ping(): %v", err)
	}
	if err := database.PingReader(ctx); err != nil {
		t.Fatalf("PingReader(): %v", err)
	}

	// Verify directory permissions (0700) and file permissions (0600) on DB and sidecars.
	dirInfo, err := os.Stat(filepath.Dir(dbPath))
	if err != nil {
		t.Fatalf("Stat(%q): %v", filepath.Dir(dbPath), err)
	}
	if perm := dirInfo.Mode().Perm(); perm != 0o700 {
		t.Errorf("db parent dir mode = %o, want 0700", perm)
	}

	info, err := os.Stat(dbPath)
	if err != nil {
		t.Fatalf("Stat(%q): %v", dbPath, err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Errorf("db file mode = %o, want 0600", perm)
	}
	for _, suffix := range []string{"-wal", "-shm"} {
		sidecar := dbPath + suffix
		if sInfo, err := os.Stat(sidecar); err == nil {
			if perm := sInfo.Mode().Perm(); perm != 0o600 {
				t.Errorf("%s file mode = %o, want 0600", suffix, perm)
			}
		} else if !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("Stat(%q): %v", sidecar, err)
		}
	}

	var writerMode, readerMode string
	if err := database.writer.QueryRowContext(ctx, "PRAGMA journal_mode;").Scan(&writerMode); err != nil {
		t.Fatalf("writer PRAGMA journal_mode: %v", err)
	}
	if err := database.reader.QueryRowContext(ctx, "PRAGMA journal_mode;").Scan(&readerMode); err != nil {
		t.Fatalf("reader PRAGMA journal_mode: %v", err)
	}
	if strings.ToLower(writerMode) != "wal" {
		t.Errorf("writer journal_mode = %q, want wal", writerMode)
	}
	if strings.ToLower(readerMode) != "wal" {
		t.Errorf("reader journal_mode = %q, want wal", readerMode)
	}

	var writerFK, readerFK int
	if err := database.writer.QueryRowContext(ctx, "PRAGMA foreign_keys;").Scan(&writerFK); err != nil {
		t.Fatalf("writer PRAGMA foreign_keys: %v", err)
	}
	if err := database.reader.QueryRowContext(ctx, "PRAGMA foreign_keys;").Scan(&readerFK); err != nil {
		t.Fatalf("reader PRAGMA foreign_keys: %v", err)
	}
	if writerFK != 1 || readerFK != 1 {
		t.Errorf("foreign_keys = (writer=%d, reader=%d), want (1, 1)", writerFK, readerFK)
	}

	var writerTrusted, readerTrusted int
	if err := database.writer.QueryRowContext(ctx, "PRAGMA trusted_schema;").Scan(&writerTrusted); err != nil {
		t.Fatalf("writer PRAGMA trusted_schema: %v", err)
	}
	if err := database.reader.QueryRowContext(ctx, "PRAGMA trusted_schema;").Scan(&readerTrusted); err != nil {
		t.Fatalf("reader PRAGMA trusted_schema: %v", err)
	}
	if writerTrusted != 0 || readerTrusted != 0 {
		t.Errorf("trusted_schema = (writer=%d, reader=%d), want (0, 0)", writerTrusted, readerTrusted)
	}

	var writerCellCheck, readerCellCheck int
	if err := database.writer.QueryRowContext(ctx, "PRAGMA cell_size_check;").Scan(&writerCellCheck); err != nil {
		t.Fatalf("writer PRAGMA cell_size_check: %v", err)
	}
	if err := database.reader.QueryRowContext(ctx, "PRAGMA cell_size_check;").Scan(&readerCellCheck); err != nil {
		t.Fatalf("reader PRAGMA cell_size_check: %v", err)
	}
	if writerCellCheck != 1 || readerCellCheck != 1 {
		t.Errorf("cell_size_check = (writer=%d, reader=%d), want (1, 1)", writerCellCheck, readerCellCheck)
	}

	var secureDelete, busyTimeout, syncMode, readerQueryOnly int
	if err := database.writer.QueryRowContext(ctx, "PRAGMA secure_delete;").Scan(&secureDelete); err != nil {
		t.Fatalf("writer PRAGMA secure_delete: %v", err)
	}
	if err := database.writer.QueryRowContext(ctx, "PRAGMA busy_timeout;").Scan(&busyTimeout); err != nil {
		t.Fatalf("writer PRAGMA busy_timeout: %v", err)
	}
	if err := database.writer.QueryRowContext(ctx, "PRAGMA synchronous;").Scan(&syncMode); err != nil {
		t.Fatalf("writer PRAGMA synchronous: %v", err)
	}
	if err := database.reader.QueryRowContext(ctx, "PRAGMA query_only;").Scan(&readerQueryOnly); err != nil {
		t.Fatalf("reader PRAGMA query_only: %v", err)
	}
	if secureDelete != 1 || busyTimeout != 5000 || syncMode != 1 || readerQueryOnly != 1 {
		t.Errorf("pragmas = (secure_delete=%d, busy_timeout=%d, synchronous=%d, query_only=%d), want (1, 5000, 1, 1)",
			secureDelete, busyTimeout, syncMode, readerQueryOnly)
	}

	// Pre-existing parent directory with looser 0755 permissions gets tightened to 0700 on Open.
	looseDir := filepath.Join(t.TempDir(), "loose")
	if err := os.MkdirAll(looseDir, 0o755); err != nil {
		t.Fatalf("MkdirAll loose: %v", err)
	}
	_ = os.Chmod(looseDir, 0o755)
	looseDB, err := Open(ctx, filepath.Join(looseDir, "tight.db"))
	if err != nil {
		t.Fatalf("Open(looseDir): %v", err)
	}
	_ = looseDB.Close()
	if looseInfo, err := os.Stat(looseDir); err != nil || looseInfo.Mode().Perm() != 0o700 {
		t.Errorf("loose parent dir mode after Open = %v (err=%v), want 0700", looseInfo.Mode().Perm(), err)
	}

	// Verify reader pool enforces query_only(1) and rejects writes.
	if _, err := database.ReadQueries().CreateSmokeNote(ctx, "must fail on reader"); err == nil {
		t.Fatal("ReadQueries().CreateSmokeNote unexpectedly succeeded on query_only reader pool")
	}

	// Verify idempotent re-migration succeeds cleanly and reports 0 newly applied migrations.
	applied, err := database.MigrateApplied(ctx)
	if err != nil {
		t.Fatalf("second MigrateApplied() failed: %v", err)
	}
	if len(applied) != 0 {
		t.Fatalf("second MigrateApplied() applied = %v, want empty", applied)
	}
}

func TestMigrateAppliedReportsFilenames(t *testing.T) {
	ctx := t.Context()
	dbPath := filepath.Join(t.TempDir(), "applied.db")
	database, err := Open(ctx, dbPath)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() {
		_ = database.Close()
	})

	applied, err := database.MigrateApplied(ctx)
	if err != nil {
		t.Fatalf("MigrateApplied(): %v", err)
	}
	if len(applied) != 4 ||
		applied[0] != "00001_init_smoke_notes.sql" ||
		applied[1] != "00002_init_lexicon.sql" ||
		applied[2] != "00003_init_jobs.sql" ||
		applied[3] != "00004_lexicon_sync_sources.sql" {
		t.Fatalf("MigrateApplied() = %v, want [00001_init_smoke_notes.sql 00002_init_lexicon.sql 00003_init_jobs.sql 00004_lexicon_sync_sources.sql]", applied)
	}
}

func TestOpenMemorySinglePool(t *testing.T) {
	ctx := t.Context()
	database, err := Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("Open(:memory:): %v", err)
	}
	if database.reader != database.writer {
		t.Fatal("expected :memory: DB to share single writer/reader pool")
	}

	if err := database.Migrate(ctx); err != nil {
		_ = database.Close()
		t.Fatalf("Migrate(): %v", err)
	}
	created, err := database.WriteQueries().CreateSmokeNote(ctx, "in-memory note")
	if err != nil {
		_ = database.Close()
		t.Fatalf("CreateSmokeNote(): %v", err)
	}
	notes, err := database.ReadQueries().ListSmokeNotes(ctx)
	if err != nil {
		_ = database.Close()
		t.Fatalf("ListSmokeNotes(): %v", err)
	}
	if len(notes) != 1 || notes[0].ID != created.ID || notes[0].Body != "in-memory note" {
		_ = database.Close()
		t.Fatalf("unexpected notes from :memory: reader: %+v", notes)
	}
	if err := database.PingReader(ctx); err != nil {
		_ = database.Close()
		t.Fatalf("PingReader(:memory:): %v", err)
	}
	// Closing single-pool :memory: DB must not double-close.
	if err := database.Close(); err != nil {
		t.Fatalf("Close(:memory:): %v", err)
	}
	if err := database.PingReader(ctx); err == nil {
		t.Fatal("PingReader after Close() succeeded, expected error")
	}
}

func TestSmokeNoteCRUDAndWriteTx(t *testing.T) {
	ctx := t.Context()
	database, _ := openTestDB(t)

	note1, err := database.WriteQueries().CreateSmokeNote(ctx, "漢字テスト")
	if err != nil {
		t.Fatalf("CreateSmokeNote(1): %v", err)
	}
	if note1.ID <= 0 || note1.Body != "漢字テスト" || note1.CreatedAt <= 0 {
		t.Fatalf("unexpected created note: %+v", note1)
	}

	note2, err := database.WriteQueries().CreateSmokeNote(ctx, "second note")
	if err != nil {
		t.Fatalf("CreateSmokeNote(2): %v", err)
	}

	notes, err := database.ReadQueries().ListSmokeNotes(ctx)
	if err != nil {
		t.Fatalf("ListSmokeNotes(): %v", err)
	}
	if len(notes) != 2 {
		t.Fatalf("len(notes) = %d, want 2", len(notes))
	}
	if notes[0].ID != note2.ID || notes[1].ID != note1.ID {
		t.Fatalf("unexpected ordering (want DESC by id): %+v", notes)
	}

	// Test WriteTx rollback on error.
	sentinel := errors.New("abort tx")
	err = database.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		if _, err := q.CreateSmokeNote(ctx, "should rollback"); err != nil {
			return err
		}
		return sentinel
	})
	if !errors.Is(err, sentinel) {
		t.Fatalf("WriteTx error = %v, want %v", err, sentinel)
	}

	notesAfterRollback, err := database.ReadQueries().ListSmokeNotes(ctx)
	if err != nil {
		t.Fatalf("ListSmokeNotes() after rollback: %v", err)
	}
	if len(notesAfterRollback) != 2 {
		t.Fatalf("len(notes) after rollback = %d, want 2", len(notesAfterRollback))
	}

	// Test WriteTx commit.
	if err := database.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		_, err := q.CreateSmokeNote(ctx, "committed in tx")
		return err
	}); err != nil {
		t.Fatalf("WriteTx commit failed: %v", err)
	}

	rows, err := database.WriteQueries().DeleteSmokeNote(ctx, note1.ID)
	if err != nil {
		t.Fatalf("DeleteSmokeNote(existing): %v", err)
	}
	if rows != 1 {
		t.Fatalf("DeleteSmokeNote(existing) rows = %d, want 1", rows)
	}

	// Deleting a missing ID returns 0 affected rows.
	missingRows, err := database.WriteQueries().DeleteSmokeNote(ctx, 999999)
	if err != nil {
		t.Fatalf("DeleteSmokeNote(missing): %v", err)
	}
	if missingRows != 0 {
		t.Fatalf("DeleteSmokeNote(missing) rows = %d, want 0", missingRows)
	}

	finalNotes, err := database.ReadQueries().ListSmokeNotes(ctx)
	if err != nil {
		t.Fatalf("ListSmokeNotes() final: %v", err)
	}
	if len(finalNotes) != 2 {
		t.Fatalf("len(finalNotes) = %d, want 2", len(finalNotes))
	}
	for _, n := range finalNotes {
		if n.ID == note1.ID {
			t.Fatalf("deleted note %d still present", note1.ID)
		}
	}
}

func TestConcurrentReadsAndSerializedWrites(t *testing.T) {
	ctx := t.Context()
	database, _ := openTestDB(t)

	const writerCount = 4
	const writesPerWriter = 10
	const readerCount = 8
	const readsPerReader = 15

	var wg sync.WaitGroup
	errCh := make(chan error, writerCount+readerCount)

	for w := range writerCount {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for i := range writesPerWriter {
				body := fmt.Sprintf("worker-%d-note-%d", workerID, i)
				if err := database.WriteTx(ctx, func(q *sqlcgen.Queries) error {
					_, err := q.CreateSmokeNote(ctx, body)
					return err
				}); err != nil {
					errCh <- fmt.Errorf("writer %d iter %d: %w", workerID, i, err)
					return
				}
			}
		}(w)
	}

	for r := range readerCount {
		wg.Add(1)
		go func(readerID int) {
			defer wg.Done()
			for i := range readsPerReader {
				if _, err := database.ReadQueries().ListSmokeNotes(ctx); err != nil {
					errCh <- fmt.Errorf("reader %d iter %d: %w", readerID, i, err)
					return
				}
			}
		}(r)
	}

	wg.Wait()
	close(errCh)

	for err := range errCh {
		t.Fatal(err)
	}

	notes, err := database.ReadQueries().ListSmokeNotes(ctx)
	if err != nil {
		t.Fatalf("ListSmokeNotes(): %v", err)
	}
	wantTotal := writerCount * writesPerWriter
	if len(notes) != wantTotal {
		t.Fatalf("len(notes) = %d, want %d", len(notes), wantTotal)
	}
}
