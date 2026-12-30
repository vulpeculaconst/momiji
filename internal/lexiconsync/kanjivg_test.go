package lexiconsync

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"database/sql"
	"fmt"
	"slices"
	"strings"
	"testing"
)

const sampleKanjiVGTreeSVG = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE svg PUBLIC "-//W3C//DTD SVG 1.0//EN" "http://www.w3.org/TR/2001/REC-SVG-20010904/DTD/svg10.dtd" [
<!ATTLIST g
xmlns:kvg CDATA #FIXED "http://kanjivg.tagaini.net"
kvg:element CDATA #IMPLIED>
]>
<svg xmlns="http://www.w3.org/2000/svg" width="109" height="109" viewBox="0 0 109 109" xmlns:kvg="http://kanjivg.tagaini.net">
<g id="kvg:StrokePaths_06728" style="fill:none;stroke:#000000;stroke-width:3;">
<g id="kvg:06728" kvg:element="木">
	<path id="kvg:06728-s1" d="M19.75,38.11c2.5,0.64,5.38,0.55,8,0.29c13.38-1.28,34.75-3.4,50.88-4.16c2.65-0.13,5.25,0.01,7.87,0.52"/>
	<path id="kvg:06728-s2" d="M52.5,11.5c1.12,1.12,1.75,2.75,1.75,4.75c0,6.64,0,52.87,0,73.25"/>
	<path id="kvg:06728-s3" d="M51.75,38.25c0,1.25-0.81,2.67-1.62,4.08C43.12,54.5,28.88,69.62,16,77"/>
	<path id="kvg:06728-s4" d="M55.25,38.25c4.88,5.5,21.5,22.25,31.69,31.34c2.45,2.19,5.06,4.03,7.81,5.16"/>
</g>
</g>
<g id="kvg:StrokeNumbers_06728">
	<text transform="matrix(1 0 0 1 13 38)">1</text>
</g>
</svg>`

const sampleKanjiVGConsolidatedXML = `<?xml version="1.0" encoding="UTF-8"?>
<kanjivg xmlns:kvg="http://kanjivg.tagaini.net">
  <kanji id="kvg:kanji_06728">
    <g id="kvg:StrokePaths_06728">
      <g id="kvg:06728">
        <path id="kvg:06728-s1" d="M19.75,38.11L86.5,34.76"/>
        <path id="kvg:06728-s2" d="M52.5,11.5V89.5"/>
      </g>
    </g>
    <g id="kvg:StrokeNumbers_06728">
      <path d="M1,1L2,2"/>
    </g>
  </kanji>
  <kanji id="kvg:kanji_06728-Kaisho">
    <g id="kvg:StrokePaths_06728-Kaisho">
      <path d="M9,9L99,99"/>
    </g>
  </kanji>
