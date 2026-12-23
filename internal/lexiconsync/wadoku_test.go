package lexiconsync

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"slices"
	"strings"
	"testing"

	"github.com/ulikunitz/xz"
)

func buildTestTarXZ(t *testing.T, files map[string][]byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	xw, err := xz.NewWriter(&buf)
	if err != nil {
		t.Fatalf("xz.NewWriter: %v", err)
	}
	tw := tar.NewWriter(xw)
	for name, content := range files {
		hdr := &tar.Header{
			Name: name,
			Mode: 0o600,
			Size: int64(len(content)),
		}
		if err := tw.WriteHeader(hdr); err != nil {
			t.Fatalf("tar WriteHeader(%s): %v", name, err)
		}
		if _, err := tw.Write(content); err != nil {
			t.Fatalf("tar Write(%s): %v", name, err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatalf("tar Close: %v", err)
	}
	if err := xw.Close(); err != nil {
		t.Fatalf("xz Close: %v", err)
	}
	return buf.Bytes()
}

func buildTestTarGZ(t *testing.T, files map[string][]byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	gw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gw)
	for name, content := range files {
		hdr := &tar.Header{
			Name: name,
			Mode: 0o600,
			Size: int64(len(content)),
		}
		if err := tw.WriteHeader(hdr); err != nil {
			t.Fatalf("tar WriteHeader(%s): %v", name, err)
		}
		if _, err := tw.Write(content); err != nil {
			t.Fatalf("tar Write(%s): %v", name, err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatalf("tar Close: %v", err)
	}
	if err := gw.Close(); err != nil {
		t.Fatalf("gzip Close: %v", err)
	}
	return buf.Bytes()
}

func meaningsTexts(ms []ParsedMeaning) []string {
	out := make([]string, len(ms))
	for i, m := range ms {
		out[i] = m.Text
	}
	return out
}

func TestParseWaDokuStream_FormatsAndLimits(t *testing.T) {
	xmlData := []byte(`<?xml version="1.0" encoding="UTF-8"?>
<entries date="2026-07-05T13:00:01+02:00">
  <entry id="1" version="1.6" HE="true" xmlns="http://www.wadoku.de/xml/entry">
    <form>
      <orth midashigo="true">木</orth>
      <reading><hira>き</hira></reading>
    </form>
    <gramGrp><meishi/></gramGrp>
    <sense><trans><tr><token genus="m" type="N">Baum</token></tr></trans></sense>
    <sense><trans><tr><token genus="n" type="N">Holz</token></tr></trans></sense>
  </entry>
</entries>`)

	kanjiIdx := BuildKanjiReadingIndex([]ParsedKanji{
		{
			Character: "木",
			Readings: []ParsedReading{
				{Type: "kun", Reading: "き"},
			},
		},
	})

	cases := []struct {
		name string
		data []byte
	}{
		{name: "raw xml", data: xmlData},
		{name: "xml.gz", data: gzipBytes(t, xmlData)},
		{name: "tar.gz", data: buildTestTarGZ(t, map[string][]byte{
			"wadoku/entry.xsd":  []byte("<xs:schema/>"),
			"wadoku/wadoku.xml": xmlData,
		})},
		{name: "tar.xz", data: buildTestTarXZ(t, map[string][]byte{
			"wadoku-xml-20260705/LICENSE":    []byte("license"),
			"wadoku-xml-20260705/entry.xsd":  []byte("<xs:schema/>"),
			"wadoku-xml-20260705/wadoku.xml": xmlData,
		})},
		{name: "zip", data: buildTestZip(t, map[string][]byte{
			"entry.xsd":  []byte("<xs:schema/>"),
			"wadoku.xml": xmlData,
		})},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			parsed, err := ParseWaDokuStream(tc.data, kanjiIdx)
			if err != nil {
				t.Fatalf("ParseWaDokuStream(%s): %v", tc.name, err)
			}
			got := meaningsTexts(parsed.KanjiMeanings["木"])
			want := []string{"Baum", "Holz"}
			if !slices.Equal(got, want) {
				t.Fatalf("%s meanings(木) = %v, want %v", tc.name, got, want)
			}
		})
	}

	// Verify oversized decompressed stream rejection across archive types.
	for _, tc := range cases {
		t.Run("oversized_"+tc.name, func(t *testing.T) {
			if _, err := parseWaDokuStreamWithOptions(tc.data, kanjiIdx, true, 64); err == nil {
				t.Fatalf("expected oversized error for %s", tc.name)
			}
		})
	}
}

func TestParseWaDokuStream_NestedSenseOrthMarkupAndRanking(t *testing.T) {
	xmlData := []byte(`<?xml version="1.0" encoding="UTF-8"?>
<entries date="2026-07-05T13:00:01+02:00">
  <!-- Nested sense (生) -->
  <entry id="10" version="1.6" HE="true" xmlns="http://www.wadoku.de/xml/entry">
    <form>
      <orth midashigo="true">生</orth>
      <reading><hira>なま</hira></reading>
    </form>
    <gramGrp><meishi/></gramGrp>
    <sense>
      <descr>als N.</descr>
      <sense>
        <trans><tr>roh</tr></trans>
        <trans><tr>unbehandelt</tr></trans>
      </sense>
      <sense>
        <usg type="dom">Druckw.</usg>
        <trans><tr>Druckbegriff</tr></trans>
      </sense>
    </sense>
  </entry>

  <!-- Editorial markup & paren fallback -->
  <entry id="20" version="1.6" HE="true" xmlns="http://www.wadoku.de/xml/entry">
    <form>
      <orth midashigo="true">人買(い)</orth>
      <orth>×人買い</orth>
      <orth type="irreg">人飼</orth>
      <orth type="mistake">人貝</orth>
      <reading><hira>ひとかい</hira></reading>
    </form>
    <gramGrp><meishi/></gramGrp>
    <sense><trans><tr><token genus="m" type="N">Menschenhandel</token></tr></trans></sense>
  </entry>
  <entry id="21" version="1.6" HE="true" xmlns="http://www.wadoku.de/xml/entry">
    <form>
      <orth midashigo="true">自(ら)</orth>
      <reading><hira>みずから</hira></reading>
    </form>
    <gramGrp><fukushi/></gramGrp>
    <sense><trans><tr>selbst</tr></trans><trans><tr>eigenhändig</tr></trans></sense>
  </entry>

  <!-- Homophone separation -->
  <entry id="30" version="1.6" HE="true" xmlns="http://www.wadoku.de/xml/entry">
    <form><orth midashigo="true">八</orth><reading><hira>はち</hira></reading></form>
    <gramGrp><meishi/></gramGrp>
    <sense><trans><tr>acht</tr></trans><trans><tr>8</tr></trans></sense>
  </entry>
  <entry id="31" version="1.6" HE="true" xmlns="http://www.wadoku.de/xml/entry">
    <form><orth midashigo="true">蜂</orth><reading><hira>はち</hira></reading></form>
    <gramGrp><meishi/></gramGrp>
    <sense><trans><tr><token genus="f" type="N">Biene</token></tr></trans></sense>
  </entry>
  <entry id="32" version="1.6" HE="true" xmlns="http://www.wadoku.de/xml/entry">
    <form><orth midashigo="true">三</orth><reading><hira>み</hira></reading></form>
    <gramGrp><meishi/></gramGrp>
    <sense><trans><tr>drei</tr></trans></sense>
  </entry>
  <entry id="33" version="1.6" HE="true" xmlns="http://www.wadoku.de/xml/entry">
    <form><orth midashigo="true">巳</orth><reading><hira>み</hira></reading></form>
    <gramGrp><meishi/></gramGrp>
    <sense><trans><tr><token genus="f" type="N">Schlange</token></tr></trans></sense>
  </entry>
  <entry id="34" version="1.6" HE="true" xmlns="http://www.wadoku.de/xml/entry">
    <form><orth midashigo="true">一分</orth><reading><hira>いちぶ</hira></reading></form>
    <gramGrp><meishi/></gramGrp>
    <sense><trans><tr><token genus="m" type="N">ein Teil</token></tr></trans></sense>
  </entry>
  <entry id="35" version="1.6" HE="true" xmlns="http://www.wadoku.de/xml/entry">
    <form><orth midashigo="true">一分</orth><reading><hira>いっぷん</hira></reading></form>
    <gramGrp><meishi/></gramGrp>
    <sense><trans><tr><token genus="f" type="N">eine Minute</token></tr></trans></sense>
  </entry>

  <!-- Proper nouns, film title, domain tag ranking, and country preservation -->
  <entry id="40" version="1.6" HE="true" xmlns="http://www.wadoku.de/xml/entry">
    <form><orth>林</orth><reading><hira>はやし</hira></reading></form>
    <gramGrp><meishi/></gramGrp>
    <sense><usg type="dom">Familienn.</usg><trans><tr><token type="N">Hayashi</token></tr></trans></sense>
  </entry>
  <entry id="41" version="1.6" HE="true" xmlns="http://www.wadoku.de/xml/entry">
    <form><orth midashigo="true">林</orth><reading><hira>はやし</hira></reading></form>
    <gramGrp><meishi/></gramGrp>
    <sense><trans><tr><token genus="m" type="N">Wald</token></tr></trans><trans><tr><token genus="n" type="N">Wäldchen</token></tr></trans></sense>
  </entry>
  <entry id="42" version="1.6" HE="true" xmlns="http://www.wadoku.de/xml/entry">
    <form><orth>森</orth><reading><hira>もり</hira></reading></form>
    <gramGrp><meishi/></gramGrp>
    <sense><usg type="dom">Familienn.</usg><trans><tr><token type="N">Mori</token></tr></trans></sense>
  </entry>
  <entry id="43" version="1.6" HE="true" xmlns="http://www.wadoku.de/xml/entry">
    <form><orth midashigo="true">森</orth><reading><hira>もり</hira></reading></form>
    <gramGrp><meishi/></gramGrp>
    <sense><trans><tr><token genus="m" type="N">Forst</token></tr></trans></sense>
  </entry>
  <entry id="44" version="1.6" HE="true" xmlns="http://www.wadoku.de/xml/entry">
    <form><orth midashigo="true">生きる</orth><reading><hira>いきる</hira></reading></form>
    <gramGrp><meishi/></gramGrp>
    <sense><usg type="dom">Filmtitel</usg><trans><tr><title>Ikiru</title></tr></trans></sense>
  </entry>
  <entry id="45" version="1.6" HE="true" xmlns="http://www.wadoku.de/xml/entry">
    <form><orth midashigo="true">生きる</orth><reading><hira>いきる</hira></reading></form>
    <gramGrp><doushi/></gramGrp>
    <sense><trans><tr>leben</tr></trans></sense>
  </entry>
  <entry id="46" version="1.6" HE="true" xmlns="http://www.wadoku.de/xml/entry">
    <form><orth midashigo="true">木</orth><reading><hira>き</hira></reading></form>
    <gramGrp><meishi/></gramGrp>
    <sense><usg type="dom">Musikinstr.</usg><trans><tr><token genus="n" type="N">Schlaghölzer</token></tr></trans></sense>
  </entry>
  <entry id="47" version="1.6" HE="true" xmlns="http://www.wadoku.de/xml/entry">
    <form><orth midashigo="true">木</orth><reading><hira>き</hira></reading></form>
    <gramGrp><meishi/></gramGrp>
    <sense><trans><tr><token genus="m" type="N">Baum</token></tr></trans></sense>
  </entry>
  <entry id="48" version="1.6" HE="true" xmlns="http://www.wadoku.de/xml/entry">
    <form><orth midashigo="true">日本</orth><reading><hira>にほん</hira></reading></form>
    <gramGrp><meishi/></gramGrp>
    <sense><usg type="dom">Ländern.</usg><trans><tr><token genus="n" type="N">Japan</token></tr></trans></sense>
  </entry>

  <!-- <def>/<expl>/<ref> skipping inside <tr> + okurigana matching -->
  <entry id="50" version="1.6" HE="true" xmlns="http://www.wadoku.de/xml/entry">
    <form><orth midashigo="true">飲む</orth><reading><hira>のむ</hira></reading></form>
    <gramGrp><doushi/></gramGrp>
    <sense>
      <trans><tr><def>etw. in den Mund nehmen und ungekaut weiterschicken</def></tr></trans>
      <trans><tr>trinken<expl>Flüssigkeit</expl><ref>123</ref></tr></trans>
    </sense>
  </entry>

  <!-- Bare digit demotion -->
  <entry id="60" version="1.6" HE="true" xmlns="http://www.wadoku.de/xml/entry">
    <form><orth midashigo="true">二</orth><reading><hira>に</hira></reading></form>
    <gramGrp><meishi/></gramGrp>
    <sense><trans><tr>2</tr></trans><trans><tr>zwei</tr></trans></sense>
  </entry>

  <!-- POS-aware vocab disambiguation (十分) -->
  <entry id="70" version="1.6" HE="true" xmlns="http://www.wadoku.de/xml/entry">
    <form><orth midashigo="true">十分</orth><reading><hira>じゅうぶん</hira></reading></form>
    <gramGrp><meishi/></gramGrp>
    <sense><trans><tr><token genus="n" type="N">Zehntel</token></tr></trans></sense>
  </entry>
  <entry id="71" version="1.6" HE="true" xmlns="http://www.wadoku.de/xml/entry">
    <form><orth midashigo="true">十分</orth><reading><hira>じゅうぶん</hira></reading></form>
    <gramGrp><fukushi/><keiyoudoushi/></gramGrp>
    <sense><trans><tr>ausreichend</tr></trans><trans><tr>genügend</tr></trans></sense>
  </entry>

  <!-- Kana-only isolation -->
  <entry id="80" version="1.6" HE="true" xmlns="http://www.wadoku.de/xml/entry">
    <form><orth>インスリン</orth><reading><hira>いんすりん</hira></reading></form>
    <gramGrp><meishi/></gramGrp>
    <sense><trans><tr>Insulin</tr></trans></sense>
  </entry>
</entries>`)

	kanjiIdx := BuildKanjiReadingIndex([]ParsedKanji{
		{Character: "生", Readings: []ParsedReading{{Type: "kun", Reading: "なま"}, {Type: "kun", Reading: "い", Okurigana: "きる"}}},
		{Character: "自", Readings: []ParsedReading{{Type: "kun", Reading: "みずか", Okurigana: "ら"}}},
		{Character: "八", Readings: []ParsedReading{{Type: "on", Reading: "ハチ"}}},
		{Character: "蜂", Readings: []ParsedReading{{Type: "kun", Reading: "はち"}}},
		{Character: "三", Readings: []ParsedReading{{Type: "kun", Reading: "み"}}},
		{Character: "巳", Readings: []ParsedReading{{Type: "kun", Reading: "み"}}},
		{Character: "林", Readings: []ParsedReading{{Type: "kun", Reading: "はやし"}}},
		{Character: "森", Readings: []ParsedReading{{Type: "kun", Reading: "もり"}}},
		{Character: "木", Readings: []ParsedReading{{Type: "kun", Reading: "き"}}},
		{Character: "飲", Readings: []ParsedReading{{Type: "kun", Reading: "の", Okurigana: "む"}}},
		{Character: "二", Readings: []ParsedReading{{Type: "on", Reading: "ニ"}}},
	})

	data, err := ParseWaDokuStream(xmlData, kanjiIdx)
	if err != nil {
		t.Fatalf("ParseWaDokuStream: %v", err)
	}

	assertKanji := func(ch string, want []string) {
		t.Helper()
		got := meaningsTexts(data.KanjiMeanings[ch])
		if !slices.Equal(got, want) {
			t.Errorf("KanjiMeanings[%s] = %v, want %v", ch, got, want)
		}
	}

	assertKanji("生", []string{"roh", "unbehandelt"})
	assertKanji("自", []string{"selbst", "eigenhändig"})
	assertKanji("八", []string{"acht", "8"})
	assertKanji("蜂", []string{"Biene"})
	assertKanji("三", []string{"drei"})
	assertKanji("巳", []string{"Schlange"})
	assertKanji("林", []string{"Wald", "Wäldchen"})
	assertKanji("森", []string{"Forst"})
	assertKanji("木", []string{"Baum"})
	assertKanji("飲", []string{"trinken"})
	assertKanji("二", []string{"zwei", "2"})

	// Orth markup: irregular/mistake skipped, clean orth kept, paren stripped fallback for 自(ら).
	if got, ok := data.VocabIndex.Lookup(ParsedVocab{
		Forms:    []ParsedVocabForm{{Form: "人買い", IsPrimary: true}},
		Readings: []ParsedVocabReading{{Reading: "ひとかい", IsPrimary: true}},
	}); !ok || !slices.Equal(got[0], []string{"Menschenhandel"}) {
		t.Errorf("Lookup(人買い) = (%v, %v), want [[Menschenhandel]]", got, ok)
	}
	if _, ok := data.VocabIndex.Lookup(ParsedVocab{
		Forms:    []ParsedVocabForm{{Form: "人貝", IsPrimary: true}},
		Readings: []ParsedVocabReading{{Reading: "ひとかい", IsPrimary: true}},
	}); ok {
		t.Errorf("expected type=mistake orth 人貝 to be excluded")
	}
	if _, ok := data.VocabIndex.Lookup(ParsedVocab{
		Forms:    []ParsedVocabForm{{Form: "人飼", IsPrimary: true}},
		Readings: []ParsedVocabReading{{Reading: "ひとかい", IsPrimary: true}},
	}); ok {
		t.Errorf("expected type=irreg orth 人飼 to be excluded")
	}
	if got, ok := data.VocabIndex.Lookup(ParsedVocab{
		Forms:    []ParsedVocabForm{{Form: "自ら", IsPrimary: true}},
		Readings: []ParsedVocabReading{{Reading: "みずから", IsPrimary: true}},
	}); !ok || !slices.Equal(got[0], []string{"selbst", "eigenhändig"}) {
		t.Errorf("Lookup(自ら) = (%v, %v), want [[selbst eigenhändig]]", got, ok)
	}

	// Homophone vocab separation (一分 いちぶ vs いっぷん).
	if got, ok := data.VocabIndex.Lookup(ParsedVocab{
		Forms:    []ParsedVocabForm{{Form: "一分", IsPrimary: true}},
		Readings: []ParsedVocabReading{{Reading: "いちぶ", IsPrimary: true}},
	}); !ok || !slices.Equal(got[0], []string{"ein Teil"}) {
		t.Errorf("Lookup(一分 いちぶ) = (%v, %v), want [[ein Teil]]", got, ok)
	}
	if got, ok := data.VocabIndex.Lookup(ParsedVocab{
		Forms:    []ParsedVocabForm{{Form: "一分", IsPrimary: true}},
		Readings: []ParsedVocabReading{{Reading: "いっぷん", IsPrimary: true}},
	}); !ok || !slices.Equal(got[0], []string{"eine Minute"}) {
		t.Errorf("Lookup(一分 いっぷん) = (%v, %v), want [[eine Minute]]", got, ok)
	}

	// Länder domain preserved (日本 -> Japan).
	if got, ok := data.VocabIndex.Lookup(ParsedVocab{
		Forms:    []ParsedVocabForm{{Form: "日本", IsPrimary: true}},
		Readings: []ParsedVocabReading{{Reading: "にほん", IsPrimary: true}},
	}); !ok || !slices.Equal(got[0], []string{"Japan"}) {
		t.Errorf("Lookup(日本) = (%v, %v), want [[Japan]]", got, ok)
	}

	// Film title excluded in favor of verb entry (生きる).
	if got, ok := data.VocabIndex.Lookup(ParsedVocab{
		Forms:    []ParsedVocabForm{{Form: "生きる", IsPrimary: true}},
		Readings: []ParsedVocabReading{{Reading: "いきる", IsPrimary: true}},
		Senses:   []ParsedVocabSense{{Tags: []ParsedVocabTag{{Kind: "pos", Code: "v1"}}}},
	}); !ok || !slices.Equal(got[0], []string{"leben"}) {
		t.Errorf("Lookup(生きる) = (%v, %v), want [[leben]]", got, ok)
	}

	// POS-aware disambiguation for 十分 [じゅうぶん].
	if got, ok := data.VocabIndex.Lookup(ParsedVocab{
		Forms:    []ParsedVocabForm{{Form: "十分", IsPrimary: true}},
		Readings: []ParsedVocabReading{{Reading: "じゅうぶん", IsPrimary: true}},
		Senses:   []ParsedVocabSense{{Tags: []ParsedVocabTag{{Kind: "pos", Code: "adj-na"}, {Kind: "pos", Code: "adv"}}}},
	}); !ok || !slices.Equal(got[0], []string{"ausreichend", "genügend"}) {
		t.Errorf("Lookup(十分 adj-na/adv) = (%v, %v), want [[ausreichend genügend]]", got, ok)
	}
	if got, ok := data.VocabIndex.Lookup(ParsedVocab{
		Forms:    []ParsedVocabForm{{Form: "十分", IsPrimary: true}},
		Readings: []ParsedVocabReading{{Reading: "じゅうぶん", IsPrimary: true}},
		Senses:   []ParsedVocabSense{{Tags: []ParsedVocabTag{{Kind: "pos", Code: "n"}}}},
	}); !ok || !slices.Equal(got[0], []string{"Zehntel"}) {
		t.Errorf("Lookup(十分 n) = (%v, %v), want [[Zehntel]]", got, ok)
	}

	// Kana-only isolation: kanji homophone はち MUST NOT collide onto kana-only JMdict entry はち.
	if got, ok := data.VocabIndex.Lookup(ParsedVocab{
		Readings: []ParsedVocabReading{{Reading: "はち", IsPrimary: true}},
	}); ok {
		t.Errorf("expected kana-only lookup はち not to match kanji entries, got %v", got)
	}
	// Kana-only katakana entry matches cleanly.
	if got, ok := data.VocabIndex.Lookup(ParsedVocab{
		Readings: []ParsedVocabReading{{Reading: "インスリン", IsPrimary: true}},
	}); !ok || !slices.Equal(got[0], []string{"Insulin"}) {
		t.Errorf("Lookup(インスリン) = (%v, %v), want [[Insulin]]", got, ok)
	}

	// <def>/<expl>/<ref> stripped inside <tr>.
	if got, ok := data.VocabIndex.Lookup(ParsedVocab{
		Forms:    []ParsedVocabForm{{Form: "飲む", IsPrimary: true}},
		Readings: []ParsedVocabReading{{Reading: "のむ", IsPrimary: true}},
	}); !ok || !slices.Equal(got[0], []string{"trinken"}) {
		t.Errorf("Lookup(飲む) = (%v, %v), want [[trinken]]", got, ok)
	}

	// Ensure no bare whitespace artifacts exist from stripped <expl>/<ref>.
	if got, _ := data.VocabIndex.Lookup(ParsedVocab{
		Forms:    []ParsedVocabForm{{Form: "飲む", IsPrimary: true}},
		Readings: []ParsedVocabReading{{Reading: "のむ", IsPrimary: true}},
	}); len(got) > 0 && strings.Contains(got[0][0], "Flüssigkeit") {
		t.Errorf("expected <expl> stripped inside <tr>, got %v", got)
	}
}
