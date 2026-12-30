package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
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
		JlptLevel:       sql.NullInt64{Int64: 5, Valid: true},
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

func defaultRootCollectionParams(publicID string, ownerID int64, title, visibility string, publishedAt sql.NullInt64) sqlcgen.CreateCollectionParams {
	return sqlcgen.CreateCollectionParams{
		PublicID:                 publicID,
		OwnerUserID:              ownerID,
		Title:                    title,
		Description:              "",
		Visibility:               sql.NullString{String: visibility, Valid: true},
		PublishedAt:              publishedAt,
		DefaultIncludeComponents: sql.NullString{String: "none", Valid: true},
		DefaultSkipEarlierItems:  sql.NullInt64{Int64: 1, Valid: true},
		PrimaryLocale:            sql.NullString{String: "en", Valid: true},
		CreatedAt:                1000,
		UpdatedAt:                1000,
	}
}

func assertZeroForeignKeyViolations(ctx context.Context, t *testing.T, conn *sql.DB) {
	t.Helper()
	rows, err := conn.QueryContext(ctx, "PRAGMA foreign_key_check")
	if err != nil {
		t.Fatalf("PRAGMA foreign_key_check: %v", err)
	}
	defer func() {
		_ = rows.Close()
	}()

	var violations []string
	for rows.Next() {
		var tbl, parent string
		var rowid, fkid int64
		if err := rows.Scan(&tbl, &rowid, &parent, &fkid); err != nil {
			t.Fatalf("scan foreign_key_check: %v", err)
		}
		violations = append(violations, fmt.Sprintf("table=%s rowid=%d parent=%s fkid=%d", tbl, rowid, parent, fkid))
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate foreign_key_check: %v", err)
	}
	if len(violations) > 0 {
		t.Fatalf("expected 0 foreign_key_check violations, got: %v", violations)
	}
}

