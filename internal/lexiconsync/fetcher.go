package lexiconsync

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	maxCompressedDownloadBytes int64 = 25 << 20
	defaultFetchTimeout              = 60 * time.Second
	defaultUserAgent                 = "momiji-lexicon-sync/1.0"
)

// HTTPSourceLoader loads KANJIDIC2 and KRADFILE payloads from either a local
// directory or remote HTTPS endpoints with conditional GET caching.
type HTTPSourceLoader struct {
	HTTPClient        *http.Client
	allowInsecureHTTP bool
}

// NewHTTPSourceLoader constructs an HTTPSourceLoader with a safe default client when nil.
func NewHTTPSourceLoader(client *http.Client) *HTTPSourceLoader {
	if client == nil {
		client = &http.Client{Timeout: defaultFetchTimeout}
	}
	return &HTTPSourceLoader{HTTPClient: client}
}

// Load fetches kanjidic2 and kradfile payloads from cfg.SourceDir (when non-empty)
// or from cfg.KanjidicURL and cfg.KradfileURL over HTTPS.
func (l *HTTPSourceLoader) Load(
	ctx context.Context,
	cfg SourceConfig,
	prev map[string]CachedSource,
	force bool,
) (map[string]FetchedSource, error) {
	if sourceDir := strings.TrimSpace(cfg.SourceDir); sourceDir != "" {
		return l.loadLocal(ctx, sourceDir)
	}
	return l.loadRemote(ctx, cfg, prev, force)
}

func (l *HTTPSourceLoader) loadLocal(ctx context.Context, sourceDir string) (map[string]FetchedSource, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	cleanDir := filepath.Clean(sourceDir)
	root, err := os.OpenRoot(cleanDir)
	if err != nil {
		return nil, fmt.Errorf("open local source dir %q: %w", cleanDir, err)
	}
	defer func() {
		_ = root.Close()
	}()

	specs := []struct {
		key        string
		candidates []string
	}{
		{
			key:        SourceKeyKanjidic2,
			candidates: []string{"kanjidic2.xml.gz", "kanjidic2.xml"},
		},
		{
			key:        SourceKeyKradfile,
			candidates: []string{"kradfile.gz", "kradfile"},
		},
	}

	out := make(map[string]FetchedSource, len(specs))
	for _, spec := range specs {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		fetched, err := readLocalSource(root, spec.key, spec.candidates)
		if err != nil {
			return nil, err
		}
		out[spec.key] = fetched
	}

	return out, nil
}

func readLocalSource(root *os.Root, key string, candidates []string) (FetchedSource, error) {
	for _, name := range candidates {
		f, err := root.Open(name)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			return FetchedSource{}, fmt.Errorf("open local %s (%s): %w", key, name, err)
		}

		limit := maxDecompressedBytes
		if strings.HasSuffix(name, ".gz") {
			limit = maxCompressedDownloadBytes
		}

		data, readErr := readLimited(f, limit)
		closeErr := f.Close()
		if readErr != nil {
			return FetchedSource{}, fmt.Errorf("read local %s (%s): %w", key, name, readErr)
		}
		if closeErr != nil {
			return FetchedSource{}, fmt.Errorf("close local %s (%s): %w", key, name, closeErr)
		}

		if isGzipData(data) && int64(len(data)) > maxCompressedDownloadBytes {
			return FetchedSource{}, fmt.Errorf("local %s (%s) exceeds %d bytes compressed limit", key, name, maxCompressedDownloadBytes)
		}

		return FetchedSource{
			Key:    key,
			URL:    name,
			SHA256: sha256Hex(data),
			Data:   data,
		}, nil
	}

	return FetchedSource{}, fmt.Errorf("local %s source not found (tried %s)", key, strings.Join(candidates, ", "))
}

