package db

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
)

func seedSuggestionFixture(ctx context.Context, t *testing.T, d *DB) (l2ID, kanjiSeiID int64, vocabIDs map[string]int64) {
	t.Helper()
	wq := d.WriteQueries()

	var userID, rootID, ch1ID, l1ID, ch2ID, l3ID int64
	if err := d.writer.QueryRowContext(ctx, `
		INSERT INTO users (public_id, username, username_norm, global_role, password_hash)
		VALUES ('usrSug0000000001', 'bob', 'bob', 'user', 'hash') RETURNING id`).Scan(&userID); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	if err := d.writer.QueryRowContext(ctx, `
		INSERT INTO collections (public_id, owner_user_id, visibility, title, primary_locale, default_include_components, default_skip_earlier_items)
		VALUES ('colSugRoot000001', ?, 'private', 'Course', 'en', 'none', 1) RETURNING id`, userID).Scan(&rootID); err != nil {
		t.Fatalf("seed root: %v", err)
	}
	if err := d.writer.QueryRowContext(ctx, `
		INSERT INTO collections (public_id, owner_user_id, parent_collection_id, sort_order, title)
		VALUES ('colSugCh10000001', ?, ?, 0, 'Ch1') RETURNING id`, userID, rootID).Scan(&ch1ID); err != nil {
		t.Fatalf("seed ch1: %v", err)
	}
	if err := d.writer.QueryRowContext(ctx, `
		INSERT INTO collections (public_id, owner_user_id, parent_collection_id, sort_order, title)
		VALUES ('colSugL100000001', ?, ?, 0, 'L1') RETURNING id`, userID, ch1ID).Scan(&l1ID); err != nil {
		t.Fatalf("seed l1: %v", err)
	}
	if err := d.writer.QueryRowContext(ctx, `
		INSERT INTO collections (public_id, owner_user_id, parent_collection_id, sort_order, title)
		VALUES ('colSugL200000001', ?, ?, 1, 'L2') RETURNING id`, userID, ch1ID).Scan(&l2ID); err != nil {
		t.Fatalf("seed l2: %v", err)
	}
	if err := d.writer.QueryRowContext(ctx, `
		INSERT INTO collections (public_id, owner_user_id, parent_collection_id, sort_order, title)
		VALUES ('colSugCh20000001', ?, ?, 1, 'Ch2') RETURNING id`, userID, rootID).Scan(&ch2ID); err != nil {
		t.Fatalf("seed ch2: %v", err)
	}
	if err := d.writer.QueryRowContext(ctx, `
		INSERT INTO collections (public_id, owner_user_id, parent_collection_id, sort_order, title)
		VALUES ('colSugL300000001', ?, ?, 0, 'L3') RETURNING id`, userID, ch2ID).Scan(&l3ID); err != nil {
		t.Fatalf("seed l3: %v", err)
	}

	kanjiIDs := make(map[string]int64)
	for i, ch := range []string{"生", "学", "先", "高", "今"} {
		e, err := wq.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{
			PublicID: fmt.Sprintf("kanSug%010d", i+1), Kind: "kanji",
		})
		if err != nil {
			t.Fatalf("create kanji entry %s: %v", ch, err)
		}
		if _, err := d.writer.ExecContext(ctx, `INSERT INTO kanji (id, character, stroke_count) VALUES (?, ?, 5)`, e.ID, ch); err != nil {
			t.Fatalf("insert kanji %s: %v", ch, err)
		}
		kanjiIDs[ch] = e.ID
	}
	kanjiSeiID = kanjiIDs["生"]

	// Place 学 in root, 生 in l1, 先 in l2, 高 in l3 (later sibling subtree, excluded from l2).
	place := func(colID, entryID, sortOrder int64) {
		if _, err := wq.InsertCollectionItem(ctx, sqlcgen.InsertCollectionItemParams{
			CollectionID: colID, EntryID: entryID, SortOrder: sortOrder, ReadingSelectionMode: "all_except_hidden", CreatedAt: 1, UpdatedAt: 1,
		}); err != nil {
			t.Fatalf("place item: %v", err)
		}
	}
	place(rootID, kanjiIDs["学"], 0)
	place(l1ID, kanjiIDs["生"], 0)
	place(l2ID, kanjiIDs["先"], 0)
	place(l3ID, kanjiIDs["高"], 0)

	type seedV struct {
		key         string
		form        string
		reading     string
		isCommon    int64
		usuallyKana int64
		freq        int64
		kanji       []string
		seiReading  string
		seiOkuri    string
		seiType     string
		isIrregular int64
	}
	specs := []seedV{
		{key: "gakusei", form: "学生", reading: "がくせい", isCommon: 1, freq: 100, kanji: []string{"学", "生"}, seiReading: "せい", seiType: "on"},
		{key: "sensei", form: "先生", reading: "せんせい", isCommon: 1, freq: 200, kanji: []string{"先", "生"}, seiReading: "せい", seiType: "on"},
		{key: "ikiru", form: "生きる", reading: "いきる", isCommon: 1, freq: 150, kanji: []string{"生"}, seiReading: "い", seiOkuri: "きる", seiType: "kun"},
		{key: "ikasu", form: "生かす", reading: "いかす", isCommon: 1, freq: 500, kanji: []string{"生"}, seiReading: "い", seiOkuri: "かす", seiType: "kun"},
		{key: "umareru", form: "生まれる", reading: "うまれる", isCommon: 1, usuallyKana: 1, freq: 120, kanji: []string{"生"}, seiReading: "う", seiOkuri: "まれる", seiType: "kun"},
		{key: "kousei", form: "高生", reading: "こうせい", isCommon: 1, freq: 300, kanji: []string{"高", "生"}, seiReading: "せい", seiType: "on"},
		{key: "kyou", form: "生今", reading: "きょう", isCommon: 1, freq: 50, kanji: []string{"生", "今"}, seiReading: "きょう", isIrregular: 1},
	}

	vocabIDs = make(map[string]int64, len(specs))
	for i, sp := range specs {
		ve, err := wq.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{
			PublicID: fmt.Sprintf("vocSug%010d", i+1), Kind: "vocab",
		})
		if err != nil {
			t.Fatalf("create vocab %s: %v", sp.key, err)
		}
		if _, err := wq.CreateVocab(ctx, sqlcgen.CreateVocabParams{
			ID: ve.ID, DisplayForm: sp.form, PrimaryReading: sp.reading,
			IsCommon: sp.isCommon, UsuallyKana: sp.usuallyKana,
			FrequencyRank: sql.NullInt64{Int64: sp.freq, Valid: true}, FrequencySortKey: sp.freq,
		}); err != nil {
			t.Fatalf("create vocab row %s: %v", sp.key, err)
		}
		vf, err := wq.InsertVocabForm(ctx, sqlcgen.InsertVocabFormParams{
			VocabID: ve.ID, Form: sp.form, IsPrimary: 1, IsCommon: sp.isCommon, InfoTags: "[]", PriorityTags: "[]", SortOrder: 0,
		})
		if err != nil {
			t.Fatalf("insert vocab form %s: %v", sp.key, err)
		}
		vr, err := wq.InsertVocabReading(ctx, sqlcgen.InsertVocabReadingParams{
			VocabID: ve.ID, Reading: sp.reading, IsPrimary: 1, IsCommon: sp.isCommon, InfoTags: "[]", PriorityTags: "[]", SortOrder: 0,
		})
		if err != nil {
			t.Fatalf("insert vocab reading %s: %v", sp.key, err)
		}
		for idx, kch := range sp.kanji {
			if err := wq.InsertVocabKanji(ctx, sqlcgen.InsertVocabKanjiParams{
				VocabID: ve.ID, KanjiID: kanjiIDs[kch], InPrimaryForm: 1, SortOrder: int64(idx),
			}); err != nil {
				t.Fatalf("insert vocab_kanji %s/%s: %v", sp.key, kch, err)
			}
		}
		if err := wq.UpsertVocabFurigana(ctx, sqlcgen.UpsertVocabFuriganaParams{
			VocabID: ve.ID, FormID: vf.ID, ReadingID: vr.ID,
			SegmentsJson: `[{"ruby":"` + sp.form + `","rt":"` + sp.reading + `"}]`,
			Source:       "jmdict_furigana", IsIrregular: sp.isIrregular,
		}); err != nil {
			t.Fatalf("insert furigana %s: %v", sp.key, err)
		}
		var rType sql.NullString
		if sp.seiType != "" {
			rType = sql.NullString{String: sp.seiType, Valid: true}
		}
		if err := wq.InsertVocabKanjiReading(ctx, sqlcgen.InsertVocabKanjiReadingParams{
			VocabID: ve.ID, FormID: vf.ID, ReadingID: vr.ID,
			KanjiID: kanjiSeiID, CharIndex: 0,
			ReadingKana: sp.seiReading, ReadingNorm: sp.seiReading, Okurigana: sp.seiOkuri,
			ReadingType: rType, IsIrregular: sp.isIrregular, InPrimaryPair: 1, Source: "jmdict_furigana",
		}); err != nil {
			t.Fatalf("insert vocab_kanji_reading %s: %v", sp.key, err)
		}
		if err := wq.InsertVocabFTS(ctx, sqlcgen.InsertVocabFTSParams{
			Rowid: ve.ID, Forms: sp.form, FormsChars: sp.form, ReadingsKana: sp.reading,
		}); err != nil {
			t.Fatalf("insert vocab_fts %s: %v", sp.key, err)
		}
		vocabIDs[sp.key] = ve.ID
	}

	return l2ID, kanjiSeiID, vocabIDs
}

