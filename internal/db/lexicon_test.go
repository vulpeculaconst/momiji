package db

import (
	"database/sql"
	"errors"
	"io/fs"
	"strings"
	"testing"

	"github.com/pressly/goose/v3"

	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
)

func createRadicalFixture(
	t *testing.T,
	q *sqlcgen.Queries,
	publicID string,
	slug string,
	char sql.NullString,
	kangxi sql.NullInt64,
	canonicalID sql.NullInt64,
	strokes int64,
	jpName string,
) sqlcgen.GetRadicalByIDRow {
	t.Helper()
	ctx := t.Context()

	entry, err := q.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{
		PublicID: publicID,
		Kind:     "radical",
	})
	if err != nil {
		t.Fatalf("CreateLexiconEntry(%q, radical): %v", publicID, err)
	}

	if _, err := q.CreateRadical(ctx, sqlcgen.CreateRadicalParams{
		ID:                 entry.ID,
		Slug:               slug,
		Character:          char,
		KangxiNumber:       kangxi,
		CanonicalRadicalID: canonicalID,
		StrokeCount:        strokes,
		JapaneseName:       jpName,
	}); err != nil {
		t.Fatalf("CreateRadical(%q): %v", slug, err)
	}

	got, err := q.GetRadicalByID(ctx, entry.ID)
	if err != nil {
		t.Fatalf("GetRadicalByID(%d): %v", entry.ID, err)
	}
	return got
}

func createKanjiFixture(
	t *testing.T,
	q *sqlcgen.Queries,
	publicID string,
	char string,
	strokes int64,
	kangxiRadicalID sql.NullInt64,
	jlpt sql.NullInt64,
	joyo sql.NullInt64,
	freq sql.NullInt64,
	compType sql.NullString,
) sqlcgen.GetKanjiByIDRow {
	t.Helper()
	ctx := t.Context()

	entry, err := q.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{
		PublicID: publicID,
		Kind:     "kanji",
	})
	if err != nil {
		t.Fatalf("CreateLexiconEntry(%q, kanji): %v", publicID, err)
	}

	if _, err := q.CreateKanji(ctx, sqlcgen.CreateKanjiParams{
		ID:              entry.ID,
		Character:       char,
		StrokeCount:     strokes,
		KangxiRadicalID: kangxiRadicalID,
		JlptLevel:       jlpt,
		JoyoGrade:       joyo,
		FrequencyRank:   freq,
		CompositionType: compType,
	}); err != nil {
		t.Fatalf("CreateKanji(%q): %v", char, err)
	}

	got, err := q.GetKanjiByID(ctx, entry.ID)
	if err != nil {
		t.Fatalf("GetKanjiByID(%d): %v", entry.ID, err)
	}
	return got
}

func TestLexiconMigrationUpDownWithPopulatedData(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	database, _ := openTestDB(t)
	wq := database.WriteQueries()

	// Populate interrelated rows across all lexicon tables before rolling back.
	rad := createRadicalFixture(t, wq, "rad00001", "person", sql.NullString{String: "人", Valid: true}, sql.NullInt64{Int64: 9, Valid: true}, sql.NullInt64{}, 2, "ひと")
	radVar := createRadicalFixture(t, wq, "rad00002", "person-left", sql.NullString{String: "亻", Valid: true}, sql.NullInt64{}, sql.NullInt64{Int64: rad.ID, Valid: true}, 2, "にんべん")
	if err := wq.InsertRadicalPosition(ctx, sqlcgen.InsertRadicalPositionParams{RadicalID: radVar.ID, Position: "hen"}); err != nil {
		t.Fatalf("InsertRadicalPosition: %v", err)
	}
	if _, err := wq.UpsertRadicalTranslation(ctx, sqlcgen.UpsertRadicalTranslationParams{RadicalID: rad.ID, Locale: "en", Name: "Person", Mnemonic: mustRichDoc(t, "Standing person")}); err != nil {
		t.Fatalf("UpsertRadicalTranslation: %v", err)
	}

	k := createKanjiFixture(t, wq, "kan00001", "人", 2, sql.NullInt64{Int64: rad.ID, Valid: true}, sql.NullInt64{Int64: 5, Valid: true}, sql.NullInt64{Int64: 1, Valid: true}, sql.NullInt64{Int64: 5, Valid: true}, sql.NullString{String: "pictograph", Valid: true})
	k2 := createKanjiFixture(t, wq, "kan00002", "休", 6, sql.NullInt64{Int64: rad.ID, Valid: true}, sql.NullInt64{Int64: 5, Valid: true}, sql.NullInt64{Int64: 1, Valid: true}, sql.NullInt64{Int64: 180, Valid: true}, sql.NullString{String: "compound_ideograph", Valid: true})
	if _, err := wq.UpsertRadicalOriginKanji(ctx, sqlcgen.UpsertRadicalOriginKanjiParams{RadicalID: rad.ID, KanjiID: k.ID}); err != nil {
		t.Fatalf("UpsertRadicalOriginKanji: %v", err)
	}
	if _, err := wq.InsertKanjiReading(ctx, sqlcgen.InsertKanjiReadingParams{KanjiID: k2.ID, ReadingType: "kun", Reading: "やす", Okurigana: "む", IsPrimary: 1, IsJoyo: 1, SortOrder: 0}); err != nil {
		t.Fatalf("InsertKanjiReading: %v", err)
	}
	if _, err := wq.UpsertKanjiTranslation(ctx, sqlcgen.UpsertKanjiTranslationParams{KanjiID: k2.ID, Locale: "en", MeaningMnemonic: mustRichDoc(t, "Person against tree"), ReadingMnemonic: mustRichDoc(t, "Yasu"), EtymologyNote: mustRichDoc(t, "Rest")}); err != nil {
		t.Fatalf("UpsertKanjiTranslation: %v", err)
	}
	if _, err := wq.InsertKanjiMeaning(ctx, sqlcgen.InsertKanjiMeaningParams{KanjiID: k2.ID, Locale: "en", Meaning: "rest", IsPrimary: 1, SortOrder: 0}); err != nil {
		t.Fatalf("InsertKanjiMeaning: %v", err)
	}
	if err := wq.InsertKanjiComponent(ctx, sqlcgen.InsertKanjiComponentParams{KanjiID: k2.ID, ComponentID: radVar.ID, Role: "semantic", Position: sql.NullString{String: "hen", Valid: true}, SortOrder: 0}); err != nil {
		t.Fatalf("InsertKanjiComponent: %v", err)
	}
	if err := wq.InsertEntryTag(ctx, sqlcgen.InsertEntryTagParams{EntryID: k2.ID, Key: "course", Value: "jpn-101"}); err != nil {
		t.Fatalf("InsertEntryTag: %v", err)
	}

	subFS, err := fs.Sub(migrationsFS, "migrations")
	if err != nil {
		t.Fatalf("fs.Sub: %v", err)
	}
	provider, err := goose.NewProvider(goose.DialectSQLite3, database.writer, subFS)
	if err != nil {
		t.Fatalf("goose.NewProvider: %v", err)
	}

	// Roll back all migrations (00004..00002) with foreign_keys(1) enabled.
	if _, err := provider.DownTo(ctx, 0); err != nil {
		t.Fatalf("provider.DownTo(0) failed under foreign_keys(1): %v", err)
	}

	// All lexicon tables must be gone after rolling back to version 0.
	for _, table := range []string{
		"lexicon_entries", "radicals", "radical_positions", "radical_translations",
		"kanji", "radical_origin_kanji", "kanji_readings", "kanji_translations",
		"kanji_meanings", "kanji_components", "lexicon_entry_tags",
	} {
		var count int
		if err := database.writer.QueryRowContext(ctx,
			"SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?", table,
		).Scan(&count); err != nil {
			t.Fatalf("check table %s: %v", table, err)
		}
		if count != 0 {
			t.Fatalf("table %s still exists after DownTo(0)", table)
		}
	}

	// Re-apply all migrations cleanly.
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("provider.Up() after DownTo(0): %v", err)
	}
}

