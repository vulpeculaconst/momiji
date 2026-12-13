package jobs_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/vulpeculaconst/momiji/internal/authz"
	"github.com/vulpeculaconst/momiji/internal/db"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	"github.com/vulpeculaconst/momiji/internal/jobs"
	"github.com/vulpeculaconst/momiji/internal/server"
	pkgjobs "github.com/vulpeculaconst/momiji/pkg/jobs"
	"github.com/vulpeculaconst/momiji/pkg/publicid"
)

type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

type testEnv struct {
	handler http.Handler
	db      *db.DB
	store   *jobs.SQLiteStore
	runner  *pkgjobs.Runner
	logBuf  *syncBuffer
}

type jobsTestAuthenticator struct{}

func (jobsTestAuthenticator) Authenticate(_ context.Context, creds server.AuthCredentials) (authz.Principal, error) {
	switch creds.Token {
	case "user-token":
		uid, _ := db.NewUserID(101)
		return authz.Authenticated(uid, "usrJobUser000001", 1, "ses001", "bearer", authz.RoleUser, false)
	case "other-user-token":
		uid, _ := db.NewUserID(102)
		return authz.Authenticated(uid, "usrJobUser000002", 3, "ses003", "bearer", authz.RoleUser, false)
	case "admin-token":
		uid, _ := db.NewUserID(1)
		return authz.Authenticated(uid, "usrJobAdmin00001", 2, "ses002", "bearer", authz.RoleAdmin, false)
	default:
		return authz.Anonymous(), nil
	}
}

func newJobsReq(method, target string) *http.Request {
	return newJobsReqWithToken(method, target, "admin-token")
}

func newJobsReqWithToken(method, target, token string) *http.Request {
	req := httptest.NewRequest(method, target, nil)
	if method != http.MethodGet && method != http.MethodHead {
		req.Header.Set("Sec-Fetch-Site", "same-origin")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return req
}

func newJobsTestEnv(t *testing.T, enableJobsAPI bool) *testEnv {
	t.Helper()
	ctx := t.Context()

	dbPath := filepath.Join(t.TempDir(), "jobs_test.db")
	database, err := db.Open(ctx, dbPath)
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	t.Cleanup(func() {
		_ = database.Close()
	})
	if err := database.Migrate(ctx); err != nil {
		t.Fatalf("db.Migrate: %v", err)
	}

	logBuf := &syncBuffer{}
	logger := slog.New(server.NewContextLogHandler(
		slog.NewJSONHandler(logBuf, &slog.HandlerOptions{Level: slog.LevelDebug}),
	))

	store := jobs.NewSQLiteStore(database)
	runner := pkgjobs.NewRunner(store, publicid.New, logger)
	t.Cleanup(func() {
		_ = runner.Shutdown(context.Background())
	})

	h := jobs.NewHandler(runner, logger, enableJobsAPI)
	srv, err := server.NewServer(server.Options{
		Health:        database,
		Logger:        logger,
		Authenticator: jobsTestAuthenticator{},
		RegisterAPI:   h.Register,
	})
	if err != nil {
		t.Fatalf("server.NewServer: %v", err)
	}

	return &testEnv{
		handler: srv,
		db:      database,
		store:   store,
		runner:  runner,
		logBuf:  logBuf,
	}
}

func waitForJobStatus(t *testing.T, r pkgjobs.JobRunner, publicID string, want pkgjobs.Status) pkgjobs.Run {
	t.Helper()

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		run, err := r.Get(t.Context(), publicID)
		if err != nil {
			t.Fatalf("runner.Get(%q): %v", publicID, err)
		}
		if run.Status == want {
			return run
		}
		time.Sleep(10 * time.Millisecond)
	}

	run, err := r.Get(t.Context(), publicID)
	t.Fatalf("timed out waiting for job %q status %q (got %q, err=%v)", publicID, want, run.Status, err)
	return pkgjobs.Run{}
}

