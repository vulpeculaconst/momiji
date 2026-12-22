package lexiconsync

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/db"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/furigana"
	"github.com/vulpeculaconst/momiji/internal/jobs"
	pkgjobs "github.com/vulpeculaconst/momiji/pkg/jobs"
	"github.com/vulpeculaconst/momiji/pkg/publicid"
)

func tarGzBytes(t *testing.T, name string, payload []byte) []byte {
	t.Helper()
	var tarBuf bytes.Buffer
	tw := tar.NewWriter(&tarBuf)
	hdr := &tar.Header{
		Name: name,
		Mode: 0o644,
		Size: int64(len(payload)),
	}
	if err := tw.WriteHeader(hdr); err != nil {
		t.Fatalf("tar write header: %v", err)
	}
	if _, err := tw.Write(payload); err != nil {
		t.Fatalf("tar write body: %v", err)
	}
	if err := tw.Close(); err != nil {
		t.Fatalf("tar close: %v", err)
	}
	return gzipBytes(t, tarBuf.Bytes())
}

func v7TarHeader(name string, size int64) [tarHeaderSize]byte {
	var hdr [tarHeaderSize]byte
	copy(hdr[0:100], name)
	copy(hdr[100:108], "0000644\x00")
	copy(hdr[108:116], "0000000\x00")
	copy(hdr[116:124], "0000000\x00")
	copy(hdr[124:136], fmt.Sprintf("%011o\x00", size))
	copy(hdr[136:148], "00000000000\x00")
	// Typeflag at 156 stays 0 (V7 regular file); magic at 257:263 stays all zero.
	writeTarChecksum(&hdr)
	return hdr
}

func writeTarChecksum(hdr *[tarHeaderSize]byte) {
	copy(hdr[148:156], "        ")
	var sum int64
	for _, b := range hdr {
		sum += int64(b)
	}
	copy(hdr[148:156], fmt.Sprintf("%06o\x00 ", sum))
}

func v7TarGzBytes(t *testing.T, name string, payload []byte) []byte {
	t.Helper()
	hdr := v7TarHeader(name, int64(len(payload)))
	var tarBuf bytes.Buffer
	tarBuf.Write(hdr[:])
	tarBuf.Write(payload)
	if rem := len(payload) % tarHeaderSize; rem != 0 {
		tarBuf.Write(make([]byte, tarHeaderSize-rem))
	}
	tarBuf.Write(make([]byte, tarHeaderSize*2))
	return gzipBytes(t, tarBuf.Bytes())
}

func zipBytes(t *testing.T, name string, payload []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create(name)
	if err != nil {
		t.Fatalf("zip create: %v", err)
	}
	if _, err := w.Write(payload); err != nil {
		t.Fatalf("zip write: %v", err)
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("zip close: %v", err)
	}
	return buf.Bytes()
}