</kanjivg>`

func buildTestZip(t *testing.T, files map[string][]byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, content := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatalf("zip.Create(%q): %v", name, err)
		}
		if _, err := w.Write(content); err != nil {
			t.Fatalf("zip.Write(%q): %v", name, err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("zip.Close: %v", err)
	}
	return buf.Bytes()
}

func TestParseKanjiVG_ZipWithVariantsAndDoctype(t *testing.T) {
	t.Parallel()
	zipData := buildTestZip(t, map[string][]byte{
		"kanji/06728.svg":        []byte(sampleKanjiVGTreeSVG),
		"kanji/06728-Kaisho.svg": []byte(`<svg><g id="kvg:StrokePaths_06728-Kaisho"><path d="M1,1L2,2"/></g></svg>`),
		"kanji/README.txt":       []byte("ignored"),
		"kanji/04f11.svg":        []byte(`<svg xmlns="http://www.w3.org/2000/svg"><g id="kvg:StrokePaths_04f11"><path d="M32.5,16.5L10,59"/></g></svg>`),
	})

	parsed, err := ParseKanjiVG(zipData)
	if err != nil {
		t.Fatalf("ParseKanjiVG(zip): %v", err)
	}
	if len(parsed) != 2 {
		t.Fatalf("parsed entries = %d, want 2 (%v)", len(parsed), parsed)
	}
	treeStrokes := parsed["木"]
	wantTree := []string{
		"M19.75,38.11c2.5,0.64,5.38,0.55,8,0.29c13.38-1.28,34.75-3.4,50.88-4.16c2.65-0.13,5.25,0.01,7.87,0.52",
		"M52.5,11.5c1.12,1.12,1.75,2.75,1.75,4.75c0,6.64,0,52.87,0,73.25",
		"M51.75,38.25c0,1.25-0.81,2.67-1.62,4.08C43.12,54.5,28.88,69.62,16,77",
		"M55.25,38.25c4.88,5.5,21.5,22.25,31.69,31.34c2.45,2.19,5.06,4.03,7.81,5.16",
	}
	if !slices.Equal(treeStrokes, wantTree) {
		t.Fatalf("tree strokes = %v, want %v", treeStrokes, wantTree)
	}
	if !slices.Equal(parsed["休"], []string{"M32.5,16.5L10,59"}) {
		t.Fatalf("rest strokes = %v", parsed["休"])
	}
}

func TestParseKanjiVG_ConsolidatedXMLAndGzip(t *testing.T) {
	t.Parallel()
	parsedPlain, err := ParseKanjiVG([]byte(sampleKanjiVGConsolidatedXML))
	if err != nil {
		t.Fatalf("ParseKanjiVG(plain xml): %v", err)
	}
	if len(parsedPlain) != 1 || !slices.Equal(parsedPlain["木"], []string{"M19.75,38.11L86.5,34.76", "M52.5,11.5V89.5"}) {
		t.Fatalf("unexpected consolidated XML output: %+v", parsedPlain)
	}

	var gzBuf bytes.Buffer
	zw := gzip.NewWriter(&gzBuf)
	_, _ = zw.Write([]byte(sampleKanjiVGConsolidatedXML))
	_ = zw.Close()

	parsedGZ, err := ParseKanjiVG(gzBuf.Bytes())
	if err != nil {
		t.Fatalf("ParseKanjiVG(xml.gz): %v", err)
	}
	if !slices.Equal(parsedGZ["木"], parsedPlain["木"]) {
		t.Fatalf("gzip XML mismatch: got %v, want %v", parsedGZ["木"], parsedPlain["木"])
	}
}

func TestParseKanjiVG_SkipsInvalidEntriesAndRejectsAllInvalidPayloads(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		svg  string
	}{
		{
			name: "disallowed character in path",
			svg:  `<svg><g id="kvg:StrokePaths_06728"><path d="M10,10;alert(1)"/></g></svg>`,
		},
		{
			name: "missing leading move command",
			svg:  `<svg><g id="kvg:StrokePaths_06728"><path d="L10,10 20,20"/></g></svg>`,
		},
		{
			name: "move missing y coordinate",
			svg:  `<svg><g id="kvg:StrokePaths_06728"><path d="M10"/></g></svg>`,
		},
		{
			name: "missing d attribute",
			svg:  `<svg><g id="kvg:StrokePaths_06728"><path id="s1"/></g></svg>`,
		},
		{
			name: "exceeds max strokes per kanji",
			svg: func() string {
				var b strings.Builder
				b.WriteString(`<svg><g id="kvg:StrokePaths_06728">`)
				for i := range maxKanjiVGStrokesPerKanji + 1 {
					fmt.Fprintf(&b, `<path d="M1,%dL10,%d"/>`, i, i)
				}
				b.WriteString(`</g></svg>`)
				return b.String()
			}(),
		},
		{
			name: "non-canonical StrokePaths group inside canonical filename",
			svg:  `<svg><g id="kvg:StrokePaths_06728-Kaisho"><path d="M10,10L20,20"/></g></svg>`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Single invalid entry fails because zero valid canonical entries remain.
			zipOnlyInvalid := buildTestZip(t, map[string][]byte{"06728.svg": []byte(tc.svg)})
			if _, err := ParseKanjiVG(zipOnlyInvalid); err == nil {
				t.Fatalf("expected error for only-invalid zip (%s)", tc.name)
			}

			// Mixed valid + invalid ZIP skips the invalid entry while preserving valid kanji.
			zipMixed := buildTestZip(t, map[string][]byte{
				"06728.svg": []byte(tc.svg),
				"04f11.svg": []byte(`<svg><g id="kvg:StrokePaths_04f11"><path d="M32.5,16.5L10,59"/></g></svg>`),
			})
			parsed, err := ParseKanjiVG(zipMixed)
			if err != nil {
				t.Fatalf("mixed zip failed (%s): %v", tc.name, err)
			}
			if _, hasInvalid := parsed["木"]; hasInvalid {
				t.Fatalf("expected invalid 木 to be skipped (%s)", tc.name)
			}
			if !slices.Equal(parsed["休"], []string{"M32.5,16.5L10,59"}) {
				t.Fatalf("expected valid 休 to be preserved (%s), got %+v", tc.name, parsed)
			}
		})
	}

	// Consolidated XML also skips invalid/oversized entries while keeping valid ones.
	badConsolidated := `<kanjivg>
		<kanji id="kvg:kanji_06728"><g id="kvg:StrokePaths_06728"><path d="M10,10;alert(1)"/></g></kanji>
		<kanji id="kvg:kanji_04f11"><g id="kvg:StrokePaths_04f11"><path d="M32.5,16.5L10,59"/></g></kanji>
	</kanjivg>`
	parsedXML, err := ParseKanjiVG([]byte(badConsolidated))
	if err != nil {
		t.Fatalf("consolidated XML mixed failed: %v", err)
	}
	if _, hasInvalid := parsedXML["木"]; hasInvalid || len(parsedXML["休"]) != 1 {
		t.Fatalf("unexpected consolidated mixed result: %+v", parsedXML)
	}
}

func TestParseKanjiVG_ScientificNotationCompatibilityAndLimits(t *testing.T) {
	t.Parallel()
	// Scientific notation coordinates and 5-digit hex codepoint (U+2000B) work cleanly,
	// and CJK Compatibility Ideograph (0fa45 -> 海) never overwrites canonical 06d77 (海).
	zipData := buildTestZip(t, map[string][]byte{
		"06d77.svg": []byte(`<svg><g id="kvg:StrokePaths_06d77"><path d="M1.5e1,2.5e1L30,40"/></g></svg>`),
		"0fa45.svg": []byte(`<svg><g id="kvg:StrokePaths_0fa45"><path d="M99,99L1,1"/></g></svg>`),
		"2000b.svg": []byte(`<svg><g id="kvg:StrokePaths_2000b"><path d="M10,10L80,80"/></g></svg>`),
	})
	parsed, err := ParseKanjiVG(zipData)
	if err != nil {
		t.Fatalf("ParseKanjiVG: %v", err)
	}
	if !slices.Equal(parsed["海"], []string{"M1.5e1,2.5e1L30,40"}) {
		t.Fatalf("canonical 海 overwritten or missing: %v", parsed["海"])
	}
	if !slices.Equal(parsed["𠀋"], []string{"M10,10L80,80"}) {
		t.Fatalf("5-digit codepoint missing: %+v", parsed)
	}

	// Empty and corrupt inputs fail cleanly.
	for _, bad := range [][]byte{nil, {}, []byte("not-xml-or-zip"), []byte("PK\x03\x04corrupt")} {
		if _, err := ParseKanjiVG(bad); err == nil {
			t.Fatalf("expected error for corrupt/empty input %q", bad)
		}
	}

	// Entry-count and total-decompressed-size limits reject zip bombs.
	if _, err := parseKanjiVGZipWithLimits(zipData, 2, maxKanjiVGEntryBytes, maxKanjiVGTotalDecompressedBytes); err == nil || !strings.Contains(err.Error(), "entries limit") {
		t.Fatalf("expected entries limit error, got %v", err)
	}
	if _, err := parseKanjiVGZipWithLimits(zipData, maxKanjiVGZipEntries, maxKanjiVGEntryBytes, 50); err == nil || !strings.Contains(err.Error(), "total decompressed limit") {
		t.Fatalf("expected total decompressed limit error, got %v", err)
	}

	oversized := `<svg><g id="kvg:StrokePaths_06728"><path d="M10,10` + strings.Repeat(" ", maxKanjiVGEntryBytes) + `"/></g></svg>`
	zipOversized := buildTestZip(t, map[string][]byte{"06728.svg": []byte(oversized)})
	if _, err := ParseKanjiVG(zipOversized); err == nil {
		t.Fatalf("expected error when zip entry exceeds %d bytes", maxKanjiVGEntryBytes)
	}
}

func TestMapKanjiVGPosition(t *testing.T) {
	t.Parallel()
	cases := []struct {
		raw  string
		want sql.NullString
	}{
		{"left", sql.NullString{String: "hen", Valid: true}},
		{"right", sql.NullString{String: "tsukuri", Valid: true}},
		{"top", sql.NullString{String: "kanmuri", Valid: true}},
		{"bottom", sql.NullString{String: "ashi", Valid: true}},
		{"tare", sql.NullString{String: "tare", Valid: true}},
		{"nyo", sql.NullString{String: "nyou", Valid: true}},
		{"kamae", sql.NullString{String: "kamae", Valid: true}},
		{"kamae1", sql.NullString{String: "kamae", Valid: true}},
		{"kamae2", sql.NullString{String: "kamae", Valid: true}},
		{"nyoc", sql.NullString{String: "inside", Valid: true}},
		{"tarec", sql.NullString{String: "inside", Valid: true}},
		{"kamaec", sql.NullString{String: "inside", Valid: true}},
		{"inside", sql.NullString{String: "inside", Valid: true}},
		{"  LEFT ", sql.NullString{String: "hen", Valid: true}},
		{"", sql.NullString{}},
		{"unknown", sql.NullString{}},
	}
	for _, tc := range cases {
		got := mapKanjiVGPosition(tc.raw)
		if got != tc.want {
			t.Errorf("mapKanjiVGPosition(%q) = %+v, want %+v", tc.raw, got, tc.want)
		}
	}
}

func TestParseKanjiVGWithStructure_RealDoctypeAndNamespaces(t *testing.T) {
	t.Parallel()
	// Real KanjiVG single SVGs declare xmlns:kvg inside DTD ATTLIST (not on <svg>).
	umiSVG := `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE svg PUBLIC "-//W3C//DTD SVG 1.0//EN" "http://www.w3.org/TR/2001/REC-SVG-20010904/DTD/svg10.dtd" [
<!ATTLIST g
xmlns:kvg CDATA #FIXED "http://kanjivg.tagaini.net"
kvg:element CDATA #IMPLIED
kvg:variant CDATA #IMPLIED
kvg:partial CDATA #IMPLIED
kvg:original CDATA #IMPLIED
kvg:part CDATA #IMPLIED
kvg:position CDATA #IMPLIED
kvg:radical CDATA #IMPLIED >
<!ATTLIST path
xmlns:kvg CDATA #FIXED "http://kanjivg.tagaini.net"
kvg:type CDATA #IMPLIED >
]>
<svg xmlns="http://www.w3.org/2000/svg" width="109" height="109" viewBox="0 0 109 109">
<g id="kvg:StrokePaths_06d77" style="fill:none;stroke:#000000;stroke-width:3;">
<g id="kvg:06d77" kvg:element="海">
	<g id="kvg:06d77-g1" kvg:element="氵" kvg:variant="true" kvg:original="水" kvg:position="left" kvg:radical="general">
		<path id="kvg:06d77-s1" d="M21.38,16.75L26,20"/>
		<path id="kvg:06d77-s2" d="M13.5,41.5L18,45"/>
		<path id="kvg:06d77-s3" d="M14.75,88.5L27,66"/>
	</g>
	<g id="kvg:06d77-g2" kvg:element="毎" kvg:position="right">
		<g id="kvg:06d77-g3" kvg:position="top">
			<path id="kvg:06d77-s4" d="M51.75,14L40,38"/>
			<path id="kvg:06d77-s5" d="M49.5,27.5L81,25"/>
		</g>
		<g id="kvg:06d77-g4" kvg:element="毋" kvg:original="母" kvg:position="bottom">
			<path id="kvg:06d77-s6" d="M47.25,41.5L40,70"/>
			<g id="kvg:06d77-g5" kvg:element="乙">
				<path id="kvg:06d77-s7" d="M62,48L62,72"/>
			</g>
		</g>
	</g>
