package db

import (
	"database/sql"
	"io/fs"
	"path/filepath"
	"testing"

	"github.com/pressly/goose/v3"

	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
)

func TestStudySessionsMigrationAndConstraints(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	database, err := Open(ctx, filepath.Join(t.TempDir(), "study_mig.db"))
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

	// Migrate to version 11 first, seed user + collection + kanji, then migrate up to 12.
	if _, err := provider.UpTo(ctx, 11); err != nil {
		t.Fatalf("provider.UpTo(11): %v", err)
	}

	var aliceID, bobID int64
	if err := database.writer.QueryRowContext(ctx, `
		INSERT INTO users (public_id, username, username_norm, global_role, password_hash)
		VALUES ('usr_alice000001', 'alice', 'alice', 'user', 'hash')
		RETURNING id`).Scan(&aliceID); err != nil {
		t.Fatalf("seed alice: %v", err)
	}
	if err := database.writer.QueryRowContext(ctx, `
		INSERT INTO users (public_id, username, username_norm, global_role, password_hash)
		VALUES ('usr_bob00000002', 'bob', 'bob', 'user', 'hash')
		RETURNING id`).Scan(&bobID); err != nil {
		t.Fatalf("seed bob: %v", err)
	}

	var colID int64
	if err := database.writer.QueryRowContext(ctx, `
		INSERT INTO collections (public_id, owner_user_id, visibility, title, primary_locale, default_include_components, default_skip_earlier_items)
		VALUES ('col_study000001', ?, 'private', 'Genki 1', 'en', 'direct', 1)
		RETURNING id`, aliceID).Scan(&colID); err != nil {
		t.Fatalf("seed collection: %v", err)
	}

	var entryID int64
	if err := database.writer.QueryRowContext(ctx, `
		INSERT INTO lexicon_entries (public_id, kind)
		VALUES ('kan_sun00000001', 'kanji')
		RETURNING id`).Scan(&entryID); err != nil {
		t.Fatalf("seed entry: %v", err)
	}

	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("provider.Up (to 12): %v", err)
	}

	wq := database.WriteQueries()
	now := int64(1_760_000_000)

	sess, err := wq.CreateStudySession(ctx, sqlcgen.CreateStudySessionParams{
		PublicID:           "std_sess0000001",
		UserID:             aliceID,
		Kind:               "adhoc",
		Status:             "active",
		SourceKind:         "collection",
		SourceCollectionID: sql.NullInt64{Int64: colID, Valid: true},
		SourceMetaJson:     `{"kind":"collection","collectionId":"col_study000001"}`,
		ConfigJson:         `{"order":"deck_interleaved","retryMissed":true}`,
		TotalCards:         2,
		CreatedAt:          now,
		UpdatedAt:          now,
		LastActivityAt:     now,
		ExpiresAt:          now + 3600,
	})
	if err != nil {
		t.Fatalf("CreateStudySession: %v", err)
	}

	// CHECK constraint: cleared_cards + failed_cards <= total_cards.
	if _, err := database.writer.ExecContext(ctx, `
		UPDATE study_sessions SET cleared_cards = 2, failed_cards = 1 WHERE id = ?`, sess.ID); err == nil {
		t.Fatal("expected CHECK constraint failure for cleared_cards + failed_cards > total_cards")
	}
	// CHECK constraint: first_try_correct_cards <= cleared_cards.
	if _, err := database.writer.ExecContext(ctx, `
		UPDATE study_sessions SET cleared_cards = 0, first_try_correct_cards = 1 WHERE id = ?`, sess.ID); err == nil {
		t.Fatal("expected CHECK constraint failure for first_try_correct_cards > cleared_cards")
	}

	// Composite FK constraint: cannot insert a card owned by bob into alice's session.
	if err := wq.CreateStudySessionCard(ctx, sqlcgen.CreateStudySessionCardParams{
		PublicID:                 "scd_crossuser01",
		SessionID:                sess.ID,
		UserID:                   bobID,
		QueuePosition:            0,
		CardType:                 "kanji_meaning",
		FacetKey:                 "meaning",
		EntryID:                  sql.NullInt64{Int64: entryID, Valid: true},
		EntryPublicID:            "kan_sun00000001",
		EntryKind:                "kanji",
		SourceCollectionID:       sql.NullInt64{Int64: colID, Valid: true},
		SourceCollectionPublicID: sql.NullString{String: "col_study000001", Valid: true},
		PayloadVersion:           1,
		PayloadJson:              `{}`,
	}); err == nil {
		t.Fatal("expected composite FK failure for cross-user card insert")
	}

	// Valid card inserts (non-unique queue_position allows duplicate transient positions during shifts).
	if err := wq.CreateStudySessionCard(ctx, sqlcgen.CreateStudySessionCardParams{
		PublicID:                 "scd_valid000001",
		SessionID:                sess.ID,
		UserID:                   aliceID,
		QueuePosition:            0,
		CardType:                 "kanji_meaning",
		FacetKey:                 "meaning",
		EntryID:                  sql.NullInt64{Int64: entryID, Valid: true},
		EntryPublicID:            "kan_sun00000001",
		EntryKind:                "kanji",
		SourceCollectionID:       sql.NullInt64{Int64: colID, Valid: true},
		SourceCollectionPublicID: sql.NullString{String: "col_study000001", Valid: true},
		PayloadVersion:           1,
		PayloadJson:              `{}`,
	}); err != nil {
		t.Fatalf("CreateStudySessionCard c1: %v", err)
	}
	c1, err := wq.GetOwnStudySessionCardByPublicID(ctx, sqlcgen.GetOwnStudySessionCardByPublicIDParams{
		SessionID: sess.ID,
		UserID:    aliceID,
		PublicID:  "scd_valid000001",
	})
	if err != nil {
		t.Fatalf("GetOwnStudySessionCardByPublicID c1: %v", err)
	}
	if err := wq.CreateStudySessionCard(ctx, sqlcgen.CreateStudySessionCardParams{
		PublicID:                 "scd_valid000002",
		SessionID:                sess.ID,
		UserID:                   aliceID,
		QueuePosition:            0, // Same transient position allowed.
		CardType:                 "kanji_reading",
		FacetKey:                 "reading:on",
		EntryID:                  sql.NullInt64{Int64: entryID, Valid: true},
		EntryPublicID:            "kan_sun00000001",
		EntryKind:                "kanji",
		SourceCollectionID:       sql.NullInt64{Int64: colID, Valid: true},
		SourceCollectionPublicID: sql.NullString{String: "col_study000001", Valid: true},
		PayloadVersion:           1,
		PayloadJson:              `{}`,
	}); err != nil {
		t.Fatalf("CreateStudySessionCard c2 with same transient queue_position: %v", err)
	}

	// CHECK constraint: wrong_count <= attempt_count.
	if _, err := database.writer.ExecContext(ctx, `
		UPDATE study_session_cards SET attempt_count = 0, wrong_count = 1 WHERE id = ?`, c1.ID); err == nil {
		t.Fatal("expected CHECK constraint failure for wrong_count > attempt_count")
	}

	// ON DELETE SET NULL on source_collection_id preserves active session when deck is deleted.
	if _, err := database.writer.ExecContext(ctx, `DELETE FROM collections WHERE id = ?`, colID); err != nil {
		t.Fatalf("delete collection: %v", err)
	}
	reloaded, err := wq.GetOwnStudySessionByPublicID(ctx, sqlcgen.GetOwnStudySessionByPublicIDParams{
		UserID:   aliceID,
		PublicID: sess.PublicID,
	})
	if err != nil {
		t.Fatalf("reload session after collection delete: %v", err)
	}
	if reloaded.SourceCollectionID.Valid {
		t.Fatalf("expected source_collection_id to be NULL after deck delete, got %+v", reloaded.SourceCollectionID)
	}

	// ON DELETE CASCADE deletes session cards when session is deleted.
	deleted, err := wq.DeleteOwnStudySessionByPublicID(ctx, sqlcgen.DeleteOwnStudySessionByPublicIDParams{
		PublicID: sess.PublicID,
		UserID:   aliceID,
	})
	if err != nil || deleted != 1 {
		t.Fatalf("DeleteOwnStudySessionByPublicID = (%d, %v), want (1, nil)", deleted, err)
	}
	var cardCount int
	if err := database.reader.QueryRowContext(ctx, `SELECT COUNT(*) FROM study_session_cards WHERE id = ?`, c1.ID).Scan(&cardCount); err != nil {
		t.Fatalf("count cards after cascade: %v", err)
	}
	if cardCount != 0 {
		t.Fatalf("expected 0 cards after session delete cascade, got %d", cardCount)
	}

	// Helper to assert PRAGMA foreign_key_check returns 0 rows.
	assertNoFKViolations := func(label string) {
		t.Helper()
		fkRows, err := database.writer.QueryContext(ctx, `PRAGMA foreign_key_check`)
		if err != nil {
			t.Fatalf("PRAGMA foreign_key_check (%s): %v", label, err)
		}
		defer fkRows.Close()
		if fkRows.Next() {
			t.Fatalf("expected 0 rows from PRAGMA foreign_key_check (%s)", label)
		}
		if err := fkRows.Err(); err != nil {
			t.Fatalf("fkRows.Err (%s): %v", label, err)
		}
	}

	assertNoFKViolations("after initial Up(12)")

	// Seed a second collection and populated session/card BEFORE DownTo(11) so we verify
	// dropping populated tables with active FKs leaves v11 data intact.
	var colSurviveID int64
	if err := database.writer.QueryRowContext(ctx, `
		INSERT INTO collections (public_id, owner_user_id, visibility, title, primary_locale, default_include_components, default_skip_earlier_items)
		VALUES ('col_survive0001', ?, 'private', 'Survive', 'en', 'direct', 1)
		RETURNING id`, aliceID).Scan(&colSurviveID); err != nil {
		t.Fatalf("seed surviving collection: %v", err)
	}
	popSess, err := wq.CreateStudySession(ctx, sqlcgen.CreateStudySessionParams{
		PublicID:           "std_populated01",
		UserID:             aliceID,
		Kind:               "adhoc",
		Status:             "active",
		SourceKind:         "collection",
		SourceCollectionID: sql.NullInt64{Int64: colSurviveID, Valid: true},
		SourceMetaJson:     `{"kind":"collection","collectionId":"col_survive0001"}`,
		ConfigJson:         `{"order":"deck_interleaved","retryMissed":true}`,
		TotalCards:         1,
		CreatedAt:          now,
		UpdatedAt:          now,
		LastActivityAt:     now,
		ExpiresAt:          now + 3600,
	})
	if err != nil {
		t.Fatalf("CreateStudySession(populated): %v", err)
	}
	if err := wq.CreateStudySessionCard(ctx, sqlcgen.CreateStudySessionCardParams{
		PublicID:                 "scd_populated01",
		SessionID:                popSess.ID,
		UserID:                   aliceID,
		QueuePosition:            0,
		CardType:                 "kanji_meaning",
		FacetKey:                 "meaning",
		EntryID:                  sql.NullInt64{Int64: entryID, Valid: true},
		EntryPublicID:            "kan_sun00000001",
		EntryKind:                "kanji",
		SourceCollectionID:       sql.NullInt64{Int64: colSurviveID, Valid: true},
		SourceCollectionPublicID: sql.NullString{String: "col_survive0001", Valid: true},
		PayloadVersion:           1,
		PayloadJson:              `{}`,
	}); err != nil {
		t.Fatalf("CreateStudySessionCard(populated): %v", err)
	}

	// DownTo(11) on populated tables -> PRAGMA foreign_key_check == 0 rows -> verify v11 rows survived -> Up back to 12.
	if _, err := provider.DownTo(ctx, 11); err != nil {
		t.Fatalf("provider.DownTo(11): %v", err)
	}
	for _, tbl := range []string{"study_sessions", "study_session_cards"} {
		var cnt int
		if err := database.reader.QueryRowContext(ctx, `SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?`, tbl).Scan(&cnt); err != nil {
			t.Fatalf("check table %s: %v", tbl, err)
		}
		if cnt != 0 {
			t.Fatalf("table %s still exists after DownTo(11)", tbl)
		}
	}
	assertNoFKViolations("after DownTo(11)")
	for _, tc := range []struct {
		query string
		arg   string
		want  int
	}{
		{`SELECT COUNT(*) FROM users WHERE public_id = ?`, "usr_alice000001", 1},
		{`SELECT COUNT(*) FROM collections WHERE public_id = ?`, "col_survive0001", 1},
		{`SELECT COUNT(*) FROM lexicon_entries WHERE public_id = ?`, "kan_sun00000001", 1},
	} {
		var got int
		if err := database.reader.QueryRowContext(ctx, tc.query, tc.arg).Scan(&got); err != nil {
			t.Fatalf("verify surviving row %s: %v", tc.arg, err)
		}
		if got != tc.want {
			t.Fatalf("surviving row %s count = %d, want %d", tc.arg, got, tc.want)
		}
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("provider.Up after DownTo(11): %v", err)
	}
	assertNoFKViolations("after re-Up(12)")
}
