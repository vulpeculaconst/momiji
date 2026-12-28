package studycard

import (
	"errors"
	"reflect"
	"testing"

	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
	"github.com/vulpeculaconst/momiji/pkg/richtext"
)

func mustRichDoc(t *testing.T, text string) *richtext.Document {
	t.Helper()
	doc, err := richtext.FromPlainText(text, richtext.LimitsNote)
	if err != nil {
		t.Fatalf("richtext.FromPlainText: %v", err)
	}
	return doc
}

func TestEncodeDecodeCardPayloadRoundTrip(t *testing.T) {
	jlpt := 5
	grade := 1
	kangxi := 72
	pos := "left"
	parent := "kan_parent"
	char := "日"
	slug := "sun"

	mnemonic := mustRichDoc(t, "A bright sun.")
	note := mustRichDoc(t, "Watch stroke order.")

	cases := []struct {
		name     string
		cardType CardType
		payload  any
	}{
		{
			name:     "radical_naming",
			cardType: CardRadicalNaming,
			payload: RadicalNamingPayload{
				Character:             "日",
				Slug:                  "sun",
				JapaneseName:          "ひ",
				StrokeCount:           4,
				KangxiNumber:          &kangxi,
				Positions:             []string{"hen"},
				OriginKanji:           &RadicalOriginKanjiRef{EntryID: "kan_sun", Character: "日", PrimaryMeaning: "day"},
				ActiveLocale:          "en",
				ResolvedMeaningLocale: "en",
				Meanings:              []MeaningItem{{Text: "sun", IsPrimary: true, Source: entryoverlay.SourceBase}},
				MeaningMnemonic:       mnemonic,
				MeaningMnemonicLocale: "en",
				MeaningMnemonicSource: entryoverlay.SourceBase,
				DeckNote:              note,
				SourceCollectionID:    "col_1",
				SourceCollectionTitle: "Deck",
			},
		},
		{
			name:     "kanji_meaning",
			cardType: CardKanjiMeaning,
			payload: KanjiMeaningPayload{
				Character:             "日",
				ActiveLocale:          "en",
				ResolvedMeaningLocale: "en",
				Meanings:              []MeaningItem{{Text: "day", IsPrimary: true, Source: entryoverlay.SourceBase}},
				MeaningMnemonic:       mnemonic,
				MeaningMnemonicLocale: "en",
				MeaningMnemonicSource: entryoverlay.SourceBase,
				DeckNote:              note,
				Components:            []CardComponentRef{{ComponentID: "rad_1", Kind: entryoverlay.EntryKindRadical, Character: &char, Slug: &slug, DisplayName: "sun", Role: "semantic", Position: &pos, SortOrder: 0}},
				StrokeCount:           4,
				JLPTLevel:             &jlpt,
				JoyoGrade:             &grade,
				SourceCollectionID:    "col_1",
				SourceCollectionTitle: "Deck",
			},
		},
		{
			name:     "kanji_reading",
			cardType: CardKanjiReading,
			payload: KanjiReadingPayload{
				Character:             "日",
				ReadingType:           entryoverlay.ReadingTypeOn,
				ActiveLocale:          "en",
				Readings:              []ReadingItem{{Reading: "ニチ", IsPrimary: true, IsJoyo: true, Source: entryoverlay.SourceBase}},
				ReadingMnemonic:       mnemonic,
				ReadingMnemonicLocale: "en",
				ReadingMnemonicSource: entryoverlay.SourceBase,
				Meanings:              []string{"day"},
				DeckNote:              note,
				Components:            []CardComponentRef{},
				SourceCollectionID:    "col_1",
				SourceCollectionTitle: "Deck",
			},
		},
		{
			name:     "kanji_writing",
			cardType: CardKanjiWriting,
			payload: KanjiWritingPayload{
				Character:             "日",
				StrokeCount:           4,
				StrokePaths:           []string{"M0,0 L1,1"},
				ActiveLocale:          "en",
				ResolvedMeaningLocale: "en",
				Meanings:              []string{"day"},
				Readings:              []WritingReadingCue{{ReadingType: entryoverlay.ReadingTypeKun, Reading: "ひ", Okurigana: ""}},
				MeaningMnemonic:       mnemonic,
				MeaningMnemonicLocale: "en",
				MeaningMnemonicSource: entryoverlay.SourceBase,
				DeckNote:              note,
				Components:            []CardComponentRef{},
				JLPTLevel:             &jlpt,
				JoyoGrade:             &grade,
				SourceCollectionID:    "col_1",
				SourceCollectionTitle: "Deck",
			},
		},
		{
			name:     "vocab_meaning",
			cardType: CardVocabMeaning,
			payload: VocabMeaningPayload{
				DisplayForm:           "日本",
				PrimaryReading:        "にほん",
				FuriganaSegments:      []FuriganaSegment{{Text: "日本", Ruby: "にほん"}},
				UsuallyKana:           false,
				ActiveLocale:          "en",
				ResolvedMeaningLocale: "en",
				Meanings:              []MeaningItem{{Text: "Japan", IsPrimary: true, Source: entryoverlay.SourceBase}},
				Senses:                []VocabSenseRef{{SortOrder: 0, POS: []string{"n"}, Glosses: []string{"Japan"}}},
				MeaningMnemonic:       mnemonic,
				MeaningMnemonicLocale: "en",
				MeaningMnemonicSource: entryoverlay.SourceBase,
				DeckNote:              note,
				Kanji:                 []VocabKanjiChipRef{{EntryID: "kan_1", Character: "日", PrimaryMeaning: "day"}},
				ParentKanjiID:         &parent,
				SourceCollectionID:    "col_1",
				SourceCollectionTitle: "Deck",
			},
		},
		{
			name:     "vocab_reading",
			cardType: CardVocabReading,
			payload: VocabReadingPayload{
				DisplayForm:           "日本",
				PrimaryReading:        "にほん",
				FuriganaSegments:      []FuriganaSegment{{Text: "日本", Ruby: "にほん"}},
				ActiveLocale:          "en",
				Readings:              []ReadingItem{{Reading: "にほん", IsPrimary: true, Source: entryoverlay.SourceBase}},
				ReadingMnemonic:       mnemonic,
				ReadingMnemonicLocale: "en",
				ReadingMnemonicSource: entryoverlay.SourceBase,
				Meanings:              []string{"Japan"},
				Senses:                []VocabSenseRef{{SortOrder: 0, POS: []string{"n"}, Glosses: []string{"Japan"}}},
				DeckNote:              note,
				Kanji:                 []VocabKanjiChipRef{{EntryID: "kan_1", Character: "日", PrimaryMeaning: "day"}},
				ParentKanjiID:         &parent,
				SourceCollectionID:    "col_1",
				SourceCollectionTitle: "Deck",
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			encoded, err := EncodeCardPayload(tc.cardType, tc.payload)
			if err != nil {
				t.Fatalf("EncodeCardPayload: %v", err)
			}
			decoded, err := DecodeCardPayload(tc.cardType, PayloadVersionV1, []byte(encoded))
			if err != nil {
				t.Fatalf("DecodeCardPayload: %v", err)
			}
			if !reflect.DeepEqual(decoded, tc.payload) {
				t.Fatalf("round-trip mismatch:\ngot:  %#v\nwant: %#v", decoded, tc.payload)
			}
		})
	}
}