</g>
</g>
</svg>`

	zipData := buildTestZip(t, map[string][]byte{
		"kanji/06d77.svg": []byte(umiSVG),
	})
	entries, err := ParseKanjiVGWithStructure(zipData)
	if err != nil {
		t.Fatalf("ParseKanjiVGWithStructure(zip): %v", err)
	}
	entry, ok := entries["海"]
	if !ok {
		t.Fatalf("missing 海 entry: %+v", entries)
	}
	if len(entry.Strokes) != 7 || entry.Root == nil {
		t.Fatalf("unexpected 海 entry: strokes=%d root=%+v", len(entry.Strokes), entry.Root)
	}
	if len(entry.Root.Children) != 1 || entry.Root.Children[0].Element != "海" {
		t.Fatalf("unexpected root children: %+v", entry.Root.Children)
	}
	seaNode := entry.Root.Children[0]
	if len(seaNode.Children) != 2 {
		t.Fatalf("expected 2 children under 海, got %+v", seaNode.Children)
	}
	if !seaNode.Children[0].IsVariant || seaNode.Children[0].Element != "氵" || seaNode.Children[0].Original != "水" || seaNode.Children[0].Position != "left" {
		t.Fatalf("unexpected left child of 海: %+v", seaNode.Children[0])
	}
	if seaNode.Children[1].Element != "毎" || seaNode.Children[1].Position != "right" {
		t.Fatalf("unexpected right child of 海: %+v", seaNode.Children[1])
	}

	// Consolidated XML with explicit xmlns:kvg resolves attr.Name.Space to the URI.
	consolidated := `<?xml version="1.0" encoding="UTF-8"?>
