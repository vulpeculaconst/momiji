package lexiconsync

import (
	"slices"
	"testing"
)

func TestKanaToRomaji(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		kana string
		want string
	}{
		{name: "empty", kana: "", want: ""},
		{name: "hiragana basic", kana: "はやし", want: "hayashi"},
		{name: "katakana basic", kana: "モリ", want: "mori"},
		{name: "dakuten and yoon", kana: "ぎゃくじゃく", want: "gyakujaku"},
		{name: "handakuten", kana: "ぱぴぷぺぽ", want: "papipupepo"},
		{name: "sokuon consonant doubling", kana: "がっこう", want: "gakkou"},
		{name: "sokuon before ch", kana: "まっちゃ", want: "matcha"},
		{name: "choonpu vowel extension", kana: "コーヒー", want: "koohii"},
		{name: "syllabic n", kana: "しんぶん", want: "shinbun"},
		{name: "mixed yoon katakana", kana: "キャプテン", want: "kyaputen"},
		{name: "multiple words", kana: "にほん じん", want: "nihon jin"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := kanaToRomaji(tc.kana); got != tc.want {
				t.Errorf("kanaToRomaji(%q) = %q, want %q", tc.kana, got, tc.want)
			}
		})
	}
}

func TestBuildReadingRomajiSet(t *testing.T) {
	t.Parallel()
	set := buildReadingRomajiSet("ハヤシ", "もり", "おう", "いきる", "あ")
	for _, want := range []string{"hayashi", "mori", "ou", "oo", "ikiru"} {
		if _, ok := set[want]; !ok {
			t.Errorf("missing expected romaji key %q in %v", want, set)
		}
	}
	if _, ok := set["a"]; ok {
		t.Errorf("expected single-letter reading key 'a' to be excluded, got %v", set)
	}
}

func TestCleanGermanGloss(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		raw  string
		want string
	}{
		{
			name: "plain gloss",
			raw:  "trinken",
			want: "trinken",
		},
		{
			name: "nbsp and whitespace collapse",
			raw:  "  kaltes\u00a0\u00a0Wasser \t trinken ",
			want: "kaltes Wasser trinken",
		},
		{
			name: "strip verbose encyclopedic paren with semicolon and digits",
			raw:  "Japan (Inselstaat in Ostasien; ca. 127 Mio. Einwohner)",
			want: "Japan",
		},
		{
			name: "strip verbose paren with digits only",
			raw:  "Heian-Zeit (japanische Epoche von 794 bis 1185)",
			want: "Heian-Zeit",
		},
		{
			name: "preserve short disambiguating paren",
			raw:  "Name (Personen)",
			want: "Name (Personen)",
		},
		{
			name: "preserve short domain paren",
			raw:  "Entzündung (Med.)",
			want: "Entzündung (Med.)",
		},
		{
			name: "strip empty parens and orphan space before comma",
			raw:  "Wald () , Forst",
			want: "Wald, Forst",
		},
		{
			name: "keep content if stripping would empty string",
			raw:  "(Inselstaat in Ostasien; ca. 127 Mio. Einwohner)",
			want: "(Inselstaat in Ostasien; ca. 127 Mio. Einwohner)",
		},
		{
			name: "preserve trailing abbreviation dot",
			raw:  "usw.",
			want: "usw.",
		},
		{
			name: "trim stray leading and trailing separators",
			raw:  ", Wald; -",
			want: "Wald",
		},
		{
			name: "preserve nested non-encyclopedic parens and strip nested encyclopedic",
			raw:  "Tee (grün) (Getränk aus Teeblättern; ca. 200 ml Portion)",
			want: "Tee (grün)",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := cleanGermanGloss(tc.raw); got != tc.want {
				t.Errorf("cleanGermanGloss(%q) = %q, want %q", tc.raw, got, tc.want)
			}
		})
	}
}

