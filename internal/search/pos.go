package search

import (
	"slices"
	"strings"
)

// VocabPOSCategory identifies a coarse, user-facing part-of-speech filter group
// backed by a bitmask column on vocab.pos_mask for fast zero-join filtering.
type VocabPOSCategory string

const (
	POSNoun         VocabPOSCategory = "noun"
	POSVerb         VocabPOSCategory = "verb"
	POSIAdjective   VocabPOSCategory = "i_adjective"
	POSNaAdjective  VocabPOSCategory = "na_adjective"
	POSAdverb       VocabPOSCategory = "adverb"
	POSParticle     VocabPOSCategory = "particle"
	POSConjunction  VocabPOSCategory = "conjunction"
	POSInterjection VocabPOSCategory = "interjection"
	POSExpression   VocabPOSCategory = "expression"
	POSCounter      VocabPOSCategory = "counter"
	POSPronoun      VocabPOSCategory = "pronoun"
	POSPrefix       VocabPOSCategory = "prefix"
	POSSuffix       VocabPOSCategory = "suffix"
	POSAuxiliary    VocabPOSCategory = "auxiliary"
)

// AllVocabPOSCategories lists all supported coarse POS filter categories in stable order.
var AllVocabPOSCategories = []VocabPOSCategory{
	POSNoun,
	POSVerb,
	POSIAdjective,
	POSNaAdjective,
	POSAdverb,
	POSParticle,
	POSConjunction,
	POSInterjection,
	POSExpression,
	POSCounter,
	POSPronoun,
	POSPrefix,
	POSSuffix,
	POSAuxiliary,
}

var vocabPOSBitByCategory = map[VocabPOSCategory]int64{
	POSNoun:         1 << 0,
	POSVerb:         1 << 1,
	POSIAdjective:   1 << 2,
	POSNaAdjective:  1 << 3,
	POSAdverb:       1 << 4,
	POSParticle:     1 << 5,
	POSConjunction:  1 << 6,
	POSInterjection: 1 << 7,
	POSExpression:   1 << 8,
	POSCounter:      1 << 9,
	POSPronoun:      1 << 10,
	POSPrefix:       1 << 11,
	POSSuffix:       1 << 12,
	POSAuxiliary:    1 << 13,
}

// Valid reports whether c is a supported coarse POS category.
func (c VocabPOSCategory) Valid() bool {
	_, ok := vocabPOSBitByCategory[c]
	return ok
}

// Bit returns the pos_mask bit for c, or 0 if invalid.
func (c VocabPOSCategory) Bit() int64 {
	return vocabPOSBitByCategory[c]
}

// VocabPOSMaskFromCodes converts canonical JMdict POS entity codes (e.g. "v1", "v5r",
// "adj-i", "n", "vs-i") into the combined coarse vocab.pos_mask bitmask.
func VocabPOSMaskFromCodes(codes []string) int64 {
	var mask int64
	for _, raw := range codes {
		code := strings.ToLower(strings.TrimSpace(raw))
		if code == "" {
			continue
		}
		mask |= jmdictPOSCodeBit(code)
	}
	return mask
}

// VocabPOSMaskFromCategories combines coarse POS filter categories into a bitmask.
// Returns (mask, invalidCategory) if any entry is unrecognized.
func VocabPOSMaskFromCategories(categories []string) (int64, string) {
	var mask int64
	for _, raw := range categories {
		cat := VocabPOSCategory(strings.ToLower(strings.TrimSpace(raw)))
		bit, ok := vocabPOSBitByCategory[cat]
		if !ok {
			return 0, raw
		}
		mask |= bit
	}
	return mask, ""
}

// VocabPOSCategoriesFromMask returns the coarse POS categories represented in mask.
func VocabPOSCategoriesFromMask(mask int64) []VocabPOSCategory {
	out := make([]VocabPOSCategory, 0, len(AllVocabPOSCategories))
	for _, cat := range AllVocabPOSCategories {
		if mask&vocabPOSBitByCategory[cat] != 0 {
			out = append(out, cat)
		}
	}
	return out
}

// SegmentCharsForFTS emits space-separated Unicode characters for non-empty text
// so SQLite FTS5 unicode61 can match arbitrary adjacent CJK substrings via phrase queries.
func SegmentCharsForFTS(s string) string {
	var b strings.Builder
	first := true
	for _, r := range s {
		if r == ' ' || r == '\t' || r == '\n' || r == '\r' || r == '　' {
			continue
		}
		if !first {
			b.WriteByte(' ')
		}
		b.WriteRune(r)
		first = false
	}
	return b.String()
}

// DedupeStrings preserves first-seen order while skipping empty/duplicate values.
func DedupeStrings(in []string) []string {
	out := make([]string, 0, len(in))
	for _, s := range in {
		if s == "" || slices.Contains(out, s) {
			continue
		}
		out = append(out, s)
	}
	return out
}

func jmdictPOSCodeBit(code string) int64 {
	switch {
	case code == "n" || strings.HasPrefix(code, "n-"):
		return vocabPOSBitByCategory[POSNoun]
	case code == "pn":
		return vocabPOSBitByCategory[POSPronoun]
	case code == "ctr":
		return vocabPOSBitByCategory[POSCounter]
	case code == "pref":
		return vocabPOSBitByCategory[POSPrefix]
	case code == "suf":
		return vocabPOSBitByCategory[POSSuffix]
	case code == "prt":
		return vocabPOSBitByCategory[POSParticle]
	case code == "conj":
		return vocabPOSBitByCategory[POSConjunction]
	case code == "int":
		return vocabPOSBitByCategory[POSInterjection]
	case code == "exp":
		return vocabPOSBitByCategory[POSExpression]
	case code == "adv" || code == "adv-to":
		return vocabPOSBitByCategory[POSAdverb]
	case code == "aux" || code == "aux-v" || code == "aux-adj" || code == "cop":
		return vocabPOSBitByCategory[POSAuxiliary]
	case code == "adj-i" || code == "adj-ix" || code == "adj-kari" || code == "adj-ku" || code == "adj-shiku":
		return vocabPOSBitByCategory[POSIAdjective]
	case code == "adj-na" || code == "adj-nari" || code == "adj-t":
		return vocabPOSBitByCategory[POSNaAdjective]
	case code == "v1" || code == "v1-s" || code == "vk" || code == "vn" || code == "vr" ||
		code == "vs" || code == "vs-c" || code == "vs-i" || code == "vs-s" ||
		code == "vt" || code == "vi" || code == "vz" || code == "v-unspec" ||
		strings.HasPrefix(code, "v5") || strings.HasPrefix(code, "v4") || strings.HasPrefix(code, "v2"):
		return vocabPOSBitByCategory[POSVerb]
	default:
		return 0
	}
}
