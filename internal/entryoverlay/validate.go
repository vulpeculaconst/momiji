package entryoverlay

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

var (
	// ErrReadingEmpty indicates an empty reading input or empty stem before dot.
	ErrReadingEmpty = errors.New("entryoverlay: reading must not be empty")
	// ErrReadingInvalidDot indicates malformed dot-notation (multiple dots or trailing dot).
	ErrReadingInvalidDot = errors.New("entryoverlay: invalid okurigana dot notation")
	// ErrReadingInvalidScript indicates characters outside hiragana/katakana/prolonged mark.
	ErrReadingInvalidScript = errors.New("entryoverlay: reading must contain kana characters only")
	// ErrReadingTooLong indicates a reading stem exceeding MaxReadingRunes.
	ErrReadingTooLong = errors.New("entryoverlay: reading exceeds maximum length")
	// ErrOkuriganaTooLong indicates an okurigana suffix exceeding MaxOkuriganaRunes.
	ErrOkuriganaTooLong = errors.New("entryoverlay: okurigana exceeds maximum length")
)

const (
	hiraganaMin       rune = 0x3041 // ぁ
	hiraganaMax       rune = 0x3096 // ゖ
	hiraganaIterMark  rune = 0x309D // ゝ
	hiraganaIterVoice rune = 0x309E // ゞ

	katakanaMin       rune = 0x30A1 // ァ
	katakanaMax       rune = 0x30F6 // ヶ
	katakanaRareMin   rune = 0x30F7 // ヷ
	katakanaRareMax   rune = 0x30FA // ヺ
	katakanaMidDot    rune = 0x30FB // ・
	katakanaIterMark  rune = 0x30FD // ヽ
	katakanaIterVoice rune = 0x30FE // ヾ

	prolongedMark rune = 0x30FC // ー
)

// NormalizeKey trims surrounding whitespace, applies Unicode NFC normalization,
// and lowercases s for canonical rule and synonym matching.
func NormalizeKey(s string) string {
	return norm.NFC.String(strings.ToLower(strings.TrimSpace(norm.NFC.String(s))))
}

// ParseDotReading parses a kana reading in optional dot notation (e.g. "た.べます" ->
// reading="た", okurigana="べます"), applies Unicode NFC normalization, and validates
// kana script and length caps.
func ParseDotReading(input string) (reading string, okurigana string, err error) {
	if !utf8.ValidString(input) {
		return "", "", ErrReadingInvalidScript
	}

	cleaned := norm.NFC.String(strings.TrimSpace(input))
	cleaned = strings.ReplaceAll(cleaned, "\uFF0E", ".")
	if cleaned == "" {
		return "", "", ErrReadingEmpty
	}
	if strings.Count(cleaned, ".") > 1 {
		return "", "", ErrReadingInvalidDot
	}

	stem, okuri, hasDot := strings.Cut(cleaned, ".")
	if stem == "" {
		return "", "", ErrReadingEmpty
	}
	if hasDot && okuri == "" {
		return "", "", ErrReadingInvalidDot
	}
	if !isKanaString(stem) {
		return "", "", ErrReadingInvalidScript
	}
	if utf8.RuneCountInString(stem) > MaxReadingRunes {
		return "", "", ErrReadingTooLong
	}
	if okuri != "" {
		if !isKanaString(okuri) {
			return "", "", ErrReadingInvalidScript
		}
		if utf8.RuneCountInString(okuri) > MaxOkuriganaRunes {
			return "", "", ErrOkuriganaTooLong
		}
	}

	return stem, okuri, nil
}

