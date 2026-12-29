package search_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/vulpeculaconst/momiji/internal/db"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/search"
)

func TestCompileVocabQuery(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantSub   []string
		wantExact string
		wantKana  string
	}{
		{
			name:  "empty",
			input: "   ",
		},
		{
			name:      "kanji compound",
			input:     "学校",
			wantSub:   []string{`forms_chars : "学 校"`, `forms : "学校"*`, `search_forms : "学校"*`},
			wantExact: "学校",
		},
		{
			name:      "mixed kanji and kana",
			input:     "食べる",
			wantSub:   []string{`forms_chars : "食 べ る"`, `forms : "食べる"*`},
			wantExact: "食べる",
		},
		{
			name:      "hiragana reading",
			input:     "たべる",
			wantSub:   []string{`readings_kana : "たべる"*`, `readings_romaji : "taberu"*`},
			wantExact: "たべる",
			wantKana:  "たべる",
		},
		{
			name:      "katakana loanword",
			input:     "コーヒー",
			wantSub:   []string{`readings_kana : "こーひー"*`, `readings_kana : "コーヒー"*`},
			wantExact: "コーヒー",
			wantKana:  "こーひー",
		},
		{
			name:     "romaji single word",
			input:    "taberu",
			wantSub:  []string{`{glosses_primary glosses_secondary mnemonics usage_notes tags} : "taberu"*`, `readings_romaji : "taberu"*`, `readings_kana : "たべる"*`},
			wantKana: "たべる",
		},
		{
			name:    "english phrase",
			input:   "to eat",
			wantSub: []string{`{glosses_primary glosses_secondary mnemonics usage_notes tags} : ("to"* AND "eat"*)`},
		},
		{
			name:    "german umlaut",
			input:   "Bücher",
			wantSub: []string{`{glosses_primary glosses_secondary mnemonics usage_notes tags} : "bücher"*`},
		},
		{
			name:    "single char ASCII skips prefix wildcard",
			input:   "a b",
			wantSub: []string{`("a" AND "b")`},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := search.CompileVocabQuery(tc.input)
			if tc.input == "   " {
				if got.FTSQuery != "" {
					t.Fatalf("expected empty FTSQuery, got %+v", got)
				}
				return
			}
			for _, sub := range tc.wantSub {
				if !strings.Contains(got.FTSQuery, sub) {
					t.Errorf("CompileVocabQuery(%q).FTSQuery = %q, missing %q", tc.input, got.FTSQuery, sub)
				}
			}
			if got.ExactText != tc.wantExact {
				t.Errorf("ExactText = %q, want %q", got.ExactText, tc.wantExact)
			}
			if got.ExactKana != tc.wantKana {
				t.Errorf("ExactKana = %q, want %q", got.ExactKana, tc.wantKana)
			}
		})
	}
}

func TestHasNonVocabQualifier(t *testing.T) {
	yes := []string{"on:ka", "kun:みず", "jlpt:5", "grade:1", "strokes:4", "kangxi:85", "pos:hen", "slug:water", "name:water"}
	for _, q := range yes {
		if !search.HasNonVocabQualifier(q) {
			t.Errorf("HasNonVocabQualifier(%q) = false, want true", q)
		}
	}
	no := []string{"", "water", "学校", "tag:jlpt", "tag:food water", "taberu"}
	for _, q := range no {
		if search.HasNonVocabQualifier(q) {
			t.Errorf("HasNonVocabQualifier(%q) = true, want false", q)
		}
	}
}

