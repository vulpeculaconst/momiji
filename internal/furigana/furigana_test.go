package furigana

import (
	"reflect"
	"strings"
	"testing"

	"golang.org/x/text/unicode/norm"
)

func testLexicon() (map[string]int64, map[string][]KanjiReadingSpec) {
	ids := map[string]int64{
		"学": 1, "校": 2, "生": 3, "物": 4, "出": 5, "会": 6,
		"手": 7, "紙": 8, "人": 9, "三": 10, "一": 11, "本": 12,
		"日": 13, "記": 14, "発": 15, "表": 16, "今": 17, "大": 18,
		"二": 19, "十": 20, "歳": 21, "時": 22, "食": 23, "言": 24,
		"方": 25, "長": 26, "間": 27, "消": 28, "新": 29, "川": 30,
	}
	readings := map[string][]KanjiReadingSpec{
		"学": {
			{Type: "on", Reading: "ガク"},
			{Type: "kun", Reading: "まな", Okurigana: "ぶ"},
		},
		"校": {
			{Type: "on", Reading: "コウ"},
		},
		"生": {
			{Type: "on", Reading: "セイ"},
			{Type: "on", Reading: "ショウ"},
			{Type: "kun", Reading: "い", Okurigana: "きる"},
			{Type: "kun", Reading: "い", Okurigana: "かす"},
			{Type: "kun", Reading: "い", Okurigana: "ける"},
			{Type: "kun", Reading: "う", Okurigana: "まれる"},
			{Type: "kun", Reading: "う", Okurigana: "む"},
			{Type: "kun", Reading: "は", Okurigana: "える"},
			{Type: "kun", Reading: "なま"},
			{Type: "kun", Reading: "き"},
		},
		"物": {
			{Type: "on", Reading: "ブツ"},
			{Type: "on", Reading: "モツ"},
			{Type: "kun", Reading: "もの"},
		},
		"出": {
			{Type: "on", Reading: "シュツ"},
			{Type: "kun", Reading: "で", Okurigana: "る"},
			{Type: "kun", Reading: "だ", Okurigana: "す"},
		},
		"会": {
			{Type: "on", Reading: "カイ"},
			{Type: "kun", Reading: "あ", Okurigana: "う"},
		},
		"手": {
			{Type: "on", Reading: "シュ"},
			{Type: "kun", Reading: "て"},
		},
		"紙": {
			{Type: "on", Reading: "シ"},
			{Type: "kun", Reading: "かみ"},
		},
		"人": {
			{Type: "on", Reading: "ジン"},
			{Type: "on", Reading: "ニン"},
			{Type: "kun", Reading: "ひと"},
		},
		"三": {
			{Type: "on", Reading: "サン"},
			{Type: "kun", Reading: "み", Okurigana: "つ"},
		},
		"一": {
			{Type: "on", Reading: "イチ"},
			{Type: "on", Reading: "イツ"},
			{Type: "kun", Reading: "ひと", Okurigana: "つ"},
		},
		"本": {
			{Type: "on", Reading: "ホン"},
			{Type: "kun", Reading: "もと"},
		},
		"日": {
			{Type: "on", Reading: "ニチ"},
			{Type: "on", Reading: "ジツ"},
			{Type: "kun", Reading: "ひ"},
			{Type: "kun", Reading: "か"},
		},
		"記": {
			{Type: "on", Reading: "キ"},
			{Type: "kun", Reading: "しる", Okurigana: "す"},
		},
		"発": {
			{Type: "on", Reading: "ハツ"},
			{Type: "on", Reading: "ホツ"},
		},
		"表": {
			{Type: "on", Reading: "ヒョウ"},
			{Type: "kun", Reading: "おもて"},
			{Type: "kun", Reading: "あらわ", Okurigana: "す"},
		},
		"今": {
			{Type: "on", Reading: "コン"},
			{Type: "on", Reading: "キン"},
			{Type: "kun", Reading: "いま"},
		},
		"大": {
			{Type: "on", Reading: "ダイ"},
			{Type: "on", Reading: "タイ"},
			{Type: "kun", Reading: "おお", Okurigana: "きい"},
		},
		"二": {
			{Type: "on", Reading: "ニ"},
			{Type: "kun", Reading: "ふた", Okurigana: "つ"},
		},
		"十": {
			{Type: "on", Reading: "ジュウ"},
			{Type: "kun", Reading: "とお"},
		},
		"歳": {
			{Type: "on", Reading: "サイ"},
			{Type: "on", Reading: "セイ"},
		},
		"時": {
			{Type: "on", Reading: "ジ"},
			{Type: "kun", Reading: "とき"},
		},
		"食": {
			{Type: "on", Reading: "ショク"},
			{Type: "kun", Reading: "た", Okurigana: "べる"},
		},
		"言": {
			{Type: "on", Reading: "ゲン"},
			{Type: "kun", Reading: "い", Okurigana: "う"},
		},
		"方": {
			{Type: "on", Reading: "ホウ"},
			{Type: "kun", Reading: "かた"},
		},
		"長": {
			{Type: "on", Reading: "チョウ"},
			{Type: "kun", Reading: "なが", Okurigana: "い"},
		},
		"間": {
			{Type: "on", Reading: "カン"},
			{Type: "kun", Reading: "あいだ"},
			{Type: "kun", Reading: "ま"},
		},
		"消": {
			{Type: "on", Reading: "ショウ"},
			{Type: "kun", Reading: "け", Okurigana: "す"},
			{Type: "kun", Reading: "き", Okurigana: "える"},
		},
		"新": {
			{Type: "on", Reading: "シン"},
			{Type: "kun", Reading: "あたら", Okurigana: "しい"},
		},
		"川": {
			{Type: "on", Reading: "セン"},
			{Type: "kun", Reading: "かわ"},
		},
	}
	return ids, readings
}