func TestLexiconCompositeIDKindAndStrictEnforcement(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	database, _ := openTestDB(t)
	wq := database.WriteQueries()

	kanjiEntry, err := wq.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{
		PublicID: "entryKanji01",
		Kind:     "kanji",
	})
	if err != nil {
		t.Fatalf("CreateLexiconEntry(kanji): %v", err)
	}

	radicalEntry, err := wq.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{
		PublicID: "entryRad01",
		Kind:     "radical",
	})
	if err != nil {
		t.Fatalf("CreateLexiconEntry(radical): %v", err)
	}

	// Inserting into radicals with a 'kanji' lexicon_entry must fail composite FK (id, kind).
	_, err = wq.CreateRadical(ctx, sqlcgen.CreateRadicalParams{
		ID:           kanjiEntry.ID,
		Slug:         "wrong-kind-rad",
		StrokeCount:  2,
		JapaneseName: "",
	})
	if !IsForeignKeyViolation(err) {
		t.Fatalf("CreateRadical with kanji entry err = %v, want IsForeignKeyViolation", err)
	}

	// Inserting into kanji with a 'radical' lexicon_entry must fail composite FK (id, kind).
	_, err = wq.CreateKanji(ctx, sqlcgen.CreateKanjiParams{
		ID:          radicalEntry.ID,
		Character:   "火",
		StrokeCount: 4,
	})
	if !IsForeignKeyViolation(err) {
		t.Fatalf("CreateKanji with radical entry err = %v, want IsForeignKeyViolation", err)
	}

	// STRICT typing rejects non-integer into INTEGER stroke_count column.
	_, err = database.writer.ExecContext(ctx,
		"INSERT INTO radicals (id, slug, stroke_count) VALUES (?, ?, ?)",
		radicalEntry.ID, "strict-test", "not-an-int",
	)
	if err == nil {
		t.Fatal("STRICT table accepted string in INTEGER column")
	}

	// Updating kind on radicals or kanji violates CHECK (kind = 'radical' / 'kanji').
	if _, err := wq.CreateRadical(ctx, sqlcgen.CreateRadicalParams{
		ID:          radicalEntry.ID,
		Slug:        "fire",
		StrokeCount: 4,
	}); err != nil {
		t.Fatalf("CreateRadical(valid): %v", err)
	}
	_, err = database.writer.ExecContext(ctx, "UPDATE radicals SET kind = 'kanji' WHERE id = ?", radicalEntry.ID)
	if !IsCheckViolation(err) {
		t.Fatalf("UPDATE radicals.kind err = %v, want IsCheckViolation", err)
	}
}