// NormalizeAndValidate normalizes all fields of overlay and validates them against
// canonical entry metadata and domain caps. It returns *ValidationError if any check fails.
func NormalizeAndValidate(overlay ContentOverlay, canonical CanonicalEntry) (ContentOverlay, error) {
	var issues []ValidationIssue

	if !canonical.Kind.Valid() {
		issues = append(issues, ValidationIssue{
			Field: "entryKind",
			Code:  "overlay.entry_kind.invalid",
		})
	}

	out := ContentOverlay{
		ReadingSelectionMode: overlay.ReadingSelectionMode,
		MeaningSelectionMode: overlay.MeaningSelectionMode,
	}
	if out.ReadingSelectionMode == "" {
		out.ReadingSelectionMode = SelectionAllExceptHidden
	} else if !out.ReadingSelectionMode.Valid() {
		issues = append(issues, ValidationIssue{
			Field: "readingSelectionMode",
			Code:  "overlay.reading_selection_mode.invalid",
		})
	}

	if out.MeaningSelectionMode == "" {
		out.MeaningSelectionMode = SelectionAllExceptHidden
	} else if !out.MeaningSelectionMode.Valid() {
		issues = append(issues, ValidationIssue{
			Field: "meaningSelectionMode",
			Code:  "overlay.meaning_selection_mode.invalid",
		})
	}

	meaningMnemonic, mmIss := validateMultilineText(
		overlay.MeaningMnemonic,
		"meaningMnemonic",
		"overlay.meaning_mnemonic.too_long",
		MaxMeaningMnemonicRunes,
	)
	if mmIss != nil {
		issues = append(issues, *mmIss)
	} else {
		out.MeaningMnemonic = meaningMnemonic
	}

	readingMnemonic, rmIss := validateMultilineText(
		overlay.ReadingMnemonic,
		"readingMnemonic",
		"overlay.reading_mnemonic.too_long",
		MaxReadingMnemonicRunes,
	)
	if rmIss != nil {
		issues = append(issues, *rmIss)
	} else {
		out.ReadingMnemonic = readingMnemonic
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

	synonyms, synIssues := validateSynonyms(overlay.Synonyms)
	issues = append(issues, synIssues...)
	out.Synonyms = synonyms

	readingRules, rrIssues := validateReadingRules(overlay.ReadingRules, canonical)
	issues = append(issues, rrIssues...)
	out.ReadingRules = readingRules

	customReadings, crIssues := validateCustomReadings(overlay.CustomReadings, canonical.Kind)
	issues = append(issues, crIssues...)
	out.CustomReadings = customReadings

	meaningRules, mrIssues := validateMeaningRules(overlay.MeaningRules, canonical)
	issues = append(issues, mrIssues...)
	out.MeaningRules = meaningRules

	if canonical.Kind == EntryKindRadical {
		if out.ReadingMnemonic != "" {
			issues = append(issues, ValidationIssue{
				Field: "readingMnemonic",
				Code:  "overlay.reading_mnemonic.kanji_only",
			})
		}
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

	if len(issues) > 0 {
		return ContentOverlay{}, &ValidationError{Issues: issues}
	}
	return out, nil
}

func validateSynonyms(raw []string) ([]string, []ValidationIssue) {
	seen := make(map[string]struct{}, len(raw))
	out := make([]string, 0, min(len(raw), MaxSynonyms))
	var issues []ValidationIssue

	for i, item := range raw {
		field := fmt.Sprintf("synonyms[%d]", i)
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
			Field:  "synonyms",
			Code:   "overlay.synonyms.too_many",
			Params: map[string]any{"max": MaxSynonyms},
		})
	}
	return out, issues
}

