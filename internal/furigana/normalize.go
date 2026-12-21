package furigana

import (
	"slices"
	"strings"

	"golang.org/x/text/unicode/norm"
)

const (
	hiraganaMin       rune = 0x3041 // ぁ
	hiraganaMax       rune = 0x3096 // ゖ
	hiraganaIterMark  rune = 0x309D // ゝ
	hiraganaIterVoice rune = 0x309E // ゞ

	katakanaMin       rune = 0x30A1 // ァ
	katakanaMax       rune = 0x30F6 // ヶ
	katakanaIterMark  rune = 0x30FD // ヽ
	katakanaIterVoice rune = 0x30FE // ヾ

	kanaOffset rune = katakanaMin - hiraganaMin // 0x0060

	iterMark rune = 0x3005 // 々
	sokuon   rune = 'っ'
)

var (
	// unvoiceMap maps voiced (dakuten) and semi-voiced (handakuten) leading kana
	// to their candidate base voiceless kana, including yotsugana pairs.
	unvoiceMap = map[rune][]rune{
		'が': {'か'}, 'ぎ': {'き'}, 'ぐ': {'く'}, 'げ': {'け'}, 'ご': {'こ'},
		'ざ': {'さ'}, 'じ': {'し', 'ち'}, 'ず': {'す', 'つ'}, 'ぜ': {'せ'}, 'ぞ': {'そ'},
		'だ': {'た'}, 'ぢ': {'ち', 'し'}, 'づ': {'つ', 'す'}, 'で': {'て'}, 'ど': {'と'},
		'ば': {'は'}, 'び': {'ひ'}, 'ぶ': {'ふ'}, 'べ': {'へ'}, 'ぼ': {'ほ'},
		'ぱ': {'は'}, 'ぴ': {'ひ'}, 'ぷ': {'ふ'}, 'ぺ': {'へ'}, 'ぽ': {'ほ'},
	}

	// voiceMap is the forward rendaku/handakuon counterpart of unvoiceMap.
	voiceMap = map[rune][]rune{
		'か': {'が'}, 'き': {'ぎ'}, 'く': {'ぐ'}, 'け': {'げ'}, 'こ': {'ご'},
		'さ': {'ざ'}, 'し': {'じ', 'ぢ'}, 'す': {'ず', 'づ'}, 'せ': {'ぜ'}, 'そ': {'ぞ'},
		'た': {'だ'}, 'ち': {'ぢ', 'じ'}, 'つ': {'づ', 'ず'}, 'て': {'で'}, 'と': {'ど'},
		'は': {'ば', 'ぱ'}, 'ひ': {'び', 'ぴ'}, 'ふ': {'ぶ', 'ぷ'}, 'へ': {'べ', 'ぺ'}, 'ほ': {'ぼ', 'ぽ'},
	}

	// sokuonbinCodas are canonical final kana that assimilate into trailing っ.
	sokuonbinCodas = []rune{'く', 'つ', 'ち', 'き'}

	// godanInflections maps a dictionary-form final kana to valid inflected
	// replacements (ren'yōkei, mizenkei, kateikei, meirei, and euphonic stems).
	godanInflections = map[rune]string{
		'う': "いわえおっ",
		'く': "かきけこい",
		'ぐ': "がぎげごい",
		'す': "さしせそ",
		'つ': "たちてとっ",
		'ぬ': "なにねのん",
		'ぶ': "ばびべぼん",
		'む': "まみめもん",
		'る': "らりれろっ",
		'い': "くかけさ",
	}
)

// NormalizeReadingKana normalizes s to NFC, converts katakana to hiragana,
// and trims surrounding whitespace and affix punctuation ('-', '.', '・').
func NormalizeReadingKana(s string) string {
	normalized := norm.NFC.String(s)
	var b strings.Builder
	b.Grow(len(normalized))
	for _, r := range normalized {
		if (r >= katakanaMin && r <= katakanaMax) || r == katakanaIterMark || r == katakanaIterVoice {
			b.WriteRune(r - kanaOffset)
			continue
		}
		b.WriteRune(r)
	}
	return trimReadingEdges(b.String())
}

func trimReadingEdges(s string) string {
	return strings.Trim(s, " \t\n\r\u3000-.・")
}

// IsKanjiRune reports whether r is a CJK ideograph or Kangxi radical code point.
// The ideographic iteration mark (々) is not itself a kanji rune.
func IsKanjiRune(r rune) bool {
	return (r >= 0x4E00 && r <= 0x9FFF) || // CJK Unified Ideographs
		(r >= 0x3400 && r <= 0x4DBF) || // CJK Extension A
		(r >= 0xF900 && r <= 0xFAFF) || // CJK Compatibility Ideographs
		(r >= 0x2E80 && r <= 0x2EFF) || // CJK Radicals Supplement
		(r >= 0x2F00 && r <= 0x2FDF) || // Kangxi Radicals
		(r >= 0x20000 && r <= 0x2CEAF) || // CJK Extensions B-E
		(r >= 0x2CEB0 && r <= 0x2EBEF) || // CJK Extension F
		(r >= 0x2F800 && r <= 0x2FA1F) || // CJK Compatibility Ideographs Supplement
		(r >= 0x30000 && r <= 0x323AF) // CJK Extensions G-H
}

