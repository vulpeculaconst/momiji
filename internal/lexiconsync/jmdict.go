package lexiconsync

import (
	"cmp"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"github.com/vulpeculaconst/momiji/internal/search"
)

const maxJMdictMeaningsPerKanji = 8

var (
	reEntityDecl = regexp.MustCompile(`<!ENTITY\s+([^\s]+)\s+(?:"([^"]*)"|'([^']*)')\s*>`)

	excludedJMdictKanjiInfo = map[string]struct{}{
		"rK":    {},
		"oK":    {},
		"iK":    {},
		"sK":    {},
		"ateji": {},
	}

	excludedJMdictReadingInfo = map[string]struct{}{
		"ok": {},
		"ik": {},
		"sk": {},
		"rk": {},
	}

	excludedJMdictSenseMisc = map[string]struct{}{
		"arch":  {},
		"obs":   {},
		"obsc":  {},
		"rare":  {},
		"vulg":  {},
		"derog": {},
		"abbr":  {},
		"sl":    {},
		"chn":   {},
		"hist":  {},
		"joc":   {},
	}
)

// KanjiReadingIndex stores normalized Hiragana readings (on + kun) for a single kanji character.
type KanjiReadingIndex struct {
	Readings map[string]struct{}
}

// BuildKanjiReadingIndex constructs a normalized per-character reading index from parsed KANJIDIC2 entries.
func BuildKanjiReadingIndex(parsed []ParsedKanji) map[string]KanjiReadingIndex {
	index := make(map[string]KanjiReadingIndex, len(parsed))
	for _, pk := range parsed {
		char := norm.NFC.String(strings.TrimSpace(pk.Character))
		if char == "" || utf8.RuneCountInString(char) != 1 {
			continue
		}
		readings := make(map[string]struct{}, len(pk.Readings)*2)
		for _, r := range pk.Readings {
			if r.Type != "on" && r.Type != "kun" {
				continue
			}
			stem := normalizeKanaForMatch(r.Reading)
			if stem != "" {
				readings[stem] = struct{}{}
			}
			if r.Okurigana != "" {
				full := normalizeKanaForMatch(r.Reading + r.Okurigana)
				if full != "" {
					readings[full] = struct{}{}
				}
			}
		}
		index[char] = KanjiReadingIndex{Readings: readings}
	}
	return index
}

func normalizeKanaForMatch(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	return norm.NFC.String(search.KatakanaToHiragana(trimmed))
}

type xmlJMdictEntry struct {
	EntSeq string       `xml:"ent_seq"`
	KEles  []xmlJMdictK `xml:"k_ele"`
	REles  []xmlJMdictR `xml:"r_ele"`
	Senses []xmlJMdictS `xml:"sense"`
}

type xmlJMdictK struct {
	Keb  string   `xml:"keb"`
	Info []string `xml:"ke_inf"`
	Pri  []string `xml:"ke_pri"`
}

type xmlJMdictR struct {
	Reb   string   `xml:"reb"`
	Restr []string `xml:"re_restr"`
	Info  []string `xml:"re_inf"`
	Pri   []string `xml:"re_pri"`
}

type xmlJMdictS struct {
	StagK []string     `xml:"stagk"`
	Misc  []string     `xml:"misc"`
	Gloss []xmlJMdictG `xml:"gloss"`
}

type xmlJMdictG struct {
	Attrs []xml.Attr `xml:",any,attr"`
	Value string     `xml:",chardata"`
}

type jmdictKanjiCandidate struct {
	tier   int
	entSeq int64
	gloss  []string
}

