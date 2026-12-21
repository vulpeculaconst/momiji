package entryoverlay

import "testing"

func TestSelectAnchorReading(t *testing.T) {
	tests := []struct {
		name     string
		readings []CanonicalReading
		wantKey  ReadingKey
		wantOK   bool
	}{
		{
			name:     "empty readings",
			readings: nil,
			wantOK:   false,
		},
		{
			name: "nanori only returns false",
			readings: []CanonicalReading{
				{ReadingType: ReadingTypeNanori, Reading: "いく", SortOrder: 0},
			},
			wantOK: false,
		},
		{
			name: "prefers primary on over primary kun",
			readings: []CanonicalReading{
				{ReadingType: ReadingTypeKun, Reading: "い", Okurigana: "きる", IsPrimary: true, SortOrder: 0},
				{ReadingType: ReadingTypeOn, Reading: "ショウ", IsPrimary: false, SortOrder: 0},
				{ReadingType: ReadingTypeOn, Reading: "セイ", IsPrimary: true, SortOrder: 1},
			},
			wantKey: ReadingKey{ReadingType: ReadingTypeOn, Reading: "セイ"},
			wantOK:  true,
		},
		{
			name: "multiple primary on tie-breaks by sort order then reading",
			readings: []CanonicalReading{
				{ReadingType: ReadingTypeOn, Reading: "ショウ", IsPrimary: true, SortOrder: 2},
				{ReadingType: ReadingTypeOn, Reading: "セイ", IsPrimary: true, SortOrder: 1},
				{ReadingType: ReadingTypeOn, Reading: "アイ", IsPrimary: true, SortOrder: 1},
			},
			wantKey: ReadingKey{ReadingType: ReadingTypeOn, Reading: "アイ"},
			wantOK:  true,
		},
		{
			name: "non-primary on beats primary kun",
			readings: []CanonicalReading{
				{ReadingType: ReadingTypeKun, Reading: "い", Okurigana: "きる", IsPrimary: true, SortOrder: 0},
				{ReadingType: ReadingTypeOn, Reading: "セイ", IsPrimary: false, SortOrder: 2},
				{ReadingType: ReadingTypeOn, Reading: "ショウ", IsPrimary: false, SortOrder: 1},
			},
			wantKey: ReadingKey{ReadingType: ReadingTypeOn, Reading: "ショウ"},
			wantOK:  true,
		},
		{
			name: "falls back to primary kun when no on exists",
			readings: []CanonicalReading{
				{ReadingType: ReadingTypeNanori, Reading: "あきら", IsPrimary: true, SortOrder: 0},
				{ReadingType: ReadingTypeKun, Reading: "さ", Okurigana: "く", IsPrimary: false, SortOrder: 0},
				{ReadingType: ReadingTypeKun, Reading: "はた", Okurigana: "", IsPrimary: true, SortOrder: 1},
			},
			wantKey: ReadingKey{ReadingType: ReadingTypeKun, Reading: "はた"},
			wantOK:  true,
		},
		{
			name: "falls back to lowest sort kun when no primary",
			readings: []CanonicalReading{
				{ReadingType: ReadingTypeKun, Reading: "か", Okurigana: "く", SortOrder: 2},
				{ReadingType: ReadingTypeKun, Reading: "え", Okurigana: "がく", SortOrder: 1},
			},
			wantKey: ReadingKey{ReadingType: ReadingTypeKun, Reading: "え", Okurigana: "がく"},
			wantOK:  true,
		},
		{
			name: "trims whitespace and skips blank stems",
			readings: []CanonicalReading{
				{ReadingType: ReadingTypeOn, Reading: "  ", IsPrimary: true, SortOrder: 0},
				{ReadingType: ReadingTypeOn, Reading: " セイ ", IsPrimary: false, SortOrder: 1},
			},
			wantKey: ReadingKey{ReadingType: ReadingTypeOn, Reading: "セイ"},
			wantOK:  true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := SelectAnchorReading(tc.readings)
			if ok != tc.wantOK {
				t.Fatalf("ok = %v, want %v (got %+v)", ok, tc.wantOK, got)
			}
			if got != tc.wantKey {
				t.Fatalf("key = %+v, want %+v", got, tc.wantKey)
			}
		})
	}
}
