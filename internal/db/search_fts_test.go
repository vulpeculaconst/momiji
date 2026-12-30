package db

import (
	"database/sql"
	"io/fs"
	"slices"
	"testing"

	"github.com/pressly/goose/v3"

	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
)

func TestFTSMigrationUpDown(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	database, _ := openTestDB(t)

	for _, tbl := range []string{"kanji_fts", "radicals_fts"} {
		var name string
		err := database.reader.QueryRowContext(ctx,
			`SELECT name FROM sqlite_master WHERE type = 'table' AND name = ?`, tbl,
		).Scan(&name)
		if err != nil {
			t.Fatalf("expected FTS5 table %q to exist: %v", tbl, err)
		}
	}

	subFS, err := fs.Sub(migrationsFS, "migrations")
	if err != nil {
		t.Fatalf("fs.Sub: %v", err)
	}
	provider, err := goose.NewProvider(goose.DialectSQLite3, database.writer, subFS)
	if err != nil {
		t.Fatalf("goose.NewProvider: %v", err)
	}

	if _, err := provider.DownTo(ctx, 6); err != nil {
		t.Fatalf("goose DownTo(6): %v", err)
	}
	for _, tbl := range []string{"kanji_fts", "radicals_fts"} {
		var name string
		err := database.reader.QueryRowContext(ctx,
			`SELECT name FROM sqlite_master WHERE type = 'table' AND name = ?`, tbl,
		).Scan(&name)
		if err != sql.ErrNoRows {
			t.Fatalf("expected FTS5 table %q to be dropped after DownTo(6), got err=%v", tbl, err)
		}
	}

	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("goose Up: %v", err)
	}
	for _, tbl := range []string{"kanji_fts", "radicals_fts"} {
		var name string
		err := database.reader.QueryRowContext(ctx,
			`SELECT name FROM sqlite_master WHERE type = 'table' AND name = ?`, tbl,
		).Scan(&name)
		if err != nil {
			t.Fatalf("expected FTS5 table %q to be recreated after Up: %v", tbl, err)
		}
	}
}

func TestFTSInsertDeleteReindexAndReaderIsolation(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	database, _ := openTestDB(t)
	wq := database.WriteQueries()
	rq := database.ReadQueries()

	rad := createRadicalFixture(t, wq, "rad001", "water", sql.NullString{String: "水", Valid: true}, sql.NullInt64{Int64: 85, Valid: true}, sql.NullInt64{}, 4, "みず")
	k := createKanjiFixture(t, wq, "kan001", "水", 4, sql.NullInt64{Int64: rad.ID, Valid: true}, sql.NullInt64{Int64: 5, Valid: true}, sql.NullInt64{Int64: 1, Valid: true}, sql.NullInt64{Int64: 10, Valid: true}, sql.NullString{String: "pictograph", Valid: true})

	if err := database.WriteTx(ctx, func(txQ *sqlcgen.Queries) error {
		if err := txQ.InsertKanjiFTS(ctx, sqlcgen.InsertKanjiFTSParams{
			Rowid:           k.ID,
			Character:       "水",
			MeaningsPrimary: "water",
			OnKana:          "スイ",
			OnRomaji:        "sui",
			KunKana:         "みず",
			KunRomaji:       "mizu",
			Mnemonics:       "Flowing river stream",
			Tags:            "nature element",
		}); err != nil {
			return err
		}
		return txQ.InsertRadicalFTS(ctx, sqlcgen.InsertRadicalFTSParams{
			Rowid:              rad.ID,
			Character:          "水",
			Slug:               "water",
			Names:              "water",
			JapaneseName:       "みず",
			JapaneseNameRomaji: "mizu",
			Mnemonics:          "Flowing water",
			Tags:               "element",
		})
	}); err != nil {
		t.Fatalf("WriteTx insert FTS: %v", err)
	}

	kCount, err := rq.CountKanjiFTS(ctx)
	if err != nil || kCount != 1 {
		t.Fatalf("CountKanjiFTS = (%d, %v), want (1, nil)", kCount, err)
	}
	rCount, err := rq.CountRadicalsFTS(ctx)
	if err != nil || rCount != 1 {
		t.Fatalf("CountRadicalsFTS = (%d, %v), want (1, nil)", rCount, err)
	}

	// Verify reader pool enforces query_only = 1 (writes on rq must fail).
	if _, err := rq.DeleteKanjiFTS(ctx, k.ID); err == nil {
		t.Fatal("expected DeleteKanjiFTS on reader pool to fail due to query_only = 1")
	}

	// Reindex via Delete + Insert inside WriteTx.
	if err := database.WriteTx(ctx, func(txQ *sqlcgen.Queries) error {
		deleted, err := txQ.DeleteKanjiFTS(ctx, k.ID)
		if err != nil {
			return err
		}
		if deleted != 1 {
			t.Fatalf("DeleteKanjiFTS deleted = %d, want 1", deleted)
		}
		if err := txQ.InsertKanjiFTS(ctx, sqlcgen.InsertKanjiFTSParams{
			Rowid:           k.ID,
			Character:       "水",
			MeaningsPrimary: "liquid",
			OnKana:          "スイ",
			OnRomaji:        "sui",
			KunKana:         "みず",
			KunRomaji:       "mizu",
			Mnemonics:       "Cool ocean wave",
		}); err != nil {
			return err
		}
		deleted, err = txQ.DeleteRadicalFTS(ctx, rad.ID)
		if err != nil {
			return err
		}
		if deleted != 1 {
			t.Fatalf("DeleteRadicalFTS deleted = %d, want 1", deleted)
		}
		return nil
	}); err != nil {
		t.Fatalf("WriteTx reindex/delete FTS: %v", err)
	}

	oldHits, err := rq.CountSearchKanji(ctx, sqlcgen.CountSearchKanjiParams{FtsQuery: `"water"`})
	if err != nil || oldHits != 0 {
		t.Fatalf("CountSearchKanji(old term) = (%d, %v), want (0, nil)", oldHits, err)
	}
	newHits, err := rq.CountSearchKanji(ctx, sqlcgen.CountSearchKanjiParams{FtsQuery: `"liquid"`})
	if err != nil || newHits != 1 {
		t.Fatalf("CountSearchKanji(new term) = (%d, %v), want (1, nil)", newHits, err)
	}
	colHits, err := rq.CountSearchKanji(ctx, sqlcgen.CountSearchKanjiParams{FtsQuery: `meanings_primary : "liquid"`})
	if err != nil || colHits != 1 {
		t.Fatalf("CountSearchKanji(column-scoped) = (%d, %v), want (1, nil)", colHits, err)
	}
	// Verify unicode61 remove_diacritics 2 folds accented Latin characters (e.g. ö/ō).
	kDiacritic := createKanjiFixture(t, wq, "kan_dia", "大", 3, sql.NullInt64{}, sql.NullInt64{}, sql.NullInt64{}, sql.NullInt64{}, sql.NullString{})
	if err := wq.InsertKanjiFTS(ctx, sqlcgen.InsertKanjiFTSParams{
		Rowid:           kDiacritic.ID,
		Character:       "大",
		MeaningsPrimary: "Strömung",
		OnRomaji:        "ōkii",
	}); err != nil {
		t.Fatalf("InsertKanjiFTS(diacritic): %v", err)
	}
	for _, q := range []string{`"stromung"`, `"strömung"`, `"okii"`, `"ōkii"`} {
		hits, err := rq.CountSearchKanji(ctx, sqlcgen.CountSearchKanjiParams{FtsQuery: q})
		if err != nil || hits != 1 {
			t.Fatalf("CountSearchKanji(%s) = (%d, %v), want 1", q, hits, err)
		}
	}

	// Deleting a missing FTS row returns 0 rows affected cleanly.
	missingDel, err := wq.DeleteKanjiFTS(ctx, 999999)
	if err != nil || missingDel != 0 {
		t.Fatalf("DeleteKanjiFTS(missing) = (%d, %v), want (0, nil)", missingDel, err)
	}
	rCount, err = rq.CountRadicalsFTS(ctx)
	if err != nil || rCount != 0 {
		t.Fatalf("CountRadicalsFTS after delete = (%d, %v), want (0, nil)", rCount, err)
	}
}

