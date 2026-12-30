package study

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
	"github.com/vulpeculaconst/momiji/pkg/richtext"
)

func testDoc(t *testing.T, s string) *richtext.Document {
	t.Helper()
	if s == "" {
		return nil
	}
	doc, err := richtext.FromPlainText(s, richtext.LimitsNote)
	if err != nil {
		t.Fatalf("richtext.FromPlainText(%q): %v", s, err)
	}
	return doc
}

func docText(d *richtext.Document) string {
	return richtext.PlainText(d)
}

func TestKanjiMeaningBuilder(t *testing.T) {
	t.Parallel()
	jlpt := 5
	grade := 1
	colID := int64(42)
	char := "口"
	pos := "hen"
	subject := SubjectContext{
		EntryID:                  1,
		EntryPublicID:            "kan_eat00000001",
		EntryKind:                entryoverlay.EntryKindKanji,
		Character:                "食",
		StrokeCount:              9,
		JLPTLevel:                &jlpt,
		JoyoGrade:                &grade,
		SourceCollectionID:       &colID,
		SourceCollectionPublicID: "col_ch100000001",
		SourceCollectionTitle:    "Chapter 1",
		Effective: entryoverlay.EffectiveDeckResult{
			ActiveLocale:          "de",
			ResolvedMeaningLocale: "en",
			Meanings: []entryoverlay.EffectiveMeaning{
				{Locale: "en", Meaning: "eat", IsPrimary: true, Source: entryoverlay.SourceBase},
				{Locale: "en", Meaning: "consume", IsPrimary: false, Source: entryoverlay.SourceCollection},
			},
			MeaningMnemonic:       testDoc(t, "A roof over good food."),
			MeaningMnemonicLocale: "en",
			MeaningMnemonicSource: entryoverlay.SourceBase,
			DeckNote:              testDoc(t, "Watch out for compound reading."),
		},
		Components: []CardComponentRef{
			{ComponentID: "rad_mouth000001", Kind: entryoverlay.EntryKindRadical, Character: &char, DisplayName: "Mouth", Role: "phonetic", Position: &pos, SortOrder: 0},
		},
	}

	b := KanjiMeaningBuilder{}
	cards := b.Build(subject)
	if len(cards) != 1 {
		t.Fatalf("len(cards) = %d, want 1", len(cards))
	}
	c := cards[0]
	if c.CardType != CardKanjiMeaning || c.FacetKey != "meaning" || c.PayloadVersion != PayloadVersionV1 {
		t.Fatalf("unexpected card envelope: %+v", c)
	}
	p, ok := c.Payload.(KanjiMeaningPayload)
	if !ok {
		t.Fatalf("unexpected payload type %T", c.Payload)
	}
	if p.ActiveLocale != "de" || p.ResolvedMeaningLocale != "en" || p.MeaningMnemonicLocale != "en" {
		t.Fatalf("locale provenance mismatch: %+v", p)
	}
	if len(p.Meanings) != 2 || p.Meanings[0].Text != "eat" || p.Meanings[1].Source != entryoverlay.SourceCollection {
		t.Fatalf("unexpected meanings: %+v", p.Meanings)
	}
	if len(p.Components) != 1 || p.Components[0].Role != "phonetic" {
		t.Fatalf("expected phonetic component preserved, got %+v", p.Components)
	}
	if docText(p.DeckNote) != "Watch out for compound reading." || p.SourceCollectionTitle != "Chapter 1" {
		t.Fatalf("missing deck context fields: %+v", p)
	}

	// Radical entry skipped.
	radSubject := subject
	radSubject.EntryKind = entryoverlay.EntryKindRadical
	if got := b.Build(radSubject); len(got) != 0 {
		t.Fatalf("expected 0 cards for radical, got %d", len(got))
	}

	// Empty meanings (e.g. selected_only overlay hiding all) skipped.
	emptySubject := subject
	emptySubject.Effective.Meanings = nil
	if got := b.Build(emptySubject); len(got) != 0 {
		t.Fatalf("expected 0 cards for empty meanings, got %d", len(got))
	}
}

