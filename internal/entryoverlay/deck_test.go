package entryoverlay

import (
	"errors"
	"fmt"
	"testing"

	"github.com/vulpeculaconst/momiji/pkg/richtext"
)

func sampleCanonicalKanji() CanonicalEntry {
	return CanonicalEntry{
		Kind: EntryKindKanji,
		Readings: []CanonicalReading{
			{ReadingType: ReadingTypeOn, Reading: "ショク", IsPrimary: true, IsJoyo: true, SortOrder: 0},
			{ReadingType: ReadingTypeKun, Reading: "た", Okurigana: "べる", IsPrimary: true, IsJoyo: true, SortOrder: 0},
			{ReadingType: ReadingTypeNanori, Reading: "ぐい", IsPrimary: false, IsJoyo: false, SortOrder: 0},
		},
		Meanings: []CanonicalMeaning{
			{Locale: "en", Meaning: "eat", IsPrimary: true, SortOrder: 0},
			{Locale: "en", Meaning: "food", IsPrimary: false, SortOrder: 1},
			{Locale: "de", Meaning: "essen", IsPrimary: true, SortOrder: 0},
			{Locale: "de", Meaning: "nahrung", IsPrimary: false, SortOrder: 1},
		},
		MeaningMnemonics: map[string]*richtext.Document{
			"en": testDoc("Canonical EN meaning mnemonic"),
			"de": testDoc("Canonical DE meaning mnemonic"),
		},
		ReadingMnemonics: map[string]*richtext.Document{
			"en": testDoc("Canonical EN reading mnemonic"),
		},
	}
}

func TestResolveDeck_SingleLanguagePinning(t *testing.T) {
	t.Parallel()

	canonical := sampleCanonicalKanji()
	deck := &DeckOverlay{
		Note: testDoc("Unit 1"),
		Translations: map[string]DeckLocaleOverlay{
			"de": {
				MeaningSelectionMode: SelectionSelectedOnly,
				MeaningRules:         []string{"essen"},
				Synonyms:             []string{"Speise"},
				MeaningMnemonic:      testDoc("Deck DE Eselsbrücke"),
			},
		},
	}

	// Learner UI is "en", but deck only enables ["de"] -> pinned to "de".
	res := ResolveDeck(canonical, deck, "en", "de", []string{"de"})
	if res.ActiveLocale != "de" {
		t.Fatalf("ActiveLocale = %q, want %q", res.ActiveLocale, "de")
	}
	if res.ResolvedMeaningLocale != "de" {
		t.Fatalf("ResolvedMeaningLocale = %q, want %q", res.ResolvedMeaningLocale, "de")
	}
	if len(res.Meanings) != 2 || res.Meanings[0].Meaning != "essen" || res.Meanings[1].Meaning != "Speise" {
		t.Fatalf("unexpected meanings: %+v", res.Meanings)
	}
	if res.Meanings[1].Locale != "de" || res.Meanings[1].Source != SourceCollection {
		t.Fatalf("unexpected deck synonym metadata: %+v", res.Meanings[1])
	}
	if len(res.HiddenCanonicalMeanings) != 1 || res.HiddenCanonicalMeanings[0].Meaning != "nahrung" {
		t.Fatalf("unexpected hidden meanings: %+v", res.HiddenCanonicalMeanings)
	}
	if richtext.PlainText(res.MeaningMnemonic) != "Deck DE Eselsbrücke" || res.MeaningMnemonicSource != SourceCollection || res.MeaningMnemonicLocale != "de" {
		t.Fatalf("unexpected meaning mnemonic: %q (%s, %s)", richtext.PlainText(res.MeaningMnemonic), res.MeaningMnemonicSource, res.MeaningMnemonicLocale)
	}
	// Reading mnemonic falls back to canonical EN since DE has none.
	if richtext.PlainText(res.ReadingMnemonic) != "Canonical EN reading mnemonic" || res.ReadingMnemonicSource != SourceBase || res.ReadingMnemonicLocale != "en" {
		t.Fatalf("unexpected reading mnemonic: %q (%s, %s)", richtext.PlainText(res.ReadingMnemonic), res.ReadingMnemonicSource, res.ReadingMnemonicLocale)
	}
	// Nanori excluded by default.
	if len(res.Readings) != 2 {
		t.Fatalf("expected 2 non-nanori readings, got %+v", res.Readings)
	}
}