func TestSQLiteStoreAndRunnerLifecycle(t *testing.T) {
	env := newJobsTestEnv(t, true)
	ctx := t.Context()

	// 1. RunSync with progress and JSON result.
	syncRun, err := env.runner.RunSync(ctx, "lexicon.sync", pkgjobs.TriggerCLI, `{"scope":"standard"}`, func(
		wCtx context.Context,
		run pkgjobs.Run,
		progress pkgjobs.ProgressFunc,
	) (string, error) {
		if !publicid.IsValid(run.ID) {
			t.Errorf("expected valid public ID, got %q", run.ID)
		}
		if err := progress(wCtx, "fetching", 1, 2); err != nil {
			return "", err
		}
		if err := progress(wCtx, "importing", 2, 2); err != nil {
			return "", err
		}
		return `{"kanjiCreated":42}`, nil
	})
	if err != nil {
		t.Fatalf("RunSync: %v", err)
	}
	if syncRun.Status != pkgjobs.StatusSucceeded {
		t.Fatalf("syncRun.Status = %q, want %q", syncRun.Status, pkgjobs.StatusSucceeded)
	}
	if syncRun.Progress != (pkgjobs.Progress{Stage: "importing", Current: 2, Total: 2}) {
		t.Errorf("syncRun.Progress = %+v, want importing 2/2", syncRun.Progress)
	}
	if syncRun.ResultJSON != `{"kanjiCreated":42}` {
		t.Errorf("syncRun.ResultJSON = %q, want %q", syncRun.ResultJSON, `{"kanjiCreated":42}`)
	}
	if syncRun.FinishedAt == nil || syncRun.StartedAt.Location() != time.UTC || syncRun.FinishedAt.Location() != time.UTC {
		t.Errorf("expected UTC timestamps, got started=%v finished=%v", syncRun.StartedAt, syncRun.FinishedAt)
	}

	// Updating progress or completing an already finished run maps to ErrNotFound.
	if err := env.store.UpdateProgress(ctx, syncRun.ID, pkgjobs.Progress{Stage: "late", Current: 1, Total: 1}); !errors.Is(err, pkgjobs.ErrNotFound) {
		t.Errorf("UpdateProgress on finished run got %v, want ErrNotFound", err)
	}
	if _, err := env.store.CompleteRun(ctx, pkgjobs.CompleteRunParams{
		PublicID: syncRun.ID,
		Status:   pkgjobs.StatusFailed,
	}); !errors.Is(err, pkgjobs.ErrNotFound) {
		t.Errorf("CompleteRun on finished run got %v, want ErrNotFound", err)
	}

	// 2. StartAsync + per-type single-flight + parallel different types + live progress.
	startedA := make(chan struct{})
	progressWritten := make(chan struct{})
	releaseA := make(chan struct{})
	var closeAOnce sync.Once
	t.Cleanup(func() { closeAOnce.Do(func() { close(releaseA) }) })

	runA, err := env.runner.StartAsync(ctx, "job.alpha", pkgjobs.TriggerAPI, `{"force":true}`, func(
		wCtx context.Context,
		_ pkgjobs.Run,
		progress pkgjobs.ProgressFunc,
	) (string, error) {
		close(startedA)
		if err := progress(wCtx, "processing", 3, 10); err != nil {
			return "", err
		}
		close(progressWritten)
		<-releaseA
		return `{"done":true}`, nil
	})
	if err != nil {
		t.Fatalf("StartAsync(job.alpha): %v", err)
	}
	<-startedA
	<-progressWritten

	// Same jobType fails immediately with ErrAlreadyRunning.
	if _, conflictErr := env.runner.StartAsync(ctx, "job.alpha", pkgjobs.TriggerSchedule, "", func(
		_ context.Context,
		_ pkgjobs.Run,
		_ pkgjobs.ProgressFunc,
	) (string, error) {
		return "", nil
	}); !errors.Is(conflictErr, pkgjobs.ErrAlreadyRunning) {
		t.Fatalf("duplicate StartAsync got %v, want ErrAlreadyRunning", conflictErr)
	}

	// Different jobType runs in parallel.
	startedB := make(chan struct{})
	releaseB := make(chan struct{})
	var closeBOnce sync.Once
	t.Cleanup(func() { closeBOnce.Do(func() { close(releaseB) }) })
	runB, err := env.runner.StartAsync(ctx, "job.beta", pkgjobs.TriggerStartup, "", func(
		_ context.Context,
		_ pkgjobs.Run,
		_ pkgjobs.ProgressFunc,
	) (string, error) {
		close(startedB)
		<-releaseB
		return `{"beta":1}`, nil
	})
	if err != nil {
		t.Fatalf("StartAsync(job.beta): %v", err)
	}
	<-startedB

	// Live progress visible via HTTP GET /api/v1/jobs/{jobId} while running.
	getRec := httptest.NewRecorder()
	env.handler.ServeHTTP(getRec, newJobsReq(http.MethodGet, "/api/v1/jobs/"+runA.ID))
	if getRec.Code != http.StatusOK {
		t.Fatalf("GET live job status = %d, want 200; body=%s", getRec.Code, getRec.Body.String())
	}
	var liveDTO jobs.JobRunDTO
	if err := json.Unmarshal(getRec.Body.Bytes(), &liveDTO); err != nil {
		t.Fatalf("unmarshal live DTO: %v", err)
	}
	if liveDTO.Status != "running" || liveDTO.Progress != (jobs.JobProgressDTO{Stage: "processing", Current: 3, Total: 10}) {
		t.Errorf("unexpected live DTO: %+v", liveDTO)
	}

	closeAOnce.Do(func() { close(releaseA) })
	closeBOnce.Do(func() { close(releaseB) })
	waitForJobStatus(t, env.runner, runA.ID, pkgjobs.StatusSucceeded)
	waitForJobStatus(t, env.runner, runB.ID, pkgjobs.StatusSucceeded)

	// 3. RecoverStale marks leftover running rows as failed and frees single-flight lock.
	staleID, err := publicid.New()
	if err != nil {
		t.Fatalf("publicid.New: %v", err)
	}
	if _, err := env.db.WriteQueries().CreateJobRun(ctx, sqlcgen.CreateJobRunParams{
		PublicID:   staleID,
		JobType:    "stale.sync",
		Trigger:    "startup",
		Status:     "running",
		ParamsJson: "{}",
	}); err != nil {
		t.Fatalf("seed stale running job: %v", err)
	}

	recoveredCount, err := env.runner.RecoverStale(ctx)
	if err != nil {
		t.Fatalf("RecoverStale: %v", err)
	}
	if recoveredCount != 1 {
		t.Fatalf("RecoverStale count = %d, want 1", recoveredCount)
	}

	staleRun, err := env.runner.Get(ctx, staleID)
	if err != nil {
		t.Fatalf("Get stale run: %v", err)
	}
	if staleRun.Status != pkgjobs.StatusFailed || staleRun.ErrorMessage != "interrupted by server restart" || staleRun.FinishedAt == nil {
		t.Errorf("unexpected recovered stale run: %+v", staleRun)
	}

	// Single-flight lock is freed after RecoverStale.
	if _, err := env.runner.RunSync(ctx, "stale.sync", pkgjobs.TriggerCLI, "", func(
		_ context.Context,
		_ pkgjobs.Run,
		_ pkgjobs.ProgressFunc,
	) (string, error) {
		return `{"recovered":true}`, nil
	}); err != nil {
		t.Fatalf("RunSync after RecoverStale: %v", err)
	}

	// 4. Shutdown cancels active async job and waits for persistence.
	longStarted := make(chan struct{})
	longRun, err := env.runner.StartAsync(ctx, "shutdown.test", pkgjobs.TriggerAPI, "", func(
		wCtx context.Context,
		_ pkgjobs.Run,
		_ pkgjobs.ProgressFunc,
	) (string, error) {
		close(longStarted)
		<-wCtx.Done()
		return "", wCtx.Err()
	})
	if err != nil {
		t.Fatalf("StartAsync(shutdown.test): %v", err)
	}
	<-longStarted

	shutdownCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	if err := env.runner.Shutdown(shutdownCtx); err != nil {
		t.Fatalf("Shutdown: %v", err)
	}

	afterShutdown, err := env.store.GetRun(ctx, longRun.ID)
	if err != nil {
		t.Fatalf("store.GetRun after Shutdown: %v", err)
	}
	if afterShutdown.Status != pkgjobs.StatusCanceled || afterShutdown.FinishedAt == nil {
		t.Errorf("afterShutdown = %+v, want status=canceled and finishedAt!=nil", afterShutdown)
	}

	if _, err := env.runner.StartAsync(ctx, "after.close", pkgjobs.TriggerAPI, "", func(
		_ context.Context,
		_ pkgjobs.Run,
		_ pkgjobs.ProgressFunc,
	) (string, error) {
		return "", nil
	}); !errors.Is(err, pkgjobs.ErrRunnerClosed) {
		t.Errorf("StartAsync after Shutdown got %v, want ErrRunnerClosed", err)
	}
}

