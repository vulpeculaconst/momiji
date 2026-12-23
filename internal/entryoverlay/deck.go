package entryoverlay

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"
)

// SupportedLocales lists the canonical content locales currently shipped in Momiji.
// Resolution algorithms remain locale-count agnostic so new locales can be added cleanly.
var SupportedLocales = []string{"en", "de"}

// SupportedLocale reports whether locale is a supported Momiji content locale.
func SupportedLocale(locale string) bool {
	return slices.Contains(SupportedLocales, locale)
}

// DeckLocaleOverlay holds per-locale deck-item overlay customizations for meanings and mnemonics.
type DeckLocaleOverlay struct {
	MeaningSelectionMode SelectionMode
	MeaningRules         []string
	Synonyms             []string
	MeaningMnemonic      string
	ReadingMnemonic      string
}

// IsEmpty reports whether tr carries no customizations beyond defaults.
func (tr DeckLocaleOverlay) IsEmpty() bool {
	mode := tr.MeaningSelectionMode
	if mode == "" {
		mode = SelectionAllExceptHidden
	}
	return mode == SelectionAllExceptHidden &&
		len(tr.MeaningRules) == 0 &&
		len(tr.Synonyms) == 0 &&
		tr.MeaningMnemonic == "" &&
		tr.ReadingMnemonic == ""
}

// DeckOverlay holds a collection item's locale-agnostic reading/note overlay plus per-locale
// meaning, synonym, and mnemonic overlays.
type DeckOverlay struct {
	ReadingSelectionMode SelectionMode
	ReadingRules         []ReadingKey
	CustomReadings       []CustomReading
	Note                 string
	Translations         map[string]DeckLocaleOverlay
}

// IsEmpty reports whether o carries no customizations beyond defaults across enabledLocales
// (or all translations when enabledLocales is empty).
func (o DeckOverlay) IsEmpty(enabledLocales ...string) bool {
	rMode := o.ReadingSelectionMode
	if rMode == "" {
		rMode = SelectionAllExceptHidden
	}
	if rMode != SelectionAllExceptHidden ||
		len(o.ReadingRules) > 0 ||
		len(o.CustomReadings) > 0 ||
		o.Note != "" {
		return false
	}
	if len(enabledLocales) > 0 {
		for _, loc := range enabledLocales {
			if tr, ok := o.Translations[loc]; ok && !tr.IsEmpty() {
				return false
			}
		}
		return true
	}
	for _, tr := range o.Translations {
		if !tr.IsEmpty() {
			return false
		}
	}
	return true
}

// HasMnemonic reports whether any enabled locale carries a non-empty meaning or reading mnemonic.
func (o DeckOverlay) HasMnemonic(enabledLocales []string) bool {
	if len(enabledLocales) == 0 {
		for _, tr := range o.Translations {
			if cleanText(tr.MeaningMnemonic) != "" || cleanText(tr.ReadingMnemonic) != "" {
				return true
			}
		}
		return false
	}
	for _, loc := range enabledLocales {
		if tr, ok := o.Translations[loc]; ok {
			if cleanText(tr.MeaningMnemonic) != "" || cleanText(tr.ReadingMnemonic) != "" {
				return true
			}
		}
	}
	return false
}

// EffectiveDeckResult holds the resolved Base -> Deck presentation for a single deck item.
type EffectiveDeckResult struct {
	ActiveLocale             string
	ResolvedMeaningLocale    string
	Readings                 []EffectiveReading
	HiddenCanonicalReadings  []CanonicalReading
	Meanings                 []EffectiveMeaning
	HiddenCanonicalMeanings  []CanonicalMeaning
	MeaningMnemonic          string
	MeaningMnemonicSource    OverlaySource
	MeaningMnemonicLocale    string
	ReadingMnemonic          string
	ReadingMnemonicSource    OverlaySource
	ReadingMnemonicLocale    string
	CanonicalMeaningMnemonic string
	CanonicalReadingMnemonic string
	DeckNote                 string
}

// ResolveActiveDeckLocale returns requestedLocale when enabled on the deck, otherwise primaryLocale.
func ResolveActiveDeckLocale(requestedLocale string, enabledLocales []string, primaryLocale string) string {
	if requestedLocale != "" && slices.Contains(enabledLocales, requestedLocale) {
		return requestedLocale
	}
	if primaryLocale != "" && (len(enabledLocales) == 0 || slices.Contains(enabledLocales, primaryLocale)) {
		return primaryLocale
	}
	if len(enabledLocales) > 0 {
		return enabledLocales[0]
	}
	return "en"
}

