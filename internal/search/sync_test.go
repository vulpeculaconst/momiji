package search_test

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"slices"
	"testing"

	"github.com/vulpeculaconst/momiji/internal/db"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/search"
	"github.com/vulpeculaconst/momiji/pkg/richtext"
)

func plainRichDoc(t *testing.T, s string) string {
	t.Helper()
	doc, err := richtext.FromPlainText(s, richtext.LimitsNote)
	if err != nil {
		t.Fatalf("FromPlainText(%q): %v", s, err)
	}
	return doc.MarshalCanonical()
}

func openSearchTestDB(t *testing.T) *db.DB {
	t.Helper()
	ctx := t.Context()
	dbPath := filepath.Join(t.TempDir(), "search.db")
	database, err := db.Open(ctx, dbPath)
	if err != nil {
		t.Fatalf("db.Open(%q): %v", dbPath, err)
	}
	t.Cleanup(func() {
		if closeErr := database.Close(); closeErr != nil {
			t.Errorf("database.Close(): %v", closeErr)
		}
	})
	if err := database.Migrate(ctx); err != nil {
		t.Fatalf("database.Migrate(): %v", err)
	}
	return database
}

func seedTestRadical(
	t *testing.T,
	q *sqlcgen.Queries,
	publicID, slug string,
	char sql.NullString,
	kangxi sql.NullInt64,
	strokes int64,
	jpName string,
) int64 {
	t.Helper()
	ctx := t.Context()
	entry, err := q.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{
		PublicID: publicID,
		Kind:     "radical",
	})
	if err != nil {
		t.Fatalf("CreateLexiconEntry(%q): %v", publicID, err)
	}
	if _, err := q.CreateRadical(ctx, sqlcgen.CreateRadicalParams{
		ID:           entry.ID,
		Slug:         slug,
		Character:    char,
		KangxiNumber: kangxi,
		StrokeCount:  strokes,
		JapaneseName: jpName,
	}); err != nil {
		t.Fatalf("CreateRadical(%q): %v", slug, err)
	}
	return entry.ID
}

func seedTestKanji(
	t *testing.T,
	q *sqlcgen.Queries,
	publicID, char string,
	strokes int64,
	jlpt, grade, freq sql.NullInt64,
	compType sql.NullString,
) int64 {
	t.Helper()
	ctx := t.Context()
	entry, err := q.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{
		PublicID: publicID,
		Kind:     "kanji",
	})
	if err != nil {
		t.Fatalf("CreateLexiconEntry(%q): %v", publicID, err)
	}
	if _, err := q.CreateKanji(ctx, sqlcgen.CreateKanjiParams{
		ID:              entry.ID,
		Character:       char,
		StrokeCount:     strokes,
		JlptLevel:       jlpt,
		JoyoGrade:       grade,
		FrequencyRank:   freq,
		CompositionType: compType,
	}); err != nil {
		t.Fatalf("CreateKanji(%q): %v", char, err)
	}
	return entry.ID
}

func execCompiledKanjiSearch(t *testing.T, rq *sqlcgen.Queries, raw string) []sqlcgen.SearchKanjiRow {
	t.Helper()
	compiled := search.CompileKanjiQuery(raw)
	if compiled.Impossible {
		t.Fatalf("CompileKanjiQuery(%q) unexpectedly impossible", raw)
	}
	params := sqlcgen.SearchKanjiParams{
		Limit:           20,
		SortBy:          "relevance",
		ExactText:       compiled.ExactText,
		ExactLower:      compiled.ExactLower,
		ExactOnKana:     compiled.ExactOnKana,
		ExactKunKana:    compiled.ExactKunKana,
		PrefixLower:     compiled.PrefixLower,
		PrefixOnKana:    compiled.PrefixOnKana,
		PrefixKunKana:   compiled.PrefixKunKana,
		FtsQuery:        compiled.FTSQuery,
		JlptMask:        toJLPTMask(compiled.JLPTLevels),
		JoyoGrade:       toNullInt64(compiled.JoyoGrade),
		MinStrokes:      toNullInt64(compiled.MinStrokes),
		MaxStrokes:      toNullInt64(compiled.MaxStrokes),
		CompositionType: toNullString(compiled.CompositionType),
	}
	rows, err := rq.SearchKanji(t.Context(), params)
	if err != nil {
		t.Fatalf("SearchKanji(%q) [fts=%q]: %v", raw, compiled.FTSQuery, err)
	}
	return rows
}

