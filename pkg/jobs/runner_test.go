package jobs_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/vulpeculaconst/momiji/pkg/jobs"
)

// memoryStore is a thread-safe in-memory Store for testing Runner behavior.
type memoryStore struct {
	mu      sync.Mutex
	order   []string
	runs    map[string]jobs.Run
	running map[string]string // jobType -> publicID
}

func newMemoryStore() *memoryStore {
	return &memoryStore{
		runs:    make(map[string]jobs.Run),
		running: make(map[string]string),
	}
}

func (s *memoryStore) CreateRun(_ context.Context, params jobs.CreateRunParams) (jobs.Run, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.running[params.Type]; exists {
		return jobs.Run{}, jobs.ErrAlreadyRunning
	}

	run := jobs.Run{
		ID:         params.PublicID,
		Type:       params.Type,
		Trigger:    params.Trigger,
		Status:     jobs.StatusRunning,
		ParamsJSON: params.ParamsJSON,
		StartedAt:  time.Now().UTC(),
	}
	s.runs[run.ID] = run
	s.order = append(s.order, run.ID)
	s.running[run.Type] = run.ID
	return cloneRun(run), nil
}

func (s *memoryStore) UpdateProgress(_ context.Context, publicID string, progress jobs.Progress) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	run, ok := s.runs[publicID]
	if !ok {
		return jobs.ErrNotFound
	}
	if run.Status != jobs.StatusRunning {
		return jobs.ErrNotRunning
	}
	run.Progress = progress
	s.runs[publicID] = run
	return nil
}

func (s *memoryStore) CompleteRun(_ context.Context, params jobs.CompleteRunParams) (jobs.Run, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	run, ok := s.runs[params.PublicID]
	if !ok {
		return jobs.Run{}, jobs.ErrNotFound
	}
	if run.Status != jobs.StatusRunning {
		return jobs.Run{}, jobs.ErrNotRunning
	}

	now := time.Now().UTC()
	run.Status = params.Status
	run.Progress = params.Progress
	run.ResultJSON = params.ResultJSON
	run.ErrorMessage = params.ErrorMessage
	run.FinishedAt = &now
	s.runs[params.PublicID] = run
	if s.running[run.Type] == params.PublicID {
		delete(s.running, run.Type)
	}
	return cloneRun(run), nil
}

func (s *memoryStore) FailStaleRunning(_ context.Context, reason string) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	var count int64
	now := time.Now().UTC()
	for id, run := range s.runs {
		if run.Status == jobs.StatusRunning {
			run.Status = jobs.StatusFailed
			run.ErrorMessage = reason
			finished := now
			run.FinishedAt = &finished
			s.runs[id] = run
			delete(s.running, run.Type)
			count++
		}
	}
	return count, nil
}

func (s *memoryStore) GetRun(_ context.Context, publicID string) (jobs.Run, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	run, ok := s.runs[publicID]
	if !ok {
		return jobs.Run{}, jobs.ErrNotFound
	}
	return cloneRun(run), nil
}

func (s *memoryStore) ListRuns(_ context.Context, filter jobs.ListFilter) ([]jobs.Run, int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	matched := make([]jobs.Run, 0)
	for _, id := range slices.Backward(s.order) {
		run := s.runs[id]
		if filter.Type != "" && run.Type != filter.Type {
			continue
		}
		if filter.Status != "" && run.Status != filter.Status {
			continue
		}
		matched = append(matched, cloneRun(run))
	}

	total := len(matched)
	if filter.Limit > 0 && len(matched) > filter.Limit {
		matched = matched[:filter.Limit]
	}
	return matched, total, nil
}

func (s *memoryStore) seedStaleRunning(run jobs.Run) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.runs[run.ID] = run
	s.order = append(s.order, run.ID)
	s.running[run.Type] = run.ID
}

func cloneRun(run jobs.Run) jobs.Run {
	if run.FinishedAt != nil {
		ts := *run.FinishedAt
		run.FinishedAt = &ts
	}
	return run
}

func seqIDGen() func() (string, error) {
	var seq atomic.Int64
	return func() (string, error) {
		return fmt.Sprintf("job-%04d", seq.Add(1)), nil
	}
}

func discardLogger() *slog.Logger {
	return slog.New(slog.DiscardHandler)
}