// ResolveDeck deterministically layers Base -> Deck overlays for the resolved deck locale.
//
// Meanings resolve in activeLocale first; if the canonical entry has zero meanings in activeLocale
// and the deck has zero synonyms in activeLocale, it falls back through primaryLocale -> "en".
// Mnemonics resolve Deck-first across enabled locales:
//
//	Deck[active] -> Deck[primary] -> Deck[other enabled] -> Canonical[active] -> Canonical[primary] -> Canonical["en"]
func ResolveDeck(
	canonical CanonicalEntry,
	deckOverlay *DeckOverlay,
	requestedLocale string,
	primaryLocale string,
	enabledLocales []string,
) EffectiveDeckResult {
	activeLocale := ResolveActiveDeckLocale(requestedLocale, enabledLocales, primaryLocale)

	var readingOverlay *ContentOverlay
	deckNote := ""
	if deckOverlay != nil {
		deckNote = cleanText(deckOverlay.Note)
		if deckOverlay.ReadingSelectionMode != "" || len(deckOverlay.ReadingRules) > 0 || len(deckOverlay.CustomReadings) > 0 {
			readingOverlay = &ContentOverlay{
				ReadingSelectionMode: deckOverlay.ReadingSelectionMode,
				ReadingRules:         deckOverlay.ReadingRules,
				CustomReadings:       deckOverlay.CustomReadings,
			}
		}
	}
	readings, hiddenReadings := resolveReadings(canonical.Readings, readingOverlay, nil)

	meaningOrder := uniqueLocales(activeLocale, primaryLocale, "en")
	meanings, hiddenMeanings, resolvedMeaningLocale := resolveDeckMeanings(
		canonical.Meanings,
		deckOverlay,
		enabledLocales,
		meaningOrder,
	)

	deckLocaleOrder := uniqueEnabledLocales(enabledLocales, activeLocale, primaryLocale)
	canonicalLocaleOrder := uniqueLocales(activeLocale, primaryLocale, "en")

	canonMeaning, _ := pickCanonicalMnemonic(canonical.MeaningMnemonics, canonical.MeaningMnemonic, canonicalLocaleOrder)
	canonReading, _ := pickCanonicalMnemonic(canonical.ReadingMnemonics, canonical.ReadingMnemonic, canonicalLocaleOrder)

	meaningMnemonic, meaningSrc, meaningLoc := resolveDeckMnemonic(
		deckOverlay,
		deckLocaleOrder,
		canonical.MeaningMnemonics,
		canonical.MeaningMnemonic,
		canonicalLocaleOrder,
		func(tr DeckLocaleOverlay) string { return tr.MeaningMnemonic },
	)
	readingMnemonic, readingSrc, readingLoc := resolveDeckMnemonic(
		deckOverlay,
		deckLocaleOrder,
		canonical.ReadingMnemonics,
		canonical.ReadingMnemonic,
		canonicalLocaleOrder,
		func(tr DeckLocaleOverlay) string { return tr.ReadingMnemonic },
	)

	return EffectiveDeckResult{
		ActiveLocale:             activeLocale,
		ResolvedMeaningLocale:    resolvedMeaningLocale,
		Readings:                 readings,
		HiddenCanonicalReadings:  hiddenReadings,
		Meanings:                 meanings,
		HiddenCanonicalMeanings:  hiddenMeanings,
		MeaningMnemonic:          meaningMnemonic,
		MeaningMnemonicSource:    meaningSrc,
		MeaningMnemonicLocale:    meaningLoc,
		ReadingMnemonic:          readingMnemonic,
		ReadingMnemonicSource:    readingSrc,
		ReadingMnemonicLocale:    readingLoc,
		CanonicalMeaningMnemonic: canonMeaning,
		CanonicalReadingMnemonic: canonReading,
		DeckNote:                 deckNote,
	}
}

