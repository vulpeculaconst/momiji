package richtext_test

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/vulpeculaconst/momiji/pkg/richtext"
)

type fixtureFile struct {
	Cases []fixtureCase `json:"cases"`
}

type fixtureCase struct {
	Name         string          `json:"name"`
	Limits       string          `json:"limits"`
	Input        json.RawMessage `json:"input"`
	Valid        bool            `json:"valid"`
	ErrorCode    string          `json:"errorCode"`
	PlainText    string          `json:"plainText"`
	VisibleRunes int             `json:"visibleRunes"`
	Canonical    string          `json:"canonical"`
}

func limitsByName(t *testing.T, name string) richtext.Limits {
	t.Helper()
	switch name {
	case "description":
		return richtext.LimitsDescription
	case "mnemonic":
		return richtext.LimitsMnemonic
	case "note":
		return richtext.LimitsNote
	default:
		t.Fatalf("unknown fixture limits tier: %q", name)
		return richtext.LimitsDescription
	}
}

func TestGoldenFixtures(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("..", "..", "testdata", "richtext", "*.json"))
	if err != nil {
		t.Fatalf("glob fixtures: %v", err)
	}
	if len(files) < 6 {
		t.Fatalf("expected at least 6 golden fixture files, got %d", len(files))
	}

	for _, file := range files {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("read %s: %v", file, err)
		}
		var ff fixtureFile
		if err := json.Unmarshal(raw, &ff); err != nil {
			t.Fatalf("unmarshal %s: %v", file, err)
		}
		base := filepath.Base(file)
		t.Run(base, func(t *testing.T) {
			for _, tc := range ff.Cases {
				t.Run(tc.Name, func(t *testing.T) {
					limits := limitsByName(t, tc.Limits)
					doc, err := richtext.ParseAndValidate(tc.Input, limits)
					if tc.Valid {
						if err != nil {
							t.Fatalf("expected valid, got err: %v", err)
						}
						if got := doc.MarshalCanonical(); got != tc.Canonical {
							t.Fatalf("canonical mismatch:\ngot:  %s\nwant: %s", got, tc.Canonical)
						}
						if got := richtext.PlainText(doc); got != tc.PlainText {
							t.Fatalf("plainText mismatch:\ngot:  %q\nwant: %q", got, tc.PlainText)
						}
						if got := richtext.VisibleRuneCount(doc); got != tc.VisibleRunes {
							t.Fatalf("visibleRunes mismatch: got %d, want %d", got, tc.VisibleRunes)
						}
						return
					}

					if err == nil {
						t.Fatalf("expected error code %q, got nil (doc=%s)", tc.ErrorCode, doc.MarshalCanonical())
					}
					var ve *richtext.ValidationError
					if !errors.As(err, &ve) {
						t.Fatalf("expected *ValidationError, got %T: %v", err, err)
					}
					if len(ve.Issues) == 0 || ve.Issues[0].Code != tc.ErrorCode {
						t.Fatalf("expected error code %q, got issues %+v", tc.ErrorCode, ve.Issues)
					}
				})
			}
		})
	}
}

