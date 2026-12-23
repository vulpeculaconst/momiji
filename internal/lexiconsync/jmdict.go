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

const (
	maxJMdictMeaningsPerKanji  = 8
	maxJMdictDTDDirectiveBytes = 128 << 10
	maxJMdictDTDEntities       = 1024
	maxJMdictEntityValueBytes  = 512
	maxJMdictTotalEntityBytes  = 64 << 10
	maxJMdictFormsPerEntry     = 128
	maxJMdictReadingsPerEntry  = 128
	maxJMdictSensesPerEntry    = 256
	maxJMdictGlossesPerSense   = 256

	jmdictNoNFRank = 99
)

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

// KanjiOkuriganaReading stores a normalized kun reading split into kanji stem and okurigana tail.
type KanjiOkuriganaReading struct {
	Stem      string
	Okurigana string
	FullKana  string
}

// KanjiReadingIndex stores normalized Hiragana readings (on + kun) for a single kanji character.
type KanjiReadingIndex struct {
	Readings  map[string]struct{}
	Okurigana []KanjiOkuriganaReading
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
		var okurigana []KanjiOkuriganaReading
		seenOkuri := make(map[string]struct{})
		for _, r := range pk.Readings {
			if r.Type != "on" && r.Type != "kun" {
				continue
			}
			stem := normalizeKanaForMatch(r.Reading)
			if stem != "" {
				readings[stem] = struct{}{}
			}
			if r.Okurigana != "" {
				okuri := normalizeKanaForMatch(r.Okurigana)
				full := normalizeKanaForMatch(r.Reading + r.Okurigana)
				if full != "" {
					readings[full] = struct{}{}
				}
				if r.Type == "kun" && stem != "" && okuri != "" && full != "" {
					key := okuri + "\x00" + full
					if _, dup := seenOkuri[key]; !dup {
						seenOkuri[key] = struct{}{}
						okurigana = append(okurigana, KanjiOkuriganaReading{
							Stem:      stem,
							Okurigana: okuri,
							FullKana:  full,
						})
					}
				}
			}
		}
		index[char] = KanjiReadingIndex{
			Readings:  readings,
			Okurigana: okurigana,
		}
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
	Reb     string   `xml:"reb"`
	NoKanji *string  `xml:"re_nokanji"`
	Restr   []string `xml:"re_restr"`
	Info    []string `xml:"re_inf"`
	Pri     []string `xml:"re_pri"`
}

type xmlJMdictS struct {
	StagK []string     `xml:"stagk"`
	StagR []string     `xml:"stagr"`
	POS   []string     `xml:"pos"`
	Misc  []string     `xml:"misc"`
	Field []string     `xml:"field"`
	Dial  []string     `xml:"dial"`
	Gloss []xmlJMdictG `xml:"gloss"`
}

type xmlJMdictG struct {
	Attrs []xml.Attr `xml:",any,attr"`
	Value string     `xml:",chardata"`
}

type jmdictKanjiCandidate struct {
	tier                 int
	secondaryKElePenalty int
	posPenalty           int
	nfRank               int
	okuriganaPenalty     int
	entSeq               int64
	gloss                []germanGlossCandidate
}

// ParseJMdictGermanKanji stream-parses raw XML or gzipped JMdict payloads and extracts
// high-confidence single-kanji German meanings cross-matched against KANJIDIC2 readings.
func ParseJMdictGermanKanji(data []byte, targets map[string]KanjiReadingIndex) (map[string][]ParsedMeaning, error) {
	return ParseJMdictStream(data, targets, VocabScopeNone, 0, nil)
}