func resolveDeckMeanings(
	canonical []CanonicalMeaning,
	deckOverlay *DeckOverlay,
	enabledLocales []string,
	candidateOrder []string,
) ([]EffectiveMeaning, []CanonicalMeaning, string) {
	if len(candidateOrder) == 0 {
		return []EffectiveMeaning{}, []CanonicalMeaning{}, "en"
	}

	for _, loc := range candidateOrder {
		var locCanonical []CanonicalMeaning
		seenLoc := make(map[string]struct{})
		for _, m := range canonical {
			if strings.TrimSpace(m.Locale) == loc {
				normKey := NormalizeKey(m.Meaning)
				if normKey == "" {
					continue
				}
				if _, dup := seenLoc[normKey]; dup {
					continue
				}
				seenLoc[normKey] = struct{}{}
				locCanonical = append(locCanonical, m)
			}
		}

		var tr DeckLocaleOverlay
		hasDeckLocale := false
		if deckOverlay != nil && (len(enabledLocales) == 0 || slices.Contains(enabledLocales, loc)) {
			tr, hasDeckLocale = deckOverlay.Translations[loc]
		}

		// If neither canonical meanings nor deck synonyms exist in this locale, try the next fallback locale.
		if len(locCanonical) == 0 && (!hasDeckLocale || len(tr.Synonyms) == 0) {
			continue
		}

		visible := locCanonical
		if hasDeckLocale {
			visible = filterDeckLocaleMeanings(locCanonical, tr)
		}

		visibleSet := make(map[string]struct{}, len(visible))
		for _, m := range visible {
			visibleSet[NormalizeKey(m.Meaning)] = struct{}{}
		}

		hidden := make([]CanonicalMeaning, 0)
		for _, m := range locCanonical {
			if _, ok := visibleSet[NormalizeKey(m.Meaning)]; !ok {
				hidden = append(hidden, m)
			}
		}

		effective := make([]EffectiveMeaning, 0, len(visible)+len(tr.Synonyms))
		for _, m := range visible {
			effective = append(effective, EffectiveMeaning{
				Locale:    loc,
				Meaning:   m.Meaning,
				IsPrimary: m.IsPrimary,
				SortOrder: m.SortOrder,
				Source:    SourceBase,
			})
		}

		if hasDeckLocale && len(tr.Synonyms) > 0 {
			seenSyn := make(map[string]struct{}, len(tr.Synonyms))
			for i, raw := range tr.Synonyms {
				clean := cleanText(raw)
				if clean == "" {
					continue
				}
				key := NormalizeKey(clean)
				if _, dup := seenSyn[key]; dup {
					continue
				}
				seenSyn[key] = struct{}{}
				effective = append(effective, EffectiveMeaning{
					Locale:    loc,
					Meaning:   clean,
					IsPrimary: false,
					SortOrder: i,
					Source:    SourceCollection,
				})
			}
		}

		return effective, hidden, loc
	}

	return []EffectiveMeaning{}, []CanonicalMeaning{}, candidateOrder[0]
}

func filterDeckLocaleMeanings(current []CanonicalMeaning, tr DeckLocaleOverlay) []CanonicalMeaning {
	mode := tr.MeaningSelectionMode
	if mode == "" {
		mode = SelectionAllExceptHidden
	}
	rules := make(map[string]struct{}, len(tr.MeaningRules))
	for _, normKey := range tr.MeaningRules {
		if k := NormalizeKey(normKey); k != "" {
			rules[k] = struct{}{}
		}
	}
	if mode == SelectionSelectedOnly {
		out := make([]CanonicalMeaning, 0, len(current))
		for _, m := range current {
			if _, ok := rules[NormalizeKey(m.Meaning)]; ok {
				out = append(out, m)
			}
		}
		return out
	}
	if len(rules) == 0 {
		return current
	}
	out := make([]CanonicalMeaning, 0, len(current))
	for _, m := range current {
		if _, hidden := rules[NormalizeKey(m.Meaning)]; !hidden {
			out = append(out, m)
		}
	}
	return out
}

func resolveDeckMnemonic(
	deckOverlay *DeckOverlay,
	deckLocaleOrder []string,
	canonicalByLocale map[string]string,
	legacyCanonical string,
	canonicalLocaleOrder []string,
	extract func(DeckLocaleOverlay) string,
) (string, OverlaySource, string) {
	if deckOverlay != nil {
		for _, loc := range deckLocaleOrder {
			if tr, ok := deckOverlay.Translations[loc]; ok {
				if text := cleanText(extract(tr)); text != "" {
					return text, SourceCollection, loc
				}
			}
		}
	}
	if text, loc := pickCanonicalMnemonic(canonicalByLocale, legacyCanonical, canonicalLocaleOrder); text != "" {
		return text, SourceBase, loc
	}
	return "", SourceBase, ""
}

