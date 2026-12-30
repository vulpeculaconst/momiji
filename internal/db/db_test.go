package db

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/pressly/goose/v3"

	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
)

func openTestDB(t *testing.T) (*DB, string) {
	t.Helper()
	database := openTemplateDB(t)
	return database, database.path
}

func TestOpenRejectsFileURIs(t *testing.T) {
	t.Parallel()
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
	t.Parallel()
	ctx := t.Context()
	dbPath := filepath.Join(t.TempDir(), "nested", "momiji.db")
	database, err := Open(ctx, dbPath)
	if err != nil {
		t.Fatalf("Open(%q): %v", dbPath, err)
	}
	t.Cleanup(func() {
		if closeErr := database.Close(); closeErr != nil {
			t.Errorf("Close(): %v", closeErr)
		}
	})
	if err := database.Migrate(ctx); err != nil {
		t.Fatalf("Migrate(): %v", err)
	}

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
	if _, err := database.ReadQueries().CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{
		PublicID: "reader-write-must-fail",
		Kind:     "radical",
	}); err == nil {
		t.Fatal("ReadQueries().CreateLexiconEntry unexpectedly succeeded on query_only reader pool")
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
	t.Parallel()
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
	if len(applied) != 19 ||
		applied[0] != "00002_init_lexicon.sql" ||
		applied[1] != "00003_init_jobs.sql" ||
		applied[2] != "00004_lexicon_sync_sources.sql" ||
		applied[3] != "00005_init_users_auth.sql" ||
		applied[4] != "00006_init_overlays_collections.sql" ||
		applied[5] != "00007_init_lexicon_fts.sql" ||
		applied[6] != "00008_lexicon_sync_german_sources.sql" ||
		applied[7] != "00009_unify_collections_and_overlays.sql" ||
		applied[8] != "00010_kanji_stroke_order.sql" ||
		applied[9] != "00011_deck_languages_and_overlay_split.sql" ||
		applied[10] != "00012_init_study_sessions.sql" ||
		applied[11] != "00013_init_vocab.sql" ||
		applied[12] != "00014_kanji_vocab_authoring.sql" ||
		applied[13] != "00015_study_vocab_cards.sql" ||
		applied[14] != "00016_study_radical_and_writing_cards.sql" ||
		applied[15] != "00017_collection_item_parent_role.sql" ||
		applied[16] != "00018_add_wadoku_sync_source.sql" ||
		applied[17] != "00019_richtext_v1.sql" ||
		applied[18] != "00020_init_srs.sql" {
		t.Fatalf("MigrateApplied() = %v, want [00002..00020]", applied)
	}
}

