package db

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

var (
	localTemplateOnce  sync.Once
	localTemplateBytes []byte
	localTemplateErr   error
)

// openTemplateDB clones a pre-migrated, WAL-checkpointed template database into
// t.TempDir() so non-migration tests in package db skip re-running all migrations.
func openTemplateDB(t testing.TB) *DB {
	t.Helper()

	localTemplateOnce.Do(func() {
		localTemplateBytes, localTemplateErr = loadOrBuildLocalTemplate()
	})
	if localTemplateErr != nil {
		t.Fatalf("openTemplateDB: build template: %v", localTemplateErr)
	}

	dbPath := filepath.Join(t.TempDir(), "test.db")
	if err := os.WriteFile(dbPath, localTemplateBytes, 0o600); err != nil {
		t.Fatalf("openTemplateDB: write template copy: %v", err)
	}

	database, err := Open(t.Context(), dbPath)
	if err != nil {
		t.Fatalf("openTemplateDB: Open: %v", err)
	}
	t.Cleanup(func() {
		_ = database.Close()
	})
	return database
}

func loadOrBuildLocalTemplate() ([]byte, error) {
	digest := MigrationsDigest()
	var cachePath string
	if len(digest) >= 16 {
		if cacheRoot, err := os.UserCacheDir(); err == nil && cacheRoot != "" {
			cachePath = filepath.Join(cacheRoot, "momiji-dbtest", "schema-"+digest[:16]+".db")
			if data, err := os.ReadFile(cachePath); err == nil && len(data) > 0 {
				return data, nil
			}
		}
	}

	tmpDir, err := os.MkdirTemp("", "momiji-db-tmpl-*")
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = os.RemoveAll(tmpDir)
	}()

	tmplPath := filepath.Join(tmpDir, "template.db")
	ctx := context.Background()
	database, err := Open(ctx, tmplPath)
	if err != nil {
		return nil, err
	}
	if err := database.Migrate(ctx); err != nil {
		_ = database.Close()
		return nil, err
	}
	if err := database.Close(); err != nil {
		return nil, err
	}
	if _, err := os.Stat(tmplPath + "-wal"); !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}

	data, err := os.ReadFile(tmplPath)
	if err != nil {
		return nil, err
	}

	if cachePath != "" {
		if mkErr := os.MkdirAll(filepath.Dir(cachePath), 0o700); mkErr == nil {
			if tmpFile, createErr := os.CreateTemp(filepath.Dir(cachePath), "schema-*.tmp"); createErr == nil {
				tmpPath := tmpFile.Name()
				if _, wErr := tmpFile.Write(data); wErr == nil && tmpFile.Chmod(0o600) == nil && tmpFile.Close() == nil {
					if rErr := os.Rename(tmpPath, cachePath); rErr != nil {
						_ = os.Remove(tmpPath)
					}
				} else {
					_ = tmpFile.Close()
					_ = os.Remove(tmpPath)
				}
			}
		}
	}
	return data, nil
}
