package lexiconsync

import (
	"bytes"
	"compress/gzip"
	"strings"
	"testing"
)

const sampleJMdictXML = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE JMdict [
<!ENTITY n "noun (common) (futsuumeishi)">
<!ENTITY arch "archaic">
<!ENTITY obsc "obscure term">
<!ENTITY vulg "vulgar expression or word">
<!ENTITY rK "rarely used kanji form">
<!ENTITY sK "search-only kanji form">
<!ENTITY oK "word containing out-dated kanji or kanji usage">
<!ENTITY iK "word containing irregular kanji usage">
<!ENTITY ateji "ateji (phonetic) reading">
<!ENTITY uk "word usually written using kana alone">
]>
<JMdict>
<entry>
  <ent_seq>1370260</ent_seq>
  <k_ele>
    <keb>水</keb>
    <ke_pri>ichi1</ke_pri>
  </k_ele>
  <r_ele>
    <reb>みず</reb>
    <re_pri>ichi1</re_pri>
  </r_ele>
  <sense>
    <pos>&n;</pos>
    <gloss>water</gloss>
    <gloss xml:lang="ger">Wasser</gloss>
    <gloss xml:lang="ger">kaltes Wasser</gloss>
    <gloss xml:lang="fre">eau</gloss>
  </sense>
  <sense>
    <pos>&n;</pos>
    <misc>&arch;</misc>
    <gloss xml:lang="ger">veraltetes Wasser</gloss>
  </sense>
</entry>
<entry>
  <ent_seq>1370250</ent_seq>
  <k_ele>
    <keb>水</keb>
  </k_ele>
  <r_ele>
    <reb>みず</reb>
  </r_ele>
  <sense>
    <misc>&uk;</misc>
    <gloss xml:lang="ger">Flüssigkeit</gloss>
  </sense>
</entry>
<entry>
  <ent_seq>1370270</ent_seq>
  <k_ele>
    <keb>水</keb>
    <ke_pri>nf01</ke_pri>
  </k_ele>
  <r_ele>
    <reb>スイ</reb>
  </r_ele>
  <sense>
    <gloss xml:lang="ger">Mittwoch</gloss>
    <gloss xml:lang="ger">Wasser</gloss>
  </sense>
</entry>
<entry>
  <ent_seq>1000001</ent_seq>
  <k_ele>
    <keb>氷水</keb>
    <ke_pri>ichi1</ke_pri>
  </k_ele>
  <r_ele>
    <reb>こおりみず</reb>
  </r_ele>
  <sense>
    <gloss xml:lang="ger">Eiswasser</gloss>
  </sense>
</entry>
<entry>
  <ent_seq>1000002</ent_seq>
  <k_ele>
    <keb>山</keb>
    <ke_inf>&rK;</ke_inf>
  </k_ele>
  <r_ele>
    <reb>やま</reb>
  </r_ele>
  <sense>
    <gloss xml:lang="ger">seltener Berg</gloss>
  </sense>
</entry>
<entry>
  <ent_seq>1000003</ent_seq>
  <k_ele>
    <keb>山</keb>
    <ke_pri>news1</ke_pri>
  </k_ele>
  <k_ele>
    <keb>嶽</keb>
    <ke_inf>&sK;</ke_inf>
  </k_ele>
  <r_ele>
    <reb>やま</reb>
  </r_ele>
  <sense>
    <stagk>嶽</stagk>
    <gloss xml:lang="ger">nur für 嶽</gloss>
  </sense>
  <sense>
    <gloss xml:lang="ger">Berg</gloss>
    <gloss xml:lang="ger">Gipfel</gloss>
  </sense>
  <sense>
    <misc>&vulg;</misc>
    <gloss xml:lang="ger">vulgärer Berg</gloss>
  </sense>
</entry>
<entry>
  <ent_seq>1000004</ent_seq>
  <k_ele>
    <keb>海</keb>
    <ke_pri>ichi1</ke_pri>
  </k_ele>
  <r_ele>
    <reb>うみ</reb>
  </r_ele>
  <sense>
    <gloss xml:lang="ger">Meer</gloss>
    <gloss xml:lang="ger">Ozean</gloss>
    <gloss xml:lang="ger">See</gloss>
    <gloss xml:lang="ger">Gewässer</gloss>
    <gloss xml:lang="ger">Ozeanwasser</gloss>
    <gloss xml:lang="ger">Meeresfläche</gloss>
    <gloss xml:lang="ger">Weite</gloss>
    <gloss xml:lang="ger">Flut</gloss>
    <gloss xml:lang="ger">Überfluss</gloss>
  </sense>
