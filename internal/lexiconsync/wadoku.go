package lexiconsync

import (
	"archive/tar"
	"archive/zip"
	"bufio"
	"bytes"
	"cmp"
	"compress/gzip"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"path"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/ulikunitz/xz"
	"golang.org/x/text/unicode/norm"
)

const (
	maxWaDokuMeaningsPerKanji = 6
	maxWaDokuSensesPerVocab   = 8
	maxWaDokuGlossesPerSense  = 6
	maxWaDokuSenseDepth       = 64
	maxWaDokuTarEntries       = 64
	maxWaDokuZipEntries       = 64
	wadokuXMLPeekBytes        = 512
)

const (
	wadokuPOSNoun uint16 = 1 << iota
	wadokuPOSVerb
	wadokuPOSAdj
	wadokuPOSAdv
	wadokuPOSPron
	wadokuPOSAffix
	wadokuPOSWordComp
	wadokuPOSOther
)

var (
	wadokuOrthEditorialReplacer = strings.NewReplacer(
		"×", "",
		"△", "",
		"▽", "",
		"·", "",
		"･", "",
	)

	// Verified proper-noun and title domains from the official WaDoku XML dump.
	// Countries ("Ländern.") are intentionally excluded so entries like 日本 -> Japan remain.
	wadokuProperNounDomains = map[string]struct{}{
		"Persönlichk.":    {},
		"Familienn.":      {},
		"männl. Name":     {},
		"weibl. Name":     {},
		"männl. Vorn.":    {},
		"weibl. Vorn.":    {},
		"Stadtn.":         {},
		"Ortsn.":          {},
		"Gebietsn.":       {},
		"Verlagsn.":       {},
		"Werktitel":       {},
		"Buchtitel":       {},
		"Filmtitel":       {},
		"Spieletitel":     {},
		"Firmenn.":        {},
		"Org.":            {},
		"Zeitungsn.":      {},
		"Zeitschriftenn.": {},
		"Univ.-N.":        {},
		"Inseln.":         {},
		"Bergn.":          {},
		"Flussn.":         {},
		"Meeresn.":        {},
		"Seen.":           {},
	}
)

// WaDokuData holds German kanji meanings and a compact vocabulary lookup index
// extracted in a single streaming pass over an official WaDoku XML archive.
type WaDokuData struct {
	KanjiMeanings map[string][]ParsedMeaning
	VocabIndex    *WaDokuVocabIndex
}

type wadokuVocabKey struct {
	form    string
	reading string
}

type wadokuVocabEntry struct {
	entryID      int64
	posMask      uint16
	isHE         bool
	isProperNoun bool
	hasDomainTag bool
	senses       [][]string
}

// WaDokuVocabIndex supports POS-aware (form, reading) lookup of WaDoku German
// senses for JMdict vocabulary entries without reading-only homophone collisions.
type WaDokuVocabIndex struct {
	byFormReading map[wadokuVocabKey][]*wadokuVocabEntry
	kanaOnly      map[string][]*wadokuVocabEntry
}