func TestParseAndValidateStrictDecoding(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		code string
	}{
		{"empty_bytes", "", richtext.CodeInvalidJSON},
		{"whitespace_only", "   \n\t  ", richtext.CodeInvalidJSON},
		{"bare_null", "null", richtext.CodeInvalidJSON},
		{"bare_array", "[]", richtext.CodeInvalidJSON},
		{"bare_string", `"hello"`, richtext.CodeInvalidJSON},
		{"trailing_token", `{"version":1,"type":"doc"} {}`, richtext.CodeInvalidJSON},
		{"unknown_top_level_key", `{"version":1,"type":"doc","extra":true}`, richtext.CodeInvalidJSON},
		{"unknown_node_key", `{"version":1,"type":"doc","content":[{"type":"paragraph","evil":1}]}`, richtext.CodeInvalidJSON},
		{"unknown_mark_key", `{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"a","marks":[{"type":"bold","evil":1}]}]}]}`, richtext.CodeInvalidJSON},
		{"missing_doc_type", `{"version":1}`, richtext.CodeInvalidStructure},
		{"wrong_doc_type", `{"version":1,"type":"paragraph"}`, richtext.CodeInvalidStructure},
		{"missing_version", `{"type":"doc"}`, richtext.CodeUnsupportedVersion},
		{"float_heading_level", `{"version":1,"type":"doc","content":[{"type":"heading","attrs":{"level":2.5},"content":[{"type":"text","text":"h"}]}]}`, richtext.CodeInvalidAttrs},
		{"float_zero_heading_level", `{"version":1,"type":"doc","content":[{"type":"heading","attrs":{"level":2.0},"content":[{"type":"text","text":"h"}]}]}`, richtext.CodeInvalidAttrs},
		{"exponent_heading_level", `{"version":1,"type":"doc","content":[{"type":"heading","attrs":{"level":2e0},"content":[{"type":"text","text":"h"}]}]}`, richtext.CodeInvalidAttrs},
		{"string_heading_level", `{"version":1,"type":"doc","content":[{"type":"heading","attrs":{"level":"2"},"content":[{"type":"text","text":"h"}]}]}`, richtext.CodeInvalidAttrs},
		{"duplicate_mark_type", `{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"a","marks":[{"type":"bold"},{"type":"bold"}]}]}]}`, richtext.CodeInvalidStructure},
		{"empty_text_node", `{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":""}]}]}`, richtext.CodeInvalidStructure},
		{"link_extra_attr_target", `{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"a","marks":[{"type":"link","attrs":{"href":"/ok","target":"_blank"}}]}]}]}`, richtext.CodeInvalidAttrs},
		{"link_extra_attr_rel", `{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"a","marks":[{"type":"link","attrs":{"href":"/ok","rel":"noopener"}}]}]}]}`, richtext.CodeInvalidAttrs},
		{"bold_with_attr", `{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"a","marks":[{"type":"bold","attrs":{"class":"x"}}]}]}]}`, richtext.CodeInvalidAttrs},
		{"root_text_node", `{"version":1,"type":"doc","content":[{"type":"text","text":"a"}]}`, richtext.CodeInvalidStructure},
		{"empty_bullet_list", `{"version":1,"type":"doc","content":[{"type":"bulletList","content":[]}]}`, richtext.CodeInvalidStructure},
		{"nested_table_in_cell", `{"version":1,"type":"doc","content":[{"type":"table","content":[{"type":"tableRow","content":[{"type":"tableCell","content":[{"type":"table","content":[{"type":"tableRow","content":[{"type":"tableCell","content":[{"type":"paragraph","content":[{"type":"text","text":"nested"}]}]}]}]}]}]}]}]}`, richtext.CodeInvalidStructure},
		{"ordered_list_start_zero", `{"version":1,"type":"doc","content":[{"type":"orderedList","attrs":{"start":0},"content":[{"type":"listItem","content":[{"type":"paragraph","content":[{"type":"text","text":"a"}]}]}]}]}`, richtext.CodeInvalidAttrs},
		{"ordered_list_start_overflow", `{"version":1,"type":"doc","content":[{"type":"orderedList","attrs":{"start":10000},"content":[{"type":"listItem","content":[{"type":"paragraph","content":[{"type":"text","text":"a"}]}]}]}]}`, richtext.CodeInvalidAttrs},
		{"code_language_uppercase", `{"version":1,"type":"doc","content":[{"type":"codeBlock","attrs":{"language":"Go"},"content":[{"type":"text","text":"x"}]}]}`, richtext.CodeInvalidAttrs},
		{"code_language_too_long", `{"version":1,"type":"doc","content":[{"type":"codeBlock","attrs":{"language":"` + strings.Repeat("a", 33) + `"},"content":[{"type":"text","text":"x"}]}]}`, richtext.CodeInvalidAttrs},
		{"table_colspan_11", `{"version":1,"type":"doc","content":[{"type":"table","content":[{"type":"tableRow","content":[{"type":"tableCell","attrs":{"colspan":11},"content":[{"type":"paragraph","content":[{"type":"text","text":"a"}]}]}]}]}]}`, richtext.CodeInvalidAttrs},
		{"table_rowspan_0", `{"version":1,"type":"doc","content":[{"type":"table","content":[{"type":"tableRow","content":[{"type":"tableCell","attrs":{"rowspan":0},"content":[{"type":"paragraph","content":[{"type":"text","text":"a"}]}]}]}]}]}`, richtext.CodeInvalidAttrs},
		{"newline_in_paragraph_text", `{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"a\nb"}]}]}`, richtext.CodeControlCharDisallowed},
		{"del_in_codeblock", `{"version":1,"type":"doc","content":[{"type":"codeBlock","content":[{"type":"text","text":"a\u007fb"}]}]}`, richtext.CodeControlCharDisallowed},
		{"c1_in_text", `{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"a\u0085b"}]}]}`, richtext.CodeControlCharDisallowed},
		{"bidi_isolate_u2066", `{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"a\u2066b"}]}]}`, richtext.CodeControlCharDisallowed},
		{"alm_u061c", `{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"a\u061cb"}]}]}`, richtext.CodeControlCharDisallowed},
		{"horizontal_rule_with_content", `{"version":1,"type":"doc","content":[{"type":"horizontalRule","content":[{"type":"paragraph"}]}]}`, richtext.CodeInvalidStructure},
		{"hard_break_with_content", `{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"hardBreak","content":[{"type":"text","text":"x"}]}]}]}`, richtext.CodeInvalidStructure},
		{"duplicate_top_level_key", `{"version":1,"type":"doc","type":"paragraph"}`, richtext.CodeInvalidJSON},
		{"duplicate_node_type_key", `{"version":1,"type":"doc","content":[{"type":"script","type":"paragraph","content":[{"type":"text","text":"x"}]}]}`, richtext.CodeInvalidJSON},
		{"duplicate_link_href_attr", `{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"x","marks":[{"type":"link","attrs":{"href":"javascript:alert(1)","href":"https://example.com"}}]}]}]}`, richtext.CodeInvalidJSON},
		{"uppercase_version_key", `{"VERSION":1,"type":"doc"}`, richtext.CodeInvalidJSON},
		{"mixed_case_type_key", `{"version":1,"Type":"doc"}`, richtext.CodeInvalidJSON},
		{"uppercase_node_type_key", `{"version":1,"type":"doc","content":[{"TYPE":"paragraph"}]}`, richtext.CodeInvalidJSON},
		{"uppercase_marks_key", `{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"x","MARKS":[]}]}]}`, richtext.CodeInvalidJSON},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := richtext.ParseAndValidate([]byte(tc.raw), richtext.LimitsDescription)
			var ve *richtext.ValidationError
			if !errors.As(err, &ve) || len(ve.Issues) == 0 || ve.Issues[0].Code != tc.code {
				t.Fatalf("input %s: expected code %q, got err=%v", tc.name, tc.code, err)
			}
		})
	}
}