func pickCanonicalMnemonic(byLocale map[string]string, legacy string, order []string) (string, string) {
	for _, loc := range order {
		if text := cleanText(byLocale[loc]); text != "" {
			return text, loc
		}
	}
	if text := cleanText(legacy); text != "" {
		return text, "en"
	}
	return "", ""
}

func uniqueLocales(locales ...string) []string {
	out := make([]string, 0, len(locales))
	for _, loc := range locales {
		if loc == "" || slices.Contains(out, loc) {
			continue
		}
		out = append(out, loc)
	}
	return out
}

func uniqueEnabledLocales(enabledLocales []string, preferred ...string) []string {
	out := make([]string, 0, len(enabledLocales))
	for _, loc := range preferred {
		if loc != "" && slices.Contains(enabledLocales, loc) && !slices.Contains(out, loc) {
			out = append(out, loc)
		}
	}
	for _, loc := range enabledLocales {
		if loc != "" && !slices.Contains(out, loc) {
			out = append(out, loc)
		}
	}
	return out
}

// NormalizeAndValidateDeck normalizes and validates a multi-locale DeckOverlay against
// canonical entry metadata and the deck's enabled locales.
func NormalizeAndValidateDeck(
	overlay DeckOverlay,
	canonical CanonicalEntry,
	enabledLocales []string,
) (DeckOverlay, error) {
	var issues []ValidationIssue

	if !canonical.Kind.Valid() {
		issues = append(issues, ValidationIssue{
			Field: "entryKind",
			Code:  "overlay.entry_kind.invalid",
		})
	}

	out := DeckOverlay{
		ReadingSelectionMode: overlay.ReadingSelectionMode,
		Translations:         make(map[string]DeckLocaleOverlay, len(overlay.Translations)),
	}
	if out.ReadingSelectionMode == "" {
		out.ReadingSelectionMode = SelectionAllExceptHidden
	} else if !out.ReadingSelectionMode.Valid() {
		issues = append(issues, ValidationIssue{
			Field: "readingSelectionMode",
			Code:  "overlay.reading_selection_mode.invalid",
		})
	}

	note, noteIss := validateMultilineText(
		overlay.Note,
		"note",
		"overlay.note.too_long",
		MaxNoteRunes,
	)
	if noteIss != nil {
		issues = append(issues, *noteIss)
	} else {
		out.Note = note
	}

	readingRules, rrIssues := validateReadingRules(overlay.ReadingRules, canonical)
	issues = append(issues, rrIssues...)
	out.ReadingRules = readingRules

	customReadings, crIssues := validateCustomReadings(overlay.CustomReadings, canonical.Kind)
	issues = append(issues, crIssues...)
	out.CustomReadings = customReadings

	if canonical.Kind == EntryKindRadical {
		if out.ReadingSelectionMode == SelectionSelectedOnly {
			issues = append(issues, ValidationIssue{
				Field: "readingSelectionMode",
				Code:  "overlay.reading_selection_mode.kanji_only",
			})
		}
		if len(out.ReadingRules) > 0 {
			issues = append(issues, ValidationIssue{
				Field: "readingRules",
				Code:  "overlay.reading_rules.kanji_only",
			})
		}
		if len(out.CustomReadings) > 0 {
			issues = append(issues, ValidationIssue{
				Field: "customReadings",
				Code:  "overlay.custom_readings.kanji_only",
			})
		}
	}

	// Sort locale keys for deterministic validation issue ordering.
	locales := make([]string, 0, len(overlay.Translations))
	for loc := range overlay.Translations {
		locales = append(locales, loc)
	}
	slices.Sort(locales)

	canonicalMeaningsByLocale := make(map[string]map[string]struct{})
	for _, m := range canonical.Meanings {
		loc := strings.TrimSpace(m.Locale)
		if canonicalMeaningsByLocale[loc] == nil {
			canonicalMeaningsByLocale[loc] = make(map[string]struct{})
		}
		canonicalMeaningsByLocale[loc][NormalizeKey(m.Meaning)] = struct{}{}
	}

	for _, loc := range locales {
		tr := overlay.Translations[loc]
		prefix := fmt.Sprintf("translations.%s", loc)
		if !SupportedLocale(loc) {
			issues = append(issues, ValidationIssue{
				Field: prefix,
				Code:  "overlay.locale.invalid",
			})
			continue
		}
		if len(enabledLocales) > 0 && !slices.Contains(enabledLocales, loc) {
			issues = append(issues, ValidationIssue{
				Field: prefix,
				Code:  "overlay.locale.not_enabled",
			})
			continue
		}

		cleanTr := DeckLocaleOverlay{
			MeaningSelectionMode: tr.MeaningSelectionMode,
		}
		if cleanTr.MeaningSelectionMode == "" {
			cleanTr.MeaningSelectionMode = SelectionAllExceptHidden
		} else if !cleanTr.MeaningSelectionMode.Valid() {
			issues = append(issues, ValidationIssue{
				Field: prefix + ".meaningSelectionMode",
				Code:  "overlay.meaning_selection_mode.invalid",
			})
		}

		mm, mmIss := validateMultilineText(
			tr.MeaningMnemonic,
			prefix+".meaningMnemonic",
			"overlay.meaning_mnemonic.too_long",
			MaxMeaningMnemonicRunes,
		)
		if mmIss != nil {
			issues = append(issues, *mmIss)
		} else {
			cleanTr.MeaningMnemonic = mm
		}

		rm, rmIss := validateMultilineText(
			tr.ReadingMnemonic,
			prefix+".readingMnemonic",
			"overlay.reading_mnemonic.too_long",
			MaxReadingMnemonicRunes,
		)
		if rmIss != nil {
			issues = append(issues, *rmIss)
		} else {
			cleanTr.ReadingMnemonic = rm
		}
		if canonical.Kind == EntryKindRadical && cleanTr.ReadingMnemonic != "" {
			issues = append(issues, ValidationIssue{
				Field: prefix + ".readingMnemonic",
				Code:  "overlay.reading_mnemonic.kanji_only",
			})
		}

		syns, synIssues := validateScopedSynonyms(tr.Synonyms, prefix+".synonyms")
		issues = append(issues, synIssues...)
		cleanTr.Synonyms = syns

		mRules, mrIssues := validateScopedMeaningRules(
			tr.MeaningRules,
			canonicalMeaningsByLocale[loc],
			prefix+".meaningRules",
		)
		issues = append(issues, mrIssues...)
		cleanTr.MeaningRules = mRules

		if !cleanTr.IsEmpty() {
			out.Translations[loc] = cleanTr
		}
	}

	if len(issues) > 0 {
		return DeckOverlay{}, &ValidationError{Issues: issues}
	}
	return out, nil
}