// Lookup returns cleaned, ranked German sense gloss lists for pv if a matching
// WaDoku entry exists.
func (idx *WaDokuVocabIndex) Lookup(pv ParsedVocab) ([][]string, bool) {
	if idx == nil {
		return nil, false
	}

	jmdictPOS := jmdictToWaDokuPOSMask(pv.Senses)

	// Separate non-search-only forms into kanji-bearing and kana forms.
	type orderedForm struct {
		form      string
		isPrimary bool
		sortOrder int
	}
	var kanjiForms []orderedForm
	var kanaForms []orderedForm
	for _, f := range pv.Forms {
		if f.IsSearchOnly {
			continue
		}
		text := norm.NFC.String(strings.TrimSpace(f.Form))
		if text == "" {
			continue
		}
		item := orderedForm{form: text, isPrimary: f.IsPrimary, sortOrder: f.SortOrder}
		if containsKanjiRune(text) {
			kanjiForms = append(kanjiForms, item)
		} else {
			kanaForms = append(kanaForms, item)
		}
	}
	sortForms := func(items []orderedForm) {
		slices.SortStableFunc(items, func(a, b orderedForm) int {
			if a.isPrimary != b.isPrimary {
				if a.isPrimary {
					return -1
				}
				return 1
			}
			return cmp.Compare(a.sortOrder, b.sortOrder)
		})
	}
	sortForms(kanjiForms)
	sortForms(kanaForms)

	readings := make([]ParsedVocabReading, 0, len(pv.Readings))
	for _, r := range pv.Readings {
		if r.IsSearchOnly {
			continue
		}
		readings = append(readings, r)
	}
	slices.SortStableFunc(readings, func(a, b ParsedVocabReading) int {
		if a.IsPrimary != b.IsPrimary {
			if a.IsPrimary {
				return -1
			}
			return 1
		}
		return cmp.Compare(a.SortOrder, b.SortOrder)
	})
	if len(readings) == 0 {
		return nil, false
	}

	var matched []*wadokuVocabEntry
	var matchedReadings []string

	if len(kanjiForms) > 0 {
		for _, kf := range kanjiForms {
			for _, r := range readings {
				if r.NoKanji {
					continue
				}
				if len(r.AppliesToForms) > 0 && !containsNormalized(r.AppliesToForms, kf.form) {
					continue
				}
				normHira := normalizeKanaForMatch(r.Reading)
				if normHira == "" {
					continue
				}
				if entries := idx.byFormReading[wadokuVocabKey{form: kf.form, reading: normHira}]; len(entries) > 0 {
					matched = entries
					matchedReadings = []string{normHira}
					break
				}
			}
			if len(matched) > 0 {
				break
			}
		}
	} else {
		// Pure kana JMdict entry: match exact kana form if present, else kana-only entries only.
		for _, kf := range kanaForms {
			for _, r := range readings {
				if len(r.AppliesToForms) > 0 && !containsNormalized(r.AppliesToForms, kf.form) {
					continue
				}
				normHira := normalizeKanaForMatch(r.Reading)
				if normHira == "" {
					continue
				}
				if entries := idx.byFormReading[wadokuVocabKey{form: kf.form, reading: normHira}]; len(entries) > 0 {
					matched = entries
					matchedReadings = []string{normHira}
					break
				}
			}
			if len(matched) > 0 {
				break
			}
		}
		if len(matched) == 0 {
			for _, r := range readings {
				rawReading := norm.NFC.String(strings.TrimSpace(r.Reading))
				normHira := normalizeKanaForMatch(rawReading)
				if normHira == "" {
					continue
				}
				if entries := idx.byFormReading[wadokuVocabKey{form: rawReading, reading: normHira}]; len(entries) > 0 {
					matched = entries
					matchedReadings = []string{normHira}
					break
				}
				if entries := idx.kanaOnly[normHira]; len(entries) > 0 {
					matched = entries
					matchedReadings = []string{normHira}
					break
				}
			}
		}
	}

	if len(matched) == 0 {
		return nil, false
	}

	best := matched[0]
	for _, cand := range matched[1:] {
		if compareWaDokuVocabEntry(cand, best, jmdictPOS) < 0 {
			best = cand
		}
	}

	readingRomaji := buildReadingRomajiSet(matchedReadings...)
	out := make([][]string, 0, len(best.senses))
	for _, senseGlosses := range best.senses {
		cands := make([]germanGlossCandidate, 0, len(senseGlosses))
		for i, g := range senseGlosses {
			cands = append(cands, germanGlossCandidate{
				text:    g,
				origIdx: i,
			})
		}
		ranked := cleanAndRankGermanGlosses(cands, readingRomaji)
		if len(ranked) == 0 {
			continue
		}
		glosses := make([]string, 0, min(len(ranked), maxWaDokuGlossesPerSense))
		for _, rg := range ranked {
			glosses = append(glosses, rg.text)
			if len(glosses) >= maxWaDokuGlossesPerSense {
				break
			}
		}
		if len(glosses) > 0 {
			out = append(out, glosses)
		}
		if len(out) >= maxWaDokuSensesPerVocab {
			break
		}
	}
	if len(out) == 0 {
		return nil, false
	}
	return out, true
}

func compareWaDokuVocabEntry(a, b *wadokuVocabEntry, jmdictPOS uint16) int {
	if c := cmp.Compare(boolPenalty(a.isProperNoun), boolPenalty(b.isProperNoun)); c != 0 {
		return c
	}
	if c := cmp.Compare(wadokuPOSMismatchPenalty(a.posMask, jmdictPOS), wadokuPOSMismatchPenalty(b.posMask, jmdictPOS)); c != 0 {
		return c
	}
	if c := cmp.Compare(boolPenalty(!a.isHE), boolPenalty(!b.isHE)); c != 0 {
		return c
	}
	if c := cmp.Compare(boolPenalty(a.hasDomainTag), boolPenalty(b.hasDomainTag)); c != 0 {
		return c
	}
	return cmp.Compare(a.entryID, b.entryID)
}

func wadokuPOSMismatchPenalty(entryPOS, jmdictPOS uint16) int {
	if jmdictPOS == 0 || entryPOS == 0 {
		return 0
	}
	if entryPOS&jmdictPOS != 0 {
		return 0
	}
	return 1
}

func jmdictToWaDokuPOSMask(senses []ParsedVocabSense) uint16 {
	var mask uint16
	for _, s := range senses {
		for _, t := range s.Tags {
			if t.Kind != "pos" {
				continue
			}
			code := t.Code
			switch {
			case code == "adj-na" || code == "adj-i" || code == "adj-no" || code == "adj-ix" ||
				code == "adj-pn" || code == "adj-f" || code == "adj-t" ||
				code == "adj-shiku" || code == "adj-ku" || code == "adj-nari" || code == "adj-kari":
				mask |= wadokuPOSAdj
			case code == "adv" || code == "adv-to":
				mask |= wadokuPOSAdv
			case strings.HasPrefix(code, "v"):
				mask |= wadokuPOSVerb
			case code == "n" || code == "n-t" || code == "n-adv" || code == "num":
				mask |= wadokuPOSNoun
			case code == "pn":
				mask |= wadokuPOSPron
			case code == "suf" || code == "n-suf" || code == "pref" || code == "n-pref" || code == "ctr":
				mask |= wadokuPOSAffix
			}
		}
	}
	return mask
}