func TestResolveDeck_MultiLanguageDeckFirstMnemonicFallback(t *testing.T) {
	t.Parallel()

	canonical := sampleCanonicalKanji()
	deck := &DeckOverlay{
		Translations: map[string]DeckLocaleOverlay{
			"en": {
				MeaningMnemonic: testDoc("Deck EN mnemonic"),
				ReadingMnemonic: testDoc("Deck EN reading"),
			},
			"de": {
				// No DE deck mnemonic provided; DE meanings customized.
				MeaningSelectionMode: SelectionAllExceptHidden,
				MeaningRules:         []string{"nahrung"},
			},
		},
	}

	// Learner views bilingual deck in "de".
	// Meanings resolve in "de"; mnemonics fall back Deck[de] -> Deck[en] BEFORE Canonical[de]!
	res := ResolveDeck(canonical, deck, "de", "en", []string{"en", "de"})
	if res.ActiveLocale != "de" || res.ResolvedMeaningLocale != "de" {
		t.Fatalf("locales = (%q, %q), want (de, de)", res.ActiveLocale, res.ResolvedMeaningLocale)
	}
	if len(res.Meanings) != 1 || res.Meanings[0].Meaning != "essen" {
		t.Fatalf("unexpected DE meanings: %+v", res.Meanings)
	}
	if richtext.PlainText(res.MeaningMnemonic) != "Deck EN mnemonic" || res.MeaningMnemonicSource != SourceCollection || res.MeaningMnemonicLocale != "en" {
		t.Fatalf("expected Deck EN fallback before Canonical DE, got %q (%s, %s)", richtext.PlainText(res.MeaningMnemonic), res.MeaningMnemonicSource, res.MeaningMnemonicLocale)
	}
	if richtext.PlainText(res.CanonicalMeaningMnemonic) != "Canonical DE meaning mnemonic" {
		t.Fatalf("expected canonical DE mnemonic for peek, got %q", richtext.PlainText(res.CanonicalMeaningMnemonic))
	}
}

func TestResolveDeck_MeaningFallbackOnlyWhenActiveLocaleHasNoData(t *testing.T) {
	t.Parallel()

	// Entry lacks DE canonical meanings.
	noDeCanonical := CanonicalEntry{
		Kind: EntryKindKanji,
		Meanings: []CanonicalMeaning{
			{Locale: "en", Meaning: "eat", IsPrimary: true, SortOrder: 0},
		},
	}

	// 1) No DE canonical meanings and no DE deck synonyms -> falls back to EN.
	res := ResolveDeck(noDeCanonical, nil, "de", "en", []string{"en", "de"})
	if res.ResolvedMeaningLocale != "en" || len(res.Meanings) != 1 || res.Meanings[0].Meaning != "eat" {
		t.Fatalf("expected fallback to EN, got loc=%q meanings=%+v", res.ResolvedMeaningLocale, res.Meanings)
	}

	// 2) No DE canonical meanings, but deck provides a DE synonym -> stays in DE.
	deckWithDeSyn := &DeckOverlay{
		Translations: map[string]DeckLocaleOverlay{
			"de": {Synonyms: []string{"mampfen"}},
		},
	}
	res2 := ResolveDeck(noDeCanonical, deckWithDeSyn, "de", "en", []string{"en", "de"})
	if res2.ResolvedMeaningLocale != "de" || len(res2.Meanings) != 1 || res2.Meanings[0].Meaning != "mampfen" {
		t.Fatalf("expected DE synonym to satisfy DE meanings, got loc=%q meanings=%+v", res2.ResolvedMeaningLocale, res2.Meanings)
	}

	// 3) DE canonical meanings exist, but deck explicitly selected_only with 0 meanings -> stays in DE (no accidental EN fallback).
	canonical := sampleCanonicalKanji()
	deckHidAllDe := &DeckOverlay{
		Translations: map[string]DeckLocaleOverlay{
			"de": {MeaningSelectionMode: SelectionSelectedOnly},
		},
	}
	res3 := ResolveDeck(canonical, deckHidAllDe, "de", "en", []string{"en", "de"})
	if res3.ResolvedMeaningLocale != "de" || len(res3.Meanings) != 0 || len(res3.HiddenCanonicalMeanings) != 2 {
		t.Fatalf("expected explicit empty DE selection to stay DE, got loc=%q meanings=%+v hidden=%+v", res3.ResolvedMeaningLocale, res3.Meanings, res3.HiddenCanonicalMeanings)
	}
}

