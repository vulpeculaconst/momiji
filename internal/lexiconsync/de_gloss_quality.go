package lexiconsync

import (
	"cmp"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"github.com/vulpeculaconst/momiji/internal/search"
)

const (
	germanGlossTierClean      = 0
	germanGlossTierMinorNoise = 1
	germanGlossTierVerbose    = 2
	germanGlossTierCitation   = 3

	germanGlossConciseMaxRunes = 32
	germanGlossMediumMaxRunes  = 45
	germanGlossLeadInMaxRunes  = 35

	germanGlossEncyclopedicParenMinRunes = 28
)

var (
	reFilmVonCitation  = regexp.MustCompile(`(?i)\([^)]*\bfilm\s+von\b[^)]*\)`)
	reFilmYearCitation = regexp.MustCompile(`(?i)\([^)]*\bfilm\s*;\s*(?:1\d{3}|20\d{2})\b[^)]*\)`)
	reYearSpanCitation = regexp.MustCompile(`\([^)]*\b(?:1\d{3}|20\d{2})\s*[-–—]\s*(?:1\d{3}|20\d{2})\b[^)]*\)`)
	reOrphanPunctSpace = regexp.MustCompile(`\s+([,.;:)])`)

	romajiMacronFold = strings.NewReplacer(
		"ā", "a", "ī", "i", "ū", "u", "ē", "e", "ō", "o",
		"â", "a", "î", "i", "û", "u", "ê", "e", "ô", "o",
		"Ā", "a", "Ī", "i", "Ū", "u", "Ē", "e", "Ō", "o",
		"Â", "a", "Î", "i", "Û", "u", "Ê", "e", "Ô", "o",
	)
)

type germanGlossScore struct {
	noiseTier     int
	conciseBucket int
	runeLen       int
	origIdx       int
}

type germanGlossCandidate struct {
	text           string
	isExplicitExpl bool
	origIdx        int
	score          germanGlossScore
}

// kanaToRomaji converts hiragana or katakana text into lowercase Hepburn romaji
// using the repository's shared kana converter (gojūon, dakuten, handakuten,
// yōon, sokuon, chōonpu, and syllabic ん).
func kanaToRomaji(kana string) string {
	normalized := strings.TrimSpace(norm.NFC.String(kana))
	if normalized == "" {
		return ""
	}
	fields := strings.Fields(normalized)
	parts := make([]string, 0, len(fields))
	for _, field := range fields {
		hira := search.KatakanaToHiragana(field)
		variants := search.KanaToRomaji(hira)
		if len(variants) > 0 && variants[0] != "" {
			parts = append(parts, variants[0])
		}
	}
	return strings.Join(parts, " ")
}

// buildReadingRomajiSet builds a normalized set of romaji variants (including
// long-vowel variants from search.KanaToRomaji) for detecting reading-echo
// proper nouns and work/film title glosses.
func buildReadingRomajiSet(readings ...string) map[string]struct{} {
	out := make(map[string]struct{})
	for _, reading := range readings {
		trimmed := strings.TrimSpace(norm.NFC.String(reading))
		if trimmed == "" {
			continue
		}
		hira := search.KatakanaToHiragana(trimmed)
		for _, variant := range search.KanaToRomaji(hira) {
			key := foldRomajiForMatch(variant)
			if len(key) >= 2 {
				out[key] = struct{}{}
			}
		}
	}
	return out
}

func foldRomajiForMatch(s string) string {
	s = norm.NFC.String(strings.TrimSpace(s))
	if s == "" {
		return ""
	}
	return strings.ToLower(romajiMacronFold.Replace(s))
}

func normalizeGermanGlossWhitespace(raw string) string {
	s := norm.NFC.String(raw)
	s = strings.ReplaceAll(s, "\u00a0", " ")
	return strings.Join(strings.Fields(s), " ")
}

// cleanGermanGloss normalizes whitespace/NFC and removes verbose encyclopedic
// parentheticals (> 28 runes containing ';' or digits) and empty parentheses
// while keeping short disambiguations like "(Personen)" or "(Med.)".
func cleanGermanGloss(raw string) string {
	normalized := normalizeGermanGlossWhitespace(raw)
	if normalized == "" {
		return ""
	}

	stripped := stripEncyclopedicParens(normalized)
	cleaned := tidyGermanGlossPunctuation(stripped)
	if cleaned == "" {
		return tidyGermanGlossPunctuation(normalized)
	}
	return cleaned
}

func stripEncyclopedicParens(s string) string {
	var b strings.Builder
	b.Grow(len(s))

	depth := 0
	parenStart := -1
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		switch r {
		case '(':
			if depth == 0 {
				parenStart = i
			}
			depth++
		case ')':
			if depth == 0 {
				b.WriteString(s[i : i+size])
				i += size
				continue
			}
			depth--
			if depth == 0 && parenStart >= 0 {
				inner := s[parenStart+1 : i]
				if !shouldStripGermanParen(inner) {
					b.WriteString(s[parenStart : i+size])
				}
				parenStart = -1
			}
		default:
			if depth == 0 {
				b.WriteString(s[i : i+size])
			}
		}
		i += size
	}
	// Preserve unclosed trailing parenthesis verbatim.
	if depth > 0 && parenStart >= 0 {
		b.WriteString(s[parenStart:])
	}
	return b.String()
}