func TestJobsHTTPListGetAndReadOnlyWhenDisabled(t *testing.T) {
	// enableJobsAPI=false: GET endpoints remain readable; POST /cancel returns 403 jobs.api_disabled.
	env := newJobsTestEnv(t, false)
	ctx := t.Context()

	// 1. Empty GET /api/v1/jobs returns 200 with non-null empty items [].
	emptyRec := httptest.NewRecorder()
	env.handler.ServeHTTP(emptyRec, newJobsReq(http.MethodGet, "/api/v1/jobs"))
	if emptyRec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/jobs status = %d, want 200; body=%s", emptyRec.Code, emptyRec.Body.String())
	}
	if cc := emptyRec.Header().Get("Cache-Control"); cc != "private, no-store" {
		t.Errorf("Cache-Control = %q, want private, no-store", cc)
	}
	if !strings.Contains(emptyRec.Body.String(), `"items":[]`) || !strings.Contains(emptyRec.Body.String(), `"total":0`) {
		t.Fatalf("expected non-null empty items and total 0, got %s", emptyRec.Body.String())
	}

	// 2. Seed multiple runs and test filtering by type, status, and limit.
	r1, err := env.runner.RunSync(ctx, "lexicon.sync", pkgjobs.TriggerCLI, `{"scope":"joyo"}`, func(
		_ context.Context,
		_ pkgjobs.Run,
		_ pkgjobs.ProgressFunc,
	) (string, error) {
		return `{"count":10}`, nil
	})
	if err != nil {
		t.Fatalf("RunSync 1: %v", err)
	}

	_, err = env.runner.RunSync(ctx, "lexicon.sync", pkgjobs.TriggerAPI, "", func(
		_ context.Context,
		_ pkgjobs.Run,
		_ pkgjobs.ProgressFunc,
	) (string, error) {
		return "", errors.New("network error")
	})
	if err == nil {
		t.Fatal("expected failure from RunSync 2")
	}

	r3, err := env.runner.RunSync(ctx, "other.job", pkgjobs.TriggerSchedule, "not-json", func(
		_ context.Context,
		_ pkgjobs.Run,
		_ pkgjobs.ProgressFunc,
	) (string, error) {
		return "[1,2,3]", nil
	})
	if err != nil {
		t.Fatalf("RunSync 3: %v", err)
	}

	// Filter by ?type=lexicon.sync&limit=1 -> 1 item returned, total=2.
	listRec := httptest.NewRecorder()
	env.handler.ServeHTTP(listRec, newJobsReq(http.MethodGet, "/api/v1/jobs?type=lexicon.sync&limit=1"))
	if listRec.Code != http.StatusOK {
		t.Fatalf("filtered list status = %d, want 200; body=%s", listRec.Code, listRec.Body.String())
	}
	var listDTO jobs.JobListDTO
	if err := json.Unmarshal(listRec.Body.Bytes(), &listDTO); err != nil {
		t.Fatalf("unmarshal listDTO: %v", err)
	}
	if len(listDTO.Items) != 1 || listDTO.Total != 2 {
		t.Fatalf("got len=%d total=%d, want len=1 total=2", len(listDTO.Items), listDTO.Total)
	}
	if listDTO.Items[0].Type != "lexicon.sync" || listDTO.Items[0].Status != "failed" {
		t.Errorf("unexpected filtered item: %+v", listDTO.Items[0])
	}

	// Filter by ?status=succeeded -> 2 items (r1 and r3).
	statusRec := httptest.NewRecorder()
	env.handler.ServeHTTP(statusRec, newJobsReq(http.MethodGet, "/api/v1/jobs?status=succeeded"))
	if statusRec.Code != http.StatusOK {
		t.Fatalf("status filter status = %d, want 200; body=%s", statusRec.Code, statusRec.Body.String())
	}
	var statusList jobs.JobListDTO
	if err := json.Unmarshal(statusRec.Body.Bytes(), &statusList); err != nil {
		t.Fatalf("unmarshal statusList: %v", err)
	}
	if statusList.Total != 2 || len(statusList.Items) != 2 {
		t.Fatalf("status=succeeded got len=%d total=%d, want 2/2", len(statusList.Items), statusList.Total)
	}

	// Invalid query params -> 422.
	for _, badQuery := range []string{"?status=paused", "?limit=0", "?limit=101"} {
		badRec := httptest.NewRecorder()
		env.handler.ServeHTTP(badRec, newJobsReq(http.MethodGet, "/api/v1/jobs"+badQuery))
		if badRec.Code != http.StatusUnprocessableEntity {
			t.Errorf("GET /api/v1/jobs%s status = %d, want 422; body=%s", badQuery, badRec.Code, badRec.Body.String())
		}
	}

	// 3. GET /api/v1/jobs/{jobId}: 200, non-object Params/Result safely default to {}.
	getR3Rec := httptest.NewRecorder()
	env.handler.ServeHTTP(getR3Rec, newJobsReq(http.MethodGet, "/api/v1/jobs/"+r3.ID))
	if getR3Rec.Code != http.StatusOK {
		t.Fatalf("GET %s status = %d, want 200; body=%s", r3.ID, getR3Rec.Code, getR3Rec.Body.String())
	}
	if !strings.Contains(getR3Rec.Body.String(), `"params":{}`) || !strings.Contains(getR3Rec.Body.String(), `"result":{}`) {
		t.Errorf("expected empty JSON object defaults for non-object payloads, got %s", getR3Rec.Body.String())
	}

	getR1Rec := httptest.NewRecorder()
	env.handler.ServeHTTP(getR1Rec, newJobsReq(http.MethodGet, "/api/v1/jobs/"+r1.ID))
	if getR1Rec.Code != http.StatusOK {
		t.Fatalf("GET %s status = %d, want 200", r1.ID, getR1Rec.Code)
	}
	var r1DTO jobs.JobRunDTO
	if err := json.Unmarshal(getR1Rec.Body.Bytes(), &r1DTO); err != nil {
		t.Fatalf("unmarshal r1DTO: %v", err)
	}
	if r1DTO.ID != r1.ID || r1DTO.Params["scope"] != "joyo" || r1DTO.Result["count"] != float64(10) || r1DTO.FinishedAt == nil {
		t.Errorf("unexpected r1DTO: %+v", r1DTO)
	}

	// 4. GET /api/v1/jobs/{jobId} -> 400 invalid_id and 404 not_found.
	invalidIDRec := httptest.NewRecorder()
	env.handler.ServeHTTP(invalidIDRec, newJobsReq(http.MethodGet, "/api/v1/jobs/bad!id"))
	if invalidIDRec.Code != http.StatusBadRequest || !strings.Contains(invalidIDRec.Body.String(), `"jobs.invalid_id"`) {
		t.Errorf("GET invalid ID = (%d, %s), want 400 jobs.invalid_id", invalidIDRec.Code, invalidIDRec.Body.String())
	}

	notFoundRec := httptest.NewRecorder()
	env.handler.ServeHTTP(notFoundRec, newJobsReq(http.MethodGet, "/api/v1/jobs/0000000000000000"))
	if notFoundRec.Code != http.StatusNotFound || !strings.Contains(notFoundRec.Body.String(), `"jobs.not_found"`) {
		t.Errorf("GET missing ID = (%d, %s), want 404 jobs.not_found", notFoundRec.Code, notFoundRec.Body.String())
	}

	// 5. POST /api/v1/jobs/{jobId}/cancel when enableJobsAPI=false -> 403 jobs.api_disabled.
	cancelDisabledReq := newJobsReq(http.MethodPost, "/api/v1/jobs/"+r1.ID+"/cancel")
	cancelDisabledRec := httptest.NewRecorder()
	env.handler.ServeHTTP(cancelDisabledRec, cancelDisabledReq)
	if cancelDisabledRec.Code != http.StatusForbidden || !strings.Contains(cancelDisabledRec.Body.String(), `"jobs.api_disabled"`) {
		t.Fatalf("POST cancel when disabled = (%d, %s), want 403 jobs.api_disabled", cancelDisabledRec.Code, cancelDisabledRec.Body.String())
	}

	// 6. Authz: anon -> 401; non-admin user sees empty list and gets 404 on system job ID.
	anonRec := httptest.NewRecorder()
	env.handler.ServeHTTP(anonRec, newJobsReqWithToken(http.MethodGet, "/api/v1/jobs", ""))
	if anonRec.Code != http.StatusUnauthorized {
		t.Fatalf("anon GET /jobs = %d, want 401", anonRec.Code)
	}
	userListRec := httptest.NewRecorder()
	env.handler.ServeHTTP(userListRec, newJobsReqWithToken(http.MethodGet, "/api/v1/jobs", "user-token"))
	if userListRec.Code != http.StatusOK || !strings.Contains(userListRec.Body.String(), `"total":0`) {
		t.Fatalf("user GET /jobs = (%d, %s), want 200 total=0", userListRec.Code, userListRec.Body.String())
	}
	userGetSys := httptest.NewRecorder()
	env.handler.ServeHTTP(userGetSys, newJobsReqWithToken(http.MethodGet, "/api/v1/jobs/"+r1.ID, "user-token"))
	if userGetSys.Code != http.StatusNotFound {
		t.Fatalf("user GET system job = %d, want 404", userGetSys.Code)
	}
	userCancelSys := httptest.NewRecorder()
	env.handler.ServeHTTP(userCancelSys, newJobsReqWithToken(http.MethodPost, "/api/v1/jobs/"+r1.ID+"/cancel", "user-token"))
	if userCancelSys.Code != http.StatusNotFound {
		t.Fatalf("user POST cancel system job = %d, want 404", userCancelSys.Code)
	}
}