func TestKanjiReadingBuilderGroupingAndOrder(t *testing.T) {
	t.Parallel()
	subject := SubjectContext{
		EntryID:                  2,
		EntryPublicID:            "kan_sun00000001",
		EntryKind:                entryoverlay.EntryKindKanji,
		Character:                "日",
		SourceCollectionPublicID: "col_ch100000001",
		SourceCollectionTitle:    "Chapter 1",
		Effective: entryoverlay.EffectiveDeckResult{
			ActiveLocale: "en",
			Meanings: []entryoverlay.EffectiveMeaning{
				{Locale: "en", Meaning: "sun", IsPrimary: true, Source: entryoverlay.SourceBase},
				{Locale: "en", Meaning: "day", IsPrimary: false, Source: entryoverlay.SourceBase},
			},
			Readings: []entryoverlay.EffectiveReading{
				{ReadingType: entryoverlay.ReadingTypeNanori, Reading: "あき", Okurigana: "", Source: entryoverlay.SourceBase},
				{ReadingType: entryoverlay.ReadingTypeKun, Reading: "ひ", Okurigana: "", IsPrimary: true, Source: entryoverlay.SourceBase},
				{ReadingType: entryoverlay.ReadingTypeOn, Reading: "ニチ", Okurigana: "", IsPrimary: true, Source: entryoverlay.SourceBase},
				{ReadingType: entryoverlay.ReadingTypeKun, Reading: "か", Okurigana: "る", IsPrimary: false, Source: entryoverlay.SourceCollection},
			},
			ReadingMnemonic:       testDoc(t, "Bright as the sun."),
			ReadingMnemonicLocale: "en",
			ReadingMnemonicSource: entryoverlay.SourceCollection,
		},
		Components: []CardComponentRef{
			{ComponentID: "kan_phon0000001", Kind: entryoverlay.EntryKindKanji, DisplayName: "Sun", Role: "phonetic", SortOrder: 0},
		},
	}

	cards := (KanjiReadingBuilder{}).Build(subject)
	if len(cards) != 3 {
		t.Fatalf("len(cards) = %d, want 3 (on, kun, nanori)", len(cards))
	}
	wantFacets := []string{"reading:on", "reading:kun", "reading:nanori"}
	for i, want := range wantFacets {
		if cards[i].FacetKey != want {
			t.Fatalf("cards[%d].FacetKey = %q, want %q", i, cards[i].FacetKey, want)
		}
	}

	kunPayload := cards[1].Payload.(KanjiReadingPayload)
	if kunPayload.ReadingType != entryoverlay.ReadingTypeKun {
		t.Fatalf("kunPayload.ReadingType = %q, want kun", kunPayload.ReadingType)
	}
	if len(kunPayload.Readings) != 2 || kunPayload.Readings[1].Reading != "か" || kunPayload.Readings[1].Okurigana != "る" {
		t.Fatalf("expected split reading + okurigana, got %+v", kunPayload.Readings)
	}
	if len(kunPayload.Meanings) != 2 || kunPayload.Meanings[0] != "sun" {
		t.Fatalf("expected brief active meanings on reading back, got %+v", kunPayload.Meanings)
	}
	if len(kunPayload.Components) != 1 || kunPayload.Components[0].Role != "phonetic" {
		t.Fatalf("expected phonetic component on reading back, got %+v", kunPayload.Components)
	}

	// DefaultBuilderRegistry emits meaning + active reading cards deterministically.
	reg := DefaultBuilderRegistry()
	all := reg.BuildForSubject(subject, nil)
	if len(all) != 4 {
		t.Fatalf("BuildForSubject(all) = %d, want 4", len(all))
	}
	onlyMeaning := reg.BuildForSubject(subject, []CardType{CardKanjiMeaning})
	if len(onlyMeaning) != 1 || onlyMeaning[0].CardType != CardKanjiMeaning {
		t.Fatalf("BuildForSubject(only meaning) = %+v", onlyMeaning)
	}
}

func TestDecodeCardPayloadStrictVersionAndType(t *testing.T) {
	t.Parallel()
	raw, err := json.Marshal(KanjiMeaningPayload{Character: "木", ActiveLocale: "en", ResolvedMeaningLocale: "en"})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	decoded, err := DecodeCardPayload(CardKanjiMeaning, PayloadVersionV1, raw)
	if err != nil {
		t.Fatalf("DecodeCardPayload: %v", err)
	}
	p := decoded.(KanjiMeaningPayload)
	if p.Meanings == nil || p.Components == nil {
		t.Fatalf("expected non-nil empty slices, got %+v", p)
	}
	if _, err := DecodeCardPayload(CardKanjiMeaning, 99, raw); !errors.Is(err, ErrIncompatibleCardPayload) {
		t.Fatalf("expected ErrIncompatibleCardPayload for unknown version, got %v", err)
	}
	if _, err := DecodeCardPayload(CardType("unknown"), PayloadVersionV1, raw); !errors.Is(err, ErrIncompatibleCardPayload) {
		t.Fatalf("expected ErrIncompatibleCardPayload for unknown type, got %v", err)
	}
}

