package search_test

import (
	"slices"
	"testing"

	"github.com/vulpeculaconst/momiji/internal/search"
)

func TestClassifyScript(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		want  search.ScriptKind
	}{
		{name: "single kanji", input: "水", want: search.ScriptKanji},
		{name: "kanji compound", input: "漢字", want: search.ScriptKanji},
		{name: "kanji with iteration mark", input: "人々", want: search.ScriptKanji},
		{name: "kanji with whitespace", input: "  山 川  ", want: search.ScriptKanji},
		{name: "kangxi radical", input: "⼅", want: search.ScriptKanji},
		{name: "cjk radicals supplement", input: "⺡", want: search.ScriptKanji},
		{name: "katakana word", input: "カタカナ", want: search.ScriptKatakana},
		{name: "katakana prolonged", input: "オー", want: search.ScriptKatakana},
		{name: "katakana ramen", input: "ラーメン", want: search.ScriptKatakana},
		{name: "katakana nfd", input: "カ\u3099", want: search.ScriptKatakana},
		{name: "hiragana word", input: "ひらがな", want: search.ScriptHiragana},
		{name: "hiragana prolonged", input: "らーめん", want: search.ScriptHiragana},
		{name: "hiragana with okurigana dot", input: "た.べる", want: search.ScriptHiragana},
		{name: "hiragana nfd", input: "か\u3099", want: search.ScriptHiragana},
		{name: "mixed kana", input: "ひらがなカタカナ", want: search.ScriptKanaMixed},
		{name: "mixed kana with dot", input: "あ・ア", want: search.ScriptKanaMixed},
		{name: "latin ascii", input: "mizu", want: search.ScriptLatin},
		{name: "latin macrons nfc", input: "Tōkyō", want: search.ScriptLatin},
		{name: "latin macrons nfd", input: "To\u0304kyo\u0304", want: search.ScriptLatin},
		{name: "latin all macrons", input: "āīūēō ĀĪŪĒŌ", want: search.ScriptLatin},
		{name: "latin apostrophe", input: "kan'i", want: search.ScriptLatin},
		{name: "latin hyphenated", input: "phono-semantic", want: search.ScriptLatin},
		{name: "empty", input: "", want: search.ScriptOther},
		{name: "whitespace only", input: "   \t\n ", want: search.ScriptOther},
		{name: "digits only", input: "123", want: search.ScriptOther},
		{name: "punctuation only", input: "---...", want: search.ScriptOther},
		{name: "kanji and hiragana", input: "食べる", want: search.ScriptJapaneseMixed},
		{name: "kanji and latin", input: "水mizu", want: search.ScriptOther},
		{name: "hiragana and latin", input: "あa", want: search.ScriptOther},
		{name: "latin and digits", input: "mizu123", want: search.ScriptOther},
		{name: "standalone kanji iteration mark", input: "々", want: search.ScriptOther},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := search.ClassifyScript(tc.input); got != tc.want {
				t.Fatalf("ClassifyScript(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestKanaConversions(t *testing.T) {
	t.Parallel()

	hiraTests := []struct {
		in   string
		want string
	}{
		{in: "ひらがな", want: "ヒラガナ"},
		{in: "た.べる", want: "タ.ベル"},
		{in: "らーめん", want: "ラーメン"},
		{in: "がぎぐげごぱぴぷぺぽ", want: "ガギグゲゴパピプペポ"},
		{in: "きゃきゅきょっんぁぃぅぇぉ", want: "キャキュキョッンァィゥェォ"},
		{in: "ゔ", want: "ヴ"},
		{in: "あゝいゞ", want: "アヽイヾ"},
		{in: "か\u3099", want: "ガ"},
		{in: "水a・", want: "水a・"},
	}
	for _, tc := range hiraTests {
		if got := search.HiraganaToKatakana(tc.in); got != tc.want {
			t.Errorf("HiraganaToKatakana(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}

	kataTests := []struct {
		in   string
		want string
	}{
		{in: "カタカナ", want: "かたかな"},
		{in: "ラーメン", want: "らーめん"},
		{in: "オー", want: "おー"},
		{in: "ガギグゲゴパピプペポ", want: "がぎぐげごぱぴぷぺぽ"},
		{in: "キャキュキョッンァィゥェォ", want: "きゃきゅきょっんぁぃぅぇぉ"},
		{in: "ヴ", want: "ゔ"},
		{in: "アヽイヾ", want: "あゝいゞ"},
		{in: "カ\u3099", want: "が"},
		{in: "サン・ズイ", want: "さん・ずい"},
	}
	for _, tc := range kataTests {
		if got := search.KatakanaToHiragana(tc.in); got != tc.want {
			t.Errorf("KatakanaToHiragana(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestKanaToRomaji(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		kana     string
		wantAll  []string
		wantHave []string
	}{
		{
			name:    "katakana ichi",
			kana:    "イチ",
			wantAll: []string{"ichi"},
		},
		{
			name:    "hiragana hito",
			kana:    "ひと",
			wantAll: []string{"hito"},
		},
		{
			name:    "hiragana sanzui",
			kana:    "さんずい",
			wantAll: []string{"sanzui"},
		},
		{
			name:    "katakana taberu",
			kana:    "タベル",
			wantAll: []string{"taberu"},
		},
		{
			name:    "hiragana with okurigana dot",
			kana:    "た.べる",
			wantAll: []string{"taberu"},
		},
		{
			name:    "long vowel ou",
			kana:    "オウ",
			wantAll: []string{"ou", "oo", "o"},
		},
		{
			name:    "long vowel oo",
			kana:    "おお",
			wantAll: []string{"oo", "ou", "o"},
		},
		{
			name:    "long vowel prolonged o",
			kana:    "オー",
			wantAll: []string{"oo", "ou", "o"},
		},
		{
			name:    "kyouto variants",
			kana:    "キョウト",
			wantAll: []string{"kyouto", "kyooto", "kyoto"},
		},
		{
			name:     "toukyou variants",
			kana:     "トウキョウ",
			wantHave: []string{"toukyou", "tookyoo", "tokyo"},
		},
		{
			name:    "long vowel uu",
			kana:    "しゅう",
			wantAll: []string{"shuu", "shu"},
		},
		{
			name:    "prolonged ramen",
			kana:    "ラーメン",
			wantAll: []string{"raamen", "ramen"},
		},
		{
			name:    "sokuon nippon",
			kana:    "ニッポン",
			wantAll: []string{"nippon"},
		},
		{
			name:    "sokuon kitte",
			kana:    "きって",
			wantAll: []string{"kitte"},
		},
		{
			name:     "sokuon maccha and matcha",
			kana:     "まっちゃ",
			wantHave: []string{"matcha", "maccha"},
		},
		{
			name:    "nasal honba",
			kana:    "ホンバ",
			wantAll: []string{"honba", "homba"},
		},
		{
			name:    "nasal shinbun",
			kana:    "しんぶん",
			wantAll: []string{"shinbun", "shimbun"},
		},
		{
			name:    "nasal shinpai",
			kana:    "しんぱい",
			wantAll: []string{"shinpai", "shimpai"},
		},
		{
			name:    "nasal sanma",
			kana:    "さんま",
			wantAll: []string{"sanma", "samma"},
		},
		{
			name:    "extended katakana file",
			kana:    "ファイル",
			wantAll: []string{"fairu"},
		},
		{
			name:    "empty",
			kana:    "",
			wantAll: nil,
		},
		{
			name:    "punctuation only",
			kana:    "...",
			wantAll: nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := search.KanaToRomaji(tc.kana)
			if tc.wantAll != nil || tc.wantHave == nil {
				if !slices.Equal(got, tc.wantAll) {
					t.Fatalf("KanaToRomaji(%q) = %v, want %v", tc.kana, got, tc.wantAll)
				}
			}
			for _, want := range tc.wantHave {
				if !slices.Contains(got, want) {
					t.Errorf("KanaToRomaji(%q) = %v, missing expected token %q", tc.kana, got, want)
				}
			}
			// Verify deduplication and lowercase ASCII only.
			seen := make(map[string]struct{}, len(got))
			for _, tok := range got {
				if _, dup := seen[tok]; dup {
					t.Errorf("KanaToRomaji(%q) returned duplicate token %q in %v", tc.kana, tok, got)
				}
				seen[tok] = struct{}{}
				for i := 0; i < len(tok); i++ {
					if tok[i] < 'a' || tok[i] > 'z' {
						t.Errorf("KanaToRomaji(%q) returned non-lowercase-ASCII token %q", tc.kana, tok)
					}
				}
			}
		})
	}
}

func TestRomajiToKana(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    string
		wantHira string
		wantKata string
		wantOK   bool
	}{
		// Basic complete readings.
		{name: "mizu", input: "mizu", wantHira: "みず", wantKata: "ミズ", wantOK: true},
		{name: "taberu", input: "taberu", wantHira: "たべる", wantKata: "タベル", wantOK: true},
		{name: "sanzui", input: "sanzui", wantHira: "さんずい", wantKata: "サンズイ", wantOK: true},
		{name: "ichi", input: "ichi", wantHira: "いち", wantKata: "イチ", wantOK: true},
		{name: "case and whitespace", input: "  MiZu  ", wantHira: "みず", wantKata: "ミズ", wantOK: true},

		// Macrons (NFC and NFD).
		{name: "macron tokyo", input: "Tōkyō", wantHira: "とうきょう", wantKata: "トウキョウ", wantOK: true},
		{name: "macron nfd", input: "To\u0304kyo\u0304", wantHira: "とうきょう", wantKata: "トウキョウ", wantOK: true},
		{name: "all macrons", input: "āīūēō", wantHira: "ああいいううええおう", wantKata: "アアイイウウエエオウ", wantOK: true},

		// Kunrei-shiki / Nihon-shiki / Hepburn / IME variants.
		{name: "si", input: "si", wantHira: "し", wantKata: "シ", wantOK: true},
		{name: "shi", input: "shi", wantHira: "し", wantKata: "シ", wantOK: true},
		{name: "ti", input: "ti", wantHira: "ち", wantKata: "チ", wantOK: true},
		{name: "chi", input: "chi", wantHira: "ち", wantKata: "チ", wantOK: true},
		{name: "tu", input: "tu", wantHira: "つ", wantKata: "ツ", wantOK: true},
		{name: "tsu", input: "tsu", wantHira: "つ", wantKata: "ツ", wantOK: true},
		{name: "hu", input: "hu", wantHira: "ふ", wantKata: "フ", wantOK: true},
		{name: "fu", input: "fu", wantHira: "ふ", wantKata: "フ", wantOK: true},
		{name: "zi", input: "zi", wantHira: "じ", wantKata: "ジ", wantOK: true},
		{name: "ji", input: "ji", wantHira: "じ", wantKata: "ジ", wantOK: true},
		{name: "di", input: "di", wantHira: "ぢ", wantKata: "ヂ", wantOK: true},
		{name: "du", input: "du", wantHira: "づ", wantKata: "ヅ", wantOK: true},
		{name: "dzu", input: "dzu", wantHira: "づ", wantKata: "ヅ", wantOK: true},
		{name: "zu", input: "zu", wantHira: "ず", wantKata: "ズ", wantOK: true},
		{name: "sya syu syo", input: "syasyusyo", wantHira: "しゃしゅしょ", wantKata: "シャシュショ", wantOK: true},
		{name: "sha shu sho", input: "shashusho", wantHira: "しゃしゅしょ", wantKata: "シャシュショ", wantOK: true},
		{name: "tya tyu tyo", input: "tyatyutyo", wantHira: "ちゃちゅちょ", wantKata: "チャチュチョ", wantOK: true},
		{name: "cha chu cho", input: "chachucho", wantHira: "ちゃちゅちょ", wantKata: "チャチュチョ", wantOK: true},
		{name: "zya zyu zyo", input: "zyazyuzyo", wantHira: "じゃじゅじょ", wantKata: "ジャジュジョ", wantOK: true},
		{name: "ja ju jo", input: "jajujo", wantHira: "じゃじゅじょ", wantKata: "ジャジュジョ", wantOK: true},
		{name: "dya dyu dyo", input: "dyadyudyo", wantHira: "ぢゃぢゅぢょ", wantKata: "ヂャヂュヂョ", wantOK: true},
		{name: "fya fyu fyo", input: "fyafyufyo", wantHira: "ふゃふゅふょ", wantKata: "フャフュフョ", wantOK: true},
		{name: "fa fi fe fo", input: "fafifefo", wantHira: "ふぁふぃふぇふぉ", wantKata: "ファフィフェフォ", wantOK: true},
		{name: "wi we wo", input: "wiwewo", wantHira: "ゐゑを", wantKata: "ヰヱヲ", wantOK: true},
		{name: "va vi vu ve vo", input: "vavivuvevo", wantHira: "ゔぁゔぃゔゔぇゔぉ", wantKata: "ヴァヴィヴヴェヴォ", wantOK: true},

		// Doubled consonants (sokuon).
		{name: "tta", input: "tta", wantHira: "った", wantKata: "ッタ", wantOK: true},
		{name: "kitte", input: "kitte", wantHira: "きって", wantKata: "キッテ", wantOK: true},
		{name: "tchi", input: "tchi", wantHira: "っち", wantKata: "ッチ", wantOK: true},
		{name: "cchi", input: "cchi", wantHira: "っち", wantKata: "ッチ", wantOK: true},
		{name: "matcha", input: "matcha", wantHira: "まっちゃ", wantKata: "マッチャ", wantOK: true},
		{name: "maccha", input: "maccha", wantHira: "まっちゃ", wantKata: "マッチャ", wantOK: true},
		{name: "nippon", input: "nippon", wantHira: "にっぽん", wantKata: "ニッポン", wantOK: true},
		{name: "sshi", input: "sshi", wantHira: "っし", wantKata: "ッシ", wantOK: true},
		{name: "ttsu", input: "ttsu", wantHira: "っつ", wantKata: "ッツ", wantOK: true},

		// Nasal n / nn / n' / m before b,p,m and na-row.
		{name: "na-row", input: "naninuneno", wantHira: "なにぬねの", wantKata: "ナニヌネノ", wantOK: true},
		{name: "nya-row", input: "nyanyunyo", wantHira: "にゃにゅにょ", wantKata: "ニャニュニョ", wantOK: true},
		{name: "minna", input: "minna", wantHira: "みんな", wantKata: "ミンナ", wantOK: true},
		{name: "konnichiwa", input: "konnichiwa", wantHira: "こんにちわ", wantKata: "コンニチワ", wantOK: true},
		{name: "nn end", input: "honn", wantHira: "ほん", wantKata: "ホン", wantOK: true},
		{name: "nn before y", input: "kinnyou", wantHira: "きんよう", wantKata: "キンヨウ", wantOK: true},
		{name: "apostrophe n before vowel", input: "kan'i", wantHira: "かんい", wantKata: "カンイ", wantOK: true},
		{name: "apostrophe n before y", input: "kan'ya", wantHira: "かんや", wantKata: "カンヤ", wantOK: true},
		{name: "trailing n", input: "hon", wantHira: "ほん", wantKata: "ホン", wantOK: true},
		{name: "m before b", input: "shimbun", wantHira: "しんぶん", wantKata: "シンブン", wantOK: true},
		{name: "m before p", input: "shimpai", wantHira: "しんぱい", wantKata: "シンパイ", wantOK: true},
		{name: "m before m", input: "samma", wantHira: "さんま", wantKata: "サンマ", wantOK: true},

		// Small kana and prolonged mark.
		{name: "ltu xtu", input: "ltuxtu", wantHira: "っっ", wantKata: "ッッ", wantOK: true},
		{name: "ltsu xtsu", input: "ltsuxtsu", wantHira: "っっ", wantKata: "ッッ", wantOK: true},
		{name: "small vowels l", input: "lalilulelo", wantHira: "ぁぃぅぇぉ", wantKata: "ァィゥェォ", wantOK: true},
		{name: "small vowels x", input: "xaxixuxexo", wantHira: "ぁぃぅぇぉ", wantKata: "ァィゥェォ", wantOK: true},
		{name: "small y l", input: "lyalyulyo", wantHira: "ゃゅょ", wantKata: "ャュョ", wantOK: true},
		{name: "small y x", input: "xyaxyuxyo", wantHira: "ゃゅょ", wantKata: "ャュョ", wantOK: true},
		{name: "small wa", input: "lwaxwa", wantHira: "ゎゎ", wantKata: "ヮヮ", wantOK: true},
		{name: "prolonged hyphen", input: "ra-men", wantHira: "らーめん", wantKata: "ラーメン", wantOK: true},

		// Partial prefixes and invalid inputs must return ("", false).
		{name: "empty", input: "", wantOK: false},
		{name: "whitespace", input: "   ", wantOK: false},
		{name: "partial miz", input: "miz", wantOK: false},
		{name: "partial t", input: "t", wantOK: false},
		{name: "partial ch", input: "ch", wantOK: false},
		{name: "partial ts", input: "ts", wantOK: false},
		{name: "partial sh", input: "sh", wantOK: false},
		{name: "partial ky", input: "ky", wantOK: false},
		{name: "partial kitt", input: "kitt", wantOK: false},
		{name: "partial tch", input: "tch", wantOK: false},
		{name: "partial kiny", input: "kiny", wantOK: false},
		{name: "partial shimb", input: "shimb", wantOK: false},
		{name: "partial lt", input: "lt", wantOK: false},
		{name: "english water", input: "water", wantOK: false},
		{name: "digits", input: "mizu1", wantOK: false},
		{name: "stray apostrophe", input: "a'b", wantOK: false},
		{name: "leading hyphen", input: "-a", wantOK: false},
		{name: "hyphen only", input: "-", wantOK: false},
		{name: "kanji input", input: "水", wantOK: false},
		{name: "hiragana input", input: "みず", wantOK: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			gotHira, okHira := search.RomajiToHiragana(tc.input)
			if okHira != tc.wantOK || gotHira != tc.wantHira {
				t.Errorf("RomajiToHiragana(%q) = (%q, %v), want (%q, %v)", tc.input, gotHira, okHira, tc.wantHira, tc.wantOK)
			}

			gotKata, okKata := search.RomajiToKatakana(tc.input)
			if okKata != tc.wantOK || gotKata != tc.wantKata {
				t.Errorf("RomajiToKatakana(%q) = (%q, %v), want (%q, %v)", tc.input, gotKata, okKata, tc.wantKata, tc.wantOK)
			}
		})
	}
}
