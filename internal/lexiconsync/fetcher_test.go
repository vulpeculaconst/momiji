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
}