func execCompiledRadicalSearch(t *testing.T, rq *sqlcgen.Queries, raw string) []sqlcgen.SearchRadicalsRow {
	t.Helper()
	compiled := search.CompileRadicalQuery(raw)
	if compiled.Impossible {
		t.Fatalf("CompileRadicalQuery(%q) unexpectedly impossible", raw)
	}
	params := sqlcgen.SearchRadicalsParams{
		Limit:         20,
		SortBy:        "relevance",
		ExactText:     compiled.ExactText,
		ExactLower:    compiled.ExactLower,
		ExactKunKana:  compiled.ExactKunKana,
		PrefixLower:   compiled.PrefixLower,
		PrefixKunKana: compiled.PrefixKunKana,
		FtsQuery:      compiled.FTSQuery,
		KangxiNumber:  toNullInt64(compiled.KangxiNumber),
		StrokeCount:   toNullInt64(compiled.StrokeCount),
		Position:      toNullString(compiled.Position),
	}
	rows, err := rq.SearchRadicals(t.Context(), params)
	if err != nil {
		t.Fatalf("SearchRadicals(%q) [fts=%q]: %v", raw, compiled.FTSQuery, err)
	}
	return rows
}

func toNullInt64(p *int) sql.NullInt64 {
	if p == nil {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: int64(*p), Valid: true}
}

func toJLPTMask(levels []int) sql.NullInt64 {
	if len(levels) == 0 {
		return sql.NullInt64{}
	}
	var mask int64
	for _, lvl := range levels {
		mask |= int64(1) << (lvl - 1)
	}
	return sql.NullInt64{Int64: mask, Valid: true}
}

func toNullString(p *string) sql.NullString {
	if p == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: *p, Valid: true}
}