func waitForStatus(t *testing.T, r *jobs.Runner, publicID string, want jobs.Status) jobs.Run {
	t.Helper()

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		run, err := r.Get(t.Context(), publicID)
		if err != nil {
			t.Fatalf("Get(%q) failed: %v", publicID, err)
		}
		if run.Status == want {
			return run
		}
		time.Sleep(10 * time.Millisecond)
	}

	run, err := r.Get(t.Context(), publicID)
	t.Fatalf("timed out waiting for job %q status %q (got %q, err=%v)", publicID, want, run.Status, err)
	return jobs.Run{}
}

func TestTriggerAndStatusValidation(t *testing.T) {
	for _, trig := range []jobs.Trigger{jobs.TriggerCLI, jobs.TriggerAPI, jobs.TriggerStartup, jobs.TriggerSchedule} {
		if !trig.IsValid() {
			t.Errorf("expected trigger %q to be valid", trig)
		}
	}
	if jobs.Trigger("unknown").IsValid() {
		t.Error("expected unknown trigger to be invalid")
	}

	for _, st := range []jobs.Status{jobs.StatusRunning, jobs.StatusSucceeded, jobs.StatusFailed, jobs.StatusCanceled} {
		if !st.IsValid() {
			t.Errorf("expected status %q to be valid", st)
		}
	}
	if jobs.Status("paused").IsValid() {
		t.Error("expected unknown status to be invalid")
	}
}

func TestRunSyncHappyPathAndProgress(t *testing.T) {
	store := newMemoryStore()
	r := jobs.NewRunner(store, seqIDGen(), discardLogger())
	t.Cleanup(func() {
		_ = r.Shutdown(context.Background())
	})

	run, err := r.RunSync(t.Context(), "lexicon.sync", jobs.TriggerCLI, `{"force":true}`, func(
		ctx context.Context,
		run jobs.Run,
		progress jobs.ProgressFunc,
	) (string, error) {
		if run.Status != jobs.StatusRunning {
			t.Errorf("work func saw status %q, want %q", run.Status, jobs.StatusRunning)
		}
		if err := progress(ctx, "downloading", 1, 2); err != nil {
			return "", err
		}
		if err := progress(ctx, "importing", 2, 2); err != nil {
			return "", err
		}
		return `{"imported":42}`, nil
	})
	if err != nil {
		t.Fatalf("RunSync() unexpected error: %v", err)
	}

	if run.ID != "job-0001" {
		t.Errorf("run.ID = %q, want %q", run.ID, "job-0001")
	}
	if run.Status != jobs.StatusSucceeded {
		t.Errorf("run.Status = %q, want %q", run.Status, jobs.StatusSucceeded)
	}
	if run.ResultJSON != `{"imported":42}` {
		t.Errorf("run.ResultJSON = %q, want %q", run.ResultJSON, `{"imported":42}`)
	}
	if run.Progress != (jobs.Progress{Stage: "importing", Current: 2, Total: 2}) {
		t.Errorf("run.Progress = %+v, want stage=importing 2/2", run.Progress)
	}
	if run.FinishedAt == nil {
		t.Error("run.FinishedAt should be set")
	}
}

func TestStartAsyncAndPolling(t *testing.T) {
	store := newMemoryStore()
	r := jobs.NewRunner(store, seqIDGen(), discardLogger())
	t.Cleanup(func() {
		_ = r.Shutdown(context.Background())
	})

	release := make(chan struct{})
	initial, err := r.StartAsync(t.Context(), "lexicon.sync", jobs.TriggerAPI, `{}`, func(
		ctx context.Context,
		_ jobs.Run,
		progress jobs.ProgressFunc,
	) (string, error) {
		<-release
		if err := progress(ctx, "done", 10, 10); err != nil {
			return "", err
		}
		return `{"ok":true}`, nil
	})
	if err != nil {
		t.Fatalf("StartAsync() unexpected error: %v", err)
	}
	if initial.Status != jobs.StatusRunning {
		t.Fatalf("initial.Status = %q, want %q", initial.Status, jobs.StatusRunning)
	}

	close(release)
	final := waitForStatus(t, r, initial.ID, jobs.StatusSucceeded)
	if final.ResultJSON != `{"ok":true}` {
		t.Errorf("final.ResultJSON = %q, want %q", final.ResultJSON, `{"ok":true}`)
	}
	if final.Progress.Stage != "done" || final.Progress.Current != 10 || final.Progress.Total != 10 {
		t.Errorf("final.Progress = %+v, want done 10/10", final.Progress)
	}
}

