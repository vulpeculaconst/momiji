package lexiconsync

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

const (
	kanjiDEOverlaySchemaVersion = 1
	maxOverlayMeaningsPerKanji  = 16
	maxOverlayTextRunes         = 128
	maxOverlayNoticeRunes       = 1024
)

// KanjiDEOverlaySource describes attribution metadata declared inside kanji_glosses_de.json.
type KanjiDEOverlaySource struct {
	Name       string `json:"name"`
	Holder     string `json:"holder"`
	License    string `json:"license"`
	LicenseURL string `json:"licenseUrl"`
	SourceURL  string `json:"sourceUrl"`
	Notice     string `json:"notice"`
}

// ParsedKanjiDEOverlay holds validated German kanji meanings and attribution metadata.
type ParsedKanjiDEOverlay struct {
	Source            KanjiDEOverlaySource
	MeaningsByChar    map[string][]ParsedMeaning
	ImportedCount     int
	SkippedUnverified int
}

type kanjiDEOverlayFileJSON struct {
	SchemaVersion int                       `json:"schemaVersion"`
	Source        KanjiDEOverlaySource      `json:"source"`
	Entries       []kanjiDEOverlayEntryJSON `json:"entries"`
}

type kanjiDEOverlayEntryJSON struct {
	Character string   `json:"character"`
	Meanings  []string `json:"meanings"`
	Origin    string   `json:"origin"`
	Verified  *bool    `json:"verified"`
}

// ParseKanjiDEOverlay strictly parses and validates a raw JSON or gzipped German kanji
// gloss overlay payload, skipping unverified entries unless allowUnverified is true.
func ParseKanjiDEOverlay(data []byte, allowUnverified bool) (*ParsedKanjiDEOverlay, error) {
	rc, err := openMaybeGzipReader(data, maxDecompressedBytes)
	if err != nil {
		return nil, fmt.Errorf("kanji_de_overlay: %w", err)
	}
	defer func() {
		_ = rc.Close()
	}()

	var buf bytes.Buffer
	if _, err := buf.ReadFrom(rc); err != nil {
		return nil, fmt.Errorf("kanji_de_overlay: read payload: %w", err)
	}

	var doc kanjiDEOverlayFileJSON
	if err := decodeStrictJSON(buf.Bytes(), &doc); err != nil {
		return nil, fmt.Errorf("kanji_de_overlay: parse json: %w", err)
	}
	if doc.SchemaVersion != kanjiDEOverlaySchemaVersion {
		return nil, fmt.Errorf("kanji_de_overlay: unsupported schemaVersion %d", doc.SchemaVersion)
	}

	source, err := validateOverlaySource(doc.Source)
	if err != nil {
		return nil, err
	}

	seenChars := make(map[string]struct{}, len(doc.Entries))
	meaningsByChar := make(map[string][]ParsedMeaning, len(doc.Entries))
	importedCount := 0
	skippedUnverified := 0

	for i, entry := range doc.Entries {
		char, parsedMeanings, verified, err := validateOverlayEntry(entry, i)
		if err != nil {
			return nil, err
		}
		if _, dup := seenChars[char]; dup {
			return nil, fmt.Errorf("kanji_de_overlay: entries[%d]: duplicate character %q", i, char)
		}
		seenChars[char] = struct{}{}

		if !verified && !allowUnverified {
			skippedUnverified++
			continue
		}

		meaningsByChar[char] = parsedMeanings
		importedCount++
	}

	return &ParsedKanjiDEOverlay{
		Source:            source,
		MeaningsByChar:    meaningsByChar,
		ImportedCount:     importedCount,
		SkippedUnverified: skippedUnverified,
	}, nil
}

func validateOverlaySource(src KanjiDEOverlaySource) (KanjiDEOverlaySource, error) {
	var err error
	if src.Name, err = validateOverlayText("source.name", src.Name, maxRadicalNameRunes); err != nil {
		return KanjiDEOverlaySource{}, err
	}
	if src.Holder, err = validateOverlayText("source.holder", src.Holder, maxRadicalNameRunes); err != nil {
		return KanjiDEOverlaySource{}, err
	}
	if src.License, err = validateOverlayText("source.license", src.License, maxRadicalNameRunes); err != nil {
		return KanjiDEOverlaySource{}, err
	}
	if src.Notice, err = validateOverlayText("source.notice", src.Notice, maxOverlayNoticeRunes); err != nil {
		return KanjiDEOverlaySource{}, err
	}
	if src.LicenseURL, err = validateOverlayHTTPURL("source.licenseUrl", src.LicenseURL); err != nil {
		return KanjiDEOverlaySource{}, err
	}
	if src.SourceURL, err = validateOverlayHTTPURL("source.sourceUrl", src.SourceURL); err != nil {
		return KanjiDEOverlaySource{}, err
	}
	return src, nil
}

