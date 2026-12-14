package search

import (
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/text/unicode/norm"

	pkgsearch "github.com/vulpeculaconst/momiji/pkg/search"
	"github.com/vulpeculaconst/momiji/pkg/search/fts5"
)

var (
	kanjiOnField        = pkgsearch.Text("on")
	kanjiKunField       = pkgsearch.Text("kun")
	kanjiNanoriField    = pkgsearch.Text("nanori")
	kanjiReadingField   = pkgsearch.Text("reading", pkgsearch.Aliases("r"))
	kanjiMeaningField   = pkgsearch.Text("meaning", pkgsearch.Aliases("m"))
	kanjiMnemonicField  = pkgsearch.Text("mnemonic")
	kanjiEtymologyField = pkgsearch.Text("etymology", pkgsearch.Aliases("ety"))
	kanjiTagField       = pkgsearch.Text("tag")
	kanjiJLPTField      = pkgsearch.Int("jlpt", pkgsearch.WithParserFunc(parseJLPT), pkgsearch.Bounds(1, 5))
	kanjiGradeField     = pkgsearch.Int("grade", pkgsearch.InSet(1, 2, 3, 4, 5, 6, 8))
	kanjiStrokesField   = pkgsearch.IntRange("strokes", pkgsearch.Bounds(1, 64))
	kanjiTypeField      = pkgsearch.Enum("type", []string{
		"pictograph",
		"ideograph",
		"compound_ideograph",
		"phono_semantic",
		"derivative",
		"borrowing",
	}, pkgsearch.Aliases("comp"))

	kanjiSchema = pkgsearch.MustNewSchema(
		kanjiOnField,
		kanjiKunField,
		kanjiNanoriField,
		kanjiReadingField,
		kanjiMeaningField,
		kanjiMnemonicField,
		kanjiEtymologyField,
		kanjiTagField,
		kanjiJLPTField,
		kanjiGradeField,
		kanjiStrokesField,
		kanjiTypeField,
		pkgsearch.Foreign("kangxi", "pos", "position", "slug", "ja"),
	)

	radicalNameField     = pkgsearch.Text("name")
	radicalJaField       = pkgsearch.Text("ja", pkgsearch.Aliases("reading", "r"))
	radicalSlugField     = pkgsearch.Text("slug")
	radicalMnemonicField = pkgsearch.Text("mnemonic")
	radicalTagField      = pkgsearch.Text("tag")
	radicalKangxiField   = pkgsearch.Int("kangxi", pkgsearch.Bounds(1, 214))
	radicalStrokesField  = pkgsearch.Int("strokes", pkgsearch.Bounds(1, 32))
	radicalPosField      = pkgsearch.Enum("pos", []string{
		"hen",
		"tsukuri",
		"kanmuri",
		"ashi",
		"tare",
		"nyou",
		"kamae",
		"standalone",
	}, pkgsearch.Aliases("position"))

	radicalSchema = pkgsearch.MustNewSchema(
		radicalNameField,
		radicalJaField,
		radicalSlugField,
		radicalMnemonicField,
		radicalTagField,
		radicalKangxiField,
		radicalStrokesField,
		radicalPosField,
		pkgsearch.Foreign("on", "kun", "nanori", "meaning", "m", "etymology", "ety", "jlpt", "grade", "type", "comp"),
	)
)

// CompiledKanjiQuery holds the FTS5 MATCH expression, match-tier ranking hints,
// and structured SQL filters compiled from a raw kanji search query.
type CompiledKanjiQuery struct {
	Impossible      bool
	FTSQuery        string
	ExactText       string
	ExactLower      string
	ExactOnKana     string
	ExactKunKana    string
	PrefixLower     string
	PrefixOnKana    string
	PrefixKunKana   string
	JLPTLevel       *int
	JoyoGrade       *int
	MinStrokes      *int
	MaxStrokes      *int
	CompositionType *string
}

