package lexiconsync

import (
	"bytes"
	"compress/gzip"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHTTPSourceLoader_LocalMode(t *testing.T) {
	dir := t.TempDir()

	var gzBuf bytes.Buffer
	zw := gzip.NewWriter(&gzBuf)
	_, _ = zw.Write([]byte(sampleKANJIDIC2XML))
	_ = zw.Close()

	if err := os.WriteFile(filepath.Join(dir, "kanjidic2.xml.gz"), gzBuf.Bytes(), 0o600); err != nil {
		t.Fatalf("write kanjidic2.xml.gz: %v", err)
	}
	kradBytes := []byte("海 : 汁 毋 母\n")
	if err := os.WriteFile(filepath.Join(dir, "kradfile"), kradBytes, 0o600); err != nil {
		t.Fatalf("write kradfile: %v", err)
	}

	loader := NewHTTPSourceLoader(nil)
	got, err := loader.Load(t.Context(), SourceConfig{SourceDir: dir}, nil, false)
	if err != nil {
		t.Fatalf("Load(local) failed: %v", err)
	}

	kd := got[SourceKeyKanjidic2]
	if kd.NotModified || !bytes.Equal(kd.Data, gzBuf.Bytes()) || kd.SHA256 != sha256Hex(gzBuf.Bytes()) {
		t.Errorf("unexpected local kanjidic2 result: %+v", kd)
	}

	kr := got[SourceKeyKradfile]
	if kr.NotModified || !bytes.Equal(kr.Data, kradBytes) || kr.SHA256 != sha256Hex(kradBytes) {
		t.Errorf("unexpected local kradfile result: %+v", kr)
	}
	if _, ok := got[SourceKeyJMdict]; ok {
		t.Errorf("expected optional jmdict to be absent when file does not exist")
	}
	if _, ok := got[SourceKeyKanjiDEOverlay]; ok {
		t.Errorf("expected optional kanji_de_overlay to be absent when file does not exist")
	}

	// Add optional local JMdict, German overlay, and KanjiVG files.
	jmdictBytes := []byte("<JMdict/>")
	overlayBytes := []byte(`{"schemaVersion":1}`)
	kanjivgBytes := []byte("PK\x03\x04dummy-zip")
	if err := os.WriteFile(filepath.Join(dir, "JMdict"), jmdictBytes, 0o600); err != nil {
		t.Fatalf("write JMdict: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "kanji_glosses_de.json"), overlayBytes, 0o600); err != nil {
		t.Fatalf("write kanji_glosses_de.json: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "kanjivg-20220427-main.zip"), kanjivgBytes, 0o600); err != nil {
		t.Fatalf("write kanjivg-20220427-main.zip: %v", err)
	}
	gotWithOpt, err := loader.Load(t.Context(), SourceConfig{SourceDir: dir}, nil, false)
	if err != nil {
		t.Fatalf("Load(local with optional) failed: %v", err)
	}
	if !bytes.Equal(gotWithOpt[SourceKeyJMdict].Data, jmdictBytes) {
		t.Errorf("unexpected local jmdict data: %+v", gotWithOpt[SourceKeyJMdict])
	}
	if !bytes.Equal(gotWithOpt[SourceKeyKanjiDEOverlay].Data, overlayBytes) {
		t.Errorf("unexpected local overlay data: %+v", gotWithOpt[SourceKeyKanjiDEOverlay])
	}
	if !bytes.Equal(gotWithOpt[SourceKeyKanjiVG].Data, kanjivgBytes) || gotWithOpt[SourceKeyKanjiVG].URL != "kanjivg-20220427-main.zip" {
		t.Errorf("unexpected local kanjivg data: %+v", gotWithOpt[SourceKeyKanjiVG])
	}

	// Newer dated archive takes lexicographical precedence when multiple kanjivg-*-main.zip exist.
	newerBytes := []byte("PK\x03\x04newer-zip")
	if err := os.WriteFile(filepath.Join(dir, "kanjivg-20240101-main.zip"), newerBytes, 0o600); err != nil {
		t.Fatalf("write newer kanjivg zip: %v", err)
	}
	gotNewer, err := loader.Load(t.Context(), SourceConfig{SourceDir: dir}, nil, false)
	if err != nil || !bytes.Equal(gotNewer[SourceKeyKanjiVG].Data, newerBytes) || gotNewer[SourceKeyKanjiVG].URL != "kanjivg-20240101-main.zip" {
		t.Fatalf("expected newest dated kanjivg archive, got (%+v, %v)", gotNewer[SourceKeyKanjiVG], err)
	}
}

func TestHTTPSourceLoader_LocalModeMissingAndOversized(t *testing.T) {
	dir := t.TempDir()
	loader := NewHTTPSourceLoader(nil)

	if _, err := loader.Load(t.Context(), SourceConfig{SourceDir: dir}, nil, false); err == nil {
		t.Fatalf("expected error when local files are missing")
	}

	// Create an oversized .gz file (> 25 MiB)
	f, err := os.Create(filepath.Join(dir, "kanjidic2.xml.gz"))
	if err != nil {
		t.Fatalf("create oversized file: %v", err)
	}
	if err := f.Truncate(maxCompressedDownloadBytes + 1); err != nil {
		_ = f.Close()
		t.Fatalf("truncate: %v", err)
	}
	_ = f.Close()
	if err := os.WriteFile(filepath.Join(dir, "kradfile"), []byte("明 : 日 月\n"), 0o600); err != nil {
		t.Fatalf("write kradfile: %v", err)
	}

	if _, err := loader.Load(t.Context(), SourceConfig{SourceDir: dir}, nil, false); err == nil {
		t.Fatalf("expected error when local compressed file exceeds 25 MiB")
	}
}

func TestHTTPSourceLoader_RemoteModeAndConditionalCaching(t *testing.T) {
	kanjiPayload := []byte(sampleKANJIDIC2XML)
	kradPayload := []byte("海 : 汁 毋 母\n")

	var gotUserAgents []string
	var sawIfNoneMatch bool
	var sawIfModifiedSince bool

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUserAgents = append(gotUserAgents, r.Header.Get("User-Agent"))
		switch r.URL.Path {
		case "/kanjidic2.xml.gz":
			if r.Header.Get("If-None-Match") == `"etag-k"` && r.Header.Get("If-Modified-Since") == "Mon, 01 Jan 2024 00:00:00 GMT" {
				sawIfNoneMatch = true
				sawIfModifiedSince = true
				w.WriteHeader(http.StatusNotModified)
				return
			}
			w.Header().Set("ETag", `"etag-k"`)
			w.Header().Set("Last-Modified", "Mon, 01 Jan 2024 00:00:00 GMT")
			_, _ = w.Write(kanjiPayload)
		case "/kradfile.gz":
			if r.Header.Get("If-None-Match") == `"etag-r"` {
				w.WriteHeader(http.StatusNotModified)
				return
			}
			w.Header().Set("ETag", `"etag-r"`)
			_, _ = w.Write(kradPayload)
		case "/jmdict.gz":
			if r.Header.Get("If-None-Match") == `"etag-jm"` {
				w.WriteHeader(http.StatusNotModified)
				return
			}
			w.Header().Set("ETag", `"etag-jm"`)
			_, _ = w.Write([]byte("<JMdict/>"))
		case "/overlay.json":
			w.Header().Set("ETag", `"etag-ov"`)
			_, _ = w.Write([]byte(`{"schemaVersion":1,"entries":[]}`))
		case "/kanjivg-main.zip":
			if r.Header.Get("If-None-Match") == `"etag-kvg"` {
				w.WriteHeader(http.StatusNotModified)
				return
			}
			w.Header().Set("ETag", `"etag-kvg"`)
			_, _ = w.Write([]byte("PK\x03\x04kvg-zip"))
		case "/huge.gz":
			w.WriteHeader(http.StatusOK)
			chunk := bytes.Repeat([]byte("x"), 1<<20)
			for range 26 {
				_, _ = w.Write(chunk)
			}
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	loader := &HTTPSourceLoader{
		HTTPClient:        srv.Client(),
		allowInsecureHTTP: true,
	}

	cfg := SourceConfig{
		KanjidicURL: srv.URL + "/kanjidic2.xml.gz",
		KradfileURL: srv.URL + "/kradfile.gz",
		UserAgent:   "MomijiTest/1.0",
	}

	// First fetch
	first, err := loader.Load(t.Context(), cfg, nil, false)
	if err != nil {
		t.Fatalf("first remote Load failed: %v", err)
	}
	if first[SourceKeyKanjidic2].NotModified || first[SourceKeyKanjidic2].ETag != `"etag-k"` {
		t.Errorf("unexpected first kanjidic result: %+v", first[SourceKeyKanjidic2])
	}
	if first[SourceKeyKanjidic2].SHA256 != sha256Hex(kanjiPayload) {
		t.Errorf("unexpected sha256")
	}

	// Conditional 304 fetch
	prev := map[string]CachedSource{
		SourceKeyKanjidic2: {
			Key:          SourceKeyKanjidic2,
			ETag:         first[SourceKeyKanjidic2].ETag,
			LastModified: first[SourceKeyKanjidic2].LastModified,
			SHA256:       first[SourceKeyKanjidic2].SHA256,
		},
		SourceKeyKradfile: {
			Key:    SourceKeyKradfile,
			ETag:   first[SourceKeyKradfile].ETag,
			SHA256: first[SourceKeyKradfile].SHA256,
		},
	}

	second, err := loader.Load(t.Context(), cfg, prev, false)
	if err != nil {
		t.Fatalf("conditional remote Load failed: %v", err)
	}
	if !sawIfNoneMatch || !sawIfModifiedSince {
		t.Errorf("expected conditional headers to be sent on non-forced load")
	}
	if !second[SourceKeyKanjidic2].NotModified || second[SourceKeyKanjidic2].SHA256 != prev[SourceKeyKanjidic2].SHA256 {
		t.Errorf("expected NotModified=true preserving SHA256: %+v", second[SourceKeyKanjidic2])
	}
	if !second[SourceKeyKradfile].NotModified {
		t.Errorf("expected kradfile NotModified=true")
	}

	// Force fetch bypasses conditional headers
	forced, err := loader.Load(t.Context(), cfg, prev, true)
	if err != nil {
		t.Fatalf("forced remote Load failed: %v", err)
	}
	if forced[SourceKeyKanjidic2].NotModified || len(forced[SourceKeyKanjidic2].Data) == 0 {
		t.Errorf("expected forced load to download full payload")
	}

	for _, ua := range gotUserAgents {
		if ua != "MomijiTest/1.0" {
			t.Errorf("User-Agent = %q, want MomijiTest/1.0", ua)
		}
	}

	// Download cap > 25 MiB
	hugeCfg := cfg
	hugeCfg.KanjidicURL = srv.URL + "/huge.gz"
	if _, err := loader.Load(t.Context(), hugeCfg, nil, true); err == nil || !strings.Contains(err.Error(), "limit") {
		t.Errorf("expected download size limit error, got %v", err)
	}

	// Optional remote JMdict, overlay, and KanjiVG URLs
	optCfg := cfg
	optCfg.JMdictURL = srv.URL + "/jmdict.gz"
	optCfg.KanjiDEURL = srv.URL + "/overlay.json"
	optCfg.KanjiVGURL = srv.URL + "/kanjivg-main.zip"
	withOpt, err := loader.Load(t.Context(), optCfg, nil, false)
	if err != nil {
		t.Fatalf("remote Load with optional sources failed: %v", err)
	}
	if string(withOpt[SourceKeyJMdict].Data) != "<JMdict/>" || withOpt[SourceKeyJMdict].ETag != `"etag-jm"` {
		t.Errorf("unexpected optional jmdict result: %+v", withOpt[SourceKeyJMdict])
	}
	if string(withOpt[SourceKeyKanjiDEOverlay].Data) != `{"schemaVersion":1,"entries":[]}` {
		t.Errorf("unexpected optional overlay result: %+v", withOpt[SourceKeyKanjiDEOverlay])
	}
	if string(withOpt[SourceKeyKanjiVG].Data) != "PK\x03\x04kvg-zip" || withOpt[SourceKeyKanjiVG].ETag != `"etag-kvg"` {
		t.Errorf("unexpected remote kanjivg result: %+v", withOpt[SourceKeyKanjiVG])
	}

	prevOpt := map[string]CachedSource{
		SourceKeyJMdict:  {Key: SourceKeyJMdict, ETag: `"etag-jm"`, SHA256: withOpt[SourceKeyJMdict].SHA256},
		SourceKeyKanjiVG: {Key: SourceKeyKanjiVG, ETag: `"etag-kvg"`, SHA256: withOpt[SourceKeyKanjiVG].SHA256},
	}
	withOpt304, err := loader.Load(t.Context(), optCfg, prevOpt, false)
	if err != nil {
		t.Fatalf("remote Load conditional optional jmdict/kanjivg failed: %v", err)
	}
	if !withOpt304[SourceKeyJMdict].NotModified || withOpt304[SourceKeyJMdict].SHA256 != prevOpt[SourceKeyJMdict].SHA256 {
		t.Errorf("expected optional jmdict NotModified=true, got %+v", withOpt304[SourceKeyJMdict])
	}
	if !withOpt304[SourceKeyKanjiVG].NotModified || withOpt304[SourceKeyKanjiVG].SHA256 != prevOpt[SourceKeyKanjiVG].SHA256 {
		t.Errorf("expected kanjivg NotModified=true, got %+v", withOpt304[SourceKeyKanjiVG])
	}
}

func TestHTTPSourceLoader_RejectsInsecureHTTPByDefault(t *testing.T) {
	loader := NewHTTPSourceLoader(nil)
	_, err := loader.Load(context.Background(), SourceConfig{
		KanjidicURL: "http://example.com/kanjidic2.xml.gz",
		KradfileURL: "https://example.com/kradfile.gz",
	}, nil, false)
	if err == nil {
		t.Fatalf("expected error rejecting http:// URL when allowInsecureHTTP is false")
	}

	_, err = loader.Load(context.Background(), SourceConfig{
		KanjidicURL: "file:///etc/passwd",
		KradfileURL: "https://example.com/kradfile.gz",
	}, nil, false)
	if err == nil {
		t.Fatalf("expected error rejecting file:// URL")
	}

	_, err = loader.Load(context.Background(), SourceConfig{
		KanjidicURL: "https://example.com/kanjidic2.xml.gz",
		KradfileURL: "https://example.com/kradfile.gz",
		JMdictURL:   "http://example.com/JMdict.gz",
	}, nil, false)
	if err == nil {
		t.Fatalf("expected error rejecting http:// jmdict URL")
	}

	_, err = loader.Load(context.Background(), SourceConfig{
		KanjidicURL: "https://example.com/kanjidic2.xml.gz",
		KradfileURL: "https://example.com/kradfile.gz",
		KanjiVGURL:  "http://example.com/kanjivg.zip",
	}, nil, false)
	if err == nil {
		t.Fatalf("expected error rejecting http:// kanjivg URL")
	}

	_, err = loader.Load(context.Background(), SourceConfig{
		KanjidicURL: "https://example.com/kanjidic2.xml.gz",
		KradfileURL: "https://example.com/kradfile.gz",
		KanjiVGURL:  "https://user:secret@example.com/kanjivg.zip",
	}, nil, false)
	if err == nil || strings.Contains(err.Error(), "secret") {
		t.Fatalf("expected userinfo rejection without leaking secret, got %v", err)
	}

	// Verify CheckRedirect enforces HTTPS downgrade rejection even when caller provided CheckRedirect.
	customClient := &http.Client{
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return nil
		},
	}
	guardedLoader := NewHTTPSourceLoader(customClient)
	eff := guardedLoader.effectiveClient()
	downgradeReq, _ := http.NewRequest(http.MethodGet, "http://downgrade.example/kanjivg.zip", nil)
	if err := eff.CheckRedirect(downgradeReq, []*http.Request{downgradeReq}); err == nil {
		t.Fatalf("expected CheckRedirect to reject https->http downgrade")
	}

	_, err = loader.Load(context.Background(), SourceConfig{
		KanjidicURL: "https://example.com/kanjidic2.xml.gz",
		KradfileURL: "https://example.com/kradfile.gz",
		KanjiDEURL:  "http://example.com/de.json",
	}, nil, false)
	if err == nil {
		t.Fatalf("expected error rejecting http:// kanji_de_overlay URL")
	}
}
