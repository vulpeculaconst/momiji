package entryoverlay

import (
	"cmp"
	"slices"
	"strings"

	"golang.org/x/text/unicode/norm"
)

func resolveReadings(
	canonical []CanonicalReading,
	deckOverlay *ContentOverlay,
	_ *ContentOverlay,
) ([]EffectiveReading, []CanonicalReading) {
	visible := slices.Clone(canonical)
	if deckOverlay != nil {
		visible = filterCanonicalReadings(visible, deckOverlay, true)
	} else {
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

	if deckOverlay != nil && len(deckOverlay.CustomReadings) > 0 {
		sorted := slices.Clone(deckOverlay.CustomReadings)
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
				Source:      SourceCollection,
			}
			if idx, exists := seen[key]; exists {
				effective[idx] = er
				continue
			}
			seen[key] = len(effective)
			effective = append(effective, er)
		}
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

func canonicalReadingKey(r CanonicalReading) ReadingKey {
	return ReadingKey{
		ReadingType: r.ReadingType,
		Reading:     norm.NFC.String(strings.TrimSpace(r.Reading)),
		Okurigana:   norm.NFC.String(strings.TrimSpace(r.Okurigana)),
	}
}

func cleanText(s string) string {
	return norm.NFC.String(strings.TrimSpace(s))
}