func TestMigration00009BackfillUpDownRoundTrip(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	dbPath := filepath.Join(t.TempDir(), "migrate00009.db")
	database, err := Open(ctx, dbPath)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() {
		_ = database.Close()
	})

	subFS, err := fs.Sub(migrationsFS, "migrations")
	if err != nil {
		t.Fatalf("fs.Sub: %v", err)
	}
	provider, err := goose.NewProvider(goose.DialectSQLite3, database.writer, subFS)
	if err != nil {
		t.Fatalf("goose.NewProvider: %v", err)
	}

	// Migrate up to 00008 first to seed pre-00009 data.
	if _, err := provider.UpTo(ctx, 8); err != nil {
		t.Fatalf("provider.UpTo(8): %v", err)
	}

	wq := database.WriteQueries()
	owner := insertTestUser(ctx, t, wq, "usrMig0000000001", "migowner", "curator")
	memberUser := insertTestUser(ctx, t, wq, "usrMigMember0001", "migmember", "user")
	subUser := insertTestUser(ctx, t, wq, "usrMigSub0000001", "migsub", "user")
	kanjiEntry := insertTestKanjiWithReading(ctx, t, wq, "kanMig0000000001", "火", "fire", sql.NullInt64{})
	kanjiEntry2 := insertTestKanjiWithReading(ctx, t, wq, "kanMig0000000002", "水", "water", sql.NullInt64{})

	// Seed 00006 standalone root decks (private + published), course + unit, notes,
	// collection_members, collection_subscriptions, and user_overlays + child tables.
	var privDeckID, pubDeckID, courseID, unitID int64
	if err := database.writer.QueryRowContext(ctx, `
		INSERT INTO collections (public_id, owner_user_id, kind, title, description, visibility, published_at, created_at, updated_at)
		VALUES ('colMigPrivDeck01', ?, 'deck', 'Private Standalone Deck', 'Priv desc', 'private', NULL, 1000, 1000)
		RETURNING id`, owner.ID).Scan(&privDeckID); err != nil {
		t.Fatalf("seed legacy private deck: %v", err)
	}
	if err := database.writer.QueryRowContext(ctx, `
		INSERT INTO collections (public_id, owner_user_id, kind, title, description, visibility, published_at, created_at, updated_at)
		VALUES ('colMigPubDeck001', ?, 'deck', 'Published Standalone Deck', 'Pub desc', 'published', 1000, 1000, 1000)
		RETURNING id`, owner.ID).Scan(&pubDeckID); err != nil {
		t.Fatalf("seed legacy published deck: %v", err)
	}
	if err := database.writer.QueryRowContext(ctx, `
		INSERT INTO collections (public_id, owner_user_id, kind, title, description, visibility, published_at, created_at, updated_at)
		VALUES ('colMigCourse0001', ?, 'course', 'Legacy Course', 'Desc', 'published', 1000, 1000, 1000)
		RETURNING id`, owner.ID).Scan(&courseID); err != nil {
		t.Fatalf("seed legacy course: %v", err)
	}
	if err := database.writer.QueryRowContext(ctx, `
		INSERT INTO collections (public_id, owner_user_id, kind, parent_collection_id, sort_order, title, description, visibility, published_at, created_at, updated_at)
		VALUES ('colMigUnit000001', ?, 'deck', ?, 0, 'Legacy Unit', '', NULL, NULL, 1000, 1000)
		RETURNING id`, owner.ID, courseID).Scan(&unitID); err != nil {
		t.Fatalf("seed legacy unit: %v", err)
	}
	if _, err := database.writer.ExecContext(ctx, `
		INSERT INTO collection_items (collection_id, collection_kind, entry_id, sort_order, note, added_by_user_id, created_at, updated_at)
		VALUES (?, 'deck', ?, 0, 'Standalone deck note', ?, 1000, 1000)`, pubDeckID, kanjiEntry.ID, owner.ID); err != nil {
		t.Fatalf("seed legacy standalone deck item: %v", err)
	}
	if _, err := database.writer.ExecContext(ctx, `
		INSERT INTO collection_items (collection_id, collection_kind, entry_id, sort_order, note, added_by_user_id, created_at, updated_at)
		VALUES (?, 'deck', ?, 0, 'Legacy note', ?, 1000, 1000)`, unitID, kanjiEntry.ID, owner.ID); err != nil {
		t.Fatalf("seed legacy item: %v", err)
	}
	if _, err := database.writer.ExecContext(ctx, `
		INSERT INTO collection_members (collection_id, user_id, role, added_by_user_id, created_at, updated_at)
		VALUES (?, ?, 'editor', ?, 1000, 1000), (?, ?, 'viewer', ?, 1000, 1000)`,
		courseID, memberUser.ID, owner.ID,
		privDeckID, memberUser.ID, owner.ID); err != nil {
		t.Fatalf("seed legacy collection_members: %v", err)
	}
	if _, err := database.writer.ExecContext(ctx, `
		INSERT INTO collection_subscriptions (user_id, collection_id, created_at)
		VALUES (?, ?, 1000), (?, ?, 1000)`,
		subUser.ID, courseID,
		subUser.ID, pubDeckID); err != nil {
		t.Fatalf("seed legacy collection_subscriptions: %v", err)
	}
	if _, err := database.writer.ExecContext(ctx, `
		INSERT INTO user_overlays (user_id, entry_id, meaning_mnemonic, reading_mnemonic, personal_note, bookmarked, created_at, updated_at)
		VALUES (?, ?, 'Legacy MM', 'Legacy RM', 'Legacy Note', 1, 1000, 1000)`, owner.ID, kanjiEntry.ID); err != nil {
		t.Fatalf("seed legacy user_overlay: %v", err)
	}
	if _, err := database.writer.ExecContext(ctx, `
		INSERT INTO user_overlay_synonyms (user_id, entry_id, synonym, synonym_norm, sort_order, created_at)
		VALUES (?, ?, 'Flame', 'flame', 0, 1000)`, owner.ID, kanjiEntry.ID); err != nil {
		t.Fatalf("seed legacy user_overlay_synonyms: %v", err)
	}
	if _, err := database.writer.ExecContext(ctx, `
		INSERT INTO user_overlay_tags (user_id, entry_id, tag, tag_norm, created_at)
		VALUES (?, ?, 'Element', 'element', 1000)`, owner.ID, kanjiEntry.ID); err != nil {
		t.Fatalf("seed legacy user_overlay_tags: %v", err)
	}
	if _, err := database.writer.ExecContext(ctx, `
		INSERT INTO user_overlay_hidden_readings (user_id, entry_id, reading_type, reading, okurigana, created_at)
		VALUES (?, ?, 'kun', 'ひ', '', 1000)`, owner.ID, kanjiEntry.ID); err != nil {
		t.Fatalf("seed legacy hidden reading: %v", err)
	}

	// Apply 00009.
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("provider.Up (00009): %v", err)
	}
	assertZeroForeignKeyViolations(ctx, t, database.writer)

	rq := database.ReadQueries()

	// Verify roots (private deck, published deck, course) backfilled defaults and unit backfilled NULLs.
	for _, tc := range []struct {
		name       string
		id         int64
		visibility string
	}{
		{"private standalone deck", privDeckID, "private"},
		{"published standalone deck", pubDeckID, "published"},
		{"course", courseID, "published"},
	} {
		rootCol, err := rq.GetCollectionByID(ctx, tc.id)
		if err != nil {
			t.Fatalf("GetCollectionByID(%s): %v", tc.name, err)
		}
		if rootCol.Visibility.String != tc.visibility ||
			rootCol.DefaultIncludeComponents.String != "none" ||
			!rootCol.DefaultSkipEarlierItems.Valid || rootCol.DefaultSkipEarlierItems.Int64 != 1 ||
			rootCol.PrimaryLocale.String != "en" {
			t.Fatalf("unexpected root backfill for %s: %+v", tc.name, rootCol)
		}
	}
	childCol, err := rq.GetCollectionByID(ctx, unitID)
	if err != nil {
		t.Fatalf("GetCollectionByID(child): %v", err)
	}
	if childCol.DefaultIncludeComponents.Valid ||
		childCol.DefaultSkipEarlierItems.Valid ||
		childCol.PrimaryLocale.Valid {
		t.Fatalf("expected child settings NULL after backfill, got %+v", childCol)
	}

	// Verify collection_items, members, subscriptions, and user_overlay child tables preserved.
	item, err := rq.GetCollectionItem(ctx, sqlcgen.GetCollectionItemParams{
		CollectionID: unitID,
		EntryID:      kanjiEntry.ID,
	})
	if err != nil {
		t.Fatalf("GetCollectionItem(unit): %v", err)
	}
	if item.Note != mustRichDoc(t, "Legacy note") || item.ReadingSelectionMode != "all_except_hidden" {
		t.Fatalf("migrated unit item = %+v", item)
	}
	pubDeckItem, err := rq.GetCollectionItem(ctx, sqlcgen.GetCollectionItemParams{
		CollectionID: pubDeckID,
		EntryID:      kanjiEntry.ID,
	})
	if err != nil || pubDeckItem.Note != mustRichDoc(t, "Standalone deck note") {
		t.Fatalf("migrated standalone deck item = (%+v, %v)", pubDeckItem, err)
	}
	if memCnt, err := rq.CountCollectionMembers(ctx, courseID); err != nil || memCnt != 1 {
		t.Fatalf("course members after Up = (%d, %v), want 1", memCnt, err)
	}
	if subCnt, err := rq.CountCollectionSubscribers(ctx, pubDeckID); err != nil || subCnt != 1 {
		t.Fatalf("pubDeck subscribers after Up = (%d, %v), want 1", subCnt, err)
	}
	if syns, err := rq.ListOwnOverlaySynonyms(ctx, sqlcgen.ListOwnOverlaySynonymsParams{UserID: owner.ID, EntryID: kanjiEntry.ID}); err != nil || len(syns) != 1 || syns[0].Synonym != "Flame" {
		t.Fatalf("migrated synonyms = (%+v, %v)", syns, err)
	}
	if tags, err := rq.ListOwnOverlayTags(ctx, sqlcgen.ListOwnOverlayTagsParams{UserID: owner.ID, EntryID: kanjiEntry.ID}); err != nil || len(tags) != 1 || tags[0].Tag != "Element" {
		t.Fatalf("migrated tags = (%+v, %v)", tags, err)
	}
	rules, err := rq.ListOwnOverlayReadingRules(ctx, sqlcgen.ListOwnOverlayReadingRulesParams{
		UserID:  owner.ID,
		EntryID: kanjiEntry.ID,
	})
	if err != nil || len(rules) != 1 || rules[0].Reading != "ひ" {
		t.Fatalf("migrated reading rules = (%+v, %v)", rules, err)
	}

	// Add v9-only data: 3-level subtree + root item + long (>2000) note on standalone deck + collection_item_overlay_* rows.
	subRoot, err := wq.CreateCollection(ctx, defaultRootCollectionParams(
		"colMigSubRoot001",
		owner.ID,
		"Three Level Root",
		"private",
		sql.NullInt64{},
	))
	if err != nil {
		t.Fatalf("CreateCollection(subRoot): %v", err)
	}
	subChild, err := wq.CreateChildCollection(ctx, sqlcgen.CreateChildCollectionParams{
		PublicID:           "colMigSubChild01",
		OwnerUserID:        owner.ID,
		ParentCollectionID: subRoot.ID,
		SortOrder:          0,
		Title:              "Sub Child",
		CreatedAt:          1000,
		UpdatedAt:          1000,
	})
	if err != nil {
		t.Fatalf("CreateChildCollection(subChild): %v", err)
	}
	subGrand, err := wq.CreateChildCollection(ctx, sqlcgen.CreateChildCollectionParams{
		PublicID:           "colMigSubGrand01",
		OwnerUserID:        owner.ID,
		ParentCollectionID: subChild.ID,
		SortOrder:          0,
		Title:              "Sub Grandchild",
		CreatedAt:          1000,
		UpdatedAt:          1000,
	})
	if err != nil {
		t.Fatalf("CreateChildCollection(subGrand): %v", err)
	}
	// Root item on subRoot (becomes course on DownTo(8), so Down must drop this item cleanly).
	if _, err := wq.InsertCollectionItem(ctx, sqlcgen.InsertCollectionItemParams{
		CollectionID: subRoot.ID, EntryID: kanjiEntry.ID, SortOrder: 0, Note: mustRichDoc(t, "Root item"),
		ReadingSelectionMode: "all_except_hidden",
		CreatedAt:            1000, UpdatedAt: 1000,
	}); err != nil {
		t.Fatalf("InsertCollectionItem(subRoot): %v", err)
	}
	// Item on subChild with >2000 char note + collection_item_overlay_* rows.
	longNote := mustRichDoc(t, strings.Repeat("n", 2500))
	if _, err := wq.InsertCollectionItem(ctx, sqlcgen.InsertCollectionItemParams{
		CollectionID: subChild.ID, EntryID: kanjiEntry2.ID, SortOrder: 0, Note: longNote,
		ReadingSelectionMode: "selected_only",
		CreatedAt:            1000, UpdatedAt: 1000,
	}); err != nil {
		t.Fatalf("InsertCollectionItem(subChild): %v", err)
	}
	if err := wq.UpsertCollectionItemOverlayTranslation(ctx, sqlcgen.UpsertCollectionItemOverlayTranslationParams{
		CollectionID: subChild.ID, EntryID: kanjiEntry2.ID, Locale: "en",
		MeaningSelectionMode: "all_except_hidden", MeaningMnemonic: mustRichDoc(t, "Deck MM"), ReadingMnemonic: mustRichDoc(t, "Deck RM"),
		CreatedAt: 1000, UpdatedAt: 1000,
	}); err != nil {
		t.Fatalf("UpsertCollectionItemOverlayTranslation: %v", err)
	}
	if err := wq.InsertCollectionItemOverlaySynonym(ctx, sqlcgen.InsertCollectionItemOverlaySynonymParams{
		CollectionID: subChild.ID, EntryID: kanjiEntry2.ID, Locale: "en", SynonymNorm: "aqua", Synonym: "Aqua", SortOrder: 0, CreatedAt: 1000,
	}); err != nil {
		t.Fatalf("InsertCollectionItemOverlaySynonym: %v", err)
	}
	if err := wq.InsertCollectionItemOverlayReadingRule(ctx, sqlcgen.InsertCollectionItemOverlayReadingRuleParams{
		CollectionID: subChild.ID, EntryID: kanjiEntry2.ID, ReadingType: "kun", Reading: "ひ", Okurigana: "", CreatedAt: 1000,
	}); err != nil {
		t.Fatalf("InsertCollectionItemOverlayReadingRule: %v", err)
	}
	if err := wq.InsertCollectionItemOverlayCustomReading(ctx, sqlcgen.InsertCollectionItemOverlayCustomReadingParams{
		CollectionID: subChild.ID, EntryID: kanjiEntry2.ID, ReadingType: "kun", Reading: "みず", Okurigana: "", IsPrimary: 1, SortOrder: 0, CreatedAt: 1000,
	}); err != nil {
		t.Fatalf("InsertCollectionItemOverlayCustomReading: %v", err)
	}
	if err := wq.InsertCollectionItemOverlayMeaningRule(ctx, sqlcgen.InsertCollectionItemOverlayMeaningRuleParams{
		CollectionID: subChild.ID, EntryID: kanjiEntry2.ID, Locale: "en", MeaningNorm: "water", CreatedAt: 1000,
	}); err != nil {
		t.Fatalf("InsertCollectionItemOverlayMeaningRule: %v", err)
	}
	// Item on depth-2 grandchild (pruned on DownTo(8)).
	if _, err := wq.InsertCollectionItem(ctx, sqlcgen.InsertCollectionItemParams{
		CollectionID: subGrand.ID, EntryID: kanjiEntry.ID, SortOrder: 0, Note: mustRichDoc(t, "Grandchild item"),
		ReadingSelectionMode: "all_except_hidden",
		CreatedAt:            1000, UpdatedAt: 1000,
	}); err != nil {
		t.Fatalf("InsertCollectionItem(subGrand): %v", err)
	}

	// DownTo(8) -> verify depth>1 pruning, kind restoration, note truncation, root item cleanup, and 0 FK violations.
	if _, err := provider.DownTo(ctx, 8); err != nil {
		t.Fatalf("provider.DownTo(8): %v", err)
	}
	assertZeroForeignKeyViolations(ctx, t, database.writer)

	var grandCount int
	if err := database.writer.QueryRowContext(ctx, `SELECT COUNT(*) FROM collections WHERE id = ?`, subGrand.ID).Scan(&grandCount); err != nil {
		t.Fatalf("check subGrand pruned: %v", err)
	}
	if grandCount != 0 {
		t.Fatalf("expected depth>1 collection subGrand to be pruned on DownTo(8), got count=%d", grandCount)
	}

	for _, tc := range []struct {
		name     string
		id       int64
		wantKind string
	}{
		{"privDeck", privDeckID, "deck"},
		{"pubDeck", pubDeckID, "deck"},
		{"course", courseID, "course"},
		{"unit", unitID, "deck"},
		{"subRoot", subRoot.ID, "course"},
		{"subChild", subChild.ID, "deck"},
	} {
		var gotKind string
		if err := database.writer.QueryRowContext(ctx, `SELECT kind FROM collections WHERE id = ?`, tc.id).Scan(&gotKind); err != nil {
			t.Fatalf("read kind for %s: %v", tc.name, err)
		}
		if gotKind != tc.wantKind {
			t.Fatalf("kind(%s) = %q, want %q", tc.name, gotKind, tc.wantKind)
		}
	}

	var truncatedNote string
	if err := database.writer.QueryRowContext(ctx, `SELECT note FROM collection_items WHERE collection_id = ? AND entry_id = ?`, subChild.ID, kanjiEntry2.ID).Scan(&truncatedNote); err != nil {
		t.Fatalf("read truncated subChild note: %v", err)
	}
	if len(truncatedNote) != 2000 {
		t.Fatalf("len(truncatedNote) = %d, want 2000", len(truncatedNote))
	}

	var rootItemCount int
	if err := database.writer.QueryRowContext(ctx, `SELECT COUNT(*) FROM collection_items WHERE collection_id = ?`, subRoot.ID).Scan(&rootItemCount); err != nil {
		t.Fatalf("count subRoot items after DownTo(8): %v", err)
	}
	if rootItemCount != 0 {
		t.Fatalf("expected course root item to be dropped on DownTo(8), got %d", rootItemCount)
	}

	var legacyHiddenCount int
	if err := database.writer.QueryRowContext(ctx, `SELECT COUNT(*) FROM user_overlay_hidden_readings WHERE user_id = ?`, owner.ID).Scan(&legacyHiddenCount); err != nil {
		t.Fatalf("count legacy hidden readings after DownTo(8): %v", err)
	}
	if legacyHiddenCount != 1 {
		t.Fatalf("legacyHiddenCount = %d, want 1", legacyHiddenCount)
	}

	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("provider.Up after DownTo(8): %v", err)
	}
	assertZeroForeignKeyViolations(ctx, t, database.writer)

	rulesAfterReUp, err := rq.ListOwnOverlayReadingRules(ctx, sqlcgen.ListOwnOverlayReadingRulesParams{
		UserID:  owner.ID,
		EntryID: kanjiEntry.ID,
	})
	if err != nil || len(rulesAfterReUp) != 1 {
		t.Fatalf("reading rules after re-Up = (%+v, %v)", rulesAfterReUp, err)
	}
}