func TestSyncKanjiAndRadicalsFTSRoundTrip(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	database := openSearchTestDB(t)
	wq := database.WriteQueries()
	rq := database.ReadQueries()

	// Seed kanji fixtures covering on/kun/okurigana/nanori, multi-locale translations, and tags.
	kIchi := seedTestKanji(t, wq, "kan_ichi", "一", 1,
		sql.NullInt64{Int64: 5, Valid: true}, sql.NullInt64{Int64: 1, Valid: true},
		sql.NullInt64{Int64: 2, Valid: true}, sql.NullString{String: "ideograph", Valid: true})
	kMizu := seedTestKanji(t, wq, "kan_mizu", "水", 4,
		sql.NullInt64{Int64: 5, Valid: true}, sql.NullInt64{Int64: 1, Valid: true},
		sql.NullInt64{Int64: 19, Valid: true}, sql.NullString{String: "pictograph", Valid: true})
	kTaberu := seedTestKanji(t, wq, "kan_taberu", "食", 9,
		sql.NullInt64{Int64: 5, Valid: true}, sql.NullInt64{Int64: 2, Valid: true},
		sql.NullInt64{Int64: 320, Valid: true}, sql.NullString{String: "compound_ideograph", Valid: true})
	kHito := seedTestKanji(t, wq, "kan_hito", "人", 2,
		sql.NullInt64{Int64: 5, Valid: true}, sql.NullInt64{Int64: 1, Valid: true},
		sql.NullInt64{Int64: 5, Valid: true}, sql.NullString{String: "pictograph", Valid: true})
	kHi := seedTestKanji(t, wq, "kan_hi", "日", 4,
		sql.NullInt64{Int64: 5, Valid: true}, sql.NullInt64{Int64: 1, Valid: true},
		sql.NullInt64{Int64: 1, Valid: true}, sql.NullString{String: "pictograph", Valid: true})
	kTsuki := seedTestKanji(t, wq, "kan_tsuki", "月", 4,
		sql.NullInt64{Int64: 5, Valid: true}, sql.NullInt64{Int64: 1, Valid: true},
		sql.NullInt64{Int64: 23, Valid: true}, sql.NullString{String: "pictograph", Valid: true})
	kKunIchi := seedTestKanji(t, wq, "kan_kun_ichi", "市", 5,
		sql.NullInt64{Int64: 4, Valid: true}, sql.NullInt64{Int64: 2, Valid: true},
		sql.NullInt64{Int64: 42, Valid: true}, sql.NullString{String: "pictograph", Valid: true})
	kOnHito := seedTestKanji(t, wq, "kan_on_hito", "彼", 8,
		sql.NullInt64{Int64: 3, Valid: true}, sql.NullInt64{Int64: 8, Valid: true},
		sql.NullInt64{Int64: 55, Valid: true}, sql.NullString{String: "phono_semantic", Valid: true})
	kNanoriHito := seedTestKanji(t, wq, "kan_nanori_hito", "仁", 4,
		sql.NullInt64{Int64: 2, Valid: true}, sql.NullInt64{Int64: 6, Valid: true},
		sql.NullInt64{Int64: 80, Valid: true}, sql.NullString{String: "compound_ideograph", Valid: true})

	// Meanings (en + de)
	for _, m := range []sqlcgen.InsertKanjiMeaningParams{
		{KanjiID: kIchi, Locale: "en", Meaning: "One", IsPrimary: 1, SortOrder: 0},
		{KanjiID: kIchi, Locale: "de", Meaning: "Eins", IsPrimary: 1, SortOrder: 0},
		{KanjiID: kMizu, Locale: "en", Meaning: "Water", IsPrimary: 1, SortOrder: 0},
		{KanjiID: kMizu, Locale: "de", Meaning: "Wasser", IsPrimary: 1, SortOrder: 0},
		{KanjiID: kTaberu, Locale: "en", Meaning: "Eat", IsPrimary: 1, SortOrder: 0},
		{KanjiID: kHito, Locale: "en", Meaning: "Person", IsPrimary: 1, SortOrder: 0},
		{KanjiID: kHi, Locale: "en", Meaning: "Sun", IsPrimary: 1, SortOrder: 0},
		{KanjiID: kTsuki, Locale: "en", Meaning: "Moon", IsPrimary: 1, SortOrder: 0},
		{KanjiID: kKunIchi, Locale: "en", Meaning: "Market", IsPrimary: 1, SortOrder: 0},
		{KanjiID: kOnHito, Locale: "en", Meaning: "He", IsPrimary: 1, SortOrder: 0},
		{KanjiID: kNanoriHito, Locale: "en", Meaning: "Benevolence", IsPrimary: 1, SortOrder: 0},
	} {
		if _, err := wq.InsertKanjiMeaning(ctx, m); err != nil {
			t.Fatalf("InsertKanjiMeaning: %v", err)
		}
	}

	// Readings including okurigana (た + べる) and つ (Kunrei "tu").
	for _, r := range []sqlcgen.InsertKanjiReadingParams{
		{KanjiID: kIchi, ReadingType: "on", Reading: "イチ", IsPrimary: 1, IsJoyo: 1},
		{KanjiID: kIchi, ReadingType: "kun", Reading: "ひと", Okurigana: "つ", IsPrimary: 0, IsJoyo: 1},
		{KanjiID: kMizu, ReadingType: "on", Reading: "スイ", IsPrimary: 1, IsJoyo: 1},
		{KanjiID: kMizu, ReadingType: "kun", Reading: "みず", IsPrimary: 1, IsJoyo: 1},
		{KanjiID: kTaberu, ReadingType: "on", Reading: "ショク", IsPrimary: 1, IsJoyo: 1},
		{KanjiID: kTaberu, ReadingType: "kun", Reading: "た", Okurigana: "べる", IsPrimary: 1, IsJoyo: 1},
		{KanjiID: kHito, ReadingType: "on", Reading: "ジン", IsPrimary: 1, IsJoyo: 1},
		{KanjiID: kHito, ReadingType: "kun", Reading: "ひと", IsPrimary: 1, IsJoyo: 1},
		{KanjiID: kHi, ReadingType: "on", Reading: "ニチ", IsPrimary: 1, IsJoyo: 1},
		{KanjiID: kTsuki, ReadingType: "kun", Reading: "つき", IsPrimary: 1, IsJoyo: 1},
		{KanjiID: kKunIchi, ReadingType: "on", Reading: "シ", IsPrimary: 1, IsJoyo: 1},
		{KanjiID: kKunIchi, ReadingType: "kun", Reading: "いち", IsPrimary: 1, IsJoyo: 1},
		{KanjiID: kOnHito, ReadingType: "on", Reading: "ヒト", IsPrimary: 1, IsJoyo: 1},
		{KanjiID: kOnHito, ReadingType: "kun", Reading: "かれ", IsPrimary: 1, IsJoyo: 1},
		{KanjiID: kNanoriHito, ReadingType: "on", Reading: "ジン", IsPrimary: 1, IsJoyo: 1},
		{KanjiID: kNanoriHito, ReadingType: "nanori", Reading: "ひと", IsPrimary: 0, IsJoyo: 0},
	} {
		if _, err := wq.InsertKanjiReading(ctx, r); err != nil {
			t.Fatalf("InsertKanjiReading: %v", err)
		}
	}

	// Translations across locales (en + de) for mnemonics and etymology.
	for _, tr := range []sqlcgen.UpsertKanjiTranslationParams{
		{
			KanjiID:         kHi,
			Locale:          "en",
			MeaningMnemonic: plainRichDoc(t, "Look at the rising sun on the horizon."),
			ReadingMnemonic: plainRichDoc(t, "Every niche has sunlight."),
			EtymologyNote:   plainRichDoc(t, "Solar disk pictogram"),
		},
		{
			KanjiID:         kHi,
			Locale:          "de",
			MeaningMnemonic: plainRichDoc(t, "Die aufgehende Sonne am Horizont."),
			EtymologyNote:   plainRichDoc(t, "Sonnenscheibe"),
		},
		{
			KanjiID:         kOnHito,
			Locale:          "en",
			MeaningMnemonic: plainRichDoc(t, "Not the kanji 水 even if mentioned here."),
		},
	} {
		if _, err := wq.UpsertKanjiTranslation(ctx, tr); err != nil {
			t.Fatalf("UpsertKanjiTranslation: %v", err)
		}
	}

	if err := wq.InsertEntryTag(ctx, sqlcgen.InsertEntryTagParams{
		EntryID: kMizu,
		Key:     "theme",
		Value:   "nature",
	}); err != nil {
		t.Fatalf("InsertEntryTag: %v", err)
	}

	allKanji := []int64{kIchi, kMizu, kTaberu, kHito, kHi, kTsuki, kKunIchi, kOnHito, kNanoriHito}
	if err := database.WriteTx(ctx, func(txQ *sqlcgen.Queries) error {
		return search.SyncKanjiFTSBatch(ctx, txQ, allKanji)
	}); err != nil {
		t.Fatalf("SyncKanjiFTSBatch: %v", err)
	}

	kanjiTests := []struct {
		query     string
		wantFirst string
		wantTier  int64
	}{
		{query: "ichi", wantFirst: "kan_ichi", wantTier: 1},
		{query: "miz", wantFirst: "kan_mizu", wantTier: 4},
		{query: "taberu", wantFirst: "kan_taberu", wantTier: 1},
		{query: "tu", wantFirst: "kan_tsuki", wantTier: 3},
		{query: "イチ", wantFirst: "kan_ichi", wantTier: 1},
		{query: "ひと", wantFirst: "kan_hito", wantTier: 1},
		{query: "on:ichi", wantFirst: "kan_ichi", wantTier: 1},
		{query: `mnemonic:"rising sun"`, wantFirst: "kan_hi", wantTier: 4},
		{query: "ety:Sonnenscheibe", wantFirst: "kan_hi", wantTier: 4},
		{query: "tag:theme=nature", wantFirst: "kan_mizu", wantTier: 4},
		{query: "Wasser jlpt:n5 strokes:4..8", wantFirst: "kan_mizu", wantTier: 1},
		{query: "ichi jlpt:n5 jlpt:n4", wantFirst: "kan_ichi", wantTier: 1},
	}

	for _, tc := range kanjiTests {
		rows := execCompiledKanjiSearch(t, rq, tc.query)
		if len(rows) == 0 {
			t.Fatalf("query %q returned 0 rows, want first=%s", tc.query, tc.wantFirst)
		}
		if rows[0].PublicID != tc.wantFirst {
			t.Errorf("query %q first = %s (tier=%d), want %s", tc.query, rows[0].PublicID, rows[0].MatchTier, tc.wantFirst)
		}
		if rows[0].MatchTier != tc.wantTier {
			t.Errorf("query %q first tier = %d, want %d", tc.query, rows[0].MatchTier, tc.wantTier)
		}
	}

	// Verify multi-JLPT FTS union matches N5 (kan_hito, kan_ichi via ひとつ) + N2 (kan_nanori_hito) while excluding N3 (kan_on_hito).
	multiJLPTRows := execCompiledKanjiSearch(t, rq, "hito jlpt:n5 jlpt:n2")
	gotMultiIDs := make([]string, len(multiJLPTRows))
	for i, r := range multiJLPTRows {
		gotMultiIDs[i] = r.PublicID
	}
	if len(gotMultiIDs) != 3 || gotMultiIDs[0] != "kan_hito" || gotMultiIDs[1] != "kan_ichi" || gotMultiIDs[2] != "kan_nanori_hito" {
		t.Fatalf("query %q got %v, want [kan_hito kan_ichi kan_nanori_hito]", "hito jlpt:n5 jlpt:n2", gotMultiIDs)
	}

	// Script-preserving kana separation & character-column scoping.
	separationTests := []struct {
		query     string
		wantIDs   []string
		wantTier0 int64
	}{
		{
			// Katakana -> on_kana only: matches 一 (on:イチ), NOT 市 (kun:いち).
			query:     "イチ",
			wantIDs:   []string{"kan_ichi"},
			wantTier0: 1,
		},
		{
			// Explicit r: with katakana respects katakana -> on_kana only.
			query:     "r:イチ",
			wantIDs:   []string{"kan_ichi"},
			wantTier0: 1,
		},
		{
			// Hiragana -> kun_kana/nanori_kana only: matches 市 (kun:いち), NOT 一 (on:イチ).
			query:     "いち",
			wantIDs:   []string{"kan_kun_ichi"},
			wantTier0: 1,
		},
		{
			// Explicit kun: still converts katakana -> hiragana.
			query:     "kun:イチ",
			wantIDs:   []string{"kan_kun_ichi"},
			wantTier0: 1,
		},
		{
			// Hiragana ひと -> kun + nanori only: matches 一 (kun:ひとつ), 人 (kun:ひと), 仁 (nanori:ひと), NOT 彼 (on:ヒト).
			query:     "ひと",
			wantIDs:   []string{"kan_hito", "kan_ichi", "kan_nanori_hito"},
			wantTier0: 1,
		},
		{
			// Explicit r:ひと respects hiragana -> kun + nanori only.
			query:     "r:ひと",
			wantIDs:   []string{"kan_hito", "kan_ichi", "kan_nanori_hito"},
			wantTier0: 1,
		},
		{
			// Explicit on:ひと converts hiragana -> katakana to match 彼 (on:ヒト).
			query:     "on:ひと",
			wantIDs:   []string{"kan_on_hito"},
			wantTier0: 1,
		},
		{
			// Unqualified kanji character scopes to character column (tier 0), ignoring mnemonics mentioning 水.
			query:     "水",
			wantIDs:   []string{"kan_mizu"},
			wantTier0: 0,
		},
	}

	for _, tc := range separationTests {
		rows := execCompiledKanjiSearch(t, rq, tc.query)
		gotIDs := make([]string, len(rows))
		for i, r := range rows {
			gotIDs[i] = r.PublicID
		}
		if !slices.Equal(gotIDs, tc.wantIDs) {
			t.Errorf("separation query %q = %v, want %v", tc.query, gotIDs, tc.wantIDs)
		}
		if len(rows) > 0 && rows[0].MatchTier != tc.wantTier0 {
			t.Errorf("separation query %q first tier = %d, want %d", tc.query, rows[0].MatchTier, tc.wantTier0)
		}
	}

	// Single sync update & delete check on kanji.
	if _, err := wq.InsertKanjiMeaning(ctx, sqlcgen.InsertKanjiMeaningParams{
		KanjiID: kMizu, Locale: "en", Meaning: "Aqua", IsPrimary: 0, SortOrder: 1,
	}); err != nil {
		t.Fatalf("InsertKanjiMeaning(Aqua): %v", err)
	}
	if err := database.WriteTx(ctx, func(txQ *sqlcgen.Queries) error {
		return search.SyncKanjiFTS(ctx, txQ, kMizu)
	}); err != nil {
		t.Fatalf("SyncKanjiFTS: %v", err)
	}
	if rows := execCompiledKanjiSearch(t, rq, "aqua"); len(rows) != 1 || rows[0].PublicID != "kan_mizu" {
		t.Fatalf("search aqua after SyncKanjiFTS = %+v, want [kan_mizu]", rows)
	}
	if err := database.WriteTx(ctx, func(txQ *sqlcgen.Queries) error {
		return search.DeleteKanjiFTS(ctx, txQ, kMizu)
	}); err != nil {
		t.Fatalf("DeleteKanjiFTS: %v", err)
	}
	if rows := execCompiledKanjiSearch(t, rq, "aqua"); len(rows) != 0 {
		t.Fatalf("search aqua after DeleteKanjiFTS = %+v, want empty", rows)
	}

	// Seed radicals and verify SyncRadicalFTSBatch + SearchRadicals.
	rWater := seedTestRadical(t, wq, "rad_water", "water",
		sql.NullString{String: "水", Valid: true}, sql.NullInt64{Int64: 85, Valid: true}, 4, "みず")
	rSanzui := seedTestRadical(t, wq, "rad_sanzui", "water-left",
		sql.NullString{String: "氵", Valid: true}, sql.NullInt64{}, 3, "さんずい")

	for _, pos := range []sqlcgen.InsertRadicalPositionParams{
		{RadicalID: rWater, Position: "standalone"},
		{RadicalID: rSanzui, Position: "hen"},
	} {
		if err := wq.InsertRadicalPosition(ctx, pos); err != nil {
			t.Fatalf("InsertRadicalPosition: %v", err)
		}
	}
	for _, tr := range []sqlcgen.UpsertRadicalTranslationParams{
		{RadicalID: rWater, Locale: "en", Name: "Water", Mnemonic: plainRichDoc(t, "Flowing water")},
		{RadicalID: rWater, Locale: "de", Name: "Wasser", Mnemonic: plainRichDoc(t, "Fließendes Wasser")},
		{RadicalID: rSanzui, Locale: "en", Name: "Three Drops", Mnemonic: plainRichDoc(t, "Splash on the left")},
	} {
		if _, err := wq.UpsertRadicalTranslation(ctx, tr); err != nil {
			t.Fatalf("UpsertRadicalTranslation: %v", err)
		}
	}
	if err := wq.InsertEntryTag(ctx, sqlcgen.InsertEntryTagParams{
		EntryID: rSanzui, Key: "shape", Value: "droplets",
	}); err != nil {
		t.Fatalf("InsertEntryTag(radical): %v", err)
	}

	if err := database.WriteTx(ctx, func(txQ *sqlcgen.Queries) error {
		return search.SyncRadicalFTSBatch(ctx, txQ, []int64{rWater, rSanzui})
	}); err != nil {
		t.Fatalf("SyncRadicalFTSBatch: %v", err)
	}

	radicalTests := []struct {
		query     string
		wantIDs   []string
		wantTier0 int64
	}{
		{query: "mizu kangxi:85 strokes:4", wantIDs: []string{"rad_water"}, wantTier0: 1},
		{query: "sanzui pos:hen", wantIDs: []string{"rad_sanzui"}, wantTier0: 1},
		{query: `name:"Three Drops" tag:droplets`, wantIDs: []string{"rad_sanzui"}, wantTier0: 1},
		{query: "Wasser", wantIDs: []string{"rad_water"}, wantTier0: 1},
	}
	for _, tc := range radicalTests {
		rows := execCompiledRadicalSearch(t, rq, tc.query)
		gotIDs := make([]string, len(rows))
		for i, r := range rows {
			gotIDs[i] = r.PublicID
		}
		if !slices.Equal(gotIDs, tc.wantIDs) {
			t.Errorf("radical query %q = %v, want %v", tc.query, gotIDs, tc.wantIDs)
		}
		if len(rows) > 0 && rows[0].MatchTier != tc.wantTier0 {
			t.Errorf("radical query %q tier = %d, want %d", tc.query, rows[0].MatchTier, tc.wantTier0)
		}
	}

	if err := database.WriteTx(ctx, func(txQ *sqlcgen.Queries) error {
		return search.DeleteRadicalFTS(ctx, txQ, rSanzui)
	}); err != nil {
		t.Fatalf("DeleteRadicalFTS: %v", err)
	}
	if rows := execCompiledRadicalSearch(t, rq, "sanzui"); len(rows) != 0 {
		t.Fatalf("radical sanzui after DeleteRadicalFTS = %+v, want empty", rows)
	}
}

