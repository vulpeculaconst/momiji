package search_test

import (
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/vulpeculaconst/momiji/pkg/search"
)

func TestRangeIntersect(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		a      search.Range
		b      search.Range
		want   search.Range
		wantOK bool
	}{
		{
			name:   "overlapping closed",
			a:      search.Range{Min: new(2), Max: new(8)},
			b:      search.Range{Min: new(4), Max: new(10)},
			want:   search.Range{Min: new(4), Max: new(8)},
			wantOK: true,
		},
		{
			name:   "touching single point",
			a:      search.Range{Min: new(1), Max: new(4)},
			b:      search.Range{Min: new(4), Max: new(9)},
			want:   search.Range{Min: new(4), Max: new(4)},
			wantOK: true,
		},
		{
			name:   "disjoint",
			a:      search.Range{Min: new(1), Max: new(3)},
			b:      search.Range{Min: new(4), Max: new(6)},
			wantOK: false,
		},
		{
			name:   "open bounds combine",
			a:      search.Range{Min: new(4)},
			b:      search.Range{Max: new(8)},
			want:   search.Range{Min: new(4), Max: new(8)},
			wantOK: true,
		},
		{
			name:   "open bounds conflict",
			a:      search.Range{Min: new(9)},
			b:      search.Range{Max: new(8)},
			wantOK: false,
		},
		{
			name:   "both unbounded",
			a:      search.Range{},
			b:      search.Range{},
			want:   search.Range{},
			wantOK: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, ok := tc.a.Intersect(tc.b)
			if ok != tc.wantOK {
				t.Fatalf("Intersect ok = %v, want %v (got=%+v)", ok, tc.wantOK, got)
			}
			if !ok {
				return
			}
			if !equalPtr(got.Min, tc.want.Min) || !equalPtr(got.Max, tc.want.Max) {
				t.Fatalf("Intersect = (%v, %v), want (%v, %v)", deref(got.Min), deref(got.Max), deref(tc.want.Min), deref(tc.want.Max))
			}
		})
	}
}

func equalPtr(a, b *int) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

func deref(p *int) any {
	if p == nil {
		return nil
	}
	return *p
}

func TestNewSchemaValidation(t *testing.T) {
	t.Parallel()

	t.Run("rejects nil and zero-value registrations", func(t *testing.T) {
		t.Parallel()
		if _, err := search.NewSchema(nil); err == nil {
			t.Fatal("expected error for nil registration")
		}
		var zeroField search.Field[int]
		if _, err := search.NewSchema(zeroField); err == nil {
			t.Fatal("expected error for zero-value Field")
		}
		if _, err := search.NewSchema(search.Foreign()); err == nil {
			t.Fatal("expected error for empty Foreign()")
		}
	})

	t.Run("rejects invalid and colliding names", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name string
			regs []search.Registration
		}{
			{name: "empty field name", regs: []search.Registration{search.Text("")}},
			{name: "colon in name", regs: []search.Registration{search.Text("a:b")}},
			{name: "space in name", regs: []search.Registration{search.Text("a b")}},
			{name: "leading hyphen", regs: []search.Registration{search.Text("-a")}},
			{name: "invalid alias", regs: []search.Registration{search.Text("reading", search.Aliases(""))}},
			{name: "invalid foreign", regs: []search.Registration{search.Foreign("bad:name")}},
			{name: "duplicate field case-insensitive", regs: []search.Registration{search.Text("on"), search.Text("ON")}},
			{name: "alias collides with field", regs: []search.Registration{search.Text("on"), search.Text("reading", search.Aliases("ON"))}},
			{name: "alias collides with alias", regs: []search.Registration{search.Text("reading", search.Aliases("r")), search.Text("radical", search.Aliases("R"))}},
			{name: "duplicate alias on same field", regs: []search.Registration{search.Text("reading", search.Aliases("r", "R"))}},
			{name: "foreign collides with field", regs: []search.Registration{search.Text("jlpt"), search.Foreign("JLPT")}},
			{name: "foreign collides with alias", regs: []search.Registration{search.Text("reading", search.Aliases("r")), search.Foreign("r")}},
			{name: "duplicate foreign", regs: []search.Registration{search.Foreign("kangxi", "KANGXI")}},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				if _, err := search.NewSchema(tc.regs...); err == nil {
					t.Fatalf("NewSchema(%s) succeeded, want error", tc.name)
				}
			})
		}
	})

	t.Run("rejects invalid field options", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name string
			reg  search.Registration
		}{
			{name: "int bounds min > max", reg: search.Int("jlpt", search.Bounds(5, 1))},
			{name: "range bounds min > max", reg: search.IntRange("strokes", search.Bounds(10, 2))},
			{name: "empty inset", reg: search.Int("grade", search.InSet())},
			{name: "nil parser", reg: search.Int("jlpt", search.WithParser[int](nil))},
			{name: "nil parser func", reg: search.Int("jlpt", search.WithParserFunc[int](nil))},
			{name: "mismatched parser type", reg: search.Int("jlpt", search.WithParserFunc(func(s string) (string, error) { return s, nil }))},
			{name: "nil custom parser", reg: search.Custom[int]("custom", nil)},
			{name: "empty enum allowed", reg: search.Enum("type", nil)},
			{name: "empty enum value", reg: search.Enum("type", []string{""})},
			{name: "duplicate enum case-insensitive", reg: search.Enum("type", []string{"hen", "HEN"})},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				if _, err := search.NewSchema(tc.reg); err == nil {
					t.Fatalf("NewSchema(%s) succeeded, want error", tc.name)
				}
			})
		}
	})

	t.Run("MustNewSchema panics on invalid schema", func(t *testing.T) {
		t.Parallel()
		defer func() {
			if r := recover(); r == nil {
				t.Fatal("expected MustNewSchema to panic")
			}
		}()
		search.MustNewSchema(search.Text(""))
	})
}

