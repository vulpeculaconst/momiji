package lexiconsync

import (
	"bytes"
	"compress/gzip"
	"strings"
	"testing"

	"golang.org/x/text/unicode/norm"
)

const sampleKANJIDIC2XML = `<?xml version="1.0" encoding="UTF-8"?>
<kanjidic2>
  <header><file_version>4</file_version></header>
  <character>
    <literal>海</literal>
    <radical>
      <rad_value rad_type="nelson_c">1</rad_value>
      <rad_value rad_type="classical">85</rad_value>
    </radical>
    <misc>
      <grade>2</grade>
      <stroke_count>9</stroke_count>
      <stroke_count>10</stroke_count>
      <freq>200</freq>
      <jlpt>4</jlpt>
    </misc>
    <reading_meaning>
      <rmgroup>
        <reading r_type="pinyin">hai3</reading>
        <reading r_type="ja_on">-カイ-</reading>
        <reading r_type="ja_on">カイ</reading>
        <reading r_type="ja_kun">うみ</reading>
        <reading r_type="ja_kun">-うみ-</reading>
        <reading r_type="ja_kun">か` + "\u3099" + `く.す` + "\u3099" + `</reading>
        <meaning>sea</meaning>
        <meaning>sea</meaning>
        <meaning>ocean</meaning>
        <meaning m_lang="fr">mer</meaning>
        <meaning m_lang="de">Meer</meaning>
        <meaning m_lang="de">Ozean</meaning>
        <meaning m_lang="de">Meer</meaning>
      </rmgroup>
      <nanori>あ</nanori>
      <nanori>あ</nanori>
    </reading_meaning>
  </character>
  <character>
    <literal>亜</literal>
    <radical><rad_value rad_type="classical">7</rad_value></radical>
    <misc>
      <grade>8</grade>
      <stroke_count>7</stroke_count>
      <freq>1509</freq>
      <jlpt>1</jlpt>
    </misc>
    <reading_meaning>
      <rmgroup>
        <reading r_type="ja_on">ア</reading>
        <reading r_type="ja_kun">つ.ぐ</reading>
        <reading r_type="nanori">や</reading>
        <meaning>Asia</meaning>
      </rmgroup>
    </reading_meaning>
  </character>
  <character>
    <literal>伊</literal>
    <radical><rad_value rad_type="classical">9</rad_value></radical>
    <misc>
      <grade>9</grade>
      <stroke_count>6</stroke_count>
      <freq>1320</freq>
      <jlpt>2</jlpt>
    </misc>
    <reading_meaning>
      <rmgroup>
        <reading r_type="ja_on">イ</reading>
        <meaning>Italy</meaning>
      </rmgroup>
    </reading_meaning>
  </character>
  <character>
    <literal>玲</literal>
    <radical><rad_value rad_type="classical">96</rad_value></radical>
    <misc>
      <grade>10</grade>
      <stroke_count>9</stroke_count>
    </misc>
    <reading_meaning>
      <rmgroup>
        <reading r_type="ja_on">レイ</reading>
        <meaning>sound of jewels</meaning>
      </rmgroup>
    </reading_meaning>
  </character>
  <character>
    <literal>曾</literal>
    <radical><rad_value rad_type="classical">73</rad_value></radical>
    <misc>
      <stroke_count>12</stroke_count>
      <jlpt>3</jlpt>
    </misc>
    <reading_meaning>
      <rmgroup>
        <reading r_type="ja_on">ソウ</reading>
        <meaning>formerly</meaning>
      </rmgroup>
    </reading_meaning>
  </character>
  <character>
    <literal>曖</literal>
    <radical><rad_value rad_type="classical">72</rad_value></radical>
    <misc>
      <stroke_count>17</stroke_count>
    </misc>
    <reading_meaning>
      <rmgroup>
        <reading r_type="ja_on">アイ</reading>
        <meaning>dark</meaning>
      </rmgroup>
    </reading_meaning>
  </character>
</kanjidic2>`

