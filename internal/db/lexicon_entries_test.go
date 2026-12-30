package db

import (
	"database/sql"
	"testing"

	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
)

func TestLexiconEntriesUnifiedQueries(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	database, _ := openTestDB(t)
	wq := database.WriteQueries()
	rq := database.ReadQueries()

	// Seed radicals: 1 stroke (with kangxi), 4 strokes (with kangxi), 4 strokes (no kangxi / no char)
	r1 := createRadicalFixture(t, wq, "rad_a_01", "one", sql.NullString{String: "一", Valid: true}, sql.NullInt64{Int64: 1, Valid: true}, sql.NullInt64{}, 1, "いち")
	if _, err := wq.UpsertRadicalTranslation(ctx, sqlcgen.UpsertRadicalTranslationParams{
		RadicalID: r1.ID,
		Locale:    "en",
		Name:      "One",
		Mnemonic:  mustRichDoc(t, "Single horizontal stroke"),
	}); err != nil {
		t.Fatalf("UpsertRadicalTranslation r1: %v", err)
	}
	if err := wq.InsertRadicalPosition(ctx, sqlcgen.InsertRadicalPositionParams{
		RadicalID: r1.ID,
		Position:  "standalone",
	}); err != nil {
		t.Fatalf("InsertRadicalPosition r1: %v", err)
	}

	r2 := createRadicalFixture(t, wq, "rad_b_04", "water", sql.NullString{String: "水", Valid: true}, sql.NullInt64{Int64: 85, Valid: true}, sql.NullInt64{}, 4, "みず")
	if _, err := wq.UpsertRadicalTranslation(ctx, sqlcgen.UpsertRadicalTranslationParams{
		RadicalID: r2.ID,
		Locale:    "en",
		Name:      "Water",
		Mnemonic:  mustRichDoc(t, "Flowing stream"),
	}); err != nil {
		t.Fatalf("UpsertRadicalTranslation r2: %v", err)
	}
	if err := wq.InsertRadicalPosition(ctx, sqlcgen.InsertRadicalPositionParams{
		RadicalID: r2.ID,
		Position:  "ashi",
	}); err != nil {
		t.Fatalf("InsertRadicalPosition r2: %v", err)
	}

	r3 := createRadicalFixture(t, wq, "rad_c_04", "water-variant", sql.NullString{}, sql.NullInt64{}, sql.NullInt64{Int64: r2.ID, Valid: true}, 4, "したみず")
	if _, err := wq.UpsertRadicalTranslation(ctx, sqlcgen.UpsertRadicalTranslationParams{
		RadicalID: r3.ID,
		Locale:    "en",
		Name:      "Water Variant",
		Mnemonic:  mustRichDoc(t, "Splash at bottom"),
	}); err != nil {
		t.Fatalf("UpsertRadicalTranslation r3: %v", err)
	}

	// Seed kanji: 1 stroke (freq 2), 4 strokes (freq 10), 4 strokes (no freq)
	k1 := createKanjiFixture(t, wq, "kan_a_01", "一", 1, sql.NullInt64{Int64: r1.ID, Valid: true}, sql.NullInt64{Int64: 5, Valid: true}, sql.NullInt64{Int64: 1, Valid: true}, sql.NullInt64{Int64: 2, Valid: true}, sql.NullString{String: "ideograph", Valid: true})
	if _, err := wq.InsertKanjiMeaning(ctx, sqlcgen.InsertKanjiMeaningParams{
		KanjiID: k1.ID, Locale: "en", Meaning: "one", IsPrimary: 1, SortOrder: 0,
	}); err != nil {
		t.Fatalf("InsertKanjiMeaning k1: %v", err)
	}
	if _, err := wq.InsertKanjiReading(ctx, sqlcgen.InsertKanjiReadingParams{
		KanjiID: k1.ID, ReadingType: "on", Reading: "イチ", Okurigana: "", IsPrimary: 1, IsJoyo: 1, SortOrder: 0,
	}); err != nil {
		t.Fatalf("InsertKanjiReading k1: %v", err)
	}

	k2 := createKanjiFixture(t, wq, "kan_b_04", "水", 4, sql.NullInt64{Int64: r2.ID, Valid: true}, sql.NullInt64{Int64: 5, Valid: true}, sql.NullInt64{Int64: 1, Valid: true}, sql.NullInt64{Int64: 10, Valid: true}, sql.NullString{String: "pictograph", Valid: true})
	if _, err := wq.InsertKanjiMeaning(ctx, sqlcgen.InsertKanjiMeaningParams{
		KanjiID: k2.ID, Locale: "en", Meaning: "water", IsPrimary: 1, SortOrder: 0,
	}); err != nil {
		t.Fatalf("InsertKanjiMeaning k2: %v", err)
	}
	if _, err := wq.InsertKanjiReading(ctx, sqlcgen.InsertKanjiReadingParams{
		KanjiID: k2.ID, ReadingType: "kun", Reading: "みず", Okurigana: "", IsPrimary: 1, IsJoyo: 1, SortOrder: 0,
	}); err != nil {
		t.Fatalf("InsertKanjiReading k2: %v", err)
	}

	k3 := createKanjiFixture(t, wq, "kan_c_04", "火", 4, sql.NullInt64{}, sql.NullInt64{Int64: 5, Valid: true}, sql.NullInt64{Int64: 1, Valid: true}, sql.NullInt64{}, sql.NullString{String: "pictograph", Valid: true})
	if _, err := wq.InsertKanjiMeaning(ctx, sqlcgen.InsertKanjiMeaningParams{
		KanjiID: k3.ID, Locale: "en", Meaning: "fire", IsPrimary: 1, SortOrder: 0,
	}); err != nil {
		t.Fatalf("InsertKanjiMeaning k3: %v", err)
	}

	// Populate FTS5 tables.
	if err := wq.InsertRadicalFTS(ctx, sqlcgen.InsertRadicalFTSParams{
		Rowid: r1.ID, Character: "一", Slug: "one", Names: "One", JapaneseName: "いち", JapaneseNameRomaji: "ichi", Mnemonics: "Single horizontal stroke",
	}); err != nil {
		t.Fatalf("InsertRadicalFTS r1: %v", err)
	}
	if err := wq.InsertRadicalFTS(ctx, sqlcgen.InsertRadicalFTSParams{
		Rowid: r2.ID, Character: "水", Slug: "water", Names: "Water", JapaneseName: "みず", JapaneseNameRomaji: "mizu", Mnemonics: "Flowing stream",
	}); err != nil {
		t.Fatalf("InsertRadicalFTS r2: %v", err)
	}
	if err := wq.InsertRadicalFTS(ctx, sqlcgen.InsertRadicalFTSParams{
		Rowid: r3.ID, Character: "", Slug: "water-variant", Names: "Water Variant", JapaneseName: "したみず", JapaneseNameRomaji: "shitamizu", Mnemonics: "Splash at bottom",
	}); err != nil {
		t.Fatalf("InsertRadicalFTS r3: %v", err)
	}
	if err := wq.InsertKanjiFTS(ctx, sqlcgen.InsertKanjiFTSParams{
		Rowid: k1.ID, Character: "一", MeaningsPrimary: "one", OnKana: "イチ", OnRomaji: "ichi",
	}); err != nil {
		t.Fatalf("InsertKanjiFTS k1: %v", err)
	}
	if err := wq.InsertKanjiFTS(ctx, sqlcgen.InsertKanjiFTSParams{
		Rowid: k2.ID, Character: "水", MeaningsPrimary: "water", KunKana: "みず", KunRomaji: "mizu",
	}); err != nil {
		t.Fatalf("InsertKanjiFTS k2: %v", err)
	}
	if err := wq.InsertKanjiFTS(ctx, sqlcgen.InsertKanjiFTSParams{
		Rowid: k3.ID, Character: "火", MeaningsPrimary: "fire",
	}); err != nil {
		t.Fatalf("InsertKanjiFTS k3: %v", err)
	}

	// 1. Non-FTS ListLexiconEntries sorted by strokes asc with cursor pagination.
	page1, err := rq.ListLexiconEntries(ctx, sqlcgen.ListLexiconEntriesParams{
		Limit:           3,
		SortBy:          "strokes",
		SortDir:         sql.NullString{String: "asc", Valid: true},
		IncludeKanji:    1,
		IncludeRadicals: 1,
	})
	if err != nil {
		t.Fatalf("ListLexiconEntries page 1: %v", err)
	}
	if len(page1) != 3 {
		t.Fatalf("page1 len = %d, want 3", len(page1))
	}
	if page1[0].PublicID != "rad_a_01" || page1[1].PublicID != "kan_a_01" || page1[2].PublicID != "kan_b_04" {
		t.Fatalf("unexpected page1 order: %+v", page1)
	}

	page2, err := rq.ListLexiconEntries(ctx, sqlcgen.ListLexiconEntriesParams{
		CursorPublicID:  sql.NullString{String: page1[2].PublicID, Valid: true},
		CursorStrokes:   sql.NullInt64{Int64: page1[2].StrokeCount, Valid: true},
		CursorRank:      page1[2].SortRank,
		Limit:           10,
		SortBy:          "strokes",
		SortDir:         sql.NullString{String: "asc", Valid: true},
		IncludeKanji:    1,
		IncludeRadicals: 1,
	})
	if err != nil {
		t.Fatalf("ListLexiconEntries page 2: %v", err)
	}
	if len(page2) != 3 {
		t.Fatalf("page2 len = %d, want 3", len(page2))
	}
	if page2[0].PublicID != "rad_b_04" || page2[1].PublicID != "kan_c_04" || page2[2].PublicID != "rad_c_04" {
		t.Fatalf("unexpected page2 order (NULLS LAST expected): %+v", page2)
	}

	// 2. CountLexiconRadicals with min/max strokes.
	radCount4, err := rq.CountLexiconRadicals(ctx, sqlcgen.CountLexiconRadicalsParams{
		MinStrokes: sql.NullInt64{Int64: 4, Valid: true},
		MaxStrokes: sql.NullInt64{Int64: 4, Valid: true},
	})
	if err != nil {
		t.Fatalf("CountLexiconRadicals: %v", err)
	}
	if radCount4 != 2 {
		t.Fatalf("radCount4 = %d, want 2", radCount4)
	}

	// 3. SearchLexiconEntries across both FTS tables.
	searchRows, err := rq.SearchLexiconEntries(ctx, sqlcgen.SearchLexiconEntriesParams{
		Limit:              10,
		SortBy:             "relevance",
		KanjiExactLower:    "water",
		KanjiPrefixLower:   "water",
		KanjiFtsQuery:      `"water"*`,
		RadicalExactLower:  "water",
		RadicalPrefixLower: "water",
		RadicalFtsQuery:    `"water"*`,
	})
	if err != nil {
		t.Fatalf("SearchLexiconEntries: %v", err)
	}
	if len(searchRows) != 3 {
		t.Fatalf("searchRows len = %d, want 3", len(searchRows))
	}
	if searchRows[0].PublicID != "kan_b_04" || searchRows[1].PublicID != "rad_b_04" || searchRows[2].PublicID != "rad_c_04" {
		t.Fatalf("unexpected search relevance order: %+v", searchRows)
	}

	// 4. Kanji-only and Radical-only search arms.
	kanjiOnly, err := rq.SearchLexiconEntriesKanjiOnly(ctx, sqlcgen.SearchLexiconEntriesKanjiOnlyParams{
		Limit:         10,
		SortBy:        "relevance",
		KanjiFtsQuery: `"water"*`,
	})
	if err != nil {
		t.Fatalf("SearchLexiconEntriesKanjiOnly: %v", err)
	}
	if len(kanjiOnly) != 1 || kanjiOnly[0].PublicID != "kan_b_04" {
		t.Fatalf("unexpected kanjiOnly result: %+v", kanjiOnly)
	}

	radOnly, err := rq.SearchLexiconEntriesRadicalOnly(ctx, sqlcgen.SearchLexiconEntriesRadicalOnlyParams{
		Limit:           10,
		SortBy:          "relevance",
		RadicalFtsQuery: `"water"*`,
	})
	if err != nil {
		t.Fatalf("SearchLexiconEntriesRadicalOnly: %v", err)
	}
	if len(radOnly) != 2 {
		t.Fatalf("radOnly len = %d, want 2", len(radOnly))
	}

	// 5. Batch hydration helpers.
	kRows, err := rq.ListKanjiByIDs(ctx, []int64{k1.ID, k2.ID})
	if err != nil {
		t.Fatalf("ListKanjiByIDs: %v", err)
	}
	if len(kRows) != 2 {
		t.Fatalf("ListKanjiByIDs len = %d, want 2", len(kRows))
	}
	rRows, err := rq.ListRadicalsByIDs(ctx, []int64{r1.ID, r2.ID})
	if err != nil {
		t.Fatalf("ListRadicalsByIDs: %v", err)
	}
	if len(rRows) != 2 {
		t.Fatalf("ListRadicalsByIDs len = %d, want 2", len(rRows))
	}

	// 6. Multi-page cursor pagination on SearchLexiconEntries (strokes desc, id desc),
	// SearchLexiconEntriesKanjiOnly, SearchLexiconEntriesRadicalOnly, and ReadTx.
	var pagedStrokeIDs []string
	var curID sql.NullString
	var curStrokes, curRank, curTier sql.NullInt64
	for {
		page, err := rq.SearchLexiconEntries(ctx, sqlcgen.SearchLexiconEntriesParams{
			CursorPublicID:  curID,
			CursorTier:      curTier,
			CursorRank:      curRank,
			CursorStrokes:   curStrokes,
			Limit:           1,
			SortBy:          "strokes",
			SortDir:         sql.NullString{String: "desc", Valid: true},
			KanjiFtsQuery:   `"water"*`,
			RadicalFtsQuery: `"water"*`,
		})
		if err != nil {
			t.Fatalf("SearchLexiconEntries strokes desc page: %v", err)
		}
		if len(page) == 0 {
			break
		}
		pagedStrokeIDs = append(pagedStrokeIDs, page[0].PublicID)
		curID = sql.NullString{String: page[0].PublicID, Valid: true}
		curStrokes = sql.NullInt64{Int64: page[0].StrokeCount, Valid: true}
		curRank = page[0].SortRank
	}
	wantStrokeIDs := []string{"kan_b_04", "rad_b_04", "rad_c_04"}
	if len(pagedStrokeIDs) != len(wantStrokeIDs) {
		t.Fatalf("strokes desc pages = %v, want %v", pagedStrokeIDs, wantStrokeIDs)
	}
	for i := range wantStrokeIDs {
		if pagedStrokeIDs[i] != wantStrokeIDs[i] {
			t.Fatalf("strokes desc pages = %v, want %v", pagedStrokeIDs, wantStrokeIDs)
		}
	}

	var pagedIDs []string
	curID = sql.NullString{}
	for {
		page, err := rq.SearchLexiconEntries(ctx, sqlcgen.SearchLexiconEntriesParams{
			CursorPublicID:  curID,
			Limit:           1,
			SortBy:          "id",
			SortDir:         sql.NullString{String: "desc", Valid: true},
			KanjiFtsQuery:   `"water"*`,
			RadicalFtsQuery: `"water"*`,
		})
		if err != nil {
			t.Fatalf("SearchLexiconEntries id desc page: %v", err)
		}
		if len(page) == 0 {
			break
		}
		pagedIDs = append(pagedIDs, page[0].PublicID)
		curID = sql.NullString{String: page[0].PublicID, Valid: true}
	}
	for i := 1; i < len(pagedIDs); i++ {
		if pagedIDs[i] >= pagedIDs[i-1] {
			t.Fatalf("id desc pages not strictly descending: %v", pagedIDs)
		}
	}
	if len(pagedIDs) != 3 {
		t.Fatalf("id desc pages = %v, want 3 items", pagedIDs)
	}

	radPage1, err := rq.SearchLexiconEntriesRadicalOnly(ctx, sqlcgen.SearchLexiconEntriesRadicalOnlyParams{
		Limit:           1,
		SortBy:          "relevance",
		RadicalFtsQuery: `"water"*`,
	})
	if err != nil || len(radPage1) != 1 {
		t.Fatalf("radOnly page 1 = (%v, %v)", radPage1, err)
	}
	radPage2, err := rq.SearchLexiconEntriesRadicalOnly(ctx, sqlcgen.SearchLexiconEntriesRadicalOnlyParams{
		CursorPublicID:  sql.NullString{String: radPage1[0].PublicID, Valid: true},
		CursorTier:      sql.NullInt64{Int64: radPage1[0].MatchTier, Valid: true},
		CursorStrokes:   sql.NullInt64{Int64: radPage1[0].StrokeCount, Valid: true},
		CursorRank:      radPage1[0].SortRank,
		Limit:           1,
		SortBy:          "relevance",
		RadicalFtsQuery: `"water"*`,
	})
	if err != nil || len(radPage2) != 1 || radPage2[0].PublicID == radPage1[0].PublicID {
		t.Fatalf("radOnly page 2 = (%v, %v), page 1 = %v", radPage2, err, radPage1[0].PublicID)
	}

	if err := database.ReadTx(ctx, func(txQ *sqlcgen.Queries) error {
		totalRad, txErr := txQ.CountLexiconRadicals(ctx, sqlcgen.CountLexiconRadicalsParams{})
		if txErr != nil {
			return txErr
		}
		if totalRad != 3 {
			t.Fatalf("ReadTx radical count = %d, want 3", totalRad)
		}
		return nil
	}); err != nil {
		t.Fatalf("ReadTx: %v", err)
	}
}