// ParseJMdictStream performs a single streaming pass over raw XML or gzipped JMdict payloads,
// collecting single-kanji German meanings and emitting ParsedVocab batches via onVocabBatch.
func ParseJMdictStream(
	data []byte,
	targets map[string]KanjiReadingIndex,
	vocabScope VocabScope,
	batchSize int,
	onVocabBatch func([]ParsedVocab) error,
) (map[string][]ParsedMeaning, error) {
	rc, err := openMaybeGzipReader(data, maxJMdictDecompressedBytes)
	if err != nil {
		return nil, fmt.Errorf("jmdict: %w", err)
	}
	defer func() {
		_ = rc.Close()
	}()

	emitVocab := vocabScope != "" && vocabScope != VocabScopeNone && onVocabBatch != nil
	if emitVocab && batchSize <= 0 {
		batchSize = vocabSyncBatchSize
	}
	var batch []ParsedVocab
	if emitVocab {
		batch = make([]ParsedVocab, 0, batchSize)
	}

	dec := xml.NewDecoder(rc)
	dec.Entity = make(map[string]string, 300)
	codeByValue := make(map[string]string, 300)
	totalEntityBytes := 0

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
			var dtdErr error
			totalEntityBytes, dtdErr = registerDTDEntities(t, dec.Entity, codeByValue, totalEntityBytes)
			if dtdErr != nil {
				return nil, fmt.Errorf("jmdict: %w", dtdErr)
			}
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
			if len(raw.KEles) > maxJMdictFormsPerEntry ||
				len(raw.REles) > maxJMdictReadingsPerEntry ||
				len(raw.Senses) > maxJMdictSensesPerEntry {
				return nil, errors.New("jmdict: entry exceeds structural element limits")
			}
			for _, s := range raw.Senses {
				if len(s.Gloss) > maxJMdictGlossesPerSense {
					return nil, errors.New("jmdict: sense exceeds gloss limit")
				}
			}
			if len(targets) > 0 {
				collectJMdictEntryCandidates(raw, targets, codeByValue, candidates)
			}
			if emitVocab {
				if pv, ok := parseJMdictVocabEntry(raw, vocabScope, codeByValue); ok {
					batch = append(batch, pv)
					if len(batch) >= batchSize {
						if err := onVocabBatch(batch); err != nil {
							return nil, err
						}
						batch = batch[:0]
					}
				}
			}
		}
	}

	if !sawRoot {
		return nil, errors.New("jmdict: missing <JMdict> root element")
	}

	if emitVocab && len(batch) > 0 {
		if err := onVocabBatch(batch); err != nil {
			return nil, err
		}
	}

	return finalizeJMdictMeanings(candidates), nil
}

func registerDTDEntities(directive xml.Directive, entities map[string]string, codeByValue map[string]string, totalBytes int) (int, error) {
	if len(directive) > maxJMdictDTDDirectiveBytes {
		return totalBytes, errors.New("dtd directive exceeds size limit")
	}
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
		if len(val) > maxJMdictEntityValueBytes {
			return totalBytes, errors.New("dtd entity value exceeds size limit")
		}
		if _, exists := entities[name]; !exists && len(entities) >= maxJMdictDTDEntities {
			return totalBytes, errors.New("dtd entity count exceeds limit")
		}
		delta := len(val)
		if prev, exists := entities[name]; exists {
			delta -= len(prev)
		} else {
			delta += len(name)
		}
		if totalBytes+delta > maxJMdictTotalEntityBytes {
			return totalBytes, errors.New("dtd entity table exceeds size limit")
		}
		totalBytes += delta
		entities[name] = val
		if val != "" {
			if _, exists := codeByValue[val]; !exists {
				codeByValue[val] = name
			}
		}
	}
	return totalBytes, nil
}