func TestParseKANJIDIC2_FieldsAndNormalization(t *testing.T) {
	t.Parallel()
	entries, err := ParseKANJIDIC2([]byte(sampleKANJIDIC2XML), ScopeAll)
	if err != nil {
		t.Fatalf("ParseKANJIDIC2 failed: %v", err)
	}
	if len(entries) != 6 {
		t.Fatalf("expected 6 entries in ScopeAll, got %d", len(entries))
	}

	sea := entries[0]
	if sea.Character != "海" {
		t.Errorf("Character = %q, want 海", sea.Character)
	}
	if sea.StrokeCount != 9 {
		t.Errorf("StrokeCount = %d, want 9 (first stroke_count)", sea.StrokeCount)
	}
	if sea.KangxiNumber == nil || *sea.KangxiNumber != 85 {
		t.Errorf("KangxiNumber = %v, want 85 (classical, ignoring nelson_c)", sea.KangxiNumber)
	}
	if sea.JoyoGrade == nil || *sea.JoyoGrade != 2 || sea.IsJinmeiyo {
		t.Errorf("JoyoGrade=%v IsJinmeiyo=%v, want 2/false", sea.JoyoGrade, sea.IsJinmeiyo)
	}
	if sea.JLPTLevel == nil || *sea.JLPTLevel != 5 {
		t.Errorf("JLPTLevel = %v, want 5 (legacy 4->5)", sea.JLPTLevel)
	}
	if sea.FrequencyRank == nil || *sea.FrequencyRank != 200 {
		t.Errorf("FrequencyRank = %v, want 200", sea.FrequencyRank)
	}

	// Readings: カイ (on, primary), うみ (kun, primary), がく.す -> がく / ず (kun, NFC), あ (nanori, isJoyo=false)
	if len(sea.Readings) != 4 {
		t.Fatalf("expected 4 deduplicated readings for 海, got %d: %+v", len(sea.Readings), sea.Readings)
	}
	if sea.Readings[0].Type != "on" || sea.Readings[0].Reading != "カイ" || !sea.Readings[0].IsPrimary || !sea.Readings[0].IsJoyo {
		t.Errorf("unexpected reading[0]: %+v", sea.Readings[0])
	}
	if sea.Readings[1].Type != "kun" || sea.Readings[1].Reading != "うみ" || !sea.Readings[1].IsPrimary {
		t.Errorf("unexpected reading[1]: %+v", sea.Readings[1])
	}
	if sea.Readings[2].Type != "kun" || sea.Readings[2].Reading != "がく" || sea.Readings[2].Okurigana != "ず" || sea.Readings[2].IsPrimary {
		t.Errorf("unexpected NFC okurigana reading[2]: %+v", sea.Readings[2])
	}
	if !norm.NFC.IsNormalString(sea.Readings[2].Reading) || !norm.NFC.IsNormalString(sea.Readings[2].Okurigana) {
		t.Errorf("reading[2] not NFC normalized")
	}
	if sea.Readings[3].Type != "nanori" || sea.Readings[3].Reading != "あ" || sea.Readings[3].IsJoyo || sea.Readings[3].IsPrimary {
		t.Errorf("unexpected nanori reading[3]: %+v", sea.Readings[3])
	}

	// Meanings: sea (en, primary), ocean (en), Meer (de, primary), Ozean (de); French ignored
	if len(sea.Meanings) != 4 {
		t.Fatalf("expected 4 meanings (en/de deduplicated), got %d: %+v", len(sea.Meanings), sea.Meanings)
	}
	if sea.Meanings[0].Locale != "en" || sea.Meanings[0].Text != "sea" || !sea.Meanings[0].IsPrimary {
		t.Errorf("unexpected meaning[0]: %+v", sea.Meanings[0])
	}
	if sea.Meanings[1].Locale != "en" || sea.Meanings[1].Text != "ocean" || sea.Meanings[1].IsPrimary {
		t.Errorf("unexpected meaning[1]: %+v", sea.Meanings[1])
	}
	if sea.Meanings[2].Locale != "de" || sea.Meanings[2].Text != "Meer" || !sea.Meanings[2].IsPrimary {
		t.Errorf("unexpected meaning[2]: %+v", sea.Meanings[2])
	}
	if sea.Meanings[3].Locale != "de" || sea.Meanings[3].Text != "Ozean" || sea.Meanings[3].IsPrimary {
		t.Errorf("unexpected meaning[3]: %+v", sea.Meanings[3])
	}

	// Check Jinmeiyo & JLPT mappings
	jin := entries[2] // 伊 grade 9, jlpt 2 -> 2
	if !jin.IsJinmeiyo || jin.JoyoGrade != nil || jin.JLPTLevel == nil || *jin.JLPTLevel != 2 {
		t.Errorf("unexpected Jinmeiyo entry 伊: %+v", jin)
	}
	jin10 := entries[3] // 玲 grade 10
	if !jin10.IsJinmeiyo || jin10.JoyoGrade != nil {
		t.Errorf("unexpected Jinmeiyo entry 玲: %+v", jin10)
	}
	jlpt3 := entries[4] // 曾 jlpt 3 -> 4
	if jlpt3.JLPTLevel == nil || *jlpt3.JLPTLevel != 4 {
		t.Errorf("expected legacy JLPT 3 -> 4, got %v", jlpt3.JLPTLevel)
	}
}

