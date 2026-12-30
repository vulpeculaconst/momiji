package db

import (
	"context"
	"database/sql"
	"errors"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pressly/goose/v3"

	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
)

const testFSRSWeights21 = `[0.212,1.2931,2.3065,8.2956,6.4133,0.8334,3.0194,0.001,1.8722,0.1666,0.796,1.4835,0.0614,0.2629,1.6483,0.6014,1.8729,0.5425,0.0912,0.0658,0.1542]`

var srsTables = []string{
	"srs_user_settings",
	"srs_user_card_types",
	"srs_deck_enrollments",
	"srs_deck_enrollment_card_types",
	"srs_cards",
	"srs_review_logs",
	"srs_lesson_sessions",
	"srs_lesson_session_entries",
	"srs_lesson_session_cards",
}

var srsTriggers = []string{
	"trg_srs_deck_enrollments_root_only_insert",
	"trg_srs_deck_enrollments_root_only_update",
}

func TestSRSMigrationRoundTripAndConstraints(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	dbPath := filepath.Join(t.TempDir(), "srs_mig.db")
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

	// 1. Seed populated v19 DB.
	if _, err := provider.UpTo(ctx, 19); err != nil {
		t.Fatalf("UpTo(19): %v", err)
	}
	wq := database.WriteQueries()

	user1, err := wq.CreateUser(ctx, sqlcgen.CreateUserParams{
		PublicID:           "usrSrsMig0000001",
		Username:           "srsmig1",
		UsernameNorm:       "srsmig1",
		DisplayName:        "SRS Mig 1",
		GlobalRole:         "user",
		PasswordHash:       sql.NullString{String: "$argon2id$v=19$m=65536,t=2,p=1$salt$hash", Valid: true},
		PasswordUpdatedAt:  sql.NullInt64{Int64: 1000, Valid: true},
		MustChangePassword: 0,
	})
	if err != nil {
		t.Fatalf("CreateUser(user1): %v", err)
	}
	user2, err := wq.CreateUser(ctx, sqlcgen.CreateUserParams{
		PublicID:           "usrSrsMig0000002",
		Username:           "srsmig2",
		UsernameNorm:       "srsmig2",
		DisplayName:        "SRS Mig 2",
		GlobalRole:         "user",
		PasswordHash:       sql.NullString{String: "$argon2id$v=19$m=65536,t=2,p=1$salt$hash", Valid: true},
		PasswordUpdatedAt:  sql.NullInt64{Int64: 1000, Valid: true},
		MustChangePassword: 0,
	})
	if err != nil {
		t.Fatalf("CreateUser(user2): %v", err)
	}

	var rootColID, childColID, tempColID int64
	if err := database.writer.QueryRowContext(ctx, `
		INSERT INTO collections (
			public_id, owner_user_id, parent_collection_id, sort_order, title,
			visibility, published_at, default_include_components, default_skip_earlier_items,
			primary_locale, created_at, updated_at
		) VALUES (
			'colSrsRoot000001', ?, NULL, NULL, 'SRS Root Deck',
			'private', NULL, 'none', 1,
			'en', 1000, 1000
		) RETURNING id`, user1.ID).Scan(&rootColID); err != nil {
		t.Fatalf("insert root collection: %v", err)
	}
	if err := database.writer.QueryRowContext(ctx, `
		INSERT INTO collections (
			public_id, owner_user_id, parent_collection_id, sort_order, title,
			created_at, updated_at
		) VALUES (
			'colSrsChild00001', ?, ?, 0, 'SRS Child Deck',
			1000, 1000
		) RETURNING id`, user1.ID, rootColID).Scan(&childColID); err != nil {
		t.Fatalf("insert child collection: %v", err)
	}
	if err := database.writer.QueryRowContext(ctx, `
		INSERT INTO collections (
			public_id, owner_user_id, parent_collection_id, sort_order, title,
			visibility, published_at, default_include_components, default_skip_earlier_items,
			primary_locale, created_at, updated_at
		) VALUES (
			'colSrsTemp000001', ?, NULL, NULL, 'SRS Temp Deck',
			'private', NULL, 'none', 1,
			'en', 1000, 1000
		) RETURNING id`, user1.ID).Scan(&tempColID); err != nil {
		t.Fatalf("insert temp collection: %v", err)
	}

	radEntry, err := wq.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{PublicID: "radSrsMig0000001", Kind: "radical"})
	if err != nil {
		t.Fatalf("CreateLexiconEntry(radical): %v", err)
	}
	kanjiEntry, err := wq.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{PublicID: "kanSrsMig0000001", Kind: "kanji"})
	if err != nil {
		t.Fatalf("CreateLexiconEntry(kanji): %v", err)
	}
	vocabEntry, err := wq.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{PublicID: "vocSrsMig0000001", Kind: "vocab"})
	if err != nil {
		t.Fatalf("CreateLexiconEntry(vocab): %v", err)
	}
	tempEntry, err := wq.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{PublicID: "kanSrsTemp000001", Kind: "kanji"})
	if err != nil {
		t.Fatalf("CreateLexiconEntry(tempEntry): %v", err)
	}

	// 2. Migrate UpTo(20) and check foreign keys.
	if _, err := provider.UpTo(ctx, 20); err != nil {
		t.Fatalf("UpTo(20): %v", err)
	}
	assertNoForeignKeyViolations(ctx, t, database.writer, "after UpTo(20)")
	assertSRSSchemaObjects(ctx, t, database.writer, true, "after UpTo(20)")

	// 3. Populate all 9 srs_* tables.
	if _, err := wq.UpsertOwnSRSSettings(ctx, sqlcgen.UpsertOwnSRSSettingsParams{
		UserID:                   user1.ID,
		FsrsVersion:              6,
		FsrsWeightsJson:          testFSRSWeights21,
		DesiredRetention:         0.90,
		MaxIntervalDays:          36500,
		EnableFuzz:               1,
		LearningStepMinutes:      15,
		DefaultLessonFacetBudget: 10,
		PrereqThresholdDays:      0.0,
		BurySiblings:             0,
		ShowGradeTuning:          0,
		FlipFourButtons:          0,
		RolloverHour:             4,
		Timezone:                 "UTC",
		CreatedAt:                1000,
		UpdatedAt:                1000,
	}); err != nil {
		t.Fatalf("UpsertOwnSRSSettings(user1): %v", err)
	}
	if _, err := wq.UpsertOwnSRSSettings(ctx, sqlcgen.UpsertOwnSRSSettingsParams{
		UserID:                   user2.ID,
		FsrsVersion:              6,
		FsrsWeightsJson:          testFSRSWeights21,
		DesiredRetention:         0.90,
		MaxIntervalDays:          36500,
		EnableFuzz:               1,
		LearningStepMinutes:      15,
		DefaultLessonFacetBudget: 10,
		PrereqThresholdDays:      0.0,
		BurySiblings:             0,
		ShowGradeTuning:          0,
		FlipFourButtons:          0,
		RolloverHour:             4,
		Timezone:                 "UTC",
		CreatedAt:                1000,
		UpdatedAt:                1000,
	}); err != nil {
		t.Fatalf("UpsertOwnSRSSettings(user2): %v", err)
	}
	if err := wq.InsertOwnSRSUserCardType(ctx, sqlcgen.InsertOwnSRSUserCardTypeParams{
		UserID:   user1.ID,
		CardType: "kanji_meaning",
	}); err != nil {
		t.Fatalf("InsertOwnSRSUserCardType: %v", err)
	}

	if _, err := wq.UpsertOwnSRSEnrollment(ctx, sqlcgen.UpsertOwnSRSEnrollmentParams{
		UserID:            user1.ID,
		RootCollectionID:  rootColID,
		Status:            "active",
		Priority:          0,
		OverrideCardTypes: 1,
		LocaleOverride:    sql.NullString{String: "en", Valid: true},
		CreatedAt:         1000,
		UpdatedAt:         1000,
	}); err != nil {
		t.Fatalf("UpsertOwnSRSEnrollment(root): %v", err)
	}
	if err := wq.InsertOwnSRSEnrollmentCardType(ctx, sqlcgen.InsertOwnSRSEnrollmentCardTypeParams{
		UserID:           user1.ID,
		RootCollectionID: rootColID,
		CardType:         "kanji_reading",
	}); err != nil {
		t.Fatalf("InsertOwnSRSEnrollmentCardType: %v", err)
	}

	// Enrollment with override_card_types = 0 for negative child insert check.
	if _, err := wq.UpsertOwnSRSEnrollment(ctx, sqlcgen.UpsertOwnSRSEnrollmentParams{
		UserID:            user1.ID,
		RootCollectionID:  tempColID,
		Status:            "active",
		Priority:          1,
		OverrideCardTypes: 0,
		CreatedAt:         1000,
		UpdatedAt:         1000,
	}); err != nil {
		t.Fatalf("UpsertOwnSRSEnrollment(temp): %v", err)
	}

	// Cards: graduated kanji, unlearned vocab, known radical.
	if rows, err := wq.UpsertOwnSRSCardOnGraduation(ctx, sqlcgen.UpsertOwnSRSCardOnGraduationParams{
		PublicID:           "scardGradKanji01",
		UserID:             user1.ID,
		EntryID:            kanjiEntry.ID,
		CardType:           "kanji_meaning",
		FacetKey:           "meaning",
		FsrsState:          "review",
		Stability:          2.5,
		Difficulty:         5.0,
		ElapsedDays:        0,
		ScheduledDays:      2.5,
		Reps:               1,
		Lapses:             0,
		Step:               0,
		DueAt:              sql.NullInt64{Int64: 2000, Valid: true},
		GraduatedAt:        sql.NullInt64{Int64: 1000, Valid: true},
		OriginCollectionID: sql.NullInt64{Int64: tempColID, Valid: true},
		OriginLocale:       "en",
		LearnedTargetsJson: `{"meanings":["water"]}`,
		Now:                1000,
	}); err != nil || rows != 1 {
		t.Fatalf("UpsertOwnSRSCardOnGraduation(kanji) = (%d, %v), want (1, nil)", rows, err)
	}
	gradCard, err := wq.GetOwnSRSCardByPublicID(ctx, sqlcgen.GetOwnSRSCardByPublicIDParams{
		UserID:   user1.ID,
		PublicID: "scardGradKanji01",
	})
	if err != nil {
		t.Fatalf("GetOwnSRSCardByPublicID: %v", err)
	}

	// Due cards for slice test (no LIMIT ?4 collision).
	for _, tc := range []struct {
		pub     string
		entryID int64
		cType   string
		facet   string
		dueAt   int64
		state   string
	}{
		{"scardGradRad0001", radEntry.ID, "radical_naming", "name", 1900, "learning"},
		{"scardGradVocab01", vocabEntry.ID, "vocab_reading", "reading:vocab", 2050, "review"},
	} {
		if rows, err := wq.UpsertOwnSRSCardOnGraduation(ctx, sqlcgen.UpsertOwnSRSCardOnGraduationParams{
			PublicID:           tc.pub,
			UserID:             user1.ID,
			EntryID:            tc.entryID,
			CardType:           tc.cType,
			FacetKey:           tc.facet,
			FsrsState:          tc.state,
			Stability:          1.0,
			Difficulty:         4.0,
			ElapsedDays:        0,
			ScheduledDays:      1.0,
			Reps:               1,
			Lapses:             0,
			Step:               0,
			DueAt:              sql.NullInt64{Int64: tc.dueAt, Valid: true},
			GraduatedAt:        sql.NullInt64{Int64: 1000, Valid: true},
			OriginCollectionID: sql.NullInt64{Int64: rootColID, Valid: true},
			OriginLocale:       "en",
			LearnedTargetsJson: `{}`,
			Now:                1000,
		}); err != nil || rows != 1 {
			t.Fatalf("UpsertOwnSRSCardOnGraduation(%s) = (%d, %v), want (1, nil)", tc.pub, rows, err)
		}
	}

	// Verify ListOwnDueSRSCardsByEntryIDs with 3 IDs (intraday learning first, then due_at ASC).
	dueRows, err := wq.ListOwnDueSRSCardsByEntryIDs(ctx, sqlcgen.ListOwnDueSRSCardsByEntryIDsParams{
		UserID:   user1.ID,
		Now:      2100,
		EntryIds: []int64{radEntry.ID, kanjiEntry.ID, vocabEntry.ID},
	})
	if err != nil {
		t.Fatalf("ListOwnDueSRSCardsByEntryIDs: %v", err)
	}
	if len(dueRows) != 3 || dueRows[0].PublicID != "scardGradRad0001" || dueRows[1].PublicID != "scardGradKanji01" || dueRows[2].PublicID != "scardGradVocab01" {
		t.Fatalf("ListOwnDueSRSCardsByEntryIDs got %d rows: %+v", len(dueRows), dueRows)
	}

	// Verify GetOwnNextDueSRSCardAt returns sql.ErrNoRows when none are in the future, and the timestamp otherwise.
	if _, err := wq.GetOwnNextDueSRSCardAt(ctx, sqlcgen.GetOwnNextDueSRSCardAtParams{
		UserID: user1.ID,
		Now:    3000,
	}); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("GetOwnNextDueSRSCardAt(empty) err = %v, want sql.ErrNoRows", err)
	}
	nextDue, err := wq.GetOwnNextDueSRSCardAtByEntryIDs(ctx, sqlcgen.GetOwnNextDueSRSCardAtByEntryIDsParams{
		UserID:   user1.ID,
		Now:      1950,
		EntryIds: []int64{radEntry.ID, kanjiEntry.ID, vocabEntry.ID},
	})
	if err != nil || !nextDue.Valid || nextDue.Int64 != 2000 {
		t.Fatalf("GetOwnNextDueSRSCardAtByEntryIDs = (%+v, %v), want (2000, nil)", nextDue, err)
	}

	// Verify CountOwnDueSRSCardsByState matches the seeded due cards.
	dueByState, err := wq.CountOwnDueSRSCardsByState(ctx, sqlcgen.CountOwnDueSRSCardsByStateParams{
		UserID: user1.ID,
		Now:    2100,
	})
	if err != nil {
		t.Fatalf("CountOwnDueSRSCardsByState: %v", err)
	}
	if dueByState.LearningCount != 1 || dueByState.RelearningCount != 0 || dueByState.ReviewCount != 2 {
		t.Fatalf("CountOwnDueSRSCardsByState = %+v, want {LearningCount:1 RelearningCount:0 ReviewCount:2}", dueByState)
	}

	// Verify ListOwnSRSEnrollments and GetOwnSRSEnrollment project owner_user_id, parent_collection_id, and member_role.
	ownerEnrollments, err := wq.ListOwnSRSEnrollments(ctx, user1.ID)
	if err != nil {
		t.Fatalf("ListOwnSRSEnrollments(user1): %v", err)
	}
	if len(ownerEnrollments) != 2 {
		t.Fatalf("ListOwnSRSEnrollments(user1) len = %d, want 2", len(ownerEnrollments))
	}
	if ownerEnrollments[0].OwnerUserID != user1.ID || ownerEnrollments[0].ParentCollectionID.Valid || ownerEnrollments[0].MemberRole != "" {
		t.Fatalf("owner enrollment projection = %+v, want owner=%d parent=NULL member_role=\"\"", ownerEnrollments[0], user1.ID)
	}
	ownerEnr, err := wq.GetOwnSRSEnrollment(ctx, sqlcgen.GetOwnSRSEnrollmentParams{
		UserID:           user1.ID,
		RootCollectionID: rootColID,
	})
	if err != nil {
		t.Fatalf("GetOwnSRSEnrollment(user1): %v", err)
	}
	if ownerEnr.OwnerUserID != user1.ID || ownerEnr.ParentCollectionID.Valid || ownerEnr.MemberRole != "" {
		t.Fatalf("GetOwnSRSEnrollment(user1) = %+v, want owner=%d parent=NULL member_role=\"\"", ownerEnr, user1.ID)
	}
	if _, err := database.writer.ExecContext(ctx, `
		INSERT INTO collection_members (collection_id, user_id, role, added_by_user_id, created_at, updated_at)
		VALUES (?, ?, 'editor', ?, 1000, 1000)`, rootColID, user2.ID, user1.ID); err != nil {
		t.Fatalf("insert collection_members(user2): %v", err)
	}
	if _, err := wq.UpsertOwnSRSEnrollment(ctx, sqlcgen.UpsertOwnSRSEnrollmentParams{
		UserID:            user2.ID,
		RootCollectionID:  rootColID,
		Status:            "active",
		Priority:          0,
		OverrideCardTypes: 0,
		CreatedAt:         1000,
		UpdatedAt:         1000,
	}); err != nil {
		t.Fatalf("UpsertOwnSRSEnrollment(user2): %v", err)
	}
	memberEnrollments, err := wq.ListOwnSRSEnrollments(ctx, user2.ID)
	if err != nil {
		t.Fatalf("ListOwnSRSEnrollments(user2): %v", err)
	}
	if len(memberEnrollments) != 1 || memberEnrollments[0].OwnerUserID != user1.ID || memberEnrollments[0].ParentCollectionID.Valid || memberEnrollments[0].MemberRole != "editor" {
		t.Fatalf("ListOwnSRSEnrollments(user2) = %+v, want 1 row with owner=%d parent=NULL member_role=editor", memberEnrollments, user1.ID)
	}
	memberEnr, err := wq.GetOwnSRSEnrollment(ctx, sqlcgen.GetOwnSRSEnrollmentParams{
		UserID:           user2.ID,
		RootCollectionID: rootColID,
	})
	if err != nil {
		t.Fatalf("GetOwnSRSEnrollment(user2): %v", err)
	}
	if memberEnr.OwnerUserID != user1.ID || memberEnr.ParentCollectionID.Valid || memberEnr.MemberRole != "editor" {
		t.Fatalf("GetOwnSRSEnrollment(user2) = %+v, want owner=%d parent=NULL member_role=editor", memberEnr, user1.ID)
	}

	// Review logs: 1 with attempt_key + 2 with NULL attempt_key (both allowed).
	if _, err := wq.InsertOwnSRSReviewLog(ctx, sqlcgen.InsertOwnSRSReviewLogParams{
		PublicID:           "srlog00000000001",
		SrsCardID:          gradCard.ID,
		UserID:             user1.ID,
		CardGeneration:     1,
		Rating:             "good",
		ElapsedDays:        0,
		ScheduledDays:      2.5,
		PreState:           "new",
		PreStability:       0,
		PreDifficulty:      0,
		PreStep:            0,
		PostState:          "review",
		PostStability:      2.5,
		PostDifficulty:     5.0,
		PostStep:           0,
		Overridden:         0,
		Modality:           "typed",
		DurationMs:         sql.NullInt64{Int64: 1200, Valid: true},
		SourceCollectionID: sql.NullInt64{Int64: tempColID, Valid: true},
		AttemptKey:         sql.NullString{String: "att-1", Valid: true},
		ReviewedAt:         1500,
	}); err != nil {
		t.Fatalf("InsertOwnSRSReviewLog(att-1): %v", err)
	}
	for _, pub := range []string{"srlogNullKey0001", "srlogNullKey0002"} {
		if _, err := wq.InsertOwnSRSReviewLog(ctx, sqlcgen.InsertOwnSRSReviewLogParams{
			PublicID:       pub,
			SrsCardID:      gradCard.ID,
			UserID:         user1.ID,
			CardGeneration: 1,
			Rating:         "good",
			ElapsedDays:    1,
			ScheduledDays:  3,
			PreState:       "review",
			PreStability:   2.5,
			PreDifficulty:  5.0,
			PreStep:        0,
			PostState:      "review",
			PostStability:  4.0,
			PostDifficulty: 4.8,
			PostStep:       0,
			Overridden:     0,
			Modality:       "flip",
			ReviewedAt:     1600,
		}); err != nil {
			t.Fatalf("InsertOwnSRSReviewLog(%s): %v", pub, err)
		}
	}

	// Lesson session, entries, and cards.
	sess, err := wq.CreateOwnSRSLessonSession(ctx, sqlcgen.CreateOwnSRSLessonSessionParams{
		PublicID:           "sless00000000001",
		UserID:             user1.ID,
		Status:             "active",
		Phase:              "intro",
		SourceCollectionID: sql.NullInt64{Int64: tempColID, Valid: true},
		FacetBudget:        10,
		Locale:             "en",
		IntroIndex:         0,
		Modality:           "typed",
		MeaningStrictness:  "any_one",
		ReadingStrictness:  "count_shown",
		OkuriganaMode:      "guided",
		CreatedAt:          1000,
		UpdatedAt:          1000,
		LastActivityAt:     1000,
		ExpiresAt:          5000,
	})
	if err != nil {
		t.Fatalf("CreateOwnSRSLessonSession: %v", err)
	}
	sessEntry, err := wq.CreateOwnSRSLessonSessionEntry(ctx, sqlcgen.CreateOwnSRSLessonSessionEntryParams{
		SessionID:          sess.ID,
		UserID:             user1.ID,
		Position:           0,
		EntryID:            sql.NullInt64{Int64: tempEntry.ID, Valid: true},
		EntryPublicID:      tempEntry.PublicID,
		EntryKind:          "kanji",
		OriginCollectionID: sql.NullInt64{Int64: tempColID, Valid: true},
		OriginLocale:       "en",
		PayloadVersion:     1,
		IntroPayloadJson:   `{}`,
	})
	if err != nil {
		t.Fatalf("CreateOwnSRSLessonSessionEntry: %v", err)
	}
	if err := wq.CreateOwnSRSLessonSessionCard(ctx, sqlcgen.CreateOwnSRSLessonSessionCardParams{
		PublicID:       "slcrd00000000001",
		SessionID:      sess.ID,
		LessonEntryID:  sessEntry.ID,
		UserID:         user1.ID,
		QueuePosition:  0,
		CardType:       "kanji_meaning",
		FacetKey:       "meaning",
		PayloadVersion: 1,
		PayloadJson:    `{}`,
	}); err != nil {
		t.Fatalf("CreateOwnSRSLessonSessionCard: %v", err)
	}

	assertNoForeignKeyViolations(ctx, t, database.writer, "after populating v20 tables")

	// 4. Negative constraints.
	t.Run("non-root collection enrollment trigger insert and update", func(t *testing.T) {
		if _, err := database.writer.ExecContext(ctx, `
			INSERT INTO srs_deck_enrollments (user_id, root_collection_id)
			VALUES (?, ?)`, user1.ID, childColID); err == nil {
			t.Fatal("expected trigger failure inserting child collection enrollment")
		}
		if _, err := database.writer.ExecContext(ctx, `
			UPDATE srs_deck_enrollments
			SET root_collection_id = ?
			WHERE user_id = ? AND root_collection_id = ?`, childColID, user1.ID, rootColID); err == nil {
			t.Fatal("expected trigger failure updating enrollment to child collection")
		}
	})

	t.Run("override_card_types enforcement", func(t *testing.T) {
		if _, err := database.writer.ExecContext(ctx, `
			INSERT INTO srs_deck_enrollment_card_types (user_id, root_collection_id, override_card_types, card_type)
			VALUES (?, ?, 1, 'kanji_meaning')`, user1.ID, tempColID); err == nil {
			t.Fatal("expected FK failure inserting card type override when override_card_types = 0")
		}
		if _, err := database.writer.ExecContext(ctx, `
			INSERT INTO srs_deck_enrollment_card_types (user_id, root_collection_id, override_card_types, card_type)
			VALUES (?, ?, 0, 'kanji_meaning')`, user1.ID, tempColID); err == nil {
			t.Fatal("expected CHECK failure inserting override_card_types = 0 child row")
		}
		if _, err := database.writer.ExecContext(ctx, `
			UPDATE srs_deck_enrollments
			SET override_card_types = 0
			WHERE user_id = ? AND root_collection_id = ?`, user1.ID, rootColID); err == nil {
			t.Fatal("expected FK failure flipping override_card_types 1 -> 0 with existing child row")
		}
	})

	t.Run("coupled card_type and facet_key CHECK", func(t *testing.T) {
		if _, err := database.writer.ExecContext(ctx, `
			INSERT INTO srs_cards (public_id, user_id, entry_id, card_type, facet_key)
			VALUES ('scardBadPair0001', ?, ?, 'radical_naming', 'meaning')`, user1.ID, radEntry.ID); err == nil {
			t.Fatal("expected CHECK failure for mismatched (card_type, facet_key) on srs_cards")
		}
		if _, err := database.writer.ExecContext(ctx, `
			INSERT INTO srs_cards (public_id, user_id, entry_id, card_type, facet_key)
			VALUES ('scardBadPair0002', ?, ?, 'kanji_reading', 'reading:vocab')`, user1.ID, kanjiEntry.ID); err == nil {
			t.Fatal("expected CHECK failure for mismatched kanji_reading facet_key on srs_cards")
		}
		if _, err := database.writer.ExecContext(ctx, `
			INSERT INTO srs_lesson_session_cards (
				public_id, session_id, lesson_entry_id, user_id, queue_position,
				card_type, facet_key, payload_json
			) VALUES ('slcrdBadPair0001', ?, ?, ?, 1, 'kanji_writing', 'name', '{}')`,
			sess.ID, sessEntry.ID, user1.ID); err == nil {
			t.Fatal("expected CHECK failure for mismatched (card_type, facet_key) on srs_lesson_session_cards")
		}
	})

	t.Run("fsrs_weights_json length and type CHECK", func(t *testing.T) {
		cases := []string{
			`[1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20]`,
			`[1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22]`,
			`{"w":[]}`,
		}
		for _, bad := range cases {
			if _, err := database.writer.ExecContext(ctx, `
				UPDATE srs_user_settings SET fsrs_weights_json = ? WHERE user_id = ?`,
				bad, user2.ID); err == nil {
				t.Fatalf("expected CHECK failure for fsrs_weights_json = %s", bad)
			}
		}
	})

	t.Run("duplicate attempt_key rejected", func(t *testing.T) {
		if _, err := wq.InsertOwnSRSReviewLog(ctx, sqlcgen.InsertOwnSRSReviewLogParams{
			PublicID:       "srlogDupKey00001",
			SrsCardID:      gradCard.ID,
			UserID:         user1.ID,
			CardGeneration: 1,
			Rating:         "good",
			ElapsedDays:    0,
			ScheduledDays:  2.5,
			PreState:       "new",
			PreStability:   0,
			PreDifficulty:  0,
			PreStep:        0,
			PostState:      "review",
			PostStability:  2.5,
			PostDifficulty: 5.0,
			PostStep:       0,
			Overridden:     0,
			Modality:       "typed",
			AttemptKey:     sql.NullString{String: "att-1", Valid: true},
			ReviewedAt:     1501,
		}); err == nil {
			t.Fatal("expected UNIQUE failure for duplicate (user_id, srs_card_id, attempt_key)")
		}
	})

	t.Run("invalid lesson session card last_attempt_key rejected", func(t *testing.T) {
		badKeys := []string{
			"",
			"   ",
			" padded",
			"padded ",
			strings.Repeat("a", 65),
		}
		for _, bad := range badKeys {
			if _, err := database.writer.ExecContext(ctx, `
				UPDATE srs_lesson_session_cards
				SET last_attempt_key = ?
				WHERE public_id = 'slcrd00000000001'`, bad); err == nil {
				t.Fatalf("expected CHECK failure for srs_lesson_session_cards.last_attempt_key = %q", bad)
			}
		}
	})

	t.Run("CountOwnDueSRSCardsByState and BuryOwnSiblingSRSCards idempotency", func(t *testing.T) {
		if rows, err := wq.UpsertOwnSRSCardOnGraduation(ctx, sqlcgen.UpsertOwnSRSCardOnGraduationParams{
			PublicID:           "scardVocabMean01",
			UserID:             user1.ID,
			EntryID:            vocabEntry.ID,
			CardType:           "vocab_meaning",
			FacetKey:           "meaning",
			FsrsState:          "review",
			Stability:          1.5,
			Difficulty:         4.5,
			ElapsedDays:        0,
			ScheduledDays:      1.5,
			Reps:               1,
			Lapses:             0,
			Step:               0,
			DueAt:              sql.NullInt64{Int64: 2050, Valid: true},
			GraduatedAt:        sql.NullInt64{Int64: 1000, Valid: true},
			OriginCollectionID: sql.NullInt64{Int64: rootColID, Valid: true},
			OriginLocale:       "en",
			LearnedTargetsJson: `{}`,
			Now:                1000,
		}); err != nil || rows != 1 {
			t.Fatalf("UpsertOwnSRSCardOnGraduation(vocab_meaning) = (%d, %v), want (1, nil)", rows, err)
		}
		if rows, err := wq.UpsertOwnSRSCardOnGraduation(ctx, sqlcgen.UpsertOwnSRSCardOnGraduationParams{
			PublicID:           "scardKanjiRlrn01",
			UserID:             user1.ID,
			EntryID:            kanjiEntry.ID,
			CardType:           "kanji_reading",
			FacetKey:           "reading:kun",
			FsrsState:          "relearning",
			Stability:          0.8,
			Difficulty:         5.5,
			ElapsedDays:        0,
			ScheduledDays:      0,
			Reps:               2,
			Lapses:             1,
			Step:               0,
			DueAt:              sql.NullInt64{Int64: 1980, Valid: true},
			GraduatedAt:        sql.NullInt64{Int64: 1000, Valid: true},
			OriginCollectionID: sql.NullInt64{Int64: rootColID, Valid: true},
			OriginLocale:       "en",
			LearnedTargetsJson: `{}`,
			Now:                1000,
		}); err != nil || rows != 1 {
			t.Fatalf("UpsertOwnSRSCardOnGraduation(kanji_reading relearning) = (%d, %v), want (1, nil)", rows, err)
		}
		vocabReadCard, err := wq.GetOwnSRSCardByPublicID(ctx, sqlcgen.GetOwnSRSCardByPublicIDParams{
			UserID:   user1.ID,
			PublicID: "scardGradVocab01",
		})
		if err != nil {
			t.Fatalf("GetOwnSRSCardByPublicID(scardGradVocab01): %v", err)
		}

		counts, err := wq.CountOwnDueSRSCardsByState(ctx, sqlcgen.CountOwnDueSRSCardsByStateParams{
			UserID: user1.ID,
			Now:    2100,
		})
		if err != nil {
			t.Fatalf("CountOwnDueSRSCardsByState: %v", err)
		}
		if counts.LearningCount != 1 || counts.RelearningCount != 1 || counts.ReviewCount != 3 {
			t.Fatalf("CountOwnDueSRSCardsByState(before bury) = %+v, want {1, 1, 3}", counts)
		}

		buried, err := wq.BuryOwnSiblingSRSCards(ctx, sqlcgen.BuryOwnSiblingSRSCardsParams{
			BuriedUntil:   sql.NullInt64{Int64: 5000, Valid: true},
			UpdatedAt:     2100,
			UserID:        user1.ID,
			EntryID:       vocabEntry.ID,
			ExcludeCardID: vocabReadCard.ID,
			DueBefore:     2100,
		})
		if err != nil || buried != 1 {
			t.Fatalf("BuryOwnSiblingSRSCards(first) = (%d, %v), want (1, nil)", buried, err)
		}

		buriedRepeat, err := wq.BuryOwnSiblingSRSCards(ctx, sqlcgen.BuryOwnSiblingSRSCardsParams{
			BuriedUntil:   sql.NullInt64{Int64: 5000, Valid: true},
			UpdatedAt:     2101,
			UserID:        user1.ID,
			EntryID:       vocabEntry.ID,
			ExcludeCardID: vocabReadCard.ID,
			DueBefore:     2100,
		})
		if err != nil || buriedRepeat != 0 {
			t.Fatalf("BuryOwnSiblingSRSCards(repeat same buried_until) = (%d, %v), want (0, nil)", buriedRepeat, err)
		}

		buriedEarlier, err := wq.BuryOwnSiblingSRSCards(ctx, sqlcgen.BuryOwnSiblingSRSCardsParams{
			BuriedUntil:   sql.NullInt64{Int64: 4000, Valid: true},
			UpdatedAt:     2102,
			UserID:        user1.ID,
			EntryID:       vocabEntry.ID,
			ExcludeCardID: vocabReadCard.ID,
			DueBefore:     2100,
		})
		if err != nil || buriedEarlier != 0 {
			t.Fatalf("BuryOwnSiblingSRSCards(earlier buried_until) = (%d, %v), want (0, nil)", buriedEarlier, err)
		}

		countsAfterBury, err := wq.CountOwnDueSRSCardsByState(ctx, sqlcgen.CountOwnDueSRSCardsByStateParams{
			UserID: user1.ID,
			Now:    2100,
		})
		if err != nil {
			t.Fatalf("CountOwnDueSRSCardsByState(after bury): %v", err)
		}
		if countsAfterBury.LearningCount != 1 || countsAfterBury.RelearningCount != 1 || countsAfterBury.ReviewCount != 2 {
			t.Fatalf("CountOwnDueSRSCardsByState(after bury) = %+v, want {1, 1, 2}", countsAfterBury)
		}

		buriedLater, err := wq.BuryOwnSiblingSRSCards(ctx, sqlcgen.BuryOwnSiblingSRSCardsParams{
			BuriedUntil:   sql.NullInt64{Int64: 6000, Valid: true},
			UpdatedAt:     2103,
			UserID:        user1.ID,
			EntryID:       vocabEntry.ID,
			ExcludeCardID: vocabReadCard.ID,
			DueBefore:     2100,
		})
		if err != nil || buriedLater != 1 {
			t.Fatalf("BuryOwnSiblingSRSCards(later buried_until) = (%d, %v), want (1, nil)", buriedLater, err)
		}
	})

	t.Run("cross-user composite FKs rejected", func(t *testing.T) {
		if _, err := database.writer.ExecContext(ctx, `
			INSERT INTO srs_review_logs (
				public_id, srs_card_id, user_id, card_generation, rating,
				elapsed_days, scheduled_days,
				pre_state, pre_stability, pre_difficulty, pre_step,
				post_state, post_stability, post_difficulty, post_step,
				modality
			) VALUES (
				'srlogCrossUsr001', ?, ?, 1, 'good',
				0, 1,
				'new', 0, 0, 0,
				'review', 1, 5, 0,
				'typed'
			)`, gradCard.ID, user2.ID); err == nil {
			t.Fatal("expected composite FK failure on srs_review_logs for mismatched user_id")
		}
		if _, err := database.writer.ExecContext(ctx, `
			INSERT INTO srs_lesson_session_entries (
				session_id, user_id, position, entry_id, entry_public_id, entry_kind,
				origin_locale, intro_payload_json
			) VALUES (?, ?, 9, ?, ?, 'kanji', 'en', '{}')`,
			sess.ID, user2.ID, kanjiEntry.ID, kanjiEntry.PublicID); err == nil {
			t.Fatal("expected composite FK failure on srs_lesson_session_entries for mismatched user_id")
		}
		if _, err := database.writer.ExecContext(ctx, `
			INSERT INTO srs_lesson_session_cards (
				public_id, session_id, lesson_entry_id, user_id, queue_position,
				card_type, facet_key, payload_json
			) VALUES ('slcrdCrossUsr001', ?, ?, ?, 9, 'kanji_reading', 'reading:on', '{}')`,
			sess.ID, sessEntry.ID, user2.ID); err == nil {
			t.Fatal("expected composite FK failure on srs_lesson_session_cards for mismatched user_id")
		}
	})

	t.Run("srs_cards state-machine CHECK", func(t *testing.T) {
		if _, err := database.writer.ExecContext(ctx, `
			INSERT INTO srs_cards (public_id, user_id, entry_id, card_type, facet_key, due_at, graduated_at, fsrs_state)
			VALUES ('scardBadSM000001', ?, ?, 'kanji_writing', 'writing', 2000, NULL, 'new')`,
			user2.ID, kanjiEntry.ID); err == nil {
			t.Fatal("expected CHECK failure for graduated_at IS NULL with due_at IS NOT NULL")
		}
		if _, err := database.writer.ExecContext(ctx, `
			INSERT INTO srs_cards (public_id, user_id, entry_id, card_type, facet_key, due_at, graduated_at, fsrs_state)
			VALUES ('scardBadSM000002', ?, ?, 'kanji_writing', 'writing', NULL, NULL, 'learning')`,
			user2.ID, kanjiEntry.ID); err == nil {
			t.Fatal("expected CHECK failure for graduated_at IS NULL with fsrs_state = 'learning'")
		}
		if _, err := database.writer.ExecContext(ctx, `
			INSERT INTO srs_cards (public_id, user_id, entry_id, card_type, facet_key, due_at, graduated_at, fsrs_state)
			VALUES ('scardBadSM000003', ?, ?, 'kanji_writing', 'writing', NULL, 1000, 'review')`,
			user2.ID, kanjiEntry.ID); err == nil {
			t.Fatal("expected CHECK failure for graduated_at IS NOT NULL with due_at IS NULL")
		}
	})

	t.Run("UpsertOwnSRSCardOnGraduation and triage semantics", func(t *testing.T) {
		// Already graduated -> 0 rows.
		if rows, err := wq.UpsertOwnSRSCardOnGraduation(ctx, sqlcgen.UpsertOwnSRSCardOnGraduationParams{
			PublicID:           "scardDupGrad0001",
			UserID:             user1.ID,
			EntryID:            kanjiEntry.ID,
			CardType:           "kanji_meaning",
			FacetKey:           "meaning",
			FsrsState:          "learning",
			Stability:          1,
			Difficulty:         5,
			ElapsedDays:        0,
			ScheduledDays:      0,
			Reps:               0,
			Lapses:             0,
			Step:               0,
			DueAt:              sql.NullInt64{Int64: 9999, Valid: true},
			GraduatedAt:        sql.NullInt64{Int64: 9000, Valid: true},
			OriginCollectionID: sql.NullInt64{Int64: rootColID, Valid: true},
			OriginLocale:       "en",
			LearnedTargetsJson: `{}`,
			Now:                9000,
		}); err != nil || rows != 0 {
			t.Fatalf("UpsertOwnSRSCardOnGraduation(already graduated) = (%d, %v), want (0, nil)", rows, err)
		}

		// Triage new unlearned card as 'known' -> graduation returns 0 rows.
		if rows, err := wq.UpsertOwnSRSCardOnTriage(ctx, sqlcgen.UpsertOwnSRSCardOnTriageParams{
			PublicID:           "scardKnown000001",
			UserID:             user2.ID,
			EntryID:            kanjiEntry.ID,
			CardType:           "kanji_meaning",
			FacetKey:           "meaning",
			Status:             "known",
			OriginCollectionID: sql.NullInt64{Int64: rootColID, Valid: true},
			OriginLocale:       "en",
			Now:                1000,
		}); err != nil || rows != 1 {
			t.Fatalf("UpsertOwnSRSCardOnTriage(known) = (%d, %v), want (1, nil)", rows, err)
		}
		if rows, err := wq.UpsertOwnSRSCardOnGraduation(ctx, sqlcgen.UpsertOwnSRSCardOnGraduationParams{
			PublicID:           "scardKnownGrad01",
			UserID:             user2.ID,
			EntryID:            kanjiEntry.ID,
			CardType:           "kanji_meaning",
			FacetKey:           "meaning",
			FsrsState:          "learning",
			Stability:          1,
			Difficulty:         5,
			ElapsedDays:        0,
			ScheduledDays:      0,
			Reps:               0,
			Lapses:             0,
			Step:               0,
			DueAt:              sql.NullInt64{Int64: 2000, Valid: true},
			GraduatedAt:        sql.NullInt64{Int64: 1000, Valid: true},
			OriginCollectionID: sql.NullInt64{Int64: rootColID, Valid: true},
			OriginLocale:       "en",
			LearnedTargetsJson: `{}`,
			Now:                1000,
		}); err != nil || rows != 0 {
			t.Fatalf("UpsertOwnSRSCardOnGraduation(known) = (%d, %v), want (0, nil)", rows, err)
		}

		// Ungraduated active row -> graduation updates and returns 1.
		if _, err := database.writer.ExecContext(ctx, `
			INSERT INTO srs_cards (public_id, user_id, entry_id, card_type, facet_key, status, fsrs_state)
			VALUES ('scardActiveNew01', ?, ?, 'kanji_writing', 'writing', 'active', 'new')`,
			user2.ID, kanjiEntry.ID); err != nil {
			t.Fatalf("insert ungraduated active card: %v", err)
		}
		if rows, err := wq.UpsertOwnSRSCardOnGraduation(ctx, sqlcgen.UpsertOwnSRSCardOnGraduationParams{
			PublicID:           "scardActiveNew02",
			UserID:             user2.ID,
			EntryID:            kanjiEntry.ID,
			CardType:           "kanji_writing",
			FacetKey:           "writing",
			FsrsState:          "learning",
			Stability:          1.2,
			Difficulty:         4.5,
			ElapsedDays:        0,
			ScheduledDays:      0,
			Reps:               0,
			Lapses:             0,
			Step:               0,
			DueAt:              sql.NullInt64{Int64: 3000, Valid: true},
			GraduatedAt:        sql.NullInt64{Int64: 2100, Valid: true},
			OriginCollectionID: sql.NullInt64{Int64: rootColID, Valid: true},
			OriginLocale:       "en",
			LearnedTargetsJson: `{}`,
			Now:                2100,
		}); err != nil || rows != 1 {
			t.Fatalf("UpsertOwnSRSCardOnGraduation(active ungraduated) = (%d, %v), want (1, nil)", rows, err)
		}

		// Unlearned-only triage skips already-graduated card; IncludingGraduated updates status while preserving FSRS + origin.
		if rows, err := wq.UpsertOwnSRSCardOnTriage(ctx, sqlcgen.UpsertOwnSRSCardOnTriageParams{
			PublicID:           "scardTriageSkip1",
			UserID:             user1.ID,
			EntryID:            kanjiEntry.ID,
			CardType:           "kanji_meaning",
			FacetKey:           "meaning",
			Status:             "suspended",
			OriginCollectionID: sql.NullInt64{Int64: rootColID, Valid: true},
			OriginLocale:       "de",
			Now:                2500,
		}); err != nil || rows != 0 {
			t.Fatalf("UpsertOwnSRSCardOnTriage(graduated) = (%d, %v), want (0, nil)", rows, err)
		}
		if rows, err := wq.UpsertOwnSRSCardOnTriageIncludingGraduated(ctx, sqlcgen.UpsertOwnSRSCardOnTriageIncludingGraduatedParams{
			PublicID:           "scardTriageInc01",
			UserID:             user1.ID,
			EntryID:            kanjiEntry.ID,
			CardType:           "kanji_meaning",
			FacetKey:           "meaning",
			Status:             "suspended",
			OriginCollectionID: sql.NullInt64{Int64: rootColID, Valid: true},
			OriginLocale:       "de",
			Now:                2500,
		}); err != nil || rows != 1 {
			t.Fatalf("UpsertOwnSRSCardOnTriageIncludingGraduated(graduated) = (%d, %v), want (1, nil)", rows, err)
		}
		afterTriage, err := wq.GetOwnSRSCardByPublicID(ctx, sqlcgen.GetOwnSRSCardByPublicIDParams{
			UserID:   user1.ID,
			PublicID: "scardGradKanji01",
		})
		if err != nil {
			t.Fatalf("GetOwnSRSCardByPublicID(after triage): %v", err)
		}
		if afterTriage.Status != "suspended" || afterTriage.Stability != 2.5 || !afterTriage.GraduatedAt.Valid ||
			!afterTriage.OriginCollectionID.Valid || afterTriage.OriginCollectionID.Int64 != tempColID || afterTriage.OriginLocale != "en" {
			t.Fatalf("triage including graduated did not preserve FSRS/origin: %+v", afterTriage)
		}
	})

	t.Run("ON DELETE SET NULL preserves cards, logs, sessions, and lesson entries", func(t *testing.T) {
		if _, err := database.writer.ExecContext(ctx, `DELETE FROM collections WHERE id = ?`, tempColID); err != nil {
			t.Fatalf("delete temp collection: %v", err)
		}
		if _, err := database.writer.ExecContext(ctx, `DELETE FROM lexicon_entries WHERE id = ?`, tempEntry.ID); err != nil {
			t.Fatalf("delete temp entry: %v", err)
		}
		assertNoForeignKeyViolations(ctx, t, database.writer, "after ON DELETE SET NULL")

		var cardOrigin sql.NullInt64
		if err := database.writer.QueryRowContext(ctx,
			`SELECT origin_collection_id FROM srs_cards WHERE id = ?`, gradCard.ID,
		).Scan(&cardOrigin); err != nil || cardOrigin.Valid {
			t.Fatalf("card origin_collection_id after delete = (%+v, %v), want NULL", cardOrigin, err)
		}
		var logSource sql.NullInt64
		if err := database.writer.QueryRowContext(ctx,
			`SELECT source_collection_id FROM srs_review_logs WHERE public_id = 'srlog00000000001'`,
		).Scan(&logSource); err != nil || logSource.Valid {
			t.Fatalf("review log source_collection_id after delete = (%+v, %v), want NULL", logSource, err)
		}
		var sessSource sql.NullInt64
		if err := database.writer.QueryRowContext(ctx,
			`SELECT source_collection_id FROM srs_lesson_sessions WHERE id = ?`, sess.ID,
		).Scan(&sessSource); err != nil || sessSource.Valid {
			t.Fatalf("lesson session source_collection_id after delete = (%+v, %v), want NULL", sessSource, err)
		}
		var entryID, entryOrigin sql.NullInt64
		if err := database.writer.QueryRowContext(ctx,
			`SELECT entry_id, origin_collection_id FROM srs_lesson_session_entries WHERE id = ?`, sessEntry.ID,
		).Scan(&entryID, &entryOrigin); err != nil || entryID.Valid || entryOrigin.Valid {
			t.Fatalf("lesson session entry after delete = (entry_id=%+v origin=%+v err=%v), want NULL/NULL", entryID, entryOrigin, err)
		}
	})

	// 5. Roll back v20 -> v19 and verify all SRS tables & triggers dropped, v19 rows survive.
	if _, err := provider.DownTo(ctx, 19); err != nil {
		t.Fatalf("DownTo(19): %v", err)
	}
	assertNoForeignKeyViolations(ctx, t, database.writer, "after DownTo(19)")
	assertSRSSchemaObjects(ctx, t, database.writer, false, "after DownTo(19)")

	var usersCnt, colsCnt, entriesCnt int
	if err := database.writer.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE id IN (?, ?)`, user1.ID, user2.ID).Scan(&usersCnt); err != nil {
		t.Fatalf("count users after DownTo(19): %v", err)
	}
	if err := database.writer.QueryRowContext(ctx, `SELECT COUNT(*) FROM collections WHERE id IN (?, ?)`, rootColID, childColID).Scan(&colsCnt); err != nil {
		t.Fatalf("count collections after DownTo(19): %v", err)
	}
	if err := database.writer.QueryRowContext(ctx, `SELECT COUNT(*) FROM lexicon_entries WHERE id IN (?, ?, ?)`, radEntry.ID, kanjiEntry.ID, vocabEntry.ID).Scan(&entriesCnt); err != nil {
		t.Fatalf("count lexicon_entries after DownTo(19): %v", err)
	}
	if usersCnt != 2 || colsCnt != 2 || entriesCnt != 3 {
		t.Fatalf("surviving v19 rows = users:%d cols:%d entries:%d, want 2/2/3", usersCnt, colsCnt, entriesCnt)
	}

	// 6. Re-apply UpTo(20) and verify clean schema & zero FK violations.
	if _, err := provider.UpTo(ctx, 20); err != nil {
		t.Fatalf("re-UpTo(20): %v", err)
	}
	assertNoForeignKeyViolations(ctx, t, database.writer, "after re-UpTo(20)")
	assertSRSSchemaObjects(ctx, t, database.writer, true, "after re-UpTo(20)")
}

func assertSRSSchemaObjects(ctx context.Context, t *testing.T, conn *sql.DB, wantPresent bool, stage string) {
	t.Helper()
	want := 0
	if wantPresent {
		want = 1
	}
	for _, tbl := range srsTables {
		var cnt int
		if err := conn.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?`, tbl,
		).Scan(&cnt); err != nil {
			t.Fatalf("%s: check table %s: %v", stage, tbl, err)
		}
		if cnt != want {
			t.Fatalf("%s: table %s count = %d, want %d", stage, tbl, cnt, want)
		}
	}
	for _, trg := range srsTriggers {
		var cnt int
		if err := conn.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM sqlite_master WHERE type = 'trigger' AND name = ?`, trg,
		).Scan(&cnt); err != nil {
			t.Fatalf("%s: check trigger %s: %v", stage, trg, err)
		}
		if cnt != want {
			t.Fatalf("%s: trigger %s count = %d, want %d", stage, trg, cnt, want)
		}
	}
}