func TestClassifyGermanGloss(t *testing.T) {
	t.Parallel()
	romaji := buildReadingRomajiSet("はやし", "もり", "いきる", "おい", "まる")

	tests := []struct {
		name           string
		gloss          string
		isExplicitExpl bool
		wantTier       int
		wantBucket     int
	}{
		{name: "clean short gloss", gloss: "trinken", wantTier: germanGlossTierClean, wantBucket: 0},
		{name: "clean gloss at 32 runes", gloss: "ein sehr klarer kurzer Ausdruck!", wantTier: germanGlossTierClean, wantBucket: 0},
		{name: "clean medium gloss 33-45 runes", gloss: "eine ziemlich lange aber gültige Phrase", wantTier: germanGlossTierClean, wantBucket: 1},
		{name: "abbreviation marker", gloss: "Nr. (Abk.)", wantTier: germanGlossTierMinorNoise, wantBucket: 0},
		{name: "bare digit string", gloss: "9", wantTier: germanGlossTierMinorNoise, wantBucket: 0},
		{name: "explicit expl gloss", gloss: "Flüssigkeit zu sich nehmen", isExplicitExpl: true, wantTier: germanGlossTierMinorNoise, wantBucket: 0},
		{name: "verbose sentence > 45 runes", gloss: "etw. in den Mund nehmen und hinunterschlucken, um Durst zu stillen", wantTier: germanGlossTierVerbose, wantBucket: 2},
		{name: "verbose lead-in > 35 runes", gloss: "etw. mit großer Sorgfalt und Ruhe tun", wantTier: germanGlossTierVerbose, wantBucket: 1},
		{name: "short lead-in <= 35 runes stays clean", gloss: "etw. trinken", wantTier: germanGlossTierClean, wantBucket: 0},
		{name: "reading echo hayashi", gloss: "Hayashi", wantTier: germanGlossTierCitation, wantBucket: 0},
		{name: "reading echo oi", gloss: "Oi", wantTier: germanGlossTierCitation, wantBucket: 0},
		{name: "reading echo with macron", gloss: "Ōi", wantTier: germanGlossTierCitation, wantBucket: 0},
		{name: "work title with hyphen", gloss: "Ikiru - Einmal wirklich leben", wantTier: germanGlossTierCitation, wantBucket: 0},
		{name: "work title with en dash", gloss: "Ikiru – Einmal wirklich leben", wantTier: germanGlossTierCitation, wantBucket: 0},
		{name: "film von citation", gloss: "Die sieben Samurai (Film von Akira Kurosawa)", wantTier: germanGlossTierCitation, wantBucket: 1},
		{name: "film year citation", gloss: "Rashomon (Film; 1950)", wantTier: germanGlossTierCitation, wantBucket: 0},
		{name: "biographical year span citation", gloss: "Natsume Soseki (Schriftsteller; 1867-1916)", wantTier: germanGlossTierCitation, wantBucket: 1},
		{name: "short domain tag Film stays clean", gloss: "Rolle (Film)", wantTier: germanGlossTierClean, wantBucket: 0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := classifyGermanGloss(tc.gloss, romaji, tc.isExplicitExpl)
			if got.noiseTier != tc.wantTier || got.conciseBucket != tc.wantBucket {
				t.Errorf("classifyGermanGloss(%q, expl=%v) = %+v, want tier=%d bucket=%d",
					tc.gloss, tc.isExplicitExpl, got, tc.wantTier, tc.wantBucket)
			}
		})
	}
}

func TestCleanAndRankGermanGlosses(t *testing.T) {
	t.Parallel()
	romaji := buildReadingRomajiSet("いきる", "はやし")
	candidates := []germanGlossCandidate{
		{text: "Ikiru - Einmal wirklich leben", origIdx: 0},
		{text: "etw. in den Mund nehmen und langsam hinunterschlucken, um zu überleben", origIdx: 1},
		{text: "  ", origIdx: 2},
		{text: "Baum", origIdx: 3},
		{text: "Hayashi", origIdx: 4},
		{text: "leben", isExplicitExpl: true, origIdx: 5},
		{text: "Holz", origIdx: 6},
		{text: "Leben", origIdx: 7}, // case-insensitive dup of idx 5, but NOT expl -> must win over idx 5
		{text: "Ein Klassiker (Film von Akira Kurosawa; 1952)", origIdx: 8},
		{text: "Wald (größeres Gebiet mit Bäumen; ca. 100 Hektar)", origIdx: 9},
	}

	ranked := cleanAndRankGermanGlosses(candidates, romaji)
	got := make([]string, len(ranked))
	gotTiers := make([]int, len(ranked))
	for i, c := range ranked {
		got[i] = c.text
		gotTiers[i] = c.score.noiseTier
	}

	want := []string{
		"Baum",
		"Holz",
		"Leben",
		"Wald",
		"etw. in den Mund nehmen und langsam hinunterschlucken, um zu überleben",
		"Ikiru - Einmal wirklich leben",
		"Hayashi",
		"Ein Klassiker",
	}
	wantTiers := []int{0, 0, 0, 0, 2, 3, 3, 3}

	if !slices.Equal(got, want) {
		t.Fatalf("ranked texts = %#v\nwant         = %#v", got, want)
	}
	if !slices.Equal(gotTiers, wantTiers) {
		t.Fatalf("ranked tiers = %#v\nwant         = %#v", gotTiers, wantTiers)
	}
}