func TestNormalizeReadingKana(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "katakana to hiragana", in: "ガクセイ", want: "がくせい"},
		{name: "nfd voiced katakana", in: norm.NFD.String("ガク"), want: "がく"},
		{name: "nfd voiced hiragana", in: norm.NFD.String("がく"), want: "がく"},
		{name: "trim affix punctuation", in: "-ほん・", want: "ほん"},
		{name: "trim dots and whitespace", in: "  .い.きる・ ", want: "い.きる"},
		{name: "prolonged sound mark preserved", in: "ラーメン", want: "らーめん"},
		{name: "iteration marks converted", in: "ヽヾ", want: "ゝゞ"},
		{name: "empty", in: " - ・ ", want: ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := NormalizeReadingKana(tc.in); got != tc.want {
				t.Fatalf("NormalizeReadingKana(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestAlignHeuristicLinguisticMatrix(t *testing.T) {
	t.Parallel()
	_, readings := testLexicon()

	tests := []struct {
		name          string
		form          string
		reading       string
		wantSegs      []Segment
		wantIrregular bool
	}{
		{
			name:          "onyomi compound 学生",
			form:          "学生",
			reading:       "がくせい",
			wantSegs:      []Segment{{Ruby: "学", Rt: "がく"}, {Ruby: "生", Rt: "せい"}},
			wantIrregular: false,
		},
		{
			name:          "onyomi katakana input reading",
			form:          "学生",
			reading:       "ガクセイ",
			wantSegs:      []Segment{{Ruby: "学", Rt: "がく"}, {Ruby: "生", Rt: "せい"}},
			wantIrregular: false,
		},
		{
			name:          "kun with okurigana 生きる",
			form:          "生きる",
			reading:       "いきる",
			wantSegs:      []Segment{{Ruby: "生", Rt: "い"}, {Ruby: "きる"}},
			wantIrregular: false,
		},
		{
			name:          "kun compound with internal okurigana 生き物",
			form:          "生き物",
			reading:       "いきもの",
			wantSegs:      []Segment{{Ruby: "生", Rt: "い"}, {Ruby: "き"}, {Ruby: "物", Rt: "もの"}},
			wantIrregular: false,
		},
		{
			name:          "kun 生かす",
			form:          "生かす",
			reading:       "いかす",
			wantSegs:      []Segment{{Ruby: "生", Rt: "い"}, {Ruby: "かす"}},
			wantIrregular: false,
		},
		{
			name:          "kun 生まれる",
			form:          "生まれる",
			reading:       "うまれる",
			wantSegs:      []Segment{{Ruby: "生", Rt: "う"}, {Ruby: "まれる"}},
			wantIrregular: false,
		},
		{
			name:          "kun 生む",
			form:          "生む",
			reading:       "うむ",
			wantSegs:      []Segment{{Ruby: "生", Rt: "う"}, {Ruby: "む"}},
			wantIrregular: false,
		},
		{
			name:          "godan renyokei 出会い",
			form:          "出会い",
			reading:       "であい",
			wantSegs:      []Segment{{Ruby: "出", Rt: "で"}, {Ruby: "会", Rt: "あ"}, {Ruby: "い"}},
			wantIrregular: false,
		},
		{
			name:          "duplicate literal kana anchor 言い方",
			form:          "言い方",
			reading:       "いいかた",
			wantSegs:      []Segment{{Ruby: "言", Rt: "い"}, {Ruby: "い"}, {Ruby: "方", Rt: "かた"}},
			wantIrregular: false,
		},
		{
			name:          "ambiguous literal kana anchor 長い間",
			form:          "長い間",
			reading:       "ながいあいだ",
			wantSegs:      []Segment{{Ruby: "長", Rt: "なが"}, {Ruby: "い"}, {Ruby: "間", Rt: "あいだ"}},
			wantIrregular: false,
		},
		{
			name:          "mixed katakana literal 消しゴム",
			form:          "消しゴム",
			reading:       "けしごむ",
			wantSegs:      []Segment{{Ruby: "消", Rt: "け"}, {Ruby: "しゴム"}},
			wantIrregular: false,
		},
		{
			name:          "rendaku 手紙",
			form:          "手紙",
			reading:       "てがみ",
			wantSegs:      []Segment{{Ruby: "手", Rt: "て"}, {Ruby: "紙", Rt: "がみ"}},
			wantIrregular: false,
		},
		{
			name:          "rendaku reduplication 人々",
			form:          "人々",
			reading:       "ひとびと",
			wantSegs:      []Segment{{Ruby: "人", Rt: "ひと"}, {Ruby: "々", Rt: "びと"}},
			wantIrregular: false,
		},
		{
			name:          "rendaku reduplication 日々",
			form:          "日々",
			reading:       "ひび",
			wantSegs:      []Segment{{Ruby: "日", Rt: "ひ"}, {Ruby: "々", Rt: "び"}},
			wantIrregular: false,
		},
		{
			name:          "rendaku reduplication 時々",
			form:          "時々",
			reading:       "ときどき",
			wantSegs:      []Segment{{Ruby: "時", Rt: "とき"}, {Ruby: "々", Rt: "どき"}},
			wantIrregular: false,
		},
		{
			name:          "rendaku counter 三本",
			form:          "三本",
			reading:       "さんぼん",
			wantSegs:      []Segment{{Ruby: "三", Rt: "さん"}, {Ruby: "本", Rt: "ぼん"}},
			wantIrregular: false,
		},
		{
			name:          "sokuonbin + handakuon 一本",
			form:          "一本",
			reading:       "いっぽん",
			wantSegs:      []Segment{{Ruby: "一", Rt: "いっ"}, {Ruby: "本", Rt: "ぽん"}},
			wantIrregular: false,
		},
		{
			name:          "sokuonbin 学校",
			form:          "学校",
			reading:       "がっこう",
			wantSegs:      []Segment{{Ruby: "学", Rt: "がっ"}, {Ruby: "校", Rt: "こう"}},
			wantIrregular: false,
		},
		{
			name:          "sokuonbin 日記",
			form:          "日記",
			reading:       "にっき",
			wantSegs:      []Segment{{Ruby: "日", Rt: "にっ"}, {Ruby: "記", Rt: "き"}},
			wantIrregular: false,
		},
		{
			name:          "sokuonbin 一生",
			form:          "一生",
			reading:       "いっしょう",
			wantSegs:      []Segment{{Ruby: "一", Rt: "いっ"}, {Ruby: "生", Rt: "しょう"}},
			wantIrregular: false,
		},
		{
			name:          "sokuonbin + handakuon 発表",
			form:          "発表",
			reading:       "はっぴょう",
			wantSegs:      []Segment{{Ruby: "発", Rt: "はっ"}, {Ruby: "表", Rt: "ぴょう"}},
			wantIrregular: false,
		},
		{
			name:          "multi-reading vocab 一日 regular",
			form:          "一日",
			reading:       "いちにち",
			wantSegs:      []Segment{{Ruby: "一", Rt: "いち"}, {Ruby: "日", Rt: "にち"}},
			wantIrregular: false,
		},
		{
			name:          "multi-reading vocab 一日 irregular",
			form:          "一日",
			reading:       "ついたち",
			wantSegs:      []Segment{{Ruby: "一日", Rt: "ついたち"}},
			wantIrregular: true,
		},
		{
			name:          "jukujikun 今日",
			form:          "今日",
			reading:       "きょう",
			wantSegs:      []Segment{{Ruby: "今日", Rt: "きょう"}},
			wantIrregular: true,
		},
		{
			name:          "jukujikun 大人",
			form:          "大人",
			reading:       "おとな",
			wantSegs:      []Segment{{Ruby: "大人", Rt: "おとな"}},
			wantIrregular: true,
		},
		{
			name:          "jukujikun 二十歳",
			form:          "二十歳",
			reading:       "はたち",
			wantSegs:      []Segment{{Ruby: "二十歳", Rt: "はたち"}},
			wantIrregular: true,
		},
		{
			name:          "kana-only hiragana",
			form:          "ありがとう",
			reading:       "ありがとう",
			wantSegs:      []Segment{{Ruby: "ありがとう"}},
			wantIrregular: false,
		},
		{
			name:          "kana-only katakana",
			form:          "ラーメン",
			reading:       "らーめん",
			wantSegs:      []Segment{{Ruby: "ラーメン"}},
			wantIrregular: false,
		},
		{
			name:          "failed kana anchor fallback",
			form:          "生る",
			reading:       "いかす",
			wantSegs:      []Segment{{Ruby: "生る", Rt: "いかす"}},
			wantIrregular: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			gotSegs, gotIrreg := AlignHeuristic(tc.form, tc.reading, readings)
			if gotIrreg != tc.wantIrregular {
				t.Fatalf("AlignHeuristic(%q, %q) irregular = %v, want %v (segs=%+v)", tc.form, tc.reading, gotIrreg, tc.wantIrregular, gotSegs)
			}
			if !reflect.DeepEqual(gotSegs, tc.wantSegs) {
				t.Fatalf("AlignHeuristic(%q, %q) segs = %+v, want %+v", tc.form, tc.reading, gotSegs, tc.wantSegs)
			}
		})
	}
}

func TestAlignHeuristicLongKanjiRunBound(t *testing.T) {
	t.Parallel()
	_, readings := testLexicon()

	// Exactly 16 kanji: solvable by DP.
	form16 := strings.Repeat("学", MaxHeuristicKanjiRun)
	reading16 := strings.Repeat("がく", MaxHeuristicKanjiRun)
	segs16, irreg16 := AlignHeuristic(form16, reading16, readings)
	if irreg16 || len(segs16) != MaxHeuristicKanjiRun {
		t.Fatalf("expected 16-kanji run to align cleanly, got len=%d irregular=%v", len(segs16), irreg16)
	}

	// 17 kanji: exceeds MaxHeuristicKanjiRun, emits single whole-run irregular segment.
	form17 := strings.Repeat("学", MaxHeuristicKanjiRun+1)
	reading17 := strings.Repeat("がく", MaxHeuristicKanjiRun+1)
	segs17, irreg17 := AlignHeuristic(form17, reading17, readings)
	want17 := []Segment{{Ruby: form17, Rt: reading17}}
	if !irreg17 || !reflect.DeepEqual(segs17, want17) {
		t.Fatalf("expected 17-kanji run whole-run irregular fallback, got segs=%+v irregular=%v", segs17, irreg17)
	}

	// 17 kanji surrounded by kana: anchors kana and keeps the 17-kanji run as one irregular segment.
	wrappedForm := "お" + form17 + "り"
	wrappedReading := "お" + reading17 + "り"
	segsWrapped, irregWrapped := AlignHeuristic(wrappedForm, wrappedReading, readings)
	wantWrapped := []Segment{{Ruby: "お"}, {Ruby: form17, Rt: reading17}, {Ruby: "り"}}
	if !irregWrapped || !reflect.DeepEqual(segsWrapped, wantWrapped) {
		t.Fatalf("wrapped 17-kanji run got segs=%+v irregular=%v, want %+v true", segsWrapped, irregWrapped, wantWrapped)
	}
}

func TestExtractKanjiReadingsMatrix(t *testing.T) {
	t.Parallel()
	ids, readings := testLexicon()

	tests := []struct {
		name          string
		segments      []Segment
		want          []AlignedKanjiReading
		wantIrregular bool
	}{
		{
			name: "onyomi 学生",
			segments: []Segment{
				{Ruby: "学", Rt: "がく"},
				{Ruby: "生", Rt: "せい"},
			},
			want: []AlignedKanjiReading{
				{KanjiID: ids["学"], CharIndex: 0, ReadingKana: "がく", ReadingNorm: "がく", Okurigana: "", ReadingType: "on", IsIrregular: false},
				{KanjiID: ids["生"], CharIndex: 1, ReadingKana: "せい", ReadingNorm: "せい", Okurigana: "", ReadingType: "on", IsIrregular: false},
			},
		},
		{
			name: "okurigana exact 生きる",
			segments: []Segment{
				{Ruby: "生", Rt: "い"},
				{Ruby: "きる"},
			},
			want: []AlignedKanjiReading{
				{KanjiID: ids["生"], CharIndex: 0, ReadingKana: "い", ReadingNorm: "い", Okurigana: "きる", ReadingType: "kun", IsIrregular: false},
			},
		},
		{
			name: "okurigana prefix 生き物",
			segments: []Segment{
				{Ruby: "生", Rt: "い"},
				{Ruby: "き"},
				{Ruby: "物", Rt: "もの"},
			},
			want: []AlignedKanjiReading{
				{KanjiID: ids["生"], CharIndex: 0, ReadingKana: "い", ReadingNorm: "い", Okurigana: "きる", ReadingType: "kun", IsIrregular: false},
				{KanjiID: ids["物"], CharIndex: 2, ReadingKana: "もの", ReadingNorm: "もの", Okurigana: "", ReadingType: "kun", IsIrregular: false},
			},
		},
		{
			name: "okurigana disambiguation 生かす",
			segments: []Segment{
				{Ruby: "生", Rt: "い"},
				{Ruby: "かす"},
			},
			want: []AlignedKanjiReading{
				{KanjiID: ids["生"], CharIndex: 0, ReadingKana: "い", ReadingNorm: "い", Okurigana: "かす", ReadingType: "kun", IsIrregular: false},
			},
		},
		{
			name: "okurigana prefix 生まれる",
			segments: []Segment{
				{Ruby: "生", Rt: "う"},
				{Ruby: "まれる"},
			},
			want: []AlignedKanjiReading{
				{KanjiID: ids["生"], CharIndex: 0, ReadingKana: "う", ReadingNorm: "う", Okurigana: "まれる", ReadingType: "kun", IsIrregular: false},
			},
		},
		{
			name: "okurigana prefix 生まれ",
			segments: []Segment{
				{Ruby: "生", Rt: "う"},
				{Ruby: "まれ"},
			},
			want: []AlignedKanjiReading{
				{KanjiID: ids["生"], CharIndex: 0, ReadingKana: "う", ReadingNorm: "う", Okurigana: "まれる", ReadingType: "kun", IsIrregular: false},
			},
		},
		{
			name: "okurigana exact 生む",
			segments: []Segment{
				{Ruby: "生", Rt: "う"},
				{Ruby: "む"},
			},
			want: []AlignedKanjiReading{
				{KanjiID: ids["生"], CharIndex: 0, ReadingKana: "う", ReadingNorm: "う", Okurigana: "む", ReadingType: "kun", IsIrregular: false},
			},
		},
		{
			name: "godan renyokei 出会い",
			segments: []Segment{
				{Ruby: "出", Rt: "で"},
				{Ruby: "会", Rt: "あ"},
				{Ruby: "い"},
			},
			want: []AlignedKanjiReading{
				{KanjiID: ids["出"], CharIndex: 0, ReadingKana: "で", ReadingNorm: "で", Okurigana: "", ReadingType: "kun", IsIrregular: false},
				{KanjiID: ids["会"], CharIndex: 1, ReadingKana: "あ", ReadingNorm: "あ", Okurigana: "う", ReadingType: "kun", IsIrregular: false},
			},
		},
		{
			name: "mixed katakana literal okurigana 消しゴム",
			segments: []Segment{
				{Ruby: "消", Rt: "け"},
				{Ruby: "しゴム"},
			},
			want: []AlignedKanjiReading{
				{KanjiID: ids["消"], CharIndex: 0, ReadingKana: "け", ReadingNorm: "け", Okurigana: "す", ReadingType: "kun", IsIrregular: false},
			},
		},
		{
			name: "adjective inflection 新しさ",
			segments: []Segment{
				{Ruby: "新", Rt: "あたら"},
				{Ruby: "しさ"},
			},
			want: []AlignedKanjiReading{
				{KanjiID: ids["新"], CharIndex: 0, ReadingKana: "あたら", ReadingNorm: "あたら", Okurigana: "しい", ReadingType: "kun", IsIrregular: false},
			},
		},
		{
			name: "rendaku 手紙",
			segments: []Segment{
				{Ruby: "手", Rt: "て"},
				{Ruby: "紙", Rt: "がみ"},
			},
			want: []AlignedKanjiReading{
				{KanjiID: ids["手"], CharIndex: 0, ReadingKana: "て", ReadingNorm: "て", ReadingType: "kun", IsIrregular: false},
				{KanjiID: ids["紙"], CharIndex: 1, ReadingKana: "がみ", ReadingNorm: "かみ", ReadingType: "kun", IsIrregular: false},
			},
		},
		{
			name: "rendaku counter 三本",
			segments: []Segment{
				{Ruby: "三", Rt: "さん"},
				{Ruby: "本", Rt: "ぼん"},
			},
			want: []AlignedKanjiReading{
				{KanjiID: ids["三"], CharIndex: 0, ReadingKana: "さん", ReadingNorm: "さん", ReadingType: "on", IsIrregular: false},
				{KanjiID: ids["本"], CharIndex: 1, ReadingKana: "ぼん", ReadingNorm: "ほん", ReadingType: "on", IsIrregular: false},
			},
		},
		{
			name: "sokuonbin + handakuon 一本",
			segments: []Segment{
				{Ruby: "一", Rt: "いっ"},
				{Ruby: "本", Rt: "ぽん"},
			},
			want: []AlignedKanjiReading{
				{KanjiID: ids["一"], CharIndex: 0, ReadingKana: "いっ", ReadingNorm: "いち", ReadingType: "on", IsIrregular: false},
				{KanjiID: ids["本"], CharIndex: 1, ReadingKana: "ぽん", ReadingNorm: "ほん", ReadingType: "on", IsIrregular: false},
			},
		},
		{
			name: "sokuonbin 学校",
			segments: []Segment{
				{Ruby: "学", Rt: "がっ"},
				{Ruby: "校", Rt: "こう"},
			},
			want: []AlignedKanjiReading{
				{KanjiID: ids["学"], CharIndex: 0, ReadingKana: "がっ", ReadingNorm: "がく", ReadingType: "on", IsIrregular: false},
				{KanjiID: ids["校"], CharIndex: 1, ReadingKana: "こう", ReadingNorm: "こう", ReadingType: "on", IsIrregular: false},
			},
		},
		{
			name: "sokuonbin 日記",
			segments: []Segment{
				{Ruby: "日", Rt: "にっ"},
				{Ruby: "記", Rt: "き"},
			},
			want: []AlignedKanjiReading{
				{KanjiID: ids["日"], CharIndex: 0, ReadingKana: "にっ", ReadingNorm: "にち", ReadingType: "on", IsIrregular: false},
				{KanjiID: ids["記"], CharIndex: 1, ReadingKana: "き", ReadingNorm: "き", ReadingType: "on", IsIrregular: false},
			},
		},
		{
			name: "sokuonbin 一生",
			segments: []Segment{
				{Ruby: "一", Rt: "いっ"},
				{Ruby: "生", Rt: "しょう"},
			},
			want: []AlignedKanjiReading{
				{KanjiID: ids["一"], CharIndex: 0, ReadingKana: "いっ", ReadingNorm: "いち", ReadingType: "on", IsIrregular: false},
				{KanjiID: ids["生"], CharIndex: 1, ReadingKana: "しょう", ReadingNorm: "しょう", ReadingType: "on", IsIrregular: false},
			},
		},
		{
			name: "sokuonbin + handakuon 発表",
			segments: []Segment{
				{Ruby: "発", Rt: "はっ"},
				{Ruby: "表", Rt: "ぴょう"},
			},
			want: []AlignedKanjiReading{
				{KanjiID: ids["発"], CharIndex: 0, ReadingKana: "はっ", ReadingNorm: "はつ", ReadingType: "on", IsIrregular: false},
				{KanjiID: ids["表"], CharIndex: 1, ReadingKana: "ぴょう", ReadingNorm: "ひょう", ReadingType: "on", IsIrregular: false},
			},
		},
		{
			name: "reduplication split 人々",
			segments: []Segment{
				{Ruby: "人", Rt: "ひと"},
				{Ruby: "々", Rt: "びと"},
			},
			want: []AlignedKanjiReading{
				{KanjiID: ids["人"], CharIndex: 0, ReadingKana: "ひと", ReadingNorm: "ひと", ReadingType: "kun", IsIrregular: false},
				{KanjiID: ids["人"], CharIndex: 1, ReadingKana: "びと", ReadingNorm: "ひと", ReadingType: "kun", IsIrregular: false},
			},
		},
		{
			name: "reduplication merged 人々",
			segments: []Segment{
				{Ruby: "人々", Rt: "ひとびと"},
			},
			want: []AlignedKanjiReading{
				{KanjiID: ids["人"], CharIndex: 0, ReadingKana: "ひと", ReadingNorm: "ひと", ReadingType: "kun", IsIrregular: false},
				{KanjiID: ids["人"], CharIndex: 1, ReadingKana: "びと", ReadingNorm: "ひと", ReadingType: "kun", IsIrregular: false},
			},
		},
		{
			name: "reduplication merged 日々",
			segments: []Segment{
				{Ruby: "日々", Rt: "ひび"},
			},
			want: []AlignedKanjiReading{
				{KanjiID: ids["日"], CharIndex: 0, ReadingKana: "ひ", ReadingNorm: "ひ", ReadingType: "kun", IsIrregular: false},
				{KanjiID: ids["日"], CharIndex: 1, ReadingKana: "び", ReadingNorm: "ひ", ReadingType: "kun", IsIrregular: false},
			},
		},
		{
			name: "reduplication merged 時々",
			segments: []Segment{
				{Ruby: "時々", Rt: "ときどき"},
			},
			want: []AlignedKanjiReading{
				{KanjiID: ids["時"], CharIndex: 0, ReadingKana: "とき", ReadingNorm: "とき", ReadingType: "kun", IsIrregular: false},
				{KanjiID: ids["時"], CharIndex: 1, ReadingKana: "どき", ReadingNorm: "とき", ReadingType: "kun", IsIrregular: false},
			},
		},
		{
			name: "jukujikun 今日",
			segments: []Segment{
				{Ruby: "今日", Rt: "きょう"},
			},
			want: []AlignedKanjiReading{
				{KanjiID: ids["今"], CharIndex: 0, ReadingKana: "きょう", ReadingNorm: "きょう", ReadingType: "", IsIrregular: true},
				{KanjiID: ids["日"], CharIndex: 1, ReadingKana: "きょう", ReadingNorm: "きょう", ReadingType: "", IsIrregular: true},
			},
			wantIrregular: true,
		},
		{
			name: "jukujikun 大人",
			segments: []Segment{
				{Ruby: "大人", Rt: "おとな"},
			},
			want: []AlignedKanjiReading{
				{KanjiID: ids["大"], CharIndex: 0, ReadingKana: "おとな", ReadingNorm: "おとな", ReadingType: "", IsIrregular: true},
				{KanjiID: ids["人"], CharIndex: 1, ReadingKana: "おとな", ReadingNorm: "おとな", ReadingType: "", IsIrregular: true},
			},
			wantIrregular: true,
		},
		{
			name: "jukujikun 二十歳",
			segments: []Segment{
				{Ruby: "二十歳", Rt: "はたち"},
			},
			want: []AlignedKanjiReading{
				{KanjiID: ids["二"], CharIndex: 0, ReadingKana: "はたち", ReadingNorm: "はたち", ReadingType: "", IsIrregular: true},
				{KanjiID: ids["十"], CharIndex: 1, ReadingKana: "はたち", ReadingNorm: "はたち", ReadingType: "", IsIrregular: true},
				{KanjiID: ids["歳"], CharIndex: 2, ReadingKana: "はたち", ReadingNorm: "はたち", ReadingType: "", IsIrregular: true},
			},
			wantIrregular: true,
		},
		{
			name: "unmatched single kanji reading marked irregular",
			segments: []Segment{
				{Ruby: "川", Rt: "ぞう"},
			},
			want: []AlignedKanjiReading{
				{KanjiID: ids["川"], CharIndex: 0, ReadingKana: "ぞう", ReadingNorm: "ぞう", ReadingType: "", IsIrregular: true},
			},
			wantIrregular: true,
		},
		{
			name: "kana-only word produces empty alignment",
			segments: []Segment{
				{Ruby: "ありがとう"},
			},
			want:          nil,
			wantIrregular: false,
		},
		{
			name: "empty segments",
			want: nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, gotIrreg := ExtractKanjiReadings(tc.segments, ids, readings)
			if gotIrreg != tc.wantIrregular {
				t.Fatalf("ExtractKanjiReadings(%+v) irregular = %v, want %v (got=%+v)", tc.segments, gotIrreg, tc.wantIrregular, got)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("ExtractKanjiReadings(%+v) =\n  %+v\nwant\n  %+v", tc.segments, got, tc.want)
			}
		})
	}
}

