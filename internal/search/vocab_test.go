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
			wantSub:   []string{`forms_chars:"学 校"`, `forms:"学校"*`, `search_forms:"学校"*`},
			wantExact: "学校",
		},
		{
			name:      "mixed kanji and kana",
			input:     "食べる",
			wantSub:   []string{`forms_chars:"食 べ る"`, `forms:"食べる"*`},
			wantExact: "食べる",
		},
		{
			name:      "hiragana reading",
			input:     "たべる",
			wantSub:   []string{`readings_kana:"たべる"*`, `readings_romaji:"taberu"*`},
			wantExact: "たべる",
			wantKana:  "たべる",
		},
		{
			name:      "katakana loanword",
			input:     "コーヒー",
			wantSub:   []string{`readings_kana:"こーひー"*`, `readings_kana:"コーヒー"*`},
			wantExact: "コーヒー",
			wantKana:  "こーひー",
		},
		{
			name:     "romaji single word",
			input:    "taberu",
			wantSub:  []string{`glosses_primary:("taberu"*)`, `readings_romaji:"taberu"*`, `readings_kana:"たべる"*`},
			wantKana: "たべる",
		},
		{
			name:    "english phrase",
			input:   "to eat",
			wantSub: []string{`glosses_primary:("to"* "eat"*)`, `glosses_secondary:("to"* "eat"*)`},
		},
		{
			name:    "german umlaut",
			input:   "Bücher",
			wantSub: []string{`glosses_primary:("bücher"*)`},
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