func TestStartAsyncDetachesCallerCancel(t *testing.T) {
	store := newMemoryStore()
	r := jobs.NewRunner(store, seqIDGen(), discardLogger())
	t.Cleanup(func() {
		_ = r.Shutdown(context.Background())
	})

	reqCtx, reqCancel := context.WithCancel(t.Context())
	started := make(chan struct{})
	proceed := make(chan struct{})

	run, err := r.StartAsync(reqCtx, "async.detached", jobs.TriggerAPI, "", func(
		ctx context.Context,
		_ jobs.Run,
		_ jobs.ProgressFunc,
	) (string, error) {
		close(started)
		<-proceed
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		return `{"detached":true}`, nil
	})
	if err != nil {
		t.Fatalf("StartAsync() failed: %v", err)
	}
	<-started

	// Canceling the HTTP request context must not cancel the background job.
	reqCancel()
	close(proceed)

	final := waitForStatus(t, r, run.ID, jobs.StatusSucceeded)
	if final.ResultJSON != `{"detached":true}` {
		t.Errorf("final.ResultJSON = %q, want %q", final.ResultJSON, `{"detached":true}`)
	}
}

func TestRunSyncFailurePersistsFailed(t *testing.T) {
	store := newMemoryStore()
	r := jobs.NewRunner(store, seqIDGen(), discardLogger())
	t.Cleanup(func() {
		_ = r.Shutdown(context.Background())
	})

	boom := errors.New("upstream unavailable")
	run, err := r.RunSync(t.Context(), "fail.sync", jobs.TriggerCLI, "", func(
		ctx context.Context,
		_ jobs.Run,
		progress jobs.ProgressFunc,
	) (string, error) {
		_ = progress(ctx, "fetching", 1, 3)
		return "", boom
	})
	if !errors.Is(err, boom) {
		t.Fatalf("RunSync() err = %v, want %v", err, boom)
	}
	if run.Status != jobs.StatusFailed {
		t.Errorf("run.Status = %q, want %q", run.Status, jobs.StatusFailed)
	}
	if run.ErrorMessage != boom.Error() {
		t.Errorf("run.ErrorMessage = %q, want %q", run.ErrorMessage, boom.Error())
	}
	if run.Progress != (jobs.Progress{Stage: "fetching", Current: 1, Total: 3}) {
		t.Errorf("run.Progress = %+v, want fetching 1/3", run.Progress)
	}
}

func TestSingleFlightPerJobType(t *testing.T) {
	store := newMemoryStore()
	r := jobs.NewRunner(store, seqIDGen(), discardLogger())
	t.Cleanup(func() {
		_ = r.Shutdown(context.Background())
	})

	startedA := make(chan struct{})
	releaseA := make(chan struct{})
	runA, err := r.StartAsync(t.Context(), "type.a", jobs.TriggerAPI, "", func(
		_ context.Context,
		_ jobs.Run,
		_ jobs.ProgressFunc,
	) (string, error) {
		close(startedA)
		<-releaseA
		return "", nil
	})
	if err != nil {
		t.Fatalf("StartAsync(type.a) failed: %v", err)
	}
	<-startedA

	// Same jobType must fail immediately with ErrAlreadyRunning.
	if _, conflictErr := r.StartAsync(t.Context(), "type.a", jobs.TriggerCLI, "", func(
		_ context.Context,
		_ jobs.Run,
		_ jobs.ProgressFunc,
	) (string, error) {
		return "", nil
	}); !errors.Is(conflictErr, jobs.ErrAlreadyRunning) {
		t.Fatalf("expected ErrAlreadyRunning for duplicate type.a, got %v", conflictErr)
	}

	// Different jobType runs concurrently without conflict.
	releaseB := make(chan struct{})
	runB, err := r.StartAsync(t.Context(), "type.b", jobs.TriggerSchedule, "", func(
		_ context.Context,
		_ jobs.Run,
		_ jobs.ProgressFunc,
	) (string, error) {
		<-releaseB
		return `{"b":1}`, nil
	})
	if err != nil {
		t.Fatalf("StartAsync(type.b) failed: %v", err)
	}

	close(releaseA)
	close(releaseB)
	waitForStatus(t, r, runA.ID, jobs.StatusSucceeded)
	waitForStatus(t, r, runB.ID, jobs.StatusSucceeded)

	// After completion, starting type.a again succeeds.
	runA2, err := r.RunSync(t.Context(), "type.a", jobs.TriggerCLI, "", func(
		_ context.Context,
		_ jobs.Run,
		_ jobs.ProgressFunc,
	) (string, error) {
		return `{"second":true}`, nil
	})
	if err != nil {
		t.Fatalf("RunSync(type.a) after completion failed: %v", err)
	}
	if runA2.Status != jobs.StatusSucceeded {
		t.Errorf("runA2.Status = %q, want %q", runA2.Status, jobs.StatusSucceeded)
	}
}

