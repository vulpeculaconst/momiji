package db

import (
	"io/fs"
	"path/filepath"
	"testing"

	"github.com/pressly/goose/v3"

	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
)

func TestWaDokuSyncSourceMigrationRoundTrip(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	database, err := Open(ctx, filepath.Join(t.TempDir(), "wadoku_mig.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })

	subFS, err := fs.Sub(migrationsFS, "migrations")
	if err != nil {
		t.Fatalf("fs.Sub: %v", err)
	}
	provider, err := goose.NewProvider(goose.DialectSQLite3, database.writer, subFS)
	if err != nil {
		t.Fatalf("goose.NewProvider: %v", err)
	}

	if _, err := provider.UpTo(ctx, 17); err != nil {
		t.Fatalf("provider.UpTo(17): %v", err)
	}

	wq := database.WriteQueries()
	if err := wq.UpsertSyncSource(ctx, sqlcgen.UpsertSyncSourceParams{
		SourceKey:     "jmdict",
		SourceUrl:     "https://www.edrdg.org/pub/Nihongo/JMdict.gz",
		ContentSha256: "jm-sha",
	}); err != nil {
		t.Fatalf("seed jmdict sync source: %v", err)
	}
	if err := wq.UpsertSyncSource(ctx, sqlcgen.UpsertSyncSourceParams{
		SourceKey:     "kanjivg",
		SourceUrl:     "https://github.com/KanjiVG/kanjivg/releases/download/r20220427/kanjivg-20220427-main.zip",
		ContentSha256: "kvg-sha",
	}); err != nil {
		t.Fatalf("seed kanjivg sync source: %v", err)
	}

	// Up to wadoku migration.
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("provider.Up: %v", err)
	}
	assertNoForeignKeyViolations(ctx, t, database.writer, "after Up(wadoku)")

	// Verify existing rows survived and 'wadoku' inserts succeed.
	if got, err := wq.GetSyncSource(ctx, "jmdict"); err != nil || got.ContentSha256 != "jm-sha" {
		t.Fatalf("GetSyncSource(jmdict) after Up = (%+v, %v), want jm-sha", got, err)
	}
	if err := wq.UpsertSyncSource(ctx, sqlcgen.UpsertSyncSourceParams{
		SourceKey:     "wadoku",
		SourceUrl:     "https://www.wadoku.de/downloads/xml-export/wadoku-xml-latest.tar.xz",
		ContentSha256: "wd-sha",
	}); err != nil {
		t.Fatalf("UpsertSyncSource(wadoku): %v", err)
	}
	if err := wq.UpsertSyncSource(ctx, sqlcgen.UpsertSyncSourceParams{
		SourceKey:     "unknown_source",
		SourceUrl:     "https://example.invalid/unknown",
		ContentSha256: "bad-sha",
	}); err == nil {
		t.Fatal("expected CHECK violation for unknown source_key")
	}

	// DownTo(17) removes 'wadoku' while preserving existing rows.
	if _, err := provider.DownTo(ctx, 17); err != nil {
		t.Fatalf("provider.DownTo(17): %v", err)
	}
	assertNoForeignKeyViolations(ctx, t, database.writer, "after DownTo(17)")

	var wdCnt, jmCnt int
	if err := database.writer.QueryRowContext(ctx, `SELECT COUNT(*) FROM lexicon_sync_sources WHERE source_key = 'wadoku'`).Scan(&wdCnt); err != nil || wdCnt != 0 {
		t.Fatalf("wadoku count after DownTo(17) = (%d, %v), want (0, nil)", wdCnt, err)
	}
	if err := database.writer.QueryRowContext(ctx, `SELECT COUNT(*) FROM lexicon_sync_sources WHERE source_key IN ('jmdict', 'kanjivg')`).Scan(&jmCnt); err != nil || jmCnt != 2 {
		t.Fatalf("surviving source count after DownTo(17) = (%d, %v), want (2, nil)", jmCnt, err)
	}
	if err := wq.UpsertSyncSource(ctx, sqlcgen.UpsertSyncSourceParams{
		SourceKey:     "wadoku",
		SourceUrl:     "https://www.wadoku.de/downloads/xml-export/wadoku-xml-latest.tar.xz",
		ContentSha256: "wd-sha",
	}); err == nil {
		t.Fatal("expected CHECK violation for 'wadoku' after DownTo(17)")
	}

	// Re-Up preserves rows and restores 'wadoku'.
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("provider.Up retry: %v", err)
	}
	assertNoForeignKeyViolations(ctx, t, database.writer, "after re-Up(wadoku)")
	if err := wq.UpsertSyncSource(ctx, sqlcgen.UpsertSyncSourceParams{
		SourceKey:     "wadoku",
		SourceUrl:     "https://www.wadoku.de/downloads/xml-export/wadoku-xml-latest.tar.xz",
		ContentSha256: "wd-sha-2",
	}); err != nil {
		t.Fatalf("UpsertSyncSource(wadoku) after re-Up: %v", err)
	}
}