// CompiledRadicalQuery holds the FTS5 MATCH expression, match-tier ranking hints,
// and structured SQL filters compiled from a raw radical search query.
type CompiledRadicalQuery struct {
	Impossible    bool
	FTSQuery      string
	ExactText     string
	ExactLower    string
	ExactKunKana  string
	PrefixLower   string
	PrefixKunKana string
	KangxiNumber  *int
	StrokeCount   *int
	Position      *string
}

func parseJLPT(raw string) (int, error) {
	s := strings.TrimSpace(raw)
	if len(s) >= 2 && (s[0] == 'n' || s[0] == 'N') {
		s = s[1:]
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("invalid JLPT level %q", raw)
	}
	return n, nil
}

// CompileKanjiQuery parses raw against the kanji search schema and compiles
// FTS5 expressions, match-tier hints, and SQL filter constraints.
func CompileKanjiQuery(raw string) CompiledKanjiQuery {
	q := kanjiSchema.Parse(raw)
	if q.HasForeign() || q.HasErrors() {
		return CompiledKanjiQuery{Impossible: true}
	}

	jlpt, ok := collapseUnique(kanjiJLPTField.All(q))
	if !ok {
		return CompiledKanjiQuery{Impossible: true}
	}
	grade, ok := collapseUnique(kanjiGradeField.All(q))
	if !ok {
		return CompiledKanjiQuery{Impossible: true}
	}
	compType, ok := collapseUnique(kanjiTypeField.All(q))
	if !ok {
		return CompiledKanjiQuery{Impossible: true}
	}
	strokeRange, ok := collapseRanges(kanjiStrokesField.All(q))
	if !ok {
		return CompiledKanjiQuery{Impossible: true}
	}

	out := CompiledKanjiQuery{
		JLPTLevel:       jlpt,
		JoyoGrade:       grade,
		MinStrokes:      strokeRange.Min,
		MaxStrokes:      strokeRange.Max,
		CompositionType: compType,
	}

	freeTerms := q.FreeTerms()
	ons := kanjiOnField.All(q)
	kuns := kanjiKunField.All(q)
	nanoris := kanjiNanoriField.All(q)
	readings := kanjiReadingField.All(q)
	meanings := kanjiMeaningField.All(q)
	mnemonics := kanjiMnemonicField.All(q)
	etymologies := kanjiEtymologyField.All(q)
	tags := kanjiTagField.All(q)

	var exprs []fts5.Expr
	for _, t := range freeTerms {
		exprs = appendIfNonNil(exprs, compileKanjiFreeTerm(t))
	}
	for _, t := range ons {
		exprs = appendIfNonNil(exprs, compileReadingTerm(t, readingScopeOn))
	}
	for _, t := range kuns {
		exprs = appendIfNonNil(exprs, compileReadingTerm(t, readingScopeKun))
	}
	for _, t := range nanoris {
		exprs = appendIfNonNil(exprs, compileReadingTerm(t, readingScopeNanori))
	}
	for _, t := range readings {
		exprs = appendIfNonNil(exprs, compileReadingTerm(t, readingScopeAll))
	}
	for _, t := range meanings {
		exprs = appendIfNonNil(exprs, fts5.Columns([]string{"meanings_primary", "meanings_secondary"}, termAtom(t)))
	}
	for _, t := range mnemonics {
		exprs = appendIfNonNil(exprs, fts5.Column("mnemonics", termAtom(t)))
	}
	for _, t := range etymologies {
		exprs = appendIfNonNil(exprs, fts5.Column("etymology", termAtom(t)))
	}
	for _, t := range tags {
		exprs = appendIfNonNil(exprs, fts5.Column("tags", termAtom(t)))
	}

	if len(exprs) > 0 {
		out.FTSQuery = fts5.Build(fts5.And(exprs...))
	}

	populateKanjiHints(&out, freeTerms, meanings, ons, kuns, readings)
	return out
}

