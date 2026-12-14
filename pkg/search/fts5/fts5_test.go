package fts5_test

import (
	"testing"

	"github.com/vulpeculaconst/momiji/pkg/search"
	"github.com/vulpeculaconst/momiji/pkg/search/fts5"
)

func TestBuild_NilAndEmpty(t *testing.T) {
	tests := []struct {
		name string
		expr fts5.Expr
	}{
		{name: "nil expr", expr: nil},
		{name: "empty term", expr: fts5.Term("", false)},
		{name: "empty prefix term", expr: fts5.Term("", true)},
		{name: "whitespace term", expr: fts5.Term(" \t\n\r\u3000 ", false)},
		{name: "punctuation only term", expr: fts5.Term("--- *** () {} : ^ - + . , ! ? \" '", false)},
		{name: "japanese punctuation only", expr: fts5.Term("「」『』、。・！？", false)},
		{name: "control chars only", expr: fts5.Term("\x00\x01\x07\x1b\x7f\u0085", false)},
		{name: "combining mark only", expr: fts5.Term("\u0301\u0302", false)},
		{name: "invalid utf8 only", expr: fts5.Term("\xff\xfe", false)},
		{name: "empty phrase", expr: fts5.Phrase("")},
		{name: "punctuation only phrase", expr: fts5.Phrase("--- *** ( ) \" \"")},
		{name: "empty and", expr: fts5.And()},
		{name: "empty or", expr: fts5.Or()},
		{name: "and of empty children", expr: fts5.And(nil, fts5.Term("---", false), fts5.Or())},
		{name: "or of empty children", expr: fts5.Or(nil, fts5.Phrase("..."), fts5.And())},
		{name: "column with empty inner", expr: fts5.Column("meaning", fts5.Term("---", false))},
		{name: "column with nil inner", expr: fts5.Column("meaning", nil)},
		{name: "invalid column name", expr: fts5.Column("bad col!", fts5.Term("water", false))},
		{name: "columns all invalid", expr: fts5.Columns([]string{"", "bad!", "AND"}, fts5.Term("water", false))},
		{name: "columns empty slice", expr: fts5.Columns(nil, fts5.Term("water", false))},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := fts5.Build(tc.expr); got != "" {
				t.Fatalf("Build(...) = %q, want \"\"", got)
			}
		})
	}
}

func TestBuild_TermAndPrefix(t *testing.T) {
	tests := []struct {
		name   string
		raw    string
		prefix bool
		want   string
	}{
		{name: "single word", raw: "water", prefix: false, want: `"water"`},
		{name: "single word prefix", raw: "water", prefix: true, want: `"water"*`},
		{name: "multi word exact", raw: "water drop", prefix: false, want: `"water" AND "drop"`},
		{name: "multi word prefix", raw: "water dr", prefix: true, want: `"water" AND "dr"*`},
		{name: "drops standalone punctuation", raw: "water - drop", prefix: false, want: `"water" AND "drop"`},
		{name: "hyphenated phono-semantic", raw: "phono-semantic", prefix: false, want: `"phono-semantic"`},
		{name: "hyphenated prefix", raw: "phono-semantic", prefix: true, want: `"phono-semantic"*`},
		{name: "leading hyphen neutralized", raw: "-water", prefix: false, want: `"-water"`},
		{name: "embedded quote escaped", raw: `foo"bar`, prefix: false, want: `"foo""bar"`},
		{name: "wrapped quotes escaped", raw: `"hello"`, prefix: false, want: `"""hello"""`},
		{name: "embedded quote prefix", raw: `foo"bar`, prefix: true, want: `"foo""bar"*`},
		{name: "nul and control stripped", raw: "wa\x00ter\x07\x1b", prefix: false, want: `"water"`},
		{name: "newline splits words", raw: "wa\nter", prefix: false, want: `"wa" AND "ter"`},
		{name: "invalid utf8 stripped", raw: "wa\xffter", prefix: false, want: `"water"`},
		{name: "numeric token", raw: "JLPT N5 123", prefix: false, want: `"JLPT" AND "N5" AND "123"`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := fts5.Build(fts5.Term(tc.raw, tc.prefix))
			if got != tc.want {
				t.Fatalf("Build(Term(%q, %v)) = %q, want %q", tc.raw, tc.prefix, got, tc.want)
			}
		})
	}
}