type wadokuKanjiCandidate struct {
	properNounPenalty int
	isNonHE           int
	isWordCompOrAffix int
	isOkuriganaMatch  int
	isNonMidashigo    int
	hasDomainTag      int
	entryID           int64
	glosses           []germanGlossCandidate
}

type wadokuOrthItem struct {
	text        string
	isMidashigo bool
}

type wadokuParsedSense struct {
	isProperNoun bool
	hasDomainTag bool
	glosses      []string
}

type wadokuParsedEntry struct {
	entryID int64
	isHE    bool
	orths   []wadokuOrthItem
	hira    string
	posMask uint16
	senses  []wadokuParsedSense
}

// ParseWaDokuStream stream-parses an official WaDoku XML export (.tar.xz,
// .tar.gz, .xml.gz, .zip, or raw .xml) into kanji meanings and a vocab index.
func ParseWaDokuStream(raw []byte, kanjiIdx map[string]KanjiReadingIndex) (*WaDokuData, error) {
	return parseWaDokuStreamWithOptions(raw, kanjiIdx, true, maxWaDokuDecompressedBytes)
}

func parseWaDokuStreamWithOptions(
	raw []byte,
	kanjiIdx map[string]KanjiReadingIndex,
	includeVocab bool,
	maxBytes int64,
) (*WaDokuData, error) {
	rc, err := openWaDokuXMLReaderWithLimit(raw, maxBytes)
	if err != nil {
		return nil, fmt.Errorf("wadoku: %w", err)
	}
	defer func() {
		_ = rc.Close()
	}()

	dec := xml.NewDecoder(rc)
	kanjiCandidates := make(map[string][]wadokuKanjiCandidate)
	var vocabIdx *WaDokuVocabIndex
	if includeVocab {
		vocabIdx = &WaDokuVocabIndex{
			byFormReading: make(map[wadokuVocabKey][]*wadokuVocabEntry),
			kanaOnly:      make(map[string][]*wadokuVocabEntry),
		}
	}

	sawRoot := false
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("wadoku: decode xml: %w", err)
		}

		se, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		switch se.Name.Local {
		case "entries":
			sawRoot = true
		case "entry":
			entry, parseErr := parseWaDokuEntry(dec, se)
			if parseErr != nil {
				return nil, fmt.Errorf("wadoku: parse entry: %w", parseErr)
			}
			if len(entry.orths) == 0 || entry.hira == "" || len(entry.senses) == 0 {
				continue
			}
			if len(kanjiIdx) > 0 {
				collectWaDokuKanjiCandidates(entry, kanjiIdx, kanjiCandidates)
			}
			if includeVocab {
				indexWaDokuVocabEntry(entry, vocabIdx)
			}
		}
	}

	if !sawRoot {
		return nil, errors.New("wadoku: missing <entries> root element")
	}

	return &WaDokuData{
		KanjiMeanings: finalizeWaDokuKanjiMeanings(kanjiCandidates),
		VocabIndex:    vocabIdx,
	}, nil
}

func parseWaDokuEntry(dec *xml.Decoder, start xml.StartElement) (wadokuParsedEntry, error) {
	var entry wadokuParsedEntry
	for _, attr := range start.Attr {
		switch attr.Name.Local {
		case "id":
			entry.entryID, _ = strconv.ParseInt(strings.TrimSpace(attr.Value), 10, 64)
		case "HE":
			entry.isHE = strings.EqualFold(strings.TrimSpace(attr.Value), "true")
		}
	}

	for {
		tok, err := dec.Token()
		if err != nil {
			return wadokuParsedEntry{}, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "form":
				orths, hira, err := parseWaDokuForm(dec)
				if err != nil {
					return wadokuParsedEntry{}, err
				}
				entry.orths = orths
				entry.hira = hira
			case "gramGrp":
				mask, err := parseWaDokuGramGrp(dec)
				if err != nil {
					return wadokuParsedEntry{}, err
				}
				entry.posMask |= mask
			case "sense":
				senses, err := parseWaDokuSense(dec, false, false, 1)
				if err != nil {
					return wadokuParsedEntry{}, err
				}
				entry.senses = append(entry.senses, senses...)
			default:
				if err := dec.Skip(); err != nil {
					return wadokuParsedEntry{}, err
				}
			}
		case xml.EndElement:
			if t.Name.Local == start.Name.Local {
				return entry, nil
			}
		}
	}
}

