package lexiconsync

import (
	"testing"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

func TestLoadRadicalCatalog_CompletenessAndIntegrity(t *testing.T) {
	t.Parallel()
	cat, err := LoadRadicalCatalog()
	if err != nil {
		t.Fatalf("LoadRadicalCatalog() failed: %v", err)
	}

	radicals := cat.Radicals()
	if len(radicals) < 240 {
		t.Fatalf("expected at least 240 radicals (214 Kangxi + ~30 variants), got %d", len(radicals))
	}

	seenSlugs := make(map[string]struct{}, len(radicals))
	seenChars := make(map[string]struct{}, len(radicals))
	seenKangxi := make(map[int]struct{}, 214)

	validPositions := map[string]bool{
		"hen":        true,
		"tsukuri":    true,
		"kanmuri":    true,
		"ashi":       true,
		"tare":       true,
		"nyou":       true,
		"kamae":      true,
		"standalone": true,
	}

	variantCount := 0
	for _, r := range radicals {
		if !isValidSlug(r.Slug) {
			t.Errorf("invalid slug %q", r.Slug)
		}
		if _, dup := seenSlugs[r.Slug]; dup {
			t.Errorf("duplicate slug %q", r.Slug)
		}
		seenSlugs[r.Slug] = struct{}{}

		if !norm.NFC.IsNormalString(r.Character) || utf8.RuneCountInString(r.Character) != 1 {
			t.Errorf("radical %q character %q is not a single NFC rune", r.Slug, r.Character)
		}
		if _, dup := seenChars[r.Character]; dup {
			t.Errorf("duplicate character %q on slug %q", r.Character, r.Slug)
		}
		seenChars[r.Character] = struct{}{}

		if r.StrokeCount < 1 || r.StrokeCount > 32 {
			t.Errorf("radical %q strokeCount %d out of range 1..32", r.Slug, r.StrokeCount)
		}

		if r.KangxiNumber != nil {
			num := *r.KangxiNumber
			if num < 1 || num > 214 {
				t.Errorf("radical %q kangxiNumber %d out of range 1..214", r.Slug, num)
			}
			if r.StrokeCount < 1 || r.StrokeCount > 17 {
				t.Errorf("canonical kangxi radical #%d (%s) strokeCount %d out of range 1..17", num, r.Slug, r.StrokeCount)
			}
			if _, dup := seenKangxi[num]; dup {
				t.Errorf("duplicate kangxiNumber %d", num)
			}
			seenKangxi[num] = struct{}{}
			if r.CanonicalSlug != "" {
				t.Errorf("canonical kangxi radical #%d (%s) must not set canonicalSlug", num, r.Slug)
			}
		} else {
			variantCount++
			if r.CanonicalSlug == "" {
				t.Errorf("variant radical %q must set canonicalSlug", r.Slug)
			}
		}

		if len(r.Names) < 3 {
			t.Errorf("radical %q missing required ja/en/de names map: %+v", r.Slug, r.Names)
		}
		for locale, val := range r.Names {
			if !isValidLocaleCode(locale) {
				t.Errorf("radical %q has invalid locale key %q", r.Slug, locale)
			}
			if !norm.NFC.IsNormalString(val) || val == "" {
				t.Errorf("radical %q names[%q] = %q must be non-empty NFC", r.Slug, locale, val)
			}
		}
		for _, req := range []string{"ja", "en", "de"} {
			if r.Names[req] == "" {
				t.Errorf("radical %q missing required names.%s", r.Slug, req)
			}
		}
		if r.OriginKanji != "" && (!norm.NFC.IsNormalString(r.OriginKanji) || utf8.RuneCountInString(r.OriginKanji) != 1) {
			t.Errorf("radical %q originKanji %q must be a single NFC rune", r.Slug, r.OriginKanji)
		}

		if len(r.Positions) == 0 {
			t.Errorf("radical %q has empty positions", r.Slug)
		}
		seenPos := make(map[string]struct{}, len(r.Positions))
		for _, pos := range r.Positions {
			if !validPositions[pos] {
				t.Errorf("radical %q has invalid position %q", r.Slug, pos)
			}
			if _, dup := seenPos[pos]; dup {
				t.Errorf("radical %q has duplicate position %q", r.Slug, pos)
			}
			seenPos[pos] = struct{}{}
		}
	}

	for num := 1; num <= 214; num++ {
		if _, ok := seenKangxi[num]; !ok {
			t.Errorf("missing Kangxi radical #%d", num)
		}
		r, ok := cat.ByKangxi(num)
		if !ok || r.KangxiNumber == nil || *r.KangxiNumber != num {
			t.Errorf("ByKangxi(%d) lookup failed", num)
		}
	}

	if variantCount < 25 {
		t.Errorf("expected at least 25 positional variants, got %d", variantCount)
	}

	for _, r := range radicals {
		if r.CanonicalSlug == "" {
			continue
		}
		canon, ok := cat.BySlug(r.CanonicalSlug)
		if !ok {
			t.Errorf("variant %q references unknown canonicalSlug %q", r.Slug, r.CanonicalSlug)
			continue
		}
		if canon.KangxiNumber == nil {
			t.Errorf("variant %q canonicalSlug %q does not point to a Kangxi radical", r.Slug, r.CanonicalSlug)
		}
	}
}

func TestRadicalCatalog_LookupsAndCuratedFixes(t *testing.T) {
	t.Parallel()
	cat, err := LoadRadicalCatalog()
	if err != nil {
		t.Fatalf("LoadRadicalCatalog() failed: %v", err)
	}

	cases := []struct {
		query        string
		wantSlug     string
		wantCanon    string
		wantOrigin   string
		wantKangxiNo int
	}{
		{query: "一", wantSlug: "one", wantOrigin: "一", wantKangxiNo: 1},
		{query: "水", wantSlug: "water", wantOrigin: "水", wantKangxiNo: 85},
		{query: "氵", wantSlug: "water-left", wantCanon: "water", wantOrigin: "水"},
		{query: "老", wantSlug: "old", wantOrigin: "老", wantKangxiNo: 125},
		{query: "耂", wantSlug: "old-top", wantCanon: "old", wantOrigin: "老"},
		{query: "龍", wantSlug: "dragon", wantOrigin: "竜", wantKangxiNo: 212},
		{query: "王", wantSlug: "jade-king", wantCanon: "jade", wantOrigin: "玉"},
		{query: "艹", wantSlug: "grass-top", wantCanon: "grass", wantOrigin: "艸"},
		{query: "艸", wantSlug: "grass", wantOrigin: "艸", wantKangxiNo: 140},
		{query: "龠", wantSlug: "flute", wantKangxiNo: 214},
	}

	for _, tc := range cases {
		got, ok := cat.ByCharacter(tc.query)
		if !ok {
			t.Errorf("ByCharacter(%q) returned ok=false", tc.query)
			continue
		}
		if got.Slug != tc.wantSlug {
			t.Errorf("ByCharacter(%q).Slug = %q, want %q", tc.query, got.Slug, tc.wantSlug)
		}
		if got.CanonicalSlug != tc.wantCanon {
			t.Errorf("ByCharacter(%q).CanonicalSlug = %q, want %q", tc.query, got.CanonicalSlug, tc.wantCanon)
		}
		if got.OriginKanji != tc.wantOrigin {
			t.Errorf("ByCharacter(%q).OriginKanji = %q, want %q", tc.query, got.OriginKanji, tc.wantOrigin)
		}
		if tc.wantKangxiNo > 0 && (got.KangxiNumber == nil || *got.KangxiNumber != tc.wantKangxiNo) {
			t.Errorf("ByCharacter(%q).KangxiNumber = %v, want %d", tc.query, got.KangxiNumber, tc.wantKangxiNo)
		}
	}

	if r, ok := cat.BySlug("fire"); !ok || r.Names["ja"] != "ひ" {
		t.Errorf("fire Names[ja] = %v, want ひ", r.Names["ja"])
	}
	if r, ok := cat.BySlug("ghost"); !ok || r.Names["de"] != "Gespenst" {
		t.Errorf("ghost Names[de] = %v, want Gespenst", r.Names["de"])
	}
	if r, ok := cat.BySlug("meat-moon"); !ok || r.Names["en"] != "Meat (Moon)" || r.Names["de"] != "Fleisch (Mond)" {
		t.Errorf("meat-moon names = %+v", r.Names)
	}
	if _, ok := cat.ByCharacter("?"); ok {
		t.Errorf("ByCharacter(\"?\") expected ok=false")
	}
	if _, ok := cat.ByKangxi(0); ok {
		t.Errorf("ByKangxi(0) expected ok=false")
	}
	if _, ok := cat.ByKangxi(215); ok {
		t.Errorf("ByKangxi(215) expected ok=false")
	}
}

func TestParseRadicalCatalog_InvalidRejections(t *testing.T) {
	t.Parallel()
	badInputs := map[string]string{
		"empty_radicals":         `{"schemaVersion":1,"radicals":[]}`,
		"malformed_json":         `not json`,
		"trailing_json":          `{"schemaVersion":1,"radicals":[]} {}`,
		"bad_schema_version":     `{"schemaVersion":2,"radicals":[]}`,
		"unknown_field":          `{"schemaVersion":1,"radicals":[],"extra":1}`,
		"unknown_radical_field":  `{"schemaVersion":1,"radicals":[{"slug":"one","character":"一","kangxiNumber":1,"strokeCount":1,"names":{"ja":"いち","en":"One","de":"Eins"},"positions":["standalone"],"nameEn":"One"}]}`,
		"missing_required_ja":    `{"schemaVersion":1,"radicals":[{"slug":"one","character":"一","kangxiNumber":1,"strokeCount":1,"names":{"en":"One","de":"Eins"},"positions":["standalone"]}]}`,
		"invalid_locale_key":     `{"schemaVersion":1,"radicals":[{"slug":"one","character":"一","kangxiNumber":1,"strokeCount":1,"names":{"ja":"いち","en":"One","de":"Eins","EN":"One"},"positions":["standalone"]}]}`,
		"canonical_with_parent":  `{"schemaVersion":1,"radicals":[{"slug":"one","character":"一","kangxiNumber":1,"canonicalSlug":"two","strokeCount":1,"names":{"ja":"いち","en":"One","de":"Eins"},"positions":["standalone"]}]}`,
		"canonical_stroke_18":    `{"schemaVersion":1,"radicals":[{"slug":"one","character":"一","kangxiNumber":1,"strokeCount":18,"names":{"ja":"いち","en":"One","de":"Eins"},"positions":["standalone"]}]}`,
		"variant_without_parent": `{"schemaVersion":1,"radicals":[{"slug":"water-left","character":"氵","strokeCount":3,"names":{"ja":"さんずい","en":"Three-Dot Water","de":"Dreipunkt-Wasser"},"positions":["hen"]}]}`,
	}

	for name, raw := range badInputs {
		t.Run(name, func(t *testing.T) {
			if _, err := parseRadicalCatalog([]byte(raw)); err == nil {
				t.Fatalf("expected parseRadicalCatalog(%s) to fail", name)
			}
		})
	}
}