func TestCardBuildersDeduplicateMeanings(t *testing.T) {
	t.Parallel()
	meanings := []entryoverlay.EffectiveMeaning{
		{Locale: "en", Meaning: "life", IsPrimary: true, Source: entryoverlay.SourceBase},
		{Locale: "en", Meaning: "genuine", IsPrimary: false, Source: entryoverlay.SourceBase},
		{Locale: "en", Meaning: "birth", IsPrimary: false, Source: entryoverlay.SourceBase},
		{Locale: "en", Meaning: "genuine", IsPrimary: false, Source: entryoverlay.SourceCollection},
		{Locale: "en", Meaning: "  Genuine  ", IsPrimary: false, Source: entryoverlay.SourceCollection},
		{Locale: "en", Meaning: "to  eat", IsPrimary: false, Source: entryoverlay.SourceBase},
		{Locale: "en", Meaning: "to eat", IsPrimary: false, Source: entryoverlay.SourceCollection},
		{Locale: "en", Meaning: "café", IsPrimary: false, Source: entryoverlay.SourceBase},
		{Locale: "en", Meaning: "cafe\u0301", IsPrimary: false, Source: entryoverlay.SourceCollection},
		{Locale: "en", Meaning: "   ", IsPrimary: false, Source: entryoverlay.SourceCollection},
	}
	wantTexts := []string{"life", "genuine", "birth", "to  eat", "café"}
	assertTexts := func(name string, got []string) {
		t.Helper()
		if len(got) != len(wantTexts) {
			t.Fatalf("%s meanings = %q, want %q", name, got, wantTexts)
		}
		for i := range wantTexts {
			if got[i] != wantTexts[i] {
				t.Fatalf("%s meanings[%d] = %q, want %q", name, i, got[i], wantTexts[i])
			}
		}
	}
	assertItems := func(name string, got []MeaningItem) {
		t.Helper()
		texts := make([]string, len(got))
		for i, item := range got {
			texts[i] = item.Text
		}
		assertTexts(name, texts)
		if !got[0].IsPrimary || got[0].Source != entryoverlay.SourceBase {
			t.Fatalf("%s primary meaning metadata lost: %+v", name, got[0])
		}
		if got[1].Source != entryoverlay.SourceBase {
			t.Fatalf("%s expected canonical source preserved on duplicate, got %+v", name, got[1])
		}
	}

	radCards := (RadicalNamingBuilder{}).Build(SubjectContext{
		EntryID:       1,
		EntryPublicID: "rad_life0000001",
		EntryKind:     entryoverlay.EntryKindRadical,
		Character:     "生",
		Effective:     entryoverlay.EffectiveDeckResult{ActiveLocale: "en", Meanings: meanings},
	})
	if len(radCards) != 1 {
		t.Fatalf("radical_naming cards = %d, want 1", len(radCards))
	}
	assertItems("radical_naming", radCards[0].Payload.(RadicalNamingPayload).Meanings)

	kanjiSubject := SubjectContext{
		EntryID:       2,
		EntryPublicID: "kan_life0000001",
		EntryKind:     entryoverlay.EntryKindKanji,
		Character:     "生",
		StrokeCount:   5,
		StrokePaths:   []string{"M10 10 L20 20"},
		Effective: entryoverlay.EffectiveDeckResult{
			ActiveLocale: "en",
			Meanings:     meanings,
			Readings:     []entryoverlay.EffectiveReading{{ReadingType: entryoverlay.ReadingTypeOn, Reading: "セイ", IsPrimary: true, Source: entryoverlay.SourceBase}},
		},
	}
	kmCards := (KanjiMeaningBuilder{}).Build(kanjiSubject)
	if len(kmCards) != 1 {
		t.Fatalf("kanji_meaning cards = %d, want 1", len(kmCards))
	}
	assertItems("kanji_meaning", kmCards[0].Payload.(KanjiMeaningPayload).Meanings)

	krCards := (KanjiReadingBuilder{}).Build(kanjiSubject)
	if len(krCards) != 1 {
		t.Fatalf("kanji_reading cards = %d, want 1", len(krCards))
	}
	assertTexts("kanji_reading", krCards[0].Payload.(KanjiReadingPayload).Meanings)

	kwCards := (KanjiWritingBuilder{}).Build(kanjiSubject)
	if len(kwCards) != 1 {
		t.Fatalf("kanji_writing cards = %d, want 1", len(kwCards))
	}
	assertTexts("kanji_writing", kwCards[0].Payload.(KanjiWritingPayload).Meanings)

	vocabSubject := SubjectContext{
		EntryID:       3,
		EntryPublicID: "voc_life0000001",
		EntryKind:     entryoverlay.EntryKindVocab,
		DisplayForm:   "生",
		Effective: entryoverlay.EffectiveDeckResult{
			ActiveLocale: "en",
			Meanings:     meanings,
			Readings:     []entryoverlay.EffectiveReading{{ReadingType: entryoverlay.ReadingTypeVocab, Reading: "なま", IsPrimary: true, Source: entryoverlay.SourceBase}},
		},
	}
	vmCards := (VocabMeaningBuilder{}).Build(vocabSubject)
	if len(vmCards) != 1 {
		t.Fatalf("vocab_meaning cards = %d, want 1", len(vmCards))
	}
	assertItems("vocab_meaning", vmCards[0].Payload.(VocabMeaningPayload).Meanings)

	vrCards := (VocabReadingBuilder{}).Build(vocabSubject)
	if len(vrCards) != 1 {
		t.Fatalf("vocab_reading cards = %d, want 1", len(vrCards))
	}
	assertTexts("vocab_reading", vrCards[0].Payload.(VocabReadingPayload).Meanings)

	// Whitespace-only meanings must not emit empty meaning/naming cards.
	blank := []entryoverlay.EffectiveMeaning{{Locale: "en", Meaning: "   ", IsPrimary: true, Source: entryoverlay.SourceBase}}
	if got := (RadicalNamingBuilder{}).Build(SubjectContext{
		EntryKind: entryoverlay.EntryKindRadical,
		Character: "生",
		Effective: entryoverlay.EffectiveDeckResult{Meanings: blank},
	}); len(got) != 0 {
		t.Fatalf("expected 0 radical_naming cards for blank meanings, got %d", len(got))
	}
	if got := (KanjiMeaningBuilder{}).Build(SubjectContext{
		EntryKind: entryoverlay.EntryKindKanji,
		Character: "生",
		Effective: entryoverlay.EffectiveDeckResult{Meanings: blank},
	}); len(got) != 0 {
		t.Fatalf("expected 0 kanji_meaning cards for blank meanings, got %d", len(got))
	}
	if got := (VocabMeaningBuilder{}).Build(SubjectContext{
		EntryKind:   entryoverlay.EntryKindVocab,
		DisplayForm: "生",
		Effective:   entryoverlay.EffectiveDeckResult{Meanings: blank},
	}); len(got) != 0 {
		t.Fatalf("expected 0 vocab_meaning cards for blank meanings, got %d", len(got))
	}
}

