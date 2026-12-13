package server_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"

	"github.com/vulpeculaconst/momiji/internal/server"
)

func TestContextLogHandlerPropagatesRequestIDAcrossChain(t *testing.T) {
	var logBuf bytes.Buffer
	base := slog.NewJSONHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelDebug})
	logger := slog.New(server.NewContextLogHandler(base))

	// Simulate a downstream service helper that does not import server or know about RequestID.
	deepServiceCall := func(ctx context.Context, log *slog.Logger) {
		log.InfoContext(ctx, "deep service step", slog.String("stage", "persist"))
	}

	handler, err := server.NewServer(server.Options{
		Logger: logger,
		RegisterAPI: func(api huma.API) {
			huma.Get(api, "/api/v1/chain", func(ctx context.Context, _ *struct{}) (*struct{}, error) {
				deepServiceCall(ctx, logger)
				return &struct{}{}, nil
			})
		},
	})
	if err != nil {
		t.Fatalf("server.NewServer: %v", err)
	}

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/chain", nil))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("GET /api/v1/chain status = %d, want 204", rec.Code)
	}

	reqID := rec.Header().Get("X-Request-ID")
	if len(reqID) != 32 {
		t.Fatalf("X-Request-ID = %q, want 32-char hex", reqID)
	}

	lines := strings.Split(strings.TrimSpace(logBuf.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("got %d log lines, want 2:\n%s", len(lines), logBuf.String())
	}

	for i, line := range lines {
		var entry map[string]any
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatalf("line %d unmarshal: %v", i, err)
		}
		if entry["request_id"] != reqID {
			t.Errorf("line %d request_id = %v, want %q; entry=%v", i, entry["request_id"], reqID, entry)
		}
	}
}

func TestContextLogHandlerDeduplicationAndIdempotency(t *testing.T) {
	var logBuf bytes.Buffer
	base := slog.NewJSONHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelDebug})
	h1 := server.NewContextLogHandler(base)
	h2 := server.NewContextLogHandler(h1)
	if h1 != h2 {
		t.Fatal("NewContextLogHandler should be idempotent")
	}

	logger := server.EnsureContextLogger(slog.New(h1))
	if server.EnsureContextLogger(logger) != logger {
		t.Fatal("EnsureContextLogger should be idempotent")
	}

	// Logs outside a request omit request_id cleanly.
	logger.InfoContext(t.Context(), "startup event")

	// Logs with explicit request_id via With or inline do not duplicate the key.
	withLogger := logger.With(slog.String("request_id", "explicit-with"))
	withReq := httptest.NewRequest(http.MethodGet, "/", nil)
	handler := server.RequestID(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		withLogger.InfoContext(r.Context(), "with attr")
		logger.InfoContext(r.Context(), "inline attr", slog.String("request_id", "explicit-inline"))
		logger.WithGroup("sub").InfoContext(r.Context(), "grouped attr")
	}))
	handler.ServeHTTP(httptest.NewRecorder(), withReq)

	lines := strings.Split(strings.TrimSpace(logBuf.String()), "\n")
	if len(lines) != 4 {
		t.Fatalf("got %d log lines, want 4:\n%s", len(lines), logBuf.String())
	}

	var e0, e1, e2, e3 map[string]any
	_ = json.Unmarshal([]byte(lines[0]), &e0)
	_ = json.Unmarshal([]byte(lines[1]), &e1)
	_ = json.Unmarshal([]byte(lines[2]), &e2)
	_ = json.Unmarshal([]byte(lines[3]), &e3)

	if _, exists := e0["request_id"]; exists {
		t.Errorf("startup event should not have request_id: %v", e0)
	}
	if e1["request_id"] != "explicit-with" {
		t.Errorf("with attr request_id = %v, want explicit-with", e1["request_id"])
	}
	if e2["request_id"] != "explicit-inline" {
		t.Errorf("inline attr request_id = %v, want explicit-inline", e2["request_id"])
	}
	if sub, ok := e3["sub"].(map[string]any); !ok || sub["request_id"] == "" {
		t.Errorf("grouped log should include request_id inside group or top-level: %v", e3)
	}
}
