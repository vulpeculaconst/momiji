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
	pkgjobs "github.com/vulpeculaconst/momiji/pkg/jobs"
)

func TestContextLogHandlerPropagatesRequestIDAcrossChain(t *testing.T) {
	t.Parallel()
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
	t.Parallel()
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

type noopJobStore struct{}

func (noopJobStore) CreateRun(_ context.Context, p pkgjobs.CreateRunParams) (pkgjobs.Run, error) {
	return pkgjobs.Run{ID: p.PublicID, Type: p.Type, Trigger: p.Trigger, Status: pkgjobs.StatusRunning}, nil
}

func (noopJobStore) UpdateProgress(context.Context, string, pkgjobs.Progress) error { return nil }

func (noopJobStore) CompleteRun(_ context.Context, p pkgjobs.CompleteRunParams) (pkgjobs.Run, error) {
	return pkgjobs.Run{ID: p.PublicID, Status: p.Status, ResultJSON: p.ResultJSON}, nil
}

func (noopJobStore) FailStaleRunning(context.Context, string) (int64, error) { return 0, nil }
func (noopJobStore) GetRun(context.Context, string) (pkgjobs.Run, error)     { return pkgjobs.Run{}, nil }

func (noopJobStore) ListRuns(context.Context, pkgjobs.ListFilter) ([]pkgjobs.Run, int, error) {
	return nil, 0, nil
}

func TestContextLogHandlerPropagatesBothRequestIDAndJobID(t *testing.T) {
	t.Parallel()
	var logBuf bytes.Buffer
	base := slog.NewJSONHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelDebug})
	logger := server.EnsureContextLogger(slog.New(base))

	runner := pkgjobs.NewRunner(noopJobStore{}, func() (string, error) {
		return "job-run-0001", nil
	}, logger)
	t.Cleanup(func() {
		_ = runner.Shutdown(context.Background())
	})

	deepWorker := func(ctx context.Context, log *slog.Logger) {
		log.InfoContext(ctx, "worker step", slog.String("phase", "upsert"))
		log.With(slog.String("job_id", "explicit-job")).InfoContext(ctx, "explicit with job_id")
		log.InfoContext(ctx, "explicit inline job_id", slog.String("job_id", "inline-job"))
	}

	handler, err := server.NewServer(server.Options{
		Logger: logger,
		RegisterAPI: func(api huma.API) {
			huma.Post(api, "/api/v1/trigger", func(ctx context.Context, _ *struct{}) (*struct{}, error) {
				_, runErr := runner.RunSync(ctx, "test.job", pkgjobs.TriggerAPI, `{}`, func(
					jobCtx context.Context,
					_ pkgjobs.Run,
					_ pkgjobs.ProgressFunc,
				) (string, error) {
					deepWorker(jobCtx, logger)
					return `{}`, nil
				})
				return &struct{}{}, runErr
			})
		},
	})
	if err != nil {
		t.Fatalf("server.NewServer: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/trigger", nil)
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("POST /api/v1/trigger status = %d, want 204; body=%s", rec.Code, rec.Body.String())
	}

	reqID := rec.Header().Get("X-Request-ID")
	if len(reqID) != 32 {
		t.Fatalf("X-Request-ID = %q, want 32-char hex", reqID)
	}

	lines := strings.Split(strings.TrimSpace(logBuf.String()), "\n")
	// Expect: job started, worker step, explicit with job_id, explicit inline job_id, job completed, http request
	if len(lines) != 6 {
		t.Fatalf("got %d log lines, want 6:\n%s", len(lines), logBuf.String())
	}

	for i, line := range lines {
		if count := strings.Count(line, `"request_id"`); count != 1 {
			t.Errorf("line %d expected 1 request_id, got %d: %s", i, count, line)
		}
		var entry map[string]any
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatalf("line %d unmarshal: %v", i, err)
		}
		if entry["request_id"] != reqID {
			t.Errorf("line %d request_id = %v, want %q", i, entry["request_id"], reqID)
		}

		msg, _ := entry["msg"].(string)
		if msg == "http request" {
			if _, hasJobID := entry["job_id"]; hasJobID {
				t.Errorf("http request line should not carry job_id: %s", line)
			}
			continue
		}
		if count := strings.Count(line, `"job_id"`); count != 1 {
			t.Errorf("line %d expected 1 job_id, got %d: %s", i, count, line)
		}
		switch msg {
		case "explicit with job_id":
			if entry["job_id"] != "explicit-job" {
				t.Errorf("line %d job_id = %v, want explicit-job", i, entry["job_id"])
			}
		case "explicit inline job_id":
			if entry["job_id"] != "inline-job" {
				t.Errorf("line %d job_id = %v, want inline-job", i, entry["job_id"])
			}
		default:
			if entry["job_id"] != "job-run-0001" {
				t.Errorf("line %d (%s) job_id = %v, want job-run-0001", i, msg, entry["job_id"])
			}
		}
	}
}