func collectJMdictEntryCandidates(
	raw xmlJMdictEntry,
	targets map[string]KanjiReadingIndex,
	codeByValue map[string]string,
	out map[string][]jmdictKanjiCandidate,
) {
	type matchedK struct {
		char             string
		keb              string
		pri              []string
		isPrimaryKEle    bool
		isOkuriganaMatch bool
		expectedKana     []string
	}

	var matchedKs []matchedK
	for i, ke := range raw.KEles {
		keb := norm.NFC.String(strings.TrimSpace(ke.Keb))
		if keb == "" {
			continue
		}
		if utf8.RuneCountInString(keb) == 1 {
			if _, isTarget := targets[keb]; !isTarget {
				continue
			}
			if hasExcludedMarker(ke.Info, excludedJMdictKanjiInfo, codeByValue) {
				continue
			}
			matchedKs = append(matchedKs, matchedK{
				char:          keb,
				keb:           keb,
				pri:           ke.Pri,
				isPrimaryKEle: i == 0,
			})
			continue
		}

		// Okurigana-stem match: exact <kanji><okurigana> matching a registered kun reading.
		_, size := utf8.DecodeRuneInString(keb)
		firstChar := keb[:size]
		idx, isTarget := targets[firstChar]
		if !isTarget || len(idx.Okurigana) == 0 {
			continue
		}
		tailNorm := normalizeKanaForMatch(keb[size:])
		if tailNorm == "" {
			continue
		}
		var expectedKana []string
		for _, okr := range idx.Okurigana {
			if okr.Okurigana == tailNorm && !slices.Contains(expectedKana, okr.FullKana) {
				expectedKana = append(expectedKana, okr.FullKana)
			}
		}
		if len(expectedKana) == 0 {
			continue
		}
		if hasExcludedMarker(ke.Info, excludedJMdictKanjiInfo, codeByValue) {
			continue
		}
		matchedKs = append(matchedKs, matchedK{
			char:             firstChar,
			keb:              keb,
			pri:              ke.Pri,
			isPrimaryKEle:    i == 0,
			isOkuriganaMatch: true,
			expectedKana:     expectedKana,
		})
	}
	if len(matchedKs) == 0 {
		return
	}

	entSeq, _ := strconv.ParseInt(strings.TrimSpace(raw.EntSeq), 10, 64)

	for _, mk := range matchedKs {
		idx := targets[mk.char]
		matchedReadings := jmdictMatchedReadings(raw.REles, mk.keb, idx, mk.isOkuriganaMatch, mk.expectedKana, codeByValue)
		if len(matchedReadings) == 0 {
			continue
		}

		romajiInputs := make([]string, 0, len(matchedReadings)+len(idx.Readings))
		romajiInputs = append(romajiInputs, matchedReadings...)
		for r := range idx.Readings {
			romajiInputs = append(romajiInputs, r)
		}
		readingRomaji := buildReadingRomajiSet(romajiInputs...)

		glosses, posPenalty, allUK := extractJMdictGermanSenses(raw.Senses, mk.keb, codeByValue, readingRomaji)
		if len(glosses) == 0 {
			continue
		}

		tier := computeJMdictPriorityTier(mk.pri, raw.REles, mk.keb, allUK)
		secondaryKElePenalty := 0
		if !mk.isPrimaryKEle {
			secondaryKElePenalty = 1
		}
		okuriganaPenalty := 0
		if mk.isOkuriganaMatch {
			okuriganaPenalty = 1
		}
		nfRank := computeJMdictNFRank(mk.pri, raw.REles, mk.keb)

		out[mk.char] = append(out[mk.char], jmdictKanjiCandidate{
			tier:                 tier,
			secondaryKElePenalty: secondaryKElePenalty,
			posPenalty:           posPenalty,
			nfRank:               nfRank,
			okuriganaPenalty:     okuriganaPenalty,
			entSeq:               entSeq,
			gloss:                glosses,
		})
	}
}

func jmdictMatchedReadings(
	reles []xmlJMdictR,
	keb string,
	idx KanjiReadingIndex,
	isOkuriganaMatch bool,
	expectedKana []string,
	codeByValue map[string]string,
) []string {
	if !isOkuriganaMatch && len(idx.Readings) == 0 {
		return nil
	}
	if isOkuriganaMatch && len(expectedKana) == 0 {
		return nil
	}
	var matched []string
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
		if isOkuriganaMatch {
			if slices.Contains(expectedKana, reb) && !slices.Contains(matched, reb) {
				matched = append(matched, reb)
			}
			continue
		}
		if _, ok := idx.Readings[reb]; ok && !slices.Contains(matched, reb) {
			matched = append(matched, reb)
		}
	}
	return matched
}

func sensePOSPenalty(posCodes []string) int {
	if len(posCodes) == 0 {
		return 0
	}
	best := 3
	for _, code := range posCodes {
		var p int
		switch {
		case code == "n" || code == "n-adv" || code == "n-t" || code == "num" ||
			code == "adv" || strings.HasPrefix(code, "adv-") ||
			code == "pn" ||
			strings.HasPrefix(code, "v") ||
			strings.HasPrefix(code, "adj-"):
			p = 0
		case code == "suf" || code == "n-suf" || code == "pref" || code == "n-pref" ||
			code == "ctr" || code == "prt" ||
			code == "aux" || code == "aux-v" || code == "aux-adj" ||
			code == "exp" || code == "int" || code == "conj":
			p = 1
		case code == "n-pr" || code == "unc":
			p = 2
		default:
			continue
		}
		if p < best {
			best = p
		}
	}
	if best == 3 {
		return 0
	}
	return best
}

