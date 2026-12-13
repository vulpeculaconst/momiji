package db

import (
	"context"
	"database/sql"
	"errors"
	"io/fs"
	"slices"
	"testing"

	"github.com/pressly/goose/v3"

	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
)

func insertTestUser(ctx context.Context, t *testing.T, q *sqlcgen.Queries, publicID, username, role string) sqlcgen.CreateUserRow {
	t.Helper()
	row, err := q.CreateUser(ctx, sqlcgen.CreateUserParams{
		PublicID:           publicID,
		Username:           username,
		UsernameNorm:       username,
		DisplayName:        username,
		GlobalRole:         role,
		PasswordHash:       sql.NullString{String: "$argon2id$v=19$m=65536,t=2,p=1$salt$hash", Valid: true},
		PasswordUpdatedAt:  sql.NullInt64{Int64: 1000, Valid: true},
		MustChangePassword: 0,
	})
	if err != nil {
		t.Fatalf("CreateUser(%s): %v", username, err)
	}
	return row
}

func insertTestKanjiWithReading(ctx context.Context, t *testing.T, q *sqlcgen.Queries, publicID, char, meaning string, kangxiRadID sql.NullInt64) sqlcgen.LexiconEntry {
	t.Helper()
	entry, err := q.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{
		PublicID: publicID,
		Kind:     "kanji",
	})
	if err != nil {
		t.Fatalf("CreateLexiconEntry(%s): %v", publicID, err)
	}
	if _, err := q.CreateKanji(ctx, sqlcgen.CreateKanjiParams{
		ID:              entry.ID,
		Character:       char,
		StrokeCount:     4,
		KangxiRadicalID: kangxiRadID,
	}); err != nil {
		t.Fatalf("CreateKanji(%s): %v", char, err)
	}
	if _, err := q.InsertKanjiMeaning(ctx, sqlcgen.InsertKanjiMeaningParams{
		KanjiID:   entry.ID,
		Locale:    "en",
		Meaning:   meaning,
		IsPrimary: 1,
		SortOrder: 0,
	}); err != nil {
		t.Fatalf("InsertKanjiMeaning(%s): %v", meaning, err)
	}
	if _, err := q.InsertKanjiReading(ctx, sqlcgen.InsertKanjiReadingParams{
		KanjiID:     entry.ID,
		ReadingType: "kun",
		Reading:     "ひ",
		Okurigana:   "",
		IsPrimary:   1,
		IsJoyo:      1,
		SortOrder:   0,
	}); err != nil {
		t.Fatalf("InsertKanjiReading(%s): %v", char, err)
	}
	return entry
}