func TestLexiconCheckConstraintsAndUniqueErrors(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	database, _ := openTestDB(t)
	wq := database.WriteQueries()

	// lexicon_entries CHECK constraints
	for _, tc := range []struct {
		name     string
		publicID string
		kind     string
	}{
		{name: "blank public_id", publicID: "   ", kind: "radical"},
		{name: "untrimmed public_id", publicID: " abc12345", kind: "radical"},
		{name: "invalid kind", publicID: "valid1234", kind: "grammar"},
	} {
		_, err := wq.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{
			PublicID: tc.publicID,
			Kind:     tc.kind,
		})
		if !IsCheckViolation(err) {
			t.Errorf("%s: err = %v, want IsCheckViolation", tc.name, err)
		}
	}

	rad := createRadicalFixture(t, wq, "radCheck01", "water", sql.NullString{String: "水", Valid: true}, sql.NullInt64{Int64: 85, Valid: true}, sql.NullInt64{}, 4, "みず")

	// Duplicate public_id -> IsUniqueViolation
	if _, err := wq.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{
		PublicID: "radCheck01",
		Kind:     "kanji",
	}); !IsUniqueViolation(err) {
		t.Errorf("duplicate public_id err = %v, want IsUniqueViolation", err)
	}

	// Multiple NULL characters in radicals are allowed by partial unique index.
	_ = createRadicalFixture(t, wq, "radNullChar1", "no-char-1", sql.NullString{}, sql.NullInt64{}, sql.NullInt64{}, 3, "")
	_ = createRadicalFixture(t, wq, "radNullChar2", "no-char-2", sql.NullString{}, sql.NullInt64{}, sql.NullInt64{}, 3, "")

	// Duplicate non-NULL character in radicals -> IsUniqueViolation
	entryDupChar, err := wq.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{PublicID: "radDupChar1", Kind: "radical"})
	if err != nil {
		t.Fatalf("CreateLexiconEntry: %v", err)
	}
	_, err = wq.CreateRadical(ctx, sqlcgen.CreateRadicalParams{
		ID:          entryDupChar.ID,
		Slug:        "water-dup",
		Character:   sql.NullString{String: "水", Valid: true},
		StrokeCount: 4,
	})
	if !IsUniqueViolation(err) {
		t.Errorf("duplicate radical character err = %v, want IsUniqueViolation", err)
	}

	// Radicals CHECK bounds
	badRadEntry, err := wq.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{PublicID: "radBadBounds", Kind: "radical"})
	if err != nil {
		t.Fatalf("CreateLexiconEntry: %v", err)
	}
	for _, tc := range []struct {
		name   string
		params sqlcgen.CreateRadicalParams
	}{
		{name: "blank slug", params: sqlcgen.CreateRadicalParams{ID: badRadEntry.ID, Slug: "  ", StrokeCount: 1}},
		{name: "untrimmed slug", params: sqlcgen.CreateRadicalParams{ID: badRadEntry.ID, Slug: " bad ", StrokeCount: 1}},
		{name: "blank character", params: sqlcgen.CreateRadicalParams{ID: badRadEntry.ID, Slug: "ok", Character: sql.NullString{String: " ", Valid: true}, StrokeCount: 1}},
		{name: "kangxi 0", params: sqlcgen.CreateRadicalParams{ID: badRadEntry.ID, Slug: "ok", KangxiNumber: sql.NullInt64{Int64: 0, Valid: true}, StrokeCount: 1}},
		{name: "kangxi 215", params: sqlcgen.CreateRadicalParams{ID: badRadEntry.ID, Slug: "ok", KangxiNumber: sql.NullInt64{Int64: 215, Valid: true}, StrokeCount: 1}},
		{name: "self canonical", params: sqlcgen.CreateRadicalParams{ID: badRadEntry.ID, Slug: "ok", CanonicalRadicalID: sql.NullInt64{Int64: badRadEntry.ID, Valid: true}, StrokeCount: 1}},
		{name: "strokes 0", params: sqlcgen.CreateRadicalParams{ID: badRadEntry.ID, Slug: "ok", StrokeCount: 0}},
		{name: "strokes 33", params: sqlcgen.CreateRadicalParams{ID: badRadEntry.ID, Slug: "ok", StrokeCount: 33}},
	} {
		if _, err := wq.CreateRadical(ctx, tc.params); !IsCheckViolation(err) {
			t.Errorf("radicals %s: err = %v, want IsCheckViolation", tc.name, err)
		}
	}

	// radical_positions and radical_translations CHECK bounds
	if err := wq.InsertRadicalPosition(ctx, sqlcgen.InsertRadicalPositionParams{RadicalID: rad.ID, Position: "inside"}); !IsCheckViolation(err) {
		t.Errorf("radical_positions invalid 'inside': err = %v, want IsCheckViolation", err)
	}
	if _, err := wq.UpsertRadicalTranslation(ctx, sqlcgen.UpsertRadicalTranslationParams{RadicalID: rad.ID, Locale: "fr", Name: "Eau"}); !IsCheckViolation(err) {
		t.Errorf("radical_translations invalid locale: err = %v, want IsCheckViolation", err)
	}
	if _, err := wq.UpsertRadicalTranslation(ctx, sqlcgen.UpsertRadicalTranslationParams{RadicalID: rad.ID, Locale: "en", Name: "   "}); !IsCheckViolation(err) {
		t.Errorf("radical_translations blank name: err = %v, want IsCheckViolation", err)
	}

	// kanji CHECK bounds
	badKanjiEntry, err := wq.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{PublicID: "kanBadBounds", Kind: "kanji"})
	if err != nil {
		t.Fatalf("CreateLexiconEntry: %v", err)
	}
	for _, tc := range []struct {
		name   string
		params sqlcgen.CreateKanjiParams
	}{
		{name: "blank character", params: sqlcgen.CreateKanjiParams{ID: badKanjiEntry.ID, Character: " ", StrokeCount: 1}},
		{name: "strokes 0", params: sqlcgen.CreateKanjiParams{ID: badKanjiEntry.ID, Character: "川", StrokeCount: 0}},
		{name: "strokes 65", params: sqlcgen.CreateKanjiParams{ID: badKanjiEntry.ID, Character: "川", StrokeCount: 65}},
		{name: "jlpt 0", params: sqlcgen.CreateKanjiParams{ID: badKanjiEntry.ID, Character: "川", StrokeCount: 3, JlptLevel: sql.NullInt64{Int64: 0, Valid: true}}},
		{name: "jlpt 6", params: sqlcgen.CreateKanjiParams{ID: badKanjiEntry.ID, Character: "川", StrokeCount: 3, JlptLevel: sql.NullInt64{Int64: 6, Valid: true}}},
		{name: "joyo 0", params: sqlcgen.CreateKanjiParams{ID: badKanjiEntry.ID, Character: "川", StrokeCount: 3, JoyoGrade: sql.NullInt64{Int64: 0, Valid: true}}},
		{name: "joyo 9", params: sqlcgen.CreateKanjiParams{ID: badKanjiEntry.ID, Character: "川", StrokeCount: 3, JoyoGrade: sql.NullInt64{Int64: 9, Valid: true}}},
		{name: "freq 0", params: sqlcgen.CreateKanjiParams{ID: badKanjiEntry.ID, Character: "川", StrokeCount: 3, FrequencyRank: sql.NullInt64{Int64: 0, Valid: true}}},
		{name: "bad composition_type", params: sqlcgen.CreateKanjiParams{ID: badKanjiEntry.ID, Character: "川", StrokeCount: 3, CompositionType: sql.NullString{String: "unknown", Valid: true}}},
	} {
		if _, err := wq.CreateKanji(ctx, tc.params); !IsCheckViolation(err) {
			t.Errorf("kanji %s: err = %v, want IsCheckViolation", tc.name, err)
		}
	}

	k := createKanjiFixture(t, wq, "kanCheck01", "川", 3, sql.NullInt64{}, sql.NullInt64{}, sql.NullInt64{}, sql.NullInt64{}, sql.NullString{})

	// kanji_readings, kanji_meanings, kanji_components, lexicon_entry_tags CHECK bounds
	if _, err := wq.InsertKanjiReading(ctx, sqlcgen.InsertKanjiReadingParams{KanjiID: k.ID, ReadingType: "other", Reading: "かわ"}); !IsCheckViolation(err) {
		t.Errorf("kanji_readings invalid type: err = %v, want IsCheckViolation", err)
	}
	if _, err := wq.InsertKanjiReading(ctx, sqlcgen.InsertKanjiReadingParams{KanjiID: k.ID, ReadingType: "kun", Reading: " ", IsJoyo: 1}); !IsCheckViolation(err) {
		t.Errorf("kanji_readings blank reading: err = %v, want IsCheckViolation", err)
	}
	if _, err := wq.InsertKanjiReading(ctx, sqlcgen.InsertKanjiReadingParams{KanjiID: k.ID, ReadingType: "kun", Reading: "かわ", IsPrimary: 2, IsJoyo: 1}); !IsCheckViolation(err) {
		t.Errorf("kanji_readings invalid is_primary: err = %v, want IsCheckViolation", err)
	}

	if _, err := wq.InsertKanjiMeaning(ctx, sqlcgen.InsertKanjiMeaningParams{KanjiID: k.ID, Locale: "fr", Meaning: "rivière"}); !IsCheckViolation(err) {
		t.Errorf("kanji_meanings invalid locale: err = %v, want IsCheckViolation", err)
	}
	if _, err := wq.InsertKanjiMeaning(ctx, sqlcgen.InsertKanjiMeaningParams{KanjiID: k.ID, Locale: "en", Meaning: "   "}); !IsCheckViolation(err) {
		t.Errorf("kanji_meanings blank meaning: err = %v, want IsCheckViolation", err)
	}
	if _, err := wq.InsertKanjiMeaning(ctx, sqlcgen.InsertKanjiMeaningParams{KanjiID: k.ID, Locale: "en", Meaning: "river", SortOrder: -1}); !IsCheckViolation(err) {
		t.Errorf("kanji_meanings negative sort_order: err = %v, want IsCheckViolation", err)
	}

	// Verify kanji_meanings does not require a kanji_translations row and survives DeleteKanjiTranslations.
	if _, err := wq.InsertKanjiMeaning(ctx, sqlcgen.InsertKanjiMeaningParams{KanjiID: k.ID, Locale: "en", Meaning: "river", IsPrimary: 1}); err != nil {
		t.Fatalf("InsertKanjiMeaning without translation row: %v", err)
	}
	if _, err := wq.UpsertKanjiTranslation(ctx, sqlcgen.UpsertKanjiTranslationParams{KanjiID: k.ID, Locale: "en", MeaningMnemonic: mustRichDoc(t, "Three streams")}); err != nil {
		t.Fatalf("UpsertKanjiTranslation: %v", err)
	}
	if delRows, err := wq.DeleteKanjiTranslations(ctx, k.ID); err != nil || delRows != 1 {
		t.Fatalf("DeleteKanjiTranslations = (%d, %v), want (1, nil)", delRows, err)
	}
	meaningsAfterDel, err := database.ReadQueries().ListKanjiMeanings(ctx, k.ID)
	if err != nil || len(meaningsAfterDel) != 1 || meaningsAfterDel[0].Meaning != "river" {
		t.Fatalf("ListKanjiMeanings after DeleteKanjiTranslations = (%+v, %v), want [river]", meaningsAfterDel, err)
	}

	if err := wq.InsertKanjiComponent(ctx, sqlcgen.InsertKanjiComponentParams{KanjiID: k.ID, ComponentID: k.ID, Role: "component"}); !IsCheckViolation(err) {
		t.Errorf("kanji_components self-reference: err = %v, want IsCheckViolation", err)
	}
	if err := wq.InsertKanjiComponent(ctx, sqlcgen.InsertKanjiComponentParams{KanjiID: k.ID, ComponentID: rad.ID, Role: "component", Position: sql.NullString{String: "standalone", Valid: true}}); !IsCheckViolation(err) {
		t.Errorf("kanji_components invalid 'standalone' position: err = %v, want IsCheckViolation", err)
	}
	if err := wq.InsertKanjiComponent(ctx, sqlcgen.InsertKanjiComponentParams{KanjiID: k.ID, ComponentID: rad.ID, Role: "invalid"}); !IsCheckViolation(err) {
		t.Errorf("kanji_components invalid role: err = %v, want IsCheckViolation", err)
	}

	if err := wq.InsertEntryTag(ctx, sqlcgen.InsertEntryTagParams{EntryID: k.ID, Key: " ", Value: ""}); !IsCheckViolation(err) {
		t.Errorf("lexicon_entry_tags blank key: err = %v, want IsCheckViolation", err)
	}
	if err := wq.InsertEntryTag(ctx, sqlcgen.InsertEntryTagParams{EntryID: k.ID, Key: "course", Value: " jpn-101"}); !IsCheckViolation(err) {
		t.Errorf("lexicon_entry_tags untrimmed value: err = %v, want IsCheckViolation", err)
	}
}

