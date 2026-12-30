package lexiconsync

import (
	"bytes"
	"compress/gzip"
	"slices"
	"testing"

	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/unicode/norm"
)

func loadTestCatalogAndAliases(t *testing.T) (*RadicalCatalog, *KRADFILEAliases) {
	t.Helper()
	cat, err := LoadRadicalCatalog()
	if err != nil {
		t.Fatalf("LoadRadicalCatalog failed: %v", err)
	}
	aliases, err := LoadKRADFILEAliases(cat)
	if err != nil {
		t.Fatalf("LoadKRADFILEAliases failed: %v", err)
	}
	return cat, aliases
}

func TestKRADFILEAliases_ResolveTokenAndLookups(t *testing.T) {
	t.Parallel()
	cat, aliases := loadTestCatalogAndAliases(t)

	all := aliases.Aliases()
	if len(all) < 59 {
		t.Errorf("expected at least 59 kradfile aliases, got %d", len(all))
	}
	for alias, targetSlug := range all {
		if !norm.NFC.IsNormalString(alias) {
			t.Errorf("alias %q -> %q is not NFC", alias, targetSlug)
		}
		if _, ok := cat.BySlug(targetSlug); !ok {
			t.Errorf("alias %q targetSlug %q is not in catalog", alias, targetSlug)
		}
	}

	// Catalog ByCharacter("老") remains "old", while KRADFILE token resolution maps "老" -> "old-top".
	if direct, ok := cat.ByCharacter("老"); !ok || direct.Slug != "old" {
		t.Fatalf("cat.ByCharacter(老) = (%+v, %v), want old", direct, ok)
	}

	cases := []struct {
		token      string
		wantSlug   string
		wantCanon  string
		wantOrigin string
	}{
		{token: "汁", wantSlug: "water-left", wantCanon: "water", wantOrigin: "水"},
		{token: "⺡", wantSlug: "water-left", wantCanon: "water", wantOrigin: "水"},
		{token: "老", wantSlug: "old-top", wantCanon: "old", wantOrigin: "老"},
		{token: "並", wantSlug: "eight-horns", wantCanon: "eight", wantOrigin: "八"},
		{token: "竜", wantSlug: "dragon", wantOrigin: "竜"},
		{token: "疔", wantSlug: "sickness"},
		{token: "西", wantSlug: "west"},
		{token: "已", wantSlug: "oneself", wantOrigin: "己"},
		{token: "尤", wantSlug: "lame"},
		{token: "并", wantSlug: "eight-horns", wantCanon: "eight", wantOrigin: "八"},
	}

	for _, tc := range cases {
		got, ok := aliases.ResolveToken(tc.token)
		if !ok {
			t.Errorf("ResolveToken(%q) returned ok=false", tc.token)
			continue
		}
		if got.Slug != tc.wantSlug {
			t.Errorf("ResolveToken(%q).Slug = %q, want %q", tc.token, got.Slug, tc.wantSlug)
		}
		if got.CanonicalSlug != tc.wantCanon {
			t.Errorf("ResolveToken(%q).CanonicalSlug = %q, want %q", tc.token, got.CanonicalSlug, tc.wantCanon)
		}
		if got.OriginKanji != tc.wantOrigin {
			t.Errorf("ResolveToken(%q).OriginKanji = %q, want %q", tc.token, got.OriginKanji, tc.wantOrigin)
		}
	}

	if _, ok := aliases.ResolveToken("?"); ok {
		t.Errorf("ResolveToken(\"?\") expected ok=false")
	}
}