func validateOverlayEntry(entry kanjiDEOverlayEntryJSON, index int) (string, []ParsedMeaning, bool, error) {
	char := norm.NFC.String(strings.TrimSpace(entry.Character))
	if !isSingleNFCRune(char) || char != entry.Character {
		return "", nil, false, fmt.Errorf("kanji_de_overlay: entries[%d]: character %q must be a single trimmed NFC rune", index, entry.Character)
	}

	switch entry.Origin {
	case "human", "external", "ai_assisted":
	default:
		return "", nil, false, fmt.Errorf("kanji_de_overlay: entries[%d] (%s): invalid origin %q", index, char, entry.Origin)
	}

	if entry.Verified == nil {
		return "", nil, false, fmt.Errorf("kanji_de_overlay: entries[%d] (%s): verified boolean is required", index, char)
	}

	if len(entry.Meanings) == 0 {
		return "", nil, false, fmt.Errorf("kanji_de_overlay: entries[%d] (%s): meanings must not be empty", index, char)
	}
	if len(entry.Meanings) > maxOverlayMeaningsPerKanji {
		return "", nil, false, fmt.Errorf("kanji_de_overlay: entries[%d] (%s): meanings count %d exceeds %d", index, char, len(entry.Meanings), maxOverlayMeaningsPerKanji)
	}

	seen := make(map[string]struct{}, len(entry.Meanings))
	parsed := make([]ParsedMeaning, 0, len(entry.Meanings))
	for j, raw := range entry.Meanings {
		text, err := validateOverlayText(fmt.Sprintf("entries[%d].meanings[%d]", index, j), raw, maxOverlayTextRunes)
		if err != nil {
			return "", nil, false, err
		}
		if _, dup := seen[text]; dup {
			continue
		}
		seen[text] = struct{}{}
		parsed = append(parsed, ParsedMeaning{
			Locale:    "de",
			Text:      text,
			IsPrimary: len(parsed) == 0,
			SortOrder: len(parsed),
		})
	}
	if len(parsed) == 0 {
		return "", nil, false, fmt.Errorf("kanji_de_overlay: entries[%d] (%s): meanings must not be empty", index, char)
	}

	return char, parsed, *entry.Verified, nil
}

func validateOverlayText(field, value string, maxRunes int) (string, error) {
	if !utf8.ValidString(value) {
		return "", fmt.Errorf("kanji_de_overlay: %s must be valid UTF-8", field)
	}
	trimmed := norm.NFC.String(strings.TrimSpace(value))
	if trimmed != value {
		return "", fmt.Errorf("kanji_de_overlay: %s must be trimmed NFC UTF-8", field)
	}
	if trimmed == "" {
		return "", fmt.Errorf("kanji_de_overlay: %s is required", field)
	}
	if utf8.RuneCountInString(trimmed) > maxRunes {
		return "", fmt.Errorf("kanji_de_overlay: %s exceeds %d runes", field, maxRunes)
	}
	return trimmed, nil
}

func validateOverlayHTTPURL(field, raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil
	}
	if trimmed != raw {
		return "", fmt.Errorf("kanji_de_overlay: %s must not have leading/trailing whitespace", field)
	}
	u, err := url.Parse(trimmed)
	if err != nil {
		return "", fmt.Errorf("kanji_de_overlay: invalid %s %q: %w", field, trimmed, err)
	}
	if (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return "", fmt.Errorf("kanji_de_overlay: %s %q must use http or https with non-empty host", field, trimmed)
	}
	return trimmed, nil
}

func encodeOverlayAttributionMetadata(src KanjiDEOverlaySource) (string, error) {
	raw, err := json.Marshal(src)
	if err != nil {
		return "", fmt.Errorf("marshal overlay attribution metadata: %w", err)
	}
	return string(raw), nil
}

func decodeOverlayAttributionMetadata(raw string) (KanjiDEOverlaySource, bool) {
	if strings.TrimSpace(raw) == "" {
		return KanjiDEOverlaySource{}, false
	}
	var src KanjiDEOverlaySource
	if err := json.Unmarshal([]byte(raw), &src); err != nil {
		return KanjiDEOverlaySource{}, false
	}
	return src, src.Name != "" || src.Holder != "" || src.License != "" || src.Notice != ""
}