func parseWaDokuForm(dec *xml.Decoder) ([]wadokuOrthItem, string, error) {
	type rawOrth struct {
		text        string
		isMidashigo bool
	}
	var plainOrths []rawOrth
	var parenOrths []rawOrth
	midashigoSet := make(map[string]struct{})
	var hira string

	for {
		tok, err := dec.Token()
		if err != nil {
			return nil, "", err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "orth":
				var orthType string
				isMidashigo := false
				for _, attr := range t.Attr {
					switch attr.Name.Local {
					case "type":
						orthType = strings.TrimSpace(attr.Value)
					case "midashigo":
						isMidashigo = strings.EqualFold(strings.TrimSpace(attr.Value), "true")
					}
				}
				text, err := readSimpleElementText(dec, t.Name.Local)
				if err != nil {
					return nil, "", err
				}
				if orthType == "mistake" || orthType == "irreg" {
					continue
				}
				cleaned := cleanWaDokuOrth(text)
				if cleaned == "" {
					continue
				}
				if strings.ContainsAny(cleaned, "()") {
					parenOrths = append(parenOrths, rawOrth{text: cleaned, isMidashigo: isMidashigo})
					if isMidashigo {
						stripped := stripWaDokuParens(cleaned)
						if stripped != "" {
							midashigoSet[stripped] = struct{}{}
						}
					}
					continue
				}
				plainOrths = append(plainOrths, rawOrth{text: cleaned, isMidashigo: isMidashigo})
				if isMidashigo {
					midashigoSet[cleaned] = struct{}{}
				}
			case "reading":
				r, err := parseWaDokuReading(dec)
				if err != nil {
					return nil, "", err
				}
				if hira == "" && r != "" {
					hira = r
				}
			default:
				if err := dec.Skip(); err != nil {
					return nil, "", err
				}
			}
		case xml.EndElement:
			if t.Name.Local == "form" {
				chosen := plainOrths
				if len(chosen) == 0 && len(parenOrths) > 0 {
					chosen = make([]rawOrth, 0, len(parenOrths))
					for _, po := range parenOrths {
						stripped := stripWaDokuParens(po.text)
						if stripped != "" {
							chosen = append(chosen, rawOrth{text: stripped, isMidashigo: po.isMidashigo})
						}
					}
				}
				if len(chosen) == 0 {
					return nil, hira, nil
				}
				out := make([]wadokuOrthItem, 0, len(chosen))
				idxByText := make(map[string]int, len(chosen))
				for _, item := range chosen {
					isMid := item.isMidashigo
					if _, ok := midashigoSet[item.text]; ok {
						isMid = true
					}
					if prev, dup := idxByText[item.text]; dup {
						if isMid {
							out[prev].isMidashigo = true
						}
						continue
					}
					idxByText[item.text] = len(out)
					out = append(out, wadokuOrthItem{
						text:        item.text,
						isMidashigo: isMid,
					})
				}
				return out, hira, nil
			}
		}
	}
}

func parseWaDokuReading(dec *xml.Decoder) (string, error) {
	var hira string
	for {
		tok, err := dec.Token()
		if err != nil {
			return "", err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if t.Name.Local == "hira" {
				text, err := readSimpleElementText(dec, t.Name.Local)
				if err != nil {
					return "", err
				}
				if hira == "" {
					hira = normalizeKanaForMatch(text)
				}
				continue
			}
			if err := dec.Skip(); err != nil {
				return "", err
			}
		case xml.EndElement:
			if t.Name.Local == "reading" {
				return hira, nil
			}
		}
	}
}

func parseWaDokuGramGrp(dec *xml.Decoder) (uint16, error) {
	var mask uint16
	for {
		tok, err := dec.Token()
		if err != nil {
			return 0, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "meishi":
				mask |= wadokuPOSNoun
			case "doushi":
				mask |= wadokuPOSVerb
			case "keiyoudoushi", "keiyoushi", "hojokeiyoushi", "rentaishi":
				mask |= wadokuPOSAdj
			case "fukushi":
				mask |= wadokuPOSAdv
			case "daimeishi":
				mask |= wadokuPOSPron
			case "prefix", "suffix":
				mask |= wadokuPOSAffix
			case "wordcomponent":
				mask |= wadokuPOSWordComp
			case "joshi", "jodoushi", "kandoushi", "setsuzokushi",
				"setsuzokujoshi", "shuujoshi", "kakarijoshi", "kakujoshi",
				"fukujoshi", "heiritsujoshi", "rengo", "kanji":
				mask |= wadokuPOSOther
			}
			if err := dec.Skip(); err != nil {
				return 0, err
			}
		case xml.EndElement:
			if t.Name.Local == "gramGrp" {
				return mask, nil
			}
		}
	}
}

func parseWaDokuSense(dec *xml.Decoder, inheritedProper, inheritedHasDom bool, depth int) ([]wadokuParsedSense, error) {
	if depth > maxWaDokuSenseDepth {
		return nil, fmt.Errorf("wadoku sense nesting exceeds %d levels", maxWaDokuSenseDepth)
	}
	isProper := inheritedProper
	hasDomain := inheritedHasDom
	var glosses []string
	var nested []wadokuParsedSense

	for {
		tok, err := dec.Token()
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "usg":
				usgType := ""
				for _, attr := range t.Attr {
					if attr.Name.Local == "type" {
						usgType = strings.TrimSpace(attr.Value)
						break
					}
				}
				if usgType == "dom" {
					domText, err := readSimpleElementText(dec, t.Name.Local)
					if err != nil {
						return nil, err
					}
					domText = norm.NFC.String(strings.TrimSpace(domText))
					if domText != "" {
						hasDomain = true
						if _, bad := wadokuProperNounDomains[domText]; bad {
							isProper = true
						}
					}
					continue
				}
				if err := dec.Skip(); err != nil {
					return nil, err
				}
			case "birthdeath":
				isProper = true
				if err := dec.Skip(); err != nil {
					return nil, err
				}
			case "def", "expl", "ref":
				if err := dec.Skip(); err != nil {
					return nil, err
				}
			case "trans":
				trGlosses, err := parseWaDokuTrans(dec)
				if err != nil {
					return nil, err
				}
				glosses = append(glosses, trGlosses...)
			case "sense":
				childSenses, err := parseWaDokuSense(dec, isProper, hasDomain, depth+1)
				if err != nil {
					return nil, err
				}
				nested = append(nested, childSenses...)
			default:
				if err := dec.Skip(); err != nil {
					return nil, err
				}
			}
		case xml.EndElement:
			if t.Name.Local == "sense" {
				out := make([]wadokuParsedSense, 0, len(nested)+1)
				if len(glosses) > 0 {
					out = append(out, wadokuParsedSense{
						isProperNoun: isProper,
						hasDomainTag: hasDomain,
						glosses:      glosses,
					})
				}
				out = append(out, nested...)
				return out, nil
			}
		}
	}
}