// CompileRadicalQuery parses raw against the radical search schema and compiles
// FTS5 expressions, match-tier hints, and SQL filter constraints.
func CompileRadicalQuery(raw string) CompiledRadicalQuery {
	q := radicalSchema.Parse(raw)
	if q.HasForeign() || q.HasErrors() {
		return CompiledRadicalQuery{Impossible: true}
	}

	kangxi, ok := collapseUnique(radicalKangxiField.All(q))
	if !ok {
		return CompiledRadicalQuery{Impossible: true}
	}
	strokes, ok := collapseUnique(radicalStrokesField.All(q))
	if !ok {
		return CompiledRadicalQuery{Impossible: true}
	}
	pos, ok := collapseUnique(radicalPosField.All(q))
	if !ok {
		return CompiledRadicalQuery{Impossible: true}
	}

	out := CompiledRadicalQuery{
		KangxiNumber: kangxi,
		StrokeCount:  strokes,
		Position:     pos,
	}

	freeTerms := q.FreeTerms()
	names := radicalNameField.All(q)
	jas := radicalJaField.All(q)
	slugs := radicalSlugField.All(q)
	mnemonics := radicalMnemonicField.All(q)
	tags := radicalTagField.All(q)

	var exprs []fts5.Expr
	for _, t := range freeTerms {
		exprs = appendIfNonNil(exprs, compileRadicalFreeTerm(t))
	}
	for _, t := range names {
		exprs = appendIfNonNil(exprs, fts5.Column("names", termAtom(t)))
	}
	for _, t := range jas {
		exprs = appendIfNonNil(exprs, compileRadicalJaTerm(t))
	}
	for _, t := range slugs {
		exprs = appendIfNonNil(exprs, fts5.Column("slug", termAtom(t)))
	}
	for _, t := range mnemonics {
		exprs = appendIfNonNil(exprs, fts5.Column("mnemonics", termAtom(t)))
	}
	for _, t := range tags {
		exprs = appendIfNonNil(exprs, fts5.Column("tags", termAtom(t)))
	}

	if len(exprs) > 0 {
		out.FTSQuery = fts5.Build(fts5.And(exprs...))
	}

	populateRadicalHints(&out, freeTerms, names, slugs, jas)
	return out
}

type readingScope int

const (
	readingScopeOn readingScope = iota
	readingScopeKun
	readingScopeNanori
	readingScopeAll
)

func compileKanjiFreeTerm(t pkgsearch.Term) fts5.Expr {
	val := strings.TrimSpace(norm.NFC.String(t.Value))
	if val == "" {
		return nil
	}
	base := termAtom(pkgsearch.Term{Value: val, Quoted: t.Quoted})

	switch ClassifyScript(val) {
	case ScriptKatakana:
		hira := KatakanaToHiragana(val)
		if hira == val {
			return base
		}
		return fts5.Or(
			base,
			fts5.Columns([]string{"kun_kana", "nanori_kana"}, termAtomValue(hira, t.Quoted)),
		)
	case ScriptHiragana:
		kata := HiraganaToKatakana(val)
		if kata == val {
			return base
		}
		return fts5.Or(
			base,
			fts5.Column("on_kana", termAtomValue(kata, t.Quoted)),
		)
	case ScriptKanaMixed:
		hira := KatakanaToHiragana(val)
		kata := HiraganaToKatakana(val)
		return fts5.Or(
			base,
			fts5.Column("on_kana", termAtomValue(kata, t.Quoted)),
			fts5.Columns([]string{"kun_kana", "nanori_kana"}, termAtomValue(hira, t.Quoted)),
		)
	case ScriptLatin:
		hira, ok := RomajiToHiragana(val)
		if !ok {
			return base
		}
		kata := HiraganaToKatakana(hira)
		return fts5.Or(
			base,
			fts5.Column("on_kana", termAtomValue(kata, t.Quoted)),
			fts5.Columns([]string{"kun_kana", "nanori_kana"}, termAtomValue(hira, t.Quoted)),
		)
	default:
		return base
	}
}