func isSokuonbinCoda(r rune) bool {
	return slices.Contains(sokuonbinCodas, r)
}

func isIchidanStemKana(r rune) bool {
	switch r {
	case 'い', 'き', 'ぎ', 'し', 'じ', 'ち', 'ぢ', 'に', 'ひ', 'び', 'ぴ', 'み', 'り',
		'え', 'け', 'げ', 'せ', 'ぜ', 'て', 'で', 'ね', 'へ', 'べ', 'ぺ', 'め', 'れ':
		return true
	default:
		return false
	}
}

type stemCandidate struct {
	stem string
	cost int // 0 exact, 1 rendaku or sokuonbin, 2 both
}

// reverseStemCandidates expands a surface reading into candidate canonical stems
// ordered by lowest phonetic transformation cost.
func reverseStemCandidates(surface string) []stemCandidate {
	if surface == "" {
		return nil
	}
	runes := []rune(surface)
	type baseVariant struct {
		runes []rune
		cost  int
	}
	variants := make([]baseVariant, 0, 1+len(unvoiceMap[runes[0]]))
	variants = append(variants, baseVariant{runes: runes, cost: 0})
	if unvoiced, ok := unvoiceMap[runes[0]]; ok {
		for _, alt := range unvoiced {
			cp := slices.Clone(runes)
			cp[0] = alt
			variants = append(variants, baseVariant{runes: cp, cost: 1})
		}
	}

	out := make([]stemCandidate, 0, len(variants)*(1+len(sokuonbinCodas)))
	seen := make(map[string]struct{}, cap(out))
	add := func(s string, cost int) {
		if _, exists := seen[s]; exists {
			return
		}
		seen[s] = struct{}{}
		out = append(out, stemCandidate{stem: s, cost: cost})
	}

	for _, v := range variants {
		add(string(v.runes), v.cost)
	}
	for _, v := range variants {
		if len(v.runes) >= 2 && v.runes[len(v.runes)-1] == sokuon {
			for _, coda := range sokuonbinCodas {
				cp := slices.Clone(v.runes)
				cp[len(cp)-1] = coda
				add(string(cp), v.cost+1)
			}
		}
	}
	return out
}

// forwardSurfaceVariants expands a canonical reading stem into surface forms
// produced by rendaku/handakuon and/or sokuonbin.
func forwardSurfaceVariants(stem string) []stemCandidate {
	if stem == "" {
		return nil
	}
	runes := []rune(stem)
	type baseVariant struct {
		runes []rune
		cost  int
	}
	variants := make([]baseVariant, 0, 1+len(voiceMap[runes[0]]))
	variants = append(variants, baseVariant{runes: runes, cost: 0})
	if voiced, ok := voiceMap[runes[0]]; ok {
		for _, alt := range voiced {
			cp := slices.Clone(runes)
			cp[0] = alt
			variants = append(variants, baseVariant{runes: cp, cost: 1})
		}
	}

	out := make([]stemCandidate, 0, len(variants)*2)
	seen := make(map[string]struct{}, cap(out))
	add := func(s string, cost int) {
		if _, exists := seen[s]; exists {
			return
		}
		seen[s] = struct{}{}
		out = append(out, stemCandidate{stem: s, cost: cost})
	}

	for _, v := range variants {
		add(string(v.runes), v.cost)
	}
	for _, v := range variants {
		if len(v.runes) >= 2 && isSokuonbinCoda(v.runes[len(v.runes)-1]) {
			cp := slices.Clone(v.runes)
			cp[len(cp)-1] = sokuon
			add(string(cp), v.cost+1)
		}
	}
	return out
}

// isRendakuOrEqual reports whether second equals first or reduces to first
// after reversing a single leading rendaku/handakuon alternation.
func isRendakuOrEqual(second, first string) bool {
	if second == first {
		return true
	}
	r2 := []rune(second)
	r1 := []rune(first)
	if len(r2) == 0 || len(r2) != len(r1) {
		return false
	}
	if !slices.Equal(r2[1:], r1[1:]) {
		return false
	}
	return slices.Contains(unvoiceMap[r2[0]], r1[0])
}