func validateReadingRules(raw []ReadingKey, canonical CanonicalEntry) ([]ReadingKey, []ValidationIssue) {
	known := make(map[ReadingKey]struct{}, len(canonical.Readings))
	for _, r := range canonical.Readings {
		known[ReadingKey{
			ReadingType: r.ReadingType,
			Reading:     norm.NFC.String(strings.TrimSpace(r.Reading)),
			Okurigana:   norm.NFC.String(strings.TrimSpace(r.Okurigana)),
		}] = struct{}{}
	}

	seen := make(map[ReadingKey]struct{}, len(raw))
	out := make([]ReadingKey, 0, min(len(raw), MaxReadingRules))
	var issues []ValidationIssue

	for i, item := range raw {
		validRow := true
		if !item.ReadingType.Valid() || !isReadingTypeAllowedForKind(item.ReadingType, canonical.Kind) {
			issues = append(issues, ValidationIssue{
				Field: fmt.Sprintf("readingRules[%d].readingType", i),
				Code:  "overlay.reading_rule.invalid_type",
			})
			validRow = false
		}

		reading, rIss := validateSingleLineText(item.Reading, fmt.Sprintf("readingRules[%d].reading", i))
		switch {
		case rIss != nil:
			issues = append(issues, *rIss)
			validRow = false
		case reading == "":
			issues = append(issues, ValidationIssue{
				Field: fmt.Sprintf("readingRules[%d].reading", i),
				Code:  "overlay.reading_rule.reading_required",
			})
			validRow = false
		case utf8.RuneCountInString(reading) > MaxReadingRunes:
			issues = append(issues, ValidationIssue{
				Field:  fmt.Sprintf("readingRules[%d].reading", i),
				Code:   "overlay.reading_rule.reading_too_long",
				Params: map[string]any{"max": MaxReadingRunes},
			})
			validRow = false
		}

		okurigana, oIss := validateSingleLineText(item.Okurigana, fmt.Sprintf("readingRules[%d].okurigana", i))
		switch {
		case oIss != nil:
			issues = append(issues, *oIss)
			validRow = false
		case utf8.RuneCountInString(okurigana) > MaxOkuriganaRunes:
			issues = append(issues, ValidationIssue{
				Field:  fmt.Sprintf("readingRules[%d].okurigana", i),
				Code:   "overlay.reading_rule.okurigana_too_long",
				Params: map[string]any{"max": MaxOkuriganaRunes},
			})
			validRow = false
		case canonical.Kind == EntryKindVocab && okurigana != "":
			issues = append(issues, ValidationIssue{
				Field: fmt.Sprintf("readingRules[%d].okurigana", i),
				Code:  "overlay.reading_rule.okurigana_not_allowed",
			})
			validRow = false
		}

		if !validRow {
			continue
		}

		key := ReadingKey{
			ReadingType: item.ReadingType,
			Reading:     reading,
			Okurigana:   okurigana,
		}
		if _, dup := seen[key]; dup {
			continue
		}
		if canonical.Kind == EntryKindKanji || canonical.Kind == EntryKindVocab {
			if _, ok := known[key]; !ok {
				issues = append(issues, ValidationIssue{
					Field: fmt.Sprintf("readingRules[%d]", i),
					Code:  "overlay.reading_rule.not_found",
				})
				continue
			}
		}
		seen[key] = struct{}{}
		out = append(out, key)
	}

	if len(out) > MaxReadingRules {
		issues = append(issues, ValidationIssue{
			Field:  "readingRules",
			Code:   "overlay.reading_rules.too_many",
			Params: map[string]any{"max": MaxReadingRules},
		})
	}

	slices.SortFunc(out, compareReadingKeys)
	return out, issues
}

