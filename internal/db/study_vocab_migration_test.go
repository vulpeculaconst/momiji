package db

import (
	"database/sql"
	"io/fs"
	"path/filepath"
	"testing"

	"github.com/pressly/goose/v3"

	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
)

func TestMigration00015StudyVocabCardsRoundTripAndChecks(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	dbPath := filepath.Join(t.TempDir(), "study_vocab_mig.db")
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

	// Step 1: Migrate to v14 and seed a kanji study session + card.
	if _, err := provider.UpTo(ctx, 14); err != nil {
		t.Fatalf("UpTo(14): %v", err)
	}
	wq := database.WriteQueries()
	userRow, err := wq.CreateUser(ctx, sqlcgen.CreateUserParams{
		PublicID:           "usrStudyMig00001",
		Username:           "studymig",
		UsernameNorm:       "studymig",
		DisplayName:        "StudyMig",
		GlobalRole:         "user",
		PasswordHash:       sql.NullString{String: "$argon2id$v=19$m=65536,t=2,p=1$salt$hash", Valid: true},
		PasswordUpdatedAt:  sql.NullInt64{Int64: 1000, Valid: true},
		MustChangePassword: 0,
	})
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	kanjiEntry, err := wq.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{
		PublicID: "kanjiMig00000001",
		Kind:     "kanji",
	})
	if err != nil {
		t.Fatalf("CreateLexiconEntry(kanji): %v", err)
	}
	vocabEntry, err := wq.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{
		PublicID: "vocabMig00000001",
		Kind:     "vocab",
	})
	if err != nil {
		t.Fatalf("CreateLexiconEntry(vocab): %v", err)
	}

	kanjiSess, err := wq.CreateStudySession(ctx, sqlcgen.CreateStudySessionParams{
		PublicID:       "sesKanji00000001",
		UserID:         userRow.ID,
		Kind:           "adhoc",
		Status:         "active",
		SourceKind:     "collection",
		SourceMetaJson: "{}",
		ConfigJson:     "{}",
		TotalCards:     1,
		CreatedAt:      1000,
		UpdatedAt:      1000,
		LastActivityAt: 1000,
		ExpiresAt:      5000,
	})
	if err != nil {
		t.Fatalf("CreateStudySession(kanji): %v", err)
	}
	if err := wq.CreateStudySessionCard(ctx, sqlcgen.CreateStudySessionCardParams{
		PublicID:       "crdKanji00000001",
		SessionID:      kanjiSess.ID,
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
		t.Fatalf("CreateStudySessionCard(kanji): %v", err)
	}

	// Step 2: Upgrade v14 -> v15 and confirm kanji card survived and foreign_key_check is clean.
	if _, err := provider.UpTo(ctx, 15); err != nil {
		t.Fatalf("UpTo(15): %v", err)
	}
	assertNoForeignKeyViolations(ctx, t, database.writer, "after UpTo(15)")

	var preserved int
	if err := database.writer.QueryRowContext(ctx, "SELECT COUNT(*) FROM study_session_cards WHERE public_id = 'crdKanji00000001'").Scan(&preserved); err != nil {
		t.Fatalf("count preserved kanji card: %v", err)
	}
	if preserved != 1 {
		t.Fatalf("preserved kanji card count = %d, want 1", preserved)
	}

	// Step 3: Insert vocab_meaning and vocab_reading cards (entry_kind = 'vocab').
	vocabSess, err := wq.CreateStudySession(ctx, sqlcgen.CreateStudySessionParams{
		PublicID:       "sesVocab00000001",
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
		t.Fatalf("CreateStudySession(vocab): %v", err)
	}
	if err := wq.CreateStudySessionCard(ctx, sqlcgen.CreateStudySessionCardParams{
		PublicID:       "crdVocabM0000001",
		SessionID:      vocabSess.ID,
		UserID:         userRow.ID,
		QueuePosition:  0,
		CardType:       "vocab_meaning",
		FacetKey:       "meaning",
		EntryID:        sql.NullInt64{Int64: vocabEntry.ID, Valid: true},
		EntryPublicID:  vocabEntry.PublicID,
		EntryKind:      "vocab",
		PayloadVersion: 1,
		PayloadJson:    "{}",
	}); err != nil {
		t.Fatalf("CreateStudySessionCard(vocab_meaning): %v", err)
	}
	if err := wq.CreateStudySessionCard(ctx, sqlcgen.CreateStudySessionCardParams{
		PublicID:       "crdVocabR0000001",
		SessionID:      vocabSess.ID,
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

	// CHECK rejects unsupported card_type and entry_kind.
	if err := wq.CreateStudySessionCard(ctx, sqlcgen.CreateStudySessionCardParams{
		PublicID:       "crdBadType000001",
		SessionID:      vocabSess.ID,
		UserID:         userRow.ID,
		QueuePosition:  2,
		CardType:       "vocab_listening",
		FacetKey:       "listening",
		EntryPublicID:  vocabEntry.PublicID,
		EntryKind:      "vocab",
		PayloadVersion: 1,
		PayloadJson:    "{}",
	}); err == nil {
		t.Fatal("expected CHECK failure for invalid card_type")
	}
	if err := wq.CreateStudySessionCard(ctx, sqlcgen.CreateStudySessionCardParams{
		PublicID:       "crdBadKind000001",
		SessionID:      vocabSess.ID,
		UserID:         userRow.ID,
		QueuePosition:  2,
		CardType:       "vocab_meaning",
		FacetKey:       "meaning",
		EntryPublicID:  vocabEntry.PublicID,
		EntryKind:      "sentence",
		PayloadVersion: 1,
		PayloadJson:    "{}",
	}); err == nil {
		t.Fatal("expected CHECK failure for invalid entry_kind")
	}

	// Step 4: Roll back v15 -> v14 (vocab session dropped cleanly; kanji session preserved).
	if _, err := provider.DownTo(ctx, 14); err != nil {
		t.Fatalf("DownTo(14): %v", err)
	}
	assertNoForeignKeyViolations(ctx, t, database.writer, "after DownTo(14)")

	var kanjiSessCount, vocabSessCount int
	if err := database.writer.QueryRowContext(ctx, "SELECT COUNT(*) FROM study_sessions WHERE public_id = 'sesKanji00000001'").Scan(&kanjiSessCount); err != nil {
		t.Fatalf("count kanji session after down: %v", err)
	}
	if err := database.writer.QueryRowContext(ctx, "SELECT COUNT(*) FROM study_sessions WHERE public_id = 'sesVocab00000001'").Scan(&vocabSessCount); err != nil {
		t.Fatalf("count vocab session after down: %v", err)
	}
	if kanjiSessCount != 1 || vocabSessCount != 0 {
		t.Fatalf("after DownTo(14): kanjiSess=%d vocabSess=%d, want 1/0", kanjiSessCount, vocabSessCount)
	}

	// Step 5: Re-apply v14 -> v15.
	if _, err := provider.UpTo(ctx, 15); err != nil {
		t.Fatalf("re-UpTo(15): %v", err)
	}
	assertNoForeignKeyViolations(ctx, t, database.writer, "after re-UpTo(15)")
}
