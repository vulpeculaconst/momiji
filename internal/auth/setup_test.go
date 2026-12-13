package auth

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"path/filepath"
	"strings"
	"testing"

	"github.com/vulpeculaconst/momiji/internal/db"
)

func TestSetupTokenManagerLifecycle(t *testing.T) {
	ctx := t.Context()
	database, err := db.Open(ctx, filepath.Join(t.TempDir(), "setup.db"))
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })
	if err := database.Migrate(ctx); err != nil {
		t.Fatalf("db.Migrate: %v", err)
	}

	// Env token must never be logged.
	var logBuf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logBuf, nil))
	envSecret := "super-secret-env-setup-token-32-chars!"
	mgr, err := NewSetupTokenManager(ctx, database, true, envSecret, logger)
	if err != nil {
		t.Fatalf("NewSetupTokenManager(env): %v", err)
	}
	if !mgr.Active() {
		t.Fatal("expected env setup manager active")
	}
	if strings.Contains(logBuf.String(), envSecret) {
		t.Fatalf("env setup token leaked into logs: %s", logBuf.String())
	}
	if err := mgr.Verify(envSecret); err != nil {
		t.Fatalf("Verify(envSecret) = %v, want nil", err)
	}

	// Generated token burns permanently after 5 failed attempts.
	logBuf.Reset()
	genMgr, err := NewSetupTokenManager(ctx, database, true, "", logger)
	if err != nil {
		t.Fatalf("NewSetupTokenManager(gen): %v", err)
	}
	var entry map[string]any
	if err := json.Unmarshal(bytes.TrimSpace(logBuf.Bytes()), &entry); err != nil {
		t.Fatalf("unmarshal log: %v", err)
	}
	token, _ := entry["setup_token"].(string)
	if len(token) < 32 {
		t.Fatalf("expected generated setup_token in log, got %q", token)
	}

	for i := range maxSetupTokenFailures {
		if err := genMgr.Verify("wrong-token"); !errors.Is(err, ErrInvalidSetupToken) {
			t.Fatalf("attempt %d: Verify(wrong) = %v, want ErrInvalidSetupToken", i, err)
		}
	}
	if genMgr.Active() {
		t.Fatal("expected setup manager burned after 5 failures")
	}
	if err := genMgr.Verify(token); !errors.Is(err, ErrInvalidSetupToken) {
		t.Fatalf("Verify(correct after burn) = %v, want ErrInvalidSetupToken", err)
	}

	// Disabled setup manager stays inactive.
	offMgr, err := NewSetupTokenManager(ctx, database, false, envSecret, logger)
	if err != nil {
		t.Fatalf("NewSetupTokenManager(disabled): %v", err)
	}
	if offMgr.Active() {
		t.Fatal("expected disabled setup manager inactive")
	}
}