// ParseJMdictGermanKanji stream-parses raw XML or gzipped JMdict payloads and extracts
// high-confidence single-kanji German meanings cross-matched against KANJIDIC2 readings.
func ParseJMdictGermanKanji(data []byte, targets map[string]KanjiReadingIndex) (map[string][]ParsedMeaning, error) {
	rc, err := openMaybeGzipReader(data, maxJMdictDecompressedBytes)
	if err != nil {
		return nil, fmt.Errorf("jmdict: %w", err)
	}
	defer func() {
		_ = rc.Close()
	}()

	dec := xml.NewDecoder(rc)
	dec.Entity = make(map[string]string, 300)
	codeByValue := make(map[string]string, 300)

	candidates := make(map[string][]jmdictKanjiCandidate)
	sawRoot := false

	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("jmdict: decode xml: %w", err)
		}

		switch t := tok.(type) {
		case xml.Directive:
			registerDTDEntities(t, dec.Entity, codeByValue)
		case xml.StartElement:
			if t.Name.Local == "JMdict" {
				sawRoot = true
				continue
			}
			if t.Name.Local != "entry" {
				continue
			}

			var raw xmlJMdictEntry
			if err := dec.DecodeElement(&raw, &t); err != nil {
				return nil, fmt.Errorf("jmdict: decode entry: %w", err)
			}
			if len(targets) == 0 {
				continue
			}
			collectJMdictEntryCandidates(raw, targets, codeByValue, candidates)
		}
	}

	if !sawRoot {
		return nil, errors.New("jmdict: missing <JMdict> root element")
	}

	return finalizeJMdictMeanings(candidates), nil
}

func registerDTDEntities(directive xml.Directive, entities map[string]string, codeByValue map[string]string) {
	matches := reEntityDecl.FindAllSubmatch(directive, -1)
	for _, m := range matches {
		if len(m) < 4 {
			continue
		}
		name := strings.TrimSpace(string(m[1]))
		if name == "" {
			continue
		}
		val := string(m[2])
		if val == "" && len(m[3]) > 0 {
			val = string(m[3])
		}
		entities[name] = val
		if val != "" {
			codeByValue[val] = name
		}
	}
}

func collectJMdictEntryCandidates(
	raw xmlJMdictEntry,
	targets map[string]KanjiReadingIndex,
	codeByValue map[string]string,
	out map[string][]jmdictKanjiCandidate,
) {
	type matchedK struct {
		char string
		pri  []string
	}

	var matchedKs []matchedK
	for _, ke := range raw.KEles {
		keb := norm.NFC.String(strings.TrimSpace(ke.Keb))
		if keb == "" || utf8.RuneCountInString(keb) != 1 {
			continue
		}
		if _, isTarget := targets[keb]; !isTarget {
			continue
		}
		if hasExcludedMarker(ke.Info, excludedJMdictKanjiInfo, codeByValue) {
			continue
		}
		matchedKs = append(matchedKs, matchedK{char: keb, pri: ke.Pri})
	}
	if len(matchedKs) == 0 {
		return
	}

	entSeq, _ := strconv.ParseInt(strings.TrimSpace(raw.EntSeq), 10, 64)

	for _, mk := range matchedKs {
		idx := targets[mk.char]
		if !jmdictReadingMatches(raw.REles, mk.char, idx, codeByValue) {
			continue
		}

		glosses, allUK := extractJMdictGermanSenses(raw.Senses, mk.char, codeByValue)
		if len(glosses) == 0 {
			continue
		}

		tier := computeJMdictPriorityTier(mk.pri, raw.REles, mk.char, allUK)
		out[mk.char] = append(out[mk.char], jmdictKanjiCandidate{
			tier:   tier,
			entSeq: entSeq,
			gloss:  glosses,
		})
	}
}

func jmdictReadingMatches(reles []xmlJMdictR, keb string, idx KanjiReadingIndex, codeByValue map[string]string) bool {
	if len(idx.Readings) == 0 {
		return false
	}
	for _, re := range reles {
		if hasExcludedMarker(re.Info, excludedJMdictReadingInfo, codeByValue) {
			continue
		}
		if len(re.Restr) > 0 && !containsNormalized(re.Restr, keb) {
			continue
		}
		reb := normalizeKanaForMatch(re.Reb)
		if reb == "" {
			continue
		}
		if _, ok := idx.Readings[reb]; ok {
			return true
		}
	}
	return false
}

