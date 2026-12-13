package lexiconsync

import (
	"bytes"
	"compress/gzip"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

const (
	// maxDecompressedBytes caps gzip expansion and raw input size at 150 MiB.
	maxDecompressedBytes int64 = 150 << 20

	minKanjiStrokeCount = 1
	maxKanjiStrokeCount = 64
)

type xmlCharacter struct {
	Literal        string            `xml:"literal"`
	Radicals       []xmlRadValue     `xml:"radical>rad_value"`
	Misc           xmlMisc           `xml:"misc"`
	ReadingMeaning xmlReadingMeaning `xml:"reading_meaning"`
}

type xmlRadValue struct {
	RadType string `xml:"rad_type,attr"`
	Value   string `xml:",chardata"`
}

type xmlMisc struct {
	Grade        string   `xml:"grade"`
	StrokeCounts []string `xml:"stroke_count"`
	Freq         string   `xml:"freq"`
	JLPT         string   `xml:"jlpt"`
}

type xmlReadingMeaning struct {
	RMGroups []xmlRMGroup `xml:"rmgroup"`
	Nanori   []string     `xml:"nanori"`
}

type xmlRMGroup struct {
	Readings []xmlReading `xml:"reading"`
	Meanings []xmlMeaning `xml:"meaning"`
}

type xmlReading struct {
	RType string `xml:"r_type,attr"`
	Value string `xml:",chardata"`
}

type xmlMeaning struct {
	MLang string `xml:"m_lang,attr"`
	Value string `xml:",chardata"`
}

// ParseKANJIDIC2 streams and parses a raw XML or gzipped KANJIDIC2 payload,
// filtering entries by scope.
func ParseKANJIDIC2(data []byte, scope Scope) ([]ParsedKanji, error) {
	if !scope.IsValid() {
		return nil, fmt.Errorf("kanjidic2: invalid scope %q", scope)
	}

	rc, err := openMaybeGzipReader(data, maxDecompressedBytes)
	if err != nil {
		return nil, fmt.Errorf("kanjidic2: %w", err)
	}
	defer func() {
		_ = rc.Close()
	}()

	dec := xml.NewDecoder(rc)
	var out []ParsedKanji
	indexByChar := make(map[string]int)
	canonicalByChar := make(map[string]bool)
	sawRoot := false

	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("kanjidic2: decode xml: %w", err)
		}

		start, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}

		if start.Name.Local == "kanjidic2" {
			sawRoot = true
			continue
		}
		if start.Name.Local != "character" {
			continue
		}

		var raw xmlCharacter
		if err := dec.DecodeElement(&raw, &start); err != nil {
			return nil, fmt.Errorf("kanjidic2: decode character: %w", err)
		}

		parsed, isCanonical, include := convertKANJIDICCharacter(raw, scope)
		if !include {
			continue
		}
		if idx, exists := indexByChar[parsed.Character]; exists {
			// CJK Compatibility Ideographs NFC-normalize onto canonical kanji; keep the canonical entry.
			if !canonicalByChar[parsed.Character] && isCanonical {
				out[idx] = parsed
				canonicalByChar[parsed.Character] = true
			}
			continue
		}
		indexByChar[parsed.Character] = len(out)
		canonicalByChar[parsed.Character] = isCanonical
		out = append(out, parsed)
	}

	if !sawRoot {
		return nil, errors.New("kanjidic2: missing <kanjidic2> root element")
	}

	return out, nil
}