func TestMigration00006UpDownReUpAndCascades(t *testing.T) {
	ctx := t.Context()
	database, _ := openTestDB(t)
	wq := database.WriteQueries()
	rq := database.ReadQueries()

	owner := insertTestUser(ctx, t, wq, "usrOwner00000001", "owner", "curator")
	member := insertTestUser(ctx, t, wq, "usrMember0000001", "member", "user")
	subscriber := insertTestUser(ctx, t, wq, "usrSub0000000001", "sub", "user")

	rad, err := insertTestRadical(ctx, wq, "radFire000000001", "fire", "火", 4)
	if err != nil {
		t.Fatalf("insertTestRadical: %v", err)
	}
	kanjiEntry := insertTestKanjiWithReading(ctx, t, wq, "kanSun0000000001", "日", "sun", sql.NullInt64{Int64: rad.ID, Valid: true})

	// 1. User overlay + synonyms + tags + hidden readings survive kanji_readings replace sync.
	if _, err := wq.UpsertOwnOverlay(ctx, sqlcgen.UpsertOwnOverlayParams{
		UserID:          owner.ID,
		EntryID:         kanjiEntry.ID,
		MeaningMnemonic: "Bright sun",
		ReadingMnemonic: "Hi!",
		PersonalNote:    "Check stroke order",
		Bookmarked:      1,
		CreatedAt:       1000,
		UpdatedAt:       1000,
	}); err != nil {
		t.Fatalf("UpsertOwnOverlay: %v", err)
	}
	if err := wq.InsertOwnOverlaySynonym(ctx, sqlcgen.InsertOwnOverlaySynonymParams{
		UserID:      owner.ID,
		EntryID:     kanjiEntry.ID,
		Synonym:     "Day",
		SynonymNorm: "day",
		SortOrder:   0,
		CreatedAt:   1000,
	}); err != nil {
		t.Fatalf("InsertOwnOverlaySynonym: %v", err)
	}
	if err := wq.InsertOwnOverlayTag(ctx, sqlcgen.InsertOwnOverlayTagParams{
		UserID:    owner.ID,
		EntryID:   kanjiEntry.ID,
		Tag:       "JLPT-N5",
		TagNorm:   "jlpt-n5",
		CreatedAt: 1000,
	}); err != nil {
		t.Fatalf("InsertOwnOverlayTag: %v", err)
	}
	if err := wq.InsertOwnOverlayHiddenReading(ctx, sqlcgen.InsertOwnOverlayHiddenReadingParams{
		UserID:      owner.ID,
		EntryID:     kanjiEntry.ID,
		ReadingType: "kun",
		Reading:     "ひ",
		Okurigana:   "",
		CreatedAt:   1000,
	}); err != nil {
		t.Fatalf("InsertOwnOverlayHiddenReading: %v", err)
	}

	// Replace-sync deletion of kanji_readings must NOT fail or wipe user_overlay_hidden_readings.
	if _, err := wq.DeleteKanjiReadingsForSync(ctx, kanjiEntry.ID); err != nil {
		t.Fatalf("DeleteKanjiReadingsForSync: %v", err)
	}
	hiddenAfterSync, err := rq.ListOwnOverlayHiddenReadings(ctx, sqlcgen.ListOwnOverlayHiddenReadingsParams{
		UserID:  owner.ID,
		EntryID: kanjiEntry.ID,
	})
	if err != nil || len(hiddenAfterSync) != 1 {
		t.Fatalf("hidden readings after kanji_readings sync delete = (%+v, %v), want 1 preserved", hiddenAfterSync, err)
	}

	// Deleting user_overlays cascades synonyms, tags, and hidden readings.
	deletedOverlay, err := wq.DeleteOwnOverlay(ctx, sqlcgen.DeleteOwnOverlayParams{
		UserID:  owner.ID,
		EntryID: kanjiEntry.ID,
	})
	if err != nil || deletedOverlay != 1 {
		t.Fatalf("DeleteOwnOverlay = (%d, %v), want (1, nil)", deletedOverlay, err)
	}
	if syms, err := rq.ListOwnOverlaySynonyms(ctx, sqlcgen.ListOwnOverlaySynonymsParams{UserID: owner.ID, EntryID: kanjiEntry.ID}); err != nil || len(syms) != 0 {
		t.Fatalf("synonyms after overlay delete = (%+v, %v), want empty", syms, err)
	}
	if tags, err := rq.ListOwnOverlayTags(ctx, sqlcgen.ListOwnOverlayTagsParams{UserID: owner.ID, EntryID: kanjiEntry.ID}); err != nil || len(tags) != 0 {
		t.Fatalf("tags after overlay delete = (%+v, %v), want empty", tags, err)
	}
	if hidden, err := rq.ListOwnOverlayHiddenReadings(ctx, sqlcgen.ListOwnOverlayHiddenReadingsParams{UserID: owner.ID, EntryID: kanjiEntry.ID}); err != nil || len(hidden) != 0 {
		t.Fatalf("hidden readings after overlay delete = (%+v, %v), want empty", hidden, err)
	}

	// 2. Course -> Units -> Items / Members / Subscriptions cascade deletion under foreign_keys=ON.
	course, err := wq.CreateCollection(ctx, sqlcgen.CreateCollectionParams{
		PublicID:    "colCourse0000001",
		OwnerUserID: owner.ID,
		Kind:        "course",
		Title:       "Core Course",
		Description: "Two-level course",
		Visibility:  sql.NullString{String: "published", Valid: true},
		PublishedAt: sql.NullInt64{Int64: 1000, Valid: true},
		CreatedAt:   1000,
		UpdatedAt:   1000,
	})
	if err != nil {
		t.Fatalf("CreateCollection(course): %v", err)
	}
	unit1, err := wq.CreateCollectionUnit(ctx, sqlcgen.CreateCollectionUnitParams{
		PublicID:           "colUnit000000001",
		OwnerUserID:        owner.ID,
		ParentCollectionID: course.ID,
		SortOrder:          0,
		Title:              "Unit 1",
		Description:        "",
		CreatedAt:          1000,
		UpdatedAt:          1000,
	})
	if err != nil {
		t.Fatalf("CreateCollectionUnit: %v", err)
	}
	if _, err := wq.InsertCollectionItem(ctx, sqlcgen.InsertCollectionItemParams{
		CollectionID:  unit1.ID,
		EntryID:       kanjiEntry.ID,
		SortOrder:     0,
		Note:          "Start here",
		AddedByUserID: sql.NullInt64{Int64: owner.ID, Valid: true},
		CreatedAt:     1000,
		UpdatedAt:     1000,
	}); err != nil {
		t.Fatalf("InsertCollectionItem: %v", err)
	}
	if _, err := wq.InsertCollectionMember(ctx, sqlcgen.InsertCollectionMemberParams{
		CollectionID:  course.ID,
		UserID:        member.ID,
		Role:          "editor",
		AddedByUserID: sql.NullInt64{Int64: owner.ID, Valid: true},
		CreatedAt:     1000,
		UpdatedAt:     1000,
	}); err != nil {
		t.Fatalf("InsertCollectionMember: %v", err)
	}
	if _, err := wq.UpsertCollectionSubscription(ctx, sqlcgen.UpsertCollectionSubscriptionParams{
		UserID:       subscriber.ID,
		CollectionID: course.ID,
		CreatedAt:    1000,
	}); err != nil {
		t.Fatalf("UpsertCollectionSubscription: %v", err)
	}

	// Deleting root course cascades to unit1, unit1's items, course members, and course subscriptions.
	deletedCourse, err := wq.DeleteCollectionByID(ctx, course.ID)
	if err != nil || deletedCourse != 1 {
		t.Fatalf("DeleteCollectionByID(course) = (%d, %v), want (1, nil)", deletedCourse, err)
	}
	if _, err := rq.GetCollectionByID(ctx, unit1.ID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("unit1 after course delete = %v, want sql.ErrNoRows", err)
	}
	if itemCount, err := rq.CountCollectionItems(ctx, unit1.ID); err != nil || itemCount != 0 {
		t.Fatalf("unit1 items after course delete = (%d, %v), want 0", itemCount, err)
	}
	if memberCount, err := rq.CountCollectionMembers(ctx, course.ID); err != nil || memberCount != 0 {
		t.Fatalf("course members after course delete = (%d, %v), want 0", memberCount, err)
	}
	if subCount, err := rq.CountCollectionSubscribers(ctx, course.ID); err != nil || subCount != 0 {
		t.Fatalf("course subscribers after course delete = (%d, %v), want 0", subCount, err)
	}

	// 3. Re-create a course + child unit before running DownTo(5) -> Up round-trip to verify
	// Down cleans self-referencing child units safely under PRAGMA foreign_keys = ON.
	course2, err := wq.CreateCollection(ctx, sqlcgen.CreateCollectionParams{
		PublicID:    "colCourse0000002",
		OwnerUserID: owner.ID,
		Kind:        "course",
		Title:       "Course For Down",
		Visibility:  sql.NullString{String: "private", Valid: true},
		CreatedAt:   1000,
		UpdatedAt:   1000,
	})
	if err != nil {
		t.Fatalf("CreateCollection(course2): %v", err)
	}
	if _, err := wq.CreateCollectionUnit(ctx, sqlcgen.CreateCollectionUnitParams{
		PublicID:           "colUnit000000002",
		OwnerUserID:        owner.ID,
		ParentCollectionID: course2.ID,
		SortOrder:          0,
		Title:              "Unit For Down",
		CreatedAt:          1000,
		UpdatedAt:          1000,
	}); err != nil {
		t.Fatalf("CreateCollectionUnit(unit2): %v", err)
	}

	subFS, err := fs.Sub(migrationsFS, "migrations")
	if err != nil {
		t.Fatalf("fs.Sub: %v", err)
	}
	provider, err := goose.NewProvider(goose.DialectSQLite3, database.writer, subFS)
	if err != nil {
		t.Fatalf("goose.NewProvider: %v", err)
	}
	if _, err := provider.DownTo(ctx, 5); err != nil {
		t.Fatalf("goose DownTo(5): %v", err)
	}

	// Verify all 8 M2 tables are dropped.
	for _, tbl := range []string{
		"user_overlays",
		"user_overlay_synonyms",
		"user_overlay_tags",
		"user_overlay_hidden_readings",
		"collections",
		"collection_members",
		"collection_subscriptions",
		"collection_items",
	} {
		var count int
		if err := database.writer.QueryRowContext(ctx, "SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name = ?", tbl).Scan(&count); err != nil {
			t.Fatalf("check dropped table %s: %v", tbl, err)
		}
		if count != 0 {
			t.Fatalf("table %s still exists after DownTo(5)", tbl)
		}
	}

	// Re-Up must succeed cleanly and restore all 8 tables.
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("goose Up after DownTo(5): %v", err)
	}
	if total, err := rq.CountOwnedRootCollections(ctx, owner.ID); err != nil || total != 0 {
		t.Fatalf("CountOwnedRootCollections after re-Up = (%d, %v), want (0, nil)", total, err)
	}
}

