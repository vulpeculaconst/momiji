package entryoverlay

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/vulpeculaconst/momiji/pkg/richtext"
)

func testDoc(s string) *richtext.Document {
	doc, err := richtext.FromPlainText(s, richtext.LimitsNote)
	if err != nil {
		panic(err)
	}
	return doc
}

func rawTextDoc(s string) *richtext.Document {
	return &richtext.Document{
		Version: richtext.Version,
		Type:    "doc",
		Content: []richtext.Node{{
			Type:    richtext.NodeParagraph,
			Content: []richtext.Node{{Type: richtext.NodeText, Text: s}},
		}},
	}
}

func sampleKanjiCanonical() CanonicalEntry {
	return CanonicalEntry{
		Kind: EntryKindKanji,
		Readings: []CanonicalReading{
			{ReadingType: ReadingTypeOn, Reading: "ショク", IsPrimary: true, IsJoyo: true, SortOrder: 0},
			{ReadingType: ReadingTypeOn, Reading: "ジキ", IsPrimary: false, IsJoyo: true, SortOrder: 1},
			{ReadingType: ReadingTypeKun, Reading: "た", Okurigana: "べる", IsPrimary: true, IsJoyo: true, SortOrder: 0},
			{ReadingType: ReadingTypeKun, Reading: "く", Okurigana: "う", IsPrimary: false, IsJoyo: true, SortOrder: 1},
			{ReadingType: ReadingTypeNanori, Reading: "ぐい", IsPrimary: false, IsJoyo: false, SortOrder: 0},
		},
		Meanings: []CanonicalMeaning{
			{Locale: "en", Meaning: "Eat", IsPrimary: true, SortOrder: 0},
			{Locale: "en", Meaning: "Food", IsPrimary: false, SortOrder: 1},
			{Locale: "de", Meaning: "essen", IsPrimary: true, SortOrder: 0},
		},
		MeaningMnemonics: map[string]*richtext.Document{
			"en": testDoc("Base meaning mnemonic"),
		},
		ReadingMnemonics: map[string]*richtext.Document{
			"en": testDoc("Base reading mnemonic"),
		},
	}
}

func TestParseDotReading(t *testing.T) {
	t.Run("valid inputs and NFC normalization", func(t *testing.T) {
		tests := []struct {
			input     string
			wantRead  string
			wantOkuri string
		}{
			{input: "た.べます", wantRead: "た", wantOkuri: "べます"},
			{input: "  た．べます  ", wantRead: "た", wantOkuri: "べます"},
			{input: "ショク", wantRead: "ショク", wantOkuri: ""},
			{input: "ラーメン", wantRead: "ラーメン", wantOkuri: ""},
			// NFD dakuten decomposed ("た\u3099" + "へ\u3099ます") -> NFC ("だ", "べます")
			{input: "た\u3099.へ\u3099ます", wantRead: "だ", wantOkuri: "べます"},
		}
		for _, tc := range tests {
			gotRead, gotOkuri, err := ParseDotReading(tc.input)
			if err != nil {
				t.Fatalf("ParseDotReading(%q) unexpected error: %v", tc.input, err)
			}
			if gotRead != tc.wantRead || gotOkuri != tc.wantOkuri {
				t.Fatalf("ParseDotReading(%q) = (%q, %q), want (%q, %q)", tc.input, gotRead, gotOkuri, tc.wantRead, tc.wantOkuri)
			}
		}
	})

	t.Run("invalid inputs", func(t *testing.T) {
		tests := []struct {
			input   string
			wantErr error
		}{
			{input: "", wantErr: ErrReadingEmpty},
			{input: "   ", wantErr: ErrReadingEmpty},
			{input: ".べます", wantErr: ErrReadingEmpty},
			{input: "た.", wantErr: ErrReadingInvalidDot},
			{input: "た.べ.ます", wantErr: ErrReadingInvalidDot},
			{input: "tabemasu", wantErr: ErrReadingInvalidScript},
			{input: "食.べます", wantErr: ErrReadingInvalidScript},
			{input: "た.べ ます", wantErr: ErrReadingInvalidScript},
			{input: "\xff", wantErr: ErrReadingInvalidScript},
			{input: strings.Repeat("あ", MaxReadingRunes+1), wantErr: ErrReadingTooLong},
			{input: "た." + strings.Repeat("あ", MaxOkuriganaRunes+1), wantErr: ErrOkuriganaTooLong},
		}
		for _, tc := range tests {
			_, _, err := ParseDotReading(tc.input)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("ParseDotReading(%q) err = %v, want %v", tc.input, err, tc.wantErr)
			}
		}
	})
}