func TestJobsHTTPCancelLifecycle(t *testing.T) {
	env := newJobsTestEnv(t, true)
	ctx := t.Context()

	started := make(chan struct{})
	run, err := env.runner.StartAsync(ctx, "lexicon.sync", pkgjobs.TriggerAPI, `{"force":true}`, func(
		wCtx context.Context,
		_ pkgjobs.Run,
		_ pkgjobs.ProgressFunc,
	) (string, error) {
		close(started)
		<-wCtx.Done()
		return "", wCtx.Err()
	})
	if err != nil {
		t.Fatalf("StartAsync: %v", err)
	}
	<-started

	// 1. POST /api/v1/jobs/{jobId}/cancel -> 200 OK.
	cancelReq := newJobsReq(http.MethodPost, "/api/v1/jobs/"+run.ID+"/cancel")
	cancelRec := httptest.NewRecorder()
	env.handler.ServeHTTP(cancelRec, cancelReq)

	if cancelRec.Code != http.StatusOK {
		t.Fatalf("POST cancel status = %d, want 200; body=%s", cancelRec.Code, cancelRec.Body.String())
	}
	var canceledDTO jobs.JobRunDTO
	if err := json.Unmarshal(cancelRec.Body.Bytes(), &canceledDTO); err != nil {
		t.Fatalf("unmarshal cancel response: %v", err)
	}
	if canceledDTO.ID != run.ID || canceledDTO.Type != "lexicon.sync" {
		t.Errorf("unexpected cancel DTO: %+v", canceledDTO)
	}

	final := waitForJobStatus(t, env.runner, run.ID, pkgjobs.StatusCanceled)
	if final.FinishedAt == nil {
		t.Error("expected FinishedAt on canceled job")
	}

	if !strings.Contains(env.logBuf.String(), `"msg":"job canceled"`) {
		t.Errorf("expected structured Info log 'job canceled', got %s", env.logBuf.String())
	}

	// 2. POST cancel on completed/canceled job -> 409 jobs.not_running.
	againReq := newJobsReq(http.MethodPost, "/api/v1/jobs/"+run.ID+"/cancel")
	againRec := httptest.NewRecorder()
	env.handler.ServeHTTP(againRec, againReq)
	if againRec.Code != http.StatusConflict || !strings.Contains(againRec.Body.String(), `"jobs.not_running"`) {
		t.Fatalf("POST cancel on finished job = (%d, %s), want 409 jobs.not_running", againRec.Code, againRec.Body.String())
	}

	// 3. POST cancel on missing job -> 404 jobs.not_found.
	missingReq := newJobsReq(http.MethodPost, "/api/v1/jobs/0000000000000000/cancel")
	missingRec := httptest.NewRecorder()
	env.handler.ServeHTTP(missingRec, missingReq)
	if missingRec.Code != http.StatusNotFound || !strings.Contains(missingRec.Body.String(), `"jobs.not_found"`) {
		t.Fatalf("POST cancel on missing job = (%d, %s), want 404 jobs.not_found", missingRec.Code, missingRec.Body.String())
	}

	// 4. POST cancel on invalid ID -> 400 jobs.invalid_id.
	invalidReq := newJobsReq(http.MethodPost, "/api/v1/jobs/short/cancel")
	invalidRec := httptest.NewRecorder()
	env.handler.ServeHTTP(invalidRec, invalidReq)
	if invalidRec.Code != http.StatusBadRequest || !strings.Contains(invalidRec.Body.String(), `"jobs.invalid_id"`) {
		t.Fatalf("POST cancel on invalid ID = (%d, %s), want 400 jobs.invalid_id", invalidRec.Code, invalidRec.Body.String())
	}
}