</entry>
<entry>
  <ent_seq>1000005</ent_seq>
  <k_ele>
    <keb>火</keb>
    <ke_pri>ichi1</ke_pri>
  </k_ele>
  <r_ele>
    <reb>ほのお</reb>
  </r_ele>
  <sense>
    <gloss xml:lang="ger">unpassende Lesung</gloss>
  </sense>
</entry>
</JMdict>`

func TestParseJMdictGermanKanji_DTDFilteringRankingAndReadingMatch(t *testing.T) {
	t.Parallel()
	targets := BuildKanjiReadingIndex([]ParsedKanji{
		{
			Character: "水",
			Readings: []ParsedReading{
				{Type: "on", Reading: "スイ"},
				{Type: "kun", Reading: "みず"},
			},
		},
		{
			Character: "山",
			Readings: []ParsedReading{
				{Type: "kun", Reading: "やま"},
			},
		},
		{
			Character: "海",
			Readings: []ParsedReading{
				{Type: "kun", Reading: "うみ"},
			},
		},
		{
			Character: "火",
			Readings: []ParsedReading{
				{Type: "kun", Reading: "ひ"},
			},
		},
	})

	var gzBuf bytes.Buffer
	zw := gzip.NewWriter(&gzBuf)
	if _, err := zw.Write([]byte(sampleJMdictXML)); err != nil {
		t.Fatalf("gzip write: %v", err)
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("gzip close: %v", err)
	}

	got, err := ParseJMdictGermanKanji(gzBuf.Bytes(), targets)
	if err != nil {
		t.Fatalf("ParseJMdictGermanKanji(gzip): %v", err)
	}

	// 水: ichi1 entry (Wasser, kaltes Wasser) -> nf01 entry (Mittwoch; Wasser deduped) -> uk entry (Flüssigkeit)
	water := got["水"]
	wantWater := []string{"Wasser", "kaltes Wasser", "Mittwoch", "Flüssigkeit"}
	if len(water) != len(wantWater) {
		t.Fatalf("水 meanings = %+v, want %v", water, wantWater)
	}
	for i, w := range wantWater {
		if water[i].Text != w || water[i].Locale != "de" || water[i].SortOrder != i || water[i].IsPrimary != (i == 0) {
			t.Errorf("水[%d] = %+v, want text=%q primary=%v", i, water[i], w, i == 0)
		}
	}

	// 山: rK entry skipped, sK 嶽 and stagk 嶽 skipped, vulg skipped -> [Berg, Gipfel]
	mountain := got["山"]
	if len(mountain) != 2 || mountain[0].Text != "Berg" || mountain[1].Text != "Gipfel" {
		t.Fatalf("山 meanings = %+v, want [Berg, Gipfel]", mountain)
	}

	// 海: capped at maxJMdictMeaningsPerKanji (8)
	sea := got["海"]
	if len(sea) != maxJMdictMeaningsPerKanji || sea[0].Text != "Meer" || sea[7].Text != "Flut" {
		t.Fatalf("海 meanings len=%d got=%+v", len(sea), sea)
	}

	// 火: reading ほのお does not match ひ -> excluded
	if len(got["火"]) != 0 {
		t.Fatalf("expected 火 with non-matching reading to be excluded, got %+v", got["火"])
	}
}

func TestParseJMdictGermanKanji_MissingRootAndErrors(t *testing.T) {
	t.Parallel()
	if _, err := ParseJMdictGermanKanji([]byte(`<other/>`), nil); err == nil || !strings.Contains(err.Error(), "missing <JMdict>") {
		t.Fatalf("expected missing <JMdict> error, got %v", err)
	}
	if _, err := ParseJMdictGermanKanji([]byte(`<JMdict><entry>`), nil); err == nil {
		t.Fatalf("expected malformed XML error")
	}
}

func TestParseJMdictStream_VocabScopesAndLinguisticRules(t *testing.T) {
	t.Parallel()
	xmlData := `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE JMdict [
<!ENTITY n "noun (common) (futsuumeishi)">
<!ENTITY v1 "Ichidan verb">
<!ENTITY vt "transitive verb">
<!ENTITY abbr "abbreviation">
<!ENTITY uk "word usually written using kana alone">
<!ENTITY sK "search-only kanji form">
<!ENTITY sk "search-only kana form">
<!ENTITY rK "rarely used kanji form">
]>
<JMdict>
<entry>
  <ent_seq>1358280</ent_seq>
  <k_ele><keb>食べる</keb><ke_pri>ichi1</ke_pri><ke_pri>nf02</ke_pri></k_ele>
  <k_ele><keb>喰べる</keb><ke_inf>&sK;</ke_inf></k_ele>
  <r_ele><reb>たべる</reb><re_pri>ichi1</re_pri></r_ele>
  <sense>
    <pos>&v1;</pos>
    <pos>&vt;</pos>
    <gloss>to eat</gloss>
    <gloss g_type="expl">to consume food</gloss>
    <gloss xml:lang="ger">essen</gloss>
  </sense>
  <sense>
    <gloss>to live on</gloss>
    <gloss xml:lang="ger">leben von</gloss>
  </sense>