func TestCollectionItemParentRoleMigrationRoundTripAndFKCheck(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	database, err := Open(ctx, filepath.Join(t.TempDir(), "parent_role_mig.db"))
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

	// 1. Seed populated DB at v16 (kanji + attached vocab + standalone radical + overlay).
	if _, err := provider.UpTo(ctx, 16); err != nil {
		t.Fatalf("provider.UpTo(16): %v", err)
	}

	var userID, colID, kSeaID, kDelID, radWaterID, vKaigaiID int64
	if err := database.writer.QueryRowContext(ctx, `
		INSERT INTO users (public_id, username, username_norm, global_role, password_hash)
		VALUES ('usrProle00000001', 'alice', 'alice', 'user', 'hash')
		RETURNING id`).Scan(&userID); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	if err := database.writer.QueryRowContext(ctx, `
		INSERT INTO collections (public_id, owner_user_id, visibility, title, primary_locale, default_include_components, default_skip_earlier_items)
		VALUES ('colProle00000001', ?, 'private', 'Deck', 'en', 'direct', 1)
		RETURNING id`, userID).Scan(&colID); err != nil {
		t.Fatalf("seed collection: %v", err)
	}
	if err := database.writer.QueryRowContext(ctx, `INSERT INTO lexicon_entries (public_id, kind) VALUES ('kanProleSea00001', 'kanji') RETURNING id`).Scan(&kSeaID); err != nil {
		t.Fatalf("seed kSea: %v", err)
	}
	if _, err := database.writer.ExecContext(ctx, `INSERT INTO kanji (id, character, stroke_count) VALUES (?, '海', 9)`, kSeaID); err != nil {
		t.Fatalf("insert kSea: %v", err)
	}
	if err := database.writer.QueryRowContext(ctx, `INSERT INTO lexicon_entries (public_id, kind) VALUES ('kanProleDel00001', 'kanji') RETURNING id`).Scan(&kDelID); err != nil {
		t.Fatalf("seed kDel: %v", err)
	}
	if _, err := database.writer.ExecContext(ctx, `INSERT INTO kanji (id, character, stroke_count) VALUES (?, '池', 6)`, kDelID); err != nil {
		t.Fatalf("insert kDel: %v", err)
	}
	if err := database.writer.QueryRowContext(ctx, `INSERT INTO lexicon_entries (public_id, kind) VALUES ('radProleWater001', 'radical') RETURNING id`).Scan(&radWaterID); err != nil {
		t.Fatalf("seed radWater: %v", err)
	}
	if _, err := database.writer.ExecContext(ctx, `INSERT INTO radicals (id, slug, character, stroke_count) VALUES (?, 'water-drops', '氵', 3)`, radWaterID); err != nil {
		t.Fatalf("insert radWater: %v", err)
	}
	if err := database.writer.QueryRowContext(ctx, `INSERT INTO lexicon_entries (public_id, kind) VALUES ('vocProleKaigai01', 'vocab') RETURNING id`).Scan(&vKaigaiID); err != nil {
		t.Fatalf("seed vKaigai: %v", err)
	}
	if _, err := database.writer.ExecContext(ctx, `INSERT INTO vocab (id, display_form, primary_reading, is_common, frequency_sort_key) VALUES (?, '海外', 'かいがい', 1, 100)`, vKaigaiID); err != nil {
		t.Fatalf("insert vKaigai: %v", err)
	}

	if _, err := database.writer.ExecContext(ctx, `INSERT INTO collection_items (collection_id, entry_id, parent_entry_id, sort_order) VALUES (?, ?, NULL, 0)`, colID, kSeaID); err != nil {
		t.Fatalf("insert item kSea: %v", err)
	}
	if _, err := database.writer.ExecContext(ctx, `INSERT INTO collection_items (collection_id, entry_id, parent_entry_id, sort_order) VALUES (?, ?, ?, 1)`, colID, vKaigaiID, kSeaID); err != nil {
		t.Fatalf("insert item vKaigai: %v", err)
	}
	if _, err := database.writer.ExecContext(ctx, `INSERT INTO collection_items (collection_id, entry_id, parent_entry_id, sort_order) VALUES (?, ?, NULL, 2)`, colID, radWaterID); err != nil {
		t.Fatalf("insert item radWater: %v", err)
	}
	if _, err := database.writer.ExecContext(ctx, `INSERT INTO collection_items (collection_id, entry_id, parent_entry_id, sort_order) VALUES (?, ?, NULL, 3)`, colID, kDelID); err != nil {
		t.Fatalf("insert item kDel: %v", err)
	}
	if _, err := database.writer.ExecContext(ctx, `
		INSERT INTO collection_item_overlay_translations (collection_id, entry_id, locale, meaning_mnemonic)
		VALUES (?, ?, 'en', 'across the sea')`, colID, vKaigaiID); err != nil {
		t.Fatalf("seed overlay translation: %v", err)
	}
	if _, err := database.writer.ExecContext(ctx, `
		INSERT INTO collection_item_overlay_synonyms (collection_id, entry_id, locale, synonym_norm, synonym, sort_order)
		VALUES (?, ?, 'en', 'abroad', 'abroad', 0)`, colID, vKaigaiID); err != nil {
		t.Fatalf("seed overlay synonym: %v", err)
	}
	if _, err := database.writer.ExecContext(ctx, `
		INSERT INTO collection_item_overlay_reading_rules (collection_id, entry_id, reading_type, reading, okurigana)
		VALUES (?, ?, 'vocab', 'かいがい', '')`, colID, vKaigaiID); err != nil {
		t.Fatalf("seed overlay reading rule: %v", err)
	}
	if _, err := database.writer.ExecContext(ctx, `
		INSERT INTO collection_item_overlay_custom_readings (collection_id, entry_id, reading_type, reading, okurigana)
		VALUES (?, ?, 'vocab', 'かいがい', '')`, colID, vKaigaiID); err != nil {
		t.Fatalf("seed overlay custom reading: %v", err)
	}
	if _, err := database.writer.ExecContext(ctx, `
		INSERT INTO collection_item_overlay_meaning_rules (collection_id, entry_id, locale, meaning_norm)
		VALUES (?, ?, 'en', 'overseas')`, colID, vKaigaiID); err != nil {
		t.Fatalf("seed overlay meaning rule: %v", err)
	}

	assertAllOverlaysPresent := func(stage string) {
		t.Helper()
		for _, tbl := range []string{
			"collection_item_overlay_translations",
			"collection_item_overlay_synonyms",
			"collection_item_overlay_reading_rules",
			"collection_item_overlay_custom_readings",
			"collection_item_overlay_meaning_rules",
		} {
			var cnt int
			if err := database.writer.QueryRowContext(ctx, `SELECT COUNT(*) FROM `+tbl+` WHERE collection_id = ? AND entry_id = ?`, colID, vKaigaiID).Scan(&cnt); err != nil || cnt != 1 {
				t.Fatalf("%s: overlay table %s count = (%d, %v), want (1, nil)", stage, tbl, cnt, err)
			}
		}
	}

	// 2. Migrate Up to 17 and verify backfilled parent_role, all 5 overlays, + 0 FK violations.
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("provider.Up(17): %v", err)
	}
	assertNoForeignKeyViolations(ctx, t, database.writer, "after Up(17)")
	assertAllOverlaysPresent("after Up(17)")

	wq := database.WriteQueries()
	vItem, err := wq.GetCollectionItem(ctx, sqlcgen.GetCollectionItemParams{CollectionID: colID, EntryID: vKaigaiID})
	if err != nil {
		t.Fatalf("GetCollectionItem(vKaigai): %v", err)
	}
	if !vItem.ParentRole.Valid || vItem.ParentRole.String != "vocab" {
		t.Fatalf("expected backfilled parent_role='vocab', got %+v", vItem.ParentRole)
	}
	kItem, err := wq.GetCollectionItem(ctx, sqlcgen.GetCollectionItemParams{CollectionID: colID, EntryID: kSeaID})
	if err != nil {
		t.Fatalf("GetCollectionItem(kSea): %v", err)
	}
	if kItem.ParentRole.Valid {
		t.Fatalf("expected NULL parent_role on top-level kanji, got %+v", kItem.ParentRole)
	}

	// 3. Verify CHECK constraint rejects mismatched (parent_entry_id, parent_role) pairs.
	if _, err := database.writer.ExecContext(ctx, `UPDATE collection_items SET parent_entry_id = ?, parent_role = NULL WHERE collection_id = ? AND entry_id = ?`, kSeaID, colID, radWaterID); err == nil {
		t.Fatal("expected CHECK failure for non-null parent_entry_id with NULL parent_role")
	}
	if _, err := database.writer.ExecContext(ctx, `UPDATE collection_items SET parent_entry_id = NULL, parent_role = 'component' WHERE collection_id = ? AND entry_id = ?`, colID, radWaterID); err == nil {
		t.Fatal("expected CHECK failure for NULL parent_entry_id with non-null parent_role")
	}
	if _, err := database.writer.ExecContext(ctx, `UPDATE collection_items SET parent_entry_id = ?, parent_role = 'bogus' WHERE collection_id = ? AND entry_id = ?`, kSeaID, colID, radWaterID); err == nil {
		t.Fatal("expected CHECK failure for invalid parent_role enum")
	}

	// Valid component attachment under kDel, then canonical kanji delete clears BOTH parent_entry_id & parent_role.
	if _, err := wq.UpdateCollectionItemParent(ctx, sqlcgen.UpdateCollectionItemParentParams{
		ParentEntryID: sql.NullInt64{Int64: kDelID, Valid: true},
		ParentRole:    sql.NullString{String: "component", Valid: true},
		UpdatedAt:     1000,
		CollectionID:  colID,
		EntryID:       radWaterID,
	}); err != nil {
		t.Fatalf("attach radWater under kDel: %v", err)
	}
	if _, err := wq.DeleteLexiconEntryByPublicID(ctx, sqlcgen.DeleteLexiconEntryByPublicIDParams{
		PublicID: "kanProleDel00001", Kind: "kanji",
	}); err != nil {
		t.Fatalf("canonical kanji delete with attached component failed: %v", err)
	}
	assertNoForeignKeyViolations(ctx, t, database.writer, "after canonical kanji delete with component child")
	radAfterDel, err := wq.GetCollectionItem(ctx, sqlcgen.GetCollectionItemParams{CollectionID: colID, EntryID: radWaterID})
	if err != nil {
		t.Fatalf("GetCollectionItem(radWater): %v", err)
	}
	if radAfterDel.ParentEntryID.Valid || radAfterDel.ParentRole.Valid {
		t.Fatalf("expected radWater detached after canonical kanji delete, got parent=%v role=%v", radAfterDel.ParentEntryID, radAfterDel.ParentRole)
	}

	// Direct DELETE FROM kanji trigger clears BOTH parent_entry_id & parent_role atomically.
	var kDirectDelID int64
	if err := database.writer.QueryRowContext(ctx, `INSERT INTO lexicon_entries (public_id, kind) VALUES ('kanProleDirDel01', 'kanji') RETURNING id`).Scan(&kDirectDelID); err != nil {
		t.Fatalf("seed kDirectDel entry: %v", err)
	}
	if _, err := database.writer.ExecContext(ctx, `INSERT INTO kanji (id, character, stroke_count) VALUES (?, '川', 3)`, kDirectDelID); err != nil {
		t.Fatalf("insert kDirectDel: %v", err)
	}
	if _, err := database.writer.ExecContext(ctx, `INSERT INTO collection_items (collection_id, entry_id, parent_entry_id, parent_role, sort_order) VALUES (?, ?, NULL, NULL, 4)`, colID, kDirectDelID); err != nil {
		t.Fatalf("insert item kDirectDel: %v", err)
	}
	if _, err := wq.UpdateCollectionItemParent(ctx, sqlcgen.UpdateCollectionItemParentParams{
		ParentEntryID: sql.NullInt64{Int64: kDirectDelID, Valid: true},
		ParentRole:    sql.NullString{String: "component", Valid: true},
		UpdatedAt:     1001,
		CollectionID:  colID,
		EntryID:       radWaterID,
	}); err != nil {
		t.Fatalf("attach radWater under kDirectDel: %v", err)
	}
	if _, err := database.writer.ExecContext(ctx, `DELETE FROM kanji WHERE id = ?`, kDirectDelID); err != nil {
		t.Fatalf("direct DELETE FROM kanji with attached component failed: %v", err)
	}
	assertNoForeignKeyViolations(ctx, t, database.writer, "after direct DELETE FROM kanji with component child")
	radAfterDirectDel, err := wq.GetCollectionItem(ctx, sqlcgen.GetCollectionItemParams{CollectionID: colID, EntryID: radWaterID})
	if err != nil {
		t.Fatalf("GetCollectionItem(radWater) after direct DELETE FROM kanji: %v", err)
	}
	if radAfterDirectDel.ParentEntryID.Valid || radAfterDirectDel.ParentRole.Valid {
		t.Fatalf("expected radWater detached after direct DELETE FROM kanji, got parent=%v role=%v", radAfterDirectDel.ParentEntryID, radAfterDirectDel.ParentRole)
	}

	// Collection cascade delete succeeds with parent_role='component' items present.
	var tmpColID int64
	if err := database.writer.QueryRowContext(ctx, `
		INSERT INTO collections (public_id, owner_user_id, visibility, title, primary_locale, default_include_components, default_skip_earlier_items)
		VALUES ('colProleTmp00001', ?, 'private', 'Temp Deck', 'en', 'direct', 1)
		RETURNING id`, userID).Scan(&tmpColID); err != nil {
		t.Fatalf("seed tmp collection: %v", err)
	}
	if _, err := database.writer.ExecContext(ctx, `INSERT INTO collection_items (collection_id, entry_id, parent_entry_id, parent_role, sort_order) VALUES (?, ?, NULL, NULL, 0)`, tmpColID, kSeaID); err != nil {
		t.Fatalf("insert tmp parent kSea: %v", err)
	}
	if _, err := database.writer.ExecContext(ctx, `INSERT INTO collection_items (collection_id, entry_id, parent_entry_id, parent_role, sort_order) VALUES (?, ?, ?, 'component', 1)`, tmpColID, radWaterID, kSeaID); err != nil {
		t.Fatalf("insert tmp component child radWater: %v", err)
	}
	if _, err := wq.DeleteCollectionByID(ctx, tmpColID); err != nil {
		t.Fatalf("DeleteCollectionByID with component child failed: %v", err)
	}
	assertNoForeignKeyViolations(ctx, t, database.writer, "after collection cascade delete with component child")
	var tmpItemCnt int
	if err := database.writer.QueryRowContext(ctx, `SELECT COUNT(*) FROM collection_items WHERE collection_id = ?`, tmpColID).Scan(&tmpItemCnt); err != nil || tmpItemCnt != 0 {
		t.Fatalf("expected 0 collection_items after cascade delete, got (%d, %v)", tmpItemCnt, err)
	}

	// Re-attach radWater under kSea as 'component' before DownTo(16).
	if _, err := wq.UpdateCollectionItemParent(ctx, sqlcgen.UpdateCollectionItemParentParams{
		ParentEntryID: sql.NullInt64{Int64: kSeaID, Valid: true},
		ParentRole:    sql.NullString{String: "component", Valid: true},
		UpdatedAt:     1002,
		CollectionID:  colID,
		EntryID:       radWaterID,
	}); err != nil {
		t.Fatalf("attach radWater under kSea: %v", err)
	}

	// 4. DownTo(16): detaches component child, preserves vocab parent_entry_id + all 5 overlays, 0 FK violations.
	if _, err := provider.DownTo(ctx, 16); err != nil {
		t.Fatalf("provider.DownTo(16): %v", err)
	}
	assertNoForeignKeyViolations(ctx, t, database.writer, "after DownTo(16)")
	if tableHasColumn(ctx, t, database.writer, "collection_items", "parent_role") {
		t.Fatal("expected parent_role column removed on DownTo(16)")
	}
	var vocabParent, radParent sql.NullInt64
	if err := database.writer.QueryRowContext(ctx, `SELECT parent_entry_id FROM collection_items WHERE collection_id = ? AND entry_id = ?`, colID, vKaigaiID).Scan(&vocabParent); err != nil || !vocabParent.Valid || vocabParent.Int64 != kSeaID {
		t.Fatalf("expected vocab parent_entry_id preserved on DownTo(16), got (%v, %v)", vocabParent, err)
	}
	if err := database.writer.QueryRowContext(ctx, `SELECT parent_entry_id FROM collection_items WHERE collection_id = ? AND entry_id = ?`, colID, radWaterID).Scan(&radParent); err != nil || radParent.Valid {
		t.Fatalf("expected component parent_entry_id cleared on DownTo(16), got (%v, %v)", radParent, err)
	}
	assertAllOverlaysPresent("after DownTo(16)")

	// 5. Re-Up to 17 and verify 0 FK violations, all 5 overlays, + column restored.
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("provider.Up(17) retry: %v", err)
	}
	assertNoForeignKeyViolations(ctx, t, database.writer, "after re-Up(17)")
	assertAllOverlaysPresent("after re-Up(17)")
	if !tableHasColumn(ctx, t, database.writer, "collection_items", "parent_role") {
		t.Fatal("expected parent_role column restored on re-Up(17)")
	}
}