func (l *HTTPSourceLoader) loadRemote(
	ctx context.Context,
	cfg SourceConfig,
	prev map[string]CachedSource,
	force bool,
) (map[string]FetchedSource, error) {
	kanjidicURL, err := l.validateRemoteURL(SourceKeyKanjidic2, cfg.KanjidicURL)
	if err != nil {
		return nil, err
	}
	kradfileURL, err := l.validateRemoteURL(SourceKeyKradfile, cfg.KradfileURL)
	if err != nil {
		return nil, err
	}

	userAgent := strings.TrimSpace(cfg.UserAgent)
	if userAgent == "" {
		userAgent = defaultUserAgent
	}

	client := l.effectiveClient()

	specs := []struct {
		key       string
		parsedURL *url.URL
	}{
		{key: SourceKeyKanjidic2, parsedURL: kanjidicURL},
		{key: SourceKeyKradfile, parsedURL: kradfileURL},
	}

	out := make(map[string]FetchedSource, len(specs))
	for _, spec := range specs {
		var cached CachedSource
		if prev != nil {
			cached = prev[spec.key]
		}
		fetched, err := fetchRemoteSource(ctx, client, spec.key, spec.parsedURL.String(), userAgent, cached, force)
		if err != nil {
			return nil, err
		}
		out[spec.key] = fetched
	}

	return out, nil
}

func (l *HTTPSourceLoader) effectiveClient() *http.Client {
	base := l.HTTPClient
	if base == nil {
		base = &http.Client{Timeout: defaultFetchTimeout}
	}
	clientCopy := *base
	if clientCopy.CheckRedirect == nil && !l.allowInsecureHTTP {
		clientCopy.CheckRedirect = func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return errors.New("stopped after 10 redirects")
			}
			if req.URL.Scheme != "https" || req.URL.Host == "" {
				return fmt.Errorf("redirect target %q must use https", req.URL.String())
			}
			return nil
		}
	}
	return &clientCopy
}

func (l *HTTPSourceLoader) validateRemoteURL(key, raw string) (*url.URL, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, fmt.Errorf("%s url is required", key)
	}
	u, err := url.Parse(trimmed)
	if err != nil {
		return nil, fmt.Errorf("invalid %s url %q: %w", key, trimmed, err)
	}
	switch u.Scheme {
	case "https":
	case "http":
		if !l.allowInsecureHTTP {
			return nil, fmt.Errorf("%s url %q must use https", key, trimmed)
		}
	default:
		return nil, fmt.Errorf("%s url %q has unsupported scheme %q", key, trimmed, u.Scheme)
	}
	if u.Host == "" {
		return nil, fmt.Errorf("%s url %q must include a host", key, trimmed)
	}
	return u, nil
}

func fetchRemoteSource(
	ctx context.Context,
	client *http.Client,
	key string,
	targetURL string,
	userAgent string,
	cached CachedSource,
	force bool,
) (FetchedSource, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return FetchedSource{}, fmt.Errorf("create request for %s: %w", key, err)
	}
	req.Header.Set("User-Agent", userAgent)
	if !force {
		if cached.ETag != "" {
			req.Header.Set("If-None-Match", cached.ETag)
		}
		if cached.LastModified != "" {
			req.Header.Set("If-Modified-Since", cached.LastModified)
		}
	}

	resp, err := client.Do(req) // #nosec G704 -- URL scheme and host validated in validateRemoteURL and CheckRedirect
	if err != nil {
		return FetchedSource{}, fmt.Errorf("fetch %s: %w", key, err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode == http.StatusNotModified {
		return FetchedSource{
			Key:          key,
			URL:          targetURL,
			ETag:         firstNonEmpty(resp.Header.Get("ETag"), cached.ETag),
			LastModified: firstNonEmpty(resp.Header.Get("Last-Modified"), cached.LastModified),
			SHA256:       cached.SHA256,
			NotModified:  true,
		}, nil
	}

	if resp.StatusCode != http.StatusOK {
		return FetchedSource{}, fmt.Errorf("fetch %s: unexpected HTTP status %d", key, resp.StatusCode)
	}

	data, err := readLimited(resp.Body, maxCompressedDownloadBytes)
	if err != nil {
		return FetchedSource{}, fmt.Errorf("read %s response: %w", key, err)
	}

	return FetchedSource{
		Key:          key,
		URL:          targetURL,
		ETag:         strings.TrimSpace(resp.Header.Get("ETag")),
		LastModified: strings.TrimSpace(resp.Header.Get("Last-Modified")),
		SHA256:       sha256Hex(data),
		Data:         data,
	}, nil
}

func readLimited(r io.Reader, limit int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("payload exceeds %d bytes limit", limit)
	}
	return data, nil
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if trimmed := strings.TrimSpace(v); trimmed != "" {
			return trimmed
		}
	}
	return ""
}
