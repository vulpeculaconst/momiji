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
	"slices"
	"strings"
	"time"
)

const (
	maxCompressedDownloadBytes         int64 = 25 << 20
	maxKanjiVGCompressedBytes          int64 = 32 << 20
	maxJMdictCompressedBytes           int64 = 64 << 20
	maxJMdictDecompressedBytes         int64 = 400 << 20
	maxJMdictFuriganaCompressedBytes   int64 = 32 << 20
	maxJMdictFuriganaDecompressedBytes int64 = 128 << 20
	maxWaDokuCompressedBytes           int64 = 96 << 20
	maxWaDokuDecompressedBytes         int64 = 512 << 20
	defaultFetchTimeout                      = 180 * time.Second
	defaultUserAgent                         = "momiji-lexicon-sync/1.0"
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
		key             string
		candidates      []string
		optional        bool
		maxCompressed   int64
		maxUncompressed int64
	}{
		{
			key:             SourceKeyKanjidic2,
			candidates:      []string{"kanjidic2.xml.gz", "kanjidic2.xml"},
			maxCompressed:   maxCompressedDownloadBytes,
			maxUncompressed: maxDecompressedBytes,
		},
		{
			key:             SourceKeyKradfile,
			candidates:      []string{"kradfile.gz", "kradfile"},
			maxCompressed:   maxCompressedDownloadBytes,
			maxUncompressed: maxDecompressedBytes,
		},
		{
			key:             SourceKeyJMdict,
			candidates:      []string{"JMdict.gz", "JMdict", "jmdict.xml.gz", "jmdict.xml"},
			optional:        true,
			maxCompressed:   maxJMdictCompressedBytes,
			maxUncompressed: maxJMdictDecompressedBytes,
		},
		{
			key: SourceKeyJMdictFurigana,
			candidates: []string{
				"JmdictFurigana.json.tar.gz",
				"JmdictFurigana.json.gz",
				"JmdictFurigana.json.zip",
				"JmdictFurigana.json",
				"jmdict_furigana.json.tar.gz",
				"jmdict_furigana.json.gz",
				"jmdict_furigana.json.zip",
				"jmdict_furigana.json",
			},
			optional:        true,
			maxCompressed:   maxJMdictFuriganaCompressedBytes,
			maxUncompressed: maxJMdictFuriganaDecompressedBytes,
		},
		{
			key:             SourceKeyKanjiDEOverlay,
			candidates:      []string{"kanji_glosses_de.json.gz", "kanji_glosses_de.json"},
			optional:        true,
			maxCompressed:   maxCompressedDownloadBytes,
			maxUncompressed: maxDecompressedBytes,
		},
		{
			key:             SourceKeyKanjiVG,
			candidates:      []string{"kanjivg-main.zip", "kanjivg.zip", "kanjivg.xml.gz", "kanjivg.xml"},
			optional:        true,
			maxCompressed:   maxKanjiVGCompressedBytes,
			maxUncompressed: maxKanjiVGTotalDecompressedBytes,
		},
		{
			key: SourceKeyWaDoku,
			candidates: []string{
				"wadoku-xml-latest.tar.xz",
				"wadoku.xml.tar.xz",
				"wadoku.tar.xz",
				"wadoku.xml.gz",
				"wadoku.xml",
			},
			optional:        true,
			maxCompressed:   maxWaDokuCompressedBytes,
			maxUncompressed: maxWaDokuDecompressedBytes,
		},
	}

	out := make(map[string]FetchedSource, len(specs))
	for _, spec := range specs {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		candidates := spec.candidates
		if spec.key == SourceKeyKanjiVG {
			if globMatches := findLocalArchives(root, "kanjivg-", "-main.zip"); len(globMatches) > 0 {
				candidates = append(slices.Clone(candidates), globMatches...)
			}
		}
		if spec.key == SourceKeyWaDoku {
			if globMatches := findLocalArchives(root, "wadoku-xml-", ".tar.xz"); len(globMatches) > 0 {
				candidates = append(slices.Clone(candidates), globMatches...)
			}
		}
		fetched, found, err := readLocalSource(root, spec.key, candidates, spec.maxCompressed, spec.maxUncompressed)
		if err != nil {
			return nil, err
		}
		if !found {
			if spec.optional {
				continue
			}
			return nil, fmt.Errorf("local %s source not found (tried %s)", spec.key, strings.Join(spec.candidates, ", "))
		}
		out[spec.key] = fetched
	}

	return out, nil
}