func TestVocabFTSLiveExecutionAndEdgeCases(t *testing.T) {
	ctx := t.Context()
	database, err := db.Open(ctx, filepath.Join(t.TempDir(), "vocab_fts_live.db"))
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })
	if err := database.Migrate(ctx); err != nil {
		t.Fatalf("db.Migrate: %v", err)
	}

	seed := func(pubID, form, searchOnlyForm, reading, enGloss, deGloss, tagKey, tagVal string) int64 {
		t.Helper()
		var id int64
		if err := database.WriteTx(ctx, func(q *sqlcgen.Queries) error {
			e, err := q.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{PublicID: pubID, Kind: "vocab"})
			if err != nil {
				return err
			}
			id = e.ID
			if _, err := q.CreateVocab(ctx, sqlcgen.CreateVocabParams{
				ID: e.ID, DisplayForm: form, PrimaryReading: reading, IsCommon: 1, FrequencySortKey: 100, PosMask: 1,
			}); err != nil {
				return err
			}
			if _, err := q.InsertVocabForm(ctx, sqlcgen.InsertVocabFormParams{
				VocabID: e.ID, Form: form, IsPrimary: 1, IsCommon: 1, InfoTags: "[]", PriorityTags: "[]", SortOrder: 0,
			}); err != nil {
				return err
			}
			if searchOnlyForm != "" {
				if _, err := q.InsertVocabForm(ctx, sqlcgen.InsertVocabFormParams{
					VocabID: e.ID, Form: searchOnlyForm, IsPrimary: 0, IsCommon: 0, IsSearchOnly: 1, InfoTags: `["sK"]`, PriorityTags: "[]", SortOrder: 1,
				}); err != nil {
					return err
				}
			}
			if _, err := q.InsertVocabReading(ctx, sqlcgen.InsertVocabReadingParams{
				VocabID: e.ID, Reading: reading, IsPrimary: 1, IsCommon: 1, InfoTags: "[]", PriorityTags: "[]", SortOrder: 0,
			}); err != nil {
				return err
			}
			s, err := q.InsertVocabSense(ctx, sqlcgen.InsertVocabSenseParams{VocabID: e.ID, SortOrder: 0})
			if err != nil {
				return err
			}
			if enGloss != "" {
				if err := q.InsertVocabSenseGloss(ctx, sqlcgen.InsertVocabSenseGlossParams{
					SenseID: s.ID, Locale: "en", Gloss: enGloss, GlossNorm: strings.ToLower(enGloss), SortOrder: 0,
				}); err != nil {
					return err
				}
			}
			if deGloss != "" {
				if err := q.InsertVocabSenseGloss(ctx, sqlcgen.InsertVocabSenseGlossParams{
					SenseID: s.ID, Locale: "de", Gloss: deGloss, GlossNorm: strings.ToLower(deGloss), SortOrder: 1,
				}); err != nil {
					return err
				}
			}
			if tagKey != "" {
				if err := q.InsertEntryTag(ctx, sqlcgen.InsertEntryTagParams{EntryID: e.ID, Key: tagKey, Value: tagVal}); err != nil {
					return err
				}
			}
			return search.SyncVocabFTS(ctx, q, e.ID)
		}); err != nil {
			t.Fatalf("seed %s: %v", pubID, err)
		}
		return id
	}

	eatID := seed("vocLive000000001", "食べる", "喰べる", "たべる", "to eat food", "essen", "topic", "kitchen")
	roadID := seed("vocLive000000002", "道路", "", "どうろ", "road", "Straße", "topic", "travel")
	bookID := seed("vocLive000000003", "本", "", "ほん", "books", "Bücher", "topic", "study")

	run := func(raw string) []int64 {
		t.Helper()
		c := search.CompileVocabQuery(raw)
		if c.FTSQuery == "" {
			return nil
		}
		rows, err := database.ReadQueries().SearchVocabRelevance(ctx, sqlcgen.SearchVocabRelevanceParams{
			FtsQuery:  c.FTSQuery,
			ExactText: c.ExactText,
			ExactKana: c.ExactKana,
			Limit:     20,
		})
		if err != nil {
			t.Fatalf("SearchVocabRelevance(%q) [fts=%q] error: %v", raw, c.FTSQuery, err)
		}
		ids := make([]int64, len(rows))
		for i, r := range rows {
			ids[i] = r.ID
		}
		return ids
	}

	// tag: qualifier without and with free terms
	if got := run("tag:kitchen"); len(got) != 1 || got[0] != eatID {
		t.Fatalf("tag:kitchen = %v, want [%d]", got, eatID)
	}
	if got := run("tag:kitchen eat"); len(got) != 1 || got[0] != eatID {
		t.Fatalf("tag:kitchen eat = %v, want [%d]", got, eatID)
	}
	if got := run("tag:kitchen road"); len(got) != 0 {
		t.Fatalf("tag:kitchen road = %v, want []", got)
	}

	// FTS5 operators & punctuation / control chars must never cause SQLite syntax errors
	for _, tricky := range []string{
		"AND", "OR", "NOT", "NEAR", "eat OR road", "eat AND NOT food", "NEAR/5",
		"---", "!!!", `"`, "*", "()", ":", `foo"bar:baz*()`, "eat\x00food", "\x01\x02\x7f",
	} {
		_ = run(tricky)
	}

	// German umlauts & ß
	if got := run("Bücher"); len(got) != 1 || got[0] != bookID {
		t.Fatalf("Bücher = %v, want [%d]", got, bookID)
	}
	if got := run("Straße"); len(got) != 1 || got[0] != roadID {
		t.Fatalf("Straße = %v, want [%d]", got, roadID)
	}

	// Romaji / kana cross-matching
	if got := run("taberu"); len(got) != 1 || got[0] != eatID {
		t.Fatalf("taberu = %v, want [%d]", got, eatID)
	}
	if got := run("タベル"); len(got) != 1 || got[0] != eatID {
		t.Fatalf("タベル = %v, want [%d]", got, eatID)
	}

	// Search-only form matches via search_forms
	if got := run("喰べる"); len(got) != 1 || got[0] != eatID {
		t.Fatalf("喰べる = %v, want [%d]", got, eatID)
	}
}

