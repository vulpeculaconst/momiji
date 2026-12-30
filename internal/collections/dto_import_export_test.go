package collections

import (
	"strings"
	"testing"
)

func TestBuildExportContentDisposition(t *testing.T) {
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