func findLocalArchives(root *os.Root, prefix, suffix string) []string {
	dir, err := root.Open(".")
	if err != nil {
		return nil
	}
	defer func() {
		_ = dir.Close()
	}()
	entries, err := dir.ReadDir(-1)
	if err != nil {
		return nil
	}
	var matches []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if strings.HasPrefix(name, prefix) && strings.HasSuffix(name, suffix) {
			matches = append(matches, name)
		}
	}
	slices.Sort(matches)
	slices.Reverse(matches)
	return matches
}

func isXZData(data []byte) bool {
	return len(data) >= 6 &&
		data[0] == 0xfd && data[1] == '7' && data[2] == 'z' &&
		data[3] == 'X' && data[4] == 'Z' && data[5] == 0x00
}

func readLocalSource(
	root *os.Root,
	key string,
	candidates []string,
	maxCompressed int64,
	maxUncompressed int64,
) (FetchedSource, bool, error) {
	for _, name := range candidates {
		f, err := root.Open(name)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			return FetchedSource{}, false, fmt.Errorf("open local %s (%s): %w", key, name, err)
		}

		limit := maxUncompressed
		if strings.HasSuffix(name, ".gz") || strings.HasSuffix(name, ".zip") || strings.HasSuffix(name, ".xz") {
			limit = maxCompressed
		}

		data, readErr := readLimited(f, limit)
		closeErr := f.Close()
		if readErr != nil {
			return FetchedSource{}, false, fmt.Errorf("read local %s (%s): %w", key, name, readErr)
		}
		if closeErr != nil {
			return FetchedSource{}, false, fmt.Errorf("close local %s (%s): %w", key, name, closeErr)
		}

		if (isGzipData(data) || isXZData(data) || (len(data) >= 4 && data[0] == 'P' && data[1] == 'K')) && int64(len(data)) > maxCompressed {
			return FetchedSource{}, false, fmt.Errorf("local %s (%s) exceeds %d bytes compressed limit", key, name, maxCompressed)
		}

		return FetchedSource{
			Key:    key,
			URL:    name,
			SHA256: sha256Hex(data),
			Data:   data,
		}, true, nil
	}

	return FetchedSource{}, false, nil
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

	type remoteSpec struct {
		key           string
		parsedURL     *url.URL
		maxCompressed int64
	}
	specs := []remoteSpec{
		{key: SourceKeyKanjidic2, parsedURL: kanjidicURL, maxCompressed: maxCompressedDownloadBytes},
		{key: SourceKeyKradfile, parsedURL: kradfileURL, maxCompressed: maxCompressedDownloadBytes},
	}

	if rawJMdict := strings.TrimSpace(cfg.JMdictURL); rawJMdict != "" {
		jmdictURL, urlErr := l.validateRemoteURL(SourceKeyJMdict, rawJMdict)
		if urlErr != nil {
			return nil, urlErr
		}
		specs = append(specs, remoteSpec{
			key:           SourceKeyJMdict,
			parsedURL:     jmdictURL,
			maxCompressed: maxJMdictCompressedBytes,
		})
	}
	if rawFurigana := strings.TrimSpace(cfg.JMdictFuriganaURL); rawFurigana != "" {
		furiganaURL, urlErr := l.validateRemoteURL(SourceKeyJMdictFurigana, rawFurigana)
		if urlErr != nil {
			return nil, urlErr
		}
		specs = append(specs, remoteSpec{
			key:           SourceKeyJMdictFurigana,
			parsedURL:     furiganaURL,
			maxCompressed: maxJMdictFuriganaCompressedBytes,
		})
	}
	if rawOverlay := strings.TrimSpace(cfg.KanjiDEURL); rawOverlay != "" {
		overlayURL, urlErr := l.validateRemoteURL(SourceKeyKanjiDEOverlay, rawOverlay)
		if urlErr != nil {
			return nil, urlErr
		}
		specs = append(specs, remoteSpec{
			key:           SourceKeyKanjiDEOverlay,
			parsedURL:     overlayURL,
			maxCompressed: maxCompressedDownloadBytes,
		})
	}
	if rawKanjiVG := strings.TrimSpace(cfg.KanjiVGURL); rawKanjiVG != "" {
		kanjivgURL, urlErr := l.validateRemoteURL(SourceKeyKanjiVG, rawKanjiVG)
		if urlErr != nil {
			return nil, urlErr
		}
		specs = append(specs, remoteSpec{
			key:           SourceKeyKanjiVG,
			parsedURL:     kanjivgURL,
			maxCompressed: maxKanjiVGCompressedBytes,
		})
	}
	if rawWaDoku := strings.TrimSpace(cfg.WaDokuURL); rawWaDoku != "" {
		wadokuURL, urlErr := l.validateRemoteURL(SourceKeyWaDoku, rawWaDoku)
		if urlErr != nil {
			return nil, urlErr
		}
		specs = append(specs, remoteSpec{
			key:           SourceKeyWaDoku,
			parsedURL:     wadokuURL,
			maxCompressed: maxWaDokuCompressedBytes,
		})
	}

	out := make(map[string]FetchedSource, len(specs))
	for _, spec := range specs {
		var cached CachedSource
		if prev != nil {
			cached = prev[spec.key]
		}
		fetched, err := fetchRemoteSource(ctx, client, spec.key, spec.parsedURL.String(), userAgent, cached, force, spec.maxCompressed)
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
	if !l.allowInsecureHTTP {
		prevCheck := clientCopy.CheckRedirect
		clientCopy.CheckRedirect = func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return errors.New("stopped after 10 redirects")
			}
			if req.URL == nil || req.URL.Scheme != "https" || req.URL.Host == "" || req.URL.Hostname() == "" {
				return fmt.Errorf("redirect target %q must use https with valid host", redactURLForError(req.URL))
			}
			if req.URL.User != nil {
				return fmt.Errorf("redirect target %q must not contain userinfo", redactURLForError(req.URL))
			}
			if prevCheck != nil {
				return prevCheck(req, via)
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
		if urlErr, ok := errors.AsType[*url.Error](err); ok && urlErr.Err != nil {
			return nil, fmt.Errorf("invalid %s url: %w", key, urlErr.Err)
		}
		return nil, fmt.Errorf("invalid %s url", key)
	}
	if u.User != nil {
		return nil, fmt.Errorf("%s url %q must not contain userinfo", key, redactURLForError(u))
	}
	switch u.Scheme {
	case "https":
	case "http":
		if !l.allowInsecureHTTP {
			return nil, fmt.Errorf("%s url %q must use https", key, redactURLForError(u))
		}
	default:
		return nil, fmt.Errorf("%s url %q has unsupported scheme %q", key, redactURLForError(u), u.Scheme)
	}
	if u.Host == "" || u.Hostname() == "" {
		return nil, fmt.Errorf("%s url %q must include a host", key, redactURLForError(u))
	}
	return u, nil
}