func TestRadicalPositionsOriginKanjiTagsAndDeleteRestrict(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	database, _ := openTestDB(t)
	wq := database.WriteQueries()
	rq := database.ReadQueries()

	// Canonical radical + variant sharing origin kanji (many-to-one radical_origin_kanji).
	radPerson := createRadicalFixture(t, wq, "rad01_person", "person", sql.NullString{String: "人", Valid: true}, sql.NullInt64{Int64: 9, Valid: true}, sql.NullInt64{}, 2, "ひと")
	radNinben := createRadicalFixture(t, wq, "rad02_ninben", "person-hen", sql.NullString{String: "亻", Valid: true}, sql.NullInt64{}, sql.NullInt64{Int64: radPerson.ID, Valid: true}, 2, "にんべん")
	radLeaf := createRadicalFixture(t, wq, "rad03_unused", "unused", sql.NullString{}, sql.NullInt64{}, sql.NullInt64{}, 1, "")

	// Multi-position radical_positions
	for _, pos := range []string{"standalone", "kanmuri"} {
		if err := wq.InsertRadicalPosition(ctx, sqlcgen.InsertRadicalPositionParams{RadicalID: radPerson.ID, Position: pos}); err != nil {
			t.Fatalf("InsertRadicalPosition(%s): %v", pos, err)
		}
	}
	if err := wq.InsertRadicalPosition(ctx, sqlcgen.InsertRadicalPositionParams{RadicalID: radNinben.ID, Position: "hen"}); err != nil {
		t.Fatalf("InsertRadicalPosition(hen): %v", err)
	}

	posMap, err := rq.ListRadicalPositionsByIDs(ctx, []int64{radPerson.ID, radNinben.ID})
	if err != nil {
		t.Fatalf("ListRadicalPositionsByIDs: %v", err)
	}
	if len(posMap) != 3 {
		t.Fatalf("len(ListRadicalPositionsByIDs) = %d, want 3", len(posMap))
	}

	// Origin kanji shared by two radicals (many-to-one).
	kPerson := createKanjiFixture(t, wq, "kan01_person", "人", 2, sql.NullInt64{Int64: radPerson.ID, Valid: true}, sql.NullInt64{Int64: 5, Valid: true}, sql.NullInt64{Int64: 1, Valid: true}, sql.NullInt64{Int64: 5, Valid: true}, sql.NullString{String: "pictograph", Valid: true})
	kTree := createKanjiFixture(t, wq, "kan02_tree", "木", 4, sql.NullInt64{}, sql.NullInt64{Int64: 5, Valid: true}, sql.NullInt64{Int64: 1, Valid: true}, sql.NullInt64{Int64: 20, Valid: true}, sql.NullString{String: "pictograph", Valid: true})
	kRest := createKanjiFixture(t, wq, "kan03_rest", "休", 6, sql.NullInt64{Int64: radPerson.ID, Valid: true}, sql.NullInt64{Int64: 5, Valid: true}, sql.NullInt64{Int64: 1, Valid: true}, sql.NullInt64{Int64: 180, Valid: true}, sql.NullString{String: "compound_ideograph", Valid: true})

	if _, err := wq.UpsertRadicalOriginKanji(ctx, sqlcgen.UpsertRadicalOriginKanjiParams{RadicalID: radPerson.ID, KanjiID: kPerson.ID}); err != nil {
		t.Fatalf("UpsertRadicalOriginKanji(radPerson): %v", err)
	}
	if _, err := wq.UpsertRadicalOriginKanji(ctx, sqlcgen.UpsertRadicalOriginKanjiParams{RadicalID: radNinben.ID, KanjiID: kPerson.ID}); err != nil {
		t.Fatalf("UpsertRadicalOriginKanji(radNinben): %v", err)
	}

	derived, err := rq.ListKanjiDerivedRadicals(ctx, kPerson.ID)
	if err != nil {
		t.Fatalf("ListKanjiDerivedRadicals: %v", err)
	}
	if len(derived) != 2 || derived[0].PublicID != "rad01_person" || derived[1].PublicID != "rad02_ninben" {
		t.Fatalf("unexpected derived radicals: %+v", derived)
	}

	origin, err := rq.GetRadicalOriginKanji(ctx, radNinben.ID)
	if err != nil {
		t.Fatalf("GetRadicalOriginKanji: %v", err)
	}
	if origin.PublicID != "kan01_person" || origin.Character != "人" {
		t.Fatalf("unexpected origin kanji: %+v", origin)
	}

	// Tags with empty and non-empty values + PRIMARY KEY uniqueness
	if err := wq.InsertEntryTag(ctx, sqlcgen.InsertEntryTagParams{EntryID: kRest.ID, Key: "featured", Value: ""}); err != nil {
		t.Fatalf("InsertEntryTag(empty value): %v", err)
	}
	if err := wq.InsertEntryTag(ctx, sqlcgen.InsertEntryTagParams{EntryID: kRest.ID, Key: "course", Value: "jpn-101"}); err != nil {
		t.Fatalf("InsertEntryTag(course): %v", err)
	}
	if err := wq.InsertEntryTag(ctx, sqlcgen.InsertEntryTagParams{EntryID: kRest.ID, Key: "course", Value: "jpn-101"}); !IsUniqueViolation(err) {
		t.Fatalf("duplicate entry tag err = %v, want IsUniqueViolation", err)
	}

	// Add kanji_components: kRest uses radPerson (also kangxi_radical_id!) and kTree (kanji component).
	if err := wq.InsertKanjiComponent(ctx, sqlcgen.InsertKanjiComponentParams{
		KanjiID: kRest.ID, ComponentID: radPerson.ID, Role: "semantic", Position: sql.NullString{String: "hen", Valid: true}, SortOrder: 0,
	}); err != nil {
		t.Fatalf("InsertKanjiComponent(radPerson): %v", err)
	}
	if err := wq.InsertKanjiComponent(ctx, sqlcgen.InsertKanjiComponentParams{
		KanjiID: kRest.ID, ComponentID: kTree.ID, Role: "component", Position: sql.NullString{String: "tsukuri", Valid: true}, SortOrder: 1,
	}); err != nil {
		t.Fatalf("InsertKanjiComponent(kTree): %v", err)
	}

	// CountRadicalUsedInKanji must count distinct kanji (kPerson and kRest = 2, not double-counting kRest).
	usedCount, err := rq.CountRadicalUsedInKanji(ctx, radPerson.ID)
	if err != nil {
		t.Fatalf("CountRadicalUsedInKanji: %v", err)
	}
	if usedCount != 2 {
		t.Fatalf("CountRadicalUsedInKanji = %d, want 2", usedCount)
	}

	// CountKanjiUsedAsComponent for kTree = 1.
	compCount, err := rq.CountKanjiUsedAsComponent(ctx, kTree.ID)
	if err != nil {
		t.Fatalf("CountKanjiUsedAsComponent: %v", err)
	}
	if compCount != 1 {
		t.Fatalf("CountKanjiUsedAsComponent = %d, want 1", compCount)
	}

	// ON DELETE RESTRICT checks:
	// 1. radPerson is referenced by kanji.kangxi_radical_id, radicals.canonical_radical_id, and kanji_components.component_id.
	_, err = wq.DeleteLexiconEntryByPublicID(ctx, sqlcgen.DeleteLexiconEntryByPublicIDParams{
		PublicID: radPerson.PublicID,
		Kind:     "radical",
	})
	if !IsForeignKeyViolation(err) {
		t.Fatalf("delete referenced radical err = %v, want IsForeignKeyViolation", err)
	}

	// 2. kTree is referenced by kanji_components.component_id.
	_, err = wq.DeleteLexiconEntryByPublicID(ctx, sqlcgen.DeleteLexiconEntryByPublicIDParams{
		PublicID: kTree.PublicID,
		Kind:     "kanji",
	})
	if !IsForeignKeyViolation(err) {
		t.Fatalf("delete referenced component kanji err = %v, want IsForeignKeyViolation", err)
	}

	// 3. Kind mismatch on DeleteLexiconEntryByPublicID returns 0 rows without deleting.
	rows, err := wq.DeleteLexiconEntryByPublicID(ctx, sqlcgen.DeleteLexiconEntryByPublicIDParams{
		PublicID: radLeaf.PublicID,
		Kind:     "kanji",
	})
	if err != nil || rows != 0 {
		t.Fatalf("delete kind mismatch = (%d, %v), want (0, nil)", rows, err)
	}

	// 4. Deleting unreferenced radLeaf succeeds (1 row).
	rows, err = wq.DeleteLexiconEntryByPublicID(ctx, sqlcgen.DeleteLexiconEntryByPublicIDParams{
		PublicID: radLeaf.PublicID,
		Kind:     "radical",
	})
	if err != nil || rows != 1 {
		t.Fatalf("delete unreferenced radical = (%d, %v), want (1, nil)", rows, err)
	}
	if _, err := rq.GetRadicalByPublicID(ctx, radLeaf.PublicID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("GetRadicalByPublicID after delete = %v, want sql.ErrNoRows", err)
	}
}