func parseWaDokuTrans(dec *xml.Decoder) ([]string, error) {
	var out []string
	for {
		tok, err := dec.Token()
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if t.Name.Local == "tr" {
				text, err := readWaDokuTrText(dec)
				if err != nil {
					return nil, err
				}
				if text != "" {
					out = append(out, text)
				}
				continue
			}
			if err := dec.Skip(); err != nil {
				return nil, err
			}
		case xml.EndElement:
			if t.Name.Local == "trans" {
				return out, nil
			}
		}
	}
}

func readWaDokuTrText(dec *xml.Decoder) (string, error) {
	var b strings.Builder
	skipDepth := 0
	depth := 1
	for {
		tok, err := dec.Token()
		if err != nil {
			return "", err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			depth++
			if skipDepth > 0 || t.Name.Local == "def" || t.Name.Local == "expl" || t.Name.Local == "ref" {
				skipDepth++
			}
		case xml.EndElement:
			if skipDepth > 0 {
				skipDepth--
			}
			depth--
			if depth == 0 {
				return normalizeGermanGlossWhitespace(b.String()), nil
			}
		case xml.CharData:
			if skipDepth == 0 {
				b.Write(t)
			}
		}
	}
}

func readSimpleElementText(dec *xml.Decoder, endLocal string) (string, error) {
	var b strings.Builder
	depth := 1
	for {
		tok, err := dec.Token()
		if err != nil {
			return "", err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			depth++
		case xml.EndElement:
			depth--
			if depth == 0 && t.Name.Local == endLocal {
				return b.String(), nil
			}
		case xml.CharData:
			b.Write(t)
		}
	}
}

func collectWaDokuKanjiCandidates(
	entry wadokuParsedEntry,
	kanjiIdx map[string]KanjiReadingIndex,
	out map[string][]wadokuKanjiCandidate,
) {
	type matchedOrth struct {
		char             string
		isMidashigo      bool
		isOkuriganaMatch bool
	}

	var matches []matchedOrth
	seenChar := make(map[string]int)
	for _, orth := range entry.orths {
		text := orth.text
		if utf8.RuneCountInString(text) == 1 {
			idx, ok := kanjiIdx[text]
			if !ok {
				continue
			}
			if _, readingOK := idx.Readings[entry.hira]; !readingOK {
				continue
			}
			if prev, dup := seenChar[text]; dup {
				if matches[prev].isOkuriganaMatch {
					matches[prev].isOkuriganaMatch = false
					matches[prev].isMidashigo = orth.isMidashigo
				} else if orth.isMidashigo {
					matches[prev].isMidashigo = true
				}
				continue
			}
			seenChar[text] = len(matches)
			matches = append(matches, matchedOrth{
				char:        text,
				isMidashigo: orth.isMidashigo,
			})
			continue
		}

		_, size := utf8.DecodeRuneInString(text)
		firstChar := text[:size]
		idx, ok := kanjiIdx[firstChar]
		if !ok || len(idx.Okurigana) == 0 {
			continue
		}
		tailNorm := normalizeKanaForMatch(text[size:])
		if tailNorm == "" {
			continue
		}
		matchedOkuri := false
		for _, okr := range idx.Okurigana {
			if okr.Okurigana == tailNorm && okr.FullKana == entry.hira {
				matchedOkuri = true
				break
			}
		}
		if !matchedOkuri {
			continue
		}
		if prev, dup := seenChar[firstChar]; dup {
			if !matches[prev].isOkuriganaMatch {
				continue
			}
			if orth.isMidashigo {
				matches[prev].isMidashigo = true
			}
			continue
		}
		seenChar[firstChar] = len(matches)
		matches = append(matches, matchedOrth{
			char:             firstChar,
			isMidashigo:      orth.isMidashigo,
			isOkuriganaMatch: true,
		})
	}
	if len(matches) == 0 {
		return
	}

	hasNonProper := false
	hasNonDomain := false
	for _, s := range entry.senses {
		if len(s.glosses) == 0 {
			continue
		}
		if !s.isProperNoun {
			hasNonProper = true
			if !s.hasDomainTag {
				hasNonDomain = true
			}
		}
	}

	rawGlosses := make([]germanGlossCandidate, 0, 8)
	for _, s := range entry.senses {
		if len(s.glosses) == 0 {
			continue
		}
		if hasNonProper && s.isProperNoun {
			continue
		}
		if hasNonDomain && s.hasDomainTag {
			continue
		}
		for _, g := range s.glosses {
			rawGlosses = append(rawGlosses, germanGlossCandidate{
				text:    g,
				origIdx: len(rawGlosses),
			})
		}
	}
	if len(rawGlosses) == 0 {
		return
	}

	isWordCompOrAffix := 0
	const corePOS = wadokuPOSNoun | wadokuPOSVerb | wadokuPOSAdj | wadokuPOSAdv | wadokuPOSPron
	if entry.posMask&corePOS == 0 && entry.posMask&(wadokuPOSAffix|wadokuPOSWordComp|wadokuPOSOther) != 0 {
		isWordCompOrAffix = 1
	}

	for _, m := range matches {
		idx := kanjiIdx[m.char]
		romajiInputs := make([]string, 0, 1+len(idx.Readings))
		romajiInputs = append(romajiInputs, entry.hira)
		for r := range idx.Readings {
			romajiInputs = append(romajiInputs, r)
		}
		readingRomaji := buildReadingRomajiSet(romajiInputs...)

		ranked := cleanAndRankGermanGlosses(rawGlosses, readingRomaji)
		if len(ranked) == 0 {
			continue
		}
		out[m.char] = append(out[m.char], wadokuKanjiCandidate{
			properNounPenalty: boolPenalty(!hasNonProper),
			isNonHE:           boolPenalty(!entry.isHE),
			isWordCompOrAffix: isWordCompOrAffix,
			isOkuriganaMatch:  boolPenalty(m.isOkuriganaMatch),
			isNonMidashigo:    boolPenalty(!m.isMidashigo),
			hasDomainTag:      boolPenalty(!hasNonDomain),
			entryID:           entry.entryID,
			glosses:           ranked,
		})
	}
}