func TestValidateURL(t *testing.T) {
	valid := []struct {
		in   string
		want string
	}{
		{"https://example.com", "https://example.com"},
		{"http://localhost:5173/decks/1?tab=cards#top", "http://localhost:5173/decks/1?tab=cards#top"},
		{"mailto:user@example.com", "mailto:user@example.com"},
		{"/", "/"},
		{"/lexicon/kanji/日", "/lexicon/kanji/日"},
		{"/lexicon/kanji/%E6%97%A5", "/lexicon/kanji/%E6%97%A5"},
		{"/lexicon/kanji/か\u3099", "/lexicon/kanji/が"},
		{"https://example.com:443/ok", "https://example.com:443/ok"},
		{"https://example.com:65535/ok", "https://example.com:65535/ok"},
	}
	for _, tc := range valid {
		got, iss := richtext.ValidateURL(tc.in)
		if iss != nil || got != tc.want {
			t.Fatalf("ValidateURL(%q): got (%q, %+v), want (%q, nil)", tc.in, got, iss, tc.want)
		}
	}

	invalid := []string{
		"",
		"   ",
		"javascript:alert(1)",
		"JAVASCRIPT:alert(1)",
		"data:text/html,<script>",
		"vbscript:msgbox(1)",
		"file:///etc/passwd",
		"//evil.com",
		"/\\evil.com",
		"https://evil.com\\path",
		"https://user:pass@example.com",
		"https://",
		"mailto:",
		"relative/no-slash",
		"https://example.com/has space",
		"https://example.com/\tfoo",
		"https://example.com/\u202efoo",
		"https://example.com/\uFEFFfoo",
		"https://example.com:0/bad",
		"https://example.com:65536/bad",
		"https://example.com:99999/bad",
		"mailto://evil.com",
		"mailto:#frag",
		"/" + strings.Repeat("a", richtext.MaxURLLen),
		string([]byte{0xff, 0xfe}),
	}
	for _, raw := range invalid {
		got, iss := richtext.ValidateURL(raw)
		if iss == nil || iss.Code != richtext.CodeInvalidURL || got != "" {
			t.Fatalf("ValidateURL(%q): expected invalid_url, got (%q, %+v)", raw, got, iss)
		}
	}
}