func extractJMdictGermanSenses(
	senses []xmlJMdictS,
	keb string,
	codeByValue map[string]string,
) (glosses []string, allUK bool) {
	allUK = true
	var sawSenseWithGerman bool

	for _, sense := range senses {
		if len(sense.StagK) > 0 && !containsNormalized(sense.StagK, keb) {
			continue
		}
		if hasExcludedMarker(sense.Misc, excludedJMdictSenseMisc, codeByValue) {
			continue
		}

		var senseGlosses []string
		for _, g := range sense.Gloss {
			if jmdictGlossLang(g.Attrs) != "ger" {
				continue
			}
			text := norm.NFC.String(strings.TrimSpace(g.Value))
			if text == "" || !utf8.ValidString(text) {
				continue
			}
			senseGlosses = append(senseGlosses, text)
		}
		if len(senseGlosses) == 0 {
			continue
		}

		sawSenseWithGerman = true
		if !hasMarker(sense.Misc, "uk", codeByValue) {
			allUK = false
		}
		glosses = append(glosses, senseGlosses...)
	}

	if !sawSenseWithGerman {
		return nil, false
	}
	return glosses, allUK
}

func jmdictGlossLang(attrs []xml.Attr) string {
	for _, attr := range attrs {
		if attr.Name.Local != "lang" {
			continue
		}
		switch attr.Name.Space {
		case "", "xml", "http://www.w3.org/XML/1998/namespace":
			return strings.TrimSpace(attr.Value)
		}
	}
	return ""
}

func computeJMdictPriorityTier(kePri []string, reles []xmlJMdictR, keb string, allUK bool) int {
	if allUK {
		return 3
	}
	tier := priorityTierFromTags(kePri)
	if tier < 2 {
		return tier
	}
	for _, re := range reles {
		if len(re.Restr) > 0 && !containsNormalized(re.Restr, keb) {
			continue
		}
		if rt := priorityTierFromTags(re.Pri); rt < tier {
			tier = rt
		}
	}
	return tier
}

func priorityTierFromTags(tags []string) int {
	best := 2
	for _, raw := range tags {
		tag := strings.TrimSpace(raw)
		switch {
		case tag == "ichi1" || tag == "news1" || tag == "spec1":
			return 0
		case tag == "ichi2" || tag == "news2" || tag == "spec2" || strings.HasPrefix(tag, "nf"):
			if best > 1 {
				best = 1
			}
		}
	}
	return best
}

func finalizeJMdictMeanings(candidates map[string][]jmdictKanjiCandidate) map[string][]ParsedMeaning {
	out := make(map[string][]ParsedMeaning, len(candidates))
	for char, list := range candidates {
		slices.SortStableFunc(list, func(a, b jmdictKanjiCandidate) int {
			if c := cmp.Compare(a.tier, b.tier); c != 0 {
				return c
			}
			return cmp.Compare(a.entSeq, b.entSeq)
		})

		seen := make(map[string]struct{}, maxJMdictMeaningsPerKanji)
		meanings := make([]ParsedMeaning, 0, maxJMdictMeaningsPerKanji)
		for _, cand := range list {
			for _, g := range cand.gloss {
				key := strings.ToLower(g)
				if _, dup := seen[key]; dup {
					continue
				}
				seen[key] = struct{}{}
				meanings = append(meanings, ParsedMeaning{
					Locale:    "de",
					Text:      g,
					IsPrimary: len(meanings) == 0,
					SortOrder: len(meanings),
				})
				if len(meanings) >= maxJMdictMeaningsPerKanji {
					break
				}
			}
			if len(meanings) >= maxJMdictMeaningsPerKanji {
				break
			}
		}
		if len(meanings) > 0 {
			out[char] = meanings
		}
	}
	return out
}

func hasExcludedMarker(values []string, excluded map[string]struct{}, codeByValue map[string]string) bool {
	for _, raw := range values {
		code := resolveEntityCode(raw, codeByValue)
		if _, bad := excluded[code]; bad {
			return true
		}
	}
	return false
}

func hasMarker(values []string, target string, codeByValue map[string]string) bool {
	for _, raw := range values {
		if resolveEntityCode(raw, codeByValue) == target {
			return true
		}
	}
	return false
}

func resolveEntityCode(raw string, codeByValue map[string]string) string {
	trimmed := strings.TrimSpace(raw)
	if code, ok := codeByValue[trimmed]; ok {
		return code
	}
	return trimmed
}

func containsNormalized(items []string, target string) bool {
	for _, item := range items {
		if norm.NFC.String(strings.TrimSpace(item)) == target {
			return true
		}
	}
	return false
}