func TestSearchFTSSliceHydrationHelpers(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	database, _ := openTestDB(t)
	wq := database.WriteQueries()
	rq := database.ReadQueries()

	r1 := createRadicalFixture(t, wq, "rad_a", "sun", sql.NullString{String: "日", Valid: true}, sql.NullInt64{Int64: 72, Valid: true}, sql.NullInt64{}, 4, "にち")
	r2 := createRadicalFixture(t, wq, "rad_b", "moon", sql.NullString{String: "月", Valid: true}, sql.NullInt64{Int64: 74, Valid: true}, sql.NullInt64{}, 4, "つき")

	k1 := createKanjiFixture(t, wq, "kan_a", "日", 4, sql.NullInt64{Int64: r1.ID, Valid: true}, sql.NullInt64{Int64: 5, Valid: true}, sql.NullInt64{Int64: 1, Valid: true}, sql.NullInt64{Int64: 1, Valid: true}, sql.NullString{String: "pictograph", Valid: true})
	k2 := createKanjiFixture(t, wq, "kan_b", "月", 4, sql.NullInt64{Int64: r2.ID, Valid: true}, sql.NullInt64{Int64: 5, Valid: true}, sql.NullInt64{Int64: 1, Valid: true}, sql.NullInt64{Int64: 2, Valid: true}, sql.NullString{String: "pictograph", Valid: true})

	if _, err := wq.UpsertKanjiTranslation(ctx, sqlcgen.UpsertKanjiTranslationParams{
		KanjiID:         k1.ID,
		Locale:          "en",
		MeaningMnemonic: mustRichDoc(t, "Bright sun"),
		ReadingMnemonic: mustRichDoc(t, "Nichi"),
		EtymologyNote:   mustRichDoc(t, "Solar disk"),
	}); err != nil {
		t.Fatalf("UpsertKanjiTranslation: %v", err)
	}

	allKanjiIDs, err := rq.ListAllKanjiIDs(ctx)
	if err != nil {
		t.Fatalf("ListAllKanjiIDs: %v", err)
	}
	if !slices.Equal(allKanjiIDs, []int64{k1.ID, k2.ID}) {
		t.Fatalf("ListAllKanjiIDs = %v, want [%d %d]", allKanjiIDs, k1.ID, k2.ID)
	}

	allRadicalIDs, err := rq.ListAllRadicalIDs(ctx)
	if err != nil {
		t.Fatalf("ListAllRadicalIDs: %v", err)
	}
	if !slices.Equal(allRadicalIDs, []int64{r1.ID, r2.ID}) {
		t.Fatalf("ListAllRadicalIDs = %v, want [%d %d]", allRadicalIDs, r1.ID, r2.ID)
	}

	kCores, err := rq.ListKanjiCoreByIDs(ctx, allKanjiIDs)
	if err != nil || len(kCores) != 2 || kCores[0].Character != "日" || kCores[1].Character != "月" {
		t.Fatalf("ListKanjiCoreByIDs = (%+v, %v)", kCores, err)
	}

	kTrans, err := rq.ListKanjiTranslationsByKanjiIDs(ctx, allKanjiIDs)
	if err != nil || len(kTrans) != 1 || kTrans[0].EtymologyNote != mustRichDoc(t, "Solar disk") {
		t.Fatalf("ListKanjiTranslationsByKanjiIDs = (%+v, %v)", kTrans, err)
	}

	rCores, err := rq.ListRadicalsCoreByIDs(ctx, allRadicalIDs)
	if err != nil || len(rCores) != 2 || rCores[0].Slug != "sun" || rCores[1].Slug != "moon" {
		t.Fatalf("ListRadicalsCoreByIDs = (%+v, %v)", rCores, err)
	}

	// Empty slice returns empty slice cleanly.
	emptyCores, err := rq.ListKanjiCoreByIDs(ctx, nil)
	if err != nil || len(emptyCores) != 0 {
		t.Fatalf("ListKanjiCoreByIDs(nil) = (%v, %v), want empty", emptyCores, err)
	}
}