</entry>
<entry>
  <ent_seq>1046740</ent_seq>
  <r_ele><reb>コーヒー</reb><re_pri>gai1</re_pri></r_ele>
  <sense>
    <pos>&n;</pos>
    <gloss>coffee</gloss>
    <gloss xml:lang="ger">Kaffee</gloss>
  </sense>
</entry>
<entry>
  <ent_seq>1000220</ent_seq>
  <k_ele><keb>有り難う</keb><ke_inf>&rK;</ke_inf></k_ele>
  <r_ele><reb>ありがとう</reb><re_pri>ichi1</re_pri></r_ele>
  <sense>
    <misc>&uk;</misc>
    <gloss>thank you</gloss>
  </sense>
</entry>
<entry>
  <ent_seq>9000001</ent_seq>
  <k_ele><keb>稀語</keb></k_ele>
  <r_ele><reb>まれご</reb></r_ele>
  <sense>
    <pos>&n;</pos>
    <misc>&abbr;</misc>
    <gloss>rare abbreviation word</gloss>
  </sense>
</entry>
<entry>
  <ent_seq>9000002</ent_seq>
  <k_ele><keb>猫</keb><ke_pri>ichi1</ke_pri></k_ele>
  <r_ele><reb>ねこ</reb><re_pri>ichi1</re_pri></r_ele>
  <r_ele><reb>ネコ</reb><re_nokanji/></r_ele>
  <sense>
    <pos>&n;</pos>
    <gloss>cat</gloss>
  </sense>
