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
	if _, err := ParseJMdictGermanKanji([]byte(`<other/>`), nil); err == nil || !strings.Contains(err.Error(), "missing <JMdict>") {
		t.Fatalf("expected missing <JMdict> error, got %v", err)
	}
	if _, err := ParseJMdictGermanKanji([]byte(`<JMdict><entry>`), nil); err == nil {
		t.Fatalf("expected malformed XML error")
	}
}