type stubRunner struct {
	cancelErr error
	getErr    error
	listErr   error
}

func (s *stubRunner) RunSync(context.Context, string, pkgjobs.Trigger, string, pkgjobs.WorkFunc, ...pkgjobs.RunOption) (pkgjobs.Run, error) {
	return pkgjobs.Run{}, nil
}

func (s *stubRunner) StartAsync(context.Context, string, pkgjobs.Trigger, string, pkgjobs.WorkFunc, ...pkgjobs.RunOption) (pkgjobs.Run, error) {
	return pkgjobs.Run{}, nil
}

func (s *stubRunner) Cancel(context.Context, string) (pkgjobs.Run, error) {
	return pkgjobs.Run{}, s.cancelErr
}

func (s *stubRunner) Get(context.Context, string) (pkgjobs.Run, error) {
	return pkgjobs.Run{}, s.getErr
}

func (s *stubRunner) List(context.Context, pkgjobs.ListFilter) ([]pkgjobs.Run, int, error) {
	return nil, 0, s.listErr
}

func (s *stubRunner) RecoverStale(context.Context) (int64, error) {
	return 0, nil
}

func (s *stubRunner) Shutdown(context.Context) error {
	return nil
}

func TestJobsHandlerRunnerClosedAndUnexpectedErrorMapping(t *testing.T) {
	var logBuf bytes.Buffer
	logger := slog.New(server.NewContextLogHandler(
		slog.NewJSONHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelDebug}),
	))

	cancelStub := &stubRunner{
		cancelErr: pkgjobs.ErrRunnerClosed,
	}
	cancelH := jobs.NewHandler(cancelStub, logger, true)
	cancelSrv, err := server.NewServer(server.Options{
		Logger:        logger,
		Authenticator: jobsTestAuthenticator{},
		RegisterAPI:   cancelH.Register,
	})
	if err != nil {
		t.Fatalf("server.NewServer(cancel): %v", err)
	}

	cancelReq := newJobsReq(http.MethodPost, "/api/v1/jobs/0000000000000000/cancel")
	cancelRec := httptest.NewRecorder()
	cancelSrv.ServeHTTP(cancelRec, cancelReq)
	if cancelRec.Code != http.StatusConflict || !strings.Contains(cancelRec.Body.String(), `"jobs.runner_closed"`) {
		t.Errorf("ErrRunnerClosed mapping = (%d, %s), want 409 jobs.runner_closed", cancelRec.Code, cancelRec.Body.String())
	}

	stub := &stubRunner{
		getErr:  errors.New("boom"),
		listErr: context.Canceled,
	}
	h := jobs.NewHandler(stub, logger, true)
	srv, err := server.NewServer(server.Options{
		Logger:        logger,
		Authenticator: jobsTestAuthenticator{},
		RegisterAPI:   h.Register,
	})
	if err != nil {
		t.Fatalf("server.NewServer: %v", err)
	}

	getRec := httptest.NewRecorder()
	srv.ServeHTTP(getRec, newJobsReq(http.MethodGet, "/api/v1/jobs/0000000000000000"))
	if getRec.Code != http.StatusInternalServerError || !strings.Contains(getRec.Body.String(), `"internal_error"`) {
		t.Errorf("unexpected error mapping = (%d, %s), want 500 internal_error", getRec.Code, getRec.Body.String())
	}

	listRec := httptest.NewRecorder()
	srv.ServeHTTP(listRec, newJobsReq(http.MethodGet, "/api/v1/jobs"))
	if listRec.Code != http.StatusInternalServerError {
		t.Errorf("canceled list status = %d, want 500", listRec.Code)
	}
}