// okuriganaMatchScore scores how well literal trailing kana matches a kanji's
// canonical okurigana (4 exact, 3 canonical prefix, 2 inflected stem, 1 literal prefix, 0 none).
func okuriganaMatchScore(literal, canonical string) int {
	if literal == "" || canonical == "" {
		return 0
	}
	if literal == canonical {
		return 4
	}
	if strings.HasPrefix(canonical, literal) {
		return 3
	}
	litRunes := []rune(literal)
	canRunes := []rune(canonical)
	prefix := canRunes[:len(canRunes)-1]
	last := canRunes[len(canRunes)-1]
	if len(litRunes) >= len(prefix)+1 && slices.Equal(litRunes[:len(prefix)], prefix) {
		if alts, ok := godanInflections[last]; ok && strings.ContainsRune(alts, litRunes[len(prefix)]) {
			return 2
		}
		if len(canRunes) >= 2 && last == 'る' && isIchidanStemKana(canRunes[len(canRunes)-2]) {
			return 2
		}
	}
	if strings.HasPrefix(literal, canonical) {
		return 1
	}
	return 0
}

type readingResolution struct {
	norm        string
	okurigana   string
	readingType string
	isIrregular bool
}

func readingTypeRank(rType string) int {
	switch rType {
	case "on":
		return 0
	case "kun":
		return 1
	case "nanori":
		return 2
	default:
		return 3
	}
}

func resolveSingleKanjiReading(surfaceNorm, literalTrailing string, specs []KanjiReadingSpec) readingResolution {
	if surfaceNorm == "" {
		return readingResolution{isIrregular: true}
	}
	candidates := reverseStemCandidates(surfaceNorm)
	if len(specs) == 0 {
		return readingResolution{
			norm:        surfaceNorm,
			isIrregular: true,
		}
	}

	type scoredMatch struct {
		spec       KanjiReadingSpec
		normStem   string
		normOkuri  string
		okuriScore int
		stemCost   int
		typeRank   int
		emptyOkuri bool
	}

	var best *scoredMatch
	better := func(a, b scoredMatch) bool {
		if literalTrailing != "" {
			aHasOkuri := a.okuriScore > 0
			bHasOkuri := b.okuriScore > 0
			if aHasOkuri != bHasOkuri {
				return aHasOkuri
			}
			if a.okuriScore != b.okuriScore {
				return a.okuriScore > b.okuriScore
			}
		}
		if a.stemCost != b.stemCost {
			return a.stemCost < b.stemCost
		}
		if literalTrailing == "" && a.emptyOkuri != b.emptyOkuri {
			return a.emptyOkuri
		}
		if a.typeRank != b.typeRank {
			return a.typeRank < b.typeRank
		}
		return a.normOkuri < b.normOkuri
	}

	for _, spec := range specs {
		normStem := NormalizeReadingKana(spec.Reading)
		if normStem == "" {
			continue
		}
		normOkuri := NormalizeReadingKana(spec.Okurigana)
		for _, cand := range candidates {
			if cand.stem != normStem {
				continue
			}
			okuriScore := 0
			if literalTrailing != "" && spec.Type == "kun" && normOkuri != "" {
				okuriScore = okuriganaMatchScore(literalTrailing, normOkuri)
			}
			m := scoredMatch{
				spec:       spec,
				normStem:   normStem,
				normOkuri:  normOkuri,
				okuriScore: okuriScore,
				stemCost:   cand.cost,
				typeRank:   readingTypeRank(spec.Type),
				emptyOkuri: normOkuri == "",
			}
			if best == nil || better(m, *best) {
				cp := m
				best = &cp
			}
			break
		}
	}

	if best == nil {
		return readingResolution{
			norm:        surfaceNorm,
			isIrregular: true,
		}
	}

	okuri := ""
	if best.spec.Type == "kun" && literalTrailing != "" {
		if best.okuriScore > 0 {
			okuri = best.normOkuri
		} else {
			okuri = literalTrailing
		}
	}
	return readingResolution{
		norm:        best.normStem,
		okurigana:   okuri,
		readingType: best.spec.Type,
		isIrregular: false,
	}
}