func TestSearchKanjiTiersFiltersAndPagination(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	database, _ := openTestDB(t)
	wq := database.WriteQueries()
	rq := database.ReadQueries()

	radCanon := createRadicalFixture(t, wq, "rad_water", "water", sql.NullString{String: "水", Valid: true}, sql.NullInt64{Int64: 85, Valid: true}, sql.NullInt64{}, 4, "みず")
	radVar := createRadicalFixture(t, wq, "rad_sanzui", "water-left", sql.NullString{String: "氵", Valid: true}, sql.NullInt64{}, sql.NullInt64{Int64: radCanon.ID, Valid: true}, 3, "さんずい")

	// Seed 6 kanji that all match FTS5 query `"water"*` via various fields & tiers:
	// kExactChar (tier 0 on "水", also primary meaning "Water")
	// kTier1Mean (tier 1 on primary meaning "Water", freq 50)
	// kTier1Read (tier 1 on primary kun "やすむ" with okurigana "む", freq NULL)
	// kTier2Sec  (tier 2 on secondary meaning "water", freq 10)
	// kTier3Pref (tier 3 on prefix meaning "waterfall" + nanori reading, freq 20)
	// kTier4FTS  (tier 4 FTS-only via mnemonic "water", freq NULL)
	kExactChar := createKanjiFixture(t, wq, "kan01", "水", 4, sql.NullInt64{Int64: radCanon.ID, Valid: true}, sql.NullInt64{Int64: 5, Valid: true}, sql.NullInt64{Int64: 1, Valid: true}, sql.NullInt64{Int64: 19, Valid: true}, sql.NullString{String: "pictograph", Valid: true})
	kTier1Mean := createKanjiFixture(t, wq, "kan02", "泉", 9, sql.NullInt64{Int64: radCanon.ID, Valid: true}, sql.NullInt64{Int64: 2, Valid: true}, sql.NullInt64{Int64: 6, Valid: true}, sql.NullInt64{Int64: 50, Valid: true}, sql.NullString{String: "compound_ideograph", Valid: true})
	kTier1Read := createKanjiFixture(t, wq, "kan03", "休", 6, sql.NullInt64{}, sql.NullInt64{Int64: 5, Valid: true}, sql.NullInt64{Int64: 1, Valid: true}, sql.NullInt64{}, sql.NullString{String: "compound_ideograph", Valid: true})
	kTier2Sec := createKanjiFixture(t, wq, "kan04", "河", 8, sql.NullInt64{Int64: radVar.ID, Valid: true}, sql.NullInt64{Int64: 4, Valid: true}, sql.NullInt64{Int64: 5, Valid: true}, sql.NullInt64{Int64: 10, Valid: true}, sql.NullString{String: "phono_semantic", Valid: true})
	kTier3Pref := createKanjiFixture(t, wq, "kan05", "滝", 13, sql.NullInt64{Int64: radVar.ID, Valid: true}, sql.NullInt64{Int64: 1, Valid: true}, sql.NullInt64{Int64: 8, Valid: true}, sql.NullInt64{Int64: 20, Valid: true}, sql.NullString{String: "phono_semantic", Valid: true})
	kTier4FTS := createKanjiFixture(t, wq, "kan06", "泳", 8, sql.NullInt64{Int64: radVar.ID, Valid: true}, sql.NullInt64{Int64: 3, Valid: true}, sql.NullInt64{Int64: 3, Valid: true}, sql.NullInt64{}, sql.NullString{String: "phono_semantic", Valid: true})

	// Meanings
	mustInsertMeaning(t, wq, kExactChar.ID, "en", "Water", 1, 0)
	mustInsertMeaning(t, wq, kTier1Mean.ID, "en", "Water", 1, 0)
	mustInsertMeaning(t, wq, kTier2Sec.ID, "en", "River", 1, 0)
	mustInsertMeaning(t, wq, kTier2Sec.ID, "en", "water", 0, 1)
	mustInsertMeaning(t, wq, kTier3Pref.ID, "en", "Waterfall", 1, 0)
	mustInsertMeaning(t, wq, kTier4FTS.ID, "en", "Swim", 1, 0)

	// Readings
	mustInsertReading(t, wq, kExactChar.ID, "on", "スイ", "", 1, 1, 0)
	mustInsertReading(t, wq, kExactChar.ID, "kun", "みず", "", 1, 1, 0)
	mustInsertReading(t, wq, kTier1Read.ID, "kun", "やす", "む", 1, 1, 0)
	mustInsertReading(t, wq, kTier2Sec.ID, "on", "スイ", "", 0, 0, 1)
	mustInsertReading(t, wq, kTier3Pref.ID, "nanori", "たき", "", 0, 0, 0)
	mustInsertReading(t, wq, kTier4FTS.ID, "on", "エイ", "", 1, 1, 0)

	// Component + phonetic + tags for attribute filter testing
	if err := wq.InsertKanjiComponent(ctx, sqlcgen.InsertKanjiComponentParams{
		KanjiID:     kTier2Sec.ID,
		ComponentID: radVar.ID,
		Role:        "semantic",
		SortOrder:   0,
	}); err != nil {
		t.Fatalf("InsertKanjiComponent: %v", err)
	}
	if err := wq.InsertKanjiComponent(ctx, sqlcgen.InsertKanjiComponentParams{
		KanjiID:     kTier2Sec.ID,
		ComponentID: kExactChar.ID,
		Role:        "phonetic",
		SortOrder:   1,
	}); err != nil {
		t.Fatalf("InsertKanjiComponent(phonetic): %v", err)
	}
	if err := wq.InsertEntryTag(ctx, sqlcgen.InsertEntryTagParams{
		EntryID: kTier2Sec.ID,
		Key:     "theme",
		Value:   "nature",
	}); err != nil {
		t.Fatalf("InsertEntryTag: %v", err)
	}

	// Populate FTS5 index
	ftsEntries := []sqlcgen.InsertKanjiFTSParams{
		{Rowid: kExactChar.ID, Character: "水", MeaningsPrimary: "Water", OnKana: "スイ", OnRomaji: "sui", KunKana: "みず", KunRomaji: "mizu"},
		{Rowid: kTier1Mean.ID, Character: "泉", MeaningsPrimary: "Water", Mnemonics: "Spring water"},
		{Rowid: kTier1Read.ID, Character: "休", MeaningsPrimary: "Rest", KunKana: "やすむ やす", KunRomaji: "yasumu yasu", Mnemonics: "Rest by water"},
		{Rowid: kTier2Sec.ID, Character: "河", MeaningsPrimary: "River", MeaningsSecondary: "water", OnKana: "スイ", OnRomaji: "sui"},
		{Rowid: kTier3Pref.ID, Character: "滝", MeaningsPrimary: "Waterfall", NanoriKana: "たき", NanoriRomaji: "taki"},
		{Rowid: kTier4FTS.ID, Character: "泳", MeaningsPrimary: "Swim", OnKana: "エイ", OnRomaji: "ei", Mnemonics: "Swimming in water"},
	}
	for _, entry := range ftsEntries {
		if err := wq.InsertKanjiFTS(ctx, entry); err != nil {
			t.Fatalf("InsertKanjiFTS(%d): %v", entry.Rowid, err)
		}
	}

	// 1. Test match_tier values for "water" query across all 5 tiers:
	// Using ExactText="水" hits Tier 0 on 水; ExactLower="water" hits Tier 1 on 泉, Tier 2 on 河;
	// PrefixLower="water" hits Tier 3 on 滝 ("Waterfall"); 休 and 泳 fall to Tier 4.
	rows, err := rq.SearchKanji(ctx, sqlcgen.SearchKanjiParams{
		Limit:       20,
		SortBy:      "relevance",
		ExactText:   "水",
		ExactLower:  "water",
		PrefixLower: "water",
		FtsQuery:    `"water"*`,
	})
	if err != nil {
		t.Fatalf("SearchKanji(water): %v", err)
	}
	if len(rows) != 6 {
		t.Fatalf("SearchKanji(water) len = %d, want 6", len(rows))
	}
	gotOrder := make([]string, len(rows))
	gotTiers := make([]int64, len(rows))
	for i, r := range rows {
		gotOrder[i] = r.PublicID
		gotTiers[i] = r.MatchTier
	}
	// Expected relevance order:
	// Tier 0: kan01 (水)
	// Tier 1: kan02 (泉, primary "Water")
	// Tier 2: kan04 (河, secondary "water")
	// Tier 3: kan05 (滝, prefix "Waterfall")
	// Tier 4 (both freq NULL, tie-broken by public_id ASC): kan03 (休), kan06 (泳)
	wantOrder := []string{"kan01", "kan02", "kan04", "kan05", "kan03", "kan06"}
	wantTiers := []int64{0, 1, 2, 3, 4, 4}
	if !slices.Equal(gotOrder, wantOrder) || !slices.Equal(gotTiers, wantTiers) {
		t.Fatalf("SearchKanji(water) got order=%v tiers=%v, want order=%v tiers=%v", gotOrder, gotTiers, wantOrder, wantTiers)
	}

	// 2. Test primary/secondary/nanori/prefix kana reading tiers:
	// Querying "yasumu" -> ExactKunKana="やすむ", PrefixKunKana="やすむ": 休 has reading="やす", okurigana="む" -> Tier 1!
	kanaRows, err := rq.SearchKanji(ctx, sqlcgen.SearchKanjiParams{
		Limit:         10,
		SortBy:        "relevance",
		ExactKunKana:  "やすむ",
		PrefixKunKana: "やすむ",
		FtsQuery:      `"yasumu"*`,
	})
	if err != nil || len(kanaRows) != 1 || kanaRows[0].PublicID != "kan03" || kanaRows[0].MatchTier != 1 {
		t.Fatalf("SearchKanji(yasumu) = (%+v, %v), want kan03 at tier 1", kanaRows, err)
	}

	// Querying "スイ" -> ExactOnKana="スイ": 水 (primary on) = Tier 1, 河 (non-primary on) = Tier 2.
	onRows, err := rq.SearchKanji(ctx, sqlcgen.SearchKanjiParams{
		Limit:       10,
		SortBy:      "relevance",
		ExactOnKana: "スイ",
		FtsQuery:    `"sui"*`,
	})
	if err != nil || len(onRows) != 2 {
		t.Fatalf("SearchKanji(sui) = (%d rows, %v), want 2", len(onRows), err)
	}
	if onRows[0].PublicID != "kan01" || onRows[0].MatchTier != 1 || onRows[1].PublicID != "kan04" || onRows[1].MatchTier != 2 {
		t.Fatalf("SearchKanji(sui) = [(%s, %d), (%s, %d)], want [(kan01, 1), (kan04, 2)]",
			onRows[0].PublicID, onRows[0].MatchTier, onRows[1].PublicID, onRows[1].MatchTier)
	}

	// Querying "たき" -> ExactKunKana="たき": 滝 has nanori reading "たき" -> Tier 3!
	nanoriRows, err := rq.SearchKanji(ctx, sqlcgen.SearchKanjiParams{
		Limit:        10,
		SortBy:       "relevance",
		ExactKunKana: "たき",
		FtsQuery:     `"taki"*`,
	})
	if err != nil || len(nanoriRows) != 1 || nanoriRows[0].PublicID != "kan05" || nanoriRows[0].MatchTier != 3 {
		t.Fatalf("SearchKanji(taki nanori) = (%+v, %v), want kan05 at tier 3", nanoriRows, err)
	}

	// 3. Test multi-page cursor pagination across all 5 sort modes.
	total, err := rq.CountSearchKanji(ctx, sqlcgen.CountSearchKanjiParams{
		FtsQuery: `"water"*`,
	})
	if err != nil || total != 6 {
		t.Fatalf("CountSearchKanji = (%d, %v), want 6", total, err)
	}

	for _, sortBy := range []string{"relevance", "frequency", "strokes", "jlpt", "id"} {
		fullRows, err := rq.SearchKanji(ctx, sqlcgen.SearchKanjiParams{
			Limit:       20,
			SortBy:      sortBy,
			ExactText:   "水",
			ExactLower:  "water",
			PrefixLower: "water",
			FtsQuery:    `"water"*`,
		})
		if err != nil {
			t.Fatalf("SearchKanji(full, %s): %v", sortBy, err)
		}
		var paged []string
		var cursorPub sql.NullString
		var cursorTier, cursorInt sql.NullInt64
		for pageNum := 0; ; pageNum++ {
			if pageNum > 10 {
				t.Fatalf("SearchKanji(%s) pagination looped", sortBy)
			}
			page, err := rq.SearchKanji(ctx, sqlcgen.SearchKanjiParams{
				CursorPublicID: cursorPub,
				CursorTier:     cursorTier,
				CursorInt:      cursorInt,
				Limit:          2,
				SortBy:         sortBy,
				ExactText:      "水",
				ExactLower:     "water",
				PrefixLower:    "water",
				FtsQuery:       `"water"*`,
			})
			if err != nil {
				t.Fatalf("SearchKanji(page %d, %s): %v", pageNum, sortBy, err)
			}
			for _, r := range page {
				paged = append(paged, r.PublicID)
			}
			if len(page) < 2 {
				break
			}
			last := page[len(page)-1]
			cursorPub = sql.NullString{String: last.PublicID, Valid: true}
			cursorTier = sql.NullInt64{Int64: last.MatchTier, Valid: true}
			switch sortBy {
			case "relevance", "frequency":
				cursorInt = last.FrequencyRank
			case "strokes":
				cursorInt = sql.NullInt64{Int64: last.StrokeCount, Valid: true}
			case "jlpt":
				cursorInt = last.JlptLevel
			case "id":
				cursorInt = sql.NullInt64{}
			}
		}
		want := make([]string, len(fullRows))
		for i, r := range fullRows {
			want[i] = r.PublicID
		}
		if !slices.Equal(paged, want) {
			t.Fatalf("SearchKanji(%s) paginated = %v, want %v", sortBy, paged, want)
		}
	}

	// 4. Test attribute filters on SearchKanji and CountSearchKanji.
	filteredCount, err := rq.CountSearchKanji(ctx, sqlcgen.CountSearchKanjiParams{
		FtsQuery:        `"water"*`,
		RadicalID:       sql.NullInt64{Int64: radCanon.ID, Valid: true}, // matches canonical AND variant radicals
		ComponentID:     sql.NullInt64{Int64: radVar.ID, Valid: true},
		PhoneticID:      sql.NullInt64{Int64: kExactChar.ID, Valid: true},
		JlptMask:        sql.NullInt64{Int64: 1 << (4 - 1), Valid: true},
		JoyoGrade:       sql.NullInt64{Int64: 5, Valid: true},
		MinStrokes:      sql.NullInt64{Int64: 8, Valid: true},
		MaxStrokes:      sql.NullInt64{Int64: 8, Valid: true},
		CompositionType: sql.NullString{String: "phono_semantic", Valid: true},
		TagKey:          sql.NullString{String: "theme", Valid: true},
		TagValue:        sql.NullString{String: "nature", Valid: true},
	})
	if err != nil || filteredCount != 1 {
		t.Fatalf("CountSearchKanji(filtered) = (%d, %v), want 1", filteredCount, err)
	}
	filteredRows, err := rq.SearchKanji(ctx, sqlcgen.SearchKanjiParams{
		Limit:           10,
		SortBy:          "relevance",
		FtsQuery:        `"water"*`,
		RadicalID:       sql.NullInt64{Int64: radCanon.ID, Valid: true},
		ComponentID:     sql.NullInt64{Int64: radVar.ID, Valid: true},
		PhoneticID:      sql.NullInt64{Int64: kExactChar.ID, Valid: true},
		JlptMask:        sql.NullInt64{Int64: 1 << (4 - 1), Valid: true},
		JoyoGrade:       sql.NullInt64{Int64: 5, Valid: true},
		MinStrokes:      sql.NullInt64{Int64: 8, Valid: true},
		MaxStrokes:      sql.NullInt64{Int64: 8, Valid: true},
		CompositionType: sql.NullString{String: "phono_semantic", Valid: true},
		TagKey:          sql.NullString{String: "theme", Valid: true},
		TagValue:        sql.NullString{String: "nature", Valid: true},
	})
	if err != nil || len(filteredRows) != 1 || filteredRows[0].PublicID != "kan04" {
		t.Fatalf("SearchKanji(filtered) = (%+v, %v), want kan04", filteredRows, err)
	}
}