func TestParseJMdictFuriganaFormatsAndFiltering(t *testing.T) {
	t.Parallel()

	sampleJSON := []byte(`[
		{"text":"食べる","reading":"たべる","furigana":[{"ruby":"食","rt":"た"},{"ruby":"べる"}]},
		{"text":"大人","reading":"おとな","furigana":[{"ruby":"大人","rt":"おとな"}]},
		{"text":"学生","reading":"ガクセイ","furigana":[{"ruby":"学","rt":"がく"},{"ruby":"生","rt":"せい"}]},
		{"text":"壊れた","reading":"こわれた","furigana":[{"ruby":"別","rt":"こわ"},{"ruby":"れた"}]},
		{"text":"音違い","reading":"おとちがい","furigana":[{"ruby":"音","rt":"おん"},{"ruby":"違","rt":"ちが"},{"ruby":"い"}]},
		{"text":"不要","reading":"ふよう","furigana":[{"ruby":"不","rt":"ふ"},{"ruby":"要","rt":"よう"}]}
	]`)
	bomJSON := append(append([]byte(nil), utf8BOM...), sampleJSON...)

	needed := map[FuriganaPairKey]struct{}{
		makeFuriganaPairKey("食べる", "たべる"):   {},
		makeFuriganaPairKey("大人", "おとな"):    {},
		makeFuriganaPairKey("学生", "がくせい"):   {},
		makeFuriganaPairKey("壊れた", "こわれた"):  {},
		makeFuriganaPairKey("音違い", "おとちがい"): {},
	}

	formats := []struct {
		name string
		data []byte
	}{
		{name: "raw json with utf-8 bom", data: bomJSON},
		{name: "raw json with leading whitespace", data: append([]byte(" \t\r\n"), sampleJSON...)},
		{name: "raw json with bom and leading whitespace", data: append(append(append([]byte(nil), utf8BOM...), "\n  "...), sampleJSON...)},
		{name: "json.gz with bom", data: gzipBytes(t, bomJSON)},
		{name: "json.tar.gz with bom", data: tarGzBytes(t, "JmdictFurigana.json", bomJSON)},
		{name: "json.tar.gz v7 with bom", data: v7TarGzBytes(t, "JmdictFurigana.json", bomJSON)},
		{name: "json.zip with bom", data: zipBytes(t, "nested/JmdictFurigana.json", bomJSON)},
	}

	for _, tc := range formats {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := ParseJMdictFurigana(tc.data, needed)
			if err != nil {
				t.Fatalf("ParseJMdictFurigana(%s): %v", tc.name, err)
			}
			if len(got) != 3 {
				t.Fatalf("got %d entries, want 3: %+v", len(got), got)
			}
			wantEat := []furigana.Segment{{Ruby: "食", Rt: "た"}, {Ruby: "べる"}}
			if !reflect.DeepEqual(got[makeFuriganaPairKey("食べる", "たべる")], wantEat) {
				t.Fatalf("unexpected 食べる segments: %+v", got[makeFuriganaPairKey("食べる", "たべる")])
			}
			wantAdult := []furigana.Segment{{Ruby: "大人", Rt: "おとな"}}
			if !reflect.DeepEqual(got[makeFuriganaPairKey("大人", "おとな")], wantAdult) {
				t.Fatalf("unexpected 大人 segments: %+v", got[makeFuriganaPairKey("大人", "おとな")])
			}
			wantStudent := []furigana.Segment{{Ruby: "学", Rt: "がく"}, {Ruby: "生", Rt: "せい"}}
			if !reflect.DeepEqual(got[makeFuriganaPairKey("学生", "がくせい")], wantStudent) {
				t.Fatalf("unexpected 学生 segments: %+v", got[makeFuriganaPairKey("学生", "がくせい")])
			}
			if _, ok := got[makeFuriganaPairKey("不要", "ふよう")]; ok {
				t.Fatal("expected 不要 to be filtered out by neededPairs")
			}
		})
	}
}