func TestJobsHandler_UserOwnedJobsIsolation(t *testing.T) {
	env := newJobsTestEnv(t, true)
	ctx := t.Context()

	wq := env.db.WriteQueries()
	u1, err := wq.CreateUser(ctx, sqlcgen.CreateUserParams{
		PublicID:     "usrJobUser000001",
		Username:     "jobuser1",
		UsernameNorm: "jobuser1",
		GlobalRole:   "user",
	})
	if err != nil {
		t.Fatalf("CreateUser(u1): %v", err)
	}
	u2, err := wq.CreateUser(ctx, sqlcgen.CreateUserParams{
		PublicID:     "usrJobUser000002",
		Username:     "jobuser2",
		UsernameNorm: "jobuser2",
		GlobalRole:   "user",
	})
	if err != nil {
		t.Fatalf("CreateUser(u2): %v", err)
	}

	logger := slog.New(server.NewContextLogHandler(
		slog.NewJSONHandler(env.logBuf, &slog.HandlerOptions{Level: slog.LevelDebug}),
	))
	h := jobs.NewHandler(env.runner, logger, true)
	mapAuth := &dynamicJobsAuthenticator{
		tokens: map[string]authz.Principal{},
	}
	uid1, _ := db.NewUserID(u1.ID)
	uid2, _ := db.NewUserID(u2.ID)
	mapAuth.tokens["owner-token"], _ = authz.Authenticated(uid1, u1.PublicID, 1, "ses101", "bearer", authz.RoleUser, false)
	mapAuth.tokens["other-token"], _ = authz.Authenticated(uid2, u2.PublicID, 2, "ses102", "bearer", authz.RoleUser, false)

	srv, err := server.NewServer(server.Options{
		Health:        env.db,
		Logger:        logger,
		Authenticator: mapAuth,
		RegisterAPI:   h.Register,
	})
	if err != nil {
		t.Fatalf("server.NewServer: %v", err)
	}

	started := make(chan struct{})
	release := make(chan struct{})
	t.Cleanup(func() {
		select {
		case <-release:
		default:
			close(release)
		}
	})

	run, err := env.runner.StartAsync(
		ctx,
		"deck.export",
		pkgjobs.TriggerAPI,
		`{}`,
		func(wCtx context.Context, _ pkgjobs.Run, _ pkgjobs.ProgressFunc) (string, error) {
			close(started)
			select {
			case <-wCtx.Done():
				return "", wCtx.Err()
			case <-release:
				return `{"ok":true}`, nil
			}
		},
		pkgjobs.WithOwnerUserID(u1.ID),
	)
	if err != nil {
		t.Fatalf("StartAsync: %v", err)
	}
	<-started

	// System-owned job should NOT appear in u1's list.
	if _, err := env.runner.RunSync(ctx, "lexicon.sync", pkgjobs.TriggerCLI, `{}`, func(context.Context, pkgjobs.Run, pkgjobs.ProgressFunc) (string, error) {
		return `{}`, nil
	}); err != nil {
		t.Fatalf("RunSync system job: %v", err)
	}

	// Owner can list their own job and does not see system jobs.
	ownerList := httptest.NewRecorder()
	srv.ServeHTTP(ownerList, newJobsReqWithToken(http.MethodGet, "/api/v1/jobs", "owner-token"))
	if ownerList.Code != http.StatusOK {
		t.Fatalf("owner list = %d %s", ownerList.Code, ownerList.Body.String())
	}
	var listPayload struct {
		Items []struct {
			ID          string `json:"id"`
			OwnerUserID string `json:"ownerUserId"`
		} `json:"items"`
	}
	if err := json.Unmarshal(ownerList.Body.Bytes(), &listPayload); err != nil {
		t.Fatalf("unmarshal owner list: %v", err)
	}
	if len(listPayload.Items) != 1 || listPayload.Items[0].ID != run.ID {
		t.Fatalf("owner list items = %+v, want only [%s]", listPayload.Items, run.ID)
	}

	// Owner can GET their own job.
	ownerGet := httptest.NewRecorder()
	srv.ServeHTTP(ownerGet, newJobsReqWithToken(http.MethodGet, "/api/v1/jobs/"+run.ID, "owner-token"))
	if ownerGet.Code != http.StatusOK {
		t.Fatalf("owner get = %d %s", ownerGet.Code, ownerGet.Body.String())
	}

	// Other non-owner user receives 404 on GET, POST cancel, and empty list.
	otherList := httptest.NewRecorder()
	srv.ServeHTTP(otherList, newJobsReqWithToken(http.MethodGet, "/api/v1/jobs", "other-token"))
	if otherList.Code != http.StatusOK || strings.Contains(otherList.Body.String(), run.ID) {
		t.Fatalf("other user list leaked job: %d %s", otherList.Code, otherList.Body.String())
	}
	otherGet := httptest.NewRecorder()
	srv.ServeHTTP(otherGet, newJobsReqWithToken(http.MethodGet, "/api/v1/jobs/"+run.ID, "other-token"))
	if otherGet.Code != http.StatusNotFound {
		t.Fatalf("other user get = %d, want 404", otherGet.Code)
	}
	otherCancel := httptest.NewRecorder()
	srv.ServeHTTP(otherCancel, newJobsReqWithToken(http.MethodPost, "/api/v1/jobs/"+run.ID+"/cancel", "other-token"))
	if otherCancel.Code != http.StatusNotFound {
		t.Fatalf("other user cancel = %d, want 404", otherCancel.Code)
	}

	// Owner can cancel their own job.
	ownerCancel := httptest.NewRecorder()
	srv.ServeHTTP(ownerCancel, newJobsReqWithToken(http.MethodPost, "/api/v1/jobs/"+run.ID+"/cancel", "owner-token"))
	if ownerCancel.Code != http.StatusOK {
		t.Fatalf("owner cancel = %d %s", ownerCancel.Code, ownerCancel.Body.String())
	}
	waitForJobStatus(t, env.runner, run.ID, pkgjobs.StatusCanceled)
}

type dynamicJobsAuthenticator struct {
	tokens map[string]authz.Principal
}

func (a *dynamicJobsAuthenticator) Authenticate(_ context.Context, creds server.AuthCredentials) (authz.Principal, error) {
	if p, ok := a.tokens[creds.Token]; ok {
		return p, nil
	}
	return authz.Anonymous(), nil
}