func TestBuild_ReservedKeywordsAndAdversarial(t *testing.T) {
	tests := []struct {
		name string
		expr fts5.Expr
		want string
	}{
		{name: "AND keyword", expr: fts5.Term("AND", false), want: `"AND"`},
		{name: "OR keyword", expr: fts5.Term("OR", false), want: `"OR"`},
		{name: "NOT keyword", expr: fts5.Term("NOT", false), want: `"NOT"`},
		{name: "NEAR keyword", expr: fts5.Term("NEAR", false), want: `"NEAR"`},
		{name: "AND prefix", expr: fts5.Term("AND", true), want: `"AND"*`},
		{name: "boolean injection", expr: fts5.Term("water OR drop NOT ice", false), want: `"water" AND "OR" AND "drop" AND "NOT" AND "ice"`},
		{name: "NEAR syntax injection", expr: fts5.Term("NEAR(water drop, 5)", false), want: `"NEAR(water" AND "drop," AND "5)"`},
		{name: "column filter injection", expr: fts5.Term("meaning:water", false), want: `"meaning:water"`},
		{name: "multi column brace injection", expr: fts5.Term("{meaning reading}:water", false), want: `"{meaning" AND "reading}:water"`},
		{name: "caret and star operators", expr: fts5.Term("^water*", false), want: `"^water*"`},
		{name: "parens injection", expr: fts5.Term("water) OR (1=1", false), want: `"water)" AND "OR" AND "(1=1"`},
		{name: "sql comment injection", expr: fts5.Term(`"; DROP TABLE kanji; --`, false), want: `"DROP" AND "TABLE" AND "kanji;"`},
		{name: "sql quote suffix injection", expr: fts5.Term(`water"; DROP TABLE kanji; --`, false), want: `"water"";" AND "DROP" AND "TABLE" AND "kanji;"`},
		{name: "phrase reserved keywords", expr: fts5.Phrase("AND OR NOT NEAR"), want: `"AND OR NOT NEAR"`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := fts5.Build(tc.expr); got != tc.want {
				t.Fatalf("Build(...) = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestBuild_Phrase(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want string
	}{
		{name: "single word", raw: "water", want: `"water"`},
		{name: "multi word normalized spaces", raw: "  water   drop  ", want: `"water drop"`},
		{name: "drops punctuation only tokens", raw: "water - drop : *", want: `"water drop"`},
		{name: "preserves hyphenated token", raw: "phono-semantic compound", want: `"phono-semantic compound"`},
		{name: "escapes quotes", raw: `say "hi" foo"bar`, want: `"say ""hi"" foo""bar"`},
		{name: "strips control characters", raw: "wa\x00ter\tdrop\x1f", want: `"water drop"`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := fts5.Build(fts5.Phrase(tc.raw)); got != tc.want {
				t.Fatalf("Build(Phrase(%q)) = %q, want %q", tc.raw, got, tc.want)
			}
		})
	}
}

func TestBuild_UnicodeCJKAndDiacritics(t *testing.T) {
	tests := []struct {
		name string
		expr fts5.Expr
		want string
	}{
		{name: "kanji exact", expr: fts5.Term("水", false), want: `"水"`},
		{name: "kanji prefix", expr: fts5.Term("水", true), want: `"水"*`},
		{name: "hiragana and katakana with ideographic space", expr: fts5.Term("みず　ミズ　コーヒー", false), want: `"みず" AND "ミズ" AND "コーヒー"`},
		{name: "iteration mark and kanji", expr: fts5.Term("人々", true), want: `"人々"*`},
		{name: "precomposed diacritics", expr: fts5.Term("café naïve Ōsaka ū", false), want: `"café" AND "naïve" AND "Ōsaka" AND "ū"`},
		{name: "decomposed NFD diacritics", expr: fts5.Term("cafe\u0301", true), want: "\"cafe\u0301\"*"},
		{name: "cjk phrase", expr: fts5.Phrase("水 ・ 氷"), want: `"水 氷"`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := fts5.Build(tc.expr); got != tc.want {
				t.Fatalf("Build(...) = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestBuild_ColumnsAndNesting(t *testing.T) {
	tests := []struct {
		name string
		expr fts5.Expr
		want string
	}{
		{
			name: "single column single term",
			expr: fts5.Column("meaning", fts5.Term("water", false)),
			want: `meaning : "water"`,
		},
		{
			name: "single column trimmed with underscore and digit",
			expr: fts5.Column(" reading_1 ", fts5.Term("mizu", true)),
			want: `reading_1 : "mizu"*`,
		},
		{
			name: "single column multi-word term grouped",
			expr: fts5.Column("meaning", fts5.Term("water drop", true)),
			want: `meaning : ("water" AND "drop"*)`,
		},
		{
			name: "columns filters invalid deduplicates and preserves order",
			expr: fts5.Columns([]string{"meaning", "invalid!", "AND", "not", "readings", "meaning"}, fts5.Term("water", false)),
			want: `{meaning readings} : "water"`,
		},
		{
			name: "columns single valid collapses braces",
			expr: fts5.Columns([]string{"bad col", "meaning"}, fts5.Phrase("water drop")),
			want: `meaning : "water drop"`,
		},
		{
			name: "columns wrapping or",
			expr: fts5.Columns([]string{"meaning", "notes"}, fts5.Or(fts5.Term("water", false), fts5.Term("ice", true))),
			want: `{meaning notes} : ("water" OR "ice"*)`,
		},
		{
			name: "nested column parenthesized",
			expr: fts5.Column("meaning", fts5.Columns([]string{"meaning", "notes"}, fts5.Term("water", false))),
			want: `meaning : ({meaning notes} : "water")`,
		},
		{
			name: "and flattens and drops empty",
			expr: fts5.And(
				nil,
				fts5.Term("water", false),
				fts5.And(fts5.Term("drop", false), fts5.Term("---", false), fts5.Term("ice", true)),
				fts5.Column("bad!", fts5.Term("x", false)),
			),
			want: `"water" AND "drop" AND "ice"*`,
		},
		{
			name: "or flattens and unwraps single survivor",
			expr: fts5.Or(
				fts5.Term("---", false),
				fts5.Or(fts5.Term("water", false)),
				nil,
			),
			want: `"water"`,
		},
		{
			name: "and parenthesizes or children",
			expr: fts5.And(
				fts5.Column("literal", fts5.Term("水", false)),
				fts5.Or(fts5.Term("water", false), fts5.Term("mizu", true)),
			),
			want: `literal : "水" AND ("water" OR "mizu"*)`,
		},
		{
			name: "or parenthesizes and children",
			expr: fts5.Or(
				fts5.And(fts5.Column("meaning", fts5.Term("water", false)), fts5.Column("strokes", fts5.Term("4", false))),
				fts5.Phrase("three drops"),
			),
			want: `(meaning : "water" AND strokes : "4") OR "three drops"`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := fts5.Build(tc.expr); got != tc.want {
				t.Fatalf("Build(...) = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestColumns_ClonesInputSlice(t *testing.T) {
	cols := []string{"meaning", "readings"}
	expr := fts5.Columns(cols, fts5.Term("water", false))
	cols[0] = "mutated"

	want := `{meaning readings} : "water"`
	if got := fts5.Build(expr); got != want {
		t.Fatalf("Build after slice mutation = %q, want %q", got, want)
	}
}

func TestBuild_PrefixExactAndFromTerm(t *testing.T) {
	tests := []struct {
		name string
		expr fts5.Expr
		want string
	}{
		{name: "Prefix single", expr: fts5.Prefix("mizu"), want: `"mizu"*`},
		{name: "Prefix multi-word", expr: fts5.Prefix("water dr"), want: `"water" AND "dr"*`},
		{name: "Prefix punctuation", expr: fts5.Prefix("---"), want: ``},
		{name: "Exact single", expr: fts5.Exact("水"), want: `"水"`},
		{name: "Exact multi-word", expr: fts5.Exact("water drop"), want: `"water" AND "drop"`},
		{name: "Exact reserved keyword", expr: fts5.Exact("OR"), want: `"OR"`},
		{name: "FromTerm unquoted", expr: fts5.FromTerm(search.Term{Value: "water", Quoted: false}), want: `"water"*`},
		{name: "FromTerm quoted", expr: fts5.FromTerm(search.Term{Value: "water drop", Quoted: true}), want: `"water drop"`},
		{name: "FromTerm quoted single", expr: fts5.FromTerm(search.Term{Value: "water", Quoted: true}), want: `"water"`},
		{name: "FromTerm empty", expr: fts5.FromTerm(search.Term{Value: "   ", Quoted: false}), want: ``},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := fts5.Build(tc.expr); got != tc.want {
				t.Fatalf("Build(...) = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestBuild_ColumnSet(t *testing.T) {
	single := fts5.Cols("on_kana")
	multi := fts5.Cols("meanings_primary", "meanings_secondary")
	var empty fts5.ColumnSet

	tests := []struct {
		name string
		expr fts5.Expr
		want string
	}{
		{
			name: "single column Prefix",
			expr: single.Prefix("イチ"),
			want: `on_kana : "イチ"*`,
		},
		{
			name: "single column Exact",
			expr: single.Exact("イチ"),
			want: `on_kana : "イチ"`,
		},
		{
			name: "single column Phrase",
			expr: single.Phrase("イチ ニ"),
			want: `on_kana : "イチ ニ"`,
		},
		{
			name: "single column FromTerm unquoted",
			expr: single.FromTerm(search.Term{Value: "イチ"}),
			want: `on_kana : "イチ"*`,
		},
		{
			name: "single column FromTerm quoted",
			expr: single.FromTerm(search.Term{Value: "イチ", Quoted: true}),
			want: `on_kana : "イチ"`,
		},
		{
			name: "multi column Match Or",
			expr: multi.Match(fts5.Or(fts5.Exact("water"), fts5.Prefix("aqua"))),
			want: `{meanings_primary meanings_secondary} : ("water" OR "aqua"*)`,
		},
		{
			name: "multi column All multiple terms",
			expr: multi.All([]search.Term{
				{Value: "water"},
				{Value: "three drops", Quoted: true},
			}),
			want: `{meanings_primary meanings_secondary} : "water"* AND {meanings_primary meanings_secondary} : "three drops"`,
		},
		{
			name: "multi column All single term",
			expr: multi.All([]search.Term{{Value: "water"}}),
			want: `{meanings_primary meanings_secondary} : "water"*`,
		},
		{
			name: "multi column All drops empty terms",
			expr: multi.All([]search.Term{{Value: "---"}, {Value: "water"}}),
			want: `{meanings_primary meanings_secondary} : "water"*`,
		},
		{
			name: "multi column All nil",
			expr: multi.All(nil),
			want: ``,
		},
		{
			name: "zero-value ColumnSet",
			expr: empty.Prefix("water"),
			want: ``,
		},
		{
			name: "Cols invalid and duplicate filtering",
			expr: fts5.Cols("meanings_primary", "AND", "bad!", "meanings_primary", "tags").Exact("x"),
			want: `{meanings_primary tags} : "x"`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := fts5.Build(tc.expr); got != tc.want {
				t.Fatalf("Build(...) = %q, want %q", got, tc.want)
			}
		})
	}

	t.Run("Cols clones variadic slice", func(t *testing.T) {
		cols := []string{"on_kana", "kun_kana"}
		cs := fts5.Cols(cols...)
		cols[0] = "mutated"
		if got, want := fts5.Build(cs.Exact("みず")), `{on_kana kun_kana} : "みず"`; got != want {
			t.Fatalf("Build after slice mutation = %q, want %q", got, want)
		}
	})
}
