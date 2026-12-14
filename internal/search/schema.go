package search

import (
	"fmt"
	"slices"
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
		pkgsearch.Foreign("kangxi", "pos", "position", "slug", "ja", "name"),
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

	// Kanji FTS5 column sets.
	colCharacter    = fts5.Cols("character")
	colOnKana       = fts5.Cols("on_kana")
	colOnRomaji     = fts5.Cols("on_romaji")
	colKunKana      = fts5.Cols("kun_kana")
	colKunRomaji    = fts5.Cols("kun_romaji")
	colNanoriKana   = fts5.Cols("nanori_kana")
	colNanoriRomaji = fts5.Cols("nanori_romaji")
	colsKunKana     = fts5.Cols("kun_kana", "nanori_kana")
	colsAllRomaji   = fts5.Cols("on_romaji", "kun_romaji", "nanori_romaji")
	colsAllReadings = fts5.Cols("on_kana", "kun_kana", "nanori_kana", "on_romaji", "kun_romaji", "nanori_romaji")
	colsMeanings    = fts5.Cols("meanings_primary", "meanings_secondary")
	colEtymology    = fts5.Cols("etymology")

	// Shared FTS5 column sets.
	colMnemonics = fts5.Cols("mnemonics")
	colTags      = fts5.Cols("tags")

	// Radical FTS5 column sets.
	colRadicalNames    = fts5.Cols("names")
	colRadicalSlug     = fts5.Cols("slug")
	colRadicalJaName   = fts5.Cols("japanese_name")
	colRadicalJaRomaji = fts5.Cols("japanese_name_romaji")
	colsRadicalJaAll   = fts5.Cols("japanese_name", "japanese_name_romaji")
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
	JLPTLevels      []int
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

	jlpt := uniqueSortedInts(kanjiJLPTField.All(q))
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
		JLPTLevels:      jlpt,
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

	exprs := make([]fts5.Expr, 0, len(freeTerms)+len(ons)+len(kuns)+len(nanoris)+len(readings)+4)
	for _, t := range freeTerms {
		exprs = append(exprs, compileKanjiFreeTerm(t))
	}
	for _, t := range ons {
		exprs = append(exprs, compileReadingTerm(t, readingScopeOn))
	}
	for _, t := range kuns {
		exprs = append(exprs, compileReadingTerm(t, readingScopeKun))
	}
	for _, t := range nanoris {
		exprs = append(exprs, compileReadingTerm(t, readingScopeNanori))
	}
	for _, t := range readings {
		exprs = append(exprs, compileReadingTerm(t, readingScopeAll))
	}
	exprs = append(exprs,
		colsMeanings.All(meanings),
		colMnemonics.All(mnemonics),
		colEtymology.All(etymologies),
		colTags.All(tags),
	)

	out.FTSQuery = fts5.Build(fts5.And(exprs...))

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

	exprs := make([]fts5.Expr, 0, len(freeTerms)+len(jas)+4)
	for _, t := range freeTerms {
		exprs = append(exprs, compileRadicalFreeTerm(t))
	}
	exprs = append(exprs, colRadicalNames.All(names))
	for _, t := range jas {
		exprs = append(exprs, compileRadicalJaTerm(t))
	}
	exprs = append(exprs,
		colRadicalSlug.All(slugs),
		colMnemonics.All(mnemonics),
		colTags.All(tags),
	)

	out.FTSQuery = fts5.Build(fts5.And(exprs...))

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

type readingScopeSpec struct {
	kanaCols   fts5.ColumnSet
	romajiCols fts5.ColumnSet
	allCols    fts5.ColumnSet
}

var readingScopeSpecs = map[readingScope]readingScopeSpec{
	readingScopeOn: {
		kanaCols:   colOnKana,
		romajiCols: colOnRomaji,
		allCols:    fts5.Cols("on_kana", "on_romaji"),
	},
	readingScopeKun: {
		kanaCols:   colKunKana,
		romajiCols: colKunRomaji,
		allCols:    fts5.Cols("kun_kana", "kun_romaji"),
	},
	readingScopeNanori: {
		kanaCols:   colNanoriKana,
		romajiCols: colNanoriRomaji,
		allCols:    fts5.Cols("nanori_kana", "nanori_romaji"),
	},
	readingScopeAll: {
		romajiCols: colsAllRomaji,
		allCols:    colsAllReadings,
	},
}

func compileKanjiFreeTerm(t pkgsearch.Term) fts5.Expr {
	normTerm, val, ok := normalizeTerm(t)
	if !ok {
		return nil
	}

	switch ClassifyScript(val) {
	case ScriptKanji:
		return colCharacter.Exact(val)
	case ScriptKatakana:
		return colOnKana.FromTerm(normTerm)
	case ScriptHiragana:
		return colsKunKana.FromTerm(normTerm)
	case ScriptKanaMixed:
		return fts5.Or(
			fts5.FromTerm(normTerm),
			colOnKana.FromTerm(withTermValue(normTerm, HiraganaToKatakana(val))),
			colsKunKana.FromTerm(withTermValue(normTerm, KatakanaToHiragana(val))),
		)
	case ScriptLatin:
		base := fts5.FromTerm(normTerm)
		hira, ok := RomajiToHiragana(val)
		if !ok {
			return base
		}
		return fts5.Or(
			base,
			colOnKana.FromTerm(withTermValue(normTerm, HiraganaToKatakana(hira))),
			colsKunKana.FromTerm(withTermValue(normTerm, hira)),
		)
	default:
		return fts5.FromTerm(normTerm)
	}
}

func compileReadingTerm(t pkgsearch.Term, scope readingScope) fts5.Expr {
	normTerm, val, ok := normalizeTerm(t)
	if !ok {
		return nil
	}
	spec := readingScopeSpecs[scope]

	switch ClassifyScript(val) {
	case ScriptLatin:
		romajiExpr := spec.romajiCols.FromTerm(normTerm)
		hira, ok := RomajiToHiragana(val)
		if !ok {
			return romajiExpr
		}
		switch scope {
		case readingScopeOn:
			return fts5.Or(romajiExpr, colOnKana.FromTerm(withTermValue(normTerm, HiraganaToKatakana(hira))))
		case readingScopeAll:
			return fts5.Or(
				romajiExpr,
				colOnKana.FromTerm(withTermValue(normTerm, HiraganaToKatakana(hira))),
				colsKunKana.FromTerm(withTermValue(normTerm, hira)),
			)
		default:
			return fts5.Or(romajiExpr, spec.kanaCols.FromTerm(withTermValue(normTerm, hira)))
		}
	case ScriptKatakana:
		switch scope {
		case readingScopeOn, readingScopeAll:
			return colOnKana.FromTerm(normTerm)
		default:
			return spec.kanaCols.FromTerm(withTermValue(normTerm, KatakanaToHiragana(val)))
		}
	case ScriptHiragana:
		switch scope {
		case readingScopeOn:
			return colOnKana.FromTerm(withTermValue(normTerm, HiraganaToKatakana(val)))
		case readingScopeAll:
			return colsKunKana.FromTerm(normTerm)
		default:
			return spec.kanaCols.FromTerm(normTerm)
		}
	case ScriptKanaMixed:
		kata := HiraganaToKatakana(val)
		hira := KatakanaToHiragana(val)
		switch scope {
		case readingScopeOn:
			return colOnKana.FromTerm(withTermValue(normTerm, kata))
		case readingScopeAll:
			return fts5.Or(
				colOnKana.FromTerm(withTermValue(normTerm, kata)),
				colsKunKana.FromTerm(withTermValue(normTerm, hira)),
			)
		default:
			return spec.kanaCols.FromTerm(withTermValue(normTerm, hira))
		}
	default:
		return spec.allCols.FromTerm(normTerm)
	}
}

func compileRadicalFreeTerm(t pkgsearch.Term) fts5.Expr {
	normTerm, val, ok := normalizeTerm(t)
	if !ok {
		return nil
	}
	base := fts5.FromTerm(normTerm)

	switch ClassifyScript(val) {
	case ScriptKatakana, ScriptKanaMixed:
		hira := KatakanaToHiragana(val)
		if hira == val {
			return base
		}
		return fts5.Or(base, colRadicalJaName.FromTerm(withTermValue(normTerm, hira)))
	case ScriptLatin:
		hira, ok := RomajiToHiragana(val)
		if !ok {
			return base
		}
		return fts5.Or(base, colRadicalJaName.FromTerm(withTermValue(normTerm, hira)))
	default:
		return base
	}
}

func compileRadicalJaTerm(t pkgsearch.Term) fts5.Expr {
	normTerm, val, ok := normalizeTerm(t)
	if !ok {
		return nil
	}

	switch ClassifyScript(val) {
	case ScriptLatin:
		romajiExpr := colRadicalJaRomaji.FromTerm(normTerm)
		if hira, ok := RomajiToHiragana(val); ok {
			return fts5.Or(romajiExpr, colRadicalJaName.FromTerm(withTermValue(normTerm, hira)))
		}
		return romajiExpr
	case ScriptHiragana, ScriptKatakana, ScriptKanaMixed:
		hira := KatakanaToHiragana(val)
		if hira == val {
			return colRadicalJaName.FromTerm(normTerm)
		}
		return fts5.Or(
			colRadicalJaName.FromTerm(withTermValue(normTerm, hira)),
			colRadicalJaName.FromTerm(normTerm),
		)
	default:
		return colsRadicalJaAll.FromTerm(normTerm)
	}
}

func populateKanjiHints(
	out *CompiledKanjiQuery,
	freeTerms, meanings, ons, kuns, readings []pkgsearch.Term,
) {
	if len(freeTerms) == 1 {
		if normTerm, val, ok := normalizeTerm(freeTerms[0]); ok {
			switch ClassifyScript(val) {
			case ScriptKanji:
				out.ExactText = val
			case ScriptHiragana:
				setKanaHint(&out.ExactKunKana, &out.PrefixKunKana, val, normTerm.Quoted)
			case ScriptKatakana:
				setKanaHint(&out.ExactOnKana, &out.PrefixOnKana, val, normTerm.Quoted)
			case ScriptKanaMixed:
				setKanaHint(&out.ExactOnKana, &out.PrefixOnKana, HiraganaToKatakana(val), normTerm.Quoted)
				setKanaHint(&out.ExactKunKana, &out.PrefixKunKana, KatakanaToHiragana(val), normTerm.Quoted)
			case ScriptLatin:
				setLowerHint(&out.ExactLower, &out.PrefixLower, normTerm)
				if hira, ok := RomajiToHiragana(val); ok {
					setKanaHint(&out.ExactOnKana, &out.PrefixOnKana, HiraganaToKatakana(hira), normTerm.Quoted)
					setKanaHint(&out.ExactKunKana, &out.PrefixKunKana, hira, normTerm.Quoted)
				}
			default:
				setLowerHint(&out.ExactLower, &out.PrefixLower, normTerm)
			}
		}
	} else if len(freeTerms) == 0 && len(meanings) == 1 {
		setLowerHint(&out.ExactLower, &out.PrefixLower, meanings[0])
	}

	if len(ons) == 1 {
		if kata, ok := toKatakanaHint(ons[0].Value); ok {
			setKanaHint(&out.ExactOnKana, &out.PrefixOnKana, kata, ons[0].Quoted)
		}
	}
	if len(kuns) == 1 {
		if hira, ok := toHiraganaHint(kuns[0].Value); ok {
			setKanaHint(&out.ExactKunKana, &out.PrefixKunKana, hira, kuns[0].Quoted)
		}
	}
	if len(freeTerms) == 0 && len(ons) == 0 && len(kuns) == 0 && len(readings) == 1 {
		if normTerm, val, ok := normalizeTerm(readings[0]); ok {
			switch ClassifyScript(val) {
			case ScriptKatakana:
				setKanaHint(&out.ExactOnKana, &out.PrefixOnKana, val, normTerm.Quoted)
			case ScriptHiragana:
				setKanaHint(&out.ExactKunKana, &out.PrefixKunKana, val, normTerm.Quoted)
			case ScriptKanaMixed:
				setKanaHint(&out.ExactOnKana, &out.PrefixOnKana, HiraganaToKatakana(val), normTerm.Quoted)
				setKanaHint(&out.ExactKunKana, &out.PrefixKunKana, KatakanaToHiragana(val), normTerm.Quoted)
			case ScriptLatin:
				if hira, ok := RomajiToHiragana(val); ok {
					setKanaHint(&out.ExactOnKana, &out.PrefixOnKana, HiraganaToKatakana(hira), normTerm.Quoted)
					setKanaHint(&out.ExactKunKana, &out.PrefixKunKana, hira, normTerm.Quoted)
				}
			}
		}
	}
}

func populateRadicalHints(
	out *CompiledRadicalQuery,
	freeTerms, names, slugs, jas []pkgsearch.Term,
) {
	if len(freeTerms) == 1 {
		if normTerm, val, ok := normalizeTerm(freeTerms[0]); ok {
			switch ClassifyScript(val) {
			case ScriptKanji:
				out.ExactText = val
			case ScriptHiragana, ScriptKatakana, ScriptKanaMixed:
				setKanaHint(&out.ExactKunKana, &out.PrefixKunKana, KatakanaToHiragana(val), normTerm.Quoted)
			case ScriptLatin:
				setLowerHint(&out.ExactLower, &out.PrefixLower, normTerm)
				if hira, ok := RomajiToHiragana(val); ok {
					setKanaHint(&out.ExactKunKana, &out.PrefixKunKana, hira, normTerm.Quoted)
				}
			default:
				setLowerHint(&out.ExactLower, &out.PrefixLower, normTerm)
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
			setKanaHint(&out.ExactKunKana, &out.PrefixKunKana, hira, jas[0].Quoted)
		}
	}
}

func setKanaHint(exactDst, prefixDst *string, val string, quoted bool) {
	*exactDst = val
	*prefixDst = ""
	if !quoted {
		*prefixDst = val
	}
}

func setLowerHint(exactDst, prefixDst *string, t pkgsearch.Term) {
	val := strings.TrimSpace(norm.NFC.String(t.Value))
	if val == "" {
		return
	}
	lower := strings.ToLower(val)
	*exactDst = lower
	*prefixDst = ""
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

func normalizeTerm(t pkgsearch.Term) (pkgsearch.Term, string, bool) {
	val := strings.TrimSpace(norm.NFC.String(t.Value))
	if val == "" {
		return pkgsearch.Term{}, "", false
	}
	return pkgsearch.Term{Value: val, Quoted: t.Quoted}, val, true
}

func withTermValue(t pkgsearch.Term, val string) pkgsearch.Term {
	t.Value = val
	return t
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

func uniqueSortedInts(vals []int) []int {
	if len(vals) == 0 {
		return nil
	}
	out := slices.Clone(vals)
	slices.Sort(out)
	return slices.Compact(out)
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