func TestHasTarHeader(t *testing.T) {
	t.Parallel()

	v7 := v7TarHeader("JmdictFurigana.json", 128)
	if !hasTarHeader(v7[:]) {
		t.Fatal("expected valid V7 tar header to be detected")
	}

	v7BadChecksum := v7
	copy(v7BadChecksum[148:156], "000000\x00 ")
	if hasTarHeader(v7BadChecksum[:]) {
		t.Fatal("expected V7 header with invalid checksum to be rejected")
	}

	v7NegChecksum := v7
	copy(v7NegChecksum[0:100], bytes.Repeat([]byte{0x80}, 100))
	var negSum int64
	copy(v7NegChecksum[148:156], "        ")
	for _, b := range v7NegChecksum {
		negSum += int64(int8(b))
	}
	copy(v7NegChecksum[148:156], fmt.Sprintf("%06o\x00", negSum))
	if negSum >= 0 {
		t.Fatalf("expected crafted header to have negative signed checksum, got %d", negSum)
	}
	if hasTarHeader(v7NegChecksum[:]) {
		t.Fatal("expected V7 header with negative checksum to be rejected")
	}

	v7ZeroFirst := v7
	v7ZeroFirst[0] = 0
	writeTarChecksum(&v7ZeroFirst)
	if hasTarHeader(v7ZeroFirst[:]) {
		t.Fatal("expected V7 header with zero first byte to be rejected")
	}

	v7BadMagic := v7
	copy(v7BadMagic[257:263], "other\x00")
	writeTarChecksum(&v7BadMagic)
	if hasTarHeader(v7BadMagic[:]) {
		t.Fatal("expected header with unknown magic to be rejected")
	}

	jsonPrefixes := []struct {
		name   string
		prefix []byte
	}{
		{name: "plain json", prefix: []byte(`[{"text":"食べる"}]`)},
		{name: "whitespace json", prefix: []byte(" \t\r\n[")},
		{name: "bom json", prefix: append(append([]byte(nil), utf8BOM...), '[')},
		{name: "bom whitespace json", prefix: append(append([]byte(nil), utf8BOM...), "\n\t ["...)},
	}
	for _, tc := range jsonPrefixes {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var blk [tarHeaderSize]byte
			copy(blk[:], tc.prefix)
			writeTarChecksum(&blk)
			if hasTarHeader(blk[:]) {
				t.Fatalf("expected %s block not to be detected as tar", tc.name)
			}
		})
	}
}

func TestParseJMdictFuriganaLimits(t *testing.T) {
	t.Parallel()

	sample := []byte(`[
		{"text":"食べる","reading":"たべる","furigana":[{"ruby":"食","rt":"た"},{"ruby":"べる"}]},
		{"text":"大人","reading":"おとな","furigana":[{"ruby":"大人","rt":"おとな"}]}
	]`)

	if _, err := parseJMdictFuriganaWithLimits(sample, nil, 16, 16, 1, maxJMdictFuriganaDecompressedBytes); err == nil {
		t.Fatal("expected JSON entry limit error")
	}
	if _, err := parseJMdictFuriganaWithLimits(gzipBytes(t, sample), nil, 16, 16, 100, 32); err == nil {
		t.Fatal("expected decompressed byte limit error")
	}

	var zipBuf bytes.Buffer
	zw := zip.NewWriter(&zipBuf)
	for _, name := range []string{"a.txt", "b.json"} {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatalf("zip create: %v", err)
		}
		_, _ = w.Write(sample)
	}
	_ = zw.Close()
	if _, err := parseJMdictFuriganaWithLimits(zipBuf.Bytes(), nil, 1, 16, 100, maxJMdictFuriganaDecompressedBytes); err == nil {
		t.Fatal("expected zip entry limit error")
	}

	var tarBuf bytes.Buffer
	tw := tar.NewWriter(&tarBuf)
	for _, name := range []string{"a.txt", "b.json"} {
		_ = tw.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(sample))})
		_, _ = tw.Write(sample)
	}
	_ = tw.Close()
	if _, err := parseJMdictFuriganaWithLimits(gzipBytes(t, tarBuf.Bytes()), nil, 16, 1, 100, maxJMdictFuriganaDecompressedBytes); err == nil {
		t.Fatal("expected tar entry limit error")
	}
}

