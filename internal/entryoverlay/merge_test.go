package entryoverlay

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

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
		MeaningMnemonic: "Base meaning mnemonic",
		ReadingMnemonic: "Base reading mnemonic",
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
			MeaningMnemonic: "  Line 1\r\nLine 2  ",
			ReadingMnemonic: "  Read it  ",
			Note:            "  Study note  ",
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
		if got.MeaningMnemonic != "Line 1\nLine 2" || got.ReadingMnemonic != "Read it" || got.Note != "Study note" {
			t.Fatalf("texts = (%q, %q, %q)", got.MeaningMnemonic, got.ReadingMnemonic, got.Note)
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
			ReadingMnemonic:      "bad",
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
			Note:           strings.Repeat("x", MaxNoteRunes+1),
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
			"overlay.note.too_long",
		} {
			if !slices.Contains(codes, want) {
				t.Fatalf("expected code %q in %v", want, codes)
			}
		}
	})
}

func TestResolve(t *testing.T) {
	kanji := sampleKanjiCanonical()

	t.Run("base only", func(t *testing.T) {
		res := Resolve(kanji, nil, nil, DefaultLearnerOverlayPolicy(), true)
		if len(res.Readings) != 5 || len(res.HiddenCanonicalReadings) != 0 {
			t.Fatalf("readings = (%d, hidden=%d), want (5, 0)", len(res.Readings), len(res.HiddenCanonicalReadings))
		}
		if res.Readings[0].Source != SourceBase {
			t.Fatalf("reading source = %q, want base", res.Readings[0].Source)
		}
		if len(res.Meanings) != 3 || len(res.HiddenCanonicalMeanings) != 0 {
			t.Fatalf("meanings = (%d, hidden=%d), want (3, 0)", len(res.Meanings), len(res.HiddenCanonicalMeanings))
		}
		if res.MeaningMnemonic != "Base meaning mnemonic" || res.MeaningMnemonicSource != SourceBase {
			t.Fatalf("meaning mnemonic = (%q, %q)", res.MeaningMnemonic, res.MeaningMnemonicSource)
		}
		if len(res.LockedCategories) != 0 {
			t.Fatalf("LockedCategories = %v, want empty", res.LockedCategories)
		}
	})

	t.Run("selected_only deck + user layering with peek attribution", func(t *testing.T) {
		deck := &ContentOverlay{
			ReadingSelectionMode: SelectionSelectedOnly,
			ReadingRules: []ReadingKey{
				{ReadingType: ReadingTypeOn, Reading: "ショク"},
				{ReadingType: ReadingTypeKun, Reading: "た", Okurigana: "べる"},
			},
			CustomReadings: []CustomReading{
				{ReadingType: ReadingTypeKun, Reading: "た", Okurigana: "べます", IsPrimary: true, SortOrder: 0},
			},
			MeaningSelectionMode: SelectionSelectedOnly,
			MeaningRules: []MeaningRule{
				{Locale: "en", MeaningNorm: "eat"},
			},
			Synonyms:        []string{"Consume"},
			MeaningMnemonic: "Deck meaning mnemonic",
			ReadingMnemonic: "Deck reading mnemonic",
			Note:            "Deck note",
		}
		user := &ContentOverlay{
			ReadingSelectionMode: SelectionAllExceptHidden,
			ReadingRules: []ReadingKey{
				{ReadingType: ReadingTypeOn, Reading: "ショク"},
			},
			CustomReadings: []CustomReading{
				{ReadingType: ReadingTypeKun, Reading: "め", Okurigana: "しあがる", SortOrder: 0},
			},
			Synonyms:        []string{"consume", "Dine"},
			MeaningMnemonic: "User meaning mnemonic",
			Note:            "Personal note",
		}

		res := Resolve(kanji, deck, user, DefaultLearnerOverlayPolicy(), true)

		// Active readings: canonical た.べる (base) + deck た.べます (collection) + user め.しあがる (user)
		if len(res.Readings) != 3 {
			t.Fatalf("len(Readings) = %d, got %+v", len(res.Readings), res.Readings)
		}
		if res.Readings[0].Reading != "た" || res.Readings[0].Okurigana != "べる" || res.Readings[0].Source != SourceBase {
			t.Fatalf("Readings[0] = %+v", res.Readings[0])
		}
		if res.Readings[1].Okurigana != "べます" || res.Readings[1].Source != SourceCollection {
			t.Fatalf("Readings[1] = %+v", res.Readings[1])
		}
		if res.Readings[2].Okurigana != "しあがる" || res.Readings[2].Source != SourceUser {
			t.Fatalf("Readings[2] = %+v", res.Readings[2])
		}
		if len(res.HiddenCanonicalReadings) != 4 {
			t.Fatalf("len(HiddenCanonicalReadings) = %d, want 4", len(res.HiddenCanonicalReadings))
		}

		// Meanings: base "Eat" + user-deduped "consume" + user "Dine"
		if len(res.Meanings) != 3 {
			t.Fatalf("len(Meanings) = %d, got %+v", len(res.Meanings), res.Meanings)
		}
		if res.Meanings[0].Meaning != "Eat" || res.Meanings[0].Source != SourceBase {
			t.Fatalf("Meanings[0] = %+v", res.Meanings[0])
		}
		if res.Meanings[1].Meaning != "consume" || res.Meanings[1].Source != SourceUser {
			t.Fatalf("Meanings[1] = %+v", res.Meanings[1])
		}
		if res.Meanings[2].Meaning != "Dine" || res.Meanings[2].Source != SourceUser {
			t.Fatalf("Meanings[2] = %+v", res.Meanings[2])
		}
		if len(res.HiddenCanonicalMeanings) != 2 {
			t.Fatalf("len(HiddenCanonicalMeanings) = %d, want 2", len(res.HiddenCanonicalMeanings))
		}

		// Mnemonic attribution + 1-click peek for overridden deck mnemonic.
		if res.MeaningMnemonic != "User meaning mnemonic" || res.MeaningMnemonicSource != SourceUser {
			t.Fatalf("MeaningMnemonic = (%q, %q)", res.MeaningMnemonic, res.MeaningMnemonicSource)
		}
		if res.CourseMeaningMnemonic != "Deck meaning mnemonic" {
			t.Fatalf("CourseMeaningMnemonic = %q, want Deck meaning mnemonic", res.CourseMeaningMnemonic)
		}
		if res.ReadingMnemonic != "Deck reading mnemonic" || res.ReadingMnemonicSource != SourceCollection {
			t.Fatalf("ReadingMnemonic = (%q, %q)", res.ReadingMnemonic, res.ReadingMnemonicSource)
		}
		if res.DeckNote != "Deck note" || res.PersonalNote != "Personal note" {
			t.Fatalf("Notes = (%q, %q)", res.DeckNote, res.PersonalNote)
		}
	})

	t.Run("policy clamping", func(t *testing.T) {
		deck := &ContentOverlay{
			MeaningMnemonic: "Deck meaning",
			ReadingMnemonic: "Deck reading",
			Note:            "Deck note",
		}
		user := &ContentOverlay{
			ReadingSelectionMode: SelectionSelectedOnly,
			ReadingRules:         []ReadingKey{{ReadingType: ReadingTypeOn, Reading: "ショク"}},
			CustomReadings:       []CustomReading{{ReadingType: ReadingTypeKun, Reading: "た", Okurigana: "べます"}},
			MeaningRules:         []MeaningRule{{Locale: "en", MeaningNorm: "food"}},
			Synonyms:             []string{"User syn"},
			MeaningMnemonic:      "User meaning",
			ReadingMnemonic:      "User reading",
			Note:                 "User note",
		}

		// Master switch off clamps everything.
		clampedAll := Resolve(kanji, deck, user, LearnerOverlayPolicy{
			AllowOverlays:  false,
			AllowReadings:  true,
			AllowMeanings:  true,
			AllowMnemonics: true,
		}, true)
		if !slices.Equal(clampedAll.LockedCategories, []OverlayCategory{CategoryReadings, CategoryMeanings, CategoryMnemonics}) {
			t.Fatalf("LockedCategories = %v", clampedAll.LockedCategories)
		}
		if len(clampedAll.Readings) != 5 || len(clampedAll.Meanings) != 3 {
			t.Fatalf("expected uncustomized readings/meanings when clamped, got (%d, %d)", len(clampedAll.Readings), len(clampedAll.Meanings))
		}
		if clampedAll.MeaningMnemonicSource != SourceCollection || clampedAll.ReadingMnemonicSource != SourceCollection {
			t.Fatalf("expected deck mnemonics when clamped, got (%q, %q)", clampedAll.MeaningMnemonicSource, clampedAll.ReadingMnemonicSource)
		}
		if clampedAll.PersonalNote != "" || clampedAll.DeckNote != "Deck note" {
			t.Fatalf("notes when clamped = (%q, %q)", clampedAll.DeckNote, clampedAll.PersonalNote)
		}

		// Per-category clamp: only AllowMeanings = true.
		partial := Resolve(kanji, deck, user, LearnerOverlayPolicy{
			AllowOverlays:  true,
			AllowReadings:  false,
			AllowMeanings:  true,
			AllowMnemonics: false,
		}, true)
		if !slices.Equal(partial.LockedCategories, []OverlayCategory{CategoryReadings, CategoryMnemonics}) {
			t.Fatalf("partial LockedCategories = %v", partial.LockedCategories)
		}
		if len(partial.Readings) != 5 {
			t.Fatalf("expected user readings clamped, got %d readings", len(partial.Readings))
		}
		// Meanings allowed -> "Food" hidden, "User syn" added.
		if len(partial.HiddenCanonicalMeanings) != 1 || len(partial.Meanings) != 3 {
			t.Fatalf("expected user meanings applied, got active=%d hidden=%d", len(partial.Meanings), len(partial.HiddenCanonicalMeanings))
		}
		if partial.MeaningMnemonicSource != SourceCollection || partial.PersonalNote != "User note" {
			t.Fatalf("expected clamped mnemonics but preserved personal note, got (%q, %q)", partial.MeaningMnemonicSource, partial.PersonalNote)
		}
	})

	t.Run("applyPersonal false skips user layer", func(t *testing.T) {
		deck := &ContentOverlay{MeaningMnemonic: "Deck meaning"}
		user := &ContentOverlay{
			Synonyms:        []string{"Ignored"},
			MeaningMnemonic: "User meaning",
			Note:            "Ignored note",
		}
		res := Resolve(kanji, deck, user, LearnerOverlayPolicy{
			AllowOverlays:  true,
			AllowReadings:  false,
			AllowMeanings:  true,
			AllowMnemonics: true,
		}, false)
		if res.MeaningMnemonic != "Deck meaning" || res.MeaningMnemonicSource != SourceCollection {
			t.Fatalf("MeaningMnemonic = (%q, %q)", res.MeaningMnemonic, res.MeaningMnemonicSource)
		}
		if res.PersonalNote != "" || len(res.Meanings) != 3 {
			t.Fatalf("expected personal overlay skipped, got note=%q meanings=%d", res.PersonalNote, len(res.Meanings))
		}
		if !slices.Equal(res.LockedCategories, []OverlayCategory{CategoryReadings}) {
			t.Fatalf("LockedCategories = %v, want [readings]", res.LockedCategories)
		}
	})

	t.Run("user selected_only strictly narrows deck layer and cannot resurrect hidden items", func(t *testing.T) {
		deck := &ContentOverlay{
			ReadingSelectionMode: SelectionAllExceptHidden,
			ReadingRules: []ReadingKey{
				{ReadingType: ReadingTypeOn, Reading: "ジキ"},
				{ReadingType: ReadingTypeNanori, Reading: "ぐい"},
			},
			MeaningSelectionMode: SelectionSelectedOnly,
			MeaningRules: []MeaningRule{
				{Locale: "en", MeaningNorm: "eat"},
				{Locale: "en", MeaningNorm: "food"},
			},
		}
		user := &ContentOverlay{
			ReadingSelectionMode: SelectionSelectedOnly,
			ReadingRules: []ReadingKey{
				{ReadingType: ReadingTypeOn, Reading: "ショク"},
				// Hidden by deck; must remain hidden even though user lists it in selected_only.
				{ReadingType: ReadingTypeOn, Reading: "ジキ"},
			},
			MeaningSelectionMode: SelectionSelectedOnly,
			MeaningRules: []MeaningRule{
				{Locale: "en", MeaningNorm: "eat"},
				// Excluded by deck's selected_only; must remain hidden.
				{Locale: "de", MeaningNorm: "essen"},
			},
		}

		res := Resolve(kanji, deck, user, DefaultLearnerOverlayPolicy(), true)
		if len(res.Readings) != 1 || res.Readings[0].Reading != "ショク" {
			t.Fatalf("expected only ショク visible (ジキ must stay hidden), got %+v", res.Readings)
		}
		if len(res.HiddenCanonicalReadings) != 4 {
			t.Fatalf("expected 4 hidden readings, got %d", len(res.HiddenCanonicalReadings))
		}
		if len(res.Meanings) != 1 || res.Meanings[0].Meaning != "Eat" {
			t.Fatalf("expected only Eat visible (de:essen must stay hidden), got %+v", res.Meanings)
		}
		if len(res.HiddenCanonicalMeanings) != 2 {
			t.Fatalf("expected 2 hidden meanings, got %d", len(res.HiddenCanonicalMeanings))
		}
	})
}

func TestNormalizeAndValidateRejectsBidiFormatRunes(t *testing.T) {
	kanji := sampleKanjiCanonical()
	bidiCases := []struct {
		name string
		in   ContentOverlay
		want string
	}{
		{
			name: "synonym RLO",
			in:   ContentOverlay{Synonyms: []string{"safe\u202Eevil"}},
			want: "synonyms[0]",
		},
		{
			name: "meaningMnemonic LRI",
			in:   ContentOverlay{MeaningMnemonic: "hello\u2066world"},
			want: "meaningMnemonic",
		},
		{
			name: "readingMnemonic ALM",
			in:   ContentOverlay{ReadingMnemonic: "hello\u061Cworld"},
			want: "readingMnemonic",
		},
		{
			name: "note LRM",
			in:   ContentOverlay{Note: "hello\u200Eworld"},
			want: "note",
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
				if iss.Field == tc.want && iss.Code == "overlay.text.control_characters" {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("expected field=%q code=overlay.text.control_characters, got %+v", tc.want, ve.Issues)
			}
		})
	}
}
