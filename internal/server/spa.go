package server

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"path"
	"strings"

	"github.com/vulpeculaconst/momiji/web"
)

// SPAOptions configures static SPA and PWA file serving behavior.
type SPAOptions struct {
	// DisableCache forces Cache-Control: no-store on all static responses.
	DisableCache bool
}

// NewEmbeddedSPAHandler returns an SPA static & history-fallback handler backed
// by Momiji's embedded production web.DistFS.
func NewEmbeddedSPAHandler() (http.Handler, error) {
	subFS, err := fs.Sub(web.DistFS, "dist")
	if err != nil {
		return nil, fmt.Errorf("server: open embedded dist fs: %w", err)
	}
	return NewSPAHandler(subFS, SPAOptions{}), nil
}

// NewSPAHandler returns an SPA static & history-fallback handler backed by fsys.
func NewSPAHandler(fsys fs.FS, opts SPAOptions) http.Handler {
	if fsys == nil {
		return http.NotFoundHandler()
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
			return
		}

		reqPath := r.URL.Path
		if strings.HasPrefix(reqPath, "/api/") || reqPath == "/api" || reqPath == "/healthz" {
			http.NotFound(w, r)
			return
		}

		relPath := strings.TrimPrefix(reqPath, "/")
		if relPath == "" {
			serveSPAIndex(w, r, fsys, opts.DisableCache)
			return
		}

		if !isSafeRelPath(relPath) {
			http.NotFound(w, r)
			return
		}

		if strings.HasSuffix(strings.ToLower(path.Base(relPath)), ".map") {
			http.NotFound(w, r)
			return
		}

		if info, err := fs.Stat(fsys, relPath); err == nil && !info.IsDir() {
			serveStaticFile(w, r, fsys, relPath, info, opts.DisableCache)
			return
		}

		// Missing files with extensions (e.g. /assets/missing.js, /foo.png) must 404
		// rather than returning index.html.
		if strings.Contains(path.Base(relPath), ".") {
			http.NotFound(w, r)
			return
		}

		serveSPAIndex(w, r, fsys, opts.DisableCache)
	})
}

func isSafeRelPath(relPath string) bool {
	if strings.HasSuffix(relPath, "/") {
		return false
	}
	for seg := range strings.SplitSeq(relPath, "/") {
		if seg == "" || seg == "." || seg == ".." || strings.HasPrefix(seg, ".") {
			return false
		}
	}
	return true
}

func serveSPAIndex(w http.ResponseWriter, r *http.Request, fsys fs.FS, disableCache bool) {
	info, err := fs.Stat(fsys, "index.html")
	if err != nil || info.IsDir() {
		http.NotFound(w, r)
		return
	}
	serveStaticFile(w, r, fsys, "index.html", info, disableCache)
}

func serveStaticFile(w http.ResponseWriter, r *http.Request, fsys fs.FS, relPath string, info fs.FileInfo, disableCache bool) {
	f, err := fsys.Open(relPath)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer func() {
		_ = f.Close()
	}()

	var rs io.ReadSeeker
	if seeker, ok := f.(io.ReadSeeker); ok {
		rs = seeker
	} else {
		data, err := io.ReadAll(f)
		if err != nil {
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}
		rs = bytes.NewReader(data)
	}

	w.Header().Set("Cache-Control", cacheControlForAsset(relPath, disableCache))
	if strings.HasSuffix(relPath, ".webmanifest") {
		w.Header().Set("Content-Type", "application/manifest+json; charset=utf-8")
	}
	http.ServeContent(w, r, path.Base(relPath), info.ModTime(), rs)
}

func cacheControlForAsset(relPath string, disableCache bool) string {
	if disableCache {
		return "no-store"
	}
	if strings.HasPrefix(relPath, "assets/") {
		return "public, max-age=31536000, immutable"
	}
	switch relPath {
	case "index.html", "sw.js", "registerSW.js", "manifest.webmanifest", "theme-init.js":
		return "no-cache"
	default:
		return "public, max-age=86400"
	}
}