func finalizeWaDokuKanjiMeanings(candidates map[string][]wadokuKanjiCandidate) map[string][]ParsedMeaning {
	out := make(map[string][]ParsedMeaning, len(candidates))
	for char, list := range candidates {
		slices.SortStableFunc(list, func(a, b wadokuKanjiCandidate) int {
			if c := cmp.Compare(a.properNounPenalty, b.properNounPenalty); c != 0 {
				return c
			}
			if c := cmp.Compare(a.isNonHE, b.isNonHE); c != 0 {
				return c
			}
			if c := cmp.Compare(a.isWordCompOrAffix, b.isWordCompOrAffix); c != 0 {
				return c
			}
			if c := cmp.Compare(a.isOkuriganaMatch, b.isOkuriganaMatch); c != 0 {
				return c
			}
			if c := cmp.Compare(a.isNonMidashigo, b.isNonMidashigo); c != 0 {
				return c
			}
			if c := cmp.Compare(a.hasDomainTag, b.hasDomainTag); c != 0 {
				return c
			}
			return cmp.Compare(a.entryID, b.entryID)
		})

		hasNonProper := false
		for _, cand := range list {
			if cand.properNounPenalty == 0 {
				hasNonProper = true
				break
			}
		}
		eligible := list
		if hasNonProper {
			filtered := make([]wadokuKanjiCandidate, 0, len(eligible))
			for _, cand := range eligible {
				if cand.properNounPenalty == 0 {
					filtered = append(filtered, cand)
				}
			}
			eligible = filtered
		}

		hasNonDomain := false
		for _, cand := range eligible {
			if cand.hasDomainTag == 0 {
				hasNonDomain = true
				break
			}
		}
		if hasNonDomain {
			filtered := make([]wadokuKanjiCandidate, 0, len(eligible))
			for _, cand := range eligible {
				if cand.hasDomainTag == 0 {
					filtered = append(filtered, cand)
				}
			}
			eligible = filtered
		}

		hasBareMatch := false
		for _, cand := range eligible {
			if cand.isOkuriganaMatch == 0 {
				hasBareMatch = true
				break
			}
		}
		if hasBareMatch {
			filtered := make([]wadokuKanjiCandidate, 0, len(eligible))
			for _, cand := range eligible {
				if cand.isOkuriganaMatch == 0 {
					filtered = append(filtered, cand)
				}
			}
			eligible = filtered
		}

		hasNonCitation := false
		for _, cand := range eligible {
			for _, g := range cand.glosses {
				if g.score.noiseTier < germanGlossTierCitation {
					hasNonCitation = true
					break
				}
			}
			if hasNonCitation {
				break
			}
		}

		seen := make(map[string]struct{}, maxWaDokuMeaningsPerKanji)
		meanings := make([]ParsedMeaning, 0, maxWaDokuMeaningsPerKanji)
		for _, cand := range eligible {
			for _, g := range cand.glosses {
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
				if len(meanings) >= maxWaDokuMeaningsPerKanji {
					break
				}
			}
			if len(meanings) >= maxWaDokuMeaningsPerKanji {
				break
			}
		}
		if len(meanings) > 0 {
			out[char] = meanings
		}
	}
	return out
}