func extractJMdictGermanSenses(
	senses []xmlJMdictS,
	keb string,
	codeByValue map[string]string,
	readingRomaji map[string]struct{},
) (glosses []germanGlossCandidate, bestPOSPenalty int, allUK bool) {
	allUK = true
	bestPOSPenalty = -1
	var inheritedPOS []string
	var candidates []germanGlossCandidate

	for _, sense := range senses {
		posCodes := resolveEntityCodeList(sense.POS, codeByValue)
		if len(posCodes) > 0 {
			inheritedPOS = posCodes
		} else {
			posCodes = inheritedPOS
		}

		if len(sense.StagK) > 0 && !containsNormalized(sense.StagK, keb) {
			continue
		}
		if hasExcludedMarker(sense.Misc, excludedJMdictSenseMisc, codeByValue) {
			continue
		}

		var senseCandidates []germanGlossCandidate
		for _, g := range sense.Gloss {
			if jmdictGlossLang(g.Attrs) != "ger" {
				continue
			}
			text := norm.NFC.String(strings.TrimSpace(g.Value))
			if text == "" || !utf8.ValidString(text) {
				continue
			}
			senseCandidates = append(senseCandidates, germanGlossCandidate{
				text:           text,
				isExplicitExpl: jmdictGlossAttr(g.Attrs, "g_type") == "expl",
				origIdx:        len(candidates) + len(senseCandidates),
			})
		}
		if len(senseCandidates) == 0 {
			continue
		}

		sp := sensePOSPenalty(posCodes)
		if bestPOSPenalty < 0 || sp < bestPOSPenalty {
			bestPOSPenalty = sp
		}
		if !hasMarker(sense.Misc, "uk", codeByValue) {
			allUK = false
		}
		candidates = append(candidates, senseCandidates...)
	}

	if len(candidates) == 0 {
		return nil, 0, false
	}
	if bestPOSPenalty < 0 {
		bestPOSPenalty = 0
	}
	ranked := cleanAndRankGermanGlosses(candidates, readingRomaji)
	if len(ranked) == 0 {
		return nil, 0, false
	}
	return ranked, bestPOSPenalty, allUK
}

func jmdictGlossAttr(attrs []xml.Attr, localName string) string {
	for _, attr := range attrs {
		if attr.Name.Local != localName {
			continue
		}
		switch attr.Name.Space {
		case "", "xml", "http://www.w3.org/XML/1998/namespace":
			return strings.TrimSpace(attr.Value)
		}
	}
	return ""
}

func jmdictGlossLang(attrs []xml.Attr) string {
	return jmdictGlossAttr(attrs, "lang")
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
		case tag == "ichi1" || tag == "news1" || tag == "spec1" || tag == "gai1":
			return 0
		case tag == "ichi2" || tag == "news2" || tag == "spec2" || tag == "gai2" || strings.HasPrefix(tag, "nf"):
			if best > 1 {
				best = 1
			}
		}
	}
	return best
}

func bestNFRank(tags []string) int {
	bestNF := 0
	for _, raw := range tags {
		tag := strings.TrimSpace(raw)
		if rest, ok := strings.CutPrefix(tag, "nf"); ok {
			if nf, err := strconv.Atoi(rest); err == nil && nf >= 1 && nf <= 48 {
				if bestNF == 0 || nf < bestNF {
					bestNF = nf
				}
			}
		}
	}
	return bestNF
}

func computeJMdictNFRank(kePri []string, reles []xmlJMdictR, keb string) int {
	best := jmdictNoNFRank
	if nf := bestNFRank(kePri); nf > 0 && nf < best {
		best = nf
	}
	for _, re := range reles {
		if len(re.Restr) > 0 && !containsNormalized(re.Restr, keb) {
			continue
		}
		if nf := bestNFRank(re.Pri); nf > 0 && nf < best {
			best = nf
		}
	}
	return best
}

func vocabPriorityRank(tags []string) (isCommon bool, freqRank *int) {
	bestNF := bestNFRank(tags)
	if bestNF > 0 {
		isCommon = true
	}
	tier1 := false
	tier2 := false
	for _, raw := range tags {
		tag := strings.TrimSpace(raw)
		if tag == "" {
			continue
		}
		switch tag {
		case "ichi1", "news1", "spec1", "gai1":
			tier1 = true
			isCommon = true
		case "ichi2", "news2", "spec2", "gai2":
			tier2 = true
			isCommon = true
		}
	}
	switch {
	case bestNF > 0:
		r := (bestNF-1)*500 + 1
		return true, &r
	case tier1:
		r := 25000
		return true, &r
	case tier2:
		r := 50000
		return true, &r
	default:
		return isCommon, nil
	}
}

