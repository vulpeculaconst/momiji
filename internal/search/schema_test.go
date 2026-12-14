package search_test

import (
	"slices"
	"testing"

	"github.com/vulpeculaconst/momiji/internal/search"
)

func TestCompileKanjiQuery(t *testing.T) {
	t.Parallel()

	t.Run("empty and ignored trailing prefix", func(t *testing.T) {
		t.Parallel()
		for _, raw := range []string{"", "   ", "on:"} {
			got := search.CompileKanjiQuery(raw)
			if got.Impossible || got.FTSQuery != "" || got.ExactText != "" || got.ExactLower != "" {
				t.Fatalf("CompileKanjiQuery(%q) = %+v, want empty non-impossible", raw, got)
			}
		}
	})

	t.Run("free terms across scripts and hints", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
			name            string
			raw             string
			wantFTS         string
			wantExactText   string
			wantExactLower  string
			wantExactOn     string
			wantExactKun    string
			wantPrefixLower string
			wantPrefixOn    string
			wantPrefixKun   string
		}{
			{
				name:          "kanji",
				raw:           "水",
				wantFTS:       `character : "水"`,
				wantExactText: "水",
			},
			{
				name:            "english word",
				raw:             "Water",
				wantFTS:         `"Water"*`,
				wantExactLower:  "water",
				wantPrefixLower: "water",
			},
			{
				name:            "quoted english word disables prefix hints",
				raw:             `"Water"`,
				wantFTS:         `"Water"`,
				wantExactLower:  "water",
				wantPrefixLower: "",
			},
			{
				name:            "romaji ichi",
				raw:             "ichi",
				wantFTS:         `"ichi"* OR on_kana : "イチ"* OR {kun_kana nanori_kana} : "いち"*`,
				wantExactLower:  "ichi",
				wantExactOn:     "イチ",
				wantExactKun:    "いち",
				wantPrefixLower: "ichi",
				wantPrefixOn:    "イチ",
				wantPrefixKun:   "いち",
			},
			{
				name:            "partial romaji miz",
				raw:             "miz",
				wantFTS:         `"miz"*`,
				wantExactLower:  "miz",
				wantPrefixLower: "miz",
			},
			{
				name:            "kunrei romaji tu",
				raw:             "tu",
				wantFTS:         `"tu"* OR on_kana : "ツ"* OR {kun_kana nanori_kana} : "つ"*`,
				wantExactLower:  "tu",
				wantExactOn:     "ツ",
				wantExactKun:    "つ",
				wantPrefixLower: "tu",
				wantPrefixOn:    "ツ",
				wantPrefixKun:   "つ",
			},
			{
				name:         "katakana イチ",
				raw:          "イチ",
				wantFTS:      `on_kana : "イチ"*`,
				wantExactOn:  "イチ",
				wantPrefixOn: "イチ",
			},
			{
				name:        "quoted katakana イチ",
				raw:         `"イチ"`,
				wantFTS:     `on_kana : "イチ"`,
				wantExactOn: "イチ",
			},
			{
				name:          "hiragana ひと",
				raw:           "ひと",
				wantFTS:       `{kun_kana nanori_kana} : "ひと"*`,
				wantExactKun:  "ひと",
				wantPrefixKun: "ひと",
			},
			{
				name:         "quoted hiragana ひと",
				raw:          `"ひと"`,
				wantFTS:      `{kun_kana nanori_kana} : "ひと"`,
				wantExactKun: "ひと",
			},
			{
				name:            "raw SQL LIKE characters stay unescaped",
				raw:             `100%_a\b`,
				wantFTS:         `"100%_a\b"*`,
				wantExactLower:  `100%_a\b`,
				wantPrefixLower: `100%_a\b`,
			},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				got := search.CompileKanjiQuery(tc.raw)
				if got.Impossible {
					t.Fatalf("CompileKanjiQuery(%q) unexpectedly impossible", tc.raw)
				}
				if got.FTSQuery != tc.wantFTS {
					t.Errorf("FTSQuery = %q, want %q", got.FTSQuery, tc.wantFTS)
				}
				if got.ExactText != tc.wantExactText {
					t.Errorf("ExactText = %q, want %q", got.ExactText, tc.wantExactText)
				}
				if got.ExactLower != tc.wantExactLower {
					t.Errorf("ExactLower = %q, want %q", got.ExactLower, tc.wantExactLower)
				}
				if got.ExactOnKana != tc.wantExactOn {
					t.Errorf("ExactOnKana = %q, want %q", got.ExactOnKana, tc.wantExactOn)
				}
				if got.ExactKunKana != tc.wantExactKun {
					t.Errorf("ExactKunKana = %q, want %q", got.ExactKunKana, tc.wantExactKun)
				}
				if got.PrefixLower != tc.wantPrefixLower {
					t.Errorf("PrefixLower = %q, want %q", got.PrefixLower, tc.wantPrefixLower)
				}
				if got.PrefixOnKana != tc.wantPrefixOn {
					t.Errorf("PrefixOnKana = %q, want %q", got.PrefixOnKana, tc.wantPrefixOn)
				}
				if got.PrefixKunKana != tc.wantPrefixKun {
					t.Errorf("PrefixKunKana = %q, want %q", got.PrefixKunKana, tc.wantPrefixKun)
				}
			})
		}
	})

	t.Run("field-scoped FTS expressions and aliases", func(t *testing.T) {
		t.Parallel()
		got := search.CompileKanjiQuery(`on:ichi kun:mizu nanori:たき r:sui m:"water drop" mnemonic:"rising sun" ety:river tag:nature`)
		if got.Impossible {
			t.Fatal("unexpected Impossible")
		}
		want := `(on_romaji : "ichi"* OR on_kana : "イチ"*)` +
			` AND (kun_romaji : "mizu"* OR kun_kana : "みず"*)` +
			` AND nanori_kana : "たき"*` +
			` AND ({on_romaji kun_romaji nanori_romaji} : "sui"* OR on_kana : "スイ"* OR {kun_kana nanori_kana} : "すい"*)` +
			` AND {meanings_primary meanings_secondary} : "water drop"` +
			` AND mnemonics : "rising sun"` +
			` AND etymology : "river"*` +
			` AND tags : "nature"*`
		if got.FTSQuery != want {
			t.Fatalf("FTSQuery =\n  %s\nwant\n  %s", got.FTSQuery, want)
		}
	})

	t.Run("explicit reading scopes respect kana script rules", func(t *testing.T) {
		t.Parallel()
		tests := []struct {
			name          string
			raw           string
			wantFTS       string
			wantExactOn   string
			wantPrefixOn  string
			wantExactKun  string
			wantPrefixKun string
		}{
			{
				name:         "reading katakana targets on_kana only",
				raw:          "r:イチ",
				wantFTS:      `on_kana : "イチ"*`,
				wantExactOn:  "イチ",
				wantPrefixOn: "イチ",
			},
			{
				name:          "reading hiragana targets kun and nanori only",
				raw:           "r:ひと",
				wantFTS:       `{kun_kana nanori_kana} : "ひと"*`,
				wantExactKun:  "ひと",
				wantPrefixKun: "ひと",
			},
			{
				name:         "explicit on converts hiragana to katakana",
				raw:          "on:いち",
				wantFTS:      `on_kana : "イチ"*`,
				wantExactOn:  "イチ",
				wantPrefixOn: "イチ",
			},
			{
				name:          "explicit kun converts katakana to hiragana",
				raw:           "kun:イチ",
				wantFTS:       `kun_kana : "いち"*`,
				wantExactKun:  "いち",
				wantPrefixKun: "いち",
			},
			{
				name:    "explicit nanori converts katakana to hiragana",
				raw:     "nanori:タキ",
				wantFTS: `nanori_kana : "たき"*`,
			},
			{
				name:    "multiple meaning terms ANDed in column set",
				raw:     "m:water m:drop",
				wantFTS: `{meanings_primary meanings_secondary} : "water"* AND {meanings_primary meanings_secondary} : "drop"*`,
			},
		}
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				got := search.CompileKanjiQuery(tc.raw)
				if got.Impossible {
					t.Fatalf("CompileKanjiQuery(%q) unexpectedly impossible", tc.raw)
				}
				if got.FTSQuery != tc.wantFTS {
					t.Errorf("FTSQuery = %q, want %q", got.FTSQuery, tc.wantFTS)
				}
				if got.ExactOnKana != tc.wantExactOn || got.PrefixOnKana != tc.wantPrefixOn {
					t.Errorf("on hints = (%q, %q), want (%q, %q)", got.ExactOnKana, got.PrefixOnKana, tc.wantExactOn, tc.wantPrefixOn)
				}
				if got.ExactKunKana != tc.wantExactKun || got.PrefixKunKana != tc.wantPrefixKun {
					t.Errorf("kun hints = (%q, %q), want (%q, %q)", got.ExactKunKana, got.PrefixKunKana, tc.wantExactKun, tc.wantPrefixKun)
				}
			})
		}
	})

	t.Run("typed filters and stroke range intersection", func(t *testing.T) {
		t.Parallel()
		got := search.CompileKanjiQuery(`jlpt:N5 jlpt:5 grade:8 strokes:>=4 strokes:2..10 strokes:<=8 comp:Phono_Semantic`)
		if got.Impossible {
			t.Fatal("unexpected Impossible")
		}
		if got.FTSQuery != "" {
			t.Fatalf("FTSQuery = %q, want empty", got.FTSQuery)
		}
		if !slices.Equal(got.JLPTLevels, []int{5}) {
			t.Fatalf("JLPTLevels = %v, want [5]", got.JLPTLevels)
		}
		if got.JoyoGrade == nil || *got.JoyoGrade != 8 {
			t.Fatalf("JoyoGrade = %v, want 8", got.JoyoGrade)
		}
		if got.MinStrokes == nil || *got.MinStrokes != 4 || got.MaxStrokes == nil || *got.MaxStrokes != 8 {
			t.Fatalf("strokes = (%v, %v), want (4, 8)", got.MinStrokes, got.MaxStrokes)
		}
		if got.CompositionType == nil || *got.CompositionType != "phono_semantic" {
			t.Fatalf("CompositionType = %v, want phono_semantic", got.CompositionType)
		}
	})

	t.Run("multiple jlpt clauses form deduplicated sorted union", func(t *testing.T) {
		t.Parallel()
		got := search.CompileKanjiQuery(`jlpt:n5 jlpt:n4 jlpt:5 jlpt:N2`)
		if got.Impossible {
			t.Fatal("unexpected Impossible")
		}
		if got.FTSQuery != "" {
			t.Fatalf("FTSQuery = %q, want empty", got.FTSQuery)
		}
		if !slices.Equal(got.JLPTLevels, []int{2, 4, 5}) {
			t.Fatalf("JLPTLevels = %v, want [2 4 5]", got.JLPTLevels)
		}
	})

	t.Run("impossible on foreign, invalid, and conflicting filters", func(t *testing.T) {
		t.Parallel()
		cases := []string{
			"kangxi:85",
			"pos:hen",
			"position:hen",
			"slug:water",
			"ja:みず",
			"name:water",
			"name:---",
			"jlpt:n6",
			"jlpt:n5 jlpt:n6",
			"jlpt:0",
			"grade:7",
			"strokes:0",
			"strokes:65",
			"type:bogus",
			"grade:1 grade:2",
			"type:pictograph type:ideograph",
			"strokes:>=9 strokes:<=8",
			"strokes:4 strokes:6",
		}
		for _, raw := range cases {
			if got := search.CompileKanjiQuery(raw); !got.Impossible {
				t.Errorf("CompileKanjiQuery(%q).Impossible = false, want true (%+v)", raw, got)
			}
		}
	})

	t.Run("unknown prefix degrades gracefully to free text", func(t *testing.T) {
		t.Parallel()
		got := search.CompileKanjiQuery("foo:bar")
		if got.Impossible {
			t.Fatal("expected unknown prefix not to mark Impossible")
		}
		if got.FTSQuery != `"foo:bar"*` {
			t.Fatalf("FTSQuery = %q, want %q", got.FTSQuery, `"foo:bar"*`)
		}
	})
}