func indexWaDokuVocabEntry(entry wadokuParsedEntry, idx *WaDokuVocabIndex) {
	hasNonProper := false
	hasNonDomain := false
	for _, s := range entry.senses {
		if len(s.glosses) == 0 {
			continue
		}
		if !s.isProperNoun {
			hasNonProper = true
			if !s.hasDomainTag {
				hasNonDomain = true
			}
		}
	}

	var readingRomaji map[string]struct{}
	if entry.hira != "" {
		readingRomaji = buildReadingRomajiSet(entry.hira)
	}

	senses := make([][]string, 0, min(len(entry.senses), maxWaDokuSensesPerVocab))
	for _, s := range entry.senses {
		if len(s.glosses) == 0 {
			continue
		}
		if hasNonProper && s.isProperNoun {
			continue
		}
		cands := make([]germanGlossCandidate, 0, len(s.glosses))
		for i, g := range s.glosses {
			if g == "" || !utf8.ValidString(g) {
				continue
			}
			cands = append(cands, germanGlossCandidate{
				text:    g,
				origIdx: i,
			})
		}
		ranked := cleanAndRankGermanGlosses(cands, readingRomaji)
		if len(ranked) == 0 {
			continue
		}
		top := make([]string, 0, min(len(ranked), maxWaDokuGlossesPerSense))
		for _, rg := range ranked {
			top = append(top, rg.text)
			if len(top) >= maxWaDokuGlossesPerSense {
				break
			}
		}
		if len(top) > 0 {
			senses = append(senses, top)
		}
		if len(senses) >= maxWaDokuSensesPerVocab {
			break
		}
	}
	if len(senses) == 0 {
		return
	}

	hasKanjiOrth := false
	for _, orth := range entry.orths {
		if containsKanjiRune(orth.text) {
			hasKanjiOrth = true
			break
		}
	}

	record := &wadokuVocabEntry{
		entryID:      entry.entryID,
		posMask:      entry.posMask,
		isHE:         entry.isHE,
		isProperNoun: !hasNonProper,
		hasDomainTag: !hasNonDomain,
		senses:       senses,
	}

	if hasKanjiOrth {
		for _, orth := range entry.orths {
			if !containsKanjiRune(orth.text) {
				continue
			}
			key := wadokuVocabKey{form: orth.text, reading: entry.hira}
			idx.byFormReading[key] = append(idx.byFormReading[key], record)
		}
		return
	}

	// Kana-only WaDoku entry: index hiragana orths under kanaOnly, and non-hiragana (e.g. katakana)
	// orths strictly by exact (orth, hira) so hiragana and katakana words never collide.
	hasHiraganaOrth := false
	for _, orth := range entry.orths {
		if orth.text == entry.hira {
			hasHiraganaOrth = true
			continue
		}
		key := wadokuVocabKey{form: orth.text, reading: entry.hira}
		idx.byFormReading[key] = append(idx.byFormReading[key], record)
	}
	if hasHiraganaOrth {
		idx.kanaOnly[entry.hira] = append(idx.kanaOnly[entry.hira], record)
	}
}

func cleanWaDokuOrth(raw string) string {
	s := wadokuOrthEditorialReplacer.Replace(raw)
	s = norm.NFC.String(strings.TrimSpace(s))
	return s
}

func stripWaDokuParens(s string) string {
	return strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(s, "(", ""), ")", ""))
}

func containsKanjiRune(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Han, r) {
			return true
		}
	}
	return false
}

func boolPenalty(bad bool) int {
	if bad {
		return 1
	}
	return 0
}

func openWaDokuXMLReaderWithLimit(raw []byte, maxBytes int64) (io.ReadCloser, error) {
	if len(raw) == 0 {
		return nil, errors.New("empty payload")
	}
	if maxBytes <= 0 {
		return nil, errors.New("invalid max decompressed size")
	}

	switch {
	case isXZData(raw):
		return openWaDokuTarXZReader(raw, maxBytes)
	case isGzipData(raw):
		return openWaDokuGzipReader(raw, maxBytes)
	case isZipData(raw):
		return openWaDokuZipReader(raw, maxBytes)
	default:
		if int64(len(raw)) > maxBytes {
			return nil, fmt.Errorf("payload exceeds %d bytes limit", maxBytes)
		}
		return io.NopCloser(bytes.NewReader(raw)), nil
	}
}

func isZipData(data []byte) bool {
	return len(data) >= 4 &&
		data[0] == 'P' && data[1] == 'K' &&
		(data[2] == 3 || data[2] == 5 || data[2] == 7)
}

func looksLikeXML(head []byte) bool {
	head = bytes.TrimPrefix(head, utf8BOM)
	for _, b := range head {
		switch b {
		case ' ', '\t', '\r', '\n':
			continue
		case '<':
			return true
		default:
			return false
		}
	}
	return false
}

func openWaDokuTarXZReader(raw []byte, maxBytes int64) (io.ReadCloser, error) {
	openStream := func() (*tar.Reader, error) {
		xzr, err := xz.NewReader(bytes.NewReader(raw))
		if err != nil {
			return nil, fmt.Errorf("open xz: %w", err)
		}
		return tar.NewReader(&limitedErrorReader{
			r:         xzr,
			remaining: maxBytes,
			limit:     maxBytes,
		}), nil
	}
	return selectWaDokuTarXMLEntry(openStream, nil, maxBytes)
}