func parseJMdictVocabEntry(raw xmlJMdictEntry, scope VocabScope, codeByValue map[string]string) (ParsedVocab, bool) {
	entSeq := strings.TrimSpace(raw.EntSeq)
	if entSeq == "" {
		return ParsedVocab{}, false
	}

	var allPriorityTags []string
	forms := make([]ParsedVocabForm, 0, len(raw.KEles))
	formSet := make(map[string]struct{}, len(raw.KEles))
	hasUsualKanjiForm := false
	for _, ke := range raw.KEles {
		text := norm.NFC.String(strings.TrimSpace(ke.Keb))
		if text == "" || !utf8.ValidString(text) {
			continue
		}
		if _, dup := formSet[text]; dup {
			continue
		}
		formSet[text] = struct{}{}

		infoCodes := resolveEntityCodeList(ke.Info, codeByValue)
		priTags := normalizeTrimmedList(ke.Pri)
		isSearchOnly := slices.Contains(infoCodes, "sK")
		isRareOrIrreg := isSearchOnly ||
			slices.Contains(infoCodes, "rK") ||
			slices.Contains(infoCodes, "oK") ||
			slices.Contains(infoCodes, "iK")
		isCommon, _ := vocabPriorityRank(priTags)
		if !isSearchOnly {
			allPriorityTags = append(allPriorityTags, priTags...)
		}
		if !isRareOrIrreg {
			hasUsualKanjiForm = true
		}
		forms = append(forms, ParsedVocabForm{
			Form:         text,
			IsCommon:     isCommon,
			IsSearchOnly: isSearchOnly,
			InfoTags:     infoCodes,
			PriorityTags: priTags,
			SortOrder:    len(forms),
		})
	}

	readings := make([]ParsedVocabReading, 0, len(raw.REles))
	readingSet := make(map[string]struct{}, len(raw.REles))
	for _, re := range raw.REles {
		text := norm.NFC.String(strings.TrimSpace(re.Reb))
		if text == "" || !utf8.ValidString(text) {
			continue
		}
		if _, dup := readingSet[text]; dup {
			continue
		}
		readingSet[text] = struct{}{}

		infoCodes := resolveEntityCodeList(re.Info, codeByValue)
		priTags := normalizeTrimmedList(re.Pri)
		isSearchOnly := slices.Contains(infoCodes, "sk")
		isCommon, _ := vocabPriorityRank(priTags)
		if !isSearchOnly {
			allPriorityTags = append(allPriorityTags, priTags...)
		}
		noKanji := re.NoKanji != nil

		var appliesToForms []string
		if !noKanji {
			for _, rf := range re.Restr {
				normForm := norm.NFC.String(strings.TrimSpace(rf))
				if _, ok := formSet[normForm]; ok && !slices.Contains(appliesToForms, normForm) {
					appliesToForms = append(appliesToForms, normForm)
				}
			}
		}

		readings = append(readings, ParsedVocabReading{
			Reading:        text,
			IsCommon:       isCommon,
			IsSearchOnly:   isSearchOnly,
			NoKanji:        noKanji,
			InfoTags:       infoCodes,
			PriorityTags:   priTags,
			AppliesToForms: appliesToForms,
			SortOrder:      len(readings),
		})
	}

	if len(readings) == 0 {
		return ParsedVocab{}, false
	}

	entryCommon, freqRank := vocabPriorityRank(allPriorityTags)
	if scope == VocabScopeCommon && !entryCommon {
		return ParsedVocab{}, false
	}

	// Preserve <pos> inheritance across subsequent <sense> elements (JMdict rule).
	var inheritedPOS []string
	var allPOSCodes []string
	var deReadingRomaji map[string]struct{}
	deReadingRomajiBuilt := false
	senses := make([]ParsedVocabSense, 0, len(raw.Senses))
	for _, rs := range raw.Senses {
		posCodes := resolveEntityCodeList(rs.POS, codeByValue)
		if len(posCodes) > 0 {
			inheritedPOS = posCodes
		} else {
			posCodes = inheritedPOS
		}
		miscCodes := resolveEntityCodeList(rs.Misc, codeByValue)
		fieldCodes := resolveEntityCodeList(rs.Field, codeByValue)
		dialCodes := resolveEntityCodeList(rs.Dial, codeByValue)

		glosses := make([]ParsedVocabGloss, 0, len(rs.Gloss))
		seenEN := make(map[string]struct{}, len(rs.Gloss))
		var deCandidates []germanGlossCandidate
		for _, g := range rs.Gloss {
			rawLang := jmdictGlossLang(g.Attrs)
			switch rawLang {
			case "", "eng":
				text := norm.NFC.String(strings.TrimSpace(g.Value))
				if text == "" || !utf8.ValidString(text) {
					continue
				}
				gNorm := strings.ToLower(text)
				if _, dup := seenEN[gNorm]; dup {
					continue
				}
				seenEN[gNorm] = struct{}{}
				glosses = append(glosses, ParsedVocabGloss{
					Locale:    "en",
					Gloss:     text,
					GlossNorm: gNorm,
					IsExpl:    jmdictGlossAttr(g.Attrs, "g_type") == "expl",
					SortOrder: len(glosses),
				})
			case "ger":
				text := norm.NFC.String(strings.TrimSpace(g.Value))
				if text == "" || !utf8.ValidString(text) {
					continue
				}
				deCandidates = append(deCandidates, germanGlossCandidate{
					text:           text,
					isExplicitExpl: jmdictGlossAttr(g.Attrs, "g_type") == "expl",
					origIdx:        len(deCandidates),
				})
			default:
				continue
			}
		}
		if len(deCandidates) > 0 {
			if !deReadingRomajiBuilt {
				deReadingRomajiBuilt = true
				rInputs := make([]string, 0, len(readings))
				for _, r := range readings {
					rInputs = append(rInputs, r.Reading)
				}
				deReadingRomaji = buildReadingRomajiSet(rInputs...)
			}
			for _, dc := range cleanAndRankGermanGlosses(deCandidates, deReadingRomaji) {
				glosses = append(glosses, ParsedVocabGloss{
					Locale:    "de",
					Gloss:     dc.text,
					GlossNorm: strings.ToLower(dc.text),
					IsExpl:    dc.isExplicitExpl,
					SortOrder: len(glosses),
				})
			}
		}
		if len(glosses) == 0 {
			continue
		}

		tags := make([]ParsedVocabTag, 0, len(posCodes)+len(miscCodes)+len(fieldCodes)+len(dialCodes))
		for i, code := range posCodes {
			tags = append(tags, ParsedVocabTag{Kind: "pos", Code: code, SortOrder: i})
			allPOSCodes = append(allPOSCodes, code)
		}
		for i, code := range miscCodes {
			tags = append(tags, ParsedVocabTag{Kind: "misc", Code: code, SortOrder: i})
		}
		for i, code := range fieldCodes {
			tags = append(tags, ParsedVocabTag{Kind: "field", Code: code, SortOrder: i})
		}
		for i, code := range dialCodes {
			tags = append(tags, ParsedVocabTag{Kind: "dialect", Code: code, SortOrder: i})
		}

		var appliesToForms []string
		for _, sf := range rs.StagK {
			normForm := norm.NFC.String(strings.TrimSpace(sf))
			if _, ok := formSet[normForm]; ok && !slices.Contains(appliesToForms, normForm) {
				appliesToForms = append(appliesToForms, normForm)
			}
		}
		var appliesToReadings []string
		for _, sr := range rs.StagR {
			normReading := norm.NFC.String(strings.TrimSpace(sr))
			if _, ok := readingSet[normReading]; ok && !slices.Contains(appliesToReadings, normReading) {
				appliesToReadings = append(appliesToReadings, normReading)
			}
		}

		senses = append(senses, ParsedVocabSense{
			SortOrder:         len(senses),
			Glosses:           glosses,
			Tags:              tags,
			AppliesToForms:    appliesToForms,
			AppliesToReadings: appliesToReadings,
		})
	}

	if len(senses) == 0 {
		return ParsedVocab{}, false
	}

	// Mark primary form (first non-sK form, else index 0 if forms exist).
	primaryFormIdx := -1
	for i := range forms {
		if !forms[i].IsSearchOnly {
			primaryFormIdx = i
			break
		}
	}
	if primaryFormIdx >= 0 {
		forms[primaryFormIdx].IsPrimary = true
	} else if len(forms) > 0 {
		forms[0].IsPrimary = true
	}

	firstSenseHasUK := false
	for _, t := range senses[0].Tags {
		if t.Kind == "misc" && t.Code == "uk" {
			firstSenseHasUK = true
			break
		}
	}
	usuallyKana := !hasUsualKanjiForm || firstSenseHasUK

	// Choose displayForm and compatible primaryReading.
	displayForm := ""
	primaryReadingIdx := -1
	if !usuallyKana && primaryFormIdx >= 0 && !forms[primaryFormIdx].IsSearchOnly {
		displayForm = forms[primaryFormIdx].Form
		for i := range readings {
			r := readings[i]
			if r.IsSearchOnly || r.NoKanji {
				continue
			}
			if len(r.AppliesToForms) > 0 && !slices.Contains(r.AppliesToForms, displayForm) {
				continue
			}
			primaryReadingIdx = i
			break
		}
	}
	if primaryReadingIdx < 0 {
		for i := range readings {
			if !readings[i].IsSearchOnly {
				primaryReadingIdx = i
				break
			}
		}
	}
	if primaryReadingIdx < 0 {
		primaryReadingIdx = 0
	}
	readings[primaryReadingIdx].IsPrimary = true
	primaryReading := readings[primaryReadingIdx].Reading
	if displayForm == "" {
		displayForm = primaryReading
	}

	return ParsedVocab{
		ExternalID:     entSeq,
		DisplayForm:    displayForm,
		PrimaryReading: primaryReading,
		IsCommon:       entryCommon,
		UsuallyKana:    usuallyKana,
		FrequencyRank:  freqRank,
		POSMask:        search.VocabPOSMaskFromCodes(allPOSCodes),
		Forms:          forms,
		Readings:       readings,
		Senses:         senses,
	}, true
}