func TestMigration00006To00009UpDownReUpAndCascades(t *testing.T) {
	t.Parallel()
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

	// 1. User overlay + synonyms + tags + reading rules + custom readings + meaning rules survive kanji_readings replace sync.
	if _, err := wq.UpsertOwnOverlay(ctx, sqlcgen.UpsertOwnOverlayParams{
		UserID:               owner.ID,
		EntryID:              kanjiEntry.ID,
		MeaningMnemonic:      mustRichDoc(t, "Bright sun"),
		ReadingMnemonic:      mustRichDoc(t, "Hi!"),
		PersonalNote:         mustRichDoc(t, "Check stroke order"),
		Bookmarked:           1,
		ReadingSelectionMode: "selected_only",
		MeaningSelectionMode: "all_except_hidden",
		CreatedAt:            1000,
		UpdatedAt:            1000,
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
	if err := wq.InsertOwnOverlayReadingRule(ctx, sqlcgen.InsertOwnOverlayReadingRuleParams{
		UserID:      owner.ID,
		EntryID:     kanjiEntry.ID,
		ReadingType: "kun",
		Reading:     "ひ",
		Okurigana:   "",
		CreatedAt:   1000,
	}); err != nil {
		t.Fatalf("InsertOwnOverlayReadingRule: %v", err)
	}
	if err := wq.InsertOwnOverlayCustomReading(ctx, sqlcgen.InsertOwnOverlayCustomReadingParams{
		UserID:      owner.ID,
		EntryID:     kanjiEntry.ID,
		ReadingType: "kun",
		Reading:     "ひ",
		Okurigana:   "び",
		IsPrimary:   1,
		SortOrder:   0,
		CreatedAt:   1000,
	}); err != nil {
		t.Fatalf("InsertOwnOverlayCustomReading: %v", err)
	}
	if err := wq.InsertOwnOverlayMeaningRule(ctx, sqlcgen.InsertOwnOverlayMeaningRuleParams{
		UserID:      owner.ID,
		EntryID:     kanjiEntry.ID,
		Locale:      "en",
		MeaningNorm: "sun",
		CreatedAt:   1000,
	}); err != nil {
		t.Fatalf("InsertOwnOverlayMeaningRule: %v", err)
	}

	// Replace-sync deletion of kanji_readings must NOT fail or wipe user_overlay_reading_rules.
	if _, err := wq.DeleteKanjiReadingsForSync(ctx, kanjiEntry.ID); err != nil {
		t.Fatalf("DeleteKanjiReadingsForSync: %v", err)
	}
	rulesAfterSync, err := rq.ListOwnOverlayReadingRules(ctx, sqlcgen.ListOwnOverlayReadingRulesParams{
		UserID:  owner.ID,
		EntryID: kanjiEntry.ID,
	})
	if err != nil || len(rulesAfterSync) != 1 {
		t.Fatalf("reading rules after kanji_readings sync delete = (%+v, %v), want 1 preserved", rulesAfterSync, err)
	}

	// Deleting user_overlays cascades synonyms, tags, reading rules, custom readings, and meaning rules.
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
	if rules, err := rq.ListOwnOverlayReadingRules(ctx, sqlcgen.ListOwnOverlayReadingRulesParams{UserID: owner.ID, EntryID: kanjiEntry.ID}); err != nil || len(rules) != 0 {
		t.Fatalf("reading rules after overlay delete = (%+v, %v), want empty", rules, err)
	}
	if custom, err := rq.ListOwnOverlayCustomReadings(ctx, sqlcgen.ListOwnOverlayCustomReadingsParams{UserID: owner.ID, EntryID: kanjiEntry.ID}); err != nil || len(custom) != 0 {
		t.Fatalf("custom readings after overlay delete = (%+v, %v), want empty", custom, err)
	}
	if mRules, err := rq.ListOwnOverlayMeaningRules(ctx, sqlcgen.ListOwnOverlayMeaningRulesParams{UserID: owner.ID, EntryID: kanjiEntry.ID}); err != nil || len(mRules) != 0 {
		t.Fatalf("meaning rules after overlay delete = (%+v, %v), want empty", mRules, err)
	}

	// 2. Root -> Child -> Grandchild -> Items / Item Overlays / Members / Subscriptions / Preferences cascade deletion.
	root, err := wq.CreateCollection(ctx, defaultRootCollectionParams(
		"colRoot000000001",
		owner.ID,
		"Core Collection",
		"published",
		sql.NullInt64{Int64: 1000, Valid: true},
	))
	if err != nil {
		t.Fatalf("CreateCollection(root): %v", err)
	}
	child, err := wq.CreateChildCollection(ctx, sqlcgen.CreateChildCollectionParams{
		PublicID:           "colChild00000001",
		OwnerUserID:        owner.ID,
		ParentCollectionID: root.ID,
		SortOrder:          0,
		Title:              "Chapter 1",
		Description:        "",
		CreatedAt:          1000,
		UpdatedAt:          1000,
	})
	if err != nil {
		t.Fatalf("CreateChildCollection(child): %v", err)
	}
	grandchild, err := wq.CreateChildCollection(ctx, sqlcgen.CreateChildCollectionParams{
		PublicID:           "colGrand00000001",
		OwnerUserID:        owner.ID,
		ParentCollectionID: child.ID,
		SortOrder:          0,
		Title:              "Lesson 1.1",
		Description:        "",
		CreatedAt:          1000,
		UpdatedAt:          1000,
	})
	if err != nil {
		t.Fatalf("CreateChildCollection(grandchild): %v", err)
	}
	if _, err := wq.InsertCollectionItem(ctx, sqlcgen.InsertCollectionItemParams{
		CollectionID:         grandchild.ID,
		EntryID:              kanjiEntry.ID,
		SortOrder:            0,
		Note:                 mustRichDoc(t, "Start here"),
		ReadingSelectionMode: "selected_only",
		AddedByUserID:        sql.NullInt64{Int64: owner.ID, Valid: true},
		CreatedAt:            1000,
		UpdatedAt:            1000,
	}); err != nil {
		t.Fatalf("InsertCollectionItem: %v", err)
	}
	if err := wq.UpsertCollectionItemOverlayTranslation(ctx, sqlcgen.UpsertCollectionItemOverlayTranslationParams{
		CollectionID:         grandchild.ID,
		EntryID:              kanjiEntry.ID,
		Locale:               "en",
		MeaningSelectionMode: "all_except_hidden",
		MeaningMnemonic:      mustRichDoc(t, "Deck mnemonic"),
		ReadingMnemonic:      mustRichDoc(t, "Deck reading mnemonic"),
		CreatedAt:            1000,
		UpdatedAt:            1000,
	}); err != nil {
		t.Fatalf("UpsertCollectionItemOverlayTranslation: %v", err)
	}
	if err := wq.InsertCollectionItemOverlaySynonym(ctx, sqlcgen.InsertCollectionItemOverlaySynonymParams{
		CollectionID: grandchild.ID,
		EntryID:      kanjiEntry.ID,
		Locale:       "en",
		SynonymNorm:  "daytime",
		Synonym:      "Daytime",
		SortOrder:    0,
		CreatedAt:    1000,
	}); err != nil {
		t.Fatalf("InsertCollectionItemOverlaySynonym: %v", err)
	}
	if err := wq.InsertCollectionItemOverlayReadingRule(ctx, sqlcgen.InsertCollectionItemOverlayReadingRuleParams{
		CollectionID: grandchild.ID,
		EntryID:      kanjiEntry.ID,
		ReadingType:  "kun",
		Reading:      "ひ",
		Okurigana:    "",
		CreatedAt:    1000,
	}); err != nil {
		t.Fatalf("InsertCollectionItemOverlayReadingRule: %v", err)
	}
	if err := wq.InsertCollectionItemOverlayCustomReading(ctx, sqlcgen.InsertCollectionItemOverlayCustomReadingParams{
		CollectionID: grandchild.ID,
		EntryID:      kanjiEntry.ID,
		ReadingType:  "kun",
		Reading:      "た",
		Okurigana:    "べます",
		IsPrimary:    1,
		SortOrder:    0,
		CreatedAt:    1000,
	}); err != nil {
		t.Fatalf("InsertCollectionItemOverlayCustomReading: %v", err)
	}
	if err := wq.InsertCollectionItemOverlayMeaningRule(ctx, sqlcgen.InsertCollectionItemOverlayMeaningRuleParams{
		CollectionID: grandchild.ID,
		EntryID:      kanjiEntry.ID,
		Locale:       "en",
		MeaningNorm:  "sun",
		CreatedAt:    1000,
	}); err != nil {
		t.Fatalf("InsertCollectionItemOverlayMeaningRule: %v", err)
	}
	if _, err := wq.InsertCollectionMember(ctx, sqlcgen.InsertCollectionMemberParams{
		CollectionID:  root.ID,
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
		CollectionID: root.ID,
		CreatedAt:    1000,
	}); err != nil {
		t.Fatalf("UpsertCollectionSubscription: %v", err)
	}
	if err := wq.InsertCollectionLocale(ctx, sqlcgen.InsertCollectionLocaleParams{
		CollectionID: root.ID,
		Locale:       "en",
		CreatedAt:    1000,
	}); err != nil {
		t.Fatalf("InsertCollectionLocale: %v", err)
	}

	// Deleting root cascades to child, grandchild, items, overlay child tables, members, subscriptions, and locales.
	deletedRoot, err := wq.DeleteCollectionByID(ctx, root.ID)
	if err != nil || deletedRoot != 1 {
		t.Fatalf("DeleteCollectionByID(root) = (%d, %v), want (1, nil)", deletedRoot, err)
	}
	if _, err := rq.GetCollectionByID(ctx, child.ID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("child after root delete = %v, want sql.ErrNoRows", err)
	}
	if _, err := rq.GetCollectionByID(ctx, grandchild.ID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("grandchild after root delete = %v, want sql.ErrNoRows", err)
	}
	if itemCount, err := rq.CountCollectionItems(ctx, grandchild.ID); err != nil || itemCount != 0 {
		t.Fatalf("grandchild items after root delete = (%d, %v), want 0", itemCount, err)
	}
	if syms, err := rq.ListCollectionItemOverlaySynonyms(ctx, sqlcgen.ListCollectionItemOverlaySynonymsParams{CollectionID: grandchild.ID, EntryID: kanjiEntry.ID}); err != nil || len(syms) != 0 {
		t.Fatalf("overlay synonyms after root delete = (%+v, %v), want empty", syms, err)
	}
	if trs, err := rq.ListCollectionItemOverlayTranslations(ctx, sqlcgen.ListCollectionItemOverlayTranslationsParams{CollectionID: grandchild.ID, EntryID: kanjiEntry.ID}); err != nil || len(trs) != 0 {
		t.Fatalf("overlay translations after root delete = (%+v, %v), want empty", trs, err)
	}
	if memberCount, err := rq.CountCollectionMembers(ctx, root.ID); err != nil || memberCount != 0 {
		t.Fatalf("root members after root delete = (%d, %v), want 0", memberCount, err)
	}
	if subCount, err := rq.CountCollectionSubscribers(ctx, root.ID); err != nil || subCount != 0 {
		t.Fatalf("root subscribers after root delete = (%d, %v), want 0", subCount, err)
	}
	if locs, err := rq.ListCollectionLocales(ctx, root.ID); err != nil || len(locs) != 0 {
		t.Fatalf("collection locales after root delete = (%+v, %v), want empty", locs, err)
	}

	// 3. Re-create a 3-level tree before running DownTo(5) -> Up round-trip to verify
	// Down cleans multi-level collections & new overlay tables safely under PRAGMA foreign_keys = ON.
	root2, err := wq.CreateCollection(ctx, defaultRootCollectionParams(
		"colRoot000000002",
		owner.ID,
		"Tree For Down",
		"private",
		sql.NullInt64{},
	))
	if err != nil {
		t.Fatalf("CreateCollection(root2): %v", err)
	}
	child2, err := wq.CreateChildCollection(ctx, sqlcgen.CreateChildCollectionParams{
		PublicID:           "colChild00000002",
		OwnerUserID:        owner.ID,
		ParentCollectionID: root2.ID,
		SortOrder:          0,
		Title:              "Child For Down",
		CreatedAt:          1000,
		UpdatedAt:          1000,
	})
	if err != nil {
		t.Fatalf("CreateChildCollection(child2): %v", err)
	}
	if _, err := wq.CreateChildCollection(ctx, sqlcgen.CreateChildCollectionParams{
		PublicID:           "colGrand00000002",
		OwnerUserID:        owner.ID,
		ParentCollectionID: child2.ID,
		SortOrder:          0,
		Title:              "Grandchild For Down",
		CreatedAt:          1000,
		UpdatedAt:          1000,
	}); err != nil {
		t.Fatalf("CreateChildCollection(grandchild2): %v", err)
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

	// Verify all M2/00009 tables are dropped.
	for _, tbl := range []string{
		"user_overlays",
		"user_overlay_synonyms",
		"user_overlay_tags",
		"user_overlay_hidden_readings",
		"user_overlay_reading_rules",
		"user_overlay_custom_readings",
		"user_overlay_meaning_rules",
		"user_collection_preferences",
		"collections",
		"collection_members",
		"collection_subscriptions",
		"collection_items",
		"collection_item_overlay_synonyms",
		"collection_item_overlay_reading_rules",
		"collection_item_overlay_custom_readings",
		"collection_item_overlay_meaning_rules",
	} {
		var count int
		if err := database.writer.QueryRowContext(ctx, "SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name = ?", tbl).Scan(&count); err != nil {
			t.Fatalf("check dropped table %s: %v", tbl, err)
		}
		if count != 0 {
			t.Fatalf("table %s still exists after DownTo(5)", tbl)
		}
	}

	// Re-Up must succeed cleanly and restore all tables.
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("goose Up after DownTo(5): %v", err)
	}
	if total, err := rq.CountOwnedRootCollections(ctx, owner.ID); err != nil || total != 0 {
		t.Fatalf("CountOwnedRootCollections after re-Up = (%d, %v), want (0, nil)", total, err)
	}
}

func TestMigration00009ConstraintRejections(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	database, _ := openTestDB(t)
	wq := database.WriteQueries()

	alice := insertTestUser(ctx, t, wq, "usrAlice00000001", "alice", "curator")
	bob := insertTestUser(ctx, t, wq, "usrBob0000000001", "bob", "user")
	kanjiEntry := insertTestKanjiWithReading(ctx, t, wq, "kanTree000000001", "木", "tree", sql.NullInt64{})

	root, err := wq.CreateCollection(ctx, defaultRootCollectionParams(
		"colRootCheck0001",
		alice.ID,
		"Alice Root",
		"private",
		sql.NullInt64{},
	))
	if err != nil {
		t.Fatalf("CreateCollection(root): %v", err)
	}
	if _, err := wq.CreateChildCollection(ctx, sqlcgen.CreateChildCollectionParams{
		PublicID:           "colChildCheck001",
		OwnerUserID:        alice.ID,
		ParentCollectionID: root.ID,
		SortOrder:          0,
		Title:              "Child 0",
		CreatedAt:          1000,
		UpdatedAt:          1000,
	}); err != nil {
		t.Fatalf("CreateChildCollection: %v", err)
	}

	cases := []struct {
		name string
		sql  string
		args []any
	}{
		{
			name: "root missing settings rejected by CHECK",
			sql:  `INSERT INTO collections (public_id, owner_user_id, parent_collection_id, sort_order, title, visibility, published_at, default_include_components) VALUES ('colBadRootSet001', ?, NULL, NULL, 'Missing Settings', 'private', NULL, NULL)`,
			args: []any{alice.ID},
		},
		{
			name: "mismatched owner child rejected by composite FK",
			sql:  `INSERT INTO collections (public_id, owner_user_id, parent_collection_id, sort_order, title, visibility, published_at) VALUES ('colBadOwner00001', ?, ?, 1, 'Wrong Owner Child', NULL, NULL)`,
			args: []any{bob.ID, root.ID},
		},
		{
			name: "child with non-null visibility rejected by CHECK",
			sql:  `INSERT INTO collections (public_id, owner_user_id, parent_collection_id, sort_order, title, visibility, published_at) VALUES ('colBadVis0000001', ?, ?, 1, 'Visible Child', 'private', NULL)`,
			args: []any{alice.ID, root.ID},
		},
		{
			name: "child with null sort_order rejected by CHECK",
			sql:  `INSERT INTO collections (public_id, owner_user_id, parent_collection_id, sort_order, title, visibility, published_at) VALUES ('colBadSort000001', ?, ?, NULL, 'Unsorted Child', NULL, NULL)`,
			args: []any{alice.ID, root.ID},
		},
		{
			name: "root with non-null sort_order rejected by CHECK",
			sql:  `INSERT INTO collections (public_id, owner_user_id, parent_collection_id, sort_order, title, visibility, published_at, default_include_components, default_skip_earlier_items, primary_locale) VALUES ('colBadRootSort01', ?, NULL, 0, 'Sorted Root', 'private', NULL, 'none', 1, 'en')`,
			args: []any{alice.ID},
		},
		{
			name: "root published with null published_at rejected by CHECK",
			sql:  `INSERT INTO collections (public_id, owner_user_id, parent_collection_id, sort_order, title, visibility, published_at, default_include_components, default_skip_earlier_items, primary_locale) VALUES ('colBadPub0000001', ?, NULL, NULL, 'Missing PubAt', 'published', NULL, 'none', 1, 'en')`,
			args: []any{alice.ID},
		},
		{
			name: "duplicate child sort_order in same parent rejected by UNIQUE",
			sql:  `INSERT INTO collections (public_id, owner_user_id, parent_collection_id, sort_order, title, visibility, published_at) VALUES ('colDupSort000001', ?, ?, 0, 'Duplicate Pos', NULL, NULL)`,
			args: []any{alice.ID, root.ID},
		},
		{
			name: "self-parent collection rejected by CHECK",
			sql:  `UPDATE collections SET parent_collection_id = id, sort_order = 0, visibility = NULL, published_at = NULL WHERE id = ?`,
			args: []any{root.ID},
		},
		{
			name: "deck item overlay synonym without parent collection_item rejected by FK",
			sql:  `INSERT INTO collection_item_overlay_synonyms (collection_id, entry_id, locale, synonym_norm, synonym, sort_order) VALUES (?, ?, 'en', 'wood', 'Wood', 0)`,
			args: []any{root.ID, kanjiEntry.ID},
		},
		{
			name: "collection_item_overlay_meaning_rules uppercase locale rejected by CHECK",
			sql:  `INSERT INTO collection_item_overlay_meaning_rules (collection_id, entry_id, locale, meaning_norm) VALUES (?, ?, 'EN', 'tree')`,
			args: []any{root.ID, kanjiEntry.ID},
		},
		{
			name: "cross-tenant overlay synonym without parent overlay rejected by composite FK",
			sql:  `INSERT INTO user_overlay_synonyms (user_id, entry_id, synonym, synonym_norm, sort_order) VALUES (?, ?, 'Wood', 'wood', 0)`,
			args: []any{bob.ID, kanjiEntry.ID},
		},
		{
			name: "cross-tenant overlay reading rule without parent overlay rejected by composite FK",
			sql:  `INSERT INTO user_overlay_reading_rules (user_id, entry_id, reading_type, reading, okurigana) VALUES (?, ?, 'kun', 'き', '')`,
			args: []any{bob.ID, kanjiEntry.ID},
		},
		{
			name: "cross-tenant overlay custom reading without parent overlay rejected by composite FK",
			sql:  `INSERT INTO user_overlay_custom_readings (user_id, entry_id, reading_type, reading, okurigana) VALUES (?, ?, 'kun', 'き', '')`,
			args: []any{bob.ID, kanjiEntry.ID},
		},
		{
			name: "cross-tenant overlay meaning rule without parent overlay rejected by composite FK",
			sql:  `INSERT INTO user_overlay_meaning_rules (user_id, entry_id, locale, meaning_norm) VALUES (?, ?, 'en', 'tree')`,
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
	t.Parallel()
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
	if err := wq.InsertRadicalPosition(ctx, sqlcgen.InsertRadicalPositionParams{
		RadicalID: rad.ID,
		Position:  "hen",
	}); err != nil {
		t.Fatalf("InsertRadicalPosition(hen): %v", err)
	}
	if err := wq.InsertRadicalPosition(ctx, sqlcgen.InsertRadicalPositionParams{
		RadicalID: rad.ID,
		Position:  "standalone",
	}); err != nil {
		t.Fatalf("InsertRadicalPosition(standalone): %v", err)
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

	// Overlays: badges + tag counts + escaped LIKE search + custom readings + meaning rules.
	if _, err := wq.UpsertOwnOverlay(ctx, sqlcgen.UpsertOwnOverlayParams{
		UserID:               alice.ID,
		EntryID:              k1.ID,
		MeaningMnemonic:      mustRichDoc(t, "100% ocean_wave"),
		PersonalNote:         mustRichDoc(t, "Check radical"),
		Bookmarked:           1,
		ReadingSelectionMode: "selected_only",
		MeaningSelectionMode: "all_except_hidden",
		CreatedAt:            1000,
		UpdatedAt:            2000,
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
	if err := wq.InsertOwnOverlayReadingRule(ctx, sqlcgen.InsertOwnOverlayReadingRuleParams{
		UserID:      alice.ID,
		EntryID:     k1.ID,
		ReadingType: "kun",
		Reading:     "ひ",
		Okurigana:   "",
		CreatedAt:   1000,
	}); err != nil {
		t.Fatalf("InsertOwnOverlayReadingRule: %v", err)
	}
	if err := wq.InsertOwnOverlayCustomReading(ctx, sqlcgen.InsertOwnOverlayCustomReadingParams{
		UserID:      alice.ID,
		EntryID:     k1.ID,
		ReadingType: "kun",
		Reading:     "うみ",
		Okurigana:   "",
		IsPrimary:   1,
		SortOrder:   0,
		CreatedAt:   1000,
	}); err != nil {
		t.Fatalf("InsertOwnOverlayCustomReading: %v", err)
	}
	if err := wq.InsertOwnOverlayMeaningRule(ctx, sqlcgen.InsertOwnOverlayMeaningRuleParams{
		UserID:      alice.ID,
		EntryID:     k1.ID,
		Locale:      "en",
		MeaningNorm: "ocean",
		CreatedAt:   1000,
	}); err != nil {
		t.Fatalf("InsertOwnOverlayMeaningRule: %v", err)
	}

	badges, err := rq.LookupOwnOverlayBadgesByEntryIDs(ctx, sqlcgen.LookupOwnOverlayBadgesByEntryIDsParams{
		UserID:   alice.ID,
		EntryIds: []int64{k1.ID, k2.ID},
	})
	if err != nil || len(badges) != 1 || badges[0].SynonymCount != 1 || badges[0].ReadingRuleCount != 1 || badges[0].CustomReadingCount != 1 || badges[0].MeaningRuleCount != 1 || badges[0].HasMnemonic != 1 || badges[0].HasNote != 1 {
		t.Fatalf("LookupOwnOverlayBadgesByEntryIDs = (%+v, %v)", badges, err)
	}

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

	// Build a 3-level tree under root1:
	// root1
	//   ├── c0 (sort 0)
	//   │     └── gc0 (sort 0) [k1]
	//   └── c1 (sort 1) [k2]
	//   └── c2 (sort 2) -> target for ListEarlierTreeCollections
	root1, err := wq.CreateCollection(ctx, defaultRootCollectionParams(
		"colRootQ00000001",
		alice.ID,
		"Water Course",
		"published",
		sql.NullInt64{Int64: 1000, Valid: true},
	))
	if err != nil {
		t.Fatalf("CreateCollection(root1): %v", err)
	}
	root2, err := wq.CreateCollection(ctx, defaultRootCollectionParams(
		"colRootQ00000002",
		bob.ID,
		"Bob Private Deck",
		"private",
		sql.NullInt64{},
	))
	if err != nil {
		t.Fatalf("CreateCollection(root2): %v", err)
	}

	c0, err := wq.CreateChildCollection(ctx, sqlcgen.CreateChildCollectionParams{
		PublicID:           "colChildQ0000001",
		OwnerUserID:        alice.ID,
		ParentCollectionID: root1.ID,
		SortOrder:          0,
		Title:              "Unit 0",
		CreatedAt:          1000,
		UpdatedAt:          1000,
	})
	if err != nil {
		t.Fatalf("CreateChildCollection(c0): %v", err)
	}
	gc0, err := wq.CreateChildCollection(ctx, sqlcgen.CreateChildCollectionParams{
		PublicID:           "colGrandQ0000001",
		OwnerUserID:        alice.ID,
		ParentCollectionID: c0.ID,
		SortOrder:          0,
		Title:              "Lesson 0.0",
		CreatedAt:          1000,
		UpdatedAt:          1000,
	})
	if err != nil {
		t.Fatalf("CreateChildCollection(gc0): %v", err)
	}
	c1, err := wq.CreateChildCollection(ctx, sqlcgen.CreateChildCollectionParams{
		PublicID:           "colChildQ0000002",
		OwnerUserID:        alice.ID,
		ParentCollectionID: root1.ID,
		SortOrder:          1,
		Title:              "Unit 1",
		CreatedAt:          1000,
		UpdatedAt:          1000,
	})
	if err != nil {
		t.Fatalf("CreateChildCollection(c1): %v", err)
	}
	c2, err := wq.CreateChildCollection(ctx, sqlcgen.CreateChildCollectionParams{
		PublicID:           "colChildQ0000003",
		OwnerUserID:        alice.ID,
		ParentCollectionID: root1.ID,
		SortOrder:          2,
		Title:              "Unit 2",
		CreatedAt:          1000,
		UpdatedAt:          1000,
	})
	if err != nil {
		t.Fatalf("CreateChildCollection(c2): %v", err)
	}

	// Put rad directly on root1, k1 on gc0, k2 on c1, and k1 on bob's root2.
	for _, item := range []sqlcgen.InsertCollectionItemParams{
		{CollectionID: root1.ID, EntryID: rad.ID, SortOrder: 0, ReadingSelectionMode: "all_except_hidden", CreatedAt: 1000, UpdatedAt: 1000},
		{CollectionID: gc0.ID, EntryID: k1.ID, SortOrder: 0, Note: mustRichDoc(t, "Deep kanji"), ReadingSelectionMode: "selected_only", CreatedAt: 1000, UpdatedAt: 1000},
		{CollectionID: c1.ID, EntryID: k2.ID, SortOrder: 0, ReadingSelectionMode: "all_except_hidden", CreatedAt: 1000, UpdatedAt: 1000},
		{CollectionID: root2.ID, EntryID: k1.ID, SortOrder: 0, ReadingSelectionMode: "all_except_hidden", CreatedAt: 1000, UpdatedAt: 1000},
	} {
		if _, err := wq.InsertCollectionItem(ctx, item); err != nil {
			t.Fatalf("InsertCollectionItem(%+v): %v", item, err)
		}
	}
	if err := wq.UpsertCollectionItemOverlayTranslation(ctx, sqlcgen.UpsertCollectionItemOverlayTranslationParams{
		CollectionID:         gc0.ID,
		EntryID:              k1.ID,
		Locale:               "en",
		MeaningSelectionMode: "all_except_hidden",
		MeaningMnemonic:      mustRichDoc(t, "Deck mm"),
		ReadingMnemonic:      "",
		CreatedAt:            1000,
		UpdatedAt:            1000,
	}); err != nil {
		t.Fatalf("UpsertCollectionItemOverlayTranslation(gc0/k1): %v", err)
	}

	// Add deck overlay synonym on gc0/k1 and verify enriched ListCollectionItems + locale fallback ('de' -> 'en').
	if err := wq.InsertCollectionItemOverlaySynonym(ctx, sqlcgen.InsertCollectionItemOverlaySynonymParams{
		CollectionID: gc0.ID,
		EntryID:      k1.ID,
		Locale:       "en",
		SynonymNorm:  "great sea",
		Synonym:      "Great Sea",
		SortOrder:    0,
		CreatedAt:    1000,
	}); err != nil {
		t.Fatalf("InsertCollectionItemOverlaySynonym: %v", err)
	}

	if err := wq.InsertCollectionLocale(ctx, sqlcgen.InsertCollectionLocaleParams{
		CollectionID: root1.ID,
		Locale:       "en",
		CreatedAt:    1000,
	}); err != nil {
		t.Fatalf("InsertCollectionLocale(root1): %v", err)
	}

	rootItems, err := rq.ListCollectionItems(ctx, sqlcgen.ListCollectionItemsParams{
		Locale:           "de", // should fall back to 'en' ("Water") since only 'en' is seeded
		PrimaryLocale:    "en",
		RootCollectionID: root1.ID,
		CollectionID:     root1.ID,
		Limit:            10,
	})
	if err != nil || len(rootItems) != 1 {
		t.Fatalf("ListCollectionItems(root1) = (%+v, %v)", rootItems, err)
	}
	if rootItems[0].RadicalName != "Water" || rootItems[0].RadicalPositions != "hen,standalone" {
		t.Fatalf("rootItems[0] radical metadata = (name=%q, positions=%q)", rootItems[0].RadicalName, rootItems[0].RadicalPositions)
	}

	gcItems, err := rq.ListCollectionItems(ctx, sqlcgen.ListCollectionItemsParams{
		Locale:           "de", // should fall back to 'en' ("ocean")
		PrimaryLocale:    "en",
		RootCollectionID: root1.ID,
		CollectionID:     gc0.ID,
		Limit:            10,
	})
	if err != nil || len(gcItems) != 1 {
		t.Fatalf("ListCollectionItems(gc0) = (%+v, %v)", gcItems, err)
	}
	if gcItems[0].KanjiPrimaryMeaning != "ocean" || gcItems[0].SynonymCount != 1 || gcItems[0].HasMnemonic != 1 || gcItems[0].HasNote != 1 || gcItems[0].KanjiJlptLevel.Int64 != 5 {
		t.Fatalf("gcItems[0] enriched = %+v", gcItems[0])
	}

	// Recursive tree queries.
	ancestors, err := rq.ListCollectionAncestors(ctx, gc0.ID)
	if err != nil || len(ancestors) != 3 || ancestors[0].ID != gc0.ID || ancestors[1].ID != c0.ID || ancestors[2].ID != root1.ID {
		t.Fatalf("ListCollectionAncestors(gc0) = (%+v, %v)", ancestors, err)
	}
	subtree, err := rq.ListCollectionSubtree(ctx, root1.ID)
	if err != nil || len(subtree) != 5 {
		t.Fatalf("ListCollectionSubtree(root1) = (%d rows, %v), want 5", len(subtree), err)
	}
	totalSubtreeItems, err := rq.CountCollectionSubtreeItems(ctx, root1.ID)
	if err != nil || totalSubtreeItems != 3 {
		t.Fatalf("CountCollectionSubtreeItems(root1) = (%d, %v), want 3", totalSubtreeItems, err)
	}
	subtreeCounts, err := rq.CountCollectionSubtreeItemsByRootIDs(ctx, []int64{root1.ID, root2.ID})
	if err != nil || len(subtreeCounts) != 2 || subtreeCounts[0].TotalItems != 3 || subtreeCounts[1].TotalItems != 1 {
		t.Fatalf("CountCollectionSubtreeItemsByRootIDs = (%+v, %v)", subtreeCounts, err)
	}

	// Scoped ListRootIDsContainingEntry must find k1 in root1 (even though k1 is 2 levels deep in gc0) and never leak root2.
	containingRoots, err := rq.ListRootIDsContainingEntry(ctx, sqlcgen.ListRootIDsContainingEntryParams{
		RootIds: []int64{root1.ID},
		EntryID: k1.ID,
	})
	if err != nil || len(containingRoots) != 1 || containingRoots[0] != root1.ID {
		t.Fatalf("ListRootIDsContainingEntry = (%+v, %v), want [%d]", containingRoots, err, root1.ID)
	}
	childContains, err := rq.ListChildIDsContainingEntryByParentIDs(ctx, sqlcgen.ListChildIDsContainingEntryByParentIDsParams{
		ParentIds: []int64{root1.ID},
		EntryID:   k1.ID,
	})
	if err != nil || len(childContains) != 1 || childContains[0].ChildID != c0.ID {
		t.Fatalf("ListChildIDsContainingEntryByParentIDs = (%+v, %v)", childContains, err)
	}

	// Pre-order earlier collections for c2: root1 -> c0 -> gc0 -> c1.
	earlier, err := rq.ListEarlierTreeCollections(ctx, c2.ID)
	if err != nil || len(earlier) != 4 {
		t.Fatalf("ListEarlierTreeCollections(c2) = (%+v, %v), want 4", earlier, err)
	}
	if earlier[0].ID != root1.ID || earlier[1].ID != c0.ID || earlier[2].ID != gc0.ID || earlier[3].ID != c1.ID {
		t.Fatalf("earlier pre-order = %+v, want [root1, c0, gc0, c1]", earlier)
	}
	earlierIDs := []int64{earlier[0].ID, earlier[1].ID, earlier[2].ID, earlier[3].ID}
	covered, err := rq.ListCoveredEntriesInEarlierCollections(ctx, sqlcgen.ListCoveredEntriesInEarlierCollectionsParams{
		EarlierCollectionIds: earlierIDs,
		EntryIds:             []int64{rad.ID, k1.ID, k2.ID},
	})
	if err != nil || len(covered) != 3 {
		t.Fatalf("ListCoveredEntriesInEarlierCollections = (%+v, %v), want 3", covered, err)
	}

	// Batch presence check.
	present, err := rq.ListCollectionEntryPresence(ctx, sqlcgen.ListCollectionEntryPresenceParams{
		CollectionID: gc0.ID,
		EntryIds:     []int64{rad.ID, k1.ID, k2.ID},
	})
	if err != nil || !slices.Equal(present, []int64{k1.ID}) {
		t.Fatalf("ListCollectionEntryPresence = (%v, %v), want [%d]", present, err, k1.ID)
	}

	// Reparent gc0 directly under c1 using UpdateCollectionParent.
	reparentRows, err := wq.UpdateCollectionParent(ctx, sqlcgen.UpdateCollectionParentParams{
		ParentCollectionID: sql.NullInt64{Int64: c1.ID, Valid: true},
		SortOrder:          sql.NullInt64{Int64: 0, Valid: true},
		UpdatedAt:          2000,
		ID:                 gc0.ID,
	})
	if err != nil || reparentRows != 1 {
		t.Fatalf("UpdateCollectionParent = (%d, %v), want (1, nil)", reparentRows, err)
	}
	gcAncestors, err := rq.ListCollectionAncestors(ctx, gc0.ID)
	if err != nil || len(gcAncestors) != 3 || gcAncestors[1].ID != c1.ID || gcAncestors[2].ID != root1.ID {
		t.Fatalf("ancestors after reparent = (%+v, %v)", gcAncestors, err)
	}

	// 2-phase child reorder inside WriteTx (swap c0 <-> c1).
	if err := database.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		maxSort, err := q.GetMaxChildCollectionSortOrder(ctx, root1.ID)
		if err != nil {
			return err
		}
		offset := maxSort + 1
		if _, err := q.ShiftAllChildCollectionSortOrders(ctx, sqlcgen.ShiftAllChildCollectionSortOrdersParams{
			Delta:              offset,
			ParentCollectionID: root1.ID,
		}); err != nil {
			return err
		}
		for pos, childID := range []int64{c1.ID, c0.ID, c2.ID} {
			rows, err := q.UpdateChildCollectionSortOrder(ctx, sqlcgen.UpdateChildCollectionSortOrderParams{
				SortOrder:          int64(pos),
				UpdatedAt:          2000,
				ID:                 childID,
				ParentCollectionID: root1.ID,
			})
			if err != nil || rows != 1 {
				t.Fatalf("UpdateChildCollectionSortOrder(%d) = (%d, %v)", childID, rows, err)
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("WriteTx child reorder: %v", err)
	}
	reorderedChildren, err := rq.ListChildCollections(ctx, root1.ID)
	if err != nil || len(reorderedChildren) != 3 || reorderedChildren[0].ID != c1.ID || reorderedChildren[1].ID != c0.ID || reorderedChildren[2].ID != c2.ID {
		t.Fatalf("ListChildCollections after reorder = (%+v, %v)", reorderedChildren, err)
	}

	// PruneInaccessibleSubscriptionsOnUnpublish preserves active collection_members while removing non-members.
	if _, err := wq.InsertCollectionMember(ctx, sqlcgen.InsertCollectionMemberParams{
		CollectionID: root1.ID,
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
			CollectionID: root1.ID,
			CreatedAt:    1000,
		}); err != nil {
			t.Fatalf("UpsertCollectionSubscription(%d): %v", uid, err)
		}
	}
	pruned, err := wq.PruneInaccessibleSubscriptionsOnUnpublish(ctx, sqlcgen.PruneInaccessibleSubscriptionsOnUnpublishParams{
		CollectionID: root1.ID,
		UserID:       alice.ID,
	})
	if err != nil || pruned != 1 {
		t.Fatalf("PruneInaccessibleSubscriptionsOnUnpublish = (%d, %v), want (1, nil)", pruned, err)
	}

	// Root-only listing excludes child nodes; ListAccessibleCollections respects ownership/membership/published.
	aliceOwned, err := rq.ListOwnedCollections(ctx, sqlcgen.ListOwnedCollectionsParams{
		UserID: alice.ID,
		Limit:  20,
	})
	if err != nil || len(aliceOwned) != 1 || aliceOwned[0].ID != root1.ID {
		t.Fatalf("ListOwnedCollections(alice) = (%+v, %v), want [root1]", aliceOwned, err)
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
	if !slices.Contains(gotIDs, root1.ID) || !slices.Contains(gotIDs, root2.ID) || len(gotIDs) != 2 {
		t.Fatalf("ListAccessibleCollections(bob) IDs = %v, want [%d, %d]", gotIDs, root1.ID, root2.ID)
	}
}

func TestMigration00011BackfillUpDownRoundTrip(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	dbPath := filepath.Join(t.TempDir(), "migrate00011.db")
	database, err := Open(ctx, dbPath)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() {
		_ = database.Close()
	})

	subFS, err := fs.Sub(migrationsFS, "migrations")
	if err != nil {
		t.Fatalf("fs.Sub: %v", err)
	}
	provider, err := goose.NewProvider(goose.DialectSQLite3, database.writer, subFS)
	if err != nil {
		t.Fatalf("goose.NewProvider: %v", err)
	}

	// Migrate up to 00010 to seed pre-00011 data.
	if _, err := provider.UpTo(ctx, 10); err != nil {
		t.Fatalf("provider.UpTo(10): %v", err)
	}

	wq := database.WriteQueries()
	owner := insertTestUser(ctx, t, wq, "usrMig11Owner001", "mig11owner", "curator")
	kanjiEntry := insertTestKanjiWithReading(ctx, t, wq, "kanMig1100000001", "山", "mountain", sql.NullInt64{})

	var rootID, childID int64
	if err := database.writer.QueryRowContext(ctx, `
		INSERT INTO collections (
			public_id, owner_user_id, title, description, visibility, published_at,
			default_include_components, default_skip_earlier_items,
			allow_learner_overlays, allow_learner_readings, allow_learner_meanings, allow_learner_mnemonics,
			created_at, updated_at
		) VALUES (
			'colMig11Root0001', ?, 'Mig11 Root', '', 'private', NULL,
			'none', 1, 1, 0, 1, 0, 1000, 1000
		) RETURNING id`, owner.ID).Scan(&rootID); err != nil {
		t.Fatalf("seed v10 root: %v", err)
	}
	if err := database.writer.QueryRowContext(ctx, `
		INSERT INTO collections (
			public_id, owner_user_id, parent_collection_id, sort_order, title, description,
			created_at, updated_at
		) VALUES ('colMig11Child001', ?, ?, 0, 'Mig11 Child', '', 1000, 1000)
		RETURNING id`, owner.ID, rootID).Scan(&childID); err != nil {
		t.Fatalf("seed v10 child: %v", err)
	}
	if _, err := database.writer.ExecContext(ctx, `
		INSERT INTO collection_items (
			collection_id, entry_id, sort_order, note, reading_selection_mode,
			meaning_selection_mode, meaning_mnemonic, reading_mnemonic,
			added_by_user_id, created_at, updated_at
		) VALUES (?, ?, 0, 'Deck note', 'all_except_hidden', 'selected_only', 'Peak story', 'Yama story', ?, 1000, 1000)`,
		childID, kanjiEntry.ID, owner.ID); err != nil {
		t.Fatalf("seed v10 item: %v", err)
	}
	if _, err := database.writer.ExecContext(ctx, `
		INSERT INTO collection_item_overlay_synonyms (collection_id, entry_id, synonym_norm, synonym, sort_order, created_at)
		VALUES (?, ?, 'peak', 'Peak', 0, 1000)`, childID, kanjiEntry.ID); err != nil {
		t.Fatalf("seed v10 synonym: %v", err)
	}
	if _, err := database.writer.ExecContext(ctx, `
		INSERT INTO user_collection_preferences (user_id, collection_id, apply_personal_overlays, updated_at)
		VALUES (?, ?, 0, 1000)`, owner.ID, rootID); err != nil {
		t.Fatalf("seed v10 pref: %v", err)
	}

	// Up to 00011.
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("provider.Up (00011): %v", err)
	}
	assertZeroForeignKeyViolations(ctx, t, database.writer)

	rq := database.ReadQueries()
	rootCol, err := rq.GetCollectionByID(ctx, rootID)
	if err != nil || !rootCol.PrimaryLocale.Valid || rootCol.PrimaryLocale.String != "en" {
		t.Fatalf("rootCol after 00011 Up = (%+v, %v), want primary_locale='en'", rootCol, err)
	}
	childCol, err := rq.GetCollectionByID(ctx, childID)
	if err != nil || childCol.PrimaryLocale.Valid {
		t.Fatalf("childCol after 00011 Up = (%+v, %v), want primary_locale=NULL", childCol, err)
	}
	locs, err := rq.ListCollectionLocales(ctx, rootID)
	if err != nil || !slices.Equal(locs, []string{"en"}) {
		t.Fatalf("ListCollectionLocales(root) = (%v, %v), want [en]", locs, err)
	}
	trs, err := rq.ListCollectionItemOverlayTranslations(ctx, sqlcgen.ListCollectionItemOverlayTranslationsParams{
		CollectionID: childID,
		EntryID:      kanjiEntry.ID,
	})
	if err != nil || len(trs) != 1 || trs[0].Locale != "en" || trs[0].MeaningSelectionMode != "selected_only" || trs[0].MeaningMnemonic != mustRichDoc(t, "Peak story") || trs[0].ReadingMnemonic != mustRichDoc(t, "Yama story") {
		t.Fatalf("backfilled translations = (%+v, %v)", trs, err)
	}
	syns, err := rq.ListCollectionItemOverlaySynonyms(ctx, sqlcgen.ListCollectionItemOverlaySynonymsParams{
		CollectionID: childID,
		EntryID:      kanjiEntry.ID,
	})
	if err != nil || len(syns) != 1 || syns[0].Locale != "en" || syns[0].Synonym != "Peak" {
		t.Fatalf("backfilled synonyms = (%+v, %v)", syns, err)
	}

	// Add a second locale ('de') before testing DownTo(10) -> Up round-trip.
	if err := wq.InsertCollectionLocale(ctx, sqlcgen.InsertCollectionLocaleParams{
		CollectionID: rootID, Locale: "de", CreatedAt: 1001,
	}); err != nil {
		t.Fatalf("InsertCollectionLocale(de): %v", err)
	}
	if err := wq.UpsertCollectionItemOverlayTranslation(ctx, sqlcgen.UpsertCollectionItemOverlayTranslationParams{
		CollectionID: childID, EntryID: kanjiEntry.ID, Locale: "de",
		MeaningSelectionMode: "all_except_hidden", MeaningMnemonic: mustRichDoc(t, "Berg Geschichte"), ReadingMnemonic: "",
		CreatedAt: 1001, UpdatedAt: 1001,
	}); err != nil {
		t.Fatalf("UpsertCollectionItemOverlayTranslation(de): %v", err)
	}
	if err := wq.InsertCollectionItemOverlaySynonym(ctx, sqlcgen.InsertCollectionItemOverlaySynonymParams{
		CollectionID: childID, EntryID: kanjiEntry.ID, Locale: "de", SynonymNorm: "gipfel", Synonym: "Gipfel", SortOrder: 0, CreatedAt: 1001,
	}); err != nil {
		t.Fatalf("InsertCollectionItemOverlaySynonym(de): %v", err)
	}

	// DownTo(10) -> verify 0 FK violations and data restoration.
	if _, err := provider.DownTo(ctx, 10); err != nil {
		t.Fatalf("provider.DownTo(10): %v", err)
	}
	assertZeroForeignKeyViolations(ctx, t, database.writer)

	var restoredMM string
	if err := database.writer.QueryRowContext(ctx, `
		SELECT meaning_mnemonic FROM collection_items WHERE collection_id = ? AND entry_id = ?`,
		childID, kanjiEntry.ID).Scan(&restoredMM); err != nil || restoredMM != "Peak story" {
		t.Fatalf("restored meaning_mnemonic after DownTo(10) = (%q, %v), want 'Peak story'", restoredMM, err)
	}

	// Re-Up to 00011 -> verify 0 FK violations.
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("provider.Up (re-apply 00011): %v", err)
	}
	assertZeroForeignKeyViolations(ctx, t, database.writer)
}