func shouldStripGermanParen(inner string) bool {
	trimmed := strings.TrimSpace(inner)
	if trimmed == "" {
		return true
	}
	if utf8.RuneCountInString(trimmed) <= germanGlossEncyclopedicParenMinRunes {
		return false
	}
	if strings.ContainsRune(trimmed, ';') {
		return true
	}
	for _, r := range trimmed {
		if r >= '0' && r <= '9' {
			return true
		}
	}
	return false
}

func tidyGermanGlossPunctuation(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	s = reOrphanPunctSpace.ReplaceAllString(s, "$1")
	s = strings.TrimLeft(s, " ,;:-–—/")
	s = strings.TrimRight(s, " ,;:-–—/")
	return strings.TrimSpace(s)
}

func hasBiographicalOrFilmCitation(gloss string) bool {
	return reFilmVonCitation.MatchString(gloss) ||
		reFilmYearCitation.MatchString(gloss) ||
		reYearSpanCitation.MatchString(gloss)
}

func isReadingEchoOrWorkTitle(gloss string, readingRomaji map[string]struct{}) bool {
	if len(readingRomaji) == 0 {
		return false
	}
	key := foldRomajiForMatch(strings.Trim(gloss, " .!?,;:"))
	if _, ok := readingRomaji[key]; ok {
		return true
	}
	for _, sep := range []string{" - ", " – ", " — "} {
		if idx := strings.Index(gloss, sep); idx > 0 {
			head := foldRomajiForMatch(gloss[:idx])
			if _, ok := readingRomaji[head]; ok {
				return true
			}
		}
	}
	return false
}

func isBareDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !unicode.IsDigit(r) || r > '9' {
			return false
		}
	}
	return true
}

func hasVerboseGermanLeadIn(gloss string) bool {
	lower := strings.ToLower(gloss)
	return strings.HasPrefix(lower, "etw. ") ||
		strings.HasPrefix(lower, "jmdn. ") ||
		strings.HasPrefix(lower, "jmdm. ")
}

func classifyGermanGloss(gloss string, readingRomaji map[string]struct{}, isExplicitExpl bool) germanGlossScore {
	runeLen := utf8.RuneCountInString(gloss)
	conciseBucket := 0
	switch {
	case runeLen > germanGlossMediumMaxRunes:
		conciseBucket = 2
	case runeLen > germanGlossConciseMaxRunes:
		conciseBucket = 1
	}

	noiseTier := germanGlossTierClean
	switch {
	case isReadingEchoOrWorkTitle(gloss, readingRomaji) || hasBiographicalOrFilmCitation(gloss):
		noiseTier = germanGlossTierCitation
	case runeLen > germanGlossMediumMaxRunes || (runeLen > germanGlossLeadInMaxRunes && hasVerboseGermanLeadIn(gloss)):
		noiseTier = germanGlossTierVerbose
	case isExplicitExpl || strings.Contains(gloss, "(Abk.)") || isBareDigits(gloss):
		noiseTier = germanGlossTierMinorNoise
	}

	return germanGlossScore{
		noiseTier:     noiseTier,
		conciseBucket: conciseBucket,
		runeLen:       runeLen,
	}
}

func compareGermanGlossScore(a, b germanGlossScore) int {
	if c := cmp.Compare(a.noiseTier, b.noiseTier); c != 0 {
		return c
	}
	if c := cmp.Compare(a.conciseBucket, b.conciseBucket); c != 0 {
		return c
	}
	return cmp.Compare(a.origIdx, b.origIdx)
}

func cleanAndRankGermanGlosses(candidates []germanGlossCandidate, readingRomaji map[string]struct{}) []germanGlossCandidate {
	if len(candidates) == 0 {
		return nil
	}

	bestIdxByKey := make(map[string]int, len(candidates))
	out := make([]germanGlossCandidate, 0, len(candidates))

	for _, cand := range candidates {
		rawNorm := normalizeGermanGlossWhitespace(cand.text)
		if rawNorm == "" || !utf8.ValidString(rawNorm) {
			continue
		}
		preStripCitation := hasBiographicalOrFilmCitation(rawNorm)
		cleaned := cleanGermanGloss(rawNorm)
		if cleaned == "" || !utf8.ValidString(cleaned) {
			continue
		}

		score := classifyGermanGloss(cleaned, readingRomaji, cand.isExplicitExpl)
		if preStripCitation && score.noiseTier < germanGlossTierCitation {
			score.noiseTier = germanGlossTierCitation
		}
		score.origIdx = cand.origIdx

		ranked := germanGlossCandidate{
			text:           cleaned,
			isExplicitExpl: cand.isExplicitExpl,
			origIdx:        cand.origIdx,
			score:          score,
		}

		key := strings.ToLower(cleaned)
		if prevIdx, exists := bestIdxByKey[key]; exists {
			if compareGermanGlossScore(ranked.score, out[prevIdx].score) < 0 {
				out[prevIdx] = ranked
			}
			continue
		}
		bestIdxByKey[key] = len(out)
		out = append(out, ranked)
	}

	slices.SortStableFunc(out, func(a, b germanGlossCandidate) int {
		return compareGermanGlossScore(a.score, b.score)
	})
	return out
}