func resolveEntityCodeList(values []string, codeByValue map[string]string) []string {
	out := make([]string, 0, len(values))
	for _, raw := range values {
		code := resolveEntityCode(raw, codeByValue)
		if code == "" || slices.Contains(out, code) {
			continue
		}
		out = append(out, code)
	}
	return out
}

func normalizeTrimmedList(values []string) []string {
	out := make([]string, 0, len(values))
	for _, raw := range values {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" || slices.Contains(out, trimmed) {
			continue
		}
		out = append(out, trimmed)
	}
	return out
}

func finalizeJMdictMeanings(candidates map[string][]jmdictKanjiCandidate) map[string][]ParsedMeaning {
	out := make(map[string][]ParsedMeaning, len(candidates))
	for char, list := range candidates {
		slices.SortStableFunc(list, func(a, b jmdictKanjiCandidate) int {
			if c := cmp.Compare(a.tier, b.tier); c != 0 {
				return c
			}
			if c := cmp.Compare(a.secondaryKElePenalty, b.secondaryKElePenalty); c != 0 {
				return c
			}
			if c := cmp.Compare(a.posPenalty, b.posPenalty); c != 0 {
				return c
			}
			if c := cmp.Compare(a.nfRank, b.nfRank); c != 0 {
				return c
			}
			if c := cmp.Compare(a.okuriganaPenalty, b.okuriganaPenalty); c != 0 {
				return c
			}
			return cmp.Compare(a.entSeq, b.entSeq)
		})

		hasNonCitation := false
		for _, cand := range list {
			for _, g := range cand.gloss {
				if g.score.noiseTier < germanGlossTierCitation {
					hasNonCitation = true
					break
				}
			}
			if hasNonCitation {
				break
			}
		}

		seen := make(map[string]struct{}, maxJMdictMeaningsPerKanji)
		meanings := make([]ParsedMeaning, 0, maxJMdictMeaningsPerKanji)
		for _, cand := range list {
			for _, g := range cand.gloss {
				if hasNonCitation && g.score.noiseTier >= germanGlossTierCitation {
					continue
				}
				key := strings.ToLower(g.text)
				if _, dup := seen[key]; dup {
					continue
				}
				seen[key] = struct{}{}
				meanings = append(meanings, ParsedMeaning{
					Locale:    "de",
					Text:      g.text,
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
