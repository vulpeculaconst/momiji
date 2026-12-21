package entryoverlay

import (
	"slices"
	"strings"

	"golang.org/x/text/unicode/norm"
)

// SelectAnchorReading picks the default single anchor reading for a kanji:
//  1. First primary on'yomi (tie-broken by SortOrder, then Reading/Okurigana).
//  2. First on'yomi by SortOrder (then Reading/Okurigana).
//  3. First primary kun'yomi (tie-broken by SortOrder, then Reading/Okurigana).
//  4. First kun'yomi by SortOrder (then Reading/Okurigana).
//
// Nanori and vocab readings are ignored. Returns (zero, false) if neither
// on'yomi nor kun'yomi exists.
func SelectAnchorReading(readings []CanonicalReading) (ReadingKey, bool) {
	if best, ok := pickBestReadingOfType(readings, ReadingTypeOn); ok {
		return best, true
	}
	return pickBestReadingOfType(readings, ReadingTypeKun)
}

func pickBestReadingOfType(readings []CanonicalReading, target ReadingType) (ReadingKey, bool) {
	candidates := make([]CanonicalReading, 0, len(readings))
	for _, r := range readings {
		if r.ReadingType != target {
			continue
		}
		stem := norm.NFC.String(strings.TrimSpace(r.Reading))
		if stem == "" {
			continue
		}
		candidates = append(candidates, CanonicalReading{
			ReadingType: target,
			Reading:     stem,
			Okurigana:   norm.NFC.String(strings.TrimSpace(r.Okurigana)),
			IsPrimary:   r.IsPrimary,
			IsJoyo:      r.IsJoyo,
			SortOrder:   r.SortOrder,
		})
	}
	if len(candidates) == 0 {
		return ReadingKey{}, false
	}
	slices.SortFunc(candidates, func(a, b CanonicalReading) int {
		if a.IsPrimary != b.IsPrimary {
			if a.IsPrimary {
				return -1
			}
			return 1
		}
		if a.SortOrder != b.SortOrder {
			if a.SortOrder < b.SortOrder {
				return -1
			}
			return 1
		}
		return compareReadingKeys(
			ReadingKey{ReadingType: a.ReadingType, Reading: a.Reading, Okurigana: a.Okurigana},
			ReadingKey{ReadingType: b.ReadingType, Reading: b.Reading, Okurigana: b.Okurigana},
		)
	})
	top := candidates[0]
	return ReadingKey{
		ReadingType: top.ReadingType,
		Reading:     top.Reading,
		Okurigana:   top.Okurigana,
	}, true
}