func TestExtractKanjiReadingsYotsuganaAndEdgeCases(t *testing.T) {
	t.Parallel()

	// Unmatched kun okurigana falls back to literal trailing kana.
	ids := map[string]int64{"生": 3, "食": 23}
	partialReadings := map[string][]KanjiReadingSpec{
		"生": {{Type: "kun", Reading: "い"}},
		"食": {{Type: "on", Reading: "ショク"}},
	}
	got, irreg := ExtractKanjiReadings([]Segment{{Ruby: "生", Rt: "い"}, {Ruby: "ば"}}, ids, partialReadings)
	if irreg || len(got) != 1 || got[0].Okurigana != "ば" || got[0].ReadingType != "kun" {
		t.Fatalf("expected literal okurigana fallback, got %+v irreg=%v", got, irreg)
	}

	// On'yomi followed by literal kana (e.g. suru verb) must not attach okurigana.
	gotOn, irregOn := ExtractKanjiReadings([]Segment{{Ruby: "食", Rt: "しょく"}, {Ruby: "する"}}, ids, partialReadings)
	if irregOn || len(gotOn) != 1 || gotOn[0].Okurigana != "" || gotOn[0].ReadingType != "on" {
		t.Fatalf("expected empty okurigana for on'yomi, got %+v irreg=%v", gotOn, irregOn)
	}

	// Missing rt on kanji-bearing segment marks irregular and emits no invalid empty-reading row.
	gotEmpty, irregEmpty := ExtractKanjiReadings([]Segment{{Ruby: "生", Rt: ""}}, ids, partialReadings)
	if !irregEmpty || len(gotEmpty) != 0 {
		t.Fatalf("expected irregular empty result for blank rt, got %+v irreg=%v", gotEmpty, irregEmpty)
	}

	// Kanji absent from kanjiIDByChar is skipped without error while preserving char indices.
	subsetIDs := map[string]int64{"物": 4}
	_, allReadings := testLexicon()
	gotSubset, irregSubset := ExtractKanjiReadings([]Segment{
		{Ruby: "生", Rt: "い"},
		{Ruby: "き"},
		{Ruby: "物", Rt: "もの"},
	}, subsetIDs, allReadings)
	if irregSubset || len(gotSubset) != 1 || gotSubset[0].KanjiID != 4 || gotSubset[0].CharIndex != 2 {
		t.Fatalf("expected only 物 at CharIndex 2, got %+v irreg=%v", gotSubset, irregSubset)
	}
}
