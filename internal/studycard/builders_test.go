package studycard

import (
	"testing"

	"github.com/vulpeculaconst/momiji/internal/entryoverlay"
)

func TestDefaultBuilderRegistryFacetKeys(t *testing.T) {
	reg := DefaultBuilderRegistry()
	if len(DefaultCardTypes) != 6 {
		t.Fatalf("len(DefaultCardTypes) = %d, want 6", len(DefaultCardTypes))
	}

	radCards := reg.BuildForSubject(SubjectContext{
		EntryID:       1,
		EntryPublicID: "rad_0001",
		EntryKind:     entryoverlay.EntryKindRadical,
		Character:     "日",
		Slug:          "sun",
		Effective: entryoverlay.EffectiveDeckResult{
			ActiveLocale:          "en",
			ResolvedMeaningLocale: "en",
			Meanings:              []entryoverlay.EffectiveMeaning{{Meaning: "sun", IsPrimary: true, Source: entryoverlay.SourceBase}},
		},
	}, DefaultCardTypes)
	if len(radCards) != 1 || radCards[0].CardType != CardRadicalNaming || radCards[0].FacetKey != "name" {
		t.Fatalf("unexpected radical cards: %+v", radCards)
	}

	kanjiCards := reg.BuildForSubject(SubjectContext{
		EntryID:       2,
		EntryPublicID: "kan_0001",
		EntryKind:     entryoverlay.EntryKindKanji,
		Character:     "日",
		StrokeCount:   4,
		StrokePaths:   []string{"M0,0 L1,1"},
		Effective: entryoverlay.EffectiveDeckResult{
			ActiveLocale:          "en",
			ResolvedMeaningLocale: "en",
			Meanings:              []entryoverlay.EffectiveMeaning{{Meaning: "day", IsPrimary: true, Source: entryoverlay.SourceBase}},
			Readings: []entryoverlay.EffectiveReading{
				{ReadingType: entryoverlay.ReadingTypeOn, Reading: "ニチ", IsPrimary: true, Source: entryoverlay.SourceBase},
				{ReadingType: entryoverlay.ReadingTypeKun, Reading: "ひ", IsPrimary: true, Source: entryoverlay.SourceBase},
				{ReadingType: entryoverlay.ReadingTypeNanori, Reading: "あき", Source: entryoverlay.SourceBase},
			},
		},
	}, DefaultCardTypes)
	wantKanjiFacets := []string{"meaning", "reading:on", "reading:kun", "reading:nanori", "writing"}
	if len(kanjiCards) != len(wantKanjiFacets) {
		t.Fatalf("len(kanjiCards) = %d, want %d", len(kanjiCards), len(wantKanjiFacets))
	}
	for i, want := range wantKanjiFacets {
		if kanjiCards[i].FacetKey != want {
			t.Fatalf("kanjiCards[%d].FacetKey = %q, want %q", i, kanjiCards[i].FacetKey, want)
		}
	}

	vocabCards := reg.BuildForSubject(SubjectContext{
		EntryID:        3,
		EntryPublicID:  "voc_0001",
		EntryKind:      entryoverlay.EntryKindVocab,
		DisplayForm:    "日本",
		PrimaryReading: "にほん",
		Effective: entryoverlay.EffectiveDeckResult{
			ActiveLocale:          "en",
			ResolvedMeaningLocale: "en",
			Meanings:              []entryoverlay.EffectiveMeaning{{Meaning: "Japan", IsPrimary: true, Source: entryoverlay.SourceBase}},
			Readings:              []entryoverlay.EffectiveReading{{ReadingType: entryoverlay.ReadingTypeVocab, Reading: "にほん", IsPrimary: true, Source: entryoverlay.SourceBase}},
		},
	}, DefaultCardTypes)
	if len(vocabCards) != 2 || vocabCards[0].FacetKey != "meaning" || vocabCards[1].FacetKey != "reading:vocab" {
		t.Fatalf("unexpected vocab cards: %+v", vocabCards)
	}
}