func TestFromPlainTextAndStoredLegacy(t *testing.T) {
	doc, err := richtext.FromPlainText("  \r\n\t \n  ", richtext.LimitsDescription)
	if err != nil || doc != nil {
		t.Fatalf("expected nil, nil for blank plain text, got (%v, %v)", doc, err)
	}

	doc, err = richtext.FromPlainText("  line1\r\nline2\r\rか\u3099\t漢  ", richtext.LimitsDescription)
	if err != nil {
		t.Fatalf("FromPlainText failed: %v", err)
	}
	if got := richtext.PlainText(doc); got != "line1\nline2\n\nが 漢" {
		t.Fatalf("unexpected PlainText: %q", got)
	}
	if got := richtext.VisibleRuneCount(doc); got != utf8.RuneCountInString("line1\nline2\n\nが 漢") {
		t.Fatalf("unexpected rune count: %d", got)
	}

	// Too long emits richtext.too_long with {"max": limits.MaxVisibleRunes}.
	_, err = richtext.FromPlainText(strings.Repeat("あ", richtext.LimitsDescription.MaxVisibleRunes+1), richtext.LimitsDescription)
	var ve *richtext.ValidationError
	if !errors.As(err, &ve) || ve.Issues[0].Code != richtext.CodeTooLong || ve.Issues[0].Params["max"] != richtext.LimitsDescription.MaxVisibleRunes {
		t.Fatalf("expected too_long with max param, got %v", err)
	}

	// Disallowed control char rejected.
	if _, err := richtext.FromPlainText("bad\u0007text", richtext.LimitsDescription); err == nil {
		t.Fatal("expected error for BEL control char")
	}

	// ParseStored & ParseStoredLegacy.
	if d, err := richtext.ParseStored(""); err != nil || d != nil {
		t.Fatalf("ParseStored empty: got (%v, %v)", d, err)
	}
	if d, err := richtext.ParseStoredLegacy(""); err != nil || d != nil {
		t.Fatalf("ParseStoredLegacy empty: got (%v, %v)", d, err)
	}

	canonical := doc.MarshalCanonical()
	roundTripped, err := richtext.ParseStored(canonical)
	if err != nil {
		t.Fatalf("ParseStored canonical failed: %v", err)
	}
	if roundTripped.MarshalCanonical() != canonical {
		t.Fatalf("round-trip mismatch:\ngot:  %s\nwant: %s", roundTripped.MarshalCanonical(), canonical)
	}

	legacyPlain, err := richtext.ParseStoredLegacy("legacy line 1\nlegacy line 2")
	if err != nil {
		t.Fatalf("ParseStoredLegacy plain failed: %v", err)
	}
	if got := richtext.PlainText(legacyPlain); got != "legacy line 1\nlegacy line 2" {
		t.Fatalf("unexpected legacy plain text: %q", got)
	}
	if got := richtext.PlainTextFromStored(canonical); got != "line1\nline2\n\nが 漢" {
		t.Fatalf("unexpected PlainTextFromStored JSON: %q", got)
	}
	if got := richtext.PlainTextFromStored("legacy note"); got != "legacy note" {
		t.Fatalf("unexpected PlainTextFromStored legacy: %q", got)
	}
	if got := richtext.PlainTextFromStored("{broken json"); got != "" {
		t.Fatalf("expected empty string for broken JSON in PlainTextFromStored, got %q", got)
	}
}