func TestEnsureLexiconFTSPopulatedBatchedBackfill(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	database := openSearchTestDB(t)
	wq := database.WriteQueries()
	rq := database.ReadQueries()

	// Empty DB is a clean no-op.
	kSynced, rSynced, err := search.EnsureLexiconFTSPopulated(ctx, database)
	if err != nil || kSynced != 0 || rSynced != 0 {
		t.Fatalf("empty EnsureLexiconFTSPopulated = (%d, %d, %v), want (0, 0, nil)", kSynced, rSynced, err)
	}

	// Seed 260 radicals and 260 kanji inside one transaction to span >1 batch of 250.
	const totalRows = 260
	if err := database.WriteTx(ctx, func(txQ *sqlcgen.Queries) error {
		for i := range totalRows {
			radID := seedTestRadical(
				t,
				txQ,
				fmt.Sprintf("rad_%03d", i),
				fmt.Sprintf("slug-%03d", i),
				sql.NullString{},
				sql.NullInt64{},
				1,
				"か",
			)
			if _, err := txQ.UpsertRadicalTranslation(ctx, sqlcgen.UpsertRadicalTranslationParams{
				RadicalID: radID,
				Locale:    "en",
				Name:      fmt.Sprintf("Radical %03d", i),
			}); err != nil {
				return err
			}

			kanID := seedTestKanji(
				t,
				txQ,
				fmt.Sprintf("kan_%03d", i),
				string(rune(0x4E00+i)),
				1,
				sql.NullInt64{},
				sql.NullInt64{},
				sql.NullInt64{},
				sql.NullString{},
			)
			if _, err := txQ.InsertKanjiMeaning(ctx, sqlcgen.InsertKanjiMeaningParams{
				KanjiID:   kanID,
				Locale:    "en",
				Meaning:   fmt.Sprintf("Meaning %03d", i),
				IsPrimary: 1,
			}); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("seed 260 entries: %v", err)
	}

	kSynced, rSynced, err = search.EnsureLexiconFTSPopulated(ctx, database)
	if err != nil {
		t.Fatalf("EnsureLexiconFTSPopulated: %v", err)
	}
	if kSynced != totalRows || rSynced != totalRows {
		t.Fatalf("EnsureLexiconFTSPopulated synced = (%d, %d), want (%d, %d)", kSynced, rSynced, totalRows, totalRows)
	}

	kFTS, err := rq.CountKanjiFTS(ctx)
	if err != nil || kFTS != totalRows {
		t.Fatalf("CountKanjiFTS = (%d, %v), want %d", kFTS, err, totalRows)
	}
	rFTS, err := rq.CountRadicalsFTS(ctx)
	if err != nil || rFTS != totalRows {
		t.Fatalf("CountRadicalsFTS = (%d, %v), want %d", rFTS, err, totalRows)
	}

	// Second call when counts match is an idempotent no-op.
	kSynced2, rSynced2, err := search.EnsureLexiconFTSPopulated(ctx, database)
	if err != nil || kSynced2 != 0 || rSynced2 != 0 {
		t.Fatalf("second EnsureLexiconFTSPopulated = (%d, %d, %v), want (0, 0, nil)", kSynced2, rSynced2, err)
	}

	// Verify item from second batch (>250) is searchable.
	rows := execCompiledKanjiSearch(t, rq, `"Meaning 255"`)
	if len(rows) != 1 || rows[0].PublicID != "kan_255" {
		t.Fatalf("search Meaning 255 = %+v, want [kan_255]", rows)
	}
	radRows := execCompiledRadicalSearch(t, rq, `"Radical 255"`)
	if len(radRows) != 1 || radRows[0].PublicID != "rad_255" {
		t.Fatalf("search Radical 255 = %+v, want [rad_255]", radRows)
	}

	// Delete one FTS row and verify EnsureLexiconFTSPopulated restores parity.
	allK, err := rq.ListAllKanjiIDs(ctx)
	if err != nil || len(allK) == 0 {
		t.Fatalf("ListAllKanjiIDs: %v", err)
	}
	if err := search.DeleteKanjiFTS(ctx, wq, allK[0]); err != nil {
		t.Fatalf("DeleteKanjiFTS: %v", err)
	}
	kSynced3, rSynced3, err := search.EnsureLexiconFTSPopulated(ctx, database)
	if err != nil || kSynced3 != totalRows || rSynced3 != 0 {
		t.Fatalf("repair EnsureLexiconFTSPopulated = (%d, %d, %v), want (%d, 0, nil)", kSynced3, rSynced3, err, totalRows)
	}
}

func TestLexiconFTSIndexesRichTextPlainTextOnly(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	database := openSearchTestDB(t)
	wq := database.WriteQueries()
	rq := database.ReadQueries()

	richKanjiMeaning := `{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Imagine a "},{"type":"text","text":"waterfall","marks":[{"type":"bold"}]},{"type":"text","text":" in "},{"type":"text","text":"京都","marks":[{"type":"link","attrs":{"href":"https://secret-url.example/waterfall-ref"}}]}]}]}`
	richKanjiReading := `{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Sweets called "},{"type":"text","text":"suikan","marks":[{"type":"italic"}]}]}]}`
	richKanjiEtymology := `{"version":1,"type":"doc","content":[{"type":"table","content":[{"type":"tableRow","content":[{"type":"tableHeader","content":[{"type":"paragraph","content":[{"type":"text","text":"Dynasty"}]}]},{"type":"tableCell","content":[{"type":"paragraph","content":[{"type":"text","text":"Oraclebone"}]}]}]}]}]}`
	richRadMnemonic := `{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Shimmering "},{"type":"text","text":"droplets","marks":[{"type":"bold"},{"type":"link","attrs":{"href":"https://secret-url.example/droplets"}}]},{"type":"text","text":" 雫の形"}]}]}`

	kID := seedTestKanji(t, wq, "kan_rt_fts", "雫", 11, sql.NullInt64{}, sql.NullInt64{}, sql.NullInt64{}, sql.NullString{})
	if _, err := wq.UpsertKanjiTranslation(ctx, sqlcgen.UpsertKanjiTranslationParams{
		KanjiID:         kID,
		Locale:          "en",
		MeaningMnemonic: richKanjiMeaning,
		ReadingMnemonic: richKanjiReading,
		EtymologyNote:   richKanjiEtymology,
	}); err != nil {
		t.Fatalf("UpsertKanjiTranslation: %v", err)
	}
	rID := seedTestRadical(t, wq, "rad_rt_fts", "drop-rt", sql.NullString{String: "氵", Valid: true}, sql.NullInt64{}, 3, "さんずい")
	if _, err := wq.UpsertRadicalTranslation(ctx, sqlcgen.UpsertRadicalTranslationParams{
		RadicalID: rID,
		Locale:    "en",
		Name:      "Drops",
		Mnemonic:  richRadMnemonic,
	}); err != nil {
		t.Fatalf("UpsertRadicalTranslation: %v", err)
	}

	if err := database.WriteTx(ctx, func(txQ *sqlcgen.Queries) error {
		if err := search.SyncKanjiFTS(ctx, txQ, kID); err != nil {
			return err
		}
		return search.SyncRadicalFTS(ctx, txQ, rID)
	}); err != nil {
		t.Fatalf("sync rich FTS: %v", err)
	}

	// Visible prose (English & Japanese, bold, italic, link text, table cells) IS searchable.
	for _, tc := range []struct {
		query string
		want  string
	}{
		{query: "waterfall", want: "kan_rt_fts"},
		{query: "mnemonic:京都", want: "kan_rt_fts"},
		{query: "suikan", want: "kan_rt_fts"},
		{query: "ety:Oraclebone", want: "kan_rt_fts"},
	} {
		if rows := execCompiledKanjiSearch(t, rq, tc.query); len(rows) != 1 || rows[0].PublicID != tc.want {
			t.Errorf("kanji rich FTS query %q = %+v, want [%s]", tc.query, rows, tc.want)
		}
	}
	for _, query := range []string{"droplets", "Shimmering", "雫の形"} {
		if rows := execCompiledRadicalSearch(t, rq, query); len(rows) != 1 || rows[0].PublicID != "rad_rt_fts" {
			t.Errorf("radical rich FTS query %q = %+v, want [rad_rt_fts]", query, rows)
		}
	}

	// JSON keys, AST node/mark names, and link URLs MUST NOT be indexed.
	for _, forbidden := range []string{"paragraph", "marks", "href", "https", "secret", "tableCell", "tableRow"} {
		if rows := execCompiledKanjiSearch(t, rq, forbidden); len(rows) != 0 {
			t.Errorf("kanji FTS leaked JSON token %q: %+v", forbidden, rows)
		}
		if rows := execCompiledRadicalSearch(t, rq, forbidden); len(rows) != 0 {
			t.Errorf("radical FTS leaked JSON token %q: %+v", forbidden, rows)
		}
	}
}