func TestDecodeCardPayloadRejectsLegacyPlainTextRichDoc(t *testing.T) {
	raw := []byte(`{"character":"日","activeLocale":"en","resolvedMeaningLocale":"en","meanings":[],"meaningMnemonic":"plain legacy text","meaningMnemonicLocale":"en","meaningMnemonicSource":"base","components":[],"strokeCount":4}`)
	_, err := DecodeCardPayload(CardKanjiMeaning, PayloadVersionV1, raw)
	if !errors.Is(err, ErrIncompatibleCardPayload) {
		t.Fatalf("err = %v, want wrapping ErrIncompatibleCardPayload", err)
	}
}

func TestDecodeCardPayloadRejectsUnsupportedVersionAndType(t *testing.T) {
	if _, err := DecodeCardPayload(CardKanjiMeaning, 99, []byte(`{}`)); !errors.Is(err, ErrIncompatibleCardPayload) {
		t.Fatalf("version error = %v, want ErrIncompatibleCardPayload", err)
	}
	if _, err := DecodeCardPayload(CardType("unknown"), PayloadVersionV1, []byte(`{}`)); !errors.Is(err, ErrUnsupportedCardType) {
		t.Fatalf("type error = %v, want ErrUnsupportedCardType", err)
	}
	if _, err := EncodeCardPayload(CardType("unknown"), nil); !errors.Is(err, ErrUnsupportedCardType) {
		t.Fatalf("encode type error = %v, want ErrUnsupportedCardType", err)
	}
}

func TestDecodeCardPayloadRejectsUnknownFieldsAndTrailingJSON(t *testing.T) {
	unknown := []byte(`{"character":"日","activeLocale":"en","resolvedMeaningLocale":"en","meanings":[],"meaningMnemonic":null,"meaningMnemonicLocale":"en","meaningMnemonicSource":"base","components":[],"strokeCount":4,"unexpected":true}`)
	if _, err := DecodeCardPayload(CardKanjiMeaning, PayloadVersionV1, unknown); !errors.Is(err, ErrIncompatibleCardPayload) {
		t.Fatalf("unknown field error = %v, want ErrIncompatibleCardPayload", err)
	}
	trailing := []byte(`{"character":"日","activeLocale":"en","resolvedMeaningLocale":"en","meanings":[],"meaningMnemonic":null,"meaningMnemonicLocale":"en","meaningMnemonicSource":"base","components":[],"strokeCount":4}{"extra":1}`)
	if _, err := DecodeCardPayload(CardKanjiMeaning, PayloadVersionV1, trailing); !errors.Is(err, ErrIncompatibleCardPayload) {
		t.Fatalf("trailing JSON error = %v, want ErrIncompatibleCardPayload", err)
	}
}
