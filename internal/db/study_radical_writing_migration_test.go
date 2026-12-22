package db

import (
	"database/sql"
	"io/fs"
	"path/filepath"
	"testing"

	"github.com/pressly/goose/v3"

	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
)

func TestMigration00016StudyRadicalAndWritingCardsRoundTripAndChecks(t *testing.T) {
	ctx := t.Context()
	dbPath := filepath.Join(t.TempDir(), "study_rad_writing_mig.db")
	database, err := Open(ctx, dbPath)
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

	// Step 1: Migrate to v15 and seed kanji + vocab study sessions/cards.
	if _, err := provider.UpTo(ctx, 15); err != nil {
		t.Fatalf("UpTo(15): %v", err)
	}
	wq := database.WriteQueries()
	userRow, err := wq.CreateUser(ctx, sqlcgen.CreateUserParams{
		PublicID:           "usrStudyRad00001",
		Username:           "studyrad",
		UsernameNorm:       "studyrad",
		DisplayName:        "StudyRad",
		GlobalRole:         "user",
		PasswordHash:       sql.NullString{String: "$argon2id$v=19$m=65536,t=2,p=1$salt$hash", Valid: true},
		PasswordUpdatedAt:  sql.NullInt64{Int64: 1000, Valid: true},
		MustChangePassword: 0,
	})
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	kanjiEntry, err := wq.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{
		PublicID: "kanjiRadMig00001",
		Kind:     "kanji",
	})
	if err != nil {
		t.Fatalf("CreateLexiconEntry(kanji): %v", err)
	}
	radicalEntry, err := wq.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{
		PublicID: "radMig0000000001",
		Kind:     "radical",
	})
	if err != nil {
		t.Fatalf("CreateLexiconEntry(radical): %v", err)
	}
	vocabEntry, err := wq.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{
		PublicID: "vocabRadMig00001",
		Kind:     "vocab",
	})
	if err != nil {
		t.Fatalf("CreateLexiconEntry(vocab): %v", err)
	}

	existingSess, err := wq.CreateStudySession(ctx, sqlcgen.CreateStudySessionParams{
		PublicID:       "sesV15Surv000001",
		UserID:         userRow.ID,
		Kind:           "adhoc",
		Status:         "active",
		SourceKind:     "collection",
		SourceMetaJson: "{}",
		ConfigJson:     "{}",
		TotalCards:     2,
		CreatedAt:      1000,
		UpdatedAt:      1000,
		LastActivityAt: 1000,
		ExpiresAt:      5000,
	})
	if err != nil {
		t.Fatalf("CreateStudySession(v15): %v", err)
	}
	if err := wq.CreateStudySessionCard(ctx, sqlcgen.CreateStudySessionCardParams{
		PublicID:       "crdV15Kanji00001",
		SessionID:      existingSess.ID,
		UserID:         userRow.ID,
		QueuePosition:  0,
		CardType:       "kanji_meaning",
		FacetKey:       "meaning",
		EntryID:        sql.NullInt64{Int64: kanjiEntry.ID, Valid: true},
		EntryPublicID:  kanjiEntry.PublicID,
		EntryKind:      "kanji",
		PayloadVersion: 1,
		PayloadJson:    "{}",
	}); err != nil {
		t.Fatalf("CreateStudySessionCard(kanji_meaning): %v", err)
	}
	if err := wq.CreateStudySessionCard(ctx, sqlcgen.CreateStudySessionCardParams{
		PublicID:       "crdV15Vocab00001",
		SessionID:      existingSess.ID,
		UserID:         userRow.ID,
		QueuePosition:  1,
		CardType:       "vocab_reading",
		FacetKey:       "reading:vocab",
		EntryID:        sql.NullInt64{Int64: vocabEntry.ID, Valid: true},
		EntryPublicID:  vocabEntry.PublicID,
		EntryKind:      "vocab",
		PayloadVersion: 1,
		PayloadJson:    "{}",
	}); err != nil {
		t.Fatalf("CreateStudySessionCard(vocab_reading): %v", err)
	}

	// Step 2: Upgrade v15 -> v16 and verify surviving rows + clean FKs.
	if _, err := provider.UpTo(ctx, 16); err != nil {
		t.Fatalf("UpTo(16): %v", err)
	}
	assertNoForeignKeyViolations(ctx, t, database.writer, "after UpTo(16)")

	var preserved int
	if err := database.writer.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM study_session_cards WHERE public_id IN ('crdV15Kanji00001', 'crdV15Vocab00001')",
	).Scan(&preserved); err != nil {
		t.Fatalf("count preserved v15 cards: %v", err)
	}
	if preserved != 2 {
		t.Fatalf("preserved v15 card count = %d, want 2", preserved)
	}

	// Step 3: Insert radical_naming and kanji_writing cards.
	newSess, err := wq.CreateStudySession(ctx, sqlcgen.CreateStudySessionParams{
		PublicID:       "sesV16New0000001",
		UserID:         userRow.ID,
		Kind:           "adhoc",
		Status:         "active",
		SourceKind:     "collection",
		SourceMetaJson: "{}",
		ConfigJson:     "{}",
		TotalCards:     2,
		CreatedAt:      1000,
		UpdatedAt:      1000,
		LastActivityAt: 1000,
		ExpiresAt:      5000,
	})
	if err != nil {
		t.Fatalf("CreateStudySession(v16): %v", err)
	}
	if err := wq.CreateStudySessionCard(ctx, sqlcgen.CreateStudySessionCardParams{
		PublicID:       "crdV16Rad0000001",
		SessionID:      newSess.ID,
		UserID:         userRow.ID,
		QueuePosition:  0,
		CardType:       "radical_naming",
		FacetKey:       "name",
		EntryID:        sql.NullInt64{Int64: radicalEntry.ID, Valid: true},
		EntryPublicID:  radicalEntry.PublicID,
		EntryKind:      "radical",
		PayloadVersion: 1,
		PayloadJson:    "{}",
	}); err != nil {
		t.Fatalf("CreateStudySessionCard(radical_naming): %v", err)
	}
	if err := wq.CreateStudySessionCard(ctx, sqlcgen.CreateStudySessionCardParams{
		PublicID:       "crdV16Write00001",
		SessionID:      newSess.ID,
		UserID:         userRow.ID,
		QueuePosition:  1,
		CardType:       "kanji_writing",
		FacetKey:       "writing",
		EntryID:        sql.NullInt64{Int64: kanjiEntry.ID, Valid: true},
		EntryPublicID:  kanjiEntry.PublicID,
		EntryKind:      "kanji",
		PayloadVersion: 1,
		PayloadJson:    "{}",
	}); err != nil {
		t.Fatalf("CreateStudySessionCard(kanji_writing): %v", err)
	}

	// CHECK still rejects unsupported card types.
	if err := wq.CreateStudySessionCard(ctx, sqlcgen.CreateStudySessionCardParams{
		PublicID:       "crdV16Bad0000001",
		SessionID:      newSess.ID,
		UserID:         userRow.ID,
		QueuePosition:  2,
		CardType:       "radical_drawing",
		FacetKey:       "drawing",
		EntryPublicID:  radicalEntry.PublicID,
		EntryKind:      "radical",
		PayloadVersion: 1,
		PayloadJson:    "{}",
	}); err == nil {
		t.Fatal("expected CHECK failure for invalid card_type")
	}

	// Verify all 4 indexes exist after UpTo(16).
	assertStudySessionCardIndexes(t, database.writer, "after UpTo(16)")

	// Step 4: Roll back v16 -> v15 (drops new session, preserves v15 session/cards).
	if _, err := provider.DownTo(ctx, 15); err != nil {
		t.Fatalf("DownTo(15): %v", err)
	}
	assertNoForeignKeyViolations(ctx, t, database.writer, "after DownTo(15)")
	assertStudySessionCardIndexes(t, database.writer, "after DownTo(15)")

	var v15SessCount, v16SessCount, v15CardCount int
	if err := database.writer.QueryRowContext(ctx, "SELECT COUNT(*) FROM study_sessions WHERE public_id = 'sesV15Surv000001'").Scan(&v15SessCount); err != nil {
		t.Fatalf("count v15 session after down: %v", err)
	}
	if err := database.writer.QueryRowContext(ctx, "SELECT COUNT(*) FROM study_sessions WHERE public_id = 'sesV16New0000001'").Scan(&v16SessCount); err != nil {
		t.Fatalf("count v16 session after down: %v", err)
	}
	if err := database.writer.QueryRowContext(ctx, "SELECT COUNT(*) FROM study_session_cards WHERE public_id IN ('crdV15Kanji00001', 'crdV15Vocab00001')").Scan(&v15CardCount); err != nil {
		t.Fatalf("count v15 cards after down: %v", err)
	}
	if v15SessCount != 1 || v16SessCount != 0 || v15CardCount != 2 {
		t.Fatalf("after DownTo(15): v15Sess=%d v16Sess=%d v15Cards=%d, want 1/0/2", v15SessCount, v16SessCount, v15CardCount)
	}

	// CHECK at v15 rejects radical_naming and kanji_writing again.
	if err := wq.CreateStudySessionCard(ctx, sqlcgen.CreateStudySessionCardParams{
		PublicID:       "crdV15RejRad001",
		SessionID:      existingSess.ID,
		UserID:         userRow.ID,
		QueuePosition:  2,
		CardType:       "radical_naming",
		FacetKey:       "name",
		EntryPublicID:  radicalEntry.PublicID,
		EntryKind:      "radical",
		PayloadVersion: 1,
		PayloadJson:    "{}",
	}); err == nil {
		t.Fatal("expected CHECK failure for radical_naming after DownTo(15)")
	}
	if err := wq.CreateStudySessionCard(ctx, sqlcgen.CreateStudySessionCardParams{
		PublicID:       "crdV15RejWri001",
		SessionID:      existingSess.ID,
		UserID:         userRow.ID,
		QueuePosition:  2,
		CardType:       "kanji_writing",
		FacetKey:       "writing",
		EntryPublicID:  kanjiEntry.PublicID,
		EntryKind:      "kanji",
		PayloadVersion: 1,
		PayloadJson:    "{}",
	}); err == nil {
		t.Fatal("expected CHECK failure for kanji_writing after DownTo(15)")
	}

	// Step 5: Re-apply v15 -> v16.
	if _, err := provider.UpTo(ctx, 16); err != nil {
		t.Fatalf("re-UpTo(16): %v", err)
	}
	assertNoForeignKeyViolations(ctx, t, database.writer, "after re-UpTo(16)")
	assertStudySessionCardIndexes(t, database.writer, "after re-UpTo(16)")
}

func assertStudySessionCardIndexes(t *testing.T, conn *sql.DB, stage string) {
	t.Helper()
	want := []string{
		"idx_study_session_cards_queue",
		"idx_study_session_cards_session_public",
		"idx_study_session_cards_entry_id",
		"idx_study_session_cards_source_col",
	}
	for _, idx := range want {
		var cnt int
		if err := conn.QueryRowContext(t.Context(),
			"SELECT COUNT(*) FROM sqlite_master WHERE type = 'index' AND tbl_name = 'study_session_cards' AND name = ?",
			idx,
		).Scan(&cnt); err != nil {
			t.Fatalf("check index %s (%s): %v", idx, stage, err)
		}
		if cnt != 1 {
			t.Fatalf("index %s missing (%s)", idx, stage)
		}
	}
}