func TestSyncAndEnsureVocabFTSPopulated(t *testing.T) {
	ctx := t.Context()
	database, err := db.Open(ctx, filepath.Join(t.TempDir(), "vocab_fts.db"))
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })
	if err := database.Migrate(ctx); err != nil {
		t.Fatalf("db.Migrate: %v", err)
	}

	wq := database.WriteQueries()
	e, err := wq.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{PublicID: "vocFts0000000001", Kind: "vocab"})
	if err != nil {
		t.Fatalf("CreateLexiconEntry: %v", err)
	}
	if _, err := wq.CreateVocab(ctx, sqlcgen.CreateVocabParams{
		ID: e.ID, DisplayForm: "日本語学校", PrimaryReading: "にほんごがっこう", IsCommon: 1, FrequencySortKey: 100, PosMask: 1,
	}); err != nil {
		t.Fatalf("CreateVocab: %v", err)
	}
	if _, err := wq.InsertVocabForm(ctx, sqlcgen.InsertVocabFormParams{
		VocabID: e.ID, Form: "日本語学校", IsPrimary: 1, IsCommon: 1, InfoTags: "[]", PriorityTags: "[]", SortOrder: 0,
	}); err != nil {
		t.Fatalf("InsertVocabForm: %v", err)
	}
	if _, err := wq.InsertVocabReading(ctx, sqlcgen.InsertVocabReadingParams{
		VocabID: e.ID, Reading: "にほんごがっこう", IsPrimary: 1, IsCommon: 1, InfoTags: "[]", PriorityTags: "[]", SortOrder: 0,
	}); err != nil {
		t.Fatalf("InsertVocabReading: %v", err)
	}
	s, err := wq.InsertVocabSense(ctx, sqlcgen.InsertVocabSenseParams{VocabID: e.ID, SortOrder: 0})
	if err != nil {
		t.Fatalf("InsertVocabSense: %v", err)
	}
	if err := wq.InsertVocabSenseGloss(ctx, sqlcgen.InsertVocabSenseGlossParams{
		SenseID: s.ID, Locale: "en", Gloss: "Japanese language school", GlossNorm: "japanese language school", SortOrder: 0,
	}); err != nil {
		t.Fatalf("InsertVocabSenseGloss: %v", err)
	}

	synced, err := search.EnsureVocabFTSPopulated(ctx, database)
	if err != nil || synced != 1 {
		t.Fatalf("EnsureVocabFTSPopulated = (%d, %v), want (1, nil)", synced, err)
	}
	// Repeat is a no-op.
	if synced2, err := search.EnsureVocabFTSPopulated(ctx, database); err != nil || synced2 != 0 {
		t.Fatalf("second EnsureVocabFTSPopulated = (%d, %v), want (0, nil)", synced2, err)
	}

	// Verify CJK substring match on 学校 hits 日本語学校.
	compiled := search.CompileVocabQuery("学校")
	hits, err := database.ReadQueries().SearchVocabRelevance(ctx, sqlcgen.SearchVocabRelevanceParams{
		FtsQuery:  compiled.FTSQuery,
		ExactText: compiled.ExactText,
		ExactKana: compiled.ExactKana,
		Limit:     10,
	})
	if err != nil || len(hits) != 1 || hits[0].ID != e.ID {
		t.Fatalf("SearchVocabRelevance(学校) = (%+v, %v), want [%d]", hits, err, e.ID)
	}

	// DeleteVocabFTS removes row and EnsureVocabFTSPopulated repairs.
	if err := search.DeleteVocabFTS(ctx, wq, e.ID); err != nil {
		t.Fatalf("DeleteVocabFTS: %v", err)
	}
	if synced3, err := search.EnsureVocabFTSPopulated(ctx, database); err != nil || synced3 != 1 {
		t.Fatalf("repair EnsureVocabFTSPopulated = (%d, %v), want (1, nil)", synced3, err)
	}
}