func TestCompileRadicalQuery(t *testing.T) {
	t.Parallel()

	t.Run("free terms and hints", func(t *testing.T) {
		t.Parallel()
		q := search.CompileRadicalQuery("sanzui")
		if q.Impossible {
			t.Fatal("unexpected Impossible")
		}
		wantFTS := `"sanzui"* OR japanese_name : "さんずい"*`
		if q.FTSQuery != wantFTS {
			t.Fatalf("FTSQuery = %q, want %q", q.FTSQuery, wantFTS)
		}
		if q.ExactLower != "sanzui" || q.PrefixLower != "sanzui" || q.ExactKunKana != "さんずい" || q.PrefixKunKana != "さんずい" {
			t.Fatalf("unexpected hints: %+v", q)
		}
	})

	t.Run("field-scoped and typed filters", func(t *testing.T) {
		t.Parallel()
		q := search.CompileRadicalQuery(`name:"three drops" r:さんずい slug:water-left mnemonic:river tag:element kangxi:85 strokes:3 position:HEN`)
		if q.Impossible {
			t.Fatal("unexpected Impossible")
		}
		wantFTS := `names : "three drops"` +
			` AND japanese_name : "さんずい"*` +
			` AND slug : "water-left"*` +
			` AND mnemonics : "river"*` +
			` AND tags : "element"*`
		if q.FTSQuery != wantFTS {
			t.Fatalf("FTSQuery = %q, want %q", q.FTSQuery, wantFTS)
		}
		if q.KangxiNumber == nil || *q.KangxiNumber != 85 {
			t.Fatalf("KangxiNumber = %v, want 85", q.KangxiNumber)
		}
		if q.StrokeCount == nil || *q.StrokeCount != 3 {
			t.Fatalf("StrokeCount = %v, want 3", q.StrokeCount)
		}
		if q.Position == nil || *q.Position != "hen" {
			t.Fatalf("Position = %v, want hen", q.Position)
		}
	})

	t.Run("impossible on foreign, invalid, and conflicting filters", func(t *testing.T) {
		t.Parallel()
		cases := []string{
			"on:ichi",
			"kun:mizu",
			"nanori:taki",
			"meaning:water",
			"m:water",
			"etymology:river",
			"ety:river",
			"jlpt:n5",
			"grade:1",
			"type:pictograph",
			"comp:pictograph",
			"kangxi:0",
			"kangxi:215",
			"strokes:33",
			"pos:invalid",
			"kangxi:1 kangxi:2",
			"strokes:3 strokes:4",
			"pos:hen pos:ashi",
		}
		for _, raw := range cases {
			if got := search.CompileRadicalQuery(raw); !got.Impossible {
				t.Errorf("CompileRadicalQuery(%q).Impossible = false, want true (%+v)", raw, got)
			}
		}
	})
}