func TestMigration00006ConstraintRejections(t *testing.T) {
	ctx := t.Context()
	database, _ := openTestDB(t)
	wq := database.WriteQueries()

	alice := insertTestUser(ctx, t, wq, "usrAlice00000001", "alice", "curator")
	bob := insertTestUser(ctx, t, wq, "usrBob0000000001", "bob", "user")
	kanjiEntry := insertTestKanjiWithReading(ctx, t, wq, "kanTree000000001", "木", "tree", sql.NullInt64{})

	course, err := wq.CreateCollection(ctx, sqlcgen.CreateCollectionParams{
		PublicID:    "colCourseCheck01",
		OwnerUserID: alice.ID,
		Kind:        "course",
		Title:       "Alice Course",
		Visibility:  sql.NullString{String: "private", Valid: true},
		CreatedAt:   1000,
		UpdatedAt:   1000,
	})
	if err != nil {
		t.Fatalf("CreateCollection(course): %v", err)
	}
	if _, err := wq.CreateCollectionUnit(ctx, sqlcgen.CreateCollectionUnitParams{
		PublicID:           "colUnitCheck0001",
		OwnerUserID:        alice.ID,
		ParentCollectionID: course.ID,
		SortOrder:          0,
		Title:              "Unit 0",
		CreatedAt:          1000,
		UpdatedAt:          1000,
	}); err != nil {
		t.Fatalf("CreateCollectionUnit: %v", err)
	}

	cases := []struct {
		name string
		sql  string
		args []any
	}{
		{
			name: "item directly on course rejected by subtype FK",
			sql:  `INSERT INTO collection_items (collection_id, collection_kind, entry_id, sort_order) VALUES (?, 'deck', ?, 0)`,
			args: []any{course.ID, kanjiEntry.ID},
		},
		{
			name: "item with collection_kind course rejected by CHECK",
			sql:  `INSERT INTO collection_items (collection_id, collection_kind, entry_id, sort_order) VALUES (?, 'course', ?, 0)`,
			args: []any{course.ID, kanjiEntry.ID},
		},
		{
			name: "nested course under course rejected by CHECK",
			sql:  `INSERT INTO collections (public_id, owner_user_id, kind, parent_collection_id, sort_order, title, visibility, published_at) VALUES ('colBadNested0001', ?, 'course', ?, 1, 'Nested', NULL, NULL)`,
			args: []any{alice.ID, course.ID},
		},
		{
			name: "mismatched owner child unit rejected by composite FK",
			sql:  `INSERT INTO collections (public_id, owner_user_id, kind, parent_collection_id, sort_order, title, visibility, published_at) VALUES ('colBadOwner00001', ?, 'deck', ?, 1, 'Wrong Owner Unit', NULL, NULL)`,
			args: []any{bob.ID, course.ID},
		},
		{
			name: "child unit with non-null visibility rejected by CHECK",
			sql:  `INSERT INTO collections (public_id, owner_user_id, kind, parent_collection_id, sort_order, title, visibility, published_at) VALUES ('colBadVis0000001', ?, 'deck', ?, 1, 'Visible Unit', 'private', NULL)`,
			args: []any{alice.ID, course.ID},
		},
		{
			name: "child unit with null sort_order rejected by CHECK",
			sql:  `INSERT INTO collections (public_id, owner_user_id, kind, parent_collection_id, sort_order, title, visibility, published_at) VALUES ('colBadSort000001', ?, 'deck', ?, NULL, 'Unsorted Unit', NULL, NULL)`,
			args: []any{alice.ID, course.ID},
		},
		{
			name: "root with non-null sort_order rejected by CHECK",
			sql:  `INSERT INTO collections (public_id, owner_user_id, kind, parent_collection_id, sort_order, title, visibility, published_at) VALUES ('colBadRootSort01', ?, 'deck', NULL, 0, 'Sorted Root', 'private', NULL)`,
			args: []any{alice.ID},
		},
		{
			name: "root published with null published_at rejected by CHECK",
			sql:  `INSERT INTO collections (public_id, owner_user_id, kind, parent_collection_id, sort_order, title, visibility, published_at) VALUES ('colBadPub0000001', ?, 'deck', NULL, NULL, 'Missing PubAt', 'published', NULL)`,
			args: []any{alice.ID},
		},
		{
			name: "duplicate unit sort_order in same course rejected by UNIQUE",
			sql:  `INSERT INTO collections (public_id, owner_user_id, kind, parent_collection_id, sort_order, title, visibility, published_at) VALUES ('colDupSort000001', ?, 'deck', ?, 0, 'Duplicate Pos', NULL, NULL)`,
			args: []any{alice.ID, course.ID},
		},
		{
			name: "self-parent collection rejected by CHECK",
			sql:  `UPDATE collections SET parent_collection_id = id, kind = 'deck', sort_order = 0, visibility = NULL, published_at = NULL WHERE id = ?`,
			args: []any{course.ID},
		},
		{
			name: "cross-tenant overlay synonym without parent overlay rejected by composite FK",
			sql:  `INSERT INTO user_overlay_synonyms (user_id, entry_id, synonym, synonym_norm, sort_order) VALUES (?, ?, 'Wood', 'wood', 0)`,
			args: []any{bob.ID, kanjiEntry.ID},
		},
		{
			name: "cross-tenant overlay hidden reading without parent overlay rejected by composite FK",
			sql:  `INSERT INTO user_overlay_hidden_readings (user_id, entry_id, reading_type, reading, okurigana) VALUES (?, ?, 'kun', 'き', '')`,
			args: []any{bob.ID, kanjiEntry.ID},
		},
		{
			name: "deleting user with owned collection rejected by ON DELETE RESTRICT",
			sql:  `DELETE FROM users WHERE id = ?`,
			args: []any{alice.ID},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := database.writer.ExecContext(ctx, tc.sql, tc.args...); err == nil {
				t.Fatalf("expected SQL constraint error for %q, but query succeeded", tc.name)
			}
		})
	}
}