func TestVocabSuggestionsQueriesAndPlans(t *testing.T) {
	ctx := t.Context()
	d, err := Open(ctx, filepath.Join(t.TempDir(), "suggestions.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if err := d.Migrate(ctx); err != nil {
		t.Fatalf("Migrate: %v", err)
	}

	l2ID, kanjiSeiID, v := seedSuggestionFixture(ctx, t, d)
	rq := d.ReadQueries()

	// 1. Pre-order deck tree scope kanji IDs on l2 must include root(学), l1(生), l2(先), and exclude l3(高).
	scopeIDs, err := rq.ListDeckTreeScopeKanjiIDs(ctx, l2ID)
	if err != nil {
		t.Fatalf("ListDeckTreeScopeKanjiIDs: %v", err)
	}
	if len(scopeIDs) != 3 {
		t.Fatalf("ListDeckTreeScopeKanjiIDs len = %d (%v), want 3", len(scopeIDs), scopeIDs)
	}

	// 2. Deck-scoped suggestions exclude 高生 (later sibling), 今生 (outside), and 生まれる (usually_kana=1).
	deckRows, err := rq.ListDeckKanjiVocabSuggestions(ctx, sqlcgen.ListDeckKanjiVocabSuggestionsParams{
		CollectionID: l2ID, KanjiID: kanjiSeiID, Limit: 20,
	})
	if err != nil {
		t.Fatalf("ListDeckKanjiVocabSuggestions: %v", err)
	}
	gotIDs := make([]int64, 0, len(deckRows))
	for _, r := range deckRows {
		gotIDs = append(gotIDs, r.ID)
	}
	wantDeck := []int64{v["gakusei"], v["ikiru"], v["sensei"], v["ikasu"]}
	if !slices.Equal(gotIDs, wantDeck) {
		t.Fatalf("deck suggestions = %v, want %v", gotIDs, wantDeck)
	}

	deckCount, err := rq.CountDeckKanjiVocabSuggestions(ctx, sqlcgen.CountDeckKanjiVocabSuggestionsParams{
		CollectionID: l2ID, KanjiID: kanjiSeiID,
	})
	if err != nil || deckCount != int64(len(wantDeck)) {
		t.Fatalf("CountDeckKanjiVocabSuggestions = (%d, %v), want (%d, nil)", deckCount, err, len(wantDeck))
	}

	// 3. Reading + okurigana disambiguation: い + きる matches 生きる only, not 生かす.
	okuriRows, err := rq.ListDeckKanjiVocabSuggestions(ctx, sqlcgen.ListDeckKanjiVocabSuggestionsParams{
		CollectionID: l2ID, KanjiID: kanjiSeiID,
		ReadingNorm: sql.NullString{String: "い", Valid: true},
		Okurigana:   sql.NullString{String: "きる", Valid: true},
		Limit:       20,
	})
	if err != nil || len(okuriRows) != 1 || okuriRows[0].ID != v["ikiru"] {
		t.Fatalf("okurigana filter = (%+v, %v), want [ikiru=%d]", okuriRows, err, v["ikiru"])
	}

	// 4. Stem-only reading filter (okurigana NULL) matches both 生きる and 生かす.
	stemRows, err := rq.ListDeckKanjiVocabSuggestions(ctx, sqlcgen.ListDeckKanjiVocabSuggestionsParams{
		CollectionID: l2ID, KanjiID: kanjiSeiID,
		ReadingNorm: sql.NullString{String: "い", Valid: true},
		Limit:       20,
	})
	if err != nil || len(stemRows) != 2 {
		t.Fatalf("stem filter = (%+v, %v), want 2 rows", stemRows, err)
	}

	// 5. include_usually_kana = 1 reveals 生まれる.
	allKanaRows, err := rq.ListDeckKanjiVocabSuggestions(ctx, sqlcgen.ListDeckKanjiVocabSuggestionsParams{
		CollectionID: l2ID, KanjiID: kanjiSeiID,
		IncludeUsuallyKana: sql.NullInt64{Int64: 1, Valid: true},
		Limit:              20,
	})
	if err != nil || len(allKanaRows) != 5 {
		t.Fatalf("include_usually_kana = (%+v, %v), want 5 rows", allKanaRows, err)
	}

	// 6. All-scope irregular_only = 1 matches kyou.
	irregRows, err := rq.ListKanjiVocabSuggestions(ctx, sqlcgen.ListKanjiVocabSuggestionsParams{
		KanjiID: kanjiSeiID, IrregularOnly: sql.NullInt64{Int64: 1, Valid: true}, Limit: 20,
	})
	if err != nil || len(irregRows) != 1 || irregRows[0].ID != v["kyou"] {
		t.Fatalf("irregular_only = (%+v, %v), want [kyou=%d]", irregRows, err, v["kyou"])
	}

	// 7. FTS search inside deck & all scopes.
	ftsDeck, err := rq.SearchDeckKanjiVocabSuggestions(ctx, sqlcgen.SearchDeckKanjiVocabSuggestionsParams{
		CollectionID: l2ID, KanjiID: kanjiSeiID, FtsQuery: "がくせい", Limit: 20,
	})
	if err != nil || len(ftsDeck) != 1 || ftsDeck[0].ID != v["gakusei"] {
		t.Fatalf("SearchDeckKanjiVocabSuggestions = (%+v, %v), want [gakusei]", ftsDeck, err)
	}
	ftsAll, err := rq.SearchKanjiVocabSuggestions(ctx, sqlcgen.SearchKanjiVocabSuggestionsParams{
		KanjiID: kanjiSeiID, FtsQuery: "こうせい", Limit: 20,
	})
	if err != nil || len(ftsAll) != 1 || ftsAll[0].ID != v["kousei"] {
		t.Fatalf("SearchKanjiVocabSuggestions = (%+v, %v), want [kousei]", ftsAll, err)
	}

	// 8. Reading counts match.
	deckCounts, err := rq.ListDeckKanjiVocabReadingCounts(ctx, sqlcgen.ListDeckKanjiVocabReadingCountsParams{
		CollectionID: l2ID, KanjiID: kanjiSeiID,
	})
	if err != nil || len(deckCounts) != 3 {
		t.Fatalf("ListDeckKanjiVocabReadingCounts = (%+v, %v), want 3 groups (せい=2, い+きる=1, い+かす=1)", deckCounts, err)
	}
	allCounts, err := rq.ListKanjiVocabReadingCounts(ctx, sqlcgen.ListKanjiVocabReadingCountsParams{
		KanjiID: kanjiSeiID,
	})
	if err != nil || len(allCounts) != 4 {
		t.Fatalf("ListKanjiVocabReadingCounts = (%+v, %v), want 4 groups", allCounts, err)
	}

	// 9. Keyset pagination across deck suggestions.
	page1, err := rq.ListDeckKanjiVocabSuggestions(ctx, sqlcgen.ListDeckKanjiVocabSuggestionsParams{
		CollectionID: l2ID, KanjiID: kanjiSeiID, Limit: 2,
	})
	if err != nil || len(page1) != 2 {
		t.Fatalf("page1 = (%+v, %v), want 2 rows", page1, err)
	}
	last := page1[1]
	page2, err := rq.ListDeckKanjiVocabSuggestions(ctx, sqlcgen.ListDeckKanjiVocabSuggestionsParams{
		CollectionID: l2ID, KanjiID: kanjiSeiID,
		CursorID:       sql.NullInt64{Int64: last.ID, Valid: true},
		CursorIsCommon: sql.NullInt64{Int64: last.IsCommon, Valid: true},
		CursorFreqKey:  sql.NullInt64{Int64: last.FrequencySortKey, Valid: true},
		Limit:          2,
	})
	if err != nil || len(page2) != 2 {
		t.Fatalf("page2 = (%+v, %v), want 2 rows", page2, err)
	}
	gotPaged := []int64{page1[0].ID, page1[1].ID, page2[0].ID, page2[1].ID}
	if !slices.Equal(gotPaged, wantDeck) {
		t.Fatalf("paged suggestions = %v, want %v", gotPaged, wantDeck)
	}

	// 10. EXPLAIN QUERY PLAN checks (zero full-table scans on vocab / collection_items).
	assertExplainUsesIndex := func(name, query string, args []any, mustContain []string, mustNotContain []string) {
		t.Helper()
		rows, err := d.reader.QueryContext(ctx, "EXPLAIN QUERY PLAN "+query, args...)
		if err != nil {
			t.Fatalf("%s: EXPLAIN QUERY PLAN: %v", name, err)
		}
		defer rows.Close()
		var lines []string
		for rows.Next() {
			var id, parent, notused int
			var detail string
			if err := rows.Scan(&id, &parent, &notused, &detail); err != nil {
				t.Fatalf("%s: scan plan: %v", name, err)
			}
			lines = append(lines, detail)
		}
		if err := rows.Err(); err != nil {
			t.Fatalf("%s: plan rows err: %v", name, err)
		}
		joined := strings.Join(lines, "\n")
		t.Logf("EQP [%s]:\n%s", name, joined)
		for _, want := range mustContain {
			if !strings.Contains(joined, want) {
				t.Errorf("%s: expected plan to contain %q, got:\n%s", name, want, joined)
			}
		}
		for _, forbid := range mustNotContain {
			if strings.Contains(joined, forbid) {
				t.Errorf("%s: expected plan NOT to contain %q, got:\n%s", name, forbid, joined)
			}
		}
	}

	assertExplainUsesIndex(
		"ListKanjiVocabSuggestions(reading+okuri)",
		`SELECT v.id FROM vocab_kanji vk JOIN vocab v ON v.id = vk.vocab_id
		 WHERE vk.kanji_id = ?1 AND vk.in_primary_form = 1 AND v.usually_kana = 0
		   AND EXISTS (SELECT 1 FROM vocab_kanji_readings vkr WHERE vkr.kanji_id = ?1 AND vkr.vocab_id = v.id AND vkr.in_primary_pair = 1 AND vkr.reading_norm = ?2 AND vkr.okurigana = ?3)
		 ORDER BY v.is_common DESC, v.frequency_sort_key ASC, v.id ASC LIMIT 20`,
		[]any{kanjiSeiID, "い", "きる"},
		[]string{"idx_vocab_kanji_kanji", "idx_vocab_kanji_readings_kanji_norm_okuri"},
		[]string{"SCAN vocab\n", "SCAN v\n", "SCAN collection_items"},
	)

	assertExplainUsesIndex(
		"ListKanjiVocabSuggestions(irregular_only)",
		`SELECT v.id FROM vocab_kanji vk JOIN vocab v ON v.id = vk.vocab_id
		 WHERE vk.kanji_id = ?1 AND vk.in_primary_form = 1 AND v.usually_kana = 0
		   AND EXISTS (SELECT 1 FROM vocab_kanji_readings vkr WHERE vkr.kanji_id = ?1 AND vkr.vocab_id = v.id AND vkr.in_primary_pair = 1 AND vkr.is_irregular = 1)
		 ORDER BY v.is_common DESC, v.frequency_sort_key ASC, v.id ASC LIMIT 20`,
		[]any{kanjiSeiID},
		[]string{"idx_vocab_kanji_kanji", "idx_vocab_kanji_readings_kanji_irregular"},
		[]string{"SCAN vocab\n", "SCAN v\n"},
	)

	assertExplainUsesIndex(
		"ListDeckKanjiVocabSuggestions",
		`WITH RECURSIVE
		 ancestors(id, depth) AS (
		   SELECT id, 0 FROM collections WHERE id = ?2
		   UNION ALL
		   SELECT c.parent_collection_id, a.depth + 1 FROM collections c JOIN ancestors a ON c.id = a.id
		   WHERE c.parent_collection_id IS NOT NULL AND a.depth < 32
		 ),
		 root_node(id) AS (
		   SELECT c.id FROM collections c JOIN ancestors a ON a.id = c.id WHERE c.parent_collection_id IS NULL LIMIT 1
		 ),
		 tree(id, tree_path, depth) AS (
		   SELECT c.id, '' AS tree_path, 0 AS depth FROM collections c JOIN root_node r ON r.id = c.id
		   UNION ALL
		   SELECT c.id, CASE WHEN t.tree_path = '' THEN printf('%012d', COALESCE(c.sort_order, 0)) ELSE t.tree_path || '/' || printf('%012d', COALESCE(c.sort_order, 0)) END, t.depth + 1
		   FROM collections c JOIN tree t ON c.parent_collection_id = t.id WHERE t.depth < 32
		 ),
		 target(target_path) AS (SELECT tr.tree_path FROM tree tr WHERE tr.id = ?2),
		 allowed_kanji(kanji_id) AS (
		   SELECT ?1
		   UNION
		   SELECT ci.entry_id FROM tree t CROSS JOIN target JOIN collection_items ci ON ci.collection_id = t.id JOIN lexicon_entries le ON le.id = ci.entry_id AND le.kind = 'kanji'
		   WHERE t.tree_path <= target.target_path
		 )
		 SELECT v.id FROM vocab_kanji vk JOIN vocab v ON v.id = vk.vocab_id
		 WHERE vk.kanji_id = ?1 AND vk.in_primary_form = 1 AND v.usually_kana = 0
		   AND NOT EXISTS (SELECT 1 FROM vocab_kanji vk_req WHERE vk_req.vocab_id = v.id AND vk_req.in_primary_form = 1 AND vk_req.kanji_id NOT IN (SELECT ak.kanji_id FROM allowed_kanji ak))
		 ORDER BY v.is_common DESC, v.frequency_sort_key ASC, v.id ASC LIMIT 20`,
		[]any{kanjiSeiID, l2ID},
		[]string{"idx_vocab_kanji_kanji"},
		[]string{"SCAN vocab\n", "SCAN v\n", "SCAN collection_items"},
	)

	assertExplainUsesIndex(
		"ListCollectionItemChildren",
		`SELECT ci.entry_id FROM collection_items ci WHERE ci.collection_id = ?1 AND ci.parent_entry_id = ?2 ORDER BY ci.sort_order ASC`,
		[]any{l2ID, kanjiSeiID},
		[]string{"idx_collection_items_collection_parent_sort"},
		[]string{"SCAN collection_items"},
	)
}

func BenchmarkListDeckKanjiVocabSuggestions(b *testing.B) {
	ctx := b.Context()
	d, err := Open(ctx, filepath.Join(b.TempDir(), "bench_suggestions.db"))
	if err != nil {
		b.Fatalf("Open: %v", err)
	}
	b.Cleanup(func() { _ = d.Close() })
	if err := d.Migrate(ctx); err != nil {
		b.Fatalf("Migrate: %v", err)
	}

	// Seed 1,000 kanji across a 10-lesson tree and 10,000 vocab.
	// Seed users/collections/kanji base rows via d.writer BEFORE WriteTx because
	// d.writer has MaxOpenConns(1) and cannot re-enter the pool inside WriteTx.
	var userID, rootID int64
	if err := d.writer.QueryRowContext(ctx, `
		INSERT INTO users (public_id, username, username_norm, global_role, password_hash)
		VALUES ('usrBnc0000000001', 'bench', 'bench', 'user', 'hash') RETURNING id`).Scan(&userID); err != nil {
		b.Fatalf("seed user: %v", err)
	}
	if err := d.writer.QueryRowContext(ctx, `
		INSERT INTO collections (public_id, owner_user_id, visibility, title, primary_locale, default_include_components, default_skip_earlier_items)
		VALUES ('colBncRoot000001', ?, 'private', 'Bench Root', 'en', 'none', 1) RETURNING id`, userID).Scan(&rootID); err != nil {
		b.Fatalf("seed root: %v", err)
	}
	lessons := make([]int64, 10)
	for i := range 10 {
		if err := d.writer.QueryRowContext(ctx, `
			INSERT INTO collections (public_id, owner_user_id, parent_collection_id, sort_order, title)
			VALUES (?, ?, ?, ?, ?) RETURNING id`,
			fmt.Sprintf("colBncL%09d", i), userID, rootID, i, fmt.Sprintf("L%d", i),
		).Scan(&lessons[i]); err != nil {
			b.Fatalf("seed lesson %d: %v", i, err)
		}
	}
	targetColID := lessons[8]

	var targetKanjiID int64
	if err := d.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		kanjiIDs := make([]int64, 1000)
		for i := range 1000 {
			e, err := q.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{
				PublicID: fmt.Sprintf("kanBnc%010d", i), Kind: "kanji",
			})
			if err != nil {
				return err
			}
			ch := string(rune(0x4E00 + i))
			if _, err := q.CreateKanji(ctx, sqlcgen.CreateKanjiParams{
				ID: e.ID, Character: ch, StrokeCount: 6,
			}); err != nil {
				return err
			}
			kanjiIDs[i] = e.ID
			colID := lessons[i%10]
			if _, err := q.InsertCollectionItem(ctx, sqlcgen.InsertCollectionItemParams{
				CollectionID: colID, EntryID: e.ID, SortOrder: int64(i / 10),
				ReadingSelectionMode: "all_except_hidden", CreatedAt: 1, UpdatedAt: 1,
			}); err != nil {
				return err
			}
		}
		targetKanjiID = kanjiIDs[0]

		for i := range 10000 {
			ve, err := q.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{
				PublicID: fmt.Sprintf("vocBnc%010d", i), Kind: "vocab",
			})
			if err != nil {
				return err
			}
			k1 := kanjiIDs[i%100] // heavy fan-in on first 100 kanji (~100 vocab each)
			k2 := kanjiIDs[(i*7+1)%1000]
			if _, err := q.CreateVocab(ctx, sqlcgen.CreateVocabParams{
				ID: ve.ID, DisplayForm: fmt.Sprintf("語%d", i), PrimaryReading: fmt.Sprintf("ご%d", i),
				IsCommon: int64(i % 2), FrequencySortKey: int64(i + 1),
			}); err != nil {
				return err
			}
			vf, err := q.InsertVocabForm(ctx, sqlcgen.InsertVocabFormParams{
				VocabID: ve.ID, Form: fmt.Sprintf("語%d", i), IsPrimary: 1, InfoTags: "[]", PriorityTags: "[]", SortOrder: 0,
			})
			if err != nil {
				return err
			}
			vr, err := q.InsertVocabReading(ctx, sqlcgen.InsertVocabReadingParams{
				VocabID: ve.ID, Reading: fmt.Sprintf("ご%d", i), IsPrimary: 1, InfoTags: "[]", PriorityTags: "[]", SortOrder: 0,
			})
			if err != nil {
				return err
			}
			if err := q.InsertVocabKanji(ctx, sqlcgen.InsertVocabKanjiParams{
				VocabID: ve.ID, KanjiID: k1, InPrimaryForm: 1, SortOrder: 0,
			}); err != nil {
				return err
			}
			if k2 != k1 {
				if err := q.InsertVocabKanji(ctx, sqlcgen.InsertVocabKanjiParams{
					VocabID: ve.ID, KanjiID: k2, InPrimaryForm: 1, SortOrder: 1,
				}); err != nil {
					return err
				}
			}
			if err := q.UpsertVocabFurigana(ctx, sqlcgen.UpsertVocabFuriganaParams{
				VocabID: ve.ID, FormID: vf.ID, ReadingID: vr.ID,
				SegmentsJson: `[]`, Source: "heuristic", IsIrregular: 0,
			}); err != nil {
				return err
			}
			if err := q.InsertVocabKanjiReading(ctx, sqlcgen.InsertVocabKanjiReadingParams{
				VocabID: ve.ID, FormID: vf.ID, ReadingID: vr.ID,
				KanjiID: k1, CharIndex: 0, ReadingKana: "せい", ReadingNorm: "せい",
				ReadingType: sql.NullString{String: "on", Valid: true},
				IsIrregular: 0, InPrimaryPair: 1, Source: "heuristic",
			}); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		b.Fatalf("seed benchmark db: %v", err)
	}

	rq := d.ReadQueries()
	b.ResetTimer()
	for b.Loop() {
		rows, err := rq.ListDeckKanjiVocabSuggestions(ctx, sqlcgen.ListDeckKanjiVocabSuggestionsParams{
			CollectionID: targetColID,
			KanjiID:      targetKanjiID,
			Limit:        30,
		})
		if err != nil {
			b.Fatalf("ListDeckKanjiVocabSuggestions: %v", err)
		}
		if len(rows) == 0 {
			b.Fatal("expected non-empty benchmark results")
		}
	}
}