</entry>
</JMdict>`

	var common []ParsedVocab
	if _, err := ParseJMdictStream([]byte(xmlData), nil, VocabScopeCommon, 2, func(batch []ParsedVocab) error {
		common = append(common, batch...)
		return nil
	}); err != nil {
		t.Fatalf("ParseJMdictStream(common): %v", err)
	}
	if len(common) != 4 {
		t.Fatalf("common count = %d, want 4 (eat, coffee, arigatou, cat): %+v", len(common), common)
	}

	// Verify 食べる: nf02 -> 501, inherited <pos> on sense 2, sK separated, expl flagged.
	eat := common[0]
	if eat.DisplayForm != "食べる" || eat.PrimaryReading != "たべる" || eat.UsuallyKana || !eat.IsCommon {
		t.Fatalf("unexpected eat header: %+v", eat)
	}
	if eat.FrequencyRank == nil || *eat.FrequencyRank != 501 {
		t.Fatalf("eat freq = %v, want 501", eat.FrequencyRank)
	}
	if len(eat.Forms) != 2 || !eat.Forms[0].IsPrimary || !eat.Forms[1].IsSearchOnly {
		t.Fatalf("eat forms = %+v", eat.Forms)
	}
	if len(eat.Senses) != 2 {
		t.Fatalf("eat senses len = %d, want 2", len(eat.Senses))
	}
	// Sense 2 inherits v1, vt from sense 1.
	var s2POS []string
	for _, tg := range eat.Senses[1].Tags {
		if tg.Kind == "pos" {
			s2POS = append(s2POS, tg.Code)
		}
	}
	if len(s2POS) != 2 || s2POS[0] != "v1" || s2POS[1] != "vt" {
		t.Fatalf("sense 2 inherited POS = %v, want [v1 vt]", s2POS)
	}
	if !eat.Senses[0].Glosses[1].IsExpl {
		t.Fatalf("expected second gloss to have IsExpl=true: %+v", eat.Senses[0].Glosses)
	}

	// Verify gai1 katakana loanword included in common.
	if common[1].DisplayForm != "コーヒー" || !common[1].UsuallyKana || !common[1].IsCommon {
		t.Fatalf("unexpected loanword: %+v", common[1])
	}

	// Verify rK + uk -> usuallyKana + kana-first displayForm.
	if common[2].DisplayForm != "ありがとう" || !common[2].UsuallyKana {
		t.Fatalf("unexpected ありがとう: %+v", common[2])
	}

	// Verify re_nokanji on ネコ.
	if !common[3].Readings[1].NoKanji || common[3].PrimaryReading != "ねこ" {
		t.Fatalf("unexpected 猫 readings: %+v", common[3].Readings)
	}

	// Verify all scope includes rare entry with abbr misc tag intact.
	var all []ParsedVocab
	if _, err := ParseJMdictStream([]byte(xmlData), nil, VocabScopeAll, 10, func(batch []ParsedVocab) error {
		all = append(all, batch...)
		return nil
	}); err != nil {
		t.Fatalf("ParseJMdictStream(all): %v", err)
	}
	if len(all) != 5 {
		t.Fatalf("all count = %d, want 5", len(all))
	}
}

func TestParseJMdictDTDLimits(t *testing.T) {
	t.Parallel()
	t.Run("entity value exceeds limit", func(t *testing.T) {
		val := strings.Repeat("x", maxJMdictEntityValueBytes+1)
		xmlData := `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE JMdict [
<!ENTITY big "` + val + `">
]>
<JMdict></JMdict>`
		if _, err := ParseJMdictGermanKanji([]byte(xmlData), nil); err == nil || !strings.Contains(err.Error(), "entity value exceeds size limit") {
			t.Fatalf("expected entity value limit error, got %v", err)
		}
	})

	t.Run("entity count exceeds limit", func(t *testing.T) {
		var b strings.Builder
		b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n<!DOCTYPE JMdict [\n")
		for i := range maxJMdictDTDEntities + 1 {
			b.WriteString(`<!ENTITY e` + strings.Repeat("a", 0) + formatTestInt(i) + ` "v">` + "\n")
		}
		b.WriteString("]>\n<JMdict></JMdict>")
		if _, err := ParseJMdictGermanKanji([]byte(b.String()), nil); err == nil || !strings.Contains(err.Error(), "entity count exceeds limit") {
			t.Fatalf("expected entity count limit error, got %v", err)
		}
	})

	t.Run("directive exceeds size limit", func(t *testing.T) {
		var b strings.Builder
		b.WriteString("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<!DOCTYPE JMdict [\n")
		for b.Len() <= maxJMdictDTDDirectiveBytes+1024 {
			b.WriteString("<!ELEMENT e (a,b,c,d,e,f,g,h,i,j,k,l,m,n,o,p)>\n")
		}
		b.WriteString("]>\n<JMdict></JMdict>")
		if _, err := ParseJMdictGermanKanji([]byte(b.String()), nil); err == nil || !strings.Contains(err.Error(), "directive exceeds size limit") {
			t.Fatalf("expected directive size limit error, got %v", err)
		}
	})
}

func formatTestInt(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [12]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}

func TestParseJMdictGermanKanji_OkuriganaPOSRankingNFRankAndCitationFilter(t *testing.T) {
	t.Parallel()
	xmlData := `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE JMdict [
<!ENTITY n "noun (common) (futsuumeishi)">
<!ENTITY n-suf "noun, used as a suffix">
<!ENTITY n-pr "proper noun">
<!ENTITY v5m "Godan verb with 'mu' ending">
<!ENTITY adv "adverb (fukushi)">
<!ENTITY ctr "counter">
]>
<JMdict>
<entry>
  <ent_seq>2000001</ent_seq>
  <k_ele><keb>飲む</keb><ke_pri>ichi1</ke_pri></k_ele>
  <r_ele><reb>のむ</reb><re_pri>ichi1</re_pri></r_ele>
  <sense>
    <pos>&v5m;</pos>
    <gloss xml:lang="ger">etw. in den Mund nehmen und langsam hinunterschlucken, um Durst zu stillen</gloss>
    <gloss xml:lang="ger">trinken</gloss>
  </sense>
</entry>
<entry>
  <ent_seq>2000002</ent_seq>
  <k_ele><keb>飲る</keb><ke_pri>ichi1</ke_pri></k_ele>
  <r_ele><reb>やる</reb></r_ele>
  <sense>
    <pos>&v5m;</pos>
    <gloss xml:lang="ger">falsche Okurigana</gloss>
  </sense>