func TestValidateDocAndMarshalNil(t *testing.T) {
	var nilDoc *richtext.Document
	if nilDoc.MarshalCanonical() != "" {
		t.Fatal("expected empty string for nil MarshalCanonical")
	}
	if got, err := richtext.ValidateDoc(nil, richtext.LimitsDescription); err != nil || got != nil {
		t.Fatalf("expected nil, nil for ValidateDoc(nil), got (%v, %v)", got, err)
	}

	// Non-canonical Go struct with unsorted marks and default attrs.
	in := &richtext.Document{
		Version: richtext.Version,
		Type:    "doc",
		Content: []richtext.Node{
			{
				Type:  richtext.NodeOrderedList,
				Attrs: map[string]any{"start": 1},
				Content: []richtext.Node{
					{
						Type: richtext.NodeListItem,
						Content: []richtext.Node{
							{
								Type: richtext.NodeParagraph,
								Content: []richtext.Node{
									{
										Type: richtext.NodeText,
										Text: "hi",
										Marks: []richtext.Mark{
											{Type: richtext.MarkLink, Attrs: map[string]any{"href": "/ok"}},
											{Type: richtext.MarkBold},
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}
	out, err := richtext.ValidateDoc(in, richtext.LimitsDescription)
	if err != nil {
		t.Fatalf("ValidateDoc failed: %v", err)
	}
	want := `{"version":1,"type":"doc","content":[{"type":"orderedList","content":[{"type":"listItem","content":[{"type":"paragraph","content":[{"type":"text","text":"hi","marks":[{"type":"bold"},{"type":"link","attrs":{"href":"/ok"}}]}]}]}]}]}`
	if got := out.MarshalCanonical(); got != want {
		t.Fatalf("canonical mismatch:\ngot:  %s\nwant: %s", got, want)
	}
}

func TestTooLongParam(t *testing.T) {
	raw := `{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"` + strings.Repeat("a", 2001) + `"}]}]}`
	_, err := richtext.ParseAndValidate([]byte(raw), richtext.LimitsDescription)
	var ve *richtext.ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("expected *ValidationError, got %v", err)
	}
	if ve.Issues[0].Code != richtext.CodeTooLong {
		t.Fatalf("expected %q, got %q", richtext.CodeTooLong, ve.Issues[0].Code)
	}
	if ve.Issues[0].Params["max"] != richtext.LimitsDescription.MaxVisibleRunes {
		t.Fatalf("expected max=%d, got %+v", richtext.LimitsDescription.MaxVisibleRunes, ve.Issues[0].Params)
	}
}

func TestCanonicalByteCeilingSelfEnforced(t *testing.T) {
	// Newline-heavy plain text stays under raw byte and rune limits but expands
	// past LimitsDescription.MaxBytes (32768) once wrapped into paragraph nodes.
	expandedPlain := strings.Repeat("a\n\n", 666)
	_, err := richtext.FromPlainText(expandedPlain, richtext.LimitsDescription)
	var ve *richtext.ValidationError
	if !errors.As(err, &ve) || len(ve.Issues) == 0 || ve.Issues[0].Code != richtext.CodePayloadTooLarge {
		t.Fatalf("FromPlainText newline expansion: expected %s, got %v", richtext.CodePayloadTooLarge, err)
	}

	// NFC-expanding runes (U+0F73: 3 bytes UTF-8 -> U+0F71 U+0F72: 6 bytes UTF-8)
	// can push ParseAndValidate canonical output past a tight MaxBytes ceiling.
	tight := richtext.Limits{
		MaxBytes:            160,
		MaxVisibleRunes:     200,
		MaxDepth:            16,
		MaxNodes:            100,
		MaxURLLen:           2048,
		MaxOrderedListStart: 9999,
		MaxCodeLanguageLen:  32,
		MaxColSpan:          10,
		MaxRowSpan:          10,
	}
	raw := `{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"` + strings.Repeat("\u0F73", 20) + `"}]}]}`
	if len(raw) > tight.MaxBytes {
		t.Fatalf("test setup error: raw len %d exceeds tight MaxBytes %d", len(raw), tight.MaxBytes)
	}
	_, err = richtext.ParseAndValidate([]byte(raw), tight)
	if !errors.As(err, &ve) || len(ve.Issues) == 0 || ve.Issues[0].Code != richtext.CodePayloadTooLarge {
		t.Fatalf("ParseAndValidate NFC expansion: expected %s, got %v", richtext.CodePayloadTooLarge, err)
	}
}

func TestTermHighlightValidationAndCanonicalOrder(t *testing.T) {
	validRaw := `{"version":1,"type":"doc","content":[{"type":"paragraph","content":[` +
		`{"type":"text","text":"Tree","marks":[{"type":"termHighlight","attrs":{"kind":"radical"}}]},` +
		`{"type":"text","text":" "},` +
		`{"type":"text","text":"Forest","marks":[{"type":"termHighlight","attrs":{"kind":"kanji"}},{"type":"bold"}]},` +
		`{"type":"text","text":" "},` +
		`{"type":"text","text":"woods","marks":[{"type":"termHighlight","attrs":{"kind":"vocab"}},{"type":"link","attrs":{"href":"/lexicon/vocab/1"}}]},` +
		`{"type":"text","text":" "},` +
		`{"type":"text","text":"mori","marks":[{"type":"termHighlight","attrs":{"kind":"reading"}}]}` +
		`]}]}`

	doc, err := richtext.ParseAndValidate([]byte(validRaw), richtext.LimitsMnemonic)
	if err != nil {
		t.Fatalf("expected valid termHighlight doc, got err: %v", err)
	}
	wantCanonical := `{"version":1,"type":"doc","content":[{"type":"paragraph","content":[` +
		`{"type":"text","text":"Tree","marks":[{"type":"termHighlight","attrs":{"kind":"radical"}}]},` +
		`{"type":"text","text":" "},` +
		`{"type":"text","text":"Forest","marks":[{"type":"bold"},{"type":"termHighlight","attrs":{"kind":"kanji"}}]},` +
		`{"type":"text","text":" "},` +
		`{"type":"text","text":"woods","marks":[{"type":"link","attrs":{"href":"/lexicon/vocab/1"}},{"type":"termHighlight","attrs":{"kind":"vocab"}}]},` +
		`{"type":"text","text":" "},` +
		`{"type":"text","text":"mori","marks":[{"type":"termHighlight","attrs":{"kind":"reading"}}]}` +
		`]}]}`
	if got := doc.MarshalCanonical(); got != wantCanonical {
		t.Fatalf("canonical mismatch:\ngot:  %s\nwant: %s", got, wantCanonical)
	}
	if got := richtext.PlainText(doc); got != "Tree Forest woods mori" {
		t.Fatalf("unexpected plain text: %q", got)
	}

	invalidCases := []struct {
		name string
		raw  string
		code string
	}{
		{
			name: "missing_attrs",
			raw:  `{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"x","marks":[{"type":"termHighlight"}]}]}]}`,
			code: richtext.CodeInvalidAttrs,
		},
		{
			name: "unknown_kind",
			raw:  `{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"x","marks":[{"type":"termHighlight","attrs":{"kind":"script"}}]}]}]}`,
			code: richtext.CodeInvalidAttrs,
		},
		{
			name: "uppercase_kind",
			raw:  `{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"x","marks":[{"type":"termHighlight","attrs":{"kind":"Radical"}}]}]}]}`,
			code: richtext.CodeInvalidAttrs,
		},
		{
			name: "empty_kind",
			raw:  `{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"x","marks":[{"type":"termHighlight","attrs":{"kind":""}}]}]}]}`,
			code: richtext.CodeInvalidAttrs,
		},
		{
			name: "non_string_kind",
			raw:  `{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"x","marks":[{"type":"termHighlight","attrs":{"kind":1}}]}]}]}`,
			code: richtext.CodeInvalidAttrs,
		},
		{
			name: "extra_style_attr",
			raw:  `{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"x","marks":[{"type":"termHighlight","attrs":{"kind":"radical","style":"color:red"}}]}]}]}`,
			code: richtext.CodeInvalidAttrs,
		},
		{
			name: "duplicate_term_highlight",
			raw:  `{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"x","marks":[{"type":"termHighlight","attrs":{"kind":"radical"}},{"type":"termHighlight","attrs":{"kind":"kanji"}}]}]}]}`,
			code: richtext.CodeInvalidStructure,
		},
		{
			name: "inside_code_block",
			raw:  `{"version":1,"type":"doc","content":[{"type":"codeBlock","content":[{"type":"text","text":"x","marks":[{"type":"termHighlight","attrs":{"kind":"reading"}}]}]}]}`,
			code: richtext.CodeUnsupportedMark,
		},
	}

	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := richtext.ParseAndValidate([]byte(tc.raw), richtext.LimitsDescription)
			var ve *richtext.ValidationError
			if !errors.As(err, &ve) || len(ve.Issues) == 0 {
				t.Fatalf("expected *ValidationError with %s, got %v", tc.code, err)
			}
			if ve.Issues[0].Code != tc.code {
				t.Fatalf("expected %s, got %s", tc.code, ve.Issues[0].Code)
			}
		})
	}
}

func TestRubyValidationAndPlainText(t *testing.T) {
	maxBase := strings.Repeat("漢", richtext.MaxRubyBaseRunes)
	maxRT := strings.Repeat("あ", richtext.MaxRubyTextRunes)
	validRaw := `{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"ruby","attrs":{"base":"` + maxBase + `","rt":"` + maxRT + `"}}]}]}`
	doc, err := richtext.ParseAndValidate([]byte(validRaw), richtext.LimitsDescription)
	if err != nil {
		t.Fatalf("expected max-length ruby valid, got %v", err)
	}
	if got := richtext.PlainText(doc); got != maxBase+"("+maxRT+")" {
		t.Fatalf("unexpected ruby plaintext length: %d", len(got))
	}

	invalidCases := []struct {
		name string
		raw  string
		code string
	}{
		{"missing_attrs", `{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"ruby"}]}]}`, richtext.CodeInvalidAttrs},
		{"missing_rt", `{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"ruby","attrs":{"base":"漢"}}]}]}`, richtext.CodeInvalidAttrs},
		{"extra_attr", `{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"ruby","attrs":{"base":"漢","rt":"かん","style":"color:red"}}]}]}`, richtext.CodeInvalidAttrs},
		{"empty_rt", `{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"ruby","attrs":{"base":"漢","rt":"  "}}]}]}`, richtext.CodeInvalidAttrs},
		{"non_string_base", `{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"ruby","attrs":{"base":1,"rt":"かん"}}]}]}`, richtext.CodeInvalidAttrs},
		{"base_too_long", `{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"ruby","attrs":{"base":"` + maxBase + `字","rt":"かん"}}]}]}`, richtext.CodeInvalidAttrs},
		{"rt_too_long", `{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"ruby","attrs":{"base":"漢","rt":"` + maxRT + `い"}}]}]}`, richtext.CodeInvalidAttrs},
		{"newline_in_base", `{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"ruby","attrs":{"base":"漢\n字","rt":"かんじ"}}]}]}`, richtext.CodeControlCharDisallowed},
		{"code_mark_on_ruby", `{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"ruby","attrs":{"base":"漢","rt":"かん"},"marks":[{"type":"code"}]}]}]}`, richtext.CodeUnsupportedMark},
		{"ruby_with_text_field", `{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"ruby","attrs":{"base":"漢","rt":"かん"},"text":"x"}]}]}`, richtext.CodeInvalidStructure},
		{"ruby_with_children", `{"version":1,"type":"doc","content":[{"type":"paragraph","content":[{"type":"ruby","attrs":{"base":"漢","rt":"かん"},"content":[{"type":"text","text":"x"}]}]}]}`, richtext.CodeInvalidStructure},
		{"ruby_inside_code_block", `{"version":1,"type":"doc","content":[{"type":"codeBlock","content":[{"type":"ruby","attrs":{"base":"漢","rt":"かん"}}]}]}`, richtext.CodeInvalidStructure},
	}

	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := richtext.ParseAndValidate([]byte(tc.raw), richtext.LimitsDescription)
			var ve *richtext.ValidationError
			if !errors.As(err, &ve) || len(ve.Issues) == 0 {
				t.Fatalf("expected *ValidationError with %s, got %v", tc.code, err)
			}
			if ve.Issues[0].Code != tc.code {
				t.Fatalf("expected %s, got %s", tc.code, ve.Issues[0].Code)
			}
		})
	}
}

func TestCalloutValidationAndPlainText(t *testing.T) {
	maxTitle := strings.Repeat("注", richtext.MaxCalloutTitleRunes)
	validRaw := `{"version":1,"type":"doc","content":[{"type":"callout","attrs":{"tone":"warning","title":" ` + maxTitle + ` "},"content":[{"type":"paragraph","content":[{"type":"text","text":"Be careful."}]}]}]}`
	doc, err := richtext.ParseAndValidate([]byte(validRaw), richtext.LimitsNote)
	if err != nil {
		t.Fatalf("expected max-title callout valid, got %v", err)
	}
	if got := richtext.PlainText(doc); got != maxTitle+"\n\nBe careful." {
		t.Fatalf("unexpected callout plaintext: %q", got)
	}

	invalidCases := []struct {
		name string
		raw  string
		code string
	}{
		{"missing_attrs", `{"version":1,"type":"doc","content":[{"type":"callout","content":[{"type":"paragraph","content":[{"type":"text","text":"x"}]}]}]}`, richtext.CodeInvalidAttrs},
		{"unknown_tone", `{"version":1,"type":"doc","content":[{"type":"callout","attrs":{"tone":"info"},"content":[{"type":"paragraph","content":[{"type":"text","text":"x"}]}]}]}`, richtext.CodeInvalidAttrs},
		{"extra_attr", `{"version":1,"type":"doc","content":[{"type":"callout","attrs":{"tone":"note","style":"color:red"},"content":[{"type":"paragraph","content":[{"type":"text","text":"x"}]}]}]}`, richtext.CodeInvalidAttrs},
		{"non_string_title", `{"version":1,"type":"doc","content":[{"type":"callout","attrs":{"tone":"note","title":123},"content":[{"type":"paragraph","content":[{"type":"text","text":"x"}]}]}]}`, richtext.CodeInvalidAttrs},
		{"title_too_long", `{"version":1,"type":"doc","content":[{"type":"callout","attrs":{"tone":"note","title":"` + maxTitle + `x"},"content":[{"type":"paragraph","content":[{"type":"text","text":"x"}]}]}]}`, richtext.CodeInvalidAttrs},
		{"newline_in_title", `{"version":1,"type":"doc","content":[{"type":"callout","attrs":{"tone":"note","title":"a\nb"},"content":[{"type":"paragraph","content":[{"type":"text","text":"x"}]}]}]}`, richtext.CodeControlCharDisallowed},
		{"empty_callout", `{"version":1,"type":"doc","content":[{"type":"callout","attrs":{"tone":"note"}}]}`, richtext.CodeInvalidStructure},
		{"nested_callout", `{"version":1,"type":"doc","content":[{"type":"callout","attrs":{"tone":"note"},"content":[{"type":"callout","attrs":{"tone":"tip"},"content":[{"type":"paragraph","content":[{"type":"text","text":"x"}]}]}]}]}`, richtext.CodeInvalidStructure},
		{"blockquote_in_callout", `{"version":1,"type":"doc","content":[{"type":"callout","attrs":{"tone":"note"},"content":[{"type":"blockquote","content":[{"type":"paragraph","content":[{"type":"text","text":"x"}]}]}]}]}`, richtext.CodeInvalidStructure},
		{"table_in_callout", `{"version":1,"type":"doc","content":[{"type":"callout","attrs":{"tone":"note"},"content":[{"type":"table","content":[{"type":"tableRow","content":[{"type":"tableCell","content":[{"type":"paragraph","content":[{"type":"text","text":"x"}]}]}]}]}]}]}`, richtext.CodeInvalidStructure},
		{"callout_in_table_cell", `{"version":1,"type":"doc","content":[{"type":"table","content":[{"type":"tableRow","content":[{"type":"tableCell","content":[{"type":"callout","attrs":{"tone":"note"},"content":[{"type":"paragraph","content":[{"type":"text","text":"x"}]}]}]}]}]}]}`, richtext.CodeInvalidStructure},
		{"nested_callout_via_list", `{"version":1,"type":"doc","content":[{"type":"callout","attrs":{"tone":"note"},"content":[{"type":"bulletList","content":[{"type":"listItem","content":[{"type":"callout","attrs":{"tone":"tip"},"content":[{"type":"paragraph","content":[{"type":"text","text":"x"}]}]}]}]}]}]}`, richtext.CodeInvalidStructure},
		{"table_in_callout_via_list", `{"version":1,"type":"doc","content":[{"type":"callout","attrs":{"tone":"note"},"content":[{"type":"bulletList","content":[{"type":"listItem","content":[{"type":"table","content":[{"type":"tableRow","content":[{"type":"tableCell","content":[{"type":"paragraph","content":[{"type":"text","text":"x"}]}]}]}]}]}]}]}]}`, richtext.CodeInvalidStructure},
		{"callout_in_table_via_blockquote", `{"version":1,"type":"doc","content":[{"type":"table","content":[{"type":"tableRow","content":[{"type":"tableCell","content":[{"type":"blockquote","content":[{"type":"callout","attrs":{"tone":"note"},"content":[{"type":"paragraph","content":[{"type":"text","text":"x"}]}]}]}]}]}]}]}`, richtext.CodeInvalidStructure},
	}

	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := richtext.ParseAndValidate([]byte(tc.raw), richtext.LimitsNote)
			var ve *richtext.ValidationError
			if !errors.As(err, &ve) || len(ve.Issues) == 0 {
				t.Fatalf("expected *ValidationError with %s, got %v", tc.code, err)
			}
			if ve.Issues[0].Code != tc.code {
				t.Fatalf("expected %s, got %s", tc.code, ve.Issues[0].Code)
			}
		})
	}
}