func convertKANJIDICCharacter(raw xmlCharacter, scope Scope) (ParsedKanji, bool, bool) {
	rawLit := strings.TrimSpace(raw.Literal)
	lit := norm.NFC.String(rawLit)
	if !utf8.ValidString(lit) || utf8.RuneCountInString(lit) != 1 {
		return ParsedKanji{}, false, false
	}

	strokeCount, ok := parseFirstStrokeCount(raw.Misc.StrokeCounts)
	if !ok {
		return ParsedKanji{}, false, false
	}

	joyoGrade, isJinmeiyo := parseGrade(raw.Misc.Grade)
	jlptLevel := parseLegacyJLPT(raw.Misc.JLPT)

	if !matchesScope(scope, joyoGrade, isJinmeiyo, jlptLevel) {
		return ParsedKanji{}, false, false
	}

	var kangxiNum *int
	for _, rv := range raw.Radicals {
		if rv.RadType != "classical" {
			continue
		}
		n, err := strconv.Atoi(strings.TrimSpace(rv.Value))
		if err == nil && n >= minKangxiNumber && n <= maxKangxiNumber {
			kangxiNum = &n
			break
		}
	}

	var freqRank *int
	if f, err := strconv.Atoi(strings.TrimSpace(raw.Misc.Freq)); err == nil && f >= 1 {
		freqRank = &f
	}

	readings, meanings := parseReadingsAndMeanings(raw.ReadingMeaning)

	return ParsedKanji{
		Character:     lit,
		StrokeCount:   strokeCount,
		KangxiNumber:  kangxiNum,
		JLPTLevel:     jlptLevel,
		JoyoGrade:     joyoGrade,
		IsJinmeiyo:    isJinmeiyo,
		FrequencyRank: freqRank,
		Readings:      readings,
		Meanings:      meanings,
	}, rawLit == lit, true
}

func parseFirstStrokeCount(rawCounts []string) (int, bool) {
	for _, raw := range rawCounts {
		n, err := strconv.Atoi(strings.TrimSpace(raw))
		if err == nil && n >= minKanjiStrokeCount && n <= maxKanjiStrokeCount {
			return n, true
		}
	}
	return 0, false
}

func parseGrade(raw string) (joyoGrade *int, isJinmeiyo bool) {
	g, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return nil, false
	}
	switch {
	case (g >= 1 && g <= 6) || g == 8:
		return &g, false
	case g == 9 || g == 10:
		return nil, true
	default:
		return nil, false
	}
}

func parseLegacyJLPT(raw string) *int {
	v, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return nil
	}
	var mapped int
	switch v {
	case 4:
		mapped = 5
	case 3:
		mapped = 4
	case 2:
		mapped = 2
	case 1:
		mapped = 1
	default:
		return nil
	}
	return &mapped
}

func matchesScope(scope Scope, joyoGrade *int, isJinmeiyo bool, jlptLevel *int) bool {
	switch scope {
	case ScopeJoyo:
		return joyoGrade != nil
	case ScopeStandard:
		return joyoGrade != nil || isJinmeiyo || jlptLevel != nil
	case ScopeAll:
		return true
	default:
		return false
	}
}

func parseReadingsAndMeanings(rm xmlReadingMeaning) ([]ParsedReading, []ParsedMeaning) {
	type readingKey struct {
		rType string
		read  string
		okuri string
	}
	type meaningKey struct {
		locale string
		text   string
	}

	seenReadings := make(map[readingKey]struct{})
	seenMeanings := make(map[meaningKey]struct{})
	readings := make([]ParsedReading, 0)
	meanings := make([]ParsedMeaning, 0)

	readingOrder := map[string]int{"on": 0, "kun": 0, "nanori": 0}
	hasPrimaryReading := map[string]bool{"on": false, "kun": false}
	meaningOrder := map[string]int{"en": 0, "de": 0}
	hasPrimaryMeaning := map[string]bool{"en": false, "de": false}

	addReading := func(rType, rawVal string, isJoyo bool) {
		read, okuri := normalizeReading(rType, rawVal)
		if read == "" {
			return
		}
		key := readingKey{rType: rType, read: read, okuri: okuri}
		if _, dup := seenReadings[key]; dup {
			return
		}
		seenReadings[key] = struct{}{}

		isPrimary := false
		if rType == "on" || rType == "kun" {
			if !hasPrimaryReading[rType] {
				isPrimary = true
				hasPrimaryReading[rType] = true
			}
		}

		order := readingOrder[rType]
		readingOrder[rType] = order + 1

		readings = append(readings, ParsedReading{
			Type:      rType,
			Reading:   read,
			Okurigana: okuri,
			IsPrimary: isPrimary,
			IsJoyo:    isJoyo,
			SortOrder: order,
		})
	}

	for _, group := range rm.RMGroups {
		for _, r := range group.Readings {
			switch r.RType {
			case "ja_on":
				addReading("on", r.Value, true)
			case "ja_kun":
				addReading("kun", r.Value, true)
			case "nanori":
				addReading("nanori", r.Value, false)
			}
		}

		for _, m := range group.Meanings {
			var locale string
			switch m.MLang {
			case "":
				locale = "en"
			case "de":
				locale = "de"
			default:
				continue
			}

			text := norm.NFC.String(strings.TrimSpace(m.Value))
			if text == "" || !utf8.ValidString(text) {
				continue
			}
			key := meaningKey{locale: locale, text: text}
			if _, dup := seenMeanings[key]; dup {
				continue
			}
			seenMeanings[key] = struct{}{}

			isPrimary := false
			if !hasPrimaryMeaning[locale] {
				isPrimary = true
				hasPrimaryMeaning[locale] = true
			}
			order := meaningOrder[locale]
			meaningOrder[locale] = order + 1

			meanings = append(meanings, ParsedMeaning{
				Locale:    locale,
				Text:      text,
				IsPrimary: isPrimary,
				SortOrder: order,
			})
		}
	}

	for _, nanori := range rm.Nanori {
		addReading("nanori", nanori, false)
	}

	return readings, meanings
}