func TestListRadicalsSortedAndSearchRadicals(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	database, _ := openTestDB(t)
	wq := database.WriteQueries()
	rq := database.ReadQueries()

	// Seed 5 radicals covering:
	// - non-null kangxi_number (85, 9) and NULL kangxi_number variants
	// - NULL character (radNoChar) vs non-null character
	// - tie-breaking on stroke_count and public_id
	rWater := createRadicalFixture(t, wq, "rad01", "water", sql.NullString{String: "水", Valid: true}, sql.NullInt64{Int64: 85, Valid: true}, sql.NullInt64{}, 4, "みず")
	rPerson := createRadicalFixture(t, wq, "rad02", "person", sql.NullString{String: "人", Valid: true}, sql.NullInt64{Int64: 9, Valid: true}, sql.NullInt64{}, 2, "ひと")
	rSanzui := createRadicalFixture(t, wq, "rad03", "water-left", sql.NullString{String: "氵", Valid: true}, sql.NullInt64{}, sql.NullInt64{Int64: rWater.ID, Valid: true}, 3, "さんずい")
	rWaterAlt := createRadicalFixture(t, wq, "rad04", "water-bottom", sql.NullString{String: "氺", Valid: true}, sql.NullInt64{}, sql.NullInt64{Int64: rWater.ID, Valid: true}, 5, "したみず")
	rNoChar := createRadicalFixture(t, wq, "rad05", "water-flow", sql.NullString{}, sql.NullInt64{}, sql.NullInt64{Int64: rWater.ID, Valid: true}, 3, "みずながれ")

	mustUpsertRadicalTranslation(t, wq, rWater.ID, "en", "Water", "Liquid water")
	mustUpsertRadicalTranslation(t, wq, rPerson.ID, "en", "Person", "Standing person")
	mustUpsertRadicalTranslation(t, wq, rSanzui.ID, "en", "Water Left", "Three drops of water")
	mustUpsertRadicalTranslation(t, wq, rWaterAlt.ID, "en", "Water Bottom", "Lower water")
	mustUpsertRadicalTranslation(t, wq, rNoChar.ID, "en", "Stream", "Flowing water stream")

	if err := wq.InsertRadicalPosition(ctx, sqlcgen.InsertRadicalPositionParams{RadicalID: rSanzui.ID, Position: "hen"}); err != nil {
		t.Fatalf("InsertRadicalPosition: %v", err)
	}
	if err := wq.InsertEntryTag(ctx, sqlcgen.InsertEntryTagParams{EntryID: rSanzui.ID, Key: "origin", Value: "kanji"}); err != nil {
		t.Fatalf("InsertEntryTag: %v", err)
	}

	// Test ListRadicalsSorted across ('kangxi', 'strokes', 'id') with 2-item pagination.
	expectedSorted := map[string][]string{
		"kangxi":  {"rad02", "rad01", "rad03", "rad05", "rad04"}, // kangxi 9, 85, then NULLs by strokes (3, 3, 5) then public_id
		"strokes": {"rad02", "rad03", "rad05", "rad01", "rad04"}, // 2, 3, 3, 4, 5
		"id":      {"rad01", "rad02", "rad03", "rad04", "rad05"},
	}
	for sortBy, want := range expectedSorted {
		var got []string
		var cursorPub sql.NullString
		var cursorInt, cursorInt2 sql.NullInt64
		for pageNum := 0; ; pageNum++ {
			if pageNum > 10 {
				t.Fatalf("ListRadicalsSorted(%s) pagination looped", sortBy)
			}
			page, err := rq.ListRadicalsSorted(ctx, sqlcgen.ListRadicalsSortedParams{
				CursorPublicID: cursorPub,
				CursorInt:      cursorInt,
				CursorInt2:     cursorInt2,
				Limit:          2,
				SortBy:         sortBy,
			})
			if err != nil {
				t.Fatalf("ListRadicalsSorted(%s): %v", sortBy, err)
			}
			for _, row := range page {
				got = append(got, row.PublicID)
			}
			if len(page) < 2 {
				break
			}
			last := page[len(page)-1]
			cursorPub = sql.NullString{String: last.PublicID, Valid: true}
			switch sortBy {
			case "kangxi":
				cursorInt = last.KangxiNumber
				cursorInt2 = sql.NullInt64{Int64: last.StrokeCount, Valid: true}
			case "strokes":
				cursorInt = sql.NullInt64{Int64: last.StrokeCount, Valid: true}
				cursorInt2 = sql.NullInt64{}
			case "id":
				cursorInt = sql.NullInt64{}
				cursorInt2 = sql.NullInt64{}
			}
		}
		if !slices.Equal(got, want) {
			t.Fatalf("ListRadicalsSorted(%s) = %v, want %v", sortBy, got, want)
		}
	}

	// Populate radicals_fts
	radFTS := []sqlcgen.InsertRadicalFTSParams{
		{Rowid: rWater.ID, Character: "水", Slug: "water", Names: "Water", JapaneseName: "みず", JapaneseNameRomaji: "mizu", Mnemonics: "Liquid water"},
		{Rowid: rPerson.ID, Character: "人", Slug: "person", Names: "Person", JapaneseName: "ひと", JapaneseNameRomaji: "hito", Mnemonics: "Standing person"},
		{Rowid: rSanzui.ID, Character: "氵", Slug: "water-left", Names: "Water Left", JapaneseName: "さんずい", JapaneseNameRomaji: "sanzui", Mnemonics: "Three drops of water"},
		{Rowid: rWaterAlt.ID, Character: "氺", Slug: "water-bottom", Names: "Water Bottom", JapaneseName: "したみず", JapaneseNameRomaji: "shitamizu", Mnemonics: "Lower water"},
		{Rowid: rNoChar.ID, Character: "", Slug: "water-flow", Names: "Stream", JapaneseName: "みずながれ", JapaneseNameRomaji: "mizunagare", Mnemonics: "Flowing water stream"},
	}
	for _, entry := range radFTS {
		if err := wq.InsertRadicalFTS(ctx, entry); err != nil {
			t.Fatalf("InsertRadicalFTS(%d): %v", entry.Rowid, err)
		}
	}

	// Test SearchRadicals match_tier 0..3 and multi-page pagination:
	// ExactText="水" -> rad01 (Tier 0)
	// ExactLower="water" -> rad01 (also tier 0), nothing else exact -> none at tier 1
	// PrefixLower="water" -> rad03 (water-left / Water Left), rad04 (water-bottom / Water Bottom), rad05 (water-flow) -> Tier 2
	// Or let's also test Tier 1 + Tier 3 by searching "water" with ExactText="氵" so:
	// - rad03 (氵) = Tier 0
	// - rad01 (water / Water) = Tier 1
	// - rad04 (water-bottom), rad05 (water-flow) = Tier 2
	// And add a Tier 3 (FTS-only) radical:
	rTier3 := createRadicalFixture(t, wq, "rad06", "rain", sql.NullString{String: "雨", Valid: true}, sql.NullInt64{Int64: 173, Valid: true}, sql.NullInt64{}, 8, "あめ")
	mustUpsertRadicalTranslation(t, wq, rTier3.ID, "en", "Rain", "Falling water drops")
	if err := wq.InsertRadicalFTS(ctx, sqlcgen.InsertRadicalFTSParams{
		Rowid:     rTier3.ID,
		Character: "雨",
		Slug:      "rain",
		Names:     "Rain",
		Mnemonics: "Falling water drops",
	}); err != nil {
		t.Fatalf("InsertRadicalFTS(rain): %v", err)
	}

	cnt, err := rq.CountSearchRadicals(ctx, sqlcgen.CountSearchRadicalsParams{
		FtsQuery: `"water"*`,
	})
	if err != nil || cnt != 5 {
		t.Fatalf("CountSearchRadicals = (%d, %v), want 5", cnt, err)
	}

	// Verify tier assignment + relevance order
	relRows, err := rq.SearchRadicals(ctx, sqlcgen.SearchRadicalsParams{
		Limit:       20,
		SortBy:      "relevance",
		ExactText:   "氵",
		ExactLower:  "water",
		PrefixLower: "water",
		FtsQuery:    `"water"*`,
	})
	if err != nil {
		t.Fatalf("SearchRadicals(relevance): %v", err)
	}
	gotIDs := make([]string, len(relRows))
	gotTiers := make([]int64, len(relRows))
	for i, r := range relRows {
		gotIDs[i] = r.PublicID
		gotTiers[i] = r.MatchTier
	}
	// Tier 0: rad03 (氵)
	// Tier 1: rad01 (water)
	// Tier 2: rad05 (water-flow, 3 strokes, kangxi NULL), rad04 (water-bottom, 5 strokes, kangxi NULL)
	// Tier 3: rad06 (rain, mnemonic "water", kangxi 173)
	wantIDs := []string{"rad03", "rad01", "rad05", "rad04", "rad06"}
	wantTiers := []int64{0, 1, 2, 2, 3}
	if !slices.Equal(gotIDs, wantIDs) || !slices.Equal(gotTiers, wantTiers) {
		t.Fatalf("SearchRadicals got ids=%v tiers=%v, want ids=%v tiers=%v", gotIDs, gotTiers, wantIDs, wantTiers)
	}

	// Verify exact Japanese name hits Tier 1
	jpRows, err := rq.SearchRadicals(ctx, sqlcgen.SearchRadicalsParams{
		Limit:         10,
		SortBy:        "relevance",
		ExactKunKana:  "ひと",
		PrefixKunKana: "ひと",
		FtsQuery:      `"hito"*`,
	})
	if err != nil || len(jpRows) != 1 || jpRows[0].PublicID != "rad02" || jpRows[0].MatchTier != 1 {
		t.Fatalf("SearchRadicals(ひと) = (%+v, %v), want rad02 at tier 1", jpRows, err)
	}

	// Verify multi-page cursor pagination across all SearchRadicals sort modes
	for _, sortBy := range []string{"relevance", "kangxi", "strokes", "id"} {
		fullRows, err := rq.SearchRadicals(ctx, sqlcgen.SearchRadicalsParams{
			Limit:       20,
			SortBy:      sortBy,
			ExactText:   "氵",
			ExactLower:  "water",
			PrefixLower: "water",
			FtsQuery:    `"water"*`,
		})
		if err != nil {
			t.Fatalf("SearchRadicals(full, %s): %v", sortBy, err)
		}
		var paged []string
		var cursorPub sql.NullString
		var cursorTier, cursorInt, cursorInt2 sql.NullInt64
		for pageNum := 0; ; pageNum++ {
			if pageNum > 10 {
				t.Fatalf("SearchRadicals(%s) pagination looped", sortBy)
			}
			page, err := rq.SearchRadicals(ctx, sqlcgen.SearchRadicalsParams{
				CursorPublicID: cursorPub,
				CursorTier:     cursorTier,
				CursorInt:      cursorInt,
				CursorInt2:     cursorInt2,
				Limit:          2,
				SortBy:         sortBy,
				ExactText:      "氵",
				ExactLower:     "water",
				PrefixLower:    "water",
				FtsQuery:       `"water"*`,
			})
			if err != nil {
				t.Fatalf("SearchRadicals(page %d, %s): %v", pageNum, sortBy, err)
			}
			for _, r := range page {
				paged = append(paged, r.PublicID)
			}
			if len(page) < 2 {
				break
			}
			last := page[len(page)-1]
			cursorPub = sql.NullString{String: last.PublicID, Valid: true}
			cursorTier = sql.NullInt64{Int64: last.MatchTier, Valid: true}
			switch sortBy {
			case "relevance", "kangxi":
				cursorInt = last.KangxiNumber
				cursorInt2 = sql.NullInt64{Int64: last.StrokeCount, Valid: true}
			case "strokes":
				cursorInt = sql.NullInt64{Int64: last.StrokeCount, Valid: true}
				cursorInt2 = sql.NullInt64{}
			case "id":
				cursorInt = sql.NullInt64{}
				cursorInt2 = sql.NullInt64{}
			}
		}
		want := make([]string, len(fullRows))
		for i, r := range fullRows {
			want[i] = r.PublicID
		}
		if !slices.Equal(paged, want) {
			t.Fatalf("SearchRadicals(%s) paginated = %v, want %v", sortBy, paged, want)
		}
	}

	// Verify attribute filters on SearchRadicals & CountSearchRadicals
	filtCount, err := rq.CountSearchRadicals(ctx, sqlcgen.CountSearchRadicalsParams{
		FtsQuery:           `"water"*`,
		Position:           sql.NullString{String: "hen", Valid: true},
		CanonicalRadicalID: sql.NullInt64{Int64: rWater.ID, Valid: true},
		StrokeCount:        sql.NullInt64{Int64: 3, Valid: true},
		TagKey:             sql.NullString{String: "origin", Valid: true},
		TagValue:           sql.NullString{String: "kanji", Valid: true},
	})
	if err != nil || filtCount != 1 {
		t.Fatalf("CountSearchRadicals(filtered) = (%d, %v), want 1", filtCount, err)
	}
	filtRows, err := rq.SearchRadicals(ctx, sqlcgen.SearchRadicalsParams{
		Limit:              10,
		SortBy:             "relevance",
		FtsQuery:           `"water"*`,
		Position:           sql.NullString{String: "hen", Valid: true},
		CanonicalRadicalID: sql.NullInt64{Int64: rWater.ID, Valid: true},
		StrokeCount:        sql.NullInt64{Int64: 3, Valid: true},
		TagKey:             sql.NullString{String: "origin", Valid: true},
		TagValue:           sql.NullString{String: "kanji", Valid: true},
	})
	if err != nil || len(filtRows) != 1 || filtRows[0].PublicID != "rad03" {
		t.Fatalf("SearchRadicals(filtered) = (%+v, %v), want rad03", filtRows, err)
	}

	// Verify kangxi_only and kangxi_number filters
	kxCount, err := rq.CountSearchRadicals(ctx, sqlcgen.CountSearchRadicalsParams{
		FtsQuery:   `"water"*`,
		KangxiOnly: sql.NullInt64{Int64: 1, Valid: true},
	})
	if err != nil || kxCount != 2 {
		t.Fatalf("CountSearchRadicals(kangxi_only) = (%d, %v), want 2", kxCount, err)
	}
	kxNumCount, err := rq.CountSearchRadicals(ctx, sqlcgen.CountSearchRadicalsParams{
		FtsQuery:     `"water"*`,
		KangxiNumber: sql.NullInt64{Int64: 85, Valid: true},
	})
	if err != nil || kxNumCount != 1 {
		t.Fatalf("CountSearchRadicals(kangxi_number=85) = (%d, %v), want 1", kxNumCount, err)
	}
}