func TestSchemaParseAndTypedReadback(t *testing.T) {
	t.Parallel()

	onField := search.Text("on")
	readingField := search.Text("reading", search.Aliases("r"))
	meaningField := search.Text("meaning", search.Aliases("m"))
	jlptField := search.Int("jlpt",
		search.WithParserFunc(func(raw string) (int, error) {
			s := strings.TrimSpace(strings.ToUpper(raw))
			s = strings.TrimPrefix(s, "N")
			return strconv.Atoi(s)
		}),
		search.Bounds(1, 5),
	)
	gradeField := search.Int("grade", search.InSet(1, 2, 3, 4, 5, 6, 8))
	strokesField := search.IntRange("strokes", search.Bounds(1, 64))
	typeField := search.Enum("type", []string{"pictograph", "phono_semantic"}, search.Aliases("comp"))

	type tagVal struct {
		key   string
		value string
	}
	tagField := search.Custom("tag", search.ParserFunc[tagVal](func(raw string) (tagVal, error) {
		k, v, ok := strings.Cut(raw, "=")
		if !ok || k == "" || v == "" {
			return tagVal{}, errors.New("expected key=value")
		}
		return tagVal{key: k, value: v}, nil
	}))

	schema := search.MustNewSchema(
		onField,
		readingField,
		meaningField,
		jlptField,
		gradeField,
		strokesField,
		typeField,
		tagField,
		search.Foreign("kangxi", "pos"),
	)

	t.Run("empty and trailing prefixes", func(t *testing.T) {
		t.Parallel()
		for _, raw := range []string{"", "   \t\n\u3000 ", "on:", "kangxi:", `"`} {
			q := schema.Parse(raw)
			if !q.IsEmpty() {
				t.Fatalf("Parse(%q).IsEmpty() = false, want true (free=%v foreign=%v errs=%v)",
					raw, q.FreeTerms(), q.HasForeign(), q.Errors())
			}
		}
	})

	t.Run("free terms, quotes, escapes, and unclosed quotes", func(t *testing.T) {
		t.Parallel()
		q := schema.Parse(`water "rising sun" "say \"hi\"\\" foo:bar foo:"baz qux" :colon "unclosed phrase`)
		if q.IsEmpty() || q.HasForeign() || q.HasErrors() {
			t.Fatalf("unexpected flags on free-term query: foreign=%v errs=%v", q.HasForeign(), q.Errors())
		}
		want := []search.Term{
			{Value: "water", Quoted: false},
			{Value: "rising sun", Quoted: true},
			{Value: `say "hi"\`, Quoted: true},
			{Value: "foo:bar", Quoted: false},
			{Value: "foo:baz qux", Quoted: true},
			{Value: ":colon", Quoted: false},
			{Value: "unclosed phrase", Quoted: true},
		}
		got := q.FreeTerms()
		if !slices.Equal(got, want) {
			t.Fatalf("FreeTerms() = %#v, want %#v", got, want)
		}
	})

	t.Run("typed fields, aliases, and case-insensitive lookup", func(t *testing.T) {
		t.Parallel()
		q := schema.Parse(`ON:ichi R:"ta beru" M:"water drop" jlpt:N5 JLPT:3 grade:8 COMP:Phono_Semantic tag:theme=nature on: water`)
		if q.HasForeign() || q.HasErrors() {
			t.Fatalf("unexpected foreign=%v errors=%v", q.HasForeign(), q.Errors())
		}
		if got := onField.All(q); !slices.Equal(got, []search.Term{{Value: "ichi", Quoted: false}}) {
			t.Fatalf("onField.All = %#v", got)
		}
		if got, ok := readingField.First(q); !ok || got != (search.Term{Value: "ta beru", Quoted: true}) {
			t.Fatalf("readingField.First = (%#v, %v)", got, ok)
		}
		if got, ok := meaningField.First(q); !ok || got != (search.Term{Value: "water drop", Quoted: true}) {
			t.Fatalf("meaningField.First = (%#v, %v)", got, ok)
		}
		if got := jlptField.All(q); !slices.Equal(got, []int{5, 3}) {
			t.Fatalf("jlptField.All = %v, want [5 3]", got)
		}
		if got, ok := gradeField.First(q); !ok || got != 8 {
			t.Fatalf("gradeField.First = (%d, %v), want (8, true)", got, ok)
		}
		if got, ok := typeField.First(q); !ok || got != "phono_semantic" {
			t.Fatalf("typeField.First = (%q, %v), want (phono_semantic, true)", got, ok)
		}
		if got, ok := tagField.First(q); !ok || got != (tagVal{key: "theme", value: "nature"}) {
			t.Fatalf("tagField.First = (%+v, %v)", got, ok)
		}
		if got := q.FreeTerms(); !slices.Equal(got, []search.Term{{Value: "water", Quoted: false}}) {
			t.Fatalf("FreeTerms = %#v, want [water]", got)
		}
	})

	t.Run("range forms", func(t *testing.T) {
		t.Parallel()
		q := schema.Parse(`strokes:4 strokes:4..8 strokes:4.. strokes:..8 strokes:>=4 strokes:<=8`)
		if q.HasErrors() {
			t.Fatalf("unexpected errors: %v", q.Errors())
		}
		got := strokesField.All(q)
		want := []search.Range{
			{Min: new(4), Max: new(4)},
			{Min: new(4), Max: new(8)},
			{Min: new(4), Max: nil},
			{Min: nil, Max: new(8)},
			{Min: new(4), Max: nil},
			{Min: nil, Max: new(8)},
		}
		if len(got) != len(want) {
			t.Fatalf("strokesField.All len = %d, want %d", len(got), len(want))
		}
		for i := range want {
			if !equalPtr(got[i].Min, want[i].Min) || !equalPtr(got[i].Max, want[i].Max) {
				t.Fatalf("range[%d] = (%v, %v), want (%v, %v)", i, deref(got[i].Min), deref(got[i].Max), deref(want[i].Min), deref(want[i].Max))
			}
		}
	})

	t.Run("field errors and foreign fields", func(t *testing.T) {
		t.Parallel()
		q := schema.Parse(`jlpt:n6 grade:7 strokes:0 strokes:8..4 strokes:.. strokes:>4 type:unknown tag:bad kangxi:85`)
		if !q.HasForeign() {
			t.Fatal("expected HasForeign() == true")
		}
		if !q.HasErrors() {
			t.Fatal("expected HasErrors() == true")
		}
		errs := q.Errors()
		if len(errs) != 8 {
			t.Fatalf("len(Errors()) = %d, want 8: %+v", len(errs), errs)
		}
		if errs[0].Field != "jlpt" || errs[0].Raw != "n6" || errs[0].Err == nil {
			t.Fatalf("unexpected first FieldError: %+v", errs[0])
		}
		if errs[0].Error() == "" || errs[0].Unwrap() == nil {
			t.Fatalf("expected non-empty FieldError.Error() and Unwrap()")
		}
	})

	t.Run("cross-schema field isolation and defensive slices", func(t *testing.T) {
		t.Parallel()
		otherJLPT := search.Int("jlpt")
		q := schema.Parse("water jlpt:n5")
		if got := otherJLPT.All(q); got != nil {
			t.Fatalf("otherJLPT.All = %v, want nil", got)
		}
		if got, ok := otherJLPT.First(q); ok || got != 0 {
			t.Fatalf("otherJLPT.First = (%d, %v), want (0, false)", got, ok)
		}
		var zeroField search.Field[int]
		if got := zeroField.All(q); got != nil {
			t.Fatalf("zeroField.All = %v, want nil", got)
		}
		terms := q.FreeTerms()
		terms[0].Value = "mutated"
		if q.FreeTerms()[0].Value != "water" {
			t.Fatal("FreeTerms() did not return a defensive copy")
		}
	})

	t.Run("nil schema degrades safely", func(t *testing.T) {
		t.Parallel()
		var nilSchema *search.Schema
		q := nilSchema.Parse(`on:ichi water`)
		want := []search.Term{
			{Value: "on:ichi", Quoted: false},
			{Value: "water", Quoted: false},
		}
		if got := q.FreeTerms(); !slices.Equal(got, want) {
			t.Fatalf("nil schema FreeTerms = %#v, want %#v", got, want)
		}
	})
}