func redactURLForError(u *url.URL) string {
	if u == nil {
		return ""
	}
	clean := *u
	clean.User = nil
	clean.RawQuery = ""
	clean.Fragment = ""
	return clean.Redacted()
}

func redactRawURLForError(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || (u.Host == "" && u.Scheme == "") {
		return "<redacted>"
	}
	return redactURLForError(u)
}

func redactTransportError(err error) error {
	if err == nil {
		return nil
	}
	if urlErr, ok := errors.AsType[*url.Error](err); ok {
		inner := urlErr.Err
		if inner != nil && !errors.Is(inner, err) {
			inner = redactTransportError(inner)
		}
		return &url.Error{
			Op:  urlErr.Op,
			URL: redactRawURLForError(urlErr.URL),
			Err: inner,
		}
	}
	return err
}

func fetchRemoteSource(
	ctx context.Context,
	client *http.Client,
	key string,
	targetURL string,
	userAgent string,
	cached CachedSource,
	force bool,
	maxBytes int64,
) (FetchedSource, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return FetchedSource{}, fmt.Errorf("create request for %s: %w", key, redactTransportError(err))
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
		return FetchedSource{}, fmt.Errorf("fetch %s: %w", key, redactTransportError(err))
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

	data, err := readLimited(resp.Body, maxBytes)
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