func validateCustomReadings(raw []CustomReading, kind EntryKind) ([]CustomReading, []ValidationIssue) {
	seen := make(map[ReadingKey]struct{}, len(raw))
	out := make([]CustomReading, 0, min(len(raw), MaxCustomReadings))
	var issues []ValidationIssue

	for i, item := range raw {
		validRow := true
		if !item.ReadingType.Valid() || !isReadingTypeAllowedForKind(item.ReadingType, kind) {
			issues = append(issues, ValidationIssue{
				Field: fmt.Sprintf("customReadings[%d].readingType", i),
				Code:  "overlay.custom_reading.invalid_type",
			})
			validRow = false
		}

		reading, rIss := validateSingleLineText(item.Reading, fmt.Sprintf("customReadings[%d].reading", i))
		switch {
		case rIss != nil:
			issues = append(issues, *rIss)
			validRow = false
		case reading == "":
			issues = append(issues, ValidationIssue{
				Field: fmt.Sprintf("customReadings[%d].reading", i),
				Code:  "overlay.custom_reading.reading_required",
			})
			validRow = false
		case !isKanaString(reading):
			issues = append(issues, ValidationIssue{
				Field: fmt.Sprintf("customReadings[%d].reading", i),
				Code:  "overlay.custom_reading.invalid_script",
			})
			validRow = false
		case utf8.RuneCountInString(reading) > MaxReadingRunes:
			issues = append(issues, ValidationIssue{
				Field:  fmt.Sprintf("customReadings[%d].reading", i),
				Code:   "overlay.custom_reading.reading_too_long",
				Params: map[string]any{"max": MaxReadingRunes},
			})
			validRow = false
		}

		okurigana, oIss := validateSingleLineText(item.Okurigana, fmt.Sprintf("customReadings[%d].okurigana", i))
		switch {
		case oIss != nil:
			issues = append(issues, *oIss)
			validRow = false
		case okurigana != "" && kind == EntryKindVocab:
			issues = append(issues, ValidationIssue{
				Field: fmt.Sprintf("customReadings[%d].okurigana", i),
				Code:  "overlay.custom_reading.okurigana_not_allowed",
			})
			validRow = false
		case okurigana != "" && !isKanaString(okurigana):
			issues = append(issues, ValidationIssue{
				Field: fmt.Sprintf("customReadings[%d].okurigana", i),
				Code:  "overlay.custom_reading.invalid_script",
			})
			validRow = false
		case utf8.RuneCountInString(okurigana) > MaxOkuriganaRunes:
			issues = append(issues, ValidationIssue{
				Field:  fmt.Sprintf("customReadings[%d].okurigana", i),
				Code:   "overlay.custom_reading.okurigana_too_long",
				Params: map[string]any{"max": MaxOkuriganaRunes},
			})
			validRow = false
		}

		if item.SortOrder < 0 {
			issues = append(issues, ValidationIssue{
				Field: fmt.Sprintf("customReadings[%d].sortOrder", i),
				Code:  "overlay.custom_reading.invalid_sort_order",
			})
			validRow = false
		}

		if !validRow {
			continue
		}

		key := ReadingKey{
			ReadingType: item.ReadingType,
			Reading:     reading,
			Okurigana:   okurigana,
		}
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, CustomReading{
			ReadingType: item.ReadingType,
			Reading:     reading,
			Okurigana:   okurigana,
			IsPrimary:   item.IsPrimary,
			SortOrder:   item.SortOrder,
		})
	}

	if len(out) > MaxCustomReadings {
		issues = append(issues, ValidationIssue{
			Field:  "customReadings",
			Code:   "overlay.custom_readings.too_many",
			Params: map[string]any{"max": MaxCustomReadings},
		})
	}

	slices.SortFunc(out, func(a, b CustomReading) int {
		if c := cmp.Compare(a.SortOrder, b.SortOrder); c != 0 {
			return c
		}
		return compareReadingKeys(
			ReadingKey{ReadingType: a.ReadingType, Reading: a.Reading, Okurigana: a.Okurigana},
			ReadingKey{ReadingType: b.ReadingType, Reading: b.Reading, Okurigana: b.Okurigana},
		)
	})
	return out, issues
}

func validateMeaningRules(raw []MeaningRule, canonical CanonicalEntry) ([]MeaningRule, []ValidationIssue) {
	known := make(map[MeaningRule]struct{}, len(canonical.Meanings))
	for _, m := range canonical.Meanings {
		loc := strings.TrimSpace(m.Locale)
		mn := NormalizeKey(m.Meaning)
		if loc != "" && mn != "" {
			known[MeaningRule{Locale: loc, MeaningNorm: mn}] = struct{}{}
		}
	}

	seen := make(map[MeaningRule]struct{}, len(raw))
	out := make([]MeaningRule, 0, min(len(raw), MaxMeaningRules))
	var issues []ValidationIssue

	for i, item := range raw {
		validRow := true
		loc := strings.TrimSpace(item.Locale)
		if !SupportedLocale(loc) {
			issues = append(issues, ValidationIssue{
				Field: fmt.Sprintf("meaningRules[%d].locale", i),
				Code:  "overlay.meaning_rule.invalid_locale",
			})
			validRow = false
		}

		mn, mIss := validateSingleLineText(item.MeaningNorm, fmt.Sprintf("meaningRules[%d].meaningNorm", i))
		normVal := ""
		switch {
		case mIss != nil:
			issues = append(issues, *mIss)
			validRow = false
		case mn == "":
			issues = append(issues, ValidationIssue{
				Field: fmt.Sprintf("meaningRules[%d].meaningNorm", i),
				Code:  "overlay.meaning_rule.meaning_required",
			})
			validRow = false
		default:
			normVal = NormalizeKey(mn)
			if normVal == "" {
				issues = append(issues, ValidationIssue{
					Field: fmt.Sprintf("meaningRules[%d].meaningNorm", i),
					Code:  "overlay.meaning_rule.meaning_required",
				})
				validRow = false
			} else if utf8.RuneCountInString(normVal) > MaxMeaningNormRunes {
				issues = append(issues, ValidationIssue{
					Field:  fmt.Sprintf("meaningRules[%d].meaningNorm", i),
					Code:   "overlay.meaning_rule.meaning_too_long",
					Params: map[string]any{"max": MaxMeaningNormRunes},
				})
				validRow = false
			}
		}

		if !validRow {
			continue
		}

		rule := MeaningRule{Locale: loc, MeaningNorm: normVal}
		if _, dup := seen[rule]; dup {
			continue
		}
		if _, ok := known[rule]; !ok {
			issues = append(issues, ValidationIssue{
				Field: fmt.Sprintf("meaningRules[%d]", i),
				Code:  "overlay.meaning_rule.not_found",
			})
			continue
		}
		seen[rule] = struct{}{}
		out = append(out, rule)
	}

	if len(out) > MaxMeaningRules {
		issues = append(issues, ValidationIssue{
			Field:  "meaningRules",
			Code:   "overlay.meaning_rules.too_many",
			Params: map[string]any{"max": MaxMeaningRules},
		})
	}

	slices.SortFunc(out, func(a, b MeaningRule) int {
		if c := cmp.Compare(a.Locale, b.Locale); c != 0 {
			return c
		}
		return cmp.Compare(a.MeaningNorm, b.MeaningNorm)
	})
	return out, issues
}