func TestVocabFTSIndexesRichTextPlainTextOnly(t *testing.T) {
	ctx := t.Context()
	database, err := db.Open(ctx, filepath.Join(t.TempDir(), "vocab_fts_richtext.db"))
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })
	if err := database.Migrate(ctx); err != nil {
		t.Fatalf("db.Migrate: %v", err)
	}

	richMeaning := `{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Think of "},{"type":"text","text":"sunshine","marks":[{"type":"bold"}]},{"type":"text","text":" in "},{"type":"text","text":"朝日","marks":[{"type":"link","attrs":{"href":"https://secret-vocab.example/sun"}}]}]}]}`
	richReading := `{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Sounds like "},{"type":"text","text":"asahi","marks":[{"type":"italic"}]}]}]}`
	richUsage := `{"version":1,"type":"doc","content":[{"type":"table","content":[{"type":"tableRow","content":[{"type":"tableHeader","content":[{"type":"paragraph","content":[{"type":"text","text":"Register"}]}]},{"type":"tableCell","content":[{"type":"paragraph","content":[{"type":"text","text":"Poetic"}]}]}]}]}]}`

	var vocabID int64
	if err := database.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		e, err := q.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{PublicID: "vocRT00000000001", Kind: "vocab"})
		if err != nil {
			return err
		}
		vocabID = e.ID
		if _, err := q.CreateVocab(ctx, sqlcgen.CreateVocabParams{
			ID: e.ID, DisplayForm: "朝日", PrimaryReading: "あさひ", IsCommon: 1, FrequencySortKey: 100, PosMask: 1,
		}); err != nil {
			return err
		}
		if _, err := q.InsertVocabForm(ctx, sqlcgen.InsertVocabFormParams{
			VocabID: e.ID, Form: "朝日", IsPrimary: 1, IsCommon: 1, InfoTags: "[]", PriorityTags: "[]", SortOrder: 0,
		}); err != nil {
			return err
		}
		if _, err := q.InsertVocabReading(ctx, sqlcgen.InsertVocabReadingParams{
			VocabID: e.ID, Reading: "あさひ", IsPrimary: 1, IsCommon: 1, InfoTags: "[]", PriorityTags: "[]", SortOrder: 0,
		}); err != nil {
			return err
		}
		if err := q.UpsertVocabTranslation(ctx, sqlcgen.UpsertVocabTranslationParams{
			VocabID:         e.ID,
			Locale:          "en",
			MeaningMnemonic: richMeaning,
			ReadingMnemonic: richReading,
			UsageNote:       richUsage,
		}); err != nil {
			return err
		}
		return search.SyncVocabFTS(ctx, q, e.ID)
	}); err != nil {
		t.Fatalf("seed rich vocab: %v", err)
	}

	run := func(raw string) []int64 {
		t.Helper()
		c := search.CompileVocabQuery(raw)
		rows, err := database.ReadQueries().SearchVocabRelevance(ctx, sqlcgen.SearchVocabRelevanceParams{
			FtsQuery:  c.FTSQuery,
			ExactText: c.ExactText,
			ExactKana: c.ExactKana,
			Limit:     10,
		})
		if err != nil {
			t.Fatalf("SearchVocabRelevance(%q): %v", raw, err)
		}
		ids := make([]int64, len(rows))
		for i, r := range rows {
			ids[i] = r.ID
		}
		return ids
	}

	// Visible prose in mnemonics & usage note table cells IS searchable.
	for _, query := range []string{"sunshine", "asahi", "Poetic", "Register"} {
		if got := run(query); len(got) != 1 || got[0] != vocabID {
			t.Errorf("vocab rich FTS query %q = %v, want [%d]", query, got, vocabID)
		}
	}

	// JSON syntax, mark names, and link URLs MUST NOT be indexed.
	for _, forbidden := range []string{"paragraph", "marks", "href", "https", "secret", "tableCell", "tableRow"} {
		if got := run(forbidden); len(got) != 0 {
			t.Errorf("vocab FTS leaked JSON token %q: %v", forbidden, got)
		}
	}
}