func TestCancelInFlightAsyncJob(t *testing.T) {
	store := newMemoryStore()
	r := jobs.NewRunner(store, seqIDGen(), discardLogger())
	t.Cleanup(func() {
		_ = r.Shutdown(context.Background())
	})

	started := make(chan struct{})
	run, err := r.StartAsync(t.Context(), "lexicon.sync", jobs.TriggerAPI, "", func(
		ctx context.Context,
		_ jobs.Run,
		_ jobs.ProgressFunc,
	) (string, error) {
		close(started)
		<-ctx.Done()
		return "", ctx.Err()
	})
	if err != nil {
		t.Fatalf("StartAsync() failed: %v", err)
	}
	<-started

	canceledSnap, err := r.Cancel(t.Context(), run.ID)
	if err != nil {
		t.Fatalf("Cancel() unexpected error: %v", err)
	}
	if canceledSnap.ID != run.ID {
		t.Errorf("canceledSnap.ID = %q, want %q", canceledSnap.ID, run.ID)
	}

	final := waitForStatus(t, r, run.ID, jobs.StatusCanceled)
	if final.ErrorMessage == "" {
		t.Error("expected non-empty ErrorMessage on canceled run")
	}

	// Canceling an already-canceled job returns ErrNotRunning.
	if _, err := r.Cancel(t.Context(), run.ID); !errors.Is(err, jobs.ErrNotRunning) {
		t.Errorf("Cancel() on completed job got %v, want ErrNotRunning", err)
	}

	// Canceling unknown ID returns ErrNotFound.
	if _, err := r.Cancel(t.Context(), "missing-id"); !errors.Is(err, jobs.ErrNotFound) {
		t.Errorf("Cancel() on missing ID got %v, want ErrNotFound", err)
	}

	// Canceling invalid ID returns ErrInvalidID.
	if _, err := r.Cancel(t.Context(), "bad id"); !errors.Is(err, jobs.ErrInvalidID) {
		t.Errorf("Cancel() on invalid ID got %v, want ErrInvalidID", err)
	}

	// Canceling an external running job (present in store, no local cancel handle) returns ErrNotRunning.
	store.seedStaleRunning(jobs.Run{
		ID:        "external-001",
		Type:      "external.job",
		Trigger:   jobs.TriggerCLI,
		Status:    jobs.StatusRunning,
		StartedAt: time.Now().UTC(),
	})
	if _, err := r.Cancel(t.Context(), "external-001"); !errors.Is(err, jobs.ErrNotRunning) {
		t.Errorf("Cancel() on external running job got %v, want ErrNotRunning", err)
	}
}

func TestPanicRecoveryPersistsFailed(t *testing.T) {
	store := newMemoryStore()
	r := jobs.NewRunner(store, seqIDGen(), discardLogger())
	t.Cleanup(func() {
		_ = r.Shutdown(context.Background())
	})

	run, err := r.RunSync(t.Context(), "panic.sync", jobs.TriggerCLI, "", func(
		_ context.Context,
		_ jobs.Run,
		_ jobs.ProgressFunc,
	) (string, error) {
		panic("boom")
	})
	if err == nil {
		t.Fatal("expected error from panicking RunSync")
	}
	if run.Status != jobs.StatusFailed {
		t.Errorf("run.Status = %q, want %q", run.Status, jobs.StatusFailed)
	}
	if run.ErrorMessage == "" {
		t.Error("expected panic message in ErrorMessage")
	}

	// Even panicking with context.Canceled must result in StatusFailed, not StatusCanceled.
	asyncRun, err := r.StartAsync(t.Context(), "panic.async", jobs.TriggerAPI, "", func(
		_ context.Context,
		_ jobs.Run,
		_ jobs.ProgressFunc,
	) (string, error) {
		panic(context.Canceled)
	})
	if err != nil {
		t.Fatalf("StartAsync() unexpected error: %v", err)
	}
	final := waitForStatus(t, r, asyncRun.ID, jobs.StatusFailed)
	if final.FinishedAt == nil {
		t.Error("expected FinishedAt on panicked async job")
	}
}