func normalizeReading(rType, raw string) (reading, okurigana string) {
	cleaned := strings.Trim(strings.TrimSpace(raw), "-")
	if cleaned == "" {
		return "", ""
	}
	if rType == "nanori" {
		normalized := norm.NFC.String(strings.TrimSpace(cleaned))
		if !utf8.ValidString(normalized) {
			return "", ""
		}
		return normalized, ""
	}

	base, okuri, _ := strings.Cut(cleaned, ".")
	base = norm.NFC.String(strings.Trim(strings.TrimSpace(base), "-"))
	okuri = norm.NFC.String(strings.Trim(strings.TrimSpace(okuri), "-"))
	if base == "" || !utf8.ValidString(base) || !utf8.ValidString(okuri) {
		return "", ""
	}
	return base, okuri
}

func isGzipData(data []byte) bool {
	return len(data) >= 2 && data[0] == 0x1f && data[1] == 0x8b
}

func openMaybeGzipReader(data []byte, maxBytes int64) (io.ReadCloser, error) {
	if isGzipData(data) {
		gz, err := gzip.NewReader(bytes.NewReader(data))
		if err != nil {
			return nil, fmt.Errorf("open gzip: %w", err)
		}
		return &cappedGzipReader{
			gz: gz,
			lr: &limitedErrorReader{
				r:         gz,
				remaining: maxBytes,
				limit:     maxBytes,
			},
		}, nil
	}
	if int64(len(data)) > maxBytes {
		return nil, fmt.Errorf("payload exceeds %d bytes limit", maxBytes)
	}
	return io.NopCloser(bytes.NewReader(data)), nil
}

type cappedGzipReader struct {
	gz *gzip.Reader
	lr *limitedErrorReader
}

func (c *cappedGzipReader) Read(p []byte) (int, error) {
	return c.lr.Read(p)
}

func (c *cappedGzipReader) Close() error {
	return c.gz.Close()
}

type limitedErrorReader struct {
	r         io.Reader
	remaining int64
	limit     int64
}

func (l *limitedErrorReader) Read(p []byte) (int, error) {
	if l.remaining <= 0 {
		var probe [1]byte
		n, err := l.r.Read(probe[:])
		if n > 0 {
			return 0, fmt.Errorf("decompressed payload exceeds %d bytes limit", l.limit)
		}
		if err != nil {
			return 0, err
		}
		return 0, io.EOF
	}
	if int64(len(p)) > l.remaining {
		p = p[:l.remaining]
	}
	n, err := l.r.Read(p)
	l.remaining -= int64(n)
	return n, err
}
