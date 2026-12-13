package lexiconsync

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

//go:embed data/radicals_catalog.json
var embeddedRadicalCatalog []byte

const (
	catalogSchemaVersion      = 1
	minKangxiNumber           = 1
	maxKangxiNumber           = 214
	minRadicalStrokeCount     = 1
	maxCanonicalKangxiStrokes = 17
	maxRadicalStrokeCount     = 32
	maxRadicalNameRunes       = 128
	maxRadicalSlugBytes       = 64
)

var (
	validRadicalPositions = map[string]struct{}{
		"hen":        {},
		"tsukuri":    {},
		"kanmuri":    {},
		"ashi":       {},
		"tare":       {},
		"nyou":       {},
		"kamae":      {},
		"standalone": {},
	}
	requiredRadicalNameLocales = []string{"ja", "en", "de"}
)

type catalogFileJSON struct {
	SchemaVersion int                  `json:"schemaVersion"`
	Radicals      []catalogRadicalJSON `json:"radicals"`
}

type catalogRadicalJSON struct {
	Slug          string            `json:"slug"`
	Character     string            `json:"character"`
	KangxiNumber  *int              `json:"kangxiNumber"`
	CanonicalSlug string            `json:"canonicalSlug"`
	StrokeCount   int               `json:"strokeCount"`
	Names         map[string]string `json:"names"`
	Positions     []string          `json:"positions"`
	OriginKanji   string            `json:"originKanji"`
}

// RadicalCatalog provides validated lookups over the embedded Kangxi radical
// and positional-variant catalog.
type RadicalCatalog struct {
	radicals    []ParsedRadical
	byKangxi    map[int]ParsedRadical
	bySlug      map[string]ParsedRadical
	byCharacter map[string]ParsedRadical
}

// BuiltinAssetsSHA256 returns a content hash covering both embedded radical
// catalog and KRADFILE alias JSON files.
func BuiltinAssetsSHA256() string {
	h := sha256.New()
	writeFramed := func(b []byte) {
		var lenBuf [8]byte
		binary.BigEndian.PutUint64(lenBuf[:], uint64(len(b)))
		_, _ = h.Write(lenBuf[:])
		_, _ = h.Write(b)
	}
	writeFramed(embeddedRadicalCatalog)
	writeFramed(embeddedKRADFILEAliases)
	return hex.EncodeToString(h.Sum(nil))
}

func decodeStrictJSON(raw []byte, dst any) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	var extra any
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		if err == nil {
			return errors.New("unexpected trailing JSON content")
		}
		return err
	}
	return nil
}

// LoadRadicalCatalog parses and validates the embedded curated radical catalog.
func LoadRadicalCatalog() (*RadicalCatalog, error) {
	return parseRadicalCatalog(embeddedRadicalCatalog)
}

func parseRadicalCatalog(raw []byte) (*RadicalCatalog, error) {
	var doc catalogFileJSON
	if err := decodeStrictJSON(raw, &doc); err != nil {
		return nil, fmt.Errorf("parse radical catalog json: %w", err)
	}
	if doc.SchemaVersion != catalogSchemaVersion {
		return nil, fmt.Errorf("radical catalog: unsupported schemaVersion %d", doc.SchemaVersion)
	}

	cat := &RadicalCatalog{
		radicals:    make([]ParsedRadical, 0, len(doc.Radicals)),
		byKangxi:    make(map[int]ParsedRadical, maxKangxiNumber),
		bySlug:      make(map[string]ParsedRadical, len(doc.Radicals)),
		byCharacter: make(map[string]ParsedRadical, len(doc.Radicals)),
	}

	for i, entry := range doc.Radicals {
		rad, err := validateCatalogRadical(entry, i)
		if err != nil {
			return nil, err
		}
		if _, dup := cat.bySlug[rad.Slug]; dup {
			return nil, fmt.Errorf("radical catalog[%d]: duplicate slug %q", i, rad.Slug)
		}
		if _, dup := cat.byCharacter[rad.Character]; dup {
			return nil, fmt.Errorf("radical catalog[%d]: duplicate character %q", i, rad.Character)
		}
		if rad.KangxiNumber != nil {
			if _, dup := cat.byKangxi[*rad.KangxiNumber]; dup {
				return nil, fmt.Errorf("radical catalog[%d]: duplicate kangxiNumber %d", i, *rad.KangxiNumber)
			}
			cat.byKangxi[*rad.KangxiNumber] = rad
		}
		cat.bySlug[rad.Slug] = rad
		cat.byCharacter[rad.Character] = rad
		cat.radicals = append(cat.radicals, rad)
	}

	for num := minKangxiNumber; num <= maxKangxiNumber; num++ {
		if _, ok := cat.byKangxi[num]; !ok {
			return nil, fmt.Errorf("radical catalog: missing kangxiNumber %d", num)
		}
	}

	for _, rad := range cat.radicals {
		if rad.CanonicalSlug == "" {
			continue
		}
		if rad.CanonicalSlug == rad.Slug {
			return nil, fmt.Errorf("radical catalog %q: canonicalSlug references itself", rad.Slug)
		}
		target, ok := cat.bySlug[rad.CanonicalSlug]
		if !ok {
			return nil, fmt.Errorf("radical catalog %q: unknown canonicalSlug %q", rad.Slug, rad.CanonicalSlug)
		}
		if target.CanonicalSlug != "" {
			return nil, fmt.Errorf("radical catalog %q: canonicalSlug %q is not a canonical radical", rad.Slug, rad.CanonicalSlug)
		}
	}

	return cat, nil
}