func compileReadingTerm(t pkgsearch.Term, scope readingScope) fts5.Expr {
	val := strings.TrimSpace(norm.NFC.String(t.Value))
	if val == "" {
		return nil
	}
	script := ClassifyScript(val)
	atom := termAtomValue(val, t.Quoted)

	var romajiCols []string
	var hiraCols []string
	var includeOn bool
	switch scope {
	case readingScopeOn:
		romajiCols = []string{"on_romaji"}
		includeOn = true
	case readingScopeKun:
		romajiCols = []string{"kun_romaji"}
		hiraCols = []string{"kun_kana"}
	case readingScopeNanori:
		romajiCols = []string{"nanori_romaji"}
		hiraCols = []string{"nanori_kana"}
	case readingScopeAll:
		romajiCols = []string{"on_romaji", "kun_romaji", "nanori_romaji"}
		hiraCols = []string{"kun_kana", "nanori_kana"}
		includeOn = true
	}

	switch script {
	case ScriptLatin:
		exprs := []fts5.Expr{fts5.Columns(romajiCols, atom)}
		if hira, ok := RomajiToHiragana(val); ok {
			if includeOn {
				exprs = append(exprs, fts5.Column("on_kana", termAtomValue(HiraganaToKatakana(hira), t.Quoted)))
			}
			if len(hiraCols) > 0 {
				exprs = append(exprs, fts5.Columns(hiraCols, termAtomValue(hira, t.Quoted)))
			}
		}
		return fts5.Or(exprs...)
	case ScriptHiragana, ScriptKatakana, ScriptKanaMixed:
		var exprs []fts5.Expr
		if includeOn {
			kata := HiraganaToKatakana(val)
			exprs = append(exprs, fts5.Column("on_kana", termAtomValue(kata, t.Quoted)))
			if scope == readingScopeOn && val != kata {
				exprs = append(exprs, fts5.Column("on_kana", atom))
			}
		}
		if len(hiraCols) > 0 {
			hira := KatakanaToHiragana(val)
			exprs = append(exprs, fts5.Columns(hiraCols, termAtomValue(hira, t.Quoted)))
			if val != hira {
				exprs = append(exprs, fts5.Columns(hiraCols, atom))
			}
		}
		return fts5.Or(exprs...)
	default:
		allCols := make([]string, 0, len(romajiCols)+len(hiraCols)+1)
		if includeOn {
			allCols = append(allCols, "on_kana")
		}
		allCols = append(allCols, hiraCols...)
		allCols = append(allCols, romajiCols...)
		return fts5.Columns(allCols, atom)
	}
}

func compileRadicalFreeTerm(t pkgsearch.Term) fts5.Expr {
	val := strings.TrimSpace(norm.NFC.String(t.Value))
	if val == "" {
		return nil
	}
	base := termAtomValue(val, t.Quoted)

	switch ClassifyScript(val) {
	case ScriptKatakana, ScriptKanaMixed:
		hira := KatakanaToHiragana(val)
		if hira == val {
			return base
		}
		return fts5.Or(base, fts5.Column("japanese_name", termAtomValue(hira, t.Quoted)))
	case ScriptLatin:
		hira, ok := RomajiToHiragana(val)
		if !ok {
			return base
		}
		return fts5.Or(base, fts5.Column("japanese_name", termAtomValue(hira, t.Quoted)))
	default:
		return base
	}
}

func compileRadicalJaTerm(t pkgsearch.Term) fts5.Expr {
	val := strings.TrimSpace(norm.NFC.String(t.Value))
	if val == "" {
		return nil
	}
	atom := termAtomValue(val, t.Quoted)

	switch ClassifyScript(val) {
	case ScriptLatin:
		if hira, ok := RomajiToHiragana(val); ok {
			return fts5.Or(
				fts5.Column("japanese_name_romaji", atom),
				fts5.Column("japanese_name", termAtomValue(hira, t.Quoted)),
			)
		}
		return fts5.Column("japanese_name_romaji", atom)
	case ScriptHiragana, ScriptKatakana, ScriptKanaMixed:
		hira := KatakanaToHiragana(val)
		if hira == val {
			return fts5.Column("japanese_name", atom)
		}
		return fts5.Or(
			fts5.Column("japanese_name", termAtomValue(hira, t.Quoted)),
			fts5.Column("japanese_name", atom),
		)
	default:
		return fts5.Columns([]string{"japanese_name", "japanese_name_romaji"}, atom)
	}
}