func insertTestRadical(ctx context.Context, q *sqlcgen.Queries, publicID, slug, char string, strokes int64) (sqlcgen.LexiconEntry, error) {
	entry, err := q.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{
		PublicID: publicID,
		Kind:     "radical",
	})
	if err != nil {
		return sqlcgen.LexiconEntry{}, err
	}
	var charNull sql.NullString
	if char != "" {
		charNull = sql.NullString{String: char, Valid: true}
	}
	if _, err := q.CreateRadical(ctx, sqlcgen.CreateRadicalParams{
		ID:           entry.ID,
		Slug:         slug,
		Character:    charNull,
		StrokeCount:  strokes,
		JapaneseName: slug,
	}); err != nil {
		return sqlcgen.LexiconEntry{}, err
	}
	return entry, nil
}

func TestOpenMemorySinglePool(t *testing.T) {
	t.Parallel()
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
	created, err := insertTestRadical(ctx, database.WriteQueries(), "rad-mem-01", "fire", "火", 4)
	if err != nil {
		_ = database.Close()
		t.Fatalf("insertTestRadical(): %v", err)
	}
	radicals, err := database.ReadQueries().ListRadicals(ctx, sqlcgen.ListRadicalsParams{Limit: 10})
	if err != nil {
		_ = database.Close()
		t.Fatalf("ListRadicals(): %v", err)
	}
	if len(radicals) != 1 || radicals[0].ID != created.ID || radicals[0].PublicID != "rad-mem-01" || radicals[0].Slug != "fire" {
		_ = database.Close()
		t.Fatalf("unexpected radicals from :memory: reader: %+v", radicals)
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

func TestLexiconEntryCRUDAndWriteTx(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	database, _ := openTestDB(t)

	entry1, err := insertTestRadical(ctx, database.WriteQueries(), "rad-01", "kanji-test", "漢", 13)
	if err != nil {
		t.Fatalf("insertTestRadical(1): %v", err)
	}
	if entry1.ID <= 0 || entry1.PublicID != "rad-01" || entry1.Kind != "radical" || entry1.CreatedAt <= 0 {
		t.Fatalf("unexpected created lexicon entry: %+v", entry1)
	}

	entry2, err := insertTestRadical(ctx, database.WriteQueries(), "rad-02", "water", "水", 4)
	if err != nil {
		t.Fatalf("insertTestRadical(2): %v", err)
	}

	radicals, err := database.ReadQueries().ListRadicals(ctx, sqlcgen.ListRadicalsParams{Limit: 10})
	if err != nil {
		t.Fatalf("ListRadicals(): %v", err)
	}
	if len(radicals) != 2 {
		t.Fatalf("len(radicals) = %d, want 2", len(radicals))
	}
	if radicals[0].ID != entry1.ID || radicals[1].ID != entry2.ID {
		t.Fatalf("unexpected ordering (want ASC by public_id): %+v", radicals)
	}

	// Test WriteTx rollback on error.
	sentinel := errors.New("abort tx")
	err = database.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		if _, err := insertTestRadical(ctx, q, "rad-rollback", "rollback", "土", 3); err != nil {
			return err
		}
		return sentinel
	})
	if !errors.Is(err, sentinel) {
		t.Fatalf("WriteTx error = %v, want %v", err, sentinel)
	}

	radicalsAfterRollback, err := database.ReadQueries().ListRadicals(ctx, sqlcgen.ListRadicalsParams{Limit: 10})
	if err != nil {
		t.Fatalf("ListRadicals() after rollback: %v", err)
	}
	if len(radicalsAfterRollback) != 2 {
		t.Fatalf("len(radicals) after rollback = %d, want 2", len(radicalsAfterRollback))
	}

	// Test WriteTx commit.
	if err := database.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		_, err := insertTestRadical(ctx, q, "rad-03", "tree", "木", 4)
		return err
	}); err != nil {
		t.Fatalf("WriteTx commit failed: %v", err)
	}

	rows, err := database.WriteQueries().DeleteLexiconEntryByPublicID(ctx, sqlcgen.DeleteLexiconEntryByPublicIDParams{
		PublicID: entry1.PublicID,
		Kind:     "radical",
	})
	if err != nil {
		t.Fatalf("DeleteLexiconEntryByPublicID(existing): %v", err)
	}
	if rows != 1 {
		t.Fatalf("DeleteLexiconEntryByPublicID(existing) rows = %d, want 1", rows)
	}

	// Deleting a missing public_id returns 0 affected rows.
	missingRows, err := database.WriteQueries().DeleteLexiconEntryByPublicID(ctx, sqlcgen.DeleteLexiconEntryByPublicIDParams{
		PublicID: "rad-missing",
		Kind:     "radical",
	})
	if err != nil {
		t.Fatalf("DeleteLexiconEntryByPublicID(missing): %v", err)
	}
	if missingRows != 0 {
		t.Fatalf("DeleteLexiconEntryByPublicID(missing) rows = %d, want 0", missingRows)
	}

	if _, err := database.ReadQueries().GetRadicalByPublicID(ctx, entry1.PublicID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("GetRadicalByPublicID(%q) after delete = %v, want sql.ErrNoRows", entry1.PublicID, err)
	}

	finalRadicals, err := database.ReadQueries().ListRadicals(ctx, sqlcgen.ListRadicalsParams{Limit: 10})
	if err != nil {
		t.Fatalf("ListRadicals() final: %v", err)
	}
	if len(finalRadicals) != 2 {
		t.Fatalf("len(finalRadicals) = %d, want 2", len(finalRadicals))
	}
	for _, r := range finalRadicals {
		if r.ID == entry1.ID {
			t.Fatalf("deleted radical %d still present", entry1.ID)
		}
	}
}

