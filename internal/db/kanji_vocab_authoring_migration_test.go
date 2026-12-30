package db

import (
	"context"
	"database/sql"
	"io/fs"
	"path/filepath"
	"testing"

	"github.com/pressly/goose/v3"

	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
)

func TestKanjiVocabAuthoringMigrationRoundTripAndConstraints(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	database, err := Open(ctx, filepath.Join(t.TempDir(), "kvo_mig.db"))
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

	// 1. Seed representative data at version 13.
	if _, err := provider.UpTo(ctx, 13); err != nil {
		t.Fatalf("provider.UpTo(13): %v", err)
	}

	var userID, rootColID, childColID int64
	var kanjiSeiID, kanjiGakuID, radSeiID, vocabGakuseiID, vocabIkiruID int64
	var formGakuseiID, readingGakuseiID, formIkiruID, readingIkiruID int64

	if err := database.writer.QueryRowContext(ctx, `
		INSERT INTO users (public_id, username, username_norm, global_role, password_hash)
		VALUES ('usrKvo0000000001', 'alice', 'alice', 'user', 'hash')
		RETURNING id`).Scan(&userID); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	if err := database.writer.QueryRowContext(ctx, `
		INSERT INTO collections (public_id, owner_user_id, visibility, title, primary_locale, default_include_components, default_skip_earlier_items)
		VALUES ('colKvoRoot000001', ?, 'private', 'Root Deck', 'en', 'direct', 1)
		RETURNING id`, userID).Scan(&rootColID); err != nil {
		t.Fatalf("seed root collection: %v", err)
	}
	if err := database.writer.QueryRowContext(ctx, `
		INSERT INTO collections (public_id, owner_user_id, parent_collection_id, sort_order, title)
		VALUES ('colKvoChild00001', ?, ?, 0, 'Child Deck')
		RETURNING id`, userID, rootColID).Scan(&childColID); err != nil {
		t.Fatalf("seed child collection: %v", err)
	}
	if err := database.writer.QueryRowContext(ctx, `
		INSERT INTO lexicon_entries (public_id, kind) VALUES ('kanSei0000000001', 'kanji') RETURNING id`).Scan(&kanjiSeiID); err != nil {
		t.Fatalf("seed kanji sei entry: %v", err)
	}
	if _, err := database.writer.ExecContext(ctx, `INSERT INTO kanji (id, character, stroke_count) VALUES (?, '生', 5)`, kanjiSeiID); err != nil {
		t.Fatalf("seed kanji sei: %v", err)
	}
	if err := database.writer.QueryRowContext(ctx, `
		INSERT INTO lexicon_entries (public_id, kind) VALUES ('kanGaku000000001', 'kanji') RETURNING id`).Scan(&kanjiGakuID); err != nil {
		t.Fatalf("seed kanji gaku entry: %v", err)
	}
	if _, err := database.writer.ExecContext(ctx, `INSERT INTO kanji (id, character, stroke_count) VALUES (?, '学', 8)`, kanjiGakuID); err != nil {
		t.Fatalf("seed kanji gaku: %v", err)
	}
	if err := database.writer.QueryRowContext(ctx, `
		INSERT INTO lexicon_entries (public_id, kind) VALUES ('radSei0000000001', 'radical') RETURNING id`).Scan(&radSeiID); err != nil {
		t.Fatalf("seed radical entry: %v", err)
	}
	if _, err := database.writer.ExecContext(ctx, `INSERT INTO radicals (id, slug, character, stroke_count) VALUES (?, 'life', '生', 5)`, radSeiID); err != nil {
		t.Fatalf("seed radical: %v", err)
	}
	if err := database.writer.QueryRowContext(ctx, `
		INSERT INTO lexicon_entries (public_id, kind) VALUES ('vocGakusei000001', 'vocab') RETURNING id`).Scan(&vocabGakuseiID); err != nil {
		t.Fatalf("seed vocab gakusei entry: %v", err)
	}
	if _, err := database.writer.ExecContext(ctx, `
		INSERT INTO vocab (id, display_form, primary_reading, is_common, frequency_sort_key)
		VALUES (?, '学生', 'がくせい', 1, 100)`, vocabGakuseiID); err != nil {
		t.Fatalf("seed vocab gakusei: %v", err)
	}
	if err := database.writer.QueryRowContext(ctx, `
		INSERT INTO vocab_forms (vocab_id, form, is_primary, is_common, sort_order)
		VALUES (?, '学生', 1, 1, 0) RETURNING id`, vocabGakuseiID).Scan(&formGakuseiID); err != nil {
		t.Fatalf("seed form gakusei: %v", err)
	}
	if err := database.writer.QueryRowContext(ctx, `
		INSERT INTO vocab_readings (vocab_id, reading, is_primary, is_common, sort_order)
		VALUES (?, 'がくせい', 1, 1, 0) RETURNING id`, vocabGakuseiID).Scan(&readingGakuseiID); err != nil {
		t.Fatalf("seed reading gakusei: %v", err)
	}
	if err := database.writer.QueryRowContext(ctx, `
		INSERT INTO lexicon_entries (public_id, kind) VALUES ('vocIkiru00000001', 'vocab') RETURNING id`).Scan(&vocabIkiruID); err != nil {
		t.Fatalf("seed vocab ikiru entry: %v", err)
	}
	if _, err := database.writer.ExecContext(ctx, `
		INSERT INTO vocab (id, display_form, primary_reading, is_common, frequency_sort_key)
		VALUES (?, '生きる', 'いきる', 1, 150)`, vocabIkiruID); err != nil {
		t.Fatalf("seed vocab ikiru: %v", err)
	}
	if err := database.writer.QueryRowContext(ctx, `
		INSERT INTO vocab_forms (vocab_id, form, is_primary, is_common, sort_order)
		VALUES (?, '生きる', 1, 1, 0) RETURNING id`, vocabIkiruID).Scan(&formIkiruID); err != nil {
		t.Fatalf("seed form ikiru: %v", err)
	}
	if err := database.writer.QueryRowContext(ctx, `
		INSERT INTO vocab_readings (vocab_id, reading, is_primary, is_common, sort_order)
		VALUES (?, 'いきる', 1, 1, 0) RETURNING id`, vocabIkiruID).Scan(&readingIkiruID); err != nil {
		t.Fatalf("seed reading ikiru: %v", err)
	}

	// Seed collection_items and all 5 overlay child tables on vocabGakusei.
	for i, entryID := range []int64{kanjiSeiID, kanjiGakuID, radSeiID, vocabGakuseiID, vocabIkiruID} {
		if _, err := database.writer.ExecContext(ctx, `
			INSERT INTO collection_items (collection_id, entry_id, sort_order, note)
			VALUES (?, ?, ?, 'note')`, rootColID, entryID, i); err != nil {
			t.Fatalf("seed collection_item %d: %v", i, err)
		}
	}
	if _, err := database.writer.ExecContext(ctx, `
		INSERT INTO collection_item_overlay_translations (collection_id, entry_id, locale, meaning_mnemonic)
		VALUES (?, ?, 'en', 'a student')`, rootColID, vocabGakuseiID); err != nil {
		t.Fatalf("seed overlay translation: %v", err)
	}
	if _, err := database.writer.ExecContext(ctx, `
		INSERT INTO collection_item_overlay_synonyms (collection_id, entry_id, locale, synonym_norm, synonym, sort_order)
		VALUES (?, ?, 'en', 'pupil', 'pupil', 0)`, rootColID, vocabGakuseiID); err != nil {
		t.Fatalf("seed overlay synonym: %v", err)
	}
	if _, err := database.writer.ExecContext(ctx, `
		INSERT INTO collection_item_overlay_reading_rules (collection_id, entry_id, reading_type, reading, okurigana)
		VALUES (?, ?, 'vocab', 'がくせい', '')`, rootColID, vocabGakuseiID); err != nil {
		t.Fatalf("seed overlay reading rule: %v", err)
	}
	if _, err := database.writer.ExecContext(ctx, `
		INSERT INTO collection_item_overlay_custom_readings (collection_id, entry_id, reading_type, reading, okurigana)
		VALUES (?, ?, 'vocab', 'がくせい', '')`, rootColID, vocabGakuseiID); err != nil {
		t.Fatalf("seed overlay custom reading: %v", err)
	}
	if _, err := database.writer.ExecContext(ctx, `
		INSERT INTO collection_item_overlay_meaning_rules (collection_id, entry_id, locale, meaning_norm)
		VALUES (?, ?, 'en', 'student')`, rootColID, vocabGakuseiID); err != nil {
		t.Fatalf("seed overlay meaning rule: %v", err)
	}
	if _, err := database.writer.ExecContext(ctx, `
		INSERT INTO lexicon_sync_sources (source_key, source_url, content_sha256)
		VALUES ('jmdict_vocab', 'https://example.invalid/JMdict.gz', 'sha1')`); err != nil {
		t.Fatalf("seed jmdict_vocab sync source: %v", err)
	}

	// 2. Migrate Up to 14 and assert zero FK violations + surviving rows.
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("provider.Up(14): %v", err)
	}
	assertNoForeignKeyViolations(ctx, t, database.writer, "after Up(14)")

	wq := database.WriteQueries()

	gotItem, err := wq.GetCollectionItem(ctx, sqlcgen.GetCollectionItemParams{
		CollectionID: rootColID,
		EntryID:      vocabGakuseiID,
	})
	if err != nil {
		t.Fatalf("GetCollectionItem after Up(14): %v", err)
	}
	if gotItem.ParentEntryID.Valid {
		t.Fatalf("expected NULL parent_entry_id on migrated row, got %v", gotItem.ParentEntryID)
	}

	// 3. Verify parent_entry_id constraints & delete semantics.
	// Valid same-deck attach.
	if rows, err := wq.UpdateCollectionItemParent(ctx, sqlcgen.UpdateCollectionItemParentParams{
		ParentEntryID: sql.NullInt64{Int64: kanjiSeiID, Valid: true},
		UpdatedAt:     1000,
		CollectionID:  rootColID,
		EntryID:       vocabGakuseiID,
	}); err != nil || rows != 1 {
		t.Fatalf("valid attach = (%d, %v), want (1, nil)", rows, err)
	}

	// Self-parenting rejected.
	if _, err := wq.UpdateCollectionItemParent(ctx, sqlcgen.UpdateCollectionItemParentParams{
		ParentEntryID: sql.NullInt64{Int64: kanjiSeiID, Valid: true},
		UpdatedAt:     1001,
		CollectionID:  rootColID,
		EntryID:       kanjiSeiID,
	}); err == nil {
		t.Fatal("expected self-parenting CHECK violation")
	}

	// Cross-deck parent rejected (kanjiSei is in rootCol, not childCol).
	if _, err := wq.InsertCollectionItem(ctx, sqlcgen.InsertCollectionItemParams{
		CollectionID:         childColID,
		EntryID:              vocabIkiruID,
		ParentEntryID:        sql.NullInt64{Int64: kanjiSeiID, Valid: true},
		SortOrder:            0,
		Note:                 "",
		ReadingSelectionMode: "all_except_hidden",
		CreatedAt:            1000,
		UpdatedAt:            1000,
	}); err == nil {
		t.Fatal("expected cross-deck composite FK violation")
	}

	// Radical parent rejected (REFERENCES kanji(id)).
	if _, err := wq.UpdateCollectionItemParent(ctx, sqlcgen.UpdateCollectionItemParentParams{
		ParentEntryID: sql.NullInt64{Int64: radSeiID, Valid: true},
		UpdatedAt:     1001,
		CollectionID:  rootColID,
		EntryID:       vocabIkiruID,
	}); err == nil {
		t.Fatal("expected FK violation when attaching under radical")
	}

	// Vocab parent rejected (REFERENCES kanji(id)).
	if _, err := wq.UpdateCollectionItemParent(ctx, sqlcgen.UpdateCollectionItemParentParams{
		ParentEntryID: sql.NullInt64{Int64: vocabGakuseiID, Valid: true},
		UpdatedAt:     1001,
		CollectionID:  rootColID,
		EntryID:       vocabIkiruID,
	}); err == nil {
		t.Fatal("expected FK violation when attaching under vocab")
	}

	// Direct parent delete in deck fails closed (composite FK ON DELETE NO ACTION).
	if _, err := wq.DeleteCollectionItem(ctx, sqlcgen.DeleteCollectionItemParams{
		CollectionID: rootColID,
		EntryID:      kanjiSeiID,
	}); err == nil {
		t.Fatal("expected direct delete of parent kanji with attached vocab to fail closed")
	}

	// Detach children then delete parent succeeds, preserving all 5 overlay tables.
	if detached, err := wq.DetachCollectionItemChildren(ctx, sqlcgen.DetachCollectionItemChildrenParams{
		UpdatedAt:     1002,
		CollectionID:  rootColID,
		ParentEntryID: sql.NullInt64{Int64: kanjiSeiID, Valid: true},
	}); err != nil || detached != 1 {
		t.Fatalf("DetachCollectionItemChildren = (%d, %v), want (1, nil)", detached, err)
	}
	if deleted, err := wq.DeleteCollectionItem(ctx, sqlcgen.DeleteCollectionItemParams{
		CollectionID: rootColID,
		EntryID:      kanjiSeiID,
	}); err != nil || deleted != 1 {
		t.Fatalf("DeleteCollectionItem after detach = (%d, %v), want (1, nil)", deleted, err)
	}
	for _, tbl := range []string{
		"collection_item_overlay_translations",
		"collection_item_overlay_synonyms",
		"collection_item_overlay_reading_rules",
		"collection_item_overlay_custom_readings",
		"collection_item_overlay_meaning_rules",
	} {
		var cnt int
		if err := database.writer.QueryRowContext(ctx, `SELECT COUNT(*) FROM `+tbl+` WHERE collection_id = ? AND entry_id = ?`, rootColID, vocabGakuseiID).Scan(&cnt); err != nil || cnt != 1 {
			t.Fatalf("overlay table %s count = (%d, %v), want (1, nil)", tbl, cnt, err)
		}
	}

	// Canonical kanji delete sets parent_entry_id = NULL while attached vocab survives.
	if _, err := wq.UpdateCollectionItemParent(ctx, sqlcgen.UpdateCollectionItemParentParams{
		ParentEntryID: sql.NullInt64{Int64: kanjiGakuID, Valid: true},
		UpdatedAt:     1003,
		CollectionID:  rootColID,
		EntryID:       vocabGakuseiID,
	}); err != nil {
		t.Fatalf("attach vocabGakusei under kanjiGaku: %v", err)
	}
	if _, err := wq.DeleteLexiconEntryByPublicID(ctx, sqlcgen.DeleteLexiconEntryByPublicIDParams{
		PublicID: "kanGaku000000001",
		Kind:     "kanji",
	}); err != nil {
		t.Fatalf("canonical kanji delete tripped FK: %v", err)
	}
	assertNoForeignKeyViolations(ctx, t, database.writer, "after canonical kanji delete")
	survivingVocabItem, err := wq.GetCollectionItem(ctx, sqlcgen.GetCollectionItemParams{
		CollectionID: rootColID,
		EntryID:      vocabGakuseiID,
	})
	if err != nil {
		t.Fatalf("expected attached vocab item to survive canonical kanji delete: %v", err)
	}
	if survivingVocabItem.ParentEntryID.Valid {
		t.Fatalf("expected parent_entry_id SET NULL after canonical kanji delete, got %v", survivingVocabItem.ParentEntryID)
	}

	// Collection delete cascades cleanly with parent+child rows present.
	var tmpColID, tmpKanjiID int64
	if err := database.writer.QueryRowContext(ctx, `
		INSERT INTO collections (public_id, owner_user_id, visibility, title, primary_locale, default_include_components, default_skip_earlier_items)
		VALUES ('colKvoTmp0000001', ?, 'private', 'Temp Deck', 'en', 'none', 1)
		RETURNING id`, userID).Scan(&tmpColID); err != nil {
		t.Fatalf("seed tmp collection: %v", err)
	}
	if err := database.writer.QueryRowContext(ctx, `
		INSERT INTO lexicon_entries (public_id, kind) VALUES ('kanTmpKvo0000001', 'kanji') RETURNING id`).Scan(&tmpKanjiID); err != nil {
		t.Fatalf("seed tmp kanji entry: %v", err)
	}
	if _, err := database.writer.ExecContext(ctx, `INSERT INTO kanji (id, character, stroke_count) VALUES (?, '校', 10)`, tmpKanjiID); err != nil {
		t.Fatalf("seed tmp kanji: %v", err)
	}
	if _, err := wq.InsertCollectionItem(ctx, sqlcgen.InsertCollectionItemParams{
		CollectionID: tmpColID, EntryID: tmpKanjiID, SortOrder: 0, ReadingSelectionMode: "all_except_hidden", CreatedAt: 1000, UpdatedAt: 1000,
	}); err != nil {
		t.Fatalf("insert tmp parent: %v", err)
	}
	if _, err := wq.InsertCollectionItem(ctx, sqlcgen.InsertCollectionItemParams{
		CollectionID: tmpColID, EntryID: vocabGakuseiID, ParentEntryID: sql.NullInt64{Int64: tmpKanjiID, Valid: true},
		SortOrder: 1, ReadingSelectionMode: "all_except_hidden", CreatedAt: 1000, UpdatedAt: 1000,
	}); err != nil {
		t.Fatalf("insert tmp child: %v", err)
	}
	if _, err := wq.DeleteCollectionByID(ctx, tmpColID); err != nil {
		t.Fatalf("DeleteCollectionByID with attached vocab failed: %v", err)
	}
	assertNoForeignKeyViolations(ctx, t, database.writer, "after collection cascade delete")

	// 4. Verify vocab_furigana & vocab_kanji_readings CHECKs, composite FKs, cascades, and jmdict_furigana source.
	if err := wq.UpsertSyncSource(ctx, sqlcgen.UpsertSyncSourceParams{
		SourceKey:     "jmdict_furigana",
		SourceUrl:     "https://github.com/Doublevil/JmdictFurigana/releases/latest/download/JmdictFurigana.json.tar.gz",
		ContentSha256: "furi-sha",
	}); err != nil {
		t.Fatalf("UpsertSyncSource(jmdict_furigana): %v", err)
	}
	if err := wq.UpsertVocabFurigana(ctx, sqlcgen.UpsertVocabFuriganaParams{
		VocabID: vocabGakuseiID, FormID: formGakuseiID, ReadingID: readingGakuseiID,
		SegmentsJson: `{}`, Source: "jmdict_furigana", IsIrregular: 0,
	}); err == nil {
		t.Fatal("expected json_type array CHECK violation on vocab_furigana.segments_json")
	}
	if err := wq.UpsertVocabFurigana(ctx, sqlcgen.UpsertVocabFuriganaParams{
		VocabID: vocabGakuseiID, FormID: formGakuseiID, ReadingID: readingGakuseiID,
		SegmentsJson: `[]`, Source: "manual", IsIrregular: 0,
	}); err == nil {
		t.Fatal("expected source CHECK violation on vocab_furigana.source")
	}
	// Cross-vocab composite FK rejected.
	if err := wq.UpsertVocabFurigana(ctx, sqlcgen.UpsertVocabFuriganaParams{
		VocabID: vocabGakuseiID, FormID: formGakuseiID, ReadingID: readingIkiruID,
		SegmentsJson: `[]`, Source: "jmdict_furigana", IsIrregular: 0,
	}); err == nil {
		t.Fatal("expected cross-vocab composite FK violation on vocab_furigana")
	}
	if err := wq.UpsertVocabFurigana(ctx, sqlcgen.UpsertVocabFuriganaParams{
		VocabID: vocabGakuseiID, FormID: formGakuseiID, ReadingID: readingGakuseiID,
		SegmentsJson: `[{"ruby":"学","rt":"がく"},{"ruby":"生","rt":"せい"}]`, Source: "jmdict_furigana", IsIrregular: 0,
	}); err != nil {
		t.Fatalf("UpsertVocabFurigana(valid gakusei): %v", err)
	}
	if err := wq.InsertVocabKanjiReading(ctx, sqlcgen.InsertVocabKanjiReadingParams{
		VocabID: vocabGakuseiID, FormID: formGakuseiID, ReadingID: readingGakuseiID,
		KanjiID: kanjiSeiID, CharIndex: 1, ReadingKana: "せい", ReadingNorm: "せい",
		Okurigana: "", ReadingType: sql.NullString{String: "vocab", Valid: true},
		IsIrregular: 0, InPrimaryPair: 1, Source: "jmdict_furigana",
	}); err == nil {
		t.Fatal("expected reading_type CHECK violation on vocab_kanji_readings")
	}
	if err := wq.InsertVocabKanjiReading(ctx, sqlcgen.InsertVocabKanjiReadingParams{
		VocabID: vocabGakuseiID, FormID: formGakuseiID, ReadingID: readingGakuseiID,
		KanjiID: kanjiSeiID, CharIndex: 1, ReadingKana: "せい", ReadingNorm: "せい",
		Okurigana: "", ReadingType: sql.NullString{String: "on", Valid: true},
		IsIrregular: 0, InPrimaryPair: 1, Source: "jmdict_furigana",
	}); err != nil {
		t.Fatalf("InsertVocabKanjiReading(valid): %v", err)
	}
	if err := wq.UpsertVocabFurigana(ctx, sqlcgen.UpsertVocabFuriganaParams{
		VocabID: vocabIkiruID, FormID: formIkiruID, ReadingID: readingIkiruID,
		SegmentsJson: `[{"ruby":"生","rt":"い"},{"ruby":"きる"}]`, Source: "heuristic", IsIrregular: 0,
	}); err != nil {
		t.Fatalf("UpsertVocabFurigana(valid ikiru): %v", err)
	}
	if err := wq.InsertVocabKanjiReading(ctx, sqlcgen.InsertVocabKanjiReadingParams{
		VocabID: vocabIkiruID, FormID: formIkiruID, ReadingID: readingIkiruID,
		KanjiID: kanjiSeiID, CharIndex: 0, ReadingKana: "い", ReadingNorm: "い",
		Okurigana: "きる", ReadingType: sql.NullString{String: "kun", Valid: true},
		IsIrregular: 0, InPrimaryPair: 1, Source: "heuristic",
	}); err != nil {
		t.Fatalf("InsertVocabKanjiReading(ikiru): %v", err)
	}

	// Re-attach a child in rootCol before DownTo(13) to test DownTo with populated parent_entry_id.
	if _, err := wq.InsertCollectionItem(ctx, sqlcgen.InsertCollectionItemParams{
		CollectionID: rootColID, EntryID: tmpKanjiID, SortOrder: 10, ReadingSelectionMode: "all_except_hidden", CreatedAt: 1000, UpdatedAt: 1000,
	}); err != nil {
		t.Fatalf("re-insert tmp kanji in rootCol: %v", err)
	}
	if _, err := wq.UpdateCollectionItemParent(ctx, sqlcgen.UpdateCollectionItemParentParams{
		ParentEntryID: sql.NullInt64{Int64: tmpKanjiID, Valid: true},
		UpdatedAt:     1005, CollectionID: rootColID, EntryID: vocabGakuseiID,
	}); err != nil {
		t.Fatalf("attach vocabGakusei before DownTo(13): %v", err)
	}

	// Test cascade delete on vocab_forms -> vocab_furigana -> vocab_kanji_readings.
	var tmpFormID int64
	if err := database.writer.QueryRowContext(ctx, `
		INSERT INTO vocab_forms (vocab_id, form, is_primary, sort_order) VALUES (?, '活きる', 0, 1) RETURNING id`, vocabIkiruID).Scan(&tmpFormID); err != nil {
		t.Fatalf("seed tmp form: %v", err)
	}
	if err := wq.UpsertVocabFurigana(ctx, sqlcgen.UpsertVocabFuriganaParams{
		VocabID: vocabIkiruID, FormID: tmpFormID, ReadingID: readingIkiruID,
		SegmentsJson: `[{"ruby":"活","rt":"い"},{"ruby":"きる"}]`, Source: "heuristic", IsIrregular: 0,
	}); err != nil {
		t.Fatalf("seed tmp furigana: %v", err)
	}
	if err := wq.InsertVocabKanjiReading(ctx, sqlcgen.InsertVocabKanjiReadingParams{
		VocabID: vocabIkiruID, FormID: tmpFormID, ReadingID: readingIkiruID,
		KanjiID: kanjiSeiID, CharIndex: 0, ReadingKana: "い", ReadingNorm: "い",
		Okurigana: "きる", ReadingType: sql.NullString{String: "kun", Valid: true},
		IsIrregular: 0, InPrimaryPair: 0, Source: "heuristic",
	}); err != nil {
		t.Fatalf("seed tmp kanji reading: %v", err)
	}
	if _, err := database.writer.ExecContext(ctx, `DELETE FROM vocab_forms WHERE id = ?`, tmpFormID); err != nil {
		t.Fatalf("delete tmp form: %v", err)
	}
	var furiCnt int
	if err := database.writer.QueryRowContext(ctx, `SELECT COUNT(*) FROM vocab_furigana WHERE form_id = ?`, tmpFormID).Scan(&furiCnt); err != nil || furiCnt != 0 {
		t.Fatalf("expected furigana cascade on form delete, got (%d, %v)", furiCnt, err)
	}

	// Test cascade delete on kanji -> vocab_kanji_readings only (vocab_furigana survives).
	if err := wq.InsertVocabKanjiReading(ctx, sqlcgen.InsertVocabKanjiReadingParams{
		VocabID: vocabGakuseiID, FormID: formGakuseiID, ReadingID: readingGakuseiID,
		KanjiID: tmpKanjiID, CharIndex: 0, ReadingKana: "こう", ReadingNorm: "こう",
		Okurigana: "", ReadingType: sql.NullString{String: "on", Valid: true},
		IsIrregular: 0, InPrimaryPair: 1, Source: "jmdict_furigana",
	}); err != nil {
		t.Fatalf("seed reading referencing tmpKanji: %v", err)
	}
	if _, err := wq.DeleteLexiconEntryByPublicID(ctx, sqlcgen.DeleteLexiconEntryByPublicIDParams{
		PublicID: "kanTmpKvo0000001", Kind: "kanji",
	}); err != nil {
		t.Fatalf("delete tmpKanji: %v", err)
	}
	var vkrCnt, vfCnt int
	if err := database.writer.QueryRowContext(ctx, `SELECT COUNT(*) FROM vocab_kanji_readings WHERE kanji_id = ?`, tmpKanjiID).Scan(&vkrCnt); err != nil || vkrCnt != 0 {
		t.Fatalf("expected vocab_kanji_readings cascade on kanji delete, got (%d, %v)", vkrCnt, err)
	}
	if err := database.writer.QueryRowContext(ctx, `SELECT COUNT(*) FROM vocab_furigana WHERE vocab_id = ? AND form_id = ?`, vocabGakuseiID, formGakuseiID).Scan(&vfCnt); err != nil || vfCnt != 1 {
		t.Fatalf("expected vocab_furigana to survive kanji delete, got (%d, %v)", vfCnt, err)
	}

	// 5. Migrate DownTo(13) and assert zero FK violations + surviving v13 rows & overlays.
	if _, err := provider.DownTo(ctx, 13); err != nil {
		t.Fatalf("provider.DownTo(13): %v", err)
	}
	assertNoForeignKeyViolations(ctx, t, database.writer, "after DownTo(13)")

	for _, tbl := range []string{"vocab_furigana", "vocab_kanji_readings"} {
		var exists int
		if err := database.writer.QueryRowContext(ctx, `SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?`, tbl).Scan(&exists); err != nil || exists != 0 {
			t.Fatalf("expected table %s dropped on DownTo(13), got (%d, %v)", tbl, exists, err)
		}
	}
	var furiSrcCnt, vocabSrcCnt int
	if err := database.writer.QueryRowContext(ctx, `SELECT COUNT(*) FROM lexicon_sync_sources WHERE source_key = 'jmdict_furigana'`).Scan(&furiSrcCnt); err != nil || furiSrcCnt != 0 {
		t.Fatalf("expected jmdict_furigana sync source removed, got (%d, %v)", furiSrcCnt, err)
	}
	if err := database.writer.QueryRowContext(ctx, `SELECT COUNT(*) FROM lexicon_sync_sources WHERE source_key = 'jmdict_vocab'`).Scan(&vocabSrcCnt); err != nil || vocabSrcCnt != 1 {
		t.Fatalf("expected jmdict_vocab sync source preserved, got (%d, %v)", vocabSrcCnt, err)
	}
	if tableHasColumn(ctx, t, database.writer, "collection_items", "parent_entry_id") {
		t.Fatal("expected parent_entry_id column removed on DownTo(13)")
	}
	var survivingOverlays int
	if err := database.writer.QueryRowContext(ctx, `SELECT COUNT(*) FROM collection_item_overlay_translations WHERE collection_id = ? AND entry_id = ?`, rootColID, vocabGakuseiID).Scan(&survivingOverlays); err != nil || survivingOverlays != 1 {
		t.Fatalf("expected overlay translation preserved on DownTo(13), got (%d, %v)", survivingOverlays, err)
	}

	// 6. Re-Up to 14 and assert zero FK violations.
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("provider.Up(14) retry: %v", err)
	}
	assertNoForeignKeyViolations(ctx, t, database.writer, "after re-Up(14)")
	if !tableHasColumn(ctx, t, database.writer, "collection_items", "parent_entry_id") {
		t.Fatal("expected parent_entry_id column restored on re-Up(14)")
	}
}

func tableHasColumn(ctx context.Context, t *testing.T, conn *sql.DB, tbl, col string) bool {
	t.Helper()
	rows, err := conn.QueryContext(ctx, `PRAGMA table_info("`+tbl+`")`)
	if err != nil {
		t.Fatalf("pragma table_info(%s): %v", tbl, err)
	}
	defer rows.Close()
	for rows.Next() {
		var (
			cid     int
			name    string
			colType string
			notNull int
			dflt    any
			pk      int
		)
		if err := rows.Scan(&cid, &name, &colType, &notNull, &dflt, &pk); err != nil {
			t.Fatalf("scan pragma table_info(%s): %v", tbl, err)
		}
		if name == col {
			return true
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("rows err pragma table_info(%s): %v", tbl, err)
	}
	return false
}