func openWaDokuGzipReader(raw []byte, maxBytes int64) (io.ReadCloser, error) {
	gz, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("open gzip: %w", err)
	}
	br := bufio.NewReaderSize(gz, wadokuXMLPeekBytes)
	peek, err := br.Peek(wadokuXMLPeekBytes)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, bufio.ErrBufferFull) {
		_ = gz.Close()
		return nil, fmt.Errorf("peek gzip: %w", err)
	}
	if len(peek) > 0 && looksLikeXML(peek) {
		return &cappedReadCloser{
			r: &limitedErrorReader{
				r:         br,
				remaining: maxBytes,
				limit:     maxBytes,
			},
			closeFn: gz.Close,
		}, nil
	}
	_ = gz.Close()

	var activeGZ *gzip.Reader
	openStream := func() (*tar.Reader, error) {
		g, err := gzip.NewReader(bytes.NewReader(raw))
		if err != nil {
			return nil, fmt.Errorf("open tar.gz: %w", err)
		}
		activeGZ = g
		return tar.NewReader(&limitedErrorReader{
			r:         g,
			remaining: maxBytes,
			limit:     maxBytes,
		}), nil
	}
	return selectWaDokuTarXMLEntry(openStream, func() error {
		if activeGZ != nil {
			return activeGZ.Close()
		}
		return nil
	}, maxBytes)
}

func selectWaDokuTarXMLEntry(
	openTar func() (*tar.Reader, error),
	closeUnderlying func() error,
	maxBytes int64,
) (io.ReadCloser, error) {
	tr, err := openTar()
	if err != nil {
		return nil, err
	}

	closeFn := func() error {
		if closeUnderlying != nil {
			return closeUnderlying()
		}
		return nil
	}

	bestIdx := -1
	bestSize := int64(-1)
	for idx := 0; ; idx++ {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			_ = closeFn()
			return nil, fmt.Errorf("read tar entry: %w", err)
		}
		if idx >= maxWaDokuTarEntries {
			_ = closeFn()
			return nil, fmt.Errorf("tar archive exceeds %d entries limit", maxWaDokuTarEntries)
		}
		if hdr.Typeflag != tar.TypeReg {
			continue
		}
		base := strings.ToLower(path.Base(hdr.Name))
		if base == "wadoku.xml" {
			if hdr.Size > maxBytes {
				_ = closeFn()
				return nil, fmt.Errorf("decompressed payload exceeds %d bytes limit", maxBytes)
			}
			return &cappedReadCloser{
				r: &limitedErrorReader{
					r:         tr,
					remaining: maxBytes,
					limit:     maxBytes,
				},
				closeFn: closeFn,
			}, nil
		}
		if strings.HasSuffix(base, ".xml") && !strings.HasSuffix(base, ".xsd") && hdr.Size > bestSize {
			bestSize = hdr.Size
			bestIdx = idx
		}
	}
	_ = closeFn()

	if bestIdx < 0 {
		return nil, errors.New("no xml file found in tar archive")
	}
	if bestSize > maxBytes {
		return nil, fmt.Errorf("decompressed payload exceeds %d bytes limit", maxBytes)
	}

	tr, err = openTar()
	if err != nil {
		return nil, err
	}
	for idx := 0; idx <= bestIdx; idx++ {
		if _, err := tr.Next(); err != nil {
			_ = closeFn()
			return nil, fmt.Errorf("seek tar xml entry: %w", err)
		}
	}
	return &cappedReadCloser{
		r: &limitedErrorReader{
			r:         tr,
			remaining: maxBytes,
			limit:     maxBytes,
		},
		closeFn: closeFn,
	}, nil
}

func openWaDokuZipReader(raw []byte, maxBytes int64) (io.ReadCloser, error) {
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return nil, fmt.Errorf("open zip: %w", err)
	}
	if len(zr.File) > maxWaDokuZipEntries {
		return nil, fmt.Errorf("zip archive exceeds %d entries limit", maxWaDokuZipEntries)
	}

	var chosen *zip.File
	for _, f := range zr.File {
		if f.FileInfo().IsDir() || !f.Mode().IsRegular() {
			continue
		}
		base := strings.ToLower(path.Base(f.Name))
		if base == "wadoku.xml" {
			chosen = f
			break
		}
		if strings.HasSuffix(base, ".xml") && !strings.HasSuffix(base, ".xsd") {
			if chosen == nil || f.UncompressedSize64 > chosen.UncompressedSize64 {
				chosen = f
			}
		}
	}
	if chosen == nil {
		return nil, errors.New("no xml file found in zip archive")
	}
	if chosen.UncompressedSize64 > uint64(maxBytes) { //nolint:gosec // maxBytes is validated > 0 in openWaDokuXMLReaderWithLimit
		return nil, fmt.Errorf("decompressed payload exceeds %d bytes limit", maxBytes)
	}

	rc, err := chosen.Open()
	if err != nil {
		return nil, fmt.Errorf("open zip entry %q: %w", chosen.Name, err)
	}
	return &cappedReadCloser{
		r: &limitedErrorReader{
			r:         rc,
			remaining: maxBytes,
			limit:     maxBytes,
		},
		closeFn: rc.Close,
	}, nil
}

type cappedReadCloser struct {
	r       io.Reader
	closeFn func() error
}

func (c *cappedReadCloser) Read(p []byte) (int, error) {
	return c.r.Read(p)
}

func (c *cappedReadCloser) Close() error {
	if c.closeFn != nil {
		return c.closeFn()
	}
	return nil
}