func TestOverlaysAndCollectionsQueries(t *testing.T) {
	ctx := t.Context()
	database, _ := openTestDB(t)
	wq := database.WriteQueries()
	rq := database.ReadQueries()

	alice := insertTestUser(ctx, t, wq, "usrAliceQ0000001", "alice", "curator")
	bob := insertTestUser(ctx, t, wq, "usrBobQ000000001", "bob", "user")
	carol := insertTestUser(ctx, t, wq, "usrCarolQ0000001", "carol", "user")

	rad, err := insertTestRadical(ctx, wq, "radWaterQ0000001", "water", "水", 4)
	if err != nil {
		t.Fatalf("insertTestRadical: %v", err)
	}
	if _, err := wq.UpsertRadicalTranslation(ctx, sqlcgen.UpsertRadicalTranslationParams{
		RadicalID: rad.ID,
		Locale:    "en",
		Name:      "Water",
	}); err != nil {
		t.Fatalf("UpsertRadicalTranslation: %v", err)
	}
	k1 := insertTestKanjiWithReading(ctx, t, wq, "kanSeaQ000000001", "海", "ocean", sql.NullInt64{Int64: rad.ID, Valid: true})
	k2 := insertTestKanjiWithReading(ctx, t, wq, "kanRiverQ0000001", "川", "river", sql.NullInt64{Int64: rad.ID, Valid: true})
	if err := wq.InsertKanjiComponent(ctx, sqlcgen.InsertKanjiComponentParams{
		KanjiID:     k1.ID,
		ComponentID: rad.ID,
		Role:        "semantic",
		SortOrder:   0,
	}); err != nil {
		t.Fatalf("InsertKanjiComponent: %v", err)
	}

	// Test shared lexicon_common & users summary helpers.
	entries, err := rq.ListLexiconEntriesByPublicIDs(ctx, []string{k1.PublicID, rad.PublicID})
	if err != nil || len(entries) != 2 {
		t.Fatalf("ListLexiconEntriesByPublicIDs = (%+v, %v), want 2", entries, err)
	}
	summaries, err := rq.ListLexiconEntrySummariesByIDs(ctx, []int64{rad.ID, k1.ID})
	if err != nil || len(summaries) != 2 {
		t.Fatalf("ListLexiconEntrySummariesByIDs = (%+v, %v), want 2", summaries, err)
	}
	kangxiRads, err := rq.ListKanjiKangxiRadicalsByIDs(ctx, []int64{k1.ID, k2.ID})
	if err != nil || len(kangxiRads) != 2 {
		t.Fatalf("ListKanjiKangxiRadicalsByIDs = (%+v, %v), want 2", kangxiRads, err)
	}
	comps, err := rq.ListKanjiComponentsByKanjiIDs(ctx, []int64{k1.ID})
	if err != nil || len(comps) != 1 || comps[0].ComponentID != rad.ID {
		t.Fatalf("ListKanjiComponentsByKanjiIDs = (%+v, %v)", comps, err)
	}
	userSummary, err := rq.GetUserSummaryByUsernameNorm(ctx, "bob")
	if err != nil || userSummary.ID != bob.ID {
		t.Fatalf("GetUserSummaryByUsernameNorm = (%+v, %v)", userSummary, err)
	}
	userByPub, err := rq.GetUserSummaryByPublicID(ctx, bob.PublicID)
	if err != nil || userByPub.ID != bob.ID {
		t.Fatalf("GetUserSummaryByPublicID = (%+v, %v)", userByPub, err)
	}

	// Overlays: badges + tag counts + escaped LIKE search.
	if _, err := wq.UpsertOwnOverlay(ctx, sqlcgen.UpsertOwnOverlayParams{
		UserID:          alice.ID,
		EntryID:         k1.ID,
		MeaningMnemonic: "100% ocean_wave",
		PersonalNote:    "Check radical",
		Bookmarked:      1,
		CreatedAt:       1000,
		UpdatedAt:       2000,
	}); err != nil {
		t.Fatalf("UpsertOwnOverlay(k1): %v", err)
	}
	if err := wq.InsertOwnOverlaySynonym(ctx, sqlcgen.InsertOwnOverlaySynonymParams{
		UserID:      alice.ID,
		EntryID:     k1.ID,
		Synonym:     "Sea",
		SynonymNorm: "sea",
		SortOrder:   0,
		CreatedAt:   1000,
	}); err != nil {
		t.Fatalf("InsertOwnOverlaySynonym: %v", err)
	}
	if err := wq.InsertOwnOverlayTag(ctx, sqlcgen.InsertOwnOverlayTagParams{
		UserID:    alice.ID,
		EntryID:   k1.ID,
		Tag:       "Nature",
		TagNorm:   "nature",
		CreatedAt: 1000,
	}); err != nil {
		t.Fatalf("InsertOwnOverlayTag: %v", err)
	}
	if err := wq.InsertOwnOverlayHiddenReading(ctx, sqlcgen.InsertOwnOverlayHiddenReadingParams{
		UserID:      alice.ID,
		EntryID:     k1.ID,
		ReadingType: "kun",
		Reading:     "ひ",
		Okurigana:   "",
		CreatedAt:   1000,
	}); err != nil {
		t.Fatalf("InsertOwnOverlayHiddenReading: %v", err)
	}

	badges, err := rq.LookupOwnOverlayBadgesByEntryIDs(ctx, sqlcgen.LookupOwnOverlayBadgesByEntryIDsParams{
		UserID:   alice.ID,
		EntryIds: []int64{k1.ID, k2.ID},
	})
	if err != nil || len(badges) != 1 || badges[0].SynonymCount != 1 || badges[0].HiddenReadingCount != 1 || badges[0].HasMnemonic != 1 || badges[0].HasNote != 1 {
		t.Fatalf("LookupOwnOverlayBadgesByEntryIDs = (%+v, %v)", badges, err)
	}
	tagCounts, err := rq.ListOwnOverlayTagCounts(ctx, alice.ID)
	if err != nil || len(tagCounts) != 1 || tagCounts[0].TagNorm != "nature" || tagCounts[0].EntryCount != 1 {
		t.Fatalf("ListOwnOverlayTagCounts = (%+v, %v)", tagCounts, err)
	}
	// Escaped LIKE: literal "100%" matches k1, while literal "100x" does not.
	escapedMatches, err := rq.ListOwnOverlays(ctx, sqlcgen.ListOwnOverlaysParams{
		UserID: alice.ID,
		Q:      sql.NullString{String: "100%", Valid: true},
		SortBy: "updated_desc",
		Limit:  10,
	})
	if err != nil || len(escapedMatches) != 1 || escapedMatches[0].EntryID != k1.ID {
		t.Fatalf("ListOwnOverlays(100%%) = (%+v, %v)", escapedMatches, err)
	}
	noWildcardMatch, err := rq.CountOwnOverlays(ctx, sqlcgen.CountOwnOverlaysParams{
		UserID: alice.ID,
		Q:      sql.NullString{String: "100x", Valid: true},
	})
	if err != nil || noWildcardMatch != 0 {
		t.Fatalf("CountOwnOverlays(100x) = (%d, %v), want 0", noWildcardMatch, err)
	}

	// Collections: course + 2 units + earlier-unit coverage + batched rollups + 2-phase reorder + unpublish pruning.
	course1, err := wq.CreateCollection(ctx, sqlcgen.CreateCollectionParams{
		PublicID:    "colCourseQ000001",
		OwnerUserID: alice.ID,
		Kind:        "course",
		Title:       "Water Course",
		Visibility:  sql.NullString{String: "published", Valid: true},
		PublishedAt: sql.NullInt64{Int64: 1000, Valid: true},
		CreatedAt:   1000,
		UpdatedAt:   1000,
	})
	if err != nil {
		t.Fatalf("CreateCollection(course1): %v", err)
	}
	course2, err := wq.CreateCollection(ctx, sqlcgen.CreateCollectionParams{
		PublicID:    "colCourseQ000002",
		OwnerUserID: bob.ID,
		Kind:        "course",
		Title:       "Bob Private Course",
		Visibility:  sql.NullString{String: "private", Valid: true},
		CreatedAt:   1000,
		UpdatedAt:   1000,
	})
	if err != nil {
		t.Fatalf("CreateCollection(course2): %v", err)
	}

	u0, err := wq.CreateCollectionUnit(ctx, sqlcgen.CreateCollectionUnitParams{
		PublicID:           "colUnitQ00000001",
		OwnerUserID:        alice.ID,
		ParentCollectionID: course1.ID,
		SortOrder:          0,
		Title:              "Unit 0",
		CreatedAt:          1000,
		UpdatedAt:          1000,
	})
	if err != nil {
		t.Fatalf("CreateCollectionUnit(u0): %v", err)
	}
	u1, err := wq.CreateCollectionUnit(ctx, sqlcgen.CreateCollectionUnitParams{
		PublicID:           "colUnitQ00000002",
		OwnerUserID:        alice.ID,
		ParentCollectionID: course1.ID,
		SortOrder:          1,
		Title:              "Unit 1",
		CreatedAt:          1000,
		UpdatedAt:          1000,
	})
	if err != nil {
		t.Fatalf("CreateCollectionUnit(u1): %v", err)
	}
	bobUnit, err := wq.CreateCollectionUnit(ctx, sqlcgen.CreateCollectionUnitParams{
		PublicID:           "colUnitBob000001",
		OwnerUserID:        bob.ID,
		ParentCollectionID: course2.ID,
		SortOrder:          0,
		Title:              "Bob Unit 0",
		CreatedAt:          1000,
		UpdatedAt:          1000,
	})
	if err != nil {
		t.Fatalf("CreateCollectionUnit(bobUnit): %v", err)
	}

	// Put k1 in u0 and bobUnit; put k2 in u1.
	for _, item := range []sqlcgen.InsertCollectionItemParams{
		{CollectionID: u0.ID, EntryID: k1.ID, SortOrder: 0, CreatedAt: 1000, UpdatedAt: 1000},
		{CollectionID: u1.ID, EntryID: k2.ID, SortOrder: 0, CreatedAt: 1000, UpdatedAt: 1000},
		{CollectionID: bobUnit.ID, EntryID: k1.ID, SortOrder: 0, CreatedAt: 1000, UpdatedAt: 1000},
	} {
		if _, err := wq.InsertCollectionItem(ctx, item); err != nil {
			t.Fatalf("InsertCollectionItem(%+v): %v", item, err)
		}
	}

	// Scoped ListCourseIDsContainingEntry must only return IDs within course_ids (never leaking bob's private course).
	containingCourses, err := rq.ListCourseIDsContainingEntry(ctx, sqlcgen.ListCourseIDsContainingEntryParams{
		CourseIds: []int64{course1.ID},
		EntryID:   k1.ID,
	})
	if err != nil || len(containingCourses) != 1 || containingCourses[0] != course1.ID {
		t.Fatalf("ListCourseIDsContainingEntry = (%+v, %v), want [%d]", containingCourses, err, course1.ID)
	}

	// Batched unit counts and containsEntry scoped to parent_ids.
	unitCounts, err := rq.CountUnitItemsByParentIDs(ctx, []int64{course1.ID})
	if err != nil || len(unitCounts) != 2 || unitCounts[0].ItemCount != 1 || unitCounts[1].ItemCount != 1 {
		t.Fatalf("CountUnitItemsByParentIDs = (%+v, %v)", unitCounts, err)
	}
	unitContains, err := rq.ListUnitIDsContainingEntryByParentIDs(ctx, sqlcgen.ListUnitIDsContainingEntryByParentIDsParams{
		ParentIds: []int64{course1.ID},
		EntryID:   k1.ID,
	})
	if err != nil || len(unitContains) != 1 || unitContains[0].UnitID != u0.ID {
		t.Fatalf("ListUnitIDsContainingEntryByParentIDs = (%+v, %v)", unitContains, err)
	}

	// Earlier units + candidate-scoped coverage.
	earlier, err := rq.ListEarlierCourseUnits(ctx, sqlcgen.ListEarlierCourseUnitsParams{
		ParentCollectionID: course1.ID,
		SortOrder:          1,
	})
	if err != nil || len(earlier) != 1 || earlier[0].ID != u0.ID {
		t.Fatalf("ListEarlierCourseUnits = (%+v, %v)", earlier, err)
	}
	covered, err := rq.ListCoveredEntriesInEarlierUnits(ctx, sqlcgen.ListCoveredEntriesInEarlierUnitsParams{
		EarlierUnitIds: []int64{u0.ID},
		EntryIds:       []int64{k1.ID, k2.ID},
	})
	if err != nil || len(covered) != 1 || covered[0].CollectionID != u0.ID || covered[0].EntryID != k1.ID {
		t.Fatalf("ListCoveredEntriesInEarlierUnits = (%+v, %v)", covered, err)
	}

	// 2-phase unit reorder inside WriteTx (swap u0 <-> u1 safely under UNIQUE(parent_collection_id, sort_order)).
	if err := database.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		maxSort, err := q.GetMaxCourseUnitSortOrder(ctx, course1.ID)
		if err != nil {
			return err
		}
		offset := maxSort + 1
		if _, err := q.ShiftAllCourseUnitSortOrders(ctx, sqlcgen.ShiftAllCourseUnitSortOrdersParams{
			Delta:              offset,
			ParentCollectionID: course1.ID,
		}); err != nil {
			return err
		}
		for pos, unitID := range []int64{u1.ID, u0.ID} {
			rows, err := q.UpdateCourseUnitSortOrder(ctx, sqlcgen.UpdateCourseUnitSortOrderParams{
				SortOrder:          int64(pos),
				UpdatedAt:          2000,
				ID:                 unitID,
				ParentCollectionID: course1.ID,
			})
			if err != nil || rows != 1 {
				t.Fatalf("UpdateCourseUnitSortOrder(%d) = (%d, %v)", unitID, rows, err)
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("WriteTx unit reorder: %v", err)
	}
	reorderedUnits, err := rq.ListCourseUnits(ctx, course1.ID)
	if err != nil || len(reorderedUnits) != 2 || reorderedUnits[0].ID != u1.ID || reorderedUnits[1].ID != u0.ID {
		t.Fatalf("ListCourseUnits after reorder = (%+v, %v)", reorderedUnits, err)
	}

	// PruneInaccessibleSubscriptionsOnUnpublish preserves active collection_members while removing non-members.
	if _, err := wq.InsertCollectionMember(ctx, sqlcgen.InsertCollectionMemberParams{
		CollectionID: course1.ID,
		UserID:       bob.ID,
		Role:         "viewer",
		CreatedAt:    1000,
		UpdatedAt:    1000,
	}); err != nil {
		t.Fatalf("InsertCollectionMember(bob): %v", err)
	}
	for _, uid := range []int64{bob.ID, carol.ID} {
		if _, err := wq.UpsertCollectionSubscription(ctx, sqlcgen.UpsertCollectionSubscriptionParams{
			UserID:       uid,
			CollectionID: course1.ID,
			CreatedAt:    1000,
		}); err != nil {
			t.Fatalf("UpsertCollectionSubscription(%d): %v", uid, err)
		}
	}
	pruned, err := wq.PruneInaccessibleSubscriptionsOnUnpublish(ctx, sqlcgen.PruneInaccessibleSubscriptionsOnUnpublishParams{
		CollectionID: course1.ID,
		UserID:       alice.ID,
	})
	if err != nil || pruned != 1 {
		t.Fatalf("PruneInaccessibleSubscriptionsOnUnpublish = (%d, %v), want (1, nil)", pruned, err)
	}
	// Bob (member) keeps subscription; Carol (non-member) was pruned.
	if _, err := rq.GetOwnCollectionSubscription(ctx, sqlcgen.GetOwnCollectionSubscriptionParams{
		UserID:       bob.ID,
		CollectionID: course1.ID,
	}); err != nil {
		t.Fatalf("expected member bob subscription preserved, got err=%v", err)
	}
	if _, err := rq.GetOwnCollectionSubscription(ctx, sqlcgen.GetOwnCollectionSubscriptionParams{
		UserID:       carol.ID,
		CollectionID: course1.ID,
	}); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected non-member carol subscription pruned, got err=%v", err)
	}

	// Root-only listing excludes child units; ListAccessibleCollections respects ownership/membership/published.
	aliceOwned, err := rq.ListOwnedCollections(ctx, sqlcgen.ListOwnedCollectionsParams{
		UserID: alice.ID,
		Limit:  20,
	})
	if err != nil || len(aliceOwned) != 1 || aliceOwned[0].ID != course1.ID {
		t.Fatalf("ListOwnedCollections(alice) = (%+v, %v), want [course1]", aliceOwned, err)
	}
	bobAccessible, err := rq.ListAccessibleCollections(ctx, sqlcgen.ListAccessibleCollectionsParams{
		UserID:  bob.ID,
		IsAdmin: 0,
		Limit:   20,
	})
	if err != nil {
		t.Fatalf("ListAccessibleCollections(bob): %v", err)
	}
	gotIDs := make([]int64, 0, len(bobAccessible))
	for _, c := range bobAccessible {
		gotIDs = append(gotIDs, c.ID)
	}
	if !slices.Contains(gotIDs, course1.ID) || !slices.Contains(gotIDs, course2.ID) || len(gotIDs) != 2 {
		t.Fatalf("ListAccessibleCollections(bob) IDs = %v, want [%d, %d]", gotIDs, course1.ID, course2.ID)
	}
}