func TestFuriganaSyncLifecycleAndLocalSourceDir(t *testing.T) {
	ctx := t.Context()
	database, err := db.Open(ctx, filepath.Join(t.TempDir(), "furigana_sync.db"))
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })
	if err := database.Migrate(ctx); err != nil {
		t.Fatalf("db.Migrate: %v", err)
	}

	runner := pkgjobs.NewRunner(jobs.NewSQLiteStore(database), publicid.New, nil)
	t.Cleanup(func() { _ = runner.Shutdown(ctx) })

	kanjiPayload := []byte(`<?xml version="1.0" encoding="UTF-8"?>
<kanjidic2>
  <character>
    <literal>食</literal>
    <misc><grade>2</grade><stroke_count>9</stroke_count></misc>
    <reading_meaning>
      <rmgroup>
        <reading r_type="ja_on">ショク</reading>
        <reading r_type="ja_kun">た.べる</reading>
        <meaning>eat</meaning>
      </rmgroup>
    </reading_meaning>
  </character>
  <character>
    <literal>大</literal>
    <misc><grade>1</grade><stroke_count>3</stroke_count></misc>
    <reading_meaning>
      <rmgroup>
        <reading r_type="ja_on">ダイ</reading>
        <reading r_type="ja_kun">おお.きい</reading>
        <meaning>big</meaning>
      </rmgroup>
    </reading_meaning>
  </character>
  <character>
    <literal>人</literal>
    <misc><grade>1</grade><stroke_count>2</stroke_count></misc>
    <reading_meaning>
      <rmgroup>
        <reading r_type="ja_on">ジン</reading>
        <reading r_type="ja_on">ニン</reading>
        <reading r_type="ja_kun">ひと</reading>
        <meaning>person</meaning>
      </rmgroup>
    </reading_meaning>
  </character>
</kanjidic2>`)
	kradPayload := []byte("食 : 食\n大 : 大\n人 : 人\n")
	jmdictPayload := []byte(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE JMdict [
<!ENTITY n "noun">
<!ENTITY v1 "Ichidan verb">
]>
<JMdict>
<entry>
  <ent_seq>1358280</ent_seq>
  <k_ele><keb>食べる</keb><ke_pri>ichi1</ke_pri></k_ele>
  <r_ele><reb>たべる</reb><re_pri>ichi1</re_pri></r_ele>
  <sense><pos>&v1;</pos><gloss>to eat</gloss></sense>
</entry>
<entry>
  <ent_seq>1414140</ent_seq>
  <k_ele><keb>大人</keb><ke_pri>ichi1</ke_pri></k_ele>
  <r_ele><reb>おとな</reb><re_pri>ichi1</re_pri></r_ele>
  <r_ele><reb>だいにん</reb></r_ele>
  <sense><pos>&n;</pos><gloss>adult</gloss></sense>
</entry>
</JMdict>`)
	furiganaPayload := tarGzBytes(t, "JmdictFurigana.json", []byte(`[
		{"text":"食べる","reading":"たべる","furigana":[{"ruby":"食","rt":"た"},{"ruby":"べる"}]},
		{"text":"大人","reading":"おとな","furigana":[{"ruby":"大人","rt":"おとな"}]}
	]`))

	baseSources := map[string]FetchedSource{
		SourceKeyKanjidic2: {Key: SourceKeyKanjidic2, URL: "https://example/k.gz", SHA256: "k1", Data: kanjiPayload},
		SourceKeyKradfile:  {Key: SourceKeyKradfile, URL: "https://example/kr.gz", SHA256: "kr1", Data: kradPayload},
		SourceKeyJMdict:    {Key: SourceKeyJMdict, URL: "https://example/jm.gz", SHA256: "jm1", Data: jmdictPayload},
	}

	loader := &vocabMapLoader{sources: maps.Clone(baseSources)}
	svc := NewService(database, runner, SourceConfig{}, loader, nil)

	decodeResult := func(raw string) syncResultWire {
		t.Helper()
		var out syncResultWire
		if err := json.Unmarshal([]byte(raw), &out); err != nil {
			t.Fatalf("unmarshal sync result: %v", err)
		}
		return out
	}

	querySources := func() (map[string]int, map[string]int, []sqlcgen.ListVocabKanjiReadingsByVocabIDsRow) {
		t.Helper()
		rq := database.ReadQueries()
		vids, err := rq.ListAllVocabIDs(ctx)
		if err != nil {
			t.Fatalf("ListAllVocabIDs: %v", err)
		}
		fRows, err := rq.ListVocabFuriganaByVocabIDs(ctx, vids)
		if err != nil {
			t.Fatalf("ListVocabFuriganaByVocabIDs: %v", err)
		}
		fSources := make(map[string]int)
		for _, r := range fRows {
			fSources[r.Source]++
		}
		rRows, err := rq.ListVocabKanjiReadingsByVocabIDs(ctx, vids)
		if err != nil {
			t.Fatalf("ListVocabKanjiReadingsByVocabIDs: %v", err)
		}
		rSources := make(map[string]int)
		for _, r := range rRows {
			rSources[r.Source]++
		}
		return fSources, rSources, rRows
	}

	// 1. Offline fallback (no JmdictFurigana): succeeds using heuristic alignment.
	run1, err := svc.RunSync(ctx, authz.System("test"), pkgjobs.TriggerCLI, SyncOptions{
		Scope:      ScopeJoyo,
		VocabScope: VocabScopeCommon,
		MergeMode:  MergeModeMerge,
	})
	if err != nil {
		t.Fatalf("RunSync #1 (offline fallback): %v", err)
	}
	res1 := decodeResult(run1.ResultJSON)
	if res1.VocabFuriganaAligned != 0 || res1.VocabFuriganaHeuristic != 3 {
		t.Fatalf("RunSync #1 furigana stats = (aligned=%d, heuristic=%d), want (0, 3)", res1.VocabFuriganaAligned, res1.VocabFuriganaHeuristic)
	}
	fSrc1, rSrc1, rRows1 := querySources()
	if fSrc1["heuristic"] != 3 || rSrc1["heuristic"] == 0 {
		t.Fatalf("expected heuristic rows after offline sync, got furigana=%v readings=%v", fSrc1, rSrc1)
	}

	// Verify in_primary_pair: 大人/おとな is primary (1), 大人/だいにん is non-primary (0).
	primaryCount, nonPrimaryCount := 0, 0
	for _, r := range rRows1 {
		if r.InPrimaryPair == 1 && r.ReadingNorm == "おとな" {
			primaryCount++
		}
		if r.InPrimaryPair == 0 && r.ReadingNorm == "だい" {
			nonPrimaryCount++
		}
	}
	if primaryCount != 2 || nonPrimaryCount != 1 {
		t.Fatalf("unexpected primary/non-primary counts for 大人: primary=%d nonPrimary=%d (rows=%+v)", primaryCount, nonPrimaryCount, rRows1)
	}

	// 2. Providing JmdictFurigana later upgrades matching pairs to jmdict_furigana; unmatched pair stays heuristic.
	withFurigana := maps.Clone(baseSources)
	withFurigana[SourceKeyJMdictFurigana] = FetchedSource{
		Key:    SourceKeyJMdictFurigana,
		URL:    "https://example/JmdictFurigana.json.tar.gz",
		SHA256: "jf1",
		Data:   furiganaPayload,
	}
	loader.sources = withFurigana

	run2, err := svc.RunSync(ctx, authz.System("test"), pkgjobs.TriggerCLI, SyncOptions{
		Scope:      ScopeJoyo,
		VocabScope: VocabScopeCommon,
		MergeMode:  MergeModeMerge,
	})
	if err != nil {
		t.Fatalf("RunSync #2 (upgrade): %v", err)
	}
	res2 := decodeResult(run2.ResultJSON)
	if res2.SkippedUnchanged || res2.VocabFuriganaAligned != 2 || res2.VocabFuriganaHeuristic != 1 {
		t.Fatalf("RunSync #2 stats = %+v, want aligned=2 heuristic=1", res2)
	}
	fSrc2, _, _ := querySources()
	if fSrc2[SourceKeyJMdictFurigana] != 2 || fSrc2["heuristic"] != 1 {
		t.Fatalf("expected upgraded furigana sources, got %v", fSrc2)
	}

	// Verify attribution reports active CC BY-SA 4.0 JmdictFurigana.
	attrs, err := svc.ListAttributions(ctx)
	if err != nil {
		t.Fatalf("ListAttributions: %v", err)
	}
	foundAttr := false
	for _, a := range attrs {
		if a.Key == SourceKeyJMdictFurigana {
			foundAttr = true
			if !a.Active || a.License != edrdgLicenseName || !strings.Contains(a.SourceURL, "JmdictFurigana") {
				t.Fatalf("unexpected jmdict_furigana attribution: %+v", a)
			}
		}
	}
	if !foundAttr {
		t.Fatal("missing jmdict_furigana attribution")
	}

	// 3. Unchanged run short-circuits cleanly.
	run3, err := svc.RunSync(ctx, authz.System("test"), pkgjobs.TriggerCLI, SyncOptions{
		Scope:      ScopeJoyo,
		VocabScope: VocabScopeCommon,
		MergeMode:  MergeModeMerge,
	})
	if err != nil {
		t.Fatalf("RunSync #3 (short-circuit): %v", err)
	}
	if !decodeResult(run3.ResultJSON).SkippedUnchanged {
		t.Fatal("expected RunSync #3 to short-circuit unchanged sources")
	}

	// 4. v13 -> v14 empty-furigana non-short-circuit: wipe vocab_furigana keeping sync_sources intact.
	if err := database.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		vids, err := q.ListAllVocabIDs(ctx)
		if err != nil {
			return err
		}
		for _, vid := range vids {
			if _, err := q.DeleteVocabFuriganaByVocabID(ctx, vid); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("wipe vocab_furigana: %v", err)
	}
	run4, err := svc.RunSync(ctx, authz.System("test"), pkgjobs.TriggerCLI, SyncOptions{
		Scope:      ScopeJoyo,
		VocabScope: VocabScopeCommon,
		MergeMode:  MergeModeMerge,
	})
	if err != nil {
		t.Fatalf("RunSync #4 (empty furigana): %v", err)
	}
	res4 := decodeResult(run4.ResultJSON)
	if res4.SkippedUnchanged || res4.VocabFuriganaAligned != 2 {
		t.Fatalf("expected non-short-circuit backfill when furigana empty, got %+v", res4)
	}

	// 5. MergeModeOverwrite without JmdictFurigana clears sync source and falls back to heuristic.
	loader.sources = maps.Clone(baseSources)
	run5, err := svc.RunSync(ctx, authz.System("test"), pkgjobs.TriggerCLI, SyncOptions{
		Scope:      ScopeJoyo,
		VocabScope: VocabScopeCommon,
		MergeMode:  MergeModeOverwrite,
	})
	if err != nil {
		t.Fatalf("RunSync #5 (overwrite fallback): %v", err)
	}
	res5 := decodeResult(run5.ResultJSON)
	if res5.VocabFuriganaAligned != 0 || res5.VocabFuriganaHeuristic != 3 {
		t.Fatalf("RunSync #5 overwrite stats = %+v, want aligned=0 heuristic=3", res5)
	}
	srcRows, err := database.ReadQueries().ListSyncSources(ctx)
	if err != nil {
		t.Fatalf("ListSyncSources: %v", err)
	}
	for _, sr := range srcRows {
		if sr.SourceKey == SourceKeyJMdictFurigana {
			t.Fatal("expected jmdict_furigana sync source cleared on overwrite")
		}
	}

	// 6. Local --source-dir candidate loading.
	localDir := t.TempDir()
	for name, data := range map[string][]byte{
		"kanjidic2.xml":              kanjiPayload,
		"kradfile":                   kradPayload,
		"JMdict":                     jmdictPayload,
		"JmdictFurigana.json.tar.gz": furiganaPayload,
	} {
		if err := os.WriteFile(filepath.Join(localDir, name), data, 0o600); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	localLoader := NewHTTPSourceLoader(nil)
	localFetched, err := localLoader.Load(ctx, SourceConfig{SourceDir: localDir}, nil, false)
	if err != nil {
		t.Fatalf("localLoader.Load: %v", err)
	}
	if len(localFetched[SourceKeyJMdictFurigana].Data) == 0 {
		t.Fatal("expected localLoader to load JmdictFurigana.json.tar.gz")
	}
}