func TestRecoverStale(t *testing.T) {
	store := newMemoryStore()
	store.seedStaleRunning(jobs.Run{
		ID:        "stale-0001",
		Type:      "lexicon.sync",
		Trigger:   jobs.TriggerAPI,
		Status:    jobs.StatusRunning,
		StartedAt: time.Now().Add(-time.Hour).UTC(),
	})

	var logBuf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelDebug}))
	r := jobs.NewRunner(store, seqIDGen(), logger)
	t.Cleanup(func() {
		_ = r.Shutdown(context.Background())
	})

	count, err := r.RecoverStale(t.Context())
	if err != nil {
		t.Fatalf("RecoverStale() failed: %v", err)
	}
	if count != 1 {
		t.Fatalf("RecoverStale() count = %d, want 1", count)
	}

	recovered, err := r.Get(t.Context(), "stale-0001")
	if err != nil {
		t.Fatalf("Get() failed: %v", err)
	}
	if recovered.Status != jobs.StatusFailed {
		t.Errorf("recovered.Status = %q, want %q", recovered.Status, jobs.StatusFailed)
	}
	if recovered.ErrorMessage != "interrupted by server restart" {
		t.Errorf("recovered.ErrorMessage = %q, want %q", recovered.ErrorMessage, "interrupted by server restart")
	}
	if !bytes.Contains(logBuf.Bytes(), []byte("recovered stale running jobs")) {
		t.Errorf("expected warning log for recovered stale running jobs, got %s", logBuf.String())
	}
}

func TestShutdownCancelsAndWaits(t *testing.T) {
	store := newMemoryStore()
	r := jobs.NewRunner(store, seqIDGen(), discardLogger())

	started := make(chan struct{})
	workExited := make(chan struct{})

	run, err := r.StartAsync(t.Context(), "long.job", jobs.TriggerStartup, "", func(
		ctx context.Context,
		_ jobs.Run,
		_ jobs.ProgressFunc,
	) (string, error) {
		close(started)
		<-ctx.Done()
		time.Sleep(25 * time.Millisecond)
		close(workExited)
		return "", ctx.Err()
	})
	if err != nil {
		t.Fatalf("StartAsync() failed: %v", err)
	}
	<-started

	shutdownCtx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	if err := r.Shutdown(shutdownCtx); err != nil {
		t.Fatalf("Shutdown() failed: %v", err)
	}

	select {
	case <-workExited:
	default:
		t.Fatal("Shutdown() returned before active async job exited")
	}

	stored, err := store.GetRun(t.Context(), run.ID)
	if err != nil {
		t.Fatalf("GetRun() failed: %v", err)
	}
	if stored.Status != jobs.StatusCanceled {
		t.Errorf("stored.Status = %q, want %q", stored.Status, jobs.StatusCanceled)
	}

	if _, err := r.StartAsync(t.Context(), "after.shutdown", jobs.TriggerAPI, "", func(
		_ context.Context,
		_ jobs.Run,
		_ jobs.ProgressFunc,
	) (string, error) {
		return "", nil
	}); !errors.Is(err, jobs.ErrRunnerClosed) {
		t.Errorf("StartAsync() after Shutdown got %v, want ErrRunnerClosed", err)
	}
}

