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

func assertNoForeignKeyViolations(ctx context.Context, t *testing.T, conn *sql.DB, stage string) {
	t.Helper()
	rows, err := conn.QueryContext(ctx, "PRAGMA foreign_key_check")
	if err != nil {
		t.Fatalf("%s: PRAGMA foreign_key_check: %v", stage, err)
	}
	defer rows.Close()

	var count int
	for rows.Next() {
		var table, parent string
		var rowid, fkid sql.NullInt64
		if err := rows.Scan(&table, &rowid, &parent, &fkid); err != nil {
			t.Fatalf("%s: scan foreign_key_check row: %v", stage, err)
		}
		t.Errorf("%s: foreign key violation table=%s rowid=%v parent=%s fkid=%v", stage, table, rowid, parent, fkid)
		count++
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("%s: foreign_key_check rows err: %v", stage, err)
	}
	if count > 0 {
		t.Fatalf("%s: found %d foreign key violations", stage, count)
	}
}

func TestVocabMigrationRoundTripAndConstraints(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	database, err := Open(ctx, filepath.Join(t.TempDir(), "vocab_mig.db"))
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

	// 1. Seed representative data at version 12.
	if _, err := provider.UpTo(ctx, 12); err != nil {
		t.Fatalf("provider.UpTo(12): %v", err)
	}

	var userID, colID, kanjiEntryID, radEntryID, sessID int64
	if err := database.writer.QueryRowContext(ctx, `
		INSERT INTO users (public_id, username, username_norm, global_role, password_hash)
		VALUES ('usrVocab00000001', 'alice', 'alice', 'user', 'hash')
		RETURNING id`).Scan(&userID); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	if err := database.writer.QueryRowContext(ctx, `
		INSERT INTO collections (public_id, owner_user_id, visibility, title, primary_locale, default_include_components, default_skip_earlier_items)
		VALUES ('colVocab00000001', ?, 'private', 'Vocab Deck', 'en', 'direct', 1)
		RETURNING id`, userID).Scan(&colID); err != nil {
		t.Fatalf("seed collection: %v", err)
	}
	if err := database.writer.QueryRowContext(ctx, `
		INSERT INTO lexicon_entries (public_id, kind) VALUES ('kanEat0000000001', 'kanji') RETURNING id`).Scan(&kanjiEntryID); err != nil {
		t.Fatalf("seed kanji entry: %v", err)
	}
	if _, err := database.writer.ExecContext(ctx, `
		INSERT INTO kanji (id, character, stroke_count) VALUES (?, '食', 9)`, kanjiEntryID); err != nil {
		t.Fatalf("seed kanji: %v", err)
	}
	if err := database.writer.QueryRowContext(ctx, `
		INSERT INTO lexicon_entries (public_id, kind) VALUES ('radEat0000000001', 'radical') RETURNING id`).Scan(&radEntryID); err != nil {
		t.Fatalf("seed radical entry: %v", err)
	}
	if _, err := database.writer.ExecContext(ctx, `
		INSERT INTO radicals (id, slug, character, stroke_count) VALUES (?, 'eat', '食', 9)`, radEntryID); err != nil {
		t.Fatalf("seed radical: %v", err)
	}
	if err := database.writer.QueryRowContext(ctx, `
		INSERT INTO study_sessions (public_id, user_id, kind, status, source_kind, source_collection_id, source_meta_json, config_json, total_cards, expires_at)
		VALUES ('stdVocab00000001', ?, 'adhoc', 'active', 'collection', ?, '{}', '{}', 1, 9999999999)
		RETURNING id`, userID, colID).Scan(&sessID); err != nil {
		t.Fatalf("seed study session: %v", err)
	}

	// 2. Migrate Up to 13 and verify FK integrity + surviving rows.
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("provider.Up(13): %v", err)
	}
	assertNoForeignKeyViolations(ctx, t, database.writer, "after Up(13)")

	wq := database.WriteQueries()

	// Seed jmdict_vocab sync source row.
	if err := wq.UpsertSyncSource(ctx, sqlcgen.UpsertSyncSourceParams{
		SourceKey:     "jmdict_vocab",
		SourceUrl:     "https://www.edrdg.org/pub/Nihongo/JMdict.gz",
		ContentSha256: "abc",
		MetadataJson:  `{"vocabScope":"common"}`,
	}); err != nil {
		t.Fatalf("UpsertSyncSource(jmdict_vocab): %v", err)
	}

	// Seed two vocab entries: v1 (common, freq=100) and v2 (no freq -> NULLS LAST).
	ve1, err := wq.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{PublicID: "vocTaberu0000001", Kind: "vocab"})
	if err != nil {
		t.Fatalf("CreateLexiconEntry(v1): %v", err)
	}
	if _, err := wq.CreateVocab(ctx, sqlcgen.CreateVocabParams{
		ID:               ve1.ID,
		DisplayForm:      "食べる",
		PrimaryReading:   "たべる",
		IsCommon:         1,
		UsuallyKana:      0,
		FrequencyRank:    sql.NullInt64{Int64: 100, Valid: true},
		FrequencySortKey: 100,
		JlptLevel:        sql.NullInt64{Int64: 5, Valid: true},
		PosMask:          2,
	}); err != nil {
		t.Fatalf("CreateVocab(v1): %v", err)
	}
	if err := wq.UpsertLexiconEntrySource(ctx, sqlcgen.UpsertLexiconEntrySourceParams{
		SourceKey:  "jmdict",
		ExternalID: "1358280",
		EntryID:    ve1.ID,
	}); err != nil {
		t.Fatalf("UpsertLexiconEntrySource: %v", err)
	}
	sources, err := database.ReadQueries().ListEntrySourcesByExternalIDs(ctx, sqlcgen.ListEntrySourcesByExternalIDsParams{
		SourceKey:   "jmdict",
		ExternalIds: []string{"1358280"},
	})
	if err != nil || len(sources) != 1 || sources[0].EntryID != ve1.ID {
		t.Fatalf("ListEntrySourcesByExternalIDs = (%+v, %v), want entry_id=%d", sources, err, ve1.ID)
	}
	ve2, err := wq.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{PublicID: "vocOther00000002", Kind: "vocab"})
	if err != nil {
		t.Fatalf("CreateLexiconEntry(v2): %v", err)
	}
	if _, err := wq.CreateVocab(ctx, sqlcgen.CreateVocabParams{
		ID:               ve2.ID,
		DisplayForm:      "日本語学校",
		PrimaryReading:   "にほんごがっこう",
		IsCommon:         1,
		UsuallyKana:      0,
		FrequencySortKey: 2147483647,
		PosMask:          1,
	}); err != nil {
		t.Fatalf("CreateVocab(v2): %v", err)
	}

	// Verify forms, readings, composite FK restrictions, senses, gloss_norm, and FTS5.
	f1, err := wq.InsertVocabForm(ctx, sqlcgen.InsertVocabFormParams{
		VocabID: ve1.ID, Form: "食べる", IsPrimary: 1, IsCommon: 1, InfoTags: "[]", PriorityTags: `["ichi1"]`, SortOrder: 0,
	})
	if err != nil {
		t.Fatalf("InsertVocabForm(f1): %v", err)
	}
	f2, err := wq.InsertVocabForm(ctx, sqlcgen.InsertVocabFormParams{
		VocabID: ve2.ID, Form: "日本語学校", IsPrimary: 1, IsCommon: 1, InfoTags: "[]", PriorityTags: "[]", SortOrder: 0,
	})
	if err != nil {
		t.Fatalf("InsertVocabForm(f2): %v", err)
	}
	// Duplicate is_primary on same vocab must fail.
	if _, err := wq.InsertVocabForm(ctx, sqlcgen.InsertVocabFormParams{
		VocabID: ve1.ID, Form: "喰べる", IsPrimary: 1, InfoTags: "[]", PriorityTags: "[]", SortOrder: 1,
	}); err == nil {
		t.Fatal("expected unique primary index violation on vocab_forms")
	}
	// Invalid JSON array check must fail.
	if _, err := wq.InsertVocabForm(ctx, sqlcgen.InsertVocabFormParams{
		VocabID: ve1.ID, Form: "食る", InfoTags: `{}`, PriorityTags: "[]", SortOrder: 2,
	}); err == nil {
		t.Fatal("expected json_type array CHECK violation on vocab_forms.info_tags")
	}

	r1, err := wq.InsertVocabReading(ctx, sqlcgen.InsertVocabReadingParams{
		VocabID: ve1.ID, Reading: "たべる", IsPrimary: 1, IsCommon: 1, InfoTags: "[]", PriorityTags: `["ichi1"]`, SortOrder: 0,
	})
	if err != nil {
		t.Fatalf("InsertVocabReading(r1): %v", err)
	}
	// Cross-vocab restriction must fail composite FK.
	if err := wq.InsertVocabReadingRestriction(ctx, sqlcgen.InsertVocabReadingRestrictionParams{
		VocabID: ve1.ID, ReadingID: r1.ID, FormID: f2.ID,
	}); err == nil {
		t.Fatal("expected composite FK violation for cross-vocab reading restriction")
	}
	if err := wq.InsertVocabReadingRestriction(ctx, sqlcgen.InsertVocabReadingRestrictionParams{
		VocabID: ve1.ID, ReadingID: r1.ID, FormID: f1.ID,
	}); err != nil {
		t.Fatalf("InsertVocabReadingRestriction(valid): %v", err)
	}

	s1, err := wq.InsertVocabSense(ctx, sqlcgen.InsertVocabSenseParams{VocabID: ve1.ID, SortOrder: 0})
	if err != nil {
		t.Fatalf("InsertVocabSense(s1): %v", err)
	}
	s2, err := wq.InsertVocabSense(ctx, sqlcgen.InsertVocabSenseParams{VocabID: ve1.ID, SortOrder: 1})
	if err != nil {
		t.Fatalf("InsertVocabSense(s2): %v", err)
	}
	if err := wq.InsertVocabSenseGloss(ctx, sqlcgen.InsertVocabSenseGlossParams{
		SenseID: s1.ID, Locale: "en", Gloss: "to eat", GlossNorm: "to eat", SortOrder: 0,
	}); err != nil {
		t.Fatalf("InsertVocabSenseGloss(s1 en): %v", err)
	}
	// Case-insensitive duplicate within the same sense must fail.
	if err := wq.InsertVocabSenseGloss(ctx, sqlcgen.InsertVocabSenseGlossParams{
		SenseID: s1.ID, Locale: "en", Gloss: "To Eat", GlossNorm: "to eat", SortOrder: 1,
	}); err == nil {
		t.Fatal("expected gloss_norm uniqueness violation within same sense")
	}
	// Duplicate gloss across different senses is legal.
	if err := wq.InsertVocabSenseGloss(ctx, sqlcgen.InsertVocabSenseGlossParams{
		SenseID: s2.ID, Locale: "en", Gloss: "to eat", GlossNorm: "to eat", SortOrder: 0,
	}); err != nil {
		t.Fatalf("InsertVocabSenseGloss(s2 dup): %v", err)
	}
	// Extensible future locale (e.g. 'fr') is allowed.
	if err := wq.InsertVocabSenseGloss(ctx, sqlcgen.InsertVocabSenseGlossParams{
		SenseID: s1.ID, Locale: "fr", Gloss: "manger", GlossNorm: "manger", SortOrder: 0,
	}); err != nil {
		t.Fatalf("InsertVocabSenseGloss(fr): %v", err)
	}
	if err := wq.InsertVocabSenseTag(ctx, sqlcgen.InsertVocabSenseTagParams{
		SenseID: s1.ID, TagKind: "pos", Code: "v1", SortOrder: 0,
	}); err != nil {
		t.Fatalf("InsertVocabSenseTag: %v", err)
	}
	if err := wq.InsertVocabSenseFormRestriction(ctx, sqlcgen.InsertVocabSenseFormRestrictionParams{
		VocabID: ve1.ID, SenseID: s1.ID, FormID: f1.ID,
	}); err != nil {
		t.Fatalf("InsertVocabSenseFormRestriction: %v", err)
	}
	if err := wq.InsertVocabSenseReadingRestriction(ctx, sqlcgen.InsertVocabSenseReadingRestrictionParams{
		VocabID: ve1.ID, SenseID: s1.ID, ReadingID: r1.ID,
	}); err != nil {
		t.Fatalf("InsertVocabSenseReadingRestriction: %v", err)
	}
	if err := wq.UpsertVocabTranslation(ctx, sqlcgen.UpsertVocabTranslationParams{
		VocabID: ve1.ID, Locale: "fr", MeaningMnemonic: mustRichDoc(t, "manger"),
	}); err != nil {
		t.Fatalf("UpsertVocabTranslation(fr): %v", err)
	}

	// Verify vocab_fts forms_chars phrase substring matching.
	if err := wq.InsertVocabFTS(ctx, sqlcgen.InsertVocabFTSParams{
		Rowid: ve2.ID, Forms: "日本語学校", FormsChars: "日 本 語 学 校", ReadingsKana: "にほんごがっこう",
	}); err != nil {
		t.Fatalf("InsertVocabFTS: %v", err)
	}
	var ftsHit int64
	if err := database.reader.QueryRowContext(ctx, `SELECT rowid FROM vocab_fts WHERE vocab_fts MATCH 'forms_chars:"学 校"'`).Scan(&ftsHit); err != nil {
		t.Fatalf("vocab_fts phrase match failed: %v", err)
	}
	if ftsHit != ve2.ID {
		t.Fatalf("vocab_fts hit = %d, want %d", ftsHit, ve2.ID)
	}

	// Verify frequency_sort_key puts NULL frequency_rank LAST.
	rows, err := database.ReadQueries().ListVocabByFrequencyAsc(ctx, sqlcgen.ListVocabByFrequencyAscParams{Limit: 10})
	if err != nil {
		t.Fatalf("ListVocabByFrequencyAsc: %v", err)
	}
	if len(rows) != 2 || rows[0].ID != ve1.ID || rows[1].ID != ve2.ID {
		t.Fatalf("ListVocabByFrequencyAsc order = %+v, want [%d, %d]", rows, ve1.ID, ve2.ID)
	}

	// Verify vocab_kanji ON DELETE CASCADE (deleting a kanji removes link only, not vocab).
	tmpKanjiEntry, err := wq.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{PublicID: "kanTmp0000000001", Kind: "kanji"})
	if err != nil {
		t.Fatalf("CreateLexiconEntry(tmpKanji): %v", err)
	}
	if _, err := database.writer.ExecContext(ctx, `INSERT INTO kanji (id, character, stroke_count) VALUES (?, '学', 8)`, tmpKanjiEntry.ID); err != nil {
		t.Fatalf("seed tmp kanji: %v", err)
	}
	if err := wq.InsertVocabKanji(ctx, sqlcgen.InsertVocabKanjiParams{
		VocabID: ve2.ID, KanjiID: tmpKanjiEntry.ID, InPrimaryForm: 1, SortOrder: 0,
	}); err != nil {
		t.Fatalf("InsertVocabKanji: %v", err)
	}
	if _, err := wq.DeleteLexiconEntryByPublicID(ctx, sqlcgen.DeleteLexiconEntryByPublicIDParams{
		PublicID: "kanTmp0000000001", Kind: "kanji",
	}); err != nil {
		t.Fatalf("delete tmp kanji: %v", err)
	}
	if got, err := wq.CountVocabByKanjiID(ctx, tmpKanjiEntry.ID); err != nil || got != 0 {
		t.Fatalf("CountVocabByKanjiID after kanji delete = (%d, %v), want (0, nil)", got, err)
	}
	if _, err := wq.GetVocabByPublicID(ctx, "vocOther00000002"); err != nil {
		t.Fatalf("expected vocab ve2 to survive kanji delete, got err=%v", err)
	}

	// Seed vocab references across ALL FK-referencing tables before testing DownTo(12).
	if _, err := database.writer.ExecContext(ctx, `
		INSERT INTO collection_items (collection_id, entry_id, sort_order) VALUES (?, ?, 0)`, colID, ve1.ID); err != nil {
		t.Fatalf("seed collection_item vocab: %v", err)
	}
	if _, err := database.writer.ExecContext(ctx, `
		INSERT INTO collection_item_overlay_reading_rules (collection_id, entry_id, reading_type, reading, okurigana)
		VALUES (?, ?, 'vocab', 'たべる', '')`, colID, ve1.ID); err != nil {
		t.Fatalf("seed deck reading rule vocab: %v", err)
	}
	if _, err := database.writer.ExecContext(ctx, `
		INSERT INTO collection_item_overlay_custom_readings (collection_id, entry_id, reading_type, reading, okurigana)
		VALUES (?, ?, 'vocab', 'たべ', '')`, colID, ve1.ID); err != nil {
		t.Fatalf("seed deck custom reading vocab: %v", err)
	}
	if _, err := database.writer.ExecContext(ctx, `
		INSERT INTO collection_item_overlay_translations (collection_id, entry_id, locale, meaning_mnemonic)
		VALUES (?, ?, 'en', ?)`, colID, ve1.ID, mustRichDoc(t, "eat")); err != nil {
		t.Fatalf("seed deck overlay translation vocab: %v", err)
	}
	if _, err := database.writer.ExecContext(ctx, `
		INSERT INTO user_overlays (user_id, entry_id, bookmarked) VALUES (?, ?, 1)`, userID, ve1.ID); err != nil {
		t.Fatalf("seed user_overlay vocab: %v", err)
	}
	if _, err := database.writer.ExecContext(ctx, `
		INSERT INTO user_overlay_reading_rules (user_id, entry_id, reading_type, reading, okurigana)
		VALUES (?, ?, 'vocab', 'たべる', '')`, userID, ve1.ID); err != nil {
		t.Fatalf("seed user reading rule vocab: %v", err)
	}
	if _, err := database.writer.ExecContext(ctx, `
		INSERT INTO user_overlay_custom_readings (user_id, entry_id, reading_type, reading, okurigana)
		VALUES (?, ?, 'vocab', 'たべ', '')`, userID, ve1.ID); err != nil {
		t.Fatalf("seed user custom reading vocab: %v", err)
	}
	if _, err := database.writer.ExecContext(ctx, `
		INSERT INTO lexicon_entry_tags (entry_id, key, value) VALUES (?, 'src', 'test')`, ve1.ID); err != nil {
		t.Fatalf("seed lexicon_entry_tags vocab: %v", err)
	}
	if _, err := database.writer.ExecContext(ctx, `
		INSERT INTO study_session_cards (public_id, session_id, user_id, queue_position, card_type, facet_key, entry_id, entry_public_id, entry_kind, payload_json)
		VALUES ('scdVocabRef00001', ?, ?, 0, 'kanji_meaning', 'meaning', ?, 'vocTaberu0000001', 'kanji', '{}')`,
		sessID, userID, ve1.ID); err != nil {
		t.Fatalf("seed study_session_cards referencing vocab: %v", err)
	}

	// 3. Migrate DownTo(12) and assert zero FK violations + surviving kanji/radical + nulled card entry_id.
	if _, err := provider.DownTo(ctx, 12); err != nil {
		t.Fatalf("provider.DownTo(12): %v", err)
	}
	assertNoForeignKeyViolations(ctx, t, database.writer, "after DownTo(12)")

	var survivingKanji, survivingRad int
	if err := database.writer.QueryRowContext(ctx, `SELECT COUNT(*) FROM kanji WHERE id = ?`, kanjiEntryID).Scan(&survivingKanji); err != nil {
		t.Fatalf("count kanji after down: %v", err)
	}
	if err := database.writer.QueryRowContext(ctx, `SELECT COUNT(*) FROM radicals WHERE id = ?`, radEntryID).Scan(&survivingRad); err != nil {
		t.Fatalf("count radicals after down: %v", err)
	}
	if survivingKanji != 1 || survivingRad != 1 {
		t.Fatalf("surviving (kanji=%d, rad=%d), want (1, 1)", survivingKanji, survivingRad)
	}
	var cardEntryID sql.NullInt64
	if err := database.writer.QueryRowContext(ctx, `SELECT entry_id FROM study_session_cards WHERE public_id = 'scdVocabRef00001'`).Scan(&cardEntryID); err != nil {
		t.Fatalf("read study card after down: %v", err)
	}
	if cardEntryID.Valid {
		t.Fatalf("expected study_session_cards.entry_id SET NULL on DownTo(12), got %v", cardEntryID)
	}

	// 4. Re-Up to 13 and assert zero FK violations.
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("provider.Up(13) retry: %v", err)
	}
	assertNoForeignKeyViolations(ctx, t, database.writer, "after re-Up(13)")
}