func TestListRadicalsFilteringPaginationAndLikeEscaping(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	database, _ := openTestDB(t)
	wq := database.WriteQueries()
	rq := database.ReadQueries()

	r1 := createRadicalFixture(t, wq, "r_001", "fire", sql.NullString{String: "火", Valid: true}, sql.NullInt64{Int64: 86, Valid: true}, sql.NullInt64{}, 4, "ひ")
	r2 := createRadicalFixture(t, wq, "r_002", "fire-dots", sql.NullString{String: "灬", Valid: true}, sql.NullInt64{}, sql.NullInt64{Int64: r1.ID, Valid: true}, 4, "れっか")
	r3 := createRadicalFixture(t, wq, "r_003", "percent_100%test\\x", sql.NullString{String: "水", Valid: true}, sql.NullInt64{Int64: 85, Valid: true}, sql.NullInt64{}, 4, "みず")

	if _, err := wq.UpsertRadicalTranslation(ctx, sqlcgen.UpsertRadicalTranslationParams{RadicalID: r1.ID, Locale: "en", Name: "Fire"}); err != nil {
		t.Fatalf("UpsertRadicalTranslation(r1 en): %v", err)
	}
	if _, err := wq.UpsertRadicalTranslation(ctx, sqlcgen.UpsertRadicalTranslationParams{RadicalID: r1.ID, Locale: "de", Name: "Feuer"}); err != nil {
		t.Fatalf("UpsertRadicalTranslation(r1 de): %v", err)
	}
	if _, err := wq.UpsertRadicalTranslation(ctx, sqlcgen.UpsertRadicalTranslationParams{RadicalID: r2.ID, Locale: "en", Name: "Boiling Fire"}); err != nil {
		t.Fatalf("UpsertRadicalTranslation(r2 en): %v", err)
	}
	if _, err := wq.UpsertRadicalTranslation(ctx, sqlcgen.UpsertRadicalTranslationParams{RadicalID: r3.ID, Locale: "en", Name: "Water"}); err != nil {
		t.Fatalf("UpsertRadicalTranslation(r3 en): %v", err)
	}

	if err := wq.InsertRadicalPosition(ctx, sqlcgen.InsertRadicalPositionParams{RadicalID: r2.ID, Position: "ashi"}); err != nil {
		t.Fatalf("InsertRadicalPosition: %v", err)
	}
	if err := wq.InsertEntryTag(ctx, sqlcgen.InsertEntryTagParams{EntryID: r1.ID, Key: "course", Value: "jpn-101"}); err != nil {
		t.Fatalf("InsertEntryTag: %v", err)
	}

	// Cursor pagination (page size 2 -> 2 items, then 1 item)
	page1, err := rq.ListRadicals(ctx, sqlcgen.ListRadicalsParams{Limit: 2})
	if err != nil {
		t.Fatalf("ListRadicals page1: %v", err)
	}
	if len(page1) != 2 || page1[0].PublicID != "r_001" || page1[1].PublicID != "r_002" {
		t.Fatalf("unexpected page1: %+v", page1)
	}
	page2, err := rq.ListRadicals(ctx, sqlcgen.ListRadicalsParams{
		CursorPublicID: sql.NullString{String: page1[1].PublicID, Valid: true},
		Limit:          2,
	})
	if err != nil {
		t.Fatalf("ListRadicals page2: %v", err)
	}
	if len(page2) != 1 || page2[0].PublicID != "r_003" || page2[0].CanonicalRadicalPublicID.Valid {
		t.Fatalf("unexpected page2: %+v", page2)
	}
	// Verify variant includes canonical_radical_public_id
	if !page1[1].CanonicalRadicalPublicID.Valid || page1[1].CanonicalRadicalPublicID.String != "r_001" {
		t.Fatalf("variant CanonicalRadicalPublicID = %+v, want r_001", page1[1].CanonicalRadicalPublicID)
	}

	// LIKE wildcard escaping: '%' and '_' and '\' must match literally, not act as wildcards.
	for _, needle := range []string{"100%test", "percent_100", "test\\x"} {
		rows, err := rq.ListRadicals(ctx, sqlcgen.ListRadicalsParams{
			Q:     sql.NullString{String: needle, Valid: true},
			Limit: 10,
		})
		if err != nil {
			t.Fatalf("ListRadicals(q=%q): %v", needle, err)
		}
		if len(rows) != 1 || rows[0].PublicID != "r_003" {
			t.Fatalf("ListRadicals(q=%q) = %+v, want only r_003", needle, rows)
		}
	}

	// Pure "%" must NOT match all rows (would match all if unescaped).
	onlyPercent, err := rq.ListRadicals(ctx, sqlcgen.ListRadicalsParams{
		Q:     sql.NullString{String: "%", Valid: true},
		Limit: 10,
	})
	if err != nil {
		t.Fatalf("ListRadicals(q='%%'): %v", err)
	}
	if len(onlyPercent) != 1 || onlyPercent[0].PublicID != "r_003" {
		t.Fatalf("ListRadicals(q='%%') = %+v, want only r_003", onlyPercent)
	}

	// Filters: kangxi_only, position, canonical_radical_id, tag_key
	totalKangxi, err := rq.CountRadicals(ctx, sqlcgen.CountRadicalsParams{
		KangxiOnly: sql.NullInt64{Int64: 1, Valid: true},
	})
	if err != nil || totalKangxi != 2 {
		t.Fatalf("CountRadicals(kangxi_only) = (%d, %v), want 2", totalKangxi, err)
	}

	byPos, err := rq.ListRadicals(ctx, sqlcgen.ListRadicalsParams{
		Position:           sql.NullString{String: "ashi", Valid: true},
		CanonicalRadicalID: sql.NullInt64{Int64: r1.ID, Valid: true},
		Limit:              10,
	})
	if err != nil || len(byPos) != 1 || byPos[0].PublicID != "r_002" {
		t.Fatalf("ListRadicals(position+canonical) = (%+v, %v), want [r_002]", byPos, err)
	}

	byTag, err := rq.ListRadicals(ctx, sqlcgen.ListRadicalsParams{
		TagKey:   sql.NullString{String: "course", Valid: true},
		TagValue: sql.NullString{String: "jpn-101", Valid: true},
		Limit:    10,
	})
	if err != nil || len(byTag) != 1 || byTag[0].PublicID != "r_001" {
		t.Fatalf("ListRadicals(tag) = (%+v, %v), want [r_001]", byTag, err)
	}
}