</entry>
<entry>
  <ent_seq>2000003</ent_seq>
  <k_ele><keb>自ら</keb><ke_pri>ichi1</ke_pri></k_ele>
  <r_ele><reb>みずから</reb></r_ele>
  <sense>
    <pos>&adv;</pos>
    <gloss xml:lang="ger">selbst</gloss>
  </sense>
</entry>
<entry>
  <ent_seq>2000010</ent_seq>
  <k_ele><keb>別</keb><ke_pri>ichi1</ke_pri></k_ele>
  <k_ele><keb>林</keb><ke_pri>ichi1</ke_pri></k_ele>
  <r_ele><reb>はやし</reb></r_ele>
  <sense>
    <pos>&n;</pos>
    <gloss xml:lang="ger">Sekundärform</gloss>
  </sense>
</entry>
<entry>
  <ent_seq>2000011</ent_seq>
  <k_ele><keb>林</keb><ke_pri>ichi1</ke_pri></k_ele>
  <r_ele><reb>はやし</reb></r_ele>
  <sense>
    <pos>&n-pr;</pos>
    <gloss xml:lang="ger">Hayashi</gloss>
  </sense>
</entry>
<entry>
  <ent_seq>2000012</ent_seq>
  <k_ele><keb>林</keb><ke_pri>ichi1</ke_pri></k_ele>
  <r_ele><reb>はやし</reb></r_ele>
  <sense>
    <pos>&n-suf;</pos>
    <gloss xml:lang="ger">Suffix-Wäldchen</gloss>
  </sense>
</entry>
<entry>
  <ent_seq>2000013</ent_seq>
  <k_ele><keb>林</keb><ke_pri>ichi1</ke_pri><ke_pri>nf12</ke_pri></k_ele>
  <r_ele><reb>はやし</reb></r_ele>
  <sense>
    <pos>&n;</pos>
    <gloss xml:lang="ger">Hain</gloss>
  </sense>
</entry>
<entry>
  <ent_seq>2000014</ent_seq>
  <k_ele><keb>林</keb><ke_pri>ichi1</ke_pri><ke_pri>nf02</ke_pri></k_ele>
  <r_ele><reb>はやし</reb></r_ele>
  <sense>
    <pos>&n;</pos>
    <gloss xml:lang="ger">Wald</gloss>
    <gloss xml:lang="ger">Hayashi</gloss>
  </sense>
</entry>
<entry>
  <ent_seq>2000015</ent_seq>
  <k_ele><keb>林む</keb><ke_pri>ichi1</ke_pri><ke_pri>nf02</ke_pri></k_ele>
  <r_ele><reb>はやしむ</reb></r_ele>
  <sense>
    <pos>&n;</pos>
    <gloss xml:lang="ger">Okurigana-Fallback</gloss>
  </sense>
</entry>
<entry>
  <ent_seq>2000020</ent_seq>
  <k_ele><keb>生</keb><ke_pri>ichi1</ke_pri></k_ele>
  <r_ele><reb>いきる</reb></r_ele>
  <sense>
    <pos>&n-pr;</pos>
    <gloss xml:lang="ger">Ikiru - Einmal wirklich leben</gloss>
  </sense>