func TestResolveDeck_IgnoresDisabledLocaleTranslationsAndSupportsArbitraryLocaleCount(t *testing.T) {
	t.Parallel()

	canonical := CanonicalEntry{
		Kind: EntryKindKanji,
		Meanings: []CanonicalMeaning{
			{Locale: "en", Meaning: "water", IsPrimary: true},
			{Locale: "fr", Meaning: "eau", IsPrimary: true},
		},
	}
	deck := &DeckOverlay{
		Translations: map[string]DeckLocaleOverlay{
			"de": {MeaningMnemonic: testDoc("Dormant DE mnemonic")},
			"fr": {MeaningMnemonic: testDoc("Deck FR mnemonic")},
		},
	}

	// "de" is NOT in enabledLocales -> dormant DE translation must be ignored; "fr" works seamlessly.
	res := ResolveDeck(canonical, deck, "fr", "en", []string{"en", "fr"})
	if res.ActiveLocale != "fr" || res.ResolvedMeaningLocale != "fr" {
		t.Fatalf("expected fr, got (%q, %q)", res.ActiveLocale, res.ResolvedMeaningLocale)
	}
	if richtext.PlainText(res.MeaningMnemonic) != "Deck FR mnemonic" || res.MeaningMnemonicLocale != "fr" {
		t.Fatalf("expected Deck FR mnemonic, got %q (%s)", richtext.PlainText(res.MeaningMnemonic), res.MeaningMnemonicLocale)
	}
	if !deck.HasMnemonic([]string{"en", "fr"}) {
		t.Fatal("expected HasMnemonic true for enabled [en, fr]")
	}
	if deck.HasMnemonic([]string{"en"}) {
		t.Fatal("expected HasMnemonic false when only disabled locales have mnemonics")
	}
}