func populateKanjiHints(
	out *CompiledKanjiQuery,
	freeTerms, meanings, ons, kuns, readings []pkgsearch.Term,
) {
	if len(freeTerms) == 1 {
		t := freeTerms[0]
		val := strings.TrimSpace(norm.NFC.String(t.Value))
		if val != "" {
			switch ClassifyScript(val) {
			case ScriptKanji:
				out.ExactText = val
			case ScriptHiragana:
				out.ExactKunKana = val
				out.ExactOnKana = HiraganaToKatakana(val)
				if !t.Quoted {
					out.PrefixKunKana = out.ExactKunKana
					out.PrefixOnKana = out.ExactOnKana
				}
			case ScriptKatakana:
				out.ExactOnKana = val
				out.ExactKunKana = KatakanaToHiragana(val)
				if !t.Quoted {
					out.PrefixOnKana = out.ExactOnKana
					out.PrefixKunKana = out.ExactKunKana
				}
			case ScriptKanaMixed:
				out.ExactOnKana = HiraganaToKatakana(val)
				out.ExactKunKana = KatakanaToHiragana(val)
				if !t.Quoted {
					out.PrefixOnKana = out.ExactOnKana
					out.PrefixKunKana = out.ExactKunKana
				}
			case ScriptLatin:
				lower := strings.ToLower(val)
				out.ExactLower = lower
				if !t.Quoted {
					out.PrefixLower = lower
				}
				if hira, ok := RomajiToHiragana(val); ok {
					kata := HiraganaToKatakana(hira)
					out.ExactKunKana = hira
					out.ExactOnKana = kata
					if !t.Quoted {
						out.PrefixKunKana = hira
						out.PrefixOnKana = kata
					}
				}
			default:
				lower := strings.ToLower(val)
				out.ExactLower = lower
				if !t.Quoted {
					out.PrefixLower = lower
				}
			}
		}
	} else if len(freeTerms) == 0 && len(meanings) == 1 {
		val := strings.TrimSpace(norm.NFC.String(meanings[0].Value))
		if val != "" {
			lower := strings.ToLower(val)
			out.ExactLower = lower
			if !meanings[0].Quoted {
				out.PrefixLower = lower
			}
		}
	}

	if len(ons) == 1 {
		if kata, ok := toKatakanaHint(ons[0].Value); ok {
			out.ExactOnKana = kata
			out.PrefixOnKana = ""
			if !ons[0].Quoted {
				out.PrefixOnKana = kata
			}
		}
	}
	if len(kuns) == 1 {
		if hira, ok := toHiraganaHint(kuns[0].Value); ok {
			out.ExactKunKana = hira
			out.PrefixKunKana = ""
			if !kuns[0].Quoted {
				out.PrefixKunKana = hira
			}
		}
	}
	if len(freeTerms) == 0 && len(ons) == 0 && len(kuns) == 0 && len(readings) == 1 {
		if hira, ok := toHiraganaHint(readings[0].Value); ok {
			kata := HiraganaToKatakana(hira)
			out.ExactKunKana = hira
			out.ExactOnKana = kata
			if !readings[0].Quoted {
				out.PrefixKunKana = hira
				out.PrefixOnKana = kata
			}
		}
	}
}