func TestListKanjiSortingPaginationVariantLookupAndResolvedComponents(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	database, _ := openTestDB(t)
	wq := database.WriteQueries()
	rq := database.ReadQueries()

	// Canonical radical 人 and variant 亻
	rPerson := createRadicalFixture(t, wq, "radA", "person", sql.NullString{String: "人", Valid: true}, sql.NullInt64{Int64: 9, Valid: true}, sql.NullInt64{}, 2, "ひと")
	rNinben := createRadicalFixture(t, wq, "radB", "ninben", sql.NullString{String: "亻", Valid: true}, sql.NullInt64{}, sql.NullInt64{Int64: rPerson.ID, Valid: true}, 2, "にんべん")
	if _, err := wq.UpsertRadicalTranslation(ctx, sqlcgen.UpsertRadicalTranslationParams{RadicalID: rNinben.ID, Locale: "en", Name: "Person (side)"}); err != nil {
		t.Fatalf("UpsertRadicalTranslation: %v", err)
	}
	if _, err := wq.UpsertRadicalTranslation(ctx, sqlcgen.UpsertRadicalTranslationParams{RadicalID: rPerson.ID, Locale: "en", Name: "Person"}); err != nil {
		t.Fatalf("UpsertRadicalTranslation: %v", err)
	}

	// Kanji entries with varying strokes, JLPT (including NULL), frequency (including NULL), and ties.
	k1 := createKanjiFixture(t, wq, "k_01", "一", 1, sql.NullInt64{}, sql.NullInt64{Int64: 5, Valid: true}, sql.NullInt64{Int64: 1, Valid: true}, sql.NullInt64{Int64: 2, Valid: true}, sql.NullString{String: "ideograph", Valid: true})
	k2 := createKanjiFixture(t, wq, "k_02", "木", 4, sql.NullInt64{}, sql.NullInt64{Int64: 5, Valid: true}, sql.NullInt64{Int64: 1, Valid: true}, sql.NullInt64{Int64: 20, Valid: true}, sql.NullString{String: "pictograph", Valid: true})
	k3 := createKanjiFixture(t, wq, "k_03", "休", 6, sql.NullInt64{Int64: rPerson.ID, Valid: true}, sql.NullInt64{Int64: 4, Valid: true}, sql.NullInt64{Int64: 1, Valid: true}, sql.NullInt64{}, sql.NullString{String: "compound_ideograph", Valid: true})
	k4 := createKanjiFixture(t, wq, "k_04", "体", 7, sql.NullInt64{}, sql.NullInt64{}, sql.NullInt64{Int64: 2, Valid: true}, sql.NullInt64{}, sql.NullString{String: "phono_semantic", Valid: true})
	k5 := createKanjiFixture(t, wq, "k_05", "本", 5, sql.NullInt64{}, sql.NullInt64{Int64: 5, Valid: true}, sql.NullInt64{Int64: 1, Valid: true}, sql.NullInt64{Int64: 10, Valid: true}, sql.NullString{String: "ideograph", Valid: true})

	// Readings & meanings (including wildcard characters for LIKE escape verification)
	if _, err := wq.InsertKanjiReading(ctx, sqlcgen.InsertKanjiReadingParams{KanjiID: k3.ID, ReadingType: "kun", Reading: "やす", Okurigana: "む", IsPrimary: 1, IsJoyo: 1}); err != nil {
		t.Fatalf("InsertKanjiReading: %v", err)
	}
	if _, err := wq.InsertKanjiMeaning(ctx, sqlcgen.InsertKanjiMeaningParams{KanjiID: k2.ID, Locale: "en", Meaning: "tree", IsPrimary: 1}); err != nil {
		t.Fatalf("InsertKanjiMeaning(k2): %v", err)
	}
	if _, err := wq.InsertKanjiMeaning(ctx, sqlcgen.InsertKanjiMeaningParams{KanjiID: k4.ID, Locale: "en", Meaning: "100% body_part", IsPrimary: 1}); err != nil {
		t.Fatalf("InsertKanjiMeaning(k4): %v", err)
	}

	// Components on k3 (休) and k4 (体 uses variant rNinben + phonetic k5)
	if err := wq.InsertKanjiComponent(ctx, sqlcgen.InsertKanjiComponentParams{KanjiID: k3.ID, ComponentID: rNinben.ID, Role: "semantic", Position: sql.NullString{String: "hen", Valid: true}, SortOrder: 0}); err != nil {
		t.Fatalf("InsertKanjiComponent(k3, rNinben): %v", err)
	}
	if err := wq.InsertKanjiComponent(ctx, sqlcgen.InsertKanjiComponentParams{KanjiID: k3.ID, ComponentID: k2.ID, Role: "component", Position: sql.NullString{String: "tsukuri", Valid: true}, SortOrder: 1}); err != nil {
		t.Fatalf("InsertKanjiComponent(k3, k2): %v", err)
	}
	if err := wq.InsertKanjiComponent(ctx, sqlcgen.InsertKanjiComponentParams{KanjiID: k4.ID, ComponentID: rNinben.ID, Role: "semantic", Position: sql.NullString{String: "hen", Valid: true}, SortOrder: 0}); err != nil {
		t.Fatalf("InsertKanjiComponent(k4, rNinben): %v", err)
	}
	if err := wq.InsertKanjiComponent(ctx, sqlcgen.InsertKanjiComponentParams{KanjiID: k4.ID, ComponentID: k5.ID, Role: "phonetic", Position: sql.NullString{String: "tsukuri", Valid: true}, SortOrder: 1}); err != nil {
		t.Fatalf("InsertKanjiComponent(k4, k5): %v", err)
	}

	// Filter by canonical radical rPerson must match BOTH k3 and k4 (because k4 uses variant rNinben whose canonical_radical_id = rPerson.ID)!
	byRad, err := rq.ListKanji(ctx, sqlcgen.ListKanjiParams{
		RadicalID: sql.NullInt64{Int64: rPerson.ID, Valid: true},
		SortBy:    "id",
		Limit:     10,
	})
	if err != nil {
		t.Fatalf("ListKanji(radical_id): %v", err)
	}
	if len(byRad) != 2 || byRad[0].PublicID != "k_03" || byRad[1].PublicID != "k_04" {
		t.Fatalf("ListKanji(radical_id) = %+v, want [k_03, k_04]", byRad)
	}

	// Filter by phonetic_id = k5.ID returns only k4.
	byPhon, err := rq.ListKanji(ctx, sqlcgen.ListKanjiParams{
		PhoneticID: sql.NullInt64{Int64: k5.ID, Valid: true},
		SortBy:     "id",
		Limit:      10,
	})
	if err != nil || len(byPhon) != 1 || byPhon[0].PublicID != "k_04" {
		t.Fatalf("ListKanji(phonetic_id) = (%+v, %v), want [k_04]", byPhon, err)
	}

	// Search q with reading+okurigana concatenation ("やすむ") and escaped wildcards ("100% body_part").
	gotK1, err := rq.GetKanjiByPublicID(ctx, k1.PublicID)
	if err != nil || gotK1.Character != "一" {
		t.Fatalf("GetKanjiByPublicID(k1) = (%+v, %v), want character 一", gotK1, err)
	}
	byReading, err := rq.ListKanji(ctx, sqlcgen.ListKanjiParams{
		Q:      sql.NullString{String: "やすむ", Valid: true},
		SortBy: "id",
		Limit:  10,
	})
	if err != nil || len(byReading) != 1 || byReading[0].PublicID != "k_03" {
		t.Fatalf("ListKanji(q='やすむ') = (%+v, %v), want [k_03]", byReading, err)
	}
	byEscaped, err := rq.ListKanji(ctx, sqlcgen.ListKanjiParams{
		Q:      sql.NullString{String: "100% body_part", Valid: true},
		SortBy: "id",
		Limit:  10,
	})
	if err != nil || len(byEscaped) != 1 || byEscaped[0].PublicID != "k_04" {
		t.Fatalf("ListKanji(q='100%% body_part') = (%+v, %v), want [k_04]", byEscaped, err)
	}
	totalKanji, err := rq.CountKanji(ctx, sqlcgen.CountKanjiParams{
		RadicalID: sql.NullInt64{Int64: rPerson.ID, Valid: true},
	})
	if err != nil || totalKanji != 2 {
		t.Fatalf("CountKanji(radical_id) = (%d, %v), want 2", totalKanji, err)
	}

	// Bitmask JLPT filtering: single bit (N4), multi-bit (N5|N4), unmatched bit (N1), excluding NULL jlpt_level.
	const (
		maskN1 = int64(1 << 0)
		maskN4 = int64(1 << 3)
		maskN5 = int64(1 << 4)
	)
	byJLPTN4, err := rq.ListKanji(ctx, sqlcgen.ListKanjiParams{
		JlptMask: sql.NullInt64{Int64: maskN4, Valid: true},
		SortBy:   "id",
		Limit:    10,
	})
	if err != nil || len(byJLPTN4) != 1 || byJLPTN4[0].PublicID != "k_03" {
		t.Fatalf("ListKanji(jlpt_mask=N4) = (%+v, %v), want [k_03]", byJLPTN4, err)
	}
	byJLPTMulti, err := rq.ListKanji(ctx, sqlcgen.ListKanjiParams{
		JlptMask: sql.NullInt64{Int64: maskN5 | maskN4, Valid: true},
		SortBy:   "id",
		Limit:    10,
	})
	if err != nil || len(byJLPTMulti) != 4 ||
		byJLPTMulti[0].PublicID != "k_01" ||
		byJLPTMulti[1].PublicID != "k_02" ||
		byJLPTMulti[2].PublicID != "k_03" ||
		byJLPTMulti[3].PublicID != "k_05" {
		t.Fatalf("ListKanji(jlpt_mask=N5|N4) = (%+v, %v), want [k_01 k_02 k_03 k_05]", byJLPTMulti, err)
	}
	countJLPTMulti, err := rq.CountKanji(ctx, sqlcgen.CountKanjiParams{
		JlptMask: sql.NullInt64{Int64: maskN5 | maskN4, Valid: true},
	})
	if err != nil || countJLPTMulti != 4 {
		t.Fatalf("CountKanji(jlpt_mask=N5|N4) = (%d, %v), want 4", countJLPTMulti, err)
	}
	countJLPTNone, err := rq.CountKanji(ctx, sqlcgen.CountKanjiParams{
		JlptMask: sql.NullInt64{Int64: maskN1, Valid: true},
	})
	if err != nil || countJLPTNone != 0 {
		t.Fatalf("CountKanji(jlpt_mask=N1) = (%d, %v), want 0", countJLPTNone, err)
	}

	// Resolved components and kangxi radical on k3 (tests NULL-safe COALESCE for missing de meanings & radical vs kanji components).
	kangxiRad, err := rq.GetKanjiKangxiRadicalResolved(ctx, k3.ID)
	if err != nil {
		t.Fatalf("GetKanjiKangxiRadicalResolved: %v", err)
	}
	if kangxiRad.PublicID != "radA" || kangxiRad.NameEn.String != "Person" || kangxiRad.NameDe.Valid {
		t.Fatalf("unexpected resolved kangxi radical: %+v", kangxiRad)
	}

	comps, err := rq.ListKanjiComponentsResolved(ctx, k3.ID)
	if err != nil {
		t.Fatalf("ListKanjiComponentsResolved: %v", err)
	}
	if len(comps) != 2 {
		t.Fatalf("len(comps) = %d, want 2", len(comps))
	}
	if comps[0].ComponentKind != "radical" || comps[0].RadicalNameEn.String != "Person (side)" || comps[0].KanjiPrimaryMeaningEn != "" {
		t.Fatalf("unexpected radical component: %+v", comps[0])
	}
	if comps[1].ComponentKind != "kanji" || comps[1].KanjiCharacter.String != "木" || comps[1].KanjiPrimaryMeaningEn != "tree" || comps[1].KanjiPrimaryMeaningDe != "" {
		t.Fatalf("unexpected kanji component: %+v", comps[1])
	}

	// Verify cursor pagination across all 4 sort modes (page size 2 -> collects all 5 items in exact order without skips/dups).
	collectAll := func(sortBy string) []string {
		t.Helper()
		var got []string
		var cursorInt sql.NullInt64
		var cursorPub sql.NullString

		for {
			page, err := rq.ListKanji(ctx, sqlcgen.ListKanjiParams{
				SortBy:         sortBy,
				CursorInt:      cursorInt,
				CursorPublicID: cursorPub,
				Limit:          2,
			})
			if err != nil {
				t.Fatalf("ListKanji(sort=%s): %v", sortBy, err)
			}
			if len(page) == 0 {
				break
			}
			for _, row := range page {
				got = append(got, row.PublicID)
			}
			last := page[len(page)-1]
			cursorPub = sql.NullString{String: last.PublicID, Valid: true}
			switch sortBy {
			case "strokes":
				cursorInt = sql.NullInt64{Int64: last.StrokeCount, Valid: true}
			case "jlpt":
				cursorInt = last.JlptLevel
			case "frequency":
				cursorInt = last.FrequencyRank
			default:
				cursorInt = sql.NullInt64{}
			}
		}
		return got
	}

	wantOrder := map[string][]string{
		"id":        {"k_01", "k_02", "k_03", "k_04", "k_05"},
		"strokes":   {"k_01", "k_02", "k_05", "k_03", "k_04"},
		"jlpt":      {"k_01", "k_02", "k_05", "k_03", "k_04"}, // 5(k_01,k_02,k_05), 4(k_03), NULL(k_04)
		"frequency": {"k_01", "k_05", "k_02", "k_03", "k_04"}, // 2(k_01), 10(k_05), 20(k_02), NULL(k_03,k_04)
	}
	for sortBy, want := range wantOrder {
		got := collectAll(sortBy)
		if len(got) != len(want) {
			t.Fatalf("sort=%s got %v, want %v", sortBy, got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("sort=%s got %v, want %v", sortBy, got, want)
			}
		}
	}
}

