// Package search implements Japanese script classification and kana/romaji
// conversion helpers for Momiji's lexicon search engine.
package search

import (
	"slices"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// ScriptKind classifies the primary writing system of a normalized query or term.
type ScriptKind string

const (
	// ScriptKanji indicates CJK unified ideographs / Kangxi radicals only.
	ScriptKanji ScriptKind = "kanji"
	// ScriptKatakana indicates katakana characters only.
	ScriptKatakana ScriptKind = "katakana"
	// ScriptHiragana indicates hiragana characters only.
	ScriptHiragana ScriptKind = "hiragana"
	// ScriptKanaMixed indicates a mix of hiragana and katakana without kanji or Latin.
	ScriptKanaMixed ScriptKind = "kana_mixed"
	// ScriptJapaneseMixed indicates a mix of kanji and kana without Latin (e.g. 食べる).
	ScriptJapaneseMixed ScriptKind = "japanese_mixed"
	// ScriptLatin indicates ASCII or diacritic Latin letters without CJK or kana.
	ScriptLatin ScriptKind = "latin"
	// ScriptOther indicates empty input, digits/punctuation only, or mixed scripts.
	ScriptOther ScriptKind = "other"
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

	prolongedMark       rune = 0x30FC // ー
	middleDot           rune = 0x30FB // ・
	ideographicIterMark rune = 0x3005 // 々

	maxRomajiVariants = 32
)

// ClassifyScript normalizes s to NFC, trims surrounding whitespace, and classifies
// its script across kanji, katakana, hiragana, mixed kana, Latin, and other.
func ClassifyScript(s string) ScriptKind {
	normalized := strings.TrimSpace(norm.NFC.String(s))
	if normalized == "" {
		return ScriptOther
	}

	var (
		hasKanji     bool
		hasHiragana  bool
		hasKatakana  bool
		hasLatin     bool
		hasProlonged bool
		hasIterKanji bool
		hasOther     bool
	)

	for _, r := range normalized {
		switch {
		case unicode.IsSpace(r):
			continue
		case r == prolongedMark:
			hasProlonged = true
		case r == ideographicIterMark:
			hasIterKanji = true
		case isKanjiRune(r):
			hasKanji = true
		case isHiraganaRune(r):
			hasHiragana = true
		case isKatakanaRune(r):
			hasKatakana = true
		case isLatinRune(r):
			hasLatin = true
		case isNeutralPunct(r):
			continue
		default:
			hasOther = true
		}
	}

	if hasIterKanji && !hasKanji {
		hasOther = true
	}

	if hasOther {
		return ScriptOther
	}

	// Treat the prolonged sound mark (ー) as katakana only when standalone or
	// accompanied by katakana, so hiragana words like らーめん stay ScriptHiragana.
	if hasProlonged && !hasHiragana && !hasKanji && !hasLatin {
		hasKatakana = true
	}

	scriptCount := 0
	if hasKanji {
		scriptCount++
	}
	if hasHiragana || hasKatakana {
		scriptCount++
	}
	if hasLatin {
		scriptCount++
	}
	if scriptCount != 1 {
		if hasKanji && (hasHiragana || hasKatakana) && !hasLatin {
			return ScriptJapaneseMixed
		}
		return ScriptOther
	}

	switch {
	case hasKanji:
		return ScriptKanji
	case hasLatin:
		return ScriptLatin
	case hasHiragana && hasKatakana:
		return ScriptKanaMixed
	case hasHiragana:
		return ScriptHiragana
	case hasKatakana:
		return ScriptKatakana
	default:
		return ScriptOther
	}
}

func isKanjiRune(r rune) bool {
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

func isHiraganaRune(r rune) bool {
	return (r >= hiraganaMin && r <= hiraganaMax) ||
		r == hiraganaIterMark ||
		r == hiraganaIterVoice
}

func isKatakanaRune(r rune) bool {
	return (r >= katakanaMin && r <= katakanaMax) ||
		(r >= 0x30F7 && r <= 0x30FA) || // ヷヸヹヺ
		r == katakanaIterMark ||
		r == katakanaIterVoice ||
		(r >= 0x31F0 && r <= 0x31FF) // Katakana Phonetic Extensions
}

func isLatinRune(r rune) bool {
	return (r >= 'a' && r <= 'z') ||
		(r >= 'A' && r <= 'Z') ||
		unicode.Is(unicode.Latin, r)
}

func isNeutralPunct(r rune) bool {
	return r == '\'' || r == '-' || r == '.' || r == middleDot || r == '〜' || r == '~'
}

// HiraganaToKatakana converts hiragana runes in s to their katakana
// equivalents after NFC normalization, preserving prolonged sound marks and
// mapping hiragana iteration marks to katakana iteration marks.
func HiraganaToKatakana(s string) string {
	normalized := norm.NFC.String(s)
	var b strings.Builder
	b.Grow(len(normalized))
	for _, r := range normalized {
		if isHiraganaRune(r) {
			b.WriteRune(r + kanaOffset)
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// KatakanaToHiragana converts katakana runes in s to their hiragana
// equivalents after NFC normalization, preserving prolonged sound marks (ー)
// and mapping katakana iteration marks to hiragana iteration marks.
func KatakanaToHiragana(s string) string {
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
	return b.String()
}

var kanaDigraphToRomaji = map[string]string{
	// Standard yōon.
	"きゃ": "kya", "きゅ": "kyu", "きょ": "kyo",
	"しゃ": "sha", "しゅ": "shu", "しょ": "sho",
	"ちゃ": "cha", "ちゅ": "chu", "ちょ": "cho",
	"にゃ": "nya", "にゅ": "nyu", "にょ": "nyo",
	"ひゃ": "hya", "ひゅ": "hyu", "ひょ": "hyo",
	"みゃ": "mya", "みゅ": "myu", "みょ": "myo",
	"りゃ": "rya", "りゅ": "ryu", "りょ": "ryo",
	"ぎゃ": "gya", "ぎゅ": "gyu", "ぎょ": "gyo",
	"じゃ": "ja", "じゅ": "ju", "じょ": "jo",
	"ぢゃ": "ja", "ぢゅ": "ju", "ぢょ": "jo",
	"びゃ": "bya", "びゅ": "byu", "びょ": "byo",
	"ぴゃ": "pya", "ぴゅ": "pyu", "ぴょ": "pyo",

	// Extended kana combinations.
	"ふぁ": "fa", "ふぃ": "fi", "ふぇ": "fe", "ふぉ": "fo",
	"ふゃ": "fya", "ふゅ": "fyu", "ふょ": "fyo",
	"てぃ": "ti", "てゅ": "tyu", "とぅ": "tu",
	"でぃ": "di", "でゅ": "dyu", "どぅ": "du",
	"ちぇ": "che", "しぇ": "she", "じぇ": "je", "にぇ": "nye", "ひぇ": "hye",
	"うぃ": "wi", "うぇ": "we", "うぉ": "wo",
	"ゔぁ": "va", "ゔぃ": "vi", "ゔぇ": "ve", "ゔぉ": "vo", "ゔゅ": "vyu",
	"つぁ": "tsa", "つぃ": "tsi", "つぇ": "tse", "つぉ": "tso",
	"くぁ": "kwa", "くぃ": "kwi", "くぇ": "kwe", "くぉ": "kwo",
	"ぐぁ": "gwa", "ぐぃ": "gwi", "ぐぇ": "gwe", "ぐぉ": "gwo",
	"いぇ": "ye",
}

var kanaMonographToRomaji = map[rune]string{
	'あ': "a", 'い': "i", 'う': "u", 'え': "e", 'お': "o",
	'か': "ka", 'き': "ki", 'く': "ku", 'け': "ke", 'こ': "ko",
	'さ': "sa", 'し': "shi", 'す': "su", 'せ': "se", 'そ': "so",
	'た': "ta", 'ち': "chi", 'つ': "tsu", 'て': "te", 'と': "to",
	'な': "na", 'に': "ni", 'ぬ': "nu", 'ね': "ne", 'の': "no",
	'は': "ha", 'ひ': "hi", 'ふ': "fu", 'へ': "he", 'ほ': "ho",
	'ま': "ma", 'み': "mi", 'む': "mu", 'め': "me", 'も': "mo",
	'や': "ya", 'ゆ': "yu", 'よ': "yo",
	'ら': "ra", 'り': "ri", 'る': "ru", 'れ': "re", 'ろ': "ro",
	'わ': "wa", 'ゐ': "wi", 'ゑ': "we", 'を': "wo",
	'が': "ga", 'ぎ': "gi", 'ぐ': "gu", 'げ': "ge", 'ご': "go",
	'ざ': "za", 'じ': "ji", 'ず': "zu", 'ぜ': "ze", 'ぞ': "zo",
	'だ': "da", 'ぢ': "ji", 'づ': "zu", 'で': "de", 'ど': "do",
	'ば': "ba", 'び': "bi", 'ぶ': "bu", 'べ': "be", 'ぼ': "bo",
	'ぱ': "pa", 'ぴ': "pi", 'ぷ': "pu", 'ぺ': "pe", 'ぽ': "po",
	'ゔ': "vu",
	'ヷ': "va", 'ヸ': "vi", 'ヹ': "ve", 'ヺ': "vo",
	'ぁ': "a", 'ぃ': "i", 'ぅ': "u", 'ぇ': "e", 'ぉ': "o",
	'ゃ': "ya", 'ゅ': "yu", 'ょ': "yo", 'ゎ': "wa",
	'ゕ': "ka", 'ゖ': "ke",
}

// KanaToRomaji converts stored katakana or hiragana readings into normalized
// lowercase ASCII Hepburn romaji tokens, plus alternate variants (long-vowel
// ou/oo/o, sokuon tch/cch, and nasal n/m before b/p/m) for FTS5 indexing.
func KanaToRomaji(kana string) []string {
	normalized := strings.TrimSpace(norm.NFC.String(kana))
	if normalized == "" {
		return nil
	}

	fields := strings.Fields(normalized)
	out := make([]string, 0, len(fields)*2)
	seen := make(map[string]struct{}, len(fields)*2)

	for _, field := range fields {
		hira := KatakanaToHiragana(field)
		tokens := convertHiraganaWordToRomaji(hira)
		for _, tok := range tokens {
			if tok == "" {
				continue
			}
			if _, ok := seen[tok]; ok {
				continue
			}
			seen[tok] = struct{}{}
			out = append(out, tok)
		}
	}

	if len(out) == 0 {
		return nil
	}
	return out
}

type romajiSegment struct {
	options []string
}

func convertHiraganaWordToRomaji(hira string) []string {
	runes := cleanReadingRunes(hira)
	if len(runes) == 0 {
		return nil
	}

	segments := make([]romajiSegment, 0, len(runes))
	lastBase := ""
	canProlong := false

	for i := 0; i < len(runes); {
		r := runes[i]

		if r == prolongedMark {
			if canProlong && lastBase != "" {
				v := lastBase[len(lastBase)-1]
				switch v {
				case 'o':
					segments = append(segments, romajiSegment{options: []string{"o", "u", ""}})
				case 'a', 'i', 'u', 'e':
					segments = append(segments, romajiSegment{options: []string{string(v), ""}})
				}
			}
			lastBase = ""
			canProlong = false
			i++
			continue
		}

		if r == 'っ' {
			opts := sokuonOptions(runes, i+1)
			if len(opts) > 0 {
				segments = append(segments, romajiSegment{options: opts})
			}
			lastBase = ""
			canProlong = false
			i++
			continue
		}

		if r == 'ん' {
			opts := nasalOptions(runes, i+1)
			segments = append(segments, romajiSegment{options: opts})
			lastBase = ""
			canProlong = false
			i++
			continue
		}

		// Check hiragana long-vowel sequences before consuming the vowel rune.
		if r == 'う' && canProlong && lastBase != "" {
			v := lastBase[len(lastBase)-1]
			if v == 'o' {
				segments = append(segments, romajiSegment{options: []string{"u", "o", ""}})
				lastBase = ""
				canProlong = false
				i++
				continue
			}
			if v == 'u' {
				segments = append(segments, romajiSegment{options: []string{"u", ""}})
				lastBase = ""
				canProlong = false
				i++
				continue
			}
		}
		if r == 'お' && canProlong && lastBase != "" && lastBase[len(lastBase)-1] == 'o' {
			segments = append(segments, romajiSegment{options: []string{"o", "u", ""}})
			lastBase = ""
			canProlong = false
			i++
			continue
		}

		if i+1 < len(runes) {
			pair := string(runes[i : i+2])
			if rom, ok := kanaDigraphToRomaji[pair]; ok {
				segments = append(segments, romajiSegment{options: []string{rom}})
				lastBase = rom
				canProlong = true
				i += 2
				continue
			}
		}

		if rom, ok := kanaMonographToRomaji[r]; ok {
			segments = append(segments, romajiSegment{options: []string{rom}})
			lastBase = rom
			canProlong = true
			i++
			continue
		}

		// Non-kana character breaks long-vowel chaining and is skipped so only ASCII
		// kana readings are emitted.
		lastBase = ""
		canProlong = false
		i++
	}

	return expandRomajiSegments(segments)
}

func cleanReadingRunes(hira string) []rune {
	runes := make([]rune, 0, len(hira))
	for _, r := range hira {
		if r == '.' || r == '-' || r == middleDot {
			continue
		}
		runes = append(runes, r)
	}
	return runes
}

func sokuonOptions(runes []rune, nextIdx int) []string {
	for nextIdx < len(runes) && runes[nextIdx] == 'っ' {
		nextIdx++
	}
	if nextIdx >= len(runes) {
		return nil
	}

	nextRom := lookupNextRomaji(runes, nextIdx)
	if nextRom == "" {
		return nil
	}
	if strings.HasPrefix(nextRom, "ch") {
		return []string{"t", "c"}
	}
	first := nextRom[0]
	if first == 'a' || first == 'i' || first == 'u' || first == 'e' || first == 'o' {
		return nil
	}
	return []string{string(first)}
}

func nasalOptions(runes []rune, nextIdx int) []string {
	if nextIdx >= len(runes) {
		return []string{"n"}
	}
	nextRom := lookupNextRomaji(runes, nextIdx)
	if nextRom == "" {
		return []string{"n"}
	}
	switch nextRom[0] {
	case 'b', 'p', 'm':
		return []string{"n", "m"}
	default:
		return []string{"n"}
	}
}

func lookupNextRomaji(runes []rune, idx int) string {
	if idx >= len(runes) {
		return ""
	}
	if idx+1 < len(runes) {
		if rom, ok := kanaDigraphToRomaji[string(runes[idx:idx+2])]; ok {
			return rom
		}
	}
	if rom, ok := kanaMonographToRomaji[runes[idx]]; ok {
		return rom
	}
	return ""
}

func expandRomajiSegments(segments []romajiSegment) []string {
	if len(segments) == 0 {
		return nil
	}
	acc := []string{""}
	for _, seg := range segments {
		if len(seg.options) == 0 {
			continue
		}
		next := make([]string, 0, min(maxRomajiVariants, len(acc)*len(seg.options)))
		seen := make(map[string]struct{}, min(maxRomajiVariants, len(acc)*len(seg.options)))
		for _, prefix := range acc {
			for _, opt := range seg.options {
				cand := prefix + opt
				if _, ok := seen[cand]; ok {
					continue
				}
				seen[cand] = struct{}{}
				next = append(next, cand)
				if len(next) >= maxRomajiVariants {
					break
				}
			}
			if len(next) >= maxRomajiVariants {
				break
			}
		}
		acc = next
	}
	return acc
}

var romajiToHiraganaTable = map[string]string{
	// 4-char tokens.
	"ltsu": "っ", "xtsu": "っ",

	// 3-char yōon & Kunrei/Hepburn/IME tokens.
	"kya": "きゃ", "kyi": "きぃ", "kyu": "きゅ", "kye": "きぇ", "kyo": "きょ",
	"sha": "しゃ", "shi": "し", "shu": "しゅ", "she": "しぇ", "sho": "しょ",
	"sya": "しゃ", "syi": "しぃ", "syu": "しゅ", "sye": "しぇ", "syo": "しょ",
	"cha": "ちゃ", "chi": "ち", "chu": "ちゅ", "che": "ちぇ", "cho": "ちょ",
	"tya": "ちゃ", "tyi": "ちぃ", "tyu": "ちゅ", "tye": "ちぇ", "tyo": "ちょ",
	"cya": "ちゃ", "cyi": "ちぃ", "cyu": "ちゅ", "cye": "ちぇ", "cyo": "ちょ",
	"tsu": "つ", "tsa": "つぁ", "tsi": "つぃ", "tse": "つぇ", "tso": "つぉ",
	"thi": "てぃ", "thu": "てゅ",
	"dhi": "でぃ", "dhu": "でゅ",
	"nya": "にゃ", "nyi": "にぃ", "nyu": "にゅ", "nye": "にぇ", "nyo": "にょ",
	"hya": "ひゃ", "hyi": "ひぃ", "hyu": "ひゅ", "hye": "ひぇ", "hyo": "ひょ",
	"fya": "ふゃ", "fyu": "ふゅ", "fyo": "ふょ",
	"mya": "みゃ", "myi": "みぃ", "myu": "みゅ", "mye": "みぇ", "myo": "みょ",
	"rya": "りゃ", "ryi": "りぃ", "ryu": "りゅ", "rye": "りぇ", "ryo": "りょ",
	"gya": "ぎゃ", "gyi": "ぎぃ", "gyu": "ぎゅ", "gye": "ぎぇ", "gyo": "ぎょ",
	"zya": "じゃ", "zyi": "じぃ", "zyu": "じゅ", "zye": "じぇ", "zyo": "じょ",
	"jya": "じゃ", "jyi": "じぃ", "jyu": "じゅ", "jye": "じぇ", "jyo": "じょ",
	"dya": "ぢゃ", "dyi": "ぢぃ", "dyu": "ぢゅ", "dye": "ぢぇ", "dyo": "ぢょ",
	"dzu": "づ",
	"bya": "びゃ", "byi": "びぃ", "byu": "びゅ", "bye": "びぇ", "byo": "びょ",
	"pya": "ぴゃ", "pyi": "ぴぃ", "pyu": "ぴゅ", "pye": "ぴぇ", "pyo": "ぴょ",
	"vya": "ゔゃ", "vyu": "ゔゅ", "vyo": "ゔょ",
	"kwa": "くぁ", "kwi": "くぃ", "kwe": "くぇ", "kwo": "くぉ",
	"gwa": "ぐぁ", "gwi": "ぐぃ", "gwe": "ぐぇ", "gwo": "ぐぉ",
	"wha": "うぁ", "whi": "うぃ", "whe": "うぇ", "who": "うぉ",

	// 3-char small kana.
	"ltu": "っ", "xtu": "っ",
	"lya": "ゃ", "lyi": "ぃ", "lyu": "ゅ", "lye": "ぇ", "lyo": "ょ",
	"xya": "ゃ", "xyi": "ぃ", "xyu": "ゅ", "xye": "ぇ", "xyo": "ょ",
	"lwa": "ゎ", "xwa": "ゎ",
	"lka": "ゕ", "xka": "ゕ",
	"lke": "ゖ", "xke": "ゖ",

	// 2-char kana.
	"ka": "か", "ki": "き", "ku": "く", "ke": "け", "ko": "こ",
	"sa": "さ", "si": "し", "su": "す", "se": "せ", "so": "そ",
	"ta": "た", "ti": "ち", "tu": "つ", "te": "て", "to": "と",
	"na": "な", "ni": "に", "nu": "ぬ", "ne": "ね", "no": "の",
	"ha": "は", "hi": "ひ", "hu": "ふ", "fu": "ふ", "he": "へ", "ho": "ほ",
	"fa": "ふぁ", "fi": "ふぃ", "fe": "ふぇ", "fo": "ふぉ",
	"ma": "ま", "mi": "み", "mu": "む", "me": "め", "mo": "も",
	"ya": "や", "yi": "い", "yu": "ゆ", "ye": "いぇ", "yo": "よ",
	"ra": "ら", "ri": "り", "ru": "る", "re": "れ", "ro": "ろ",
	"wa": "わ", "wi": "ゐ", "wu": "う", "we": "ゑ", "wo": "を",
	"ga": "が", "gi": "ぎ", "gu": "ぐ", "ge": "げ", "go": "ご",
	"za": "ざ", "zi": "じ", "zu": "ず", "ze": "ぜ", "zo": "ぞ",
	"ja": "じゃ", "ji": "じ", "ju": "じゅ", "je": "じぇ", "jo": "じょ",
	"da": "だ", "di": "ぢ", "du": "づ", "de": "で", "do": "ど",
	"ba": "ば", "bi": "び", "bu": "ぶ", "be": "べ", "bo": "ぼ",
	"pa": "ぱ", "pi": "ぴ", "pu": "ぷ", "pe": "ぺ", "po": "ぽ",
	"va": "ゔぁ", "vi": "ゔぃ", "vu": "ゔ", "ve": "ゔぇ", "vo": "ゔぉ",

	// 2-char small kana.
	"la": "ぁ", "li": "ぃ", "lu": "ぅ", "le": "ぇ", "lo": "ぉ",
	"xa": "ぁ", "xi": "ぃ", "xu": "ぅ", "xe": "ぇ", "xo": "ぉ",

	// 1-char vowels.
	"a": "あ", "i": "い", "u": "う", "e": "え", "o": "お",
}

// RomajiToHiragana converts case-insensitive Latin romaji (Modified Hepburn,
// Kunrei-shiki, Nihon-shiki, IME small-kana/sokuon/nn/n', and macrons) into
// hiragana. It returns ok=true only when the full trimmed non-empty input
// converts cleanly with no unconverted characters.
func RomajiToHiragana(raw string) (string, bool) {
	normalized := strings.TrimSpace(norm.NFC.String(raw))
	if normalized == "" {
		return "", false
	}

	fields := strings.Fields(strings.ToLower(normalized))
	if len(fields) == 0 {
		return "", false
	}

	converted := make([]string, 0, len(fields))
	for _, word := range fields {
		hira, ok := convertRomajiWordToHiragana(word)
		if !ok {
			return "", false
		}
		converted = append(converted, hira)
	}
	return strings.Join(converted, " "), true
}

// RomajiToKatakana converts case-insensitive Latin romaji into katakana.
// It returns ok=true only when the full trimmed non-empty input converts
// cleanly with no unconverted characters.
func RomajiToKatakana(raw string) (string, bool) {
	hira, ok := RomajiToHiragana(raw)
	if !ok {
		return "", false
	}
	return HiraganaToKatakana(hira), true
}

func convertRomajiWordToHiragana(word string) (string, bool) {
	expanded := expandMacrons(word)
	if expanded == "" {
		return "", false
	}
	for i := 0; i < len(expanded); i++ {
		if expanded[i] > unicode.MaxASCII {
			return "", false
		}
	}

	var b strings.Builder
	b.Grow(len(expanded) * 2)
	wroteKana := false

	for i := 0; i < len(expanded); {
		ch := expanded[i]

		// Prolonged sound mark in IME romaji ("ra-men" -> "らーめん").
		if ch == '-' {
			if !wroteKana {
				return "", false
			}
			b.WriteRune(prolongedMark)
			i++
			continue
		}

		// Handle nasal 'n' (na-row, n', nn, and n before consonants or end of word).
		if ch == 'n' {
			if consumed, kana, ok := matchNasalOrNaRow(expanded, i); ok {
				b.WriteString(kana)
				wroteKana = true
				i += consumed
				continue
			}
		}

		// Handle Hepburn 'm' before 'b', 'p', or 'm'+vowel (e.g. shimbun, homba, samma).
		if ch == 'm' && i+1 < len(expanded) {
			next := expanded[i+1]
			if next == 'b' || next == 'p' || (next == 'm' && i+2 < len(expanded) && isASCIIVowel(expanded[i+2])) {
				b.WriteRune('ん')
				wroteKana = true
				i++
				continue
			}
		}

		// Longest-match lookup (4 down to 1 ASCII bytes).
		matched := false
		for size := min(4, len(expanded)-i); size >= 1; size-- {
			if kana, ok := romajiToHiraganaTable[expanded[i:i+size]]; ok {
				b.WriteString(kana)
				wroteKana = true
				i += size
				matched = true
				break
			}
		}
		if matched {
			continue
		}

		// Doubled consonants / sokuon (e.g. tta -> った, tchi/cchi -> っち).
		if isSokuonDouble(expanded, i) {
			b.WriteRune('っ')
			wroteKana = true
			i++
			continue
		}

		return "", false
	}

	if !wroteKana {
		return "", false
	}
	return b.String(), true
}

func expandMacrons(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch r {
		case 'ā':
			b.WriteString("aa")
		case 'ī':
			b.WriteString("ii")
		case 'ū':
			b.WriteString("uu")
		case 'ē':
			b.WriteString("ee")
		case 'ō':
			b.WriteString("ou")
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func matchNasalOrNaRow(s string, i int) (consumed int, kana string, ok bool) {
	// Prefer explicit na-row / ny-row syllables before treating 'n' as ん.
	for size := min(3, len(s)-i); size >= 2; size-- {
		if k, exists := romajiToHiraganaTable[s[i:i+size]]; exists {
			return size, k, true
		}
	}

	// Trailing 'n'.
	if i+1 == len(s) {
		return 1, "ん", true
	}

	next := s[i+1]
	if next == '\'' {
		return 2, "ん", true
	}

	if next == 'n' {
		// Words like minna, onna, konnichiwa encode ん + な-row as n + n<vowel>.
		if i+2 < len(s) && isASCIIVowel(s[i+2]) {
			return 1, "ん", true
		}
		if i+2 < len(s) && s[i+2] == '\'' {
			return 3, "ん", true
		}
		return 2, "ん", true
	}

	// 'ny' without a following vowel (e.g. partial prefix "kiny") must fail on 'y'
	// rather than converting to ん + unconverted 'y', which happens naturally below.
	if next >= 'a' && next <= 'z' && !isASCIIVowel(next) {
		return 1, "ん", true
	}

	return 0, "", false
}

var sokuonConsonants = []byte{'b', 'c', 'd', 'f', 'g', 'h', 'j', 'k', 'p', 'r', 's', 't', 'v', 'w', 'y', 'z'}

func isSokuonDouble(s string, i int) bool {
	if i+1 >= len(s) {
		return false
	}
	cur := s[i]
	if !slices.Contains(sokuonConsonants, cur) {
		return false
	}
	if cur == 't' && strings.HasPrefix(s[i+1:], "ch") {
		return true
	}
	return s[i+1] == cur
}

func isASCIIVowel(b byte) bool {
	return b == 'a' || b == 'i' || b == 'u' || b == 'e' || b == 'o'
}