<kanjivg xmlns:kvg="http://kanjivg.tagaini.net">
  <kanji id="kvg:kanji_04f11">
    <g id="kvg:StrokePaths_04f11">
      <g id="kvg:04f11" kvg:element="休">
        <g id="kvg:04f11-g1" kvg:element="亻" kvg:variant="true" kvg:original="人" kvg:position="left">
          <path d="M32.5,16.5L10,59"/>
        </g>
        <g id="kvg:04f11-g2" kvg:element="木" kvg:position="right">
          <path d="M40,40L90,40"/>
        </g>
      </g>
    </g>
  </kanji>
</kanjivg>`
	xmlEntries, err := ParseKanjiVGWithStructure([]byte(consolidated))
	if err != nil {
		t.Fatalf("ParseKanjiVGWithStructure(xml): %v", err)
	}
	restNode := xmlEntries["休"].Root.Children[0]
	if len(restNode.Children) != 2 || restNode.Children[0].Element != "亻" || !restNode.Children[0].IsVariant || restNode.Children[1].Element != "木" {
		t.Fatalf("unexpected consolidated XML tree for 休: %+v", restNode)
	}
}

func TestResolveKanjiVGComponents(t *testing.T) {
	t.Parallel()
	catalog, err := LoadRadicalCatalog()
	if err != nil {
		t.Fatalf("LoadRadicalCatalog: %v", err)
	}
	aliases, err := LoadKRADFILEAliases(catalog)
	if err != nil {
		t.Fatalf("LoadKRADFILEAliases: %v", err)
	}

	radIDBySlug := make(map[string]int64)
	nextID := int64(1)
	for _, rad := range catalog.Radicals() {
		radIDBySlug[rad.Slug] = nextID
		nextID++
	}

	kanjiSeaID := nextID
	nextID++
	kanjiEveryID := nextID
	nextID++
	kanjiMiddleID := nextID
	nextID++
	kanjiTooBigID := nextID
	nextID++
	kanjiRestID := nextID
	nextID++
	kanjiPartTestID := nextID
	nextID++
	kanjiSelfID := nextID
	nextID++
	kanjiOrigID := nextID

	kanjiIDByChar := map[string]int64{
		"海": kanjiSeaID,
		"毎": kanjiEveryID,
		"中": kanjiMiddleID,
		"太": kanjiTooBigID,
		"休": kanjiRestID,
		"分": kanjiPartTestID,
		"口": radIDBySlug["mouth"], // Intentionally shadowed by radical priority.
	}

	assertComps := func(t *testing.T, got []resolvedComponent, want []resolvedComponent) {
		t.Helper()
		if !slices.Equal(got, want) {
			t.Fatalf("resolved components = %+v, want %+v", got, want)
		}
	}

	t.Run("海 emits 氵 (hen) and 毎 (tsukuri) without leaking 毋/母/乙", func(t *testing.T) {
		root := &ParsedKanjiVGNode{
			Children: []ParsedKanjiVGNode{
				{
					Element: "海",
					Children: []ParsedKanjiVGNode{
						{Element: "氵", Original: "水", Position: "left", IsVariant: true},
						{
							Element:  "毎",
							Position: "right",
							Children: []ParsedKanjiVGNode{
								{Position: "top"},
								{
									Element:  "毋",
									Original: "母",
									Position: "bottom",
									Children: []ParsedKanjiVGNode{{Element: "乙"}},
								},
							},
						},
					},
				},
			},
		}
		got := resolveKanjiVGComponents("海", kanjiSeaID, root, aliases, radIDBySlug, kanjiIDByChar)
		assertComps(t, got, []resolvedComponent{
			{ComponentID: radIDBySlug["water-left"], Position: sql.NullString{String: "hen", Valid: true}},
			{ComponentID: kanjiEveryID, Position: sql.NullString{String: "tsukuri", Valid: true}},
		})
	})

	t.Run("中 emits 口 and direct structural 丨", func(t *testing.T) {
		root := &ParsedKanjiVGNode{
			Children: []ParsedKanjiVGNode{
				{
					Element: "中",
					Children: []ParsedKanjiVGNode{
						{Element: "口"},
						{Element: "丨"},
					},
				},
			},
		}
		got := resolveKanjiVGComponents("中", kanjiMiddleID, root, aliases, radIDBySlug, kanjiIDByChar)
		assertComps(t, got, []resolvedComponent{
			{ComponentID: radIDBySlug["mouth"]},
			{ComponentID: radIDBySlug["line"]},
		})
	})

	t.Run("太 emits 大 and direct structural 丶", func(t *testing.T) {
		root := &ParsedKanjiVGNode{
			Children: []ParsedKanjiVGNode{
				{
					Element: "太",
					Children: []ParsedKanjiVGNode{
						{Element: "大"},
						{Element: "丶"},
					},
				},
			},
		}
		got := resolveKanjiVGComponents("太", kanjiTooBigID, root, aliases, radIDBySlug, kanjiIDByChar)
		assertComps(t, got, []resolvedComponent{
			{ComponentID: radIDBySlug["big"]},
			{ComponentID: radIDBySlug["dot"]},
		})
	})

	t.Run("休 emits 亻 (hen) and 木 (tsukuri)", func(t *testing.T) {
		root := &ParsedKanjiVGNode{
			Children: []ParsedKanjiVGNode{
				{
					Element: "休",
					Children: []ParsedKanjiVGNode{
						{Element: "亻", Original: "人", Position: "left", IsVariant: true},
						{Element: "木", Position: "right"},
					},
				},
			},
		}
		got := resolveKanjiVGComponents("休", kanjiRestID, root, aliases, radIDBySlug, kanjiIDByChar)
		assertComps(t, got, []resolvedComponent{
			{ComponentID: radIDBySlug["person-left"], Position: sql.NullString{String: "hen", Valid: true}},
			{ComponentID: radIDBySlug["tree"], Position: sql.NullString{String: "tsukuri", Valid: true}},
		})
	})

	t.Run("part=2 deduplication and anonymous/pseudo wrapper unwrapping with inherited position", func(t *testing.T) {
		root := &ParsedKanjiVGNode{
			Children: []ParsedKanjiVGNode{
				{
					Element: "分",
					Children: []ParsedKanjiVGNode{
						{Element: "口", Part: "1", Position: "left"},
						{Element: "口", Part: "2", Position: "right"},
						{
							Element:  "𠂉",
							Position: "top",
							Children: []ParsedKanjiVGNode{
								{
									// Anonymous wrapper inherits top -> kanmuri.
									Children: []ParsedKanjiVGNode{
										{Element: "木"},
									},
								},
								{Element: "大", Position: "bottom"},
							},
						},
						// Duplicate resolved component keeps first-seen order and position.
						{Element: "木", Position: "right"},
					},
				},
			},
		}
		got := resolveKanjiVGComponents("分", kanjiPartTestID, root, aliases, radIDBySlug, kanjiIDByChar)
		assertComps(t, got, []resolvedComponent{
			{ComponentID: radIDBySlug["mouth"], Position: sql.NullString{String: "hen", Valid: true}},
			{ComponentID: radIDBySlug["tree"], Position: sql.NullString{String: "kanmuri", Valid: true}},
			{ComponentID: radIDBySlug["big"], Position: sql.NullString{String: "ashi", Valid: true}},
		})
	})

	t.Run("original attribute fallback and self-exclusion", func(t *testing.T) {
		// 𤣩 is not in catalog/kanji, so falls back to original=王.
		rootOrig := &ParsedKanjiVGNode{
			Children: []ParsedKanjiVGNode{
				{Element: "𤣩", Original: "王", Position: "left"},
			},
		}
		gotOrig := resolveKanjiVGComponents("理", kanjiOrigID, rootOrig, aliases, radIDBySlug, kanjiIDByChar)
		assertComps(t, gotOrig, []resolvedComponent{
			{ComponentID: radIDBySlug["jade-king"], Position: sql.NullString{String: "hen", Valid: true}},
		})

		// Self character matching root radical is excluded, allowing recursion into children.
		rootSelf := &ParsedKanjiVGNode{
			Children: []ParsedKanjiVGNode{
				{
					Element: "木",
					Children: []ParsedKanjiVGNode{
						{Element: "丨"},
					},
				},
			},
		}
		gotSelf := resolveKanjiVGComponents("木", kanjiSelfID, rootSelf, aliases, radIDBySlug, kanjiIDByChar)
		assertComps(t, gotSelf, []resolvedComponent{
			{ComponentID: radIDBySlug["line"]},
		})
	})
}

func TestParseKanjiVGWithStructure_RejectsExcessiveTreeDepth(t *testing.T) {
	t.Parallel()
	var b strings.Builder
	b.WriteString(`<g id="kvg:StrokePaths_06728">`)
	for range maxKanjiVGTreeDepth + 2 {
		b.WriteString(`<g kvg:element="木">`)
	}
	b.WriteString(`<path d="M10,10L20,20"/>`)
	for range maxKanjiVGTreeDepth + 2 {
		b.WriteString(`</g>`)
	}
	b.WriteString(`</g>`)
	deepGroup := b.String()

	zipMixed := buildTestZip(t, map[string][]byte{
		"06728.svg": []byte(`<svg>` + deepGroup + `</svg>`),
		"04f11.svg": []byte(`<svg><g id="kvg:StrokePaths_04f11"><path d="M32.5,16.5L10,59"/></g></svg>`),
	})
	entries, err := ParseKanjiVGWithStructure(zipMixed)
	if err != nil {
		t.Fatalf("ParseKanjiVGWithStructure mixed depth test (zip): %v", err)
	}
	if _, hasDeep := entries["木"]; hasDeep {
		t.Fatalf("expected overly deep 木 entry to be skipped (zip)")
	}
	if _, hasValid := entries["休"]; !hasValid {
		t.Fatalf("expected valid 休 entry to be kept (zip)")
	}

	consolidated := `<kanjivg>
		<kanji id="kvg:kanji_06728">` + deepGroup + `</kanji>
		<kanji id="kvg:kanji_04f11"><g id="kvg:StrokePaths_04f11"><path d="M32.5,16.5L10,59"/></g></kanji>
	</kanjivg>`
	xmlEntries, err := ParseKanjiVGWithStructure([]byte(consolidated))
	if err != nil {
		t.Fatalf("ParseKanjiVGWithStructure mixed depth test (consolidated xml): %v", err)
	}
	if _, hasDeep := xmlEntries["木"]; hasDeep {
		t.Fatalf("expected overly deep 木 entry to be skipped (consolidated xml)")
	}
	if _, hasValid := xmlEntries["休"]; !hasValid {
		t.Fatalf("expected valid 休 entry to be kept (consolidated xml)")
	}
}

func TestParseKanjiVGWithStructure_EnforcesNodeBudget(t *testing.T) {
	t.Parallel()
	buildGroup := func(childCount int) string {
		var b strings.Builder
		b.WriteString(`<g id="kvg:StrokePaths_06728">`)
		for range childCount {
			b.WriteString(`<g kvg:element="木"/>`)
		}
		b.WriteString(`<path d="M10,10L20,20"/></g>`)
		return b.String()
	}

	// Exactly maxKanjiVGNodesPerKanji (root + max-1 children) is accepted in both formats.
	atLimit := buildGroup(maxKanjiVGNodesPerKanji - 1)
	zipAtLimit := buildTestZip(t, map[string][]byte{
		"06728.svg": []byte(`<svg>` + atLimit + `</svg>`),
	})
	if entries, err := ParseKanjiVGWithStructure(zipAtLimit); err != nil {
		t.Fatalf("zip at node budget failed: %v", err)
	} else if _, ok := entries["木"]; !ok || len(entries["木"].Root.Children) != maxKanjiVGNodesPerKanji-1 {
		t.Fatalf("unexpected zip entry at node budget: %+v", entries["木"])
	}
	xmlAtLimit := `<kanjivg><kanji id="kvg:kanji_06728">` + atLimit + `</kanji></kanjivg>`
	if entries, err := ParseKanjiVGWithStructure([]byte(xmlAtLimit)); err != nil {
		t.Fatalf("consolidated xml at node budget failed: %v", err)
	} else if _, ok := entries["木"]; !ok || len(entries["木"].Root.Children) != maxKanjiVGNodesPerKanji-1 {
		t.Fatalf("unexpected xml entry at node budget: %+v", entries["木"])
	}

	// Exceeding maxKanjiVGNodesPerKanji (root + max children) skips the entry while preserving valid siblings.
	overLimit := buildGroup(maxKanjiVGNodesPerKanji)
	zipMixed := buildTestZip(t, map[string][]byte{
		"06728.svg": []byte(`<svg>` + overLimit + `</svg>`),
		"04f11.svg": []byte(`<svg><g id="kvg:StrokePaths_04f11"><path d="M32.5,16.5L10,59"/></g></svg>`),
	})
	zipEntries, err := ParseKanjiVGWithStructure(zipMixed)
	if err != nil {
		t.Fatalf("zip mixed node budget failed: %v", err)
	}
	if _, hasOver := zipEntries["木"]; hasOver {
		t.Fatalf("expected over-budget 木 entry to be skipped (zip)")
	}
	if _, hasValid := zipEntries["休"]; !hasValid {
		t.Fatalf("expected valid 休 entry to be kept (zip)")
	}

	xmlMixed := `<kanjivg>
		<kanji id="kvg:kanji_06728">` + overLimit + `</kanji>
		<kanji id="kvg:kanji_04f11"><g id="kvg:StrokePaths_04f11"><path d="M32.5,16.5L10,59"/></g></kanji>
	</kanjivg>`
	xmlEntries, err := ParseKanjiVGWithStructure([]byte(xmlMixed))
	if err != nil {
		t.Fatalf("consolidated xml mixed node budget failed: %v", err)
	}
	if _, hasOver := xmlEntries["木"]; hasOver {
		t.Fatalf("expected over-budget 木 entry to be skipped (consolidated xml)")
	}
	if _, hasValid := xmlEntries["休"]; !hasValid {
		t.Fatalf("expected valid 休 entry to be kept (consolidated xml)")
	}
}