func TestLexiconReaderPoolEnforcesQueryOnly(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	database, _ := openTestDB(t)
	rq := database.ReadQueries()

	if _, err := rq.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{
		PublicID: "shouldFail01",
		Kind:     "radical",
	}); err == nil {
		t.Fatal("ReadQueries().CreateLexiconEntry unexpectedly succeeded on query_only(1) reader pool")
	}

	if _, err := rq.TouchLexiconEntry(ctx, 1); err == nil {
		t.Fatal("ReadQueries().TouchLexiconEntry unexpectedly succeeded on query_only(1) reader pool")
	}
}

func TestListRadicalsQueryPlanUsesCoveringIndex(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	database, _ := openTestDB(t)

	const eqp = `
EXPLAIN QUERY PLAN
SELECT le.id, le.public_id
FROM radicals r
JOIN lexicon_entries le ON le.id = r.id AND le.kind = r.kind
LEFT JOIN lexicon_entries cle ON cle.id = r.canonical_radical_id
WHERE le.kind = 'radical'
  AND le.public_id > COALESCE(CAST(? AS TEXT), '')
ORDER BY le.public_id ASC
LIMIT 50;`

	rows, err := database.reader.QueryContext(ctx, eqp, nil)
	if err != nil {
		t.Fatalf("EXPLAIN QUERY PLAN: %v", err)
	}
	defer rows.Close()

	var details []string
	for rows.Next() {
		var id, parent, notused int
		var detail string
		if err := rows.Scan(&id, &parent, &notused, &detail); err != nil {
			t.Fatalf("scan eqp: %v", err)
		}
		details = append(details, detail)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("eqp rows.Err: %v", err)
	}

	joined := strings.Join(details, "\n")
	if !strings.Contains(joined, "idx_lexicon_entries_kind_public_id") {
		t.Fatalf("expected idx_lexicon_entries_kind_public_id in query plan, got:\n%s", joined)
	}
	if strings.Contains(joined, "TEMP B-TREE FOR ORDER BY") {
		t.Fatalf("unexpected TEMP B-TREE FOR ORDER BY in query plan:\n%s", joined)
	}
}