func TestVocabFTSIndexesRubyBaseAndReadingOnly(t *testing.T) {
	ctx := t.Context()
	database, err := db.Open(ctx, filepath.Join(t.TempDir(), "vocab_fts_ruby.db"))
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })
	if err := database.Migrate(ctx); err != nil {
		t.Fatalf("db.Migrate: %v", err)
	}

	richMeaning := `{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"ruby","attrs":{"base":"紅葉","rt":"もみじ"}},{"type":"text","text":" autumn foliage"}]}]}`

	var vocabID int64
	if err := database.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		e, err := q.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{PublicID: "vocRuby000000001", Kind: "vocab"})
		if err != nil {
			return err
		}
		vocabID = e.ID
		if _, err := q.CreateVocab(ctx, sqlcgen.CreateVocabParams{
			ID: e.ID, DisplayForm: "秋", PrimaryReading: "あき", IsCommon: 1, FrequencySortKey: 100, PosMask: 1,
		}); err != nil {
			return err
		}
		if err := q.UpsertVocabTranslation(ctx, sqlcgen.UpsertVocabTranslationParams{
			VocabID: e.ID, Locale: "en", MeaningMnemonic: richMeaning,
		}); err != nil {
			return err
		}
		return search.SyncVocabFTS(ctx, q, e.ID)
	}); err != nil {
		t.Fatalf("seed ruby vocab: %v", err)
	}

	// Verify FTS5 mnemonics column stores extracted plain text ("紅葉(もみじ)") without JSON keys.
	matchCol := func(q string) []int64 {
		t.Helper()
		rows, err := database.ReadQueries().SearchVocabRelevance(ctx, sqlcgen.SearchVocabRelevanceParams{
			FtsQuery: `mnemonics : "` + q + `"`,
			Limit:    10,
		})
		if err != nil {
			t.Fatalf("SearchVocabRelevance(mnemonics:%q): %v", q, err)
		}
		ids := make([]int64, len(rows))
		for i, r := range rows {
			ids[i] = r.ID
		}
		return ids
	}

	for _, hit := range []string{"紅葉", "もみじ", "foliage"} {
		if got := matchCol(hit); len(got) != 1 || got[0] != vocabID {
			t.Errorf("vocab_fts mnemonics MATCH %q = %v, want [%d]", hit, got, vocabID)
		}
	}
	for _, miss := range []string{"ruby", "attrs", "base"} {
		if got := matchCol(miss); len(got) != 0 {
			t.Errorf("vocab_fts mnemonics leaked JSON token %q: %v", miss, got)
		}
	}

	run := func(raw string) []int64 {
		t.Helper()
		c := search.CompileVocabQuery(raw)
		rows, err := database.ReadQueries().SearchVocabRelevance(ctx, sqlcgen.SearchVocabRelevanceParams{
			FtsQuery: c.FTSQuery, ExactText: c.ExactText, ExactKana: c.ExactKana, Limit: 10,
		})
		if err != nil {
			t.Fatalf("SearchVocabRelevance(%q): %v", raw, err)
		}
		ids := make([]int64, len(rows))
		for i, r := range rows {
			ids[i] = r.ID
		}
		return ids
	}

	if got := run("foliage"); len(got) != 1 || got[0] != vocabID {
		t.Errorf("ruby vocab relevance query %q = %v, want [%d]", "foliage", got, vocabID)
	}
	for _, miss := range []string{"ruby", "attrs", "base"} {
		if got := run(miss); len(got) != 0 {
			t.Errorf("ruby FTS leaked JSON token %q: %v", miss, got)
		}
	}
}