func TestNormalizeAndValidate(t *testing.T) {
	kanji := sampleKanjiCanonical()

	t.Run("normalizes defaults, deduplicates, and sorts", func(t *testing.T) {
		in := ContentOverlay{
			ReadingRules: []ReadingKey{
				{ReadingType: ReadingTypeKun, Reading: " く ", Okurigana: " う "},
				{ReadingType: ReadingTypeOn, Reading: "ジキ"},
				{ReadingType: ReadingTypeOn, Reading: "ジキ"},
			},
			CustomReadings: []CustomReading{
				{ReadingType: ReadingTypeKun, Reading: "た\u3099", Okurigana: "べます", SortOrder: 1},
				{ReadingType: ReadingTypeKun, Reading: "た", Okurigana: "べます", IsPrimary: true, SortOrder: 0},
			},
			MeaningRules: []MeaningRule{
				{Locale: "en", MeaningNorm: " Food "},
				{Locale: "de", MeaningNorm: "ESSEN"},
				{Locale: "de", MeaningNorm: "essen"},
			},
			Synonyms:        []string{" Meal ", "meal", "Dine"},
			MeaningMnemonic: testDoc("  Line 1\r\nLine 2  "),
			ReadingMnemonic: testDoc("  Read it  "),
			Note:            testDoc("  Study note  "),
		}

		got, err := NormalizeAndValidate(in, kanji)
		if err != nil {
			t.Fatalf("NormalizeAndValidate unexpected error: %v", err)
		}
		if got.ReadingSelectionMode != SelectionAllExceptHidden || got.MeaningSelectionMode != SelectionAllExceptHidden {
			t.Fatalf("selection modes = (%q, %q), want all_except_hidden", got.ReadingSelectionMode, got.MeaningSelectionMode)
		}
		if len(got.ReadingRules) != 2 || got.ReadingRules[0].ReadingType != ReadingTypeKun || got.ReadingRules[1].ReadingType != ReadingTypeOn {
			t.Fatalf("ReadingRules = %+v", got.ReadingRules)
		}
		if len(got.CustomReadings) != 2 || got.CustomReadings[0].Reading != "た" || got.CustomReadings[1].Reading != "だ" {
			t.Fatalf("CustomReadings = %+v", got.CustomReadings)
		}
		if len(got.MeaningRules) != 2 || got.MeaningRules[0] != (MeaningRule{Locale: "de", MeaningNorm: "essen"}) || got.MeaningRules[1] != (MeaningRule{Locale: "en", MeaningNorm: "food"}) {
			t.Fatalf("MeaningRules = %+v", got.MeaningRules)
		}
		if !slices.Equal(got.Synonyms, []string{"Meal", "Dine"}) {
			t.Fatalf("Synonyms = %v, want [Meal Dine]", got.Synonyms)
		}
		if richtext.PlainText(got.MeaningMnemonic) != "Line 1\nLine 2" || richtext.PlainText(got.ReadingMnemonic) != "Read it" || richtext.PlainText(got.Note) != "Study note" {
			t.Fatalf("texts = (%q, %q, %q)", richtext.PlainText(got.MeaningMnemonic), richtext.PlainText(got.ReadingMnemonic), richtext.PlainText(got.Note))
		}
	})

	t.Run("rejects radical reading fields", func(t *testing.T) {
		rad := CanonicalEntry{
			Kind: EntryKindRadical,
			Meanings: []CanonicalMeaning{
				{Locale: "en", Meaning: "Water", IsPrimary: true},
			},
		}
		_, err := NormalizeAndValidate(ContentOverlay{
			ReadingSelectionMode: SelectionSelectedOnly,
			ReadingMnemonic:      testDoc("bad"),
			CustomReadings:       []CustomReading{{ReadingType: ReadingTypeKun, Reading: "みず"}},
		}, rad)
		var ve *ValidationError
		if !errors.As(err, &ve) {
			t.Fatalf("expected *ValidationError, got %v", err)
		}
		codes := make([]string, 0, len(ve.Issues))
		for _, iss := range ve.Issues {
			codes = append(codes, iss.Code)
		}
		for _, want := range []string{
			"overlay.reading_mnemonic.kanji_only",
			"overlay.reading_selection_mode.kanji_only",
			"overlay.custom_readings.kanji_only",
		} {
			if !slices.Contains(codes, want) {
				t.Fatalf("expected code %q in %v", want, codes)
			}
		}
	})

	t.Run("rejects unknown canonical rules and exceeded caps", func(t *testing.T) {
		syns := make([]string, MaxSynonyms+1)
		for i := range syns {
			syns[i] = strings.Repeat("a", 1+i%10) + string(rune('a'+i))
		}
		customs := make([]CustomReading, MaxCustomReadings+1)
		for i := range customs {
			customs[i] = CustomReading{
				ReadingType: ReadingTypeKun,
				Reading:     "あ" + strings.Repeat("い", i+1),
				SortOrder:   i,
			}
		}

		_, err := NormalizeAndValidate(ContentOverlay{
			ReadingRules:   []ReadingKey{{ReadingType: ReadingTypeOn, Reading: "ミョウ"}},
			MeaningRules:   []MeaningRule{{Locale: "en", MeaningNorm: "nonexistent"}},
			CustomReadings: customs,
			Synonyms:       syns,
			Note:           rawTextDoc(strings.Repeat("x", MaxNoteRunes+1)),
		}, kanji)
		var ve *ValidationError
		if !errors.As(err, &ve) {
			t.Fatalf("expected *ValidationError, got %v", err)
		}
		codes := make([]string, 0, len(ve.Issues))
		for _, iss := range ve.Issues {
			codes = append(codes, iss.Code)
		}
		for _, want := range []string{
			"overlay.reading_rule.not_found",
			"overlay.meaning_rule.not_found",
			"overlay.custom_readings.too_many",
			"overlay.synonyms.too_many",
			richtext.CodeTooLong,
		} {
			if !slices.Contains(codes, want) {
				t.Fatalf("expected code %q in %v", want, codes)
			}
		}
	})
}