func mustInsertMeaning(t *testing.T, q *sqlcgen.Queries, kanjiID int64, locale, meaning string, isPrimary, sortOrder int64) {
	t.Helper()
	if _, err := q.InsertKanjiMeaning(t.Context(), sqlcgen.InsertKanjiMeaningParams{
		KanjiID:   kanjiID,
		Locale:    locale,
		Meaning:   meaning,
		IsPrimary: isPrimary,
		SortOrder: sortOrder,
	}); err != nil {
		t.Fatalf("InsertKanjiMeaning(%d, %q): %v", kanjiID, meaning, err)
	}
}

func mustInsertReading(t *testing.T, q *sqlcgen.Queries, kanjiID int64, readingType, reading, okurigana string, isPrimary, isJoyo, sortOrder int64) {
	t.Helper()
	if _, err := q.InsertKanjiReading(t.Context(), sqlcgen.InsertKanjiReadingParams{
		KanjiID:     kanjiID,
		ReadingType: readingType,
		Reading:     reading,
		Okurigana:   okurigana,
		IsPrimary:   isPrimary,
		IsJoyo:      isJoyo,
		SortOrder:   sortOrder,
	}); err != nil {
		t.Fatalf("InsertKanjiReading(%d, %q): %v", kanjiID, reading, err)
	}
}

func mustUpsertRadicalTranslation(t *testing.T, q *sqlcgen.Queries, radicalID int64, locale, name, mnemonic string) {
	t.Helper()
	if _, err := q.UpsertRadicalTranslation(t.Context(), sqlcgen.UpsertRadicalTranslationParams{
		RadicalID: radicalID,
		Locale:    locale,
		Name:      name,
		Mnemonic:  mustRichDoc(t, mnemonic),
	}); err != nil {
		t.Fatalf("UpsertRadicalTranslation(%d, %q): %v", radicalID, name, err)
	}
}