func validateCatalogRadical(entry catalogRadicalJSON, index int) (ParsedRadical, error) {
	if !isValidSlug(entry.Slug) {
		return ParsedRadical{}, fmt.Errorf("radical catalog[%d]: invalid slug %q", index, entry.Slug)
	}
	if !isSingleNFCRune(entry.Character) {
		return ParsedRadical{}, fmt.Errorf("radical catalog[%d] (%s): character %q must be a single NFC rune", index, entry.Slug, entry.Character)
	}
	if entry.StrokeCount < minRadicalStrokeCount || entry.StrokeCount > maxRadicalStrokeCount {
		return ParsedRadical{}, fmt.Errorf("radical catalog[%d] (%s): strokeCount %d out of range", index, entry.Slug, entry.StrokeCount)
	}

	var kangxiCopy *int
	if entry.KangxiNumber != nil {
		num := *entry.KangxiNumber
		if num < minKangxiNumber || num > maxKangxiNumber {
			return ParsedRadical{}, fmt.Errorf("radical catalog[%d] (%s): kangxiNumber %d out of range", index, entry.Slug, num)
		}
		if entry.CanonicalSlug != "" {
			return ParsedRadical{}, fmt.Errorf("radical catalog[%d] (%s): canonical radical must not set canonicalSlug", index, entry.Slug)
		}
		if entry.StrokeCount > maxCanonicalKangxiStrokes {
			return ParsedRadical{}, fmt.Errorf("radical catalog[%d] (%s): canonical strokeCount %d exceeds %d", index, entry.Slug, entry.StrokeCount, maxCanonicalKangxiStrokes)
		}
		kangxiCopy = &num
	} else {
		if entry.CanonicalSlug == "" {
			return ParsedRadical{}, fmt.Errorf("radical catalog[%d] (%s): variant radical must set canonicalSlug", index, entry.Slug)
		}
		if !isValidSlug(entry.CanonicalSlug) {
			return ParsedRadical{}, fmt.Errorf("radical catalog[%d] (%s): invalid canonicalSlug %q", index, entry.Slug, entry.CanonicalSlug)
		}
	}

	if err := validateCatalogNames(entry.Names, index, entry.Slug); err != nil {
		return ParsedRadical{}, err
	}

	if entry.OriginKanji != "" && !isSingleNFCRune(entry.OriginKanji) {
		return ParsedRadical{}, fmt.Errorf("radical catalog[%d] (%s): originKanji %q must be a single NFC rune", index, entry.Slug, entry.OriginKanji)
	}
	if len(entry.Positions) == 0 {
		return ParsedRadical{}, fmt.Errorf("radical catalog[%d] (%s): positions must not be empty", index, entry.Slug)
	}

	seenPos := make(map[string]struct{}, len(entry.Positions))
	positions := make([]string, 0, len(entry.Positions))
	for _, pos := range entry.Positions {
		if _, valid := validRadicalPositions[pos]; !valid {
			return ParsedRadical{}, fmt.Errorf("radical catalog[%d] (%s): invalid position %q", index, entry.Slug, pos)
		}
		if _, dup := seenPos[pos]; dup {
			return ParsedRadical{}, fmt.Errorf("radical catalog[%d] (%s): duplicate position %q", index, entry.Slug, pos)
		}
		seenPos[pos] = struct{}{}
		positions = append(positions, pos)
	}

	return ParsedRadical{
		Slug:          entry.Slug,
		Character:     entry.Character,
		KangxiNumber:  kangxiCopy,
		CanonicalSlug: entry.CanonicalSlug,
		StrokeCount:   entry.StrokeCount,
		Names:         maps.Clone(entry.Names),
		Positions:     positions,
		OriginKanji:   entry.OriginKanji,
	}, nil
}