func TestNormalizeAndValidateDeck(t *testing.T) {
	t.Parallel()

	canonical := sampleCanonicalKanji()

	// Valid multi-locale overlay
	clean, err := NormalizeAndValidateDeck(DeckOverlay{
		Note: testDoc("  Deck note  "),
		Translations: map[string]DeckLocaleOverlay{
			"en": {
				MeaningSelectionMode: SelectionSelectedOnly,
				MeaningRules:         []string{"  EAT "},
				Synonyms:             []string{" Dine ", "dine"},
				MeaningMnemonic:      testDoc("  EN story  "),
			},
			"de": {
				MeaningMnemonic: testDoc("  DE Geschichte  "),
			},
		},
	}, canonical, []string{"en", "de"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if richtext.PlainText(clean.Note) != "Deck note" {
		t.Fatalf("Note = %q", richtext.PlainText(clean.Note))
	}
	if len(clean.Translations["en"].Synonyms) != 1 || clean.Translations["en"].Synonyms[0] != "Dine" {
		t.Fatalf("unexpected EN synonyms: %+v", clean.Translations["en"].Synonyms)
	}
	if len(clean.Translations["en"].MeaningRules) != 1 || clean.Translations["en"].MeaningRules[0] != "eat" {
		t.Fatalf("unexpected EN meaning rules: %+v", clean.Translations["en"].MeaningRules)
	}

	// Rejects disabled locale
	_, err = NormalizeAndValidateDeck(DeckOverlay{
		Translations: map[string]DeckLocaleOverlay{
			"de": {MeaningMnemonic: testDoc("Not enabled")},
		},
	}, canonical, []string{"en"})
	var valErr *ValidationError
	if !errors.As(err, &valErr) || len(valErr.Issues) != 1 || valErr.Issues[0].Code != "overlay.locale.not_enabled" {
		t.Fatalf("expected overlay.locale.not_enabled, got %v", err)
	}

	// Rejects cross-locale meaning rule ("eat" under "de")
	_, err = NormalizeAndValidateDeck(DeckOverlay{
		Translations: map[string]DeckLocaleOverlay{
			"de": {MeaningRules: []string{"eat"}},
		},
	}, canonical, []string{"en", "de"})
	if !errors.As(err, &valErr) || len(valErr.Issues) != 1 || valErr.Issues[0].Code != "overlay.meaning_rule.not_found" {
		t.Fatalf("expected overlay.meaning_rule.not_found, got %v", err)
	}
}

func TestResolveDeckArbitraryMultiLocaleFallback(t *testing.T) {
	canonical := CanonicalEntry{
		Kind: EntryKindKanji,
		Meanings: []CanonicalMeaning{
			{Locale: "en", Meaning: "eat", IsPrimary: true, SortOrder: 0},
			{Locale: "fr", Meaning: "manger", IsPrimary: true, SortOrder: 0},
		},
		MeaningMnemonics: map[string]*richtext.Document{
			"en": testDoc("Base EN story"),
			"fr": testDoc("Base FR histoire"),
		},
		ReadingMnemonics: map[string]*richtext.Document{
			"en": testDoc("Base EN reading"),
			"fr": testDoc("Base FR lecture"),
		},
	}

	// Enabled locales: ["es", "fr", "de"], primary="fr", requested="es" (active="es")
	// Deck has only "de" meaning mnemonic and "fr" reading mnemonic; "es" has 0 canonical meanings and 0 synonyms.
	deck := &DeckOverlay{
		Translations: map[string]DeckLocaleOverlay{
			"de": {MeaningMnemonic: testDoc("Deck DE Geschichte")},
			"fr": {ReadingMnemonic: testDoc("Deck FR lecture")},
		},
	}

	got := ResolveDeck(canonical, deck, "es", "fr", []string{"es", "fr", "de"})
	if got.ActiveLocale != "es" {
		t.Fatalf("ActiveLocale = %q, want es", got.ActiveLocale)
	}
	// Meanings fall back es -> primary (fr) before en.
	if got.ResolvedMeaningLocale != "fr" || len(got.Meanings) != 1 || got.Meanings[0].Meaning != "manger" {
		t.Fatalf("expected meaning fallback to primary locale fr, got locale=%q meanings=%+v", got.ResolvedMeaningLocale, got.Meanings)
	}
	// Meaning mnemonic falls back Deck[es] -> Deck[fr] -> Deck[de] (other enabled) before canonical.
	if richtext.PlainText(got.MeaningMnemonic) != "Deck DE Geschichte" || got.MeaningMnemonicSource != SourceCollection || got.MeaningMnemonicLocale != "de" {
		t.Fatalf("expected deck other-enabled fallback (de), got %q (%s/%s)", richtext.PlainText(got.MeaningMnemonic), got.MeaningMnemonicSource, got.MeaningMnemonicLocale)
	}
	// Reading mnemonic falls back Deck[es] -> Deck[fr] (primary).
	if richtext.PlainText(got.ReadingMnemonic) != "Deck FR lecture" || got.ReadingMnemonicSource != SourceCollection || got.ReadingMnemonicLocale != "fr" {
		t.Fatalf("expected deck primary fallback (fr), got %q (%s/%s)", richtext.PlainText(got.ReadingMnemonic), got.ReadingMnemonicSource, got.ReadingMnemonicLocale)
	}

	// With no deck mnemonics at all, canonical falls back Canonical[es] -> Canonical[fr] (primary) before en.
	gotCanonical := ResolveDeck(canonical, nil, "es", "fr", []string{"es", "fr", "de"})
	if richtext.PlainText(gotCanonical.MeaningMnemonic) != "Base FR histoire" || gotCanonical.MeaningMnemonicLocale != "fr" {
		t.Fatalf("expected canonical primary fallback (fr), got %q (%s)", richtext.PlainText(gotCanonical.MeaningMnemonic), gotCanonical.MeaningMnemonicLocale)
	}
	if richtext.PlainText(gotCanonical.ReadingMnemonic) != "Base FR lecture" || gotCanonical.ReadingMnemonicLocale != "fr" {
		t.Fatalf("expected canonical reading primary fallback (fr), got %q (%s)", richtext.PlainText(gotCanonical.ReadingMnemonic), gotCanonical.ReadingMnemonicLocale)
	}
}

func TestVocabOverlayValidationAndDeduplication(t *testing.T) {
	meanings := make([]CanonicalMeaning, 0, 65)
	rules := make([]MeaningRule, 0, 65)
	for i := range 60 {
		m := fmt.Sprintf("gloss-%02d", i)
		meanings = append(meanings, CanonicalMeaning{Locale: "en", Meaning: m, SortOrder: i})
		rules = append(rules, MeaningRule{Locale: "en", MeaningNorm: m})
	}
	// Duplicate gloss across senses must dedupe cleanly in ResolveDeck.
	meanings = append(meanings, CanonicalMeaning{Locale: "en", Meaning: "Gloss-00", SortOrder: 99})

	canonical := CanonicalEntry{
		Kind: EntryKindVocab,
		Readings: []CanonicalReading{
			{ReadingType: ReadingTypeVocab, Reading: "たべる", IsPrimary: true, SortOrder: 0},
		},
		Meanings: meanings,
	}

	// Valid vocab overlay with >50 meaning rules and katakana middle-dot custom reading.
	valid := ContentOverlay{
		ReadingRules: []ReadingKey{{ReadingType: ReadingTypeVocab, Reading: "たべる"}},
		CustomReadings: []CustomReading{
			{ReadingType: ReadingTypeVocab, Reading: "パー・ティ", IsPrimary: false, SortOrder: 0},
		},
		MeaningRules: rules,
	}
	got, err := NormalizeAndValidate(valid, canonical)
	if err != nil {
		t.Fatalf("NormalizeAndValidate valid vocab = %v", err)
	}
	if len(got.MeaningRules) != 60 {
		t.Fatalf("MeaningRules len = %d, want 60", len(got.MeaningRules))
	}

	// Cross-kind & okurigana rejection on vocab.
	invalid := ContentOverlay{
		ReadingRules: []ReadingKey{
			{ReadingType: ReadingTypeOn, Reading: "たべる"},
			{ReadingType: ReadingTypeVocab, Reading: "missing"},
			{ReadingType: ReadingTypeVocab, Reading: "たべ", Okurigana: "る"},
		},
		CustomReadings: []CustomReading{
			{ReadingType: ReadingTypeKun, Reading: "たべ"},
			{ReadingType: ReadingTypeVocab, Reading: "たべ", Okurigana: "る"},
		},
	}
	_, err = NormalizeAndValidate(invalid, canonical)
	if err == nil {
		t.Fatal("expected validation error for invalid vocab reading rules/custom readings")
	}

	// Cross-kind rejection: ReadingTypeVocab is rejected on kanji.
	_, err = NormalizeAndValidate(ContentOverlay{
		CustomReadings: []CustomReading{{ReadingType: ReadingTypeVocab, Reading: "みず"}},
	}, CanonicalEntry{Kind: EntryKindKanji})
	if err == nil {
		t.Fatal("expected ReadingTypeVocab to be rejected on kanji")
	}

	// Deduplication in ResolveDeck: Gloss-00 appears once, not twice.
	resolved := ResolveDeck(canonical, nil, "en", "en", []string{"en"})
	if len(resolved.Meanings) != 60 {
		t.Fatalf("ResolveDeck deduped meanings len = %d, want 60", len(resolved.Meanings))
	}
}

func TestDisplayMeaningHelpers(t *testing.T) {
	t.Run("PrimaryDisplayMeaning", func(t *testing.T) {
		if got := PrimaryDisplayMeaning(nil); got != "" {
			t.Fatalf("nil meanings = %q, want empty", got)
		}
		if got := PrimaryDisplayMeaning([]EffectiveMeaning{
			{Meaning: "  "},
			{Meaning: "secondary", IsPrimary: false},
			{Meaning: " primary ", IsPrimary: true},
		}); got != "primary" {
			t.Fatalf("primary preferred = %q, want %q", got, "primary")
		}
		if got := PrimaryDisplayMeaning([]EffectiveMeaning{
			{Meaning: "   "},
			{Meaning: " rechte Hand ", IsPrimary: false, Source: SourceCollection},
			{Meaning: "later", IsPrimary: false, Source: SourceCollection},
		}); got != "rechte Hand" {
			t.Fatalf("fallback first non-empty = %q, want %q", got, "rechte Hand")
		}
	})

	t.Run("ConciseDisplayMeanings", func(t *testing.T) {
		if got := ConciseDisplayMeanings(EntryKindKanji, nil, 4); got == nil || len(got) != 0 {
			t.Fatalf("empty kanji = %#v, want non-nil empty", got)
		}
		if got := ConciseDisplayMeanings(EntryKindKanji, []EffectiveMeaning{{Meaning: "a"}}, 0); got == nil || len(got) != 0 {
			t.Fatalf("maxItems=0 = %#v, want non-nil empty", got)
		}

		// Vocab untouched: keeps primary sense only, skips secondary sense.
		vocabUntouched := []EffectiveMeaning{
			{Meaning: "eat", IsPrimary: true, Source: SourceBase},
			{Meaning: "consume", IsPrimary: true, Source: SourceBase},
			{Meaning: "Eat", IsPrimary: false, Source: SourceBase},
			{Meaning: "live on", IsPrimary: false, Source: SourceBase},
		}
		if got := ConciseDisplayMeanings(EntryKindVocab, vocabUntouched, 4); !equalStrings(got, []string{"eat", "consume"}) {
			t.Fatalf("vocab untouched = %v, want [eat consume]", got)
		}

		// Vocab with deck synonym includes synonym alongside primary, skipping secondary base.
		vocabWithSyn := []EffectiveMeaning{
			{Meaning: "eat", IsPrimary: true, Source: SourceBase},
			{Meaning: "live on", IsPrimary: false, Source: SourceBase},
			{Meaning: "speisen", IsPrimary: false, Source: SourceCollection},
		}
		if got := ConciseDisplayMeanings(EntryKindVocab, vocabWithSyn, 4); !equalStrings(got, []string{"eat", "speisen"}) {
			t.Fatalf("vocab with synonym = %v, want [eat speisen]", got)
		}

		// Vocab with only secondary sense visible falls back to secondary sense.
		vocabSecondaryOnly := []EffectiveMeaning{
			{Meaning: "live on", IsPrimary: false, Source: SourceBase},
		}
		if got := ConciseDisplayMeanings(EntryKindVocab, vocabSecondaryOnly, 4); !equalStrings(got, []string{"live on"}) {
			t.Fatalf("vocab secondary only = %v, want [live on]", got)
		}

		// Kanji/radical: primary first, then remaining (deduped, capped at maxItems).
		kanjiMeanings := []EffectiveMeaning{
			{Meaning: "blade", IsPrimary: false, Source: SourceBase},
			{Meaning: "sword", IsPrimary: true, Source: SourceBase},
			{Meaning: "Schwert", IsPrimary: false, Source: SourceCollection},
			{Meaning: "SWORD", IsPrimary: false, Source: SourceBase},
			{Meaning: "katana", IsPrimary: false, Source: SourceCollection},
		}
		if got := ConciseDisplayMeanings(EntryKindKanji, kanjiMeanings, 3); !equalStrings(got, []string{"sword", "blade", "Schwert"}) {
			t.Fatalf("kanji concise = %v, want [sword blade Schwert]", got)
		}
	})
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