func TestParseKRADFILE_UTF8AndAliasesAndDedup(t *testing.T) {
	t.Parallel()
	cat, aliases := loadTestCatalogAndAliases(t)

	validInput := `# KRADFILE sample
# comment

海 : 汁 毋 母 汁
明 : 日 月 ?
休 : 化 木
者 : 老 日
疫 : 疔 几 又
為 : 丶 ノ 并 灬
`

	got, err := ParseKRADFILE([]byte(validInput), cat, aliases)
	if err != nil {
		t.Fatalf("ParseKRADFILE failed: %v", err)
	}

	if want := []string{"water-left", "do-not", "mother-variant"}; !slices.Equal(got["海"], want) {
		t.Errorf("got[海] = %v, want %v", got["海"], want)
	}
	if want := []string{"sun", "moon"}; !slices.Equal(got["明"], want) {
		t.Errorf("got[明] = %v, want %v", got["明"], want)
	}
	if want := []string{"person-left", "tree"}; !slices.Equal(got["休"], want) {
		t.Errorf("got[休] = %v, want %v", got["休"], want)
	}
	if want := []string{"old-top", "sun"}; !slices.Equal(got["者"], want) {
		t.Errorf("got[者] = %v, want %v", got["者"], want)
	}
	if want := []string{"sickness", "table", "again"}; !slices.Equal(got["疫"], want) {
		t.Errorf("got[疫] = %v, want %v", got["疫"], want)
	}
	if want := []string{"dot", "slash", "eight-horns", "fire-bottom"}; !slices.Equal(got["為"], want) {
		t.Errorf("got[為] = %v, want %v", got["為"], want)
	}
}

func TestParseKRADFILE_EUCJPAndGzip(t *testing.T) {
	t.Parallel()
	cat, aliases := loadTestCatalogAndAliases(t)

	utf8Data := "# EUC-JP test\n海 : 汁 毋 母\n森 : 木 木 木\n道 : 込 首\n"
	eucBytes, err := japanese.EUCJP.NewEncoder().Bytes([]byte(utf8Data))
	if err != nil {
		t.Fatalf("encode EUC-JP: %v", err)
	}

	var gzBuf bytes.Buffer
	zw := gzip.NewWriter(&gzBuf)
	if _, err := zw.Write(eucBytes); err != nil {
		t.Fatalf("gzip write: %v", err)
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("gzip close: %v", err)
	}

	got, err := ParseKRADFILE(gzBuf.Bytes(), cat, aliases)
	if err != nil {
		t.Fatalf("ParseKRADFILE(eucjp, gz) failed: %v", err)
	}

	if want := []string{"water-left", "do-not", "mother-variant"}; !slices.Equal(got["海"], want) {
		t.Errorf("got[海] = %v, want %v", got["海"], want)
	}
	if want := []string{"tree"}; !slices.Equal(got["森"], want) {
		t.Errorf("got[森] = %v, want %v", got["森"], want)
	}
	if want := []string{"walk-nyou", "neck"}; !slices.Equal(got["道"], want) {
		t.Errorf("got[道] = %v, want %v", got["道"], want)
	}
}

func TestParseKRADFILE_Errors(t *testing.T) {
	t.Parallel()
	cat, aliases := loadTestCatalogAndAliases(t)

	if _, err := ParseKRADFILE([]byte("明 : 日 月"), nil, aliases); err == nil {
		t.Fatalf("expected error with nil catalog")
	}
	if _, err := ParseKRADFILE([]byte("明 : 日 月"), cat, nil); err == nil {
		t.Fatalf("expected error with nil aliases")
	}
	if _, err := ParseKRADFILE([]byte("malformed line without colon\n"), cat, aliases); err == nil {
		t.Fatalf("expected error for line without colon")
	}
	if _, err := ParseKRADFILE([]byte("AB : 日 月\n"), cat, aliases); err == nil {
		t.Fatalf("expected error for multi-rune kanji key")
	}

	badAliasInputs := map[string]string{
		"unknown_field":       `{"schemaVersion":1,"aliases":[{"alias":"汁","targetSlug":"water-left","kind":"kradfile","extra":true}]}`,
		"bad_schema_version":  `{"schemaVersion":2,"aliases":[]}`,
		"invalid_kind":        `{"schemaVersion":1,"aliases":[{"alias":"汁","targetSlug":"water-left","kind":"other"}]}`,
		"unknown_target":      `{"schemaVersion":1,"aliases":[{"alias":"汁","targetSlug":"nonexistent","kind":"kradfile"}]}`,
		"collision_unicode":   `{"schemaVersion":1,"aliases":[{"alias":"老","targetSlug":"old-top","kind":"unicode"}]}`,
		"collision_shinjitai": `{"schemaVersion":1,"aliases":[{"alias":"老","targetSlug":"old-top","kind":"shinjitai"}]}`,
	}
	for name, raw := range badAliasInputs {
		t.Run("aliases/"+name, func(t *testing.T) {
			if _, err := parseKRADFILEAliases([]byte(raw), cat); err == nil {
				t.Fatalf("expected parseKRADFILEAliases(%s) to fail", name)
			}
		})
	}
}