func validateScopedSynonyms(raw []string, fieldPrefix string) ([]string, []ValidationIssue) {
	seen := make(map[string]struct{}, len(raw))
	out := make([]string, 0, min(len(raw), MaxSynonyms))
	var issues []ValidationIssue

	for i, item := range raw {
		field := fmt.Sprintf("%s[%d]", fieldPrefix, i)
		display, iss := validateSingleLineText(item, field)
		if iss != nil {
			issues = append(issues, *iss)
			continue
		}
		if display == "" {
			issues = append(issues, ValidationIssue{
				Field: field,
				Code:  "overlay.synonym.empty",
			})
			continue
		}
		if utf8.RuneCountInString(display) > MaxSynonymRunes {
			issues = append(issues, ValidationIssue{
				Field:  field,
				Code:   "overlay.synonym.too_long",
				Params: map[string]any{"max": MaxSynonymRunes},
			})
			continue
		}
		normVal := NormalizeKey(display)
		if normVal == "" {
			issues = append(issues, ValidationIssue{
				Field: field,
				Code:  "overlay.synonym.empty",
			})
			continue
		}
		if utf8.RuneCountInString(normVal) > MaxSynonymRunes {
			issues = append(issues, ValidationIssue{
				Field:  field,
				Code:   "overlay.synonym.too_long",
				Params: map[string]any{"max": MaxSynonymRunes},
			})
			continue
		}
		if _, dup := seen[normVal]; dup {
			continue
		}
		seen[normVal] = struct{}{}
		out = append(out, display)
	}

	if len(out) > MaxSynonyms {
		issues = append(issues, ValidationIssue{
			Field:  fieldPrefix,
			Code:   "overlay.synonyms.too_many",
			Params: map[string]any{"max": MaxSynonyms},
		})
	}
	return out, issues
}

