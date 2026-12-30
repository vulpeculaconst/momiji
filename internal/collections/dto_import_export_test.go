package collections

import (
	"strings"
	"testing"
)

func TestBuildExportContentDisposition(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		title     string
		wantASCII string
		wantStar  string
	}{
		{
			name:      "ascii words",
			title:     "JLPT N5 Core",
			wantASCII: `filename="JLPT-N5-Core.momiji-deck.json"`,
			wantStar:  `filename*=UTF-8''JLPT%20N5%20Core.momiji-deck.json`,
		},
		{
			name:      "japanese title falls back to deck for ascii",
			title:     "日本語デッキ",
			wantASCII: `filename="deck.momiji-deck.json"`,
			wantStar:  `filename*=UTF-8''%E6%97%A5%E6%9C%AC%E8%AA%9E%E3%83%87%E3%83%83%E3%82%AD.momiji-deck.json`,
		},
		{
			name:      "control chars quotes and path separators stripped",
			title:     "../evil\"dir/sub\r\nX-Injected: \x00test",
			wantASCII: `filename="evil-dir-sub-X-Injected-test.momiji-deck.json"`,
			wantStar:  `filename*=UTF-8''evil%20dir%20sub%20X-Injected%20test.momiji-deck.json`,
		},
		{
			name:      "bidi format and line separator runes stripped",
			title:     "Deck\u202eSpoof\u2028Line\u2029Para",
			wantASCII: `filename="Deck-Spoof-Line-Para.momiji-deck.json"`,
			wantStar:  `filename*=UTF-8''Deck%20Spoof%20Line%20Para.momiji-deck.json`,
		},
		{
			name:      "empty or dots only falls back to deck",
			title:     "  ...  ",
			wantASCII: `filename="deck.momiji-deck.json"`,
			wantStar:  `filename*=UTF-8''deck.momiji-deck.json`,
		},
		{
			name:      "percent encoded in RFC 5987 filename*",
			title:     "100% Core",
			wantASCII: `filename="100-Core.momiji-deck.json"`,
			wantStar:  `filename*=UTF-8''100%25%20Core.momiji-deck.json`,
		},
		{
			name:      "long ascii title truncated to 64 bytes and 80 runes",
			title:     strings.Repeat("a", 120),
			wantASCII: `filename="` + strings.Repeat("a", 64) + `.momiji-deck.json"`,
			wantStar:  `filename*=UTF-8''` + strings.Repeat("a", 80) + `.momiji-deck.json`,
		},
		{
			name:      "long japanese title truncated to 80 runes",
			title:     strings.Repeat("漢", 95),
			wantASCII: `filename="deck.momiji-deck.json"`,
			wantStar:  `filename*=UTF-8''` + strings.Repeat("%E6%BC%A2", 80) + `.momiji-deck.json`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := buildExportContentDisposition(tc.title)
			if strings.ContainsAny(got, "\r\n\x00/\\") {
				t.Fatalf("header contains forbidden characters: %q", got)
			}
			if strings.Count(got, `"`) != 2 {
				t.Fatalf("header has unexpected quote count: %q", got)
			}
			if !strings.HasPrefix(got, "attachment; ") {
				t.Fatalf("header missing attachment prefix: %q", got)
			}
			if !strings.Contains(got, tc.wantASCII) {
				t.Fatalf("got %q, want substring %q", got, tc.wantASCII)
			}
			if !strings.Contains(got, tc.wantStar) {
				t.Fatalf("got %q, want substring %q", got, tc.wantStar)
			}
		})
	}
}

func TestEncodeRFC5987ValueChars(t *testing.T) {
	t.Parallel()
	got := encodeRFC5987ValueChars("100% it's ok")
	want := "100%25%20it%27s%20ok"
	if got != want {
		t.Fatalf("encodeRFC5987ValueChars = %q, want %q", got, want)
	}
}