func validateSingleLineText(raw, field string) (string, *ValidationIssue) {
	if !utf8.ValidString(raw) {
		return "", &ValidationIssue{
			Field: field,
			Code:  "overlay.text.invalid_utf8",
		}
	}
	for _, r := range raw {
		if r == '\r' || r == '\n' || r == '\t' || unicode.IsControl(r) || isBidiFormatRune(r) {
			return "", &ValidationIssue{
				Field: field,
				Code:  "overlay.text.control_characters",
			}
		}
	}
	return norm.NFC.String(strings.TrimSpace(raw)), nil
}

func validateMultilineText(raw, field, tooLongCode string, maxRunes int) (string, *ValidationIssue) {
	if !utf8.ValidString(raw) {
		return "", &ValidationIssue{
			Field: field,
			Code:  "overlay.text.invalid_utf8",
		}
	}
	normalized := strings.ReplaceAll(raw, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	for _, r := range normalized {
		if r == 0 || (unicode.IsControl(r) && r != '\n' && r != '\t') || isBidiFormatRune(r) {
			return "", &ValidationIssue{
				Field: field,
				Code:  "overlay.text.control_characters",
			}
		}
	}
	clean := norm.NFC.String(strings.TrimSpace(normalized))
	if utf8.RuneCountInString(clean) > maxRunes {
		return "", &ValidationIssue{
			Field:  field,
			Code:   tooLongCode,
			Params: map[string]any{"max": maxRunes},
		}
	}
	return clean, nil
}

func isBidiFormatRune(r rune) bool {
	return (r >= 0x202A && r <= 0x202E) ||
		(r >= 0x2066 && r <= 0x2069) ||
		r == 0x200E || r == 0x200F || r == 0x061C
}

func isKanaString(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !isKanaRune(r) {
			return false
		}
	}
	return true
}

func isReadingTypeAllowedForKind(rt ReadingType, kind EntryKind) bool {
	switch kind {
	case EntryKindKanji:
		return rt == ReadingTypeOn || rt == ReadingTypeKun || rt == ReadingTypeNanori
	case EntryKindVocab:
		return rt == ReadingTypeVocab
	default:
		// Radicals report field-level overlay.*.{kanji_only} errors instead of per-item type errors.
		return true
	}
}

func isKanaRune(r rune) bool {
	return (r >= hiraganaMin && r <= hiraganaMax) ||
		r == hiraganaIterMark || r == hiraganaIterVoice ||
		(r >= katakanaMin && r <= katakanaMax) ||
		(r >= katakanaRareMin && r <= katakanaRareMax) ||
		r == katakanaMidDot ||
		r == katakanaIterMark || r == katakanaIterVoice ||
		r == prolongedMark
}

func compareReadingKeys(a, b ReadingKey) int {
	if c := cmp.Compare(a.ReadingType, b.ReadingType); c != 0 {
		return c
	}
	if c := cmp.Compare(a.Reading, b.Reading); c != 0 {
		return c
	}
	return cmp.Compare(a.Okurigana, b.Okurigana)
}