func TestVocabFTSIndexesCalloutTitleAndBodyWithoutTone(t *testing.T) {
	ctx := t.Context()
	database, err := db.Open(ctx, filepath.Join(t.TempDir(), "vocab_fts_callout.db"))
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })
	if err := database.Migrate(ctx); err != nil {
		t.Fatalf("db.Migrate: %v", err)
	}

	richMeaning := `{"version":1,"type":"doc","content":[{"type":"callout","attrs":{"tone":"warning","title":"Irregular Reading"},"content":[{"type":"paragraph","content":[{"type":"text","text":"Remember exceptions."}]}]}]}`

	var vocabID int64
	if err := database.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		e, err := q.CreateLexiconEntry(ctx, sqlcgen.CreateLexiconEntryParams{PublicID: "vocCallout000001", Kind: "vocab"})
		if err != nil {
			return err
		}
		vocabID = e.ID
		if _, err := q.CreateVocab(ctx, sqlcgen.CreateVocabParams{
			ID: e.ID, DisplayForm: "今日", PrimaryReading: "きょう", IsCommon: 1, FrequencySortKey: 100, PosMask: 1,
		}); err != nil {
			return err
		}
		if err := q.UpsertVocabTranslation(ctx, sqlcgen.UpsertVocabTranslationParams{
			VocabID: e.ID, Locale: "en", MeaningMnemonic: richMeaning,
		}); err != nil {
			return err
		}
		return search.SyncVocabFTS(ctx, q, e.ID)
	}); err != nil {
		t.Fatalf("seed callout vocab: %v", err)
	}

	matchCol := func(q string) []int64 {
		t.Helper()
		rows, err := database.ReadQueries().SearchVocabRelevance(ctx, sqlcgen.SearchVocabRelevanceParams{
			FtsQuery: `mnemonics : "` + q + `"`,
			Limit:    10,
		})
		if err != nil {
			t.Fatalf("SearchVocabRelevance(mnemonics:%q): %v", q, err)
		}
		ids := make([]int64, len(rows))
		for i, r := range rows {
			ids[i] = r.ID
		}
		return ids
	}

	for _, hit := range []string{"Irregular", "exceptions"} {
		if got := matchCol(hit); len(got) != 1 || got[0] != vocabID {
			t.Errorf("vocab_fts callout MATCH %q = %v, want [%d]", hit, got, vocabID)
		}
	}
	for _, miss := range []string{"warning", "callout", "tone"} {
		if got := matchCol(miss); len(got) != 0 {
			t.Errorf("vocab_fts callout leaked metadata token %q: %v", miss, got)
		}
	}
}