func TestConcurrentReadsAndSerializedWrites(t *testing.T) {
	t.Parallel()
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
				publicID := fmt.Sprintf("w%02d-r%02d", workerID, i)
				slug := fmt.Sprintf("slug-%02d-%02d", workerID, i)
				strokes := int64((i % 10) + 1)
				if err := database.WriteTx(ctx, func(q *sqlcgen.Queries) error {
					_, err := insertTestRadical(ctx, q, publicID, slug, "", strokes)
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
				if _, err := database.ReadQueries().ListRadicals(ctx, sqlcgen.ListRadicalsParams{Limit: 50}); err != nil {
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

	radicals, err := database.ReadQueries().ListRadicals(ctx, sqlcgen.ListRadicalsParams{Limit: 100})
	if err != nil {
		t.Fatalf("ListRadicals(): %v", err)
	}
	wantTotal := writerCount * writesPerWriter
	if len(radicals) != wantTotal {
		t.Fatalf("len(radicals) = %d, want %d", len(radicals), wantTotal)
	}
}

func TestUserIDValidation(t *testing.T) {
	t.Parallel()
	if _, err := NewUserID(0); !errors.Is(err, ErrInvalidUserID) {
		t.Fatalf("NewUserID(0) err = %v, want ErrInvalidUserID", err)
	}
	if _, err := NewUserID(-5); !errors.Is(err, ErrInvalidUserID) {
		t.Fatalf("NewUserID(-5) err = %v, want ErrInvalidUserID", err)
	}
	var zero UserID
	if zero.Valid() || zero.Int64() != 0 {
		t.Fatalf("zero UserID = (%v, %d), want (false, 0)", zero.Valid(), zero.Int64())
	}
	uid, err := NewUserID(42)
	if err != nil || !uid.Valid() || uid.Int64() != 42 {
		t.Fatalf("NewUserID(42) = (%+v, %v), want valid 42", uid, err)
	}
}

func TestMigration00005UpDownRoundTripAndCascades(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	database, _ := openTestDB(t)

	// Verify cascades: creating user, session, reset token, invite, system job, user job.
	userRow, err := database.WriteQueries().CreateUser(ctx, sqlcgen.CreateUserParams{
		PublicID:           "usrTest000000001",
		Username:           "alice",
		UsernameNorm:       "alice",
		DisplayName:        "Alice",
		GlobalRole:         "admin",
		PasswordHash:       sql.NullString{String: "$argon2id$v=19$m=65536,t=2,p=1$salt$hash", Valid: true},
		PasswordUpdatedAt:  sql.NullInt64{Int64: 1000, Valid: true},
		MustChangePassword: 0,
	})
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}

	sessDigest := sha256.Sum256([]byte("session-token-1"))
	if _, err := database.WriteQueries().CreateSession(ctx, sqlcgen.CreateSessionParams{
		PublicID:      "sesTest000000001",
		UserID:        userRow.ID,
		TokenHash:     sessDigest[:],
		Kind:          "web",
		AuthMethod:    "password",
		CreatedAt:     1000,
		LastSeenAt:    1000,
		IdleExpiresAt: 2000,
		ExpiresAt:     3000,
	}); err != nil {
		t.Fatalf("CreateSession: %v", err)
	}

	resetDigest := sha256.Sum256([]byte("reset-token-1"))
	if _, err := database.WriteQueries().CreatePasswordResetToken(ctx, sqlcgen.CreatePasswordResetTokenParams{
		PublicID:        "rstTest000000001",
		UserID:          userRow.ID,
		TokenHash:       resetDigest[:],
		Source:          "cli",
		CreatedByUserID: sql.NullInt64{Int64: userRow.ID, Valid: true},
		ExpiresAt:       2000,
		CreatedAt:       1000,
	}); err != nil {
		t.Fatalf("CreatePasswordResetToken: %v", err)
	}

	inviteDigest := sha256.Sum256([]byte("invite-token-1"))
	if _, err := database.WriteQueries().CreateRegistrationInvite(ctx, sqlcgen.CreateRegistrationInviteParams{
		PublicID:        "invTest000000001",
		TokenHash:       inviteDigest[:],
		GrantedRole:     "user",
		CreatedByUserID: sql.NullInt64{Int64: userRow.ID, Valid: true},
		CreatedAt:       1000,
	}); err != nil {
		t.Fatalf("CreateRegistrationInvite: %v", err)
	}

	// System job + user-owned job.
	if _, err := database.WriteQueries().CreateJobRun(ctx, sqlcgen.CreateJobRunParams{
		PublicID:   "jobSystem0000001",
		JobType:    "lexicon.sync",
		Trigger:    "cli",
		Status:     "succeeded",
		ParamsJson: "{}",
	}); err != nil {
		t.Fatalf("CreateJobRun(system): %v", err)
	}
	if _, err := database.WriteQueries().CreateJobRun(ctx, sqlcgen.CreateJobRunParams{
		PublicID:    "jobUser000000001",
		JobType:     "user.export",
		Trigger:     "api",
		Status:      "succeeded",
		ParamsJson:  "{}",
		OwnerUserID: sql.NullInt64{Int64: userRow.ID, Valid: true},
	}); err != nil {
		t.Fatalf("CreateJobRun(user): %v", err)
	}

	// Deleting user cascades sessions, reset_tokens, and user-owned job_runs, while SET NULL on invites.
	if _, err := database.writer.ExecContext(ctx, "DELETE FROM users WHERE id = ?", userRow.ID); err != nil {
		t.Fatalf("DELETE FROM users: %v", err)
	}

	if _, err := database.ReadQueries().GetSessionWithUserByTokenHash(ctx, sessDigest[:]); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected session cascaded, got err = %v", err)
	}
	if _, err := database.ReadQueries().GetPasswordResetTokenByHash(ctx, resetDigest[:]); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected reset token cascaded, got err = %v", err)
	}
	if _, err := database.ReadQueries().GetJobRunByPublicID(ctx, "jobUser000000001"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected user job cascaded, got err = %v", err)
	}
	if _, err := database.ReadQueries().GetJobRunByPublicID(ctx, "jobSystem0000001"); err != nil {
		t.Fatalf("expected system job preserved, got err = %v", err)
	}
	inv, err := database.ReadQueries().GetRegistrationInviteByPublicID(ctx, "invTest000000001")
	if err != nil {
		t.Fatalf("GetRegistrationInviteByPublicID: %v", err)
	}
	if inv.CreatedByUserID.Valid {
		t.Fatalf("expected invite created_by_user_id SET NULL, got %+v", inv.CreatedByUserID)
	}

	// Verify Down -> Up round-trip of 00005 preserves system job_runs.
	subFS, err := fs.Sub(migrationsFS, "migrations")
	if err != nil {
		t.Fatalf("fs.Sub: %v", err)
	}
	provider, err := goose.NewProvider(goose.DialectSQLite3, database.writer, subFS)
	if err != nil {
		t.Fatalf("goose.NewProvider: %v", err)
	}
	if _, err := provider.DownTo(ctx, 4); err != nil {
		t.Fatalf("goose DownTo(4): %v", err)
	}
	var sysJobCount int
	if err := database.writer.QueryRowContext(ctx, "SELECT COUNT(*) FROM job_runs WHERE public_id = 'jobSystem0000001'").Scan(&sysJobCount); err != nil {
		t.Fatalf("count system job after down: %v", err)
	}
	if sysJobCount != 1 {
		t.Fatalf("sysJobCount after down = %d, want 1", sysJobCount)
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("goose Up after DownTo(4): %v", err)
	}
}