func TestCodecLegacyPlainTextAndRichDocRoundTrip(t *testing.T) {
	t.Parallel()
	// Pre-migration plain-text snapshot decodes cleanly into RichDoc v1.
	legacyJSON := `{"character":"食","activeLocale":"en","resolvedMeaningLocale":"en","meanings":[{"text":"eat","isPrimary":true,"source":"base"}],"meaningMnemonic":"Legacy plain text mnemonic.","meaningMnemonicLocale":"en","meaningMnemonicSource":"base","deckNote":"Legacy deck note.","components":[],"strokeCount":9}`
	decLegacy, err := DecodeCardPayload(CardKanjiMeaning, PayloadVersionV1, []byte(legacyJSON))
	if err != nil {
		t.Fatalf("DecodeCardPayload(legacy plain text): %v", err)
	}
	legacy := decLegacy.(KanjiMeaningPayload)
	if docText(legacy.MeaningMnemonic) != "Legacy plain text mnemonic." || docText(legacy.DeckNote) != "Legacy deck note." {
		t.Fatalf("unexpected decoded legacy prose: mm=%q note=%q", docText(legacy.MeaningMnemonic), docText(legacy.DeckNote))
	}

	// Re-encoding emits canonical RichDoc v1 JSON objects and decodes back cleanly.
	encoded, err := encodeCardPayload(CardKanjiMeaning, legacy)
	if err != nil {
		t.Fatalf("encodeCardPayload: %v", err)
	}
	var rawMap map[string]json.RawMessage
	if err := json.Unmarshal([]byte(encoded), &rawMap); err != nil {
		t.Fatalf("unmarshal encoded map: %v", err)
	}
	if len(rawMap["meaningMnemonic"]) == 0 || rawMap["meaningMnemonic"][0] != '{' {
		t.Fatalf("expected RichDoc JSON object for meaningMnemonic, got %s", string(rawMap["meaningMnemonic"]))
	}
	if len(rawMap["deckNote"]) == 0 || rawMap["deckNote"][0] != '{' {
		t.Fatalf("expected RichDoc JSON object for deckNote, got %s", string(rawMap["deckNote"]))
	}
	decRich, err := DecodeCardPayload(CardKanjiMeaning, PayloadVersionV1, []byte(encoded))
	if err != nil {
		t.Fatalf("DecodeCardPayload(RichDoc v1): %v", err)
	}
	rich := decRich.(KanjiMeaningPayload)
	if docText(rich.MeaningMnemonic) != "Legacy plain text mnemonic." || docText(rich.DeckNote) != "Legacy deck note." {
		t.Fatalf("unexpected decoded rich prose: mm=%q note=%q", docText(rich.MeaningMnemonic), docText(rich.DeckNote))
	}

	// Stringified RichDoc JSON inside a string field also decodes cleanly.
	stringified := `{"character":"食","activeLocale":"en","resolvedMeaningLocale":"en","meanings":[{"text":"eat","isPrimary":true,"source":"base"}],"meaningMnemonic":"{\"version\":1,\"type\":\"doc\",\"content\":[{\"type\":\"paragraph\",\"content\":[{\"type\":\"text\",\"text\":\"Wrapped\"}]}]}","meaningMnemonicLocale":"en","meaningMnemonicSource":"base","components":[],"strokeCount":9}`
	decStr, err := DecodeCardPayload(CardKanjiMeaning, PayloadVersionV1, []byte(stringified))
	if err != nil {
		t.Fatalf("DecodeCardPayload(stringified RichDoc): %v", err)
	}
	strPayload := decStr.(KanjiMeaningPayload)
	if docText(strPayload.MeaningMnemonic) != "Wrapped" || strPayload.DeckNote != nil {
		t.Fatalf("unexpected stringified RichDoc decode: mm=%q note=%v", docText(strPayload.MeaningMnemonic), strPayload.DeckNote)
	}

	// Pre-migration {-prefixed plain-text snapshot falls back to plain text instead of failing decode.
	braceLegacy := `{"character":"食","activeLocale":"en","resolvedMeaningLocale":"en","meanings":[{"text":"eat","isPrimary":true,"source":"base"}],"meaningMnemonic":"{old template} remember food","meaningMnemonicLocale":"en","meaningMnemonicSource":"base","deckNote":"{\"not\":\"richtext\"}","components":[],"strokeCount":9}`
	decBrace, err := DecodeCardPayload(CardKanjiMeaning, PayloadVersionV1, []byte(braceLegacy))
	if err != nil {
		t.Fatalf("DecodeCardPayload({-prefixed legacy plain text): %v", err)
	}
	bracePayload := decBrace.(KanjiMeaningPayload)
	if docText(bracePayload.MeaningMnemonic) != "{old template} remember food" || docText(bracePayload.DeckNote) != `{"not":"richtext"}` {
		t.Fatalf("unexpected {-prefixed legacy decode: mm=%q note=%q", docText(bracePayload.MeaningMnemonic), docText(bracePayload.DeckNote))
	}

	// Explicit empty string and null decode cleanly to nil.
	emptyAndNull := `{"character":"食","activeLocale":"en","resolvedMeaningLocale":"en","meanings":[{"text":"eat","isPrimary":true,"source":"base"}],"meaningMnemonic":"","meaningMnemonicLocale":"en","meaningMnemonicSource":"base","deckNote":null,"components":[],"strokeCount":9}`
	decEmpty, err := DecodeCardPayload(CardKanjiMeaning, PayloadVersionV1, []byte(emptyAndNull))
	if err != nil {
		t.Fatalf("DecodeCardPayload(empty and null): %v", err)
	}
	emptyPayload := decEmpty.(KanjiMeaningPayload)
	if emptyPayload.MeaningMnemonic != nil || emptyPayload.DeckNote != nil {
		t.Fatalf("expected nil for empty/null prose, got mm=%v note=%v", emptyPayload.MeaningMnemonic, emptyPayload.DeckNote)
	}
}