func validateCatalogNames(names map[string]string, index int, slug string) error {
	if len(names) == 0 {
		return fmt.Errorf("radical catalog[%d] (%s): names map is required", index, slug)
	}
	for _, locale := range slices.Sorted(maps.Keys(names)) {
		if !isValidLocaleCode(locale) {
			return fmt.Errorf("radical catalog[%d] (%s): invalid locale key %q", index, slug, locale)
		}
		if err := validateCatalogText("names."+locale, names[locale], true, index, slug); err != nil {
			return err
		}
	}
	for _, req := range requiredRadicalNameLocales {
		if strings.TrimSpace(names[req]) == "" {
			return fmt.Errorf("radical catalog[%d] (%s): names.%s is required", index, slug, req)
		}
	}
	return nil
}

func isValidLocaleCode(s string) bool {
	base, region, hasHyphen := strings.Cut(s, "-")
	if len(base) < 2 || len(base) > 3 {
		return false
	}
	for i := range len(base) {
		if base[i] < 'a' || base[i] > 'z' {
			return false
		}
	}
	if !hasHyphen {
		return true
	}
	if len(region) != 2 {
		return false
	}
	return region[0] >= 'A' && region[0] <= 'Z' && region[1] >= 'A' && region[1] <= 'Z'
}

func validateCatalogText(field, value string, required bool, index int, slug string) error {
	if !utf8.ValidString(value) || !norm.NFC.IsNormalString(value) {
		return fmt.Errorf("radical catalog[%d] (%s): %s must be valid NFC UTF-8", index, slug, field)
	}
	trimmed := strings.TrimSpace(value)
	if trimmed != value {
		return fmt.Errorf("radical catalog[%d] (%s): %s must not have leading/trailing whitespace", index, slug, field)
	}
	if required && trimmed == "" {
		return fmt.Errorf("radical catalog[%d] (%s): %s is required", index, slug, field)
	}
	if utf8.RuneCountInString(trimmed) > maxRadicalNameRunes {
		return fmt.Errorf("radical catalog[%d] (%s): %s exceeds %d runes", index, slug, field, maxRadicalNameRunes)
	}
	return nil
}

func isValidSlug(s string) bool {
	if len(s) == 0 || len(s) > maxRadicalSlugBytes || s[0] == '-' || s[len(s)-1] == '-' {
		return false
	}
	prevHyphen := false
	for i := range len(s) {
		c := s[i]
		switch {
		case (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9'):
			prevHyphen = false
		case c == '-':
			if prevHyphen {
				return false
			}
			prevHyphen = true
		default:
			return false
		}
	}
	return true
}

func isSingleNFCRune(s string) bool {
	if !utf8.ValidString(s) || !norm.NFC.IsNormalString(s) {
		return false
	}
	trimmed := strings.TrimSpace(s)
	return trimmed == s && utf8.RuneCountInString(s) == 1
}

// Radicals returns all catalog entries in curated order (canonical Kangxi radicals followed by positional variants).
func (c *RadicalCatalog) Radicals() []ParsedRadical {
	out := make([]ParsedRadical, len(c.radicals))
	for i, r := range c.radicals {
		out[i] = cloneParsedRadical(r)
	}
	return out
}

// ByKangxi looks up a canonical radical by its Kangxi number (1..214).
func (c *RadicalCatalog) ByKangxi(num int) (ParsedRadical, bool) {
	rad, ok := c.byKangxi[num]
	if !ok {
		return ParsedRadical{}, false
	}
	return cloneParsedRadical(rad), true
}

// BySlug looks up a radical by its ASCII kebab-case slug.
func (c *RadicalCatalog) BySlug(slug string) (ParsedRadical, bool) {
	rad, ok := c.bySlug[slug]
	if !ok {
		return ParsedRadical{}, false
	}
	return cloneParsedRadical(rad), true
}

// ByCharacter looks up a radical by its exact NFC-normalized character.
func (c *RadicalCatalog) ByCharacter(ch string) (ParsedRadical, bool) {
	normalized := norm.NFC.String(strings.TrimSpace(ch))
	rad, ok := c.byCharacter[normalized]
	if !ok {
		return ParsedRadical{}, false
	}
	return cloneParsedRadical(rad), true
}

func cloneParsedRadical(r ParsedRadical) ParsedRadical {
	if r.KangxiNumber != nil {
		num := *r.KangxiNumber
		r.KangxiNumber = &num
	}
	r.Names = maps.Clone(r.Names)
	r.Positions = slices.Clone(r.Positions)
	return r
}