func TestResolveDeck_ReadingsAndNanori(t *testing.T) {
	kanji := sampleKanjiCanonical()

	t.Run("base only excludes nanori by default", func(t *testing.T) {
		res := ResolveDeck(kanji, nil, "en", "en", []string{"en"})
		if len(res.Readings) != 4 || len(res.HiddenCanonicalReadings) != 1 {
			t.Fatalf("readings = (%d, hidden=%d), want (4, 1)", len(res.Readings), len(res.HiddenCanonicalReadings))
		}
		if res.HiddenCanonicalReadings[0].ReadingType != ReadingTypeNanori || res.HiddenCanonicalReadings[0].Reading != "ぐい" {
			t.Fatalf("hidden canonical reading = %+v, want nanori ぐい", res.HiddenCanonicalReadings)
		}
	})

	t.Run("deck opt-in nanori and custom reading matching hidden canonical", func(t *testing.T) {
		deck := &DeckOverlay{
			ReadingSelectionMode: SelectionAllExceptHidden,
			ReadingRules: []ReadingKey{
				{ReadingType: ReadingTypeKun, Reading: "く", Okurigana: "う"},
				{ReadingType: ReadingTypeNanori, Reading: "ぐい"},
			},
			CustomReadings: []CustomReading{
				{ReadingType: ReadingTypeKun, Reading: "く", Okurigana: "う", IsPrimary: true, SortOrder: 0},
			},
		}
		res := ResolveDeck(kanji, deck, "en", "en", []string{"en"})
		if len(res.HiddenCanonicalReadings) != 0 {
			t.Fatalf("expected 0 hidden canonical readings when re-added via custom, got %+v", res.HiddenCanonicalReadings)
		}
		if len(res.Readings) != 5 {
			t.Fatalf("expected 5 readings, got %+v", res.Readings)
		}
		foundCustom := false
		for _, r := range res.Readings {
			if r.Reading == "く" && r.Okurigana == "う" && r.Source == SourceCollection {
				foundCustom = true
			}
		}
		if !foundCustom {
			t.Fatalf("expected custom reading to carry SourceCollection, got %+v", res.Readings)
		}
	})
}

func TestNormalizeAndValidateRejectsBidiFormatRunes(t *testing.T) {
	kanji := sampleKanjiCanonical()
	bidiCases := []struct {
		name string
		in   ContentOverlay
		want string
		code string
	}{
		{
			name: "synonym RLO",
			in:   ContentOverlay{Synonyms: []string{"safe\u202Eevil"}},
			want: "synonyms[0]",
			code: "overlay.text.control_characters",
		},
		{
			name: "meaningMnemonic LRI",
			in:   ContentOverlay{MeaningMnemonic: rawTextDoc("hello\u2066world")},
			want: "meaningMnemonic",
			code: richtext.CodeControlCharDisallowed,
		},
		{
			name: "readingMnemonic ALM",
			in:   ContentOverlay{ReadingMnemonic: rawTextDoc("hello\u061Cworld")},
			want: "readingMnemonic",
			code: richtext.CodeControlCharDisallowed,
		},
		{
			name: "note RLO",
			in:   ContentOverlay{Note: rawTextDoc("hello\u202Eworld")},
			want: "note",
			code: richtext.CodeControlCharDisallowed,
		},
	}

	for _, tc := range bidiCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NormalizeAndValidate(tc.in, kanji)
			var ve *ValidationError
			if !errors.As(err, &ve) {
				t.Fatalf("expected *ValidationError, got %v", err)
			}
			found := false
			for _, iss := range ve.Issues {
				if iss.Field == tc.want && iss.Code == tc.code {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("expected field=%q code=%q, got %+v", tc.want, tc.code, ve.Issues)
			}
		})
	}
}