</entry>
</JMdict>`

	targets := BuildKanjiReadingIndex([]ParsedKanji{
		{
			Character: "飲",
			Readings: []ParsedReading{
				{Type: "on", Reading: "イン"},
				{Type: "kun", Reading: "の", Okurigana: "む"},
			},
		},
		{
			Character: "自",
			Readings: []ParsedReading{
				{Type: "on", Reading: "ジ"},
				{Type: "kun", Reading: "みずか", Okurigana: "ら"},
			},
		},
		{
			Character: "林",
			Readings: []ParsedReading{
				{Type: "kun", Reading: "はやし"},
				{Type: "kun", Reading: "はやし", Okurigana: "む"},
			},
		},
		{
			Character: "生",
			Readings: []ParsedReading{
				{Type: "kun", Reading: "い", Okurigana: "きる"},
			},
		},
	})

	// Override 生 readings so the bare entry matches for citation-only retention coverage.
	targets["生"] = KanjiReadingIndex{
		Readings: map[string]struct{}{"いきる": {}},
	}

	got, err := ParseJMdictGermanKanji([]byte(xmlData), targets)
	if err != nil {
		t.Fatalf("ParseJMdictGermanKanji: %v", err)
	}

	// 飲: okurigana-stem match on 飲む -> concise "trinken" ranked ahead of verbose sentence.
	drink := got["飲"]
	if len(drink) != 2 || drink[0].Text != "trinken" {
		t.Fatalf("飲 meanings = %+v, want 'trinken' first", drink)
	}

	// 自: okurigana-stem match on 自ら -> "selbst".
	self := got["自"]
	if len(self) != 1 || self[0].Text != "selbst" {
		t.Fatalf("自 meanings = %+v, want [selbst]", self)
	}

	// 林: primary k_ele + pos=n + nf02 + bare (Wald) -> primary k_ele + pos=n + nf02 + okurigana -> nf12 (Hain) -> n-suf -> n-pr (dropped!) -> secondary k_ele.
	// Note: "Hayashi" (noiseTier 3) must be dropped because non-citation glosses exist.
	grove := got["林"]
	wantGrove := []string{"Wald", "Okurigana-Fallback", "Hain", "Suffix-Wäldchen", "Sekundärform"}
	gotGrove := make([]string, len(grove))
	for i, m := range grove {
		gotGrove[i] = m.Text
	}
	if len(gotGrove) != len(wantGrove) {
		t.Fatalf("林 meanings = %v, want %v", gotGrove, wantGrove)
	}
	for i := range wantGrove {
		if gotGrove[i] != wantGrove[i] {
			t.Errorf("林[%d] = %q, want %q (all=%v)", i, gotGrove[i], wantGrove[i], gotGrove)
		}
	}

	// 生: only a noiseTier 3 gloss exists -> retained rather than leaving kanji empty.
	life := got["生"]
	if len(life) != 1 || life[0].Text != "Ikiru - Einmal wirklich leben" {
		t.Fatalf("生 meanings = %+v, want citation fallback retained", life)
	}
}

func TestParseJMdictStream_VocabGermanGlossCleaningAndRanking(t *testing.T) {
	t.Parallel()
	xmlData := `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE JMdict [
<!ENTITY n "noun (common) (futsuumeishi)">
]>
<JMdict>
<entry>
  <ent_seq>3000001</ent_seq>
  <k_ele><keb>日本</keb><ke_pri>ichi1</ke_pri></k_ele>
  <r_ele><reb>にほん</reb><re_pri>ichi1</re_pri></r_ele>
  <sense>
    <pos>&n;</pos>
    <gloss>Japan (keep English untouched; 127M people)</gloss>
    <gloss xml:lang="ger">Nihon</gloss>
    <gloss g_type="expl" xml:lang="ger">etw. in Ostasien gelegenes großes Inselreich mit langer Geschichte</gloss>
    <gloss xml:lang="ger">Japan (Inselstaat in Ostasien; ca. 127 Mio. Einwohner)</gloss>
    <gloss xml:lang="ger">Land der aufgehenden Sonne</gloss>
  </sense>
</entry>
</JMdict>`

	var got []ParsedVocab
	if _, err := ParseJMdictStream([]byte(xmlData), nil, VocabScopeCommon, 10, func(batch []ParsedVocab) error {
		got = append(got, batch...)
		return nil
	}); err != nil {
		t.Fatalf("ParseJMdictStream: %v", err)
	}
	if len(got) != 1 || len(got[0].Senses) != 1 {
		t.Fatalf("unexpected vocab output: %+v", got)
	}

	glosses := got[0].Senses[0].Glosses
	if len(glosses) != 5 {
		t.Fatalf("glosses len = %d, want 5: %+v", len(glosses), glosses)
	}
	// English gloss stays completely untouched at index 0.
	if glosses[0].Locale != "en" || glosses[0].Gloss != "Japan (keep English untouched; 127M people)" || glosses[0].SortOrder != 0 {
		t.Fatalf("en gloss altered: %+v", glosses[0])
	}
	// German glosses cleaned & ranked: clean short -> clean NBSP-collapsed -> verbose expl -> reading echo.
	wantDE := []struct {
		gloss  string
		isExpl bool
	}{
		{gloss: "Japan", isExpl: false},
		{gloss: "Land der aufgehenden Sonne", isExpl: false},
		{gloss: "etw. in Ostasien gelegenes großes Inselreich mit langer Geschichte", isExpl: true},
		{gloss: "Nihon", isExpl: false},
	}
	for i, w := range wantDE {
		g := glosses[i+1]
		if g.Locale != "de" || g.Gloss != w.gloss || g.GlossNorm != strings.ToLower(w.gloss) || g.IsExpl != w.isExpl || g.SortOrder != i+1 {
			t.Errorf("de gloss[%d] = %+v, want gloss=%q isExpl=%v sortOrder=%d", i, g, w.gloss, w.isExpl, i+1)
		}
	}
}