func populateRadicalHints(
	out *CompiledRadicalQuery,
	freeTerms, names, slugs, jas []pkgsearch.Term,
) {
	if len(freeTerms) == 1 {
		t := freeTerms[0]
		val := strings.TrimSpace(norm.NFC.String(t.Value))
		if val != "" {
			switch ClassifyScript(val) {
			case ScriptKanji:
				out.ExactText = val
			case ScriptHiragana, ScriptKatakana, ScriptKanaMixed:
				hira := KatakanaToHiragana(val)
				out.ExactKunKana = hira
				if !t.Quoted {
					out.PrefixKunKana = hira
				}
			case ScriptLatin:
				lower := strings.ToLower(val)
				out.ExactLower = lower
				if !t.Quoted {
					out.PrefixLower = lower
				}
				if hira, ok := RomajiToHiragana(val); ok {
					out.ExactKunKana = hira
					if !t.Quoted {
						out.PrefixKunKana = hira
					}
				}
			default:
				lower := strings.ToLower(val)
				out.ExactLower = lower
				if !t.Quoted {
					out.PrefixLower = lower
				}
			}
		}
	} else if len(freeTerms) == 0 {
		switch {
		case len(names) == 1 && len(slugs) == 0:
			setLowerHint(&out.ExactLower, &out.PrefixLower, names[0])
		case len(slugs) == 1 && len(names) == 0:
			setLowerHint(&out.ExactLower, &out.PrefixLower, slugs[0])
		}
	}

	if len(jas) == 1 {
		if hira, ok := toHiraganaHint(jas[0].Value); ok {
			out.ExactKunKana = hira
			out.PrefixKunKana = ""
			if !jas[0].Quoted {
				out.PrefixKunKana = hira
			}
		}
	}
}

func setLowerHint(exactDst, prefixDst *string, t pkgsearch.Term) {
	val := strings.TrimSpace(norm.NFC.String(t.Value))
	if val == "" {
		return
	}
	lower := strings.ToLower(val)
	*exactDst = lower
	if !t.Quoted {
		*prefixDst = lower
	}
}

func toHiraganaHint(raw string) (string, bool) {
	val := strings.TrimSpace(norm.NFC.String(raw))
	if val == "" {
		return "", false
	}
	switch ClassifyScript(val) {
	case ScriptHiragana, ScriptKatakana, ScriptKanaMixed:
		return KatakanaToHiragana(val), true
	case ScriptLatin:
		return RomajiToHiragana(val)
	default:
		return "", false
	}
}

func toKatakanaHint(raw string) (string, bool) {
	val := strings.TrimSpace(norm.NFC.String(raw))
	if val == "" {
		return "", false
	}
	switch ClassifyScript(val) {
	case ScriptHiragana, ScriptKatakana, ScriptKanaMixed:
		return HiraganaToKatakana(val), true
	case ScriptLatin:
		return RomajiToKatakana(val)
	default:
		return "", false
	}
}

func termAtom(t pkgsearch.Term) fts5.Expr {
	return termAtomValue(strings.TrimSpace(norm.NFC.String(t.Value)), t.Quoted)
}

func termAtomValue(val string, quoted bool) fts5.Expr {
	if quoted {
		return fts5.Phrase(val)
	}
	return fts5.Term(val, true)
}

func appendIfNonNil(exprs []fts5.Expr, expr fts5.Expr) []fts5.Expr {
	if expr == nil {
		return exprs
	}
	return append(exprs, expr)
}

func collapseUnique[T comparable](vals []T) (*T, bool) {
	if len(vals) == 0 {
		return nil, true
	}
	first := vals[0]
	for _, v := range vals[1:] {
		if v != first {
			return nil, false
		}
	}
	return &first, true
}

func collapseRanges(ranges []pkgsearch.Range) (pkgsearch.Range, bool) {
	if len(ranges) == 0 {
		return pkgsearch.Range{}, true
	}
	acc := ranges[0]
	for _, r := range ranges[1:] {
		var ok bool
		acc, ok = acc.Intersect(r)
		if !ok {
			return pkgsearch.Range{}, false
		}
	}
	return acc, true
}
