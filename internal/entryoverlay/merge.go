package entryoverlay

import (
	"cmp"
	"slices"
	"strings"

	"golang.org/x/text/unicode/norm"
)

// Resolve deterministically layers Base -> Deck -> User overlays subject to
// policy clamping and the learner's applyPersonal preference.
func Resolve(
	canonical CanonicalEntry,
	deckOverlay *ContentOverlay,
	userOverlay *ContentOverlay,
	policy LearnerOverlayPolicy,
	applyPersonal bool,
) EffectiveOverlayResult {
	locked := lockedCategoriesFromPolicy(policy)

	var activeUser *ContentOverlay
	if applyPersonal && userOverlay != nil && policy.AllowOverlays {
		activeUser = userOverlay
	}

	userReadings := activeUser
	if userReadings != nil && !policy.AllowReadings {
		userReadings = nil
	}
	userMeanings := activeUser
	if userMeanings != nil && !policy.AllowMeanings {
		userMeanings = nil
	}
	userMnemonics := activeUser
	if userMnemonics != nil && !policy.AllowMnemonics {
		userMnemonics = nil
	}

	readings, hiddenReadings := resolveReadings(canonical.Readings, deckOverlay, userReadings)
	meanings, hiddenMeanings := resolveMeanings(canonical.Meanings, deckOverlay, userMeanings)

	courseMeaningMnemonic := ""
	courseReadingMnemonic := ""
	deckNote := ""
	if deckOverlay != nil {
		courseMeaningMnemonic = cleanText(deckOverlay.MeaningMnemonic)
		courseReadingMnemonic = cleanText(deckOverlay.ReadingMnemonic)
		deckNote = cleanText(deckOverlay.Note)
	}

	meaningMnemonic := cleanText(canonical.MeaningMnemonic)
	meaningMnemonicSource := SourceBase
	if courseMeaningMnemonic != "" {
		meaningMnemonic = courseMeaningMnemonic
		meaningMnemonicSource = SourceCollection
	}
	if userMnemonics != nil {
		if um := cleanText(userMnemonics.MeaningMnemonic); um != "" {
			meaningMnemonic = um
			meaningMnemonicSource = SourceUser
		}
	}

	readingMnemonic := cleanText(canonical.ReadingMnemonic)
	readingMnemonicSource := SourceBase
	if courseReadingMnemonic != "" {
		readingMnemonic = courseReadingMnemonic
		readingMnemonicSource = SourceCollection
	}
	if userMnemonics != nil {
		if ur := cleanText(userMnemonics.ReadingMnemonic); ur != "" {
			readingMnemonic = ur
			readingMnemonicSource = SourceUser
		}
	}

	personalNote := ""
	if activeUser != nil {
		personalNote = cleanText(activeUser.Note)
	}

	return EffectiveOverlayResult{
		Readings:                readings,
		HiddenCanonicalReadings: hiddenReadings,
		Meanings:                meanings,
		HiddenCanonicalMeanings: hiddenMeanings,
		MeaningMnemonic:         meaningMnemonic,
		MeaningMnemonicSource:   meaningMnemonicSource,
		ReadingMnemonic:         readingMnemonic,
		ReadingMnemonicSource:   readingMnemonicSource,
		CourseMeaningMnemonic:   courseMeaningMnemonic,
		CourseReadingMnemonic:   courseReadingMnemonic,
		DeckNote:                deckNote,
		PersonalNote:            personalNote,
		LockedCategories:        locked,
	}
}

func lockedCategoriesFromPolicy(policy LearnerOverlayPolicy) []OverlayCategory {
	if !policy.AllowOverlays {
		return []OverlayCategory{
			CategoryReadings,
			CategoryMeanings,
			CategoryMnemonics,
		}
	}
	locked := make([]OverlayCategory, 0, 3)
	if !policy.AllowReadings {
		locked = append(locked, CategoryReadings)
	}
	if !policy.AllowMeanings {
		locked = append(locked, CategoryMeanings)
	}
	if !policy.AllowMnemonics {
		locked = append(locked, CategoryMnemonics)
	}
	return locked
}

