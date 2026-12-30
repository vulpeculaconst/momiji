// Package dbtest provides fast, isolated, pre-migrated SQLite databases for tests.
//
// It migrates the embedded schema once into a WAL-checkpointed template snapshot
// (cached on disk keyed by db.MigrationsDigest) and clones those bytes into each
// test's temp directory before calling db.Open. Every test still exercises real
// WAL mode, split reader/writer pools, foreign_keys(1), query_only(1), and
// hardened file permissions.
package dbtest

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/vulpeculaconst/momiji/internal/db"
)

var (
	templateOnce  sync.Once
	templateBytes []byte
	templateErr   error
)

// Open creates a fresh, isolated, fully migrated SQLite database in t.TempDir()
// and registers cleanup to close it when the test finishes.
func Open(t testing.TB) *db.DB {
	t.Helper()
	return OpenPath(t, filepath.Join(t.TempDir(), "test.db"))
}

// OpenPath clones the pre-migrated template database to dbPath, opens hardened
// WAL reader/writer pools without re-running migrations, and registers cleanup.
func OpenPath(t testing.TB, dbPath string) *db.DB {
	t.Helper()

	data, err := loadTemplate()
	if err != nil {
		t.Fatalf("dbtest: build template: %v", err)
	}

	parentDir := filepath.Dir(dbPath)
	if err := os.MkdirAll(parentDir, 0o700); err != nil {
		t.Fatalf("dbtest: mkdir parent: %v", err)
	}
	if err := os.WriteFile(dbPath, data, 0o600); err != nil {
		t.Fatalf("dbtest: write template copy: %v", err)
	}

	database, err := db.Open(t.Context(), dbPath)
	if err != nil {
		t.Fatalf("dbtest: db.Open: %v", err)
	}
	t.Cleanup(func() {
		_ = database.Close()
	})
	return database
}

func loadTemplate() ([]byte, error) {
	templateOnce.Do(func() {
		templateBytes, templateErr = loadOrBuildTemplate()
	})
	return templateBytes, templateErr
}

func loadOrBuildTemplate() ([]byte, error) {
	digest := db.MigrationsDigest()
	cachePath := templateCachePath(digest)
	if cachePath != "" {
		//nolint:gosec // G304: cachePath is derived from os.UserCacheDir and a hex SHA-256 digest.
		if data, err := os.ReadFile(cachePath); err == nil && len(data) > 0 {
			return data, nil
		}
	}

	data, err := buildTemplate()
	if err != nil {
		return nil, err
	}

	if cachePath != "" {
		writeCacheBestEffort(cachePath, data)
	}
	return data, nil
}

func templateCachePath(digest string) string {
	if len(digest) < 16 {
		return ""
	}
	cacheRoot, err := os.UserCacheDir()
	if err != nil || cacheRoot == "" {
		return ""
	}
	return filepath.Join(cacheRoot, "momiji-dbtest", "schema-"+digest[:16]+".db")
}

func buildTemplate() ([]byte, error) {
	tmpDir, err := os.MkdirTemp("", "momiji-dbtest-tmpl-*")
	if err != nil {
		return nil, fmt.Errorf("create temp dir: %w", err)
	}
	defer func() {
		_ = os.RemoveAll(tmpDir)
	}()

	tmplPath := filepath.Join(tmpDir, "template.db")
	ctx := context.Background()
	database, err := db.Open(ctx, tmplPath)
	if err != nil {
		return nil, fmt.Errorf("open template db: %w", err)
	}
	if err := database.Migrate(ctx); err != nil {
		_ = database.Close()
		return nil, fmt.Errorf("migrate template db: %w", err)
	}
	// Closing the last WAL connection cleanly checkpoints and removes -wal/-shm.
	if err := database.Close(); err != nil {
		return nil, fmt.Errorf("close template db: %w", err)
	}
	if _, err := os.Stat(tmplPath + "-wal"); !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("template WAL sidecar still exists after close: %w", err)
	}

	//nolint:gosec // G304: tmplPath is created inside our own os.MkdirTemp directory.
	data, err := os.ReadFile(tmplPath)
	if err != nil {
		return nil, fmt.Errorf("read template db: %w", err)
	}
	return data, nil
}

func writeCacheBestEffort(cachePath string, data []byte) {
	cacheDir := filepath.Dir(cachePath)
	if err := os.MkdirAll(cacheDir, 0o700); err != nil {
		return
	}
	tmpFile, err := os.CreateTemp(cacheDir, "schema-*.tmp")
	if err != nil {
		return
	}
	tmpPath := tmpFile.Name()
	success := false
	defer func() {
		if !success {
			_ = os.Remove(tmpPath)
		}
	}()

	if _, err := tmpFile.Write(data); err != nil {
		_ = tmpFile.Close()
		return
	}
	if err := tmpFile.Chmod(0o600); err != nil {
		_ = tmpFile.Close()
		return
	}
	if err := tmpFile.Close(); err != nil {
		return
	}
	if err := os.Rename(tmpPath, cachePath); err != nil {
		return
	}
	success = true
}