func TestParseKANJIDIC2_ScopesAndGzip(t *testing.T) {
	t.Parallel()
	var gzBuf bytes.Buffer
	zw := gzip.NewWriter(&gzBuf)
	if _, err := zw.Write([]byte(sampleKANJIDIC2XML)); err != nil {
		t.Fatalf("gzip write: %v", err)
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("gzip close: %v", err)
	}

	joyo, err := ParseKANJIDIC2(gzBuf.Bytes(), ScopeJoyo)
	if err != nil {
		t.Fatalf("ParseKANJIDIC2(gzip, joyo) failed: %v", err)
	}
	if len(joyo) != 2 || joyo[0].Character != "海" || joyo[1].Character != "亜" {
		t.Fatalf("expected [海, 亜] for ScopeJoyo, got %+v", joyo)
	}

	standard, err := ParseKANJIDIC2(gzBuf.Bytes(), ScopeStandard)
	if err != nil {
		t.Fatalf("ParseKANJIDIC2(gzip, standard) failed: %v", err)
	}
	if len(standard) != 5 {
		t.Fatalf("expected 5 entries for ScopeStandard, got %d", len(standard))
	}
}

func TestParseKANJIDIC2_Errors(t *testing.T) {
	t.Parallel()
	if _, err := ParseKANJIDIC2([]byte(sampleKANJIDIC2XML), Scope("invalid")); err == nil {
		t.Fatalf("expected error for invalid scope")
	}
	if _, err := ParseKANJIDIC2([]byte(`<html>not kanjidic</html>`), ScopeAll); err == nil {
		t.Fatalf("expected error for non-kanjidic2 XML")
	}
	// Test gzip bomb cap using limitedErrorReader directly
	zeroes := strings.NewReader(strings.Repeat("A", 1024))
	lr := &limitedErrorReader{r: zeroes, remaining: 512, limit: 512}
	buf := make([]byte, 512)
	if _, err := lr.Read(buf); err != nil {
		t.Fatalf("first read within cap failed: %v", err)
	}
	if _, err := lr.Read(buf); err == nil {
		t.Fatalf("expected error when exceeding decompression cap")
	}
}

func TestParseKANJIDIC2_CompatibilityIdeographDeduplication(t *testing.T) {
	t.Parallel()
	canonicalFirst := `<?xml version="1.0" encoding="UTF-8"?>
<kanjidic2>
  <character>
    <literal>海</literal>
    <radical><rad_value rad_type="classical">85</rad_value></radical>
    <misc><grade>2</grade><stroke_count>9</stroke_count><freq>200</freq></misc>
  </character>
  <character>
    <literal>海</literal>
    <radical><rad_value rad_type="classical">85</rad_value></radical>
    <misc><grade>9</grade><stroke_count>10</stroke_count></misc>
  </character>
</kanjidic2>`

	compatFirst := `<?xml version="1.0" encoding="UTF-8"?>
<kanjidic2>
  <character>
    <literal>海</literal>
    <radical><rad_value rad_type="classical">85</rad_value></radical>
    <misc><grade>9</grade><stroke_count>10</stroke_count></misc>
  </character>
  <character>
    <literal>海</literal>
    <radical><rad_value rad_type="classical">85</rad_value></radical>
    <misc><grade>2</grade><stroke_count>9</stroke_count><freq>200</freq></misc>
  </character>
</kanjidic2>`

	for name, xmlPayload := range map[string]string{
		"canonical_first":     canonicalFirst,
		"compatibility_first": compatFirst,
	} {
		t.Run(name, func(t *testing.T) {
			entries, err := ParseKANJIDIC2([]byte(xmlPayload), ScopeStandard)
			if err != nil {
				t.Fatalf("ParseKANJIDIC2: %v", err)
			}
			if len(entries) != 1 {
				t.Fatalf("expected 1 deduplicated entry, got %d: %+v", len(entries), entries)
			}
			got := entries[0]
			if got.Character != "海" {
				t.Fatalf("Character = %q, want 海", got.Character)
			}
			if got.JoyoGrade == nil || *got.JoyoGrade != 2 {
				t.Errorf("JoyoGrade = %v, want 2 (canonical)", got.JoyoGrade)
			}
			if got.FrequencyRank == nil || *got.FrequencyRank != 200 {
				t.Errorf("FrequencyRank = %v, want 200 (canonical)", got.FrequencyRank)
			}
			if got.IsJinmeiyo {
				t.Errorf("IsJinmeiyo = true, want false (canonical)")
			}
		})
	}
}
