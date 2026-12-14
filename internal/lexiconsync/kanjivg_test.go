package lexiconsync

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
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