// ExtractKanjiReadings converts furigana segments (from JmdictFurigana or
// AlignHeuristic) into per-kanji reading alignments resolved against canonical
// kanji readings and IDs. The boolean result reports whether any kanji segment
// or reading is irregular or unmatched.
//
// Kana-only inputs return (nil, false).
func ExtractKanjiReadings(
	segments []Segment,
	kanjiIDByChar map[string]int64,
	kanjiReadings map[string][]KanjiReadingSpec,
) ([]AlignedKanjiReading, bool) {
	if len(segments) == 0 {
		return nil, false
	}

	var (
		out          []AlignedKanjiReading
		anyIrregular bool
		prevKanji    rune
		charIdx      int
	)

	for i, seg := range segments {
		rubyNFC := norm.NFC.String(seg.Ruby)
		rubyRunes := []rune(rubyNFC)
		kanjiCount := 0
		for _, r := range rubyRunes {
			if IsKanjiRune(r) || (r == iterMark && prevKanji != 0) {
				kanjiCount++
			}
		}
		if kanjiCount == 0 && !slices.ContainsFunc(rubyRunes, IsKanjiRune) {
			charIdx += len(rubyRunes)
			continue
		}

		rtNFC := strings.TrimSpace(norm.NFC.String(seg.Rt))
		rtNorm := NormalizeReadingKana(rtNFC)
		if rtNFC == "" || rtNorm == "" {
			anyIrregular = true
			for _, r := range rubyRunes {
				if IsKanjiRune(r) {
					prevKanji = r
				}
			}
			charIdx += len(rubyRunes)
			continue
		}

		literalTrailing := ""
		if i+1 < len(segments) && strings.TrimSpace(segments[i+1].Rt) == "" && !containsKanji(segments[i+1].Ruby) {
			literalTrailing = NormalizeReadingKana(segments[i+1].Ruby)
		}

		// Handle X々 merged reduplication (e.g. 人々 -> ひとびと, 日々 -> ひび, 時々 -> ときどき).
		if len(rubyRunes) == 2 && IsKanjiRune(rubyRunes[0]) && rubyRunes[1] == iterMark {
			baseChar := rubyRunes[0]
			baseStr := string(baseChar)
			normRunes := []rune(rtNorm)
			if len(normRunes) >= 2 && len(normRunes)%2 == 0 {
				half := len(normRunes) / 2
				h1 := string(normRunes[:half])
				h2 := string(normRunes[half:])
				if isRendakuOrEqual(h2, h1) {
					res := resolveSingleKanjiReading(h1, "", kanjiReadings[baseStr])
					if !res.isIrregular {
						origH1, origH2 := splitReadingHalves(rtNFC, normRunes, h1, h2)
						if kanjiID, ok := kanjiIDByChar[baseStr]; ok {
							out = append(out,
								AlignedKanjiReading{
									KanjiID:     kanjiID,
									CharIndex:   charIdx,
									ReadingKana: origH1,
									ReadingNorm: res.norm,
									ReadingType: res.readingType,
									IsIrregular: false,
								},
								AlignedKanjiReading{
									KanjiID:     kanjiID,
									CharIndex:   charIdx + 1,
									ReadingKana: origH2,
									ReadingNorm: res.norm,
									ReadingType: res.readingType,
									IsIrregular: false,
								},
							)
						}
						prevKanji = baseChar
						charIdx += len(rubyRunes)
						continue
					}
				}
			}
		}

		// Single kanji (or 々 referring to the preceding kanji) segment.
		if len(rubyRunes) == 1 && (IsKanjiRune(rubyRunes[0]) || (rubyRunes[0] == iterMark && prevKanji != 0)) {
			effective := rubyRunes[0]
			if effective == iterMark {
				effective = prevKanji
			} else {
				prevKanji = effective
			}
			effStr := string(effective)
			res := resolveSingleKanjiReading(rtNorm, literalTrailing, kanjiReadings[effStr])
			if res.isIrregular {
				anyIrregular = true
			}
			if kanjiID, ok := kanjiIDByChar[effStr]; ok {
				out = append(out, AlignedKanjiReading{
					KanjiID:     kanjiID,
					CharIndex:   charIdx,
					ReadingKana: rtNFC,
					ReadingNorm: res.norm,
					Okurigana:   res.okurigana,
					ReadingType: res.readingType,
					IsIrregular: res.isIrregular,
				})
			}
			charIdx++
			continue
		}

		// Multi-kanji segment (e.g. jukujikun 今日 -> きょう, 大人 -> おとな, 二十歳 -> はたち).
		anyIrregular = true
		for j, r := range rubyRunes {
			effective := rune(0)
			switch {
			case IsKanjiRune(r):
				effective = r
				prevKanji = r
			case r == iterMark && prevKanji != 0:
				effective = prevKanji
			default:
				continue
			}
			if kanjiID, ok := kanjiIDByChar[string(effective)]; ok {
				out = append(out, AlignedKanjiReading{
					KanjiID:     kanjiID,
					CharIndex:   charIdx + j,
					ReadingKana: rtNFC,
					ReadingNorm: rtNorm,
					Okurigana:   "",
					ReadingType: "",
					IsIrregular: true,
				})
			}
		}
		charIdx += len(rubyRunes)
	}

	return out, anyIrregular
}

func splitReadingHalves(rtNFC string, normRunes []rune, h1, h2 string) (string, string) {
	origRunes := []rune(rtNFC)
	if len(origRunes) == len(normRunes) {
		half := len(origRunes) / 2
		return string(origRunes[:half]), string(origRunes[half:])
	}
	return h1, h2
}

func containsKanji(s string) bool {
	for _, r := range s {
		if IsKanjiRune(r) || r == iterMark {
			return true
		}
	}
	return false
}
