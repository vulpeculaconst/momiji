package lexiconsync

import (
	"bytes"
	"compress/gzip"
	"strings"
	"testing"
)

const sampleOverlayJSON = `{
  "schemaVersion": 1,
  "source": {
    "name": "Course German Kanji Glossary",
    "holder": "Example University",
    "license": "CC BY-SA 4.0",
    "licenseUrl": "https://creativecommons.org/licenses/by-sa/4.0/",
    "sourceUrl": "https://example.edu/kanji-de",
    "notice": "Curated German kanji definitions for coursework."
  },
  "entries": [
    {
      "character": "学",
      "meanings": ["lernen", "Wissenschaft", "Schule", "lernen"],
      "origin": "human",
      "verified": true
    },
    {
      "character": "曜",
      "meanings": ["Wochentag"],
      "origin": "ai_assisted",
      "verified": false
    }
  ]
}`

func TestParseKanjiDEOverlay_ValidAndGuardrail(t *testing.T) {
	t.Parallel()
	var gzBuf bytes.Buffer
	zw := gzip.NewWriter(&gzBuf)
	if _, err := zw.Write([]byte(sampleOverlayJSON)); err != nil {
		t.Fatalf("gzip write: %v", err)
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("gzip close: %v", err)
	}

	// Default allowUnverified=false skips 曜
	parsed, err := ParseKanjiDEOverlay(gzBuf.Bytes(), false)
	if err != nil {
		t.Fatalf("ParseKanjiDEOverlay(false): %v", err)
	}
	if parsed.ImportedCount != 1 || parsed.SkippedUnverified != 1 {
		t.Fatalf("counts = (imported:%d, skipped:%d), want (1, 1)", parsed.ImportedCount, parsed.SkippedUnverified)
	}
	if parsed.Source.Name != "Course German Kanji Glossary" || parsed.Source.License != "CC BY-SA 4.0" {
		t.Fatalf("unexpected source: %+v", parsed.Source)
	}
	gaku := parsed.MeaningsByChar["学"]
	if len(gaku) != 3 || gaku[0].Text != "lernen" || !gaku[0].IsPrimary || gaku[2].Text != "Schule" {
		t.Fatalf("unexpected 学 meanings: %+v", gaku)
	}
	if _, ok := parsed.MeaningsByChar["曜"]; ok {
		t.Fatalf("expected unverified 曜 to be skipped when allowUnverified=false")
	}

	// allowUnverified=true imports both
	parsedAll, err := ParseKanjiDEOverlay([]byte(sampleOverlayJSON), true)
	if err != nil {
		t.Fatalf("ParseKanjiDEOverlay(true): %v", err)
	}
	if parsedAll.ImportedCount != 2 || parsedAll.SkippedUnverified != 0 {
		t.Fatalf("counts = (imported:%d, skipped:%d), want (2, 0)", parsedAll.ImportedCount, parsedAll.SkippedUnverified)
	}
	if len(parsedAll.MeaningsByChar["曜"]) != 1 || parsedAll.MeaningsByChar["曜"][0].Text != "Wochentag" {
		t.Fatalf("unexpected 曜 meanings: %+v", parsedAll.MeaningsByChar["曜"])
	}
}

func TestParseKanjiDEOverlay_ValidationErrors(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		body string
		want string
	}{
		{
			name: "unknown field",
			body: `{"schemaVersion":1,"extra":true,"source":{"name":"N","holder":"H","license":"L","notice":"A"},"entries":[]}`,
			want: "parse json",
		},
		{
			name: "unsupported schema version",
			body: `{"schemaVersion":2,"source":{"name":"N","holder":"H","license":"L","notice":"A"},"entries":[]}`,
			want: "schemaVersion",
		},
		{
			name: "duplicate character",
			body: `{"schemaVersion":1,"source":{"name":"N","holder":"H","license":"L","notice":"A"},"entries":[{"character":"学","meanings":["lernen"],"origin":"human","verified":true},{"character":"学","meanings":["Schule"],"origin":"human","verified":true}]}`,
			want: "duplicate character",
		},
		{
			name: "invalid origin",
			body: `{"schemaVersion":1,"source":{"name":"N","holder":"H","license":"L","notice":"A"},"entries":[{"character":"学","meanings":["lernen"],"origin":"bot","verified":true}]}`,
			want: "invalid origin",
		},
		{
			name: "missing verified",
			body: `{"schemaVersion":1,"source":{"name":"N","holder":"H","license":"L","notice":"A"},"entries":[{"character":"学","meanings":["lernen"],"origin":"human"}]}`,
			want: "verified boolean is required",
		},
		{
			name: "invalid license url",
			body: `{"schemaVersion":1,"source":{"name":"N","holder":"H","license":"L","licenseUrl":"ftp://bad","notice":"A"},"entries":[]}`,
			want: "must use http or https",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ParseKanjiDEOverlay([]byte(tc.body), false)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want substring %q", err, tc.want)
			}
		})
	}
}