// PrimaryDisplayMeaning selects the single headline meaning for display from resolved
// effective meanings: the first non-empty primary meaning, otherwise the first non-empty
// remaining meaning (covering selected_only / synonym-only overlays), or "".
func PrimaryDisplayMeaning(meanings []EffectiveMeaning) string {
	firstFallback := ""
	for _, m := range meanings {
		text := strings.TrimSpace(m.Meaning)
		if text == "" {
			continue
		}
		if m.IsPrimary {
			return text
		}
		if firstFallback == "" {
			firstFallback = text
		}
	}
	return firstFallback
}

// ConciseDisplayMeanings returns an ordered, NormalizeKey-deduplicated slice of up to
// maxItems non-empty trimmed meanings for concise deck/card display. Always returns a
// non-nil slice.
//
// For vocab, primary canonical meanings and collection-added synonyms come first (keeping
// untouched vocab concise to primary-sense glosses); non-primary canonical meanings are
// only used as a fallback when no primary/collection meaning remains. For kanji and
// radicals, primary meanings come first followed by remaining meanings.
func ConciseDisplayMeanings(kind EntryKind, meanings []EffectiveMeaning, maxItems int) []string {
	if maxItems <= 0 || len(meanings) == 0 {
		return make([]string, 0)
	}
	out := make([]string, 0, min(len(meanings), maxItems))
	seen := make(map[string]struct{}, min(len(meanings), maxItems))
	appendUnique := func(raw string) bool {
		text := strings.TrimSpace(raw)
		if text == "" {
			return false
		}
		key := NormalizeKey(text)
		if key == "" {
			return false
		}
		if _, dup := seen[key]; dup {
			return false
		}
		seen[key] = struct{}{}
		out = append(out, text)
		return len(out) >= maxItems
	}

	if kind == EntryKindVocab {
		for _, m := range meanings {
			if m.IsPrimary || m.Source == SourceCollection {
				if appendUnique(m.Meaning) {
					return out
				}
			}
		}
		if len(out) > 0 {
			return out
		}
		for _, m := range meanings {
			if appendUnique(m.Meaning) {
				return out
			}
		}
		return out
	}

	for _, m := range meanings {
		if m.IsPrimary {
			if appendUnique(m.Meaning) {
				return out
			}
		}
	}
	for _, m := range meanings {
		if !m.IsPrimary {
			if appendUnique(m.Meaning) {
				return out
			}
		}
	}
	return out
}

func validateScopedMeaningRules(
	raw []string,
	validNorms map[string]struct{},
	fieldPrefix string,
) ([]string, []ValidationIssue) {
	seen := make(map[string]struct{}, len(raw))
	out := make([]string, 0, min(len(raw), MaxMeaningRules))
	var issues []ValidationIssue

	for i, item := range raw {
		field := fmt.Sprintf("%s[%d]", fieldPrefix, i)
		cleaned, issue := validateSingleLineText(item, field)
		if issue != nil {
			issues = append(issues, *issue)
			continue
		}
		normVal := NormalizeKey(cleaned)
		if normVal == "" {
			issues = append(issues, ValidationIssue{
				Field: field,
				Code:  "overlay.meaning_rule.meaning_required",
			})
			continue
		}
		if utf8.RuneCountInString(normVal) > MaxMeaningNormRunes {
			issues = append(issues, ValidationIssue{
				Field:  field,
				Code:   "overlay.meaning_rule.meaning_too_long",
				Params: map[string]any{"max": MaxMeaningNormRunes},
			})
			continue
		}
		if _, exists := validNorms[normVal]; !exists {
			issues = append(issues, ValidationIssue{
				Field: field,
				Code:  "overlay.meaning_rule.not_found",
			})
			continue
		}
		if _, dup := seen[normVal]; dup {
			continue
		}
		seen[normVal] = struct{}{}
		out = append(out, normVal)
	}

	if len(out) > MaxMeaningRules {
		issues = append(issues, ValidationIssue{
			Field:  fieldPrefix,
			Code:   "overlay.meaning_rules.too_many",
			Params: map[string]any{"max": MaxMeaningRules},
		})
	}

	slices.SortFunc(out, cmp.Compare)
	return out, issues
}