func resolveReadings(
	canonical []CanonicalReading,
	deckOverlay *ContentOverlay,
	userOverlay *ContentOverlay,
) ([]EffectiveReading, []CanonicalReading) {
	visible := slices.Clone(canonical)
	switch {
	case deckOverlay != nil:
		visible = filterCanonicalReadings(visible, deckOverlay, true)
		if userOverlay != nil {
			visible = filterCanonicalReadings(visible, userOverlay, false)
		}
	case userOverlay != nil:
		visible = filterCanonicalReadings(visible, userOverlay, true)
	default:
		visible = excludeNanoriReadings(visible)
	}

	effective := make([]EffectiveReading, 0, len(visible))
	seen := make(map[ReadingKey]int, len(visible))
	for _, r := range visible {
		key := canonicalReadingKey(r)
		seen[key] = len(effective)
		effective = append(effective, EffectiveReading{
			ReadingType: r.ReadingType,
			Reading:     r.Reading,
			Okurigana:   r.Okurigana,
			IsPrimary:   r.IsPrimary,
			IsJoyo:      r.IsJoyo,
			SortOrder:   r.SortOrder,
			Source:      SourceBase,
		})
	}

	appendCustom := func(customs []CustomReading, src OverlaySource) {
		sorted := slices.Clone(customs)
		slices.SortFunc(sorted, func(a, b CustomReading) int {
			if c := cmp.Compare(a.SortOrder, b.SortOrder); c != 0 {
				return c
			}
			return compareReadingKeys(
				ReadingKey{ReadingType: a.ReadingType, Reading: a.Reading, Okurigana: a.Okurigana},
				ReadingKey{ReadingType: b.ReadingType, Reading: b.Reading, Okurigana: b.Okurigana},
			)
		})
		for _, cr := range sorted {
			key := ReadingKey{
				ReadingType: cr.ReadingType,
				Reading:     norm.NFC.String(strings.TrimSpace(cr.Reading)),
				Okurigana:   norm.NFC.String(strings.TrimSpace(cr.Okurigana)),
			}
			if key.Reading == "" {
				continue
			}
			er := EffectiveReading{
				ReadingType: cr.ReadingType,
				Reading:     key.Reading,
				Okurigana:   key.Okurigana,
				IsPrimary:   cr.IsPrimary,
				IsJoyo:      false,
				SortOrder:   cr.SortOrder,
				Source:      src,
			}
			if idx, exists := seen[key]; exists {
				effective[idx] = er
				continue
			}
			seen[key] = len(effective)
			effective = append(effective, er)
		}
	}

	if deckOverlay != nil && len(deckOverlay.CustomReadings) > 0 {
		appendCustom(deckOverlay.CustomReadings, SourceCollection)
	}
	if userOverlay != nil && len(userOverlay.CustomReadings) > 0 {
		appendCustom(userOverlay.CustomReadings, SourceUser)
	}

	// Exclude canonical readings re-added via custom readings so they are neither
	// duplicated in the UI nor double-counted in TotalReadingCount.
	hidden := make([]CanonicalReading, 0)
	for _, r := range canonical {
		if _, ok := seen[canonicalReadingKey(r)]; !ok {
			hidden = append(hidden, r)
		}
	}

	return effective, hidden
}

func excludeNanoriReadings(current []CanonicalReading) []CanonicalReading {
	out := make([]CanonicalReading, 0, len(current))
	for _, r := range current {
		if r.ReadingType != ReadingTypeNanori {
			out = append(out, r)
		}
	}
	return out
}

func filterCanonicalReadings(
	current []CanonicalReading,
	overlay *ContentOverlay,
	nanoriOptIn bool,
) []CanonicalReading {
	mode := overlay.ReadingSelectionMode
	if mode == "" {
		mode = SelectionAllExceptHidden
	}

	rules := make(map[ReadingKey]struct{}, len(overlay.ReadingRules))
	for _, rk := range overlay.ReadingRules {
		rules[ReadingKey{
			ReadingType: rk.ReadingType,
			Reading:     norm.NFC.String(strings.TrimSpace(rk.Reading)),
			Okurigana:   norm.NFC.String(strings.TrimSpace(rk.Okurigana)),
		}] = struct{}{}
	}

	if mode == SelectionSelectedOnly {
		out := make([]CanonicalReading, 0, len(current))
		for _, r := range current {
			if _, ok := rules[canonicalReadingKey(r)]; ok {
				out = append(out, r)
			}
		}
		return out
	}

	if !nanoriOptIn && len(rules) == 0 {
		return current
	}
	out := make([]CanonicalReading, 0, len(current))
	for _, r := range current {
		if r.ReadingType == ReadingTypeNanori {
			if !nanoriOptIn {
				out = append(out, r)
				continue
			}
			if _, inRules := rules[canonicalReadingKey(r)]; inRules {
				out = append(out, r)
			}
			continue
		}
		if _, inRules := rules[canonicalReadingKey(r)]; !inRules {
			out = append(out, r)
		}
	}
	return out
}

