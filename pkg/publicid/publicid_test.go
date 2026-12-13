package publicid

import (
	"strings"
	"testing"
)

func TestNew(t *testing.T) {
	const sampleSize = 5000
	seen := make(map[string]struct{}, sampleSize)

	for range sampleSize {
		id, err := New()
		if err != nil {
			t.Fatalf("New(): %v", err)
		}
		if len(id) != idLength {
			t.Fatalf("len(New()) = %d, want %d (%q)", len(id), idLength, id)
		}
		if !IsValid(id) {
			t.Fatalf("IsValid(%q) = false, want true", id)
		}
		for i := range len(id) {
			c := id[i]
			isDigit := c >= '0' && c <= '9'
			isUpper := c >= 'A' && c <= 'Z'
			isLower := c >= 'a' && c <= 'z'
			if !isDigit && !isUpper && !isLower {
				t.Fatalf("New() generated non-alphanumeric char %q in %q", c, id)
			}
		}
		if _, dup := seen[id]; dup {
			t.Fatalf("duplicate public ID generated: %q", id)
		}
		seen[id] = struct{}{}
	}
}

func TestIsValid(t *testing.T) {
	tests := []struct {
		name string
		id   string
		want bool
	}{
		{name: "min length 8", id: "abcd1234", want: true},
		{name: "standard 16", id: "0123456789ABCDEF", want: true},
		{name: "max length 32", id: strings.Repeat("aZ09_-", 5) + "ab", want: true},
		{name: "with underscore and hyphen", id: "rad_01-XYZ", want: true},
		{name: "empty", id: "", want: false},
		{name: "too short 7", id: "abc1234", want: false},
		{name: "too long 33", id: strings.Repeat("a", 33), want: false},
		{name: "whitespace", id: "abcd 1234", want: false},
		{name: "leading space", id: " abcd1234", want: false},
		{name: "slash", id: "abcd/1234", want: false},
		{name: "colon", id: "rad:1234", want: false},
		{name: "unicode kanji", id: "漢字テスト1234", want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsValid(tc.id); got != tc.want {
				t.Errorf("IsValid(%q) = %v, want %v", tc.id, got, tc.want)
			}
		})
	}
}