func TestListFilterNormalizationAndValidation(t *testing.T) {
	store := newMemoryStore()
	r := jobs.NewRunner(store, seqIDGen(), discardLogger())
	t.Cleanup(func() {
		_ = r.Shutdown(context.Background())
	})

	for i := range 25 {
		jobType := "type.a"
		if i%2 == 1 {
			jobType = "type.b"
		}
		_, err := r.RunSync(t.Context(), jobType, jobs.TriggerCLI, "", func(
			_ context.Context,
			_ jobs.Run,
			_ jobs.ProgressFunc,
		) (string, error) {
			return "", nil
		})
		if err != nil {
			t.Fatalf("RunSync #%d failed: %v", i, err)
		}
	}

	// Default limit (0 -> 20)
	runs, total, err := r.List(t.Context(), jobs.ListFilter{})
	if err != nil {
		t.Fatalf("List() failed: %v", err)
	}
	if total != 25 || len(runs) != 20 {
		t.Errorf("List() got len=%d total=%d, want len=20 total=25", len(runs), total)
	}

	// Filtered by type and status
	filtered, filteredTotal, err := r.List(t.Context(), jobs.ListFilter{
		Type:   "type.b",
		Status: jobs.StatusSucceeded,
		Limit:  5,
	})
	if err != nil {
		t.Fatalf("List(filtered) failed: %v", err)
	}
	if filteredTotal != 12 || len(filtered) != 5 {
		t.Errorf("List(filtered) got len=%d total=%d, want len=5 total=12", len(filtered), filteredTotal)
	}
	if slices.ContainsFunc(filtered, func(run jobs.Run) bool { return run.Type != "type.b" }) {
		t.Error("List(filtered) returned unexpected job type")
	}

	// Invalid filters
	for _, bad := range []jobs.ListFilter{
		{Limit: -1},
		{Limit: 101},
		{Status: jobs.Status("bogus")},
	} {
		if _, _, listErr := r.List(t.Context(), bad); !errors.Is(listErr, jobs.ErrInvalidFilter) {
			t.Errorf("List(%+v) got %v, want ErrInvalidFilter", bad, listErr)
		}
	}
}

type syncLogBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncLogBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncLogBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func TestContextJobIDPropagationAndDeduplication(t *testing.T) {
	var logBuf syncLogBuffer
	base := slog.NewJSONHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelDebug})
	h1 := jobs.NewContextLogHandler(base)
	h2 := jobs.NewContextLogHandler(h1)
	if h1 != h2 {
		t.Fatal("NewContextLogHandler should be idempotent")
	}

	logger := jobs.EnsureContextLogger(slog.New(h1))
	if jobs.EnsureContextLogger(logger) != logger {
		t.Fatal("EnsureContextLogger should be idempotent")
	}

	if jobs.JobIDFromContext(context.TODO()) != "" {
		t.Fatal("expected empty job ID from empty context")
	}

	store := newMemoryStore()
	r := jobs.NewRunner(store, seqIDGen(), logger)
	t.Cleanup(func() {
		_ = r.Shutdown(context.Background())
	})

	// Helper deep inside WorkFunc does not receive run.ID, only ctx and logger.
	deepHelper := func(ctx context.Context, log *slog.Logger) {
		log.InfoContext(ctx, "deep job work", slog.String("step", "parse"))
		log.InfoContext(ctx, "inline job_id override", slog.String("job_id", "inline-id"))
		log.With(slog.String("job_id", "with-id")).InfoContext(ctx, "with job_id override")
	}

	run, err := r.RunSync(t.Context(), "lexicon.sync", jobs.TriggerCLI, `{}`, func(
		ctx context.Context,
		_ jobs.Run,
		_ jobs.ProgressFunc,
	) (string, error) {
		if got := jobs.JobIDFromContext(ctx); got != "job-0001" {
			t.Errorf("JobIDFromContext = %q, want job-0001", got)
		}
		deepHelper(ctx, logger)
		return `{}`, nil
	})
	if err != nil {
		t.Fatalf("RunSync() failed: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(logBuf.String()), "\n")
	if len(lines) != 5 {
		t.Fatalf("got %d log lines, want 5:\n%s", len(lines), logBuf.String())
	}

	for i, line := range lines {
		if count := strings.Count(line, `"job_id"`); count != 1 {
			t.Errorf("line %d expected exactly 1 job_id field, got %d: %s", i, count, line)
		}
		var entry map[string]any
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatalf("line %d unmarshal: %v", i, err)
		}
		switch entry["msg"] {
		case "job started", "deep job work", "job completed":
			if entry["job_id"] != run.ID {
				t.Errorf("line %d (%v) job_id = %v, want %q", i, entry["msg"], entry["job_id"], run.ID)
			}
		case "inline job_id override":
			if entry["job_id"] != "inline-id" {
				t.Errorf("line %d inline override job_id = %v, want inline-id", i, entry["job_id"])
			}
		case "with job_id override":
			if entry["job_id"] != "with-id" {
				t.Errorf("line %d with override job_id = %v, want with-id", i, entry["job_id"])
			}
		default:
			t.Errorf("unexpected log message %v", entry["msg"])
		}
	}
}
