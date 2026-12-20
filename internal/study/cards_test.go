package study

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
)

func TestKanjiMeaningBuilder(t *testing.T) {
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
			MeaningMnemonic:       "A roof over good food.",
			MeaningMnemonicLocale: "en",
			MeaningMnemonicSource: entryoverlay.SourceBase,
			DeckNote:              "Watch out for compound reading.",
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
	if p.DeckNote != "Watch out for compound reading." || p.SourceCollectionTitle != "Chapter 1" {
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
			ReadingMnemonic:       "Bright as the sun.",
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