func resolveMeanings(
	canonical []CanonicalMeaning,
	deckOverlay *ContentOverlay,
	userOverlay *ContentOverlay,
) ([]EffectiveMeaning, []CanonicalMeaning) {
	visible := slices.Clone(canonical)
	if deckOverlay != nil {
		visible = filterCanonicalMeanings(visible, deckOverlay)
	}
	if userOverlay != nil {
		visible = filterCanonicalMeanings(visible, userOverlay)
	}

	visibleSet := make(map[MeaningRule]struct{}, len(visible))
	for _, m := range visible {
		visibleSet[canonicalMeaningKey(m)] = struct{}{}
	}

	hidden := make([]CanonicalMeaning, 0)
	for _, m := range canonical {
		if _, ok := visibleSet[canonicalMeaningKey(m)]; !ok {
			hidden = append(hidden, m)
		}
	}

	effective := make([]EffectiveMeaning, 0, len(visible))
	for _, m := range visible {
		effective = append(effective, EffectiveMeaning{
			Locale:    m.Locale,
			Meaning:   m.Meaning,
			IsPrimary: m.IsPrimary,
			SortOrder: m.SortOrder,
			Source:    SourceBase,
		})
	}

	synIdx := make(map[string]int)
	appendSynonyms := func(syns []string, src OverlaySource) {
		for i, raw := range syns {
			clean := norm.NFC.String(strings.TrimSpace(raw))
			if clean == "" {
				continue
			}
			key := NormalizeKey(clean)
			em := EffectiveMeaning{
				Locale:    "",
				Meaning:   clean,
				IsPrimary: false,
				SortOrder: i,
				Source:    src,
			}
			if idx, exists := synIdx[key]; exists {
				effective[idx] = em
				continue
			}
			synIdx[key] = len(effective)
			effective = append(effective, em)
		}
	}

	if deckOverlay != nil && len(deckOverlay.Synonyms) > 0 {
		appendSynonyms(deckOverlay.Synonyms, SourceCollection)
	}
	if userOverlay != nil && len(userOverlay.Synonyms) > 0 {
		appendSynonyms(userOverlay.Synonyms, SourceUser)
	}

	return effective, hidden
}

func filterCanonicalMeanings(
	current []CanonicalMeaning,
	overlay *ContentOverlay,
) []CanonicalMeaning {
	mode := overlay.MeaningSelectionMode
	if mode == "" {
		mode = SelectionAllExceptHidden
	}

	rules := make(map[MeaningRule]struct{}, len(overlay.MeaningRules))
	for _, mr := range overlay.MeaningRules {
		rules[MeaningRule{
			Locale:      strings.TrimSpace(mr.Locale),
			MeaningNorm: NormalizeKey(mr.MeaningNorm),
		}] = struct{}{}
	}

	if mode == SelectionSelectedOnly {
		out := make([]CanonicalMeaning, 0, len(current))
		for _, m := range current {
			if _, ok := rules[canonicalMeaningKey(m)]; ok {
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
		if _, hidden := rules[canonicalMeaningKey(m)]; !hidden {
			out = append(out, m)
		}
	}
	return out
}

func canonicalReadingKey(r CanonicalReading) ReadingKey {
	return ReadingKey{
		ReadingType: r.ReadingType,
		Reading:     norm.NFC.String(strings.TrimSpace(r.Reading)),
		Okurigana:   norm.NFC.String(strings.TrimSpace(r.Okurigana)),
	}
}

func canonicalMeaningKey(m CanonicalMeaning) MeaningRule {
	return MeaningRule{
		Locale:      strings.TrimSpace(m.Locale),
		MeaningNorm: NormalizeKey(m.Meaning),
	}
}

func cleanText(s string) string {
	return norm.NFC.String(strings.TrimSpace(s))
}
