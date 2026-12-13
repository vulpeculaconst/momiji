package jobs

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"
)

const (
	defaultListLimit    = 20
	maxListLimit        = 100
	maxPublicIDLength   = 128
	completeRunTimeout  = 5 * time.Second
	staleRecoveryReason = "interrupted by server restart"
)

// Compile-time check that *Runner implements JobRunner.
var _ JobRunner = (*Runner)(nil)

// Runner coordinates synchronous and asynchronous job execution, cancellation,
// progress tracking, panic recovery, and graceful shutdown.
type Runner struct {
	store      Store
	idGen      func() (string, error)
	logger     *slog.Logger
	baseCtx    context.Context
	baseCancel context.CancelFunc

	mu      sync.Mutex
	closed  bool
	cancels map[string]context.CancelFunc

	wg sync.WaitGroup
}

// NewRunner constructs a Runner backed by store and idGen.
// It panics if store or idGen is nil, and ensures logger propagates context job_id.
func NewRunner(store Store, idGen func() (string, error), logger *slog.Logger) *Runner {
	if store == nil {
		panic("jobs: store must not be nil")
	}
	if idGen == nil {
		panic("jobs: idGen must not be nil")
	}
	logger = EnsureContextLogger(logger)

	baseCtx, baseCancel := context.WithCancel(context.Background())
	return &Runner{
		store:      store,
		idGen:      idGen,
		logger:     logger,
		baseCtx:    baseCtx,
		baseCancel: baseCancel,
		cancels:    make(map[string]context.CancelFunc),
	}
}

// RecoverStale marks any leftover running jobs from a previous process as failed.
func (r *Runner) RecoverStale(ctx context.Context) (int64, error) {
	count, err := r.store.FailStaleRunning(ctx, staleRecoveryReason)
	if err != nil {
		return 0, fmt.Errorf("recover stale running jobs: %w", err)
	}
	if count > 0 {
		r.logger.WarnContext(ctx, "recovered stale running jobs", slog.Int64("count", count))
	}
	return count, nil
}

// RunSync creates a job run, executes fn synchronously until completion or cancellation,
// and returns the persisted terminal Run.
func (r *Runner) RunSync(
	ctx context.Context,
	jobType string,
	trigger Trigger,
	paramsJSON string,
	fn WorkFunc,
	opts ...RunOption,
) (Run, error) {
	run, err := r.createRun(ctx, jobType, trigger, paramsJSON, fn, opts...)
	if err != nil {
		return Run{}, err
	}

	runCtx, cancel := context.WithCancel(WithJobID(ctx, run.ID))
	stop, ok := r.attachRun(run.ID, cancel)
	if !ok {
		cancel()
		r.abortUnstartedRun(runCtx, run.ID)
		return Run{}, ErrRunnerClosed
	}

	r.logStarted(runCtx, run)
	return r.executeRun(runCtx, run, cancel, stop, fn)
}

// StartAsync creates a job run synchronously (failing immediately with ErrAlreadyRunning
// on single-flight conflicts) and executes fn in a tracked background goroutine.
func (r *Runner) StartAsync(
	ctx context.Context,
	jobType string,
	trigger Trigger,
	paramsJSON string,
	fn WorkFunc,
	opts ...RunOption,
) (Run, error) {
	run, err := r.createRun(ctx, jobType, trigger, paramsJSON, fn, opts...)
	if err != nil {
		return Run{}, err
	}

	// Detach caller cancellation so client disconnects do not abort async jobs,
	// while preserving context values (e.g. request_id, job_id) for correlated logging.
	runCtx, cancel := context.WithCancel(context.WithoutCancel(WithJobID(ctx, run.ID)))
	stop, ok := r.attachRun(run.ID, cancel)
	if !ok {
		cancel()
		r.abortUnstartedRun(runCtx, run.ID)
		return Run{}, ErrRunnerClosed
	}

	r.logStarted(runCtx, run)
	go func() {
		_, _ = r.executeRun(runCtx, run, cancel, stop, fn)
	}()

	return run, nil
}

// Cancel requests cancellation of an active running job on this Runner.
//
// If the run does not exist, ErrNotFound is returned. If the run is already in a
// terminal state, or is marked running in the store without a local cancel handle
// (for example, a run owned by a separate CLI process), ErrNotRunning is returned.
// When a local cancel handle is present, it is invoked asynchronously and the
// pre-cancellation Run snapshot is returned.
func (r *Runner) Cancel(ctx context.Context, publicID string) (Run, error) {
	if err := validatePublicID(publicID); err != nil {
		return Run{}, err
	}

	run, err := r.store.GetRun(ctx, publicID)
	if err != nil {
		return Run{}, err
	}
	if run.Status != StatusRunning {
		return Run{}, ErrNotRunning
	}

	r.mu.Lock()
	cancel, ok := r.cancels[publicID]
	r.mu.Unlock()
	if !ok {
		// Re-check store state in case the job completed while we checked r.cancels.
		latest, getErr := r.store.GetRun(ctx, publicID)
		if getErr == nil && latest.Status != StatusRunning {
			return Run{}, ErrNotRunning
		}
		return Run{}, fmt.Errorf("%w: job run %q is not managed by this runner", ErrNotRunning, publicID)
	}

	cancel()
	r.logger.InfoContext(WithJobID(ctx, run.ID), "job cancellation requested",
		slog.String("job_type", run.Type),
	)
	return run, nil
}

// Get returns a single job run by its public identifier.
func (r *Runner) Get(ctx context.Context, publicID string) (Run, error) {
	if err := validatePublicID(publicID); err != nil {
		return Run{}, err
	}
	return r.store.GetRun(ctx, publicID)
}

// List returns job runs matching filter together with the total matching count.
func (r *Runner) List(ctx context.Context, filter ListFilter) ([]Run, int, error) {
	filter.Type = strings.TrimSpace(filter.Type)
	if filter.Status != "" && !filter.Status.IsValid() {
		return nil, 0, fmt.Errorf("%w: invalid status %q", ErrInvalidFilter, filter.Status)
	}
	if filter.Limit < 0 || filter.Limit > maxListLimit {
		return nil, 0, fmt.Errorf("%w: limit %d out of range [0, %d]", ErrInvalidFilter, filter.Limit, maxListLimit)
	}
	if filter.Limit == 0 {
		filter.Limit = defaultListLimit
	}

	runs, total, err := r.store.ListRuns(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	if runs == nil {
		runs = []Run{}
	}
	return runs, total, nil
}

// Shutdown marks the runner closed, cancels all active jobs, and waits for
// in-flight executions to persist their terminal state or for ctx to expire.
func (r *Runner) Shutdown(ctx context.Context) error {
	r.mu.Lock()
	alreadyClosed := r.closed
	r.closed = true
	r.baseCancel()
	r.mu.Unlock()

	if !alreadyClosed {
		r.logger.InfoContext(ctx, "job runner shutting down")
	}

	done := make(chan struct{})
	go func() {
		r.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		return nil
	default:
	}

	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return fmt.Errorf("job runner shutdown: %w", ctx.Err())
	}
}

func (r *Runner) createRun(
	ctx context.Context,
	jobType string,
	trigger Trigger,
	paramsJSON string,
	fn WorkFunc,
	opts ...RunOption,
) (Run, error) {
	var cfg runConfig
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	if cfg.ownerUserID != nil && *cfg.ownerUserID <= 0 {
		return Run{}, fmt.Errorf("%w: owner user id must be positive", ErrInvalidInput)
	}

	jobType = strings.TrimSpace(jobType)
	if jobType == "" {
		return Run{}, fmt.Errorf("%w: job type is required", ErrInvalidInput)
	}
	if !trigger.IsValid() {
		return Run{}, fmt.Errorf("%w: invalid trigger %q", ErrInvalidInput, trigger)
	}
	if fn == nil {
		return Run{}, fmt.Errorf("%w: work function is required", ErrInvalidInput)
	}

	r.mu.Lock()
	closed := r.closed
	r.mu.Unlock()
	if closed {
		return Run{}, ErrRunnerClosed
	}

	publicID, err := r.idGen()
	if err != nil {
		return Run{}, fmt.Errorf("generate job run id: %w", err)
	}
	if err := validatePublicID(publicID); err != nil {
		return Run{}, fmt.Errorf("%w: generator produced invalid id", err)
	}

	run, err := r.store.CreateRun(ctx, CreateRunParams{
		PublicID:    publicID,
		Type:        jobType,
		Trigger:     trigger,
		ParamsJSON:  paramsJSON,
		OwnerUserID: cfg.ownerUserID,
	})
	if err != nil {
		if errors.Is(err, ErrAlreadyRunning) {
			r.logger.WarnContext(ctx, "job already running",
				slog.String("job_type", jobType),
				slog.String("trigger", string(trigger)),
			)
			return Run{}, ErrAlreadyRunning
		}
		return Run{}, fmt.Errorf("create job run: %w", err)
	}

	return run, nil
}

// attachRun registers the cancel func and WaitGroup slot under r.mu so
// wg.Add(1) never races with Shutdown's wg.Wait().
func (r *Runner) attachRun(publicID string, cancel context.CancelFunc) (func() bool, bool) {
	stop := context.AfterFunc(r.baseCtx, cancel)

	r.mu.Lock()
	defer r.mu.Unlock()

	if r.closed {
		stop()
		return nil, false
	}

	r.cancels[publicID] = cancel
	r.wg.Add(1)
	return stop, true
}

func (r *Runner) logStarted(ctx context.Context, run Run) {
	r.logger.InfoContext(ctx, "job started",
		slog.String("job_type", run.Type),
		slog.String("trigger", string(run.Trigger)),
	)
}

func (r *Runner) abortUnstartedRun(ctx context.Context, publicID string) {
	cleanupCtx, cleanupCancel := context.WithTimeout(context.WithoutCancel(ctx), completeRunTimeout)
	defer cleanupCancel()

	if _, err := r.store.CompleteRun(cleanupCtx, CompleteRunParams{
		PublicID:     publicID,
		Status:       StatusCanceled,
		ErrorMessage: ErrRunnerClosed.Error(),
	}); err != nil {
		r.logger.ErrorContext(cleanupCtx, "failed to cancel unstarted job on closed runner",
			slog.Any("error", err),
		)
	}
}

func (r *Runner) executeRun(
	ctx context.Context,
	run Run,
	cancel context.CancelFunc,
	stop func() bool,
	fn WorkFunc,
) (Run, error) {
	defer r.wg.Done()
	defer func() {
		if stop != nil {
			stop()
		}
		cancel()
		r.mu.Lock()
		delete(r.cancels, run.ID)
		r.mu.Unlock()
	}()

	var progressMu sync.Mutex
	lastProgress := run.Progress

	progressFn := func(pCtx context.Context, stage string, current, total int) error {
		p := Progress{
			Stage:   stage,
			Current: current,
			Total:   total,
		}
		if err := r.store.UpdateProgress(pCtx, run.ID, p); err != nil {
			return err
		}
		progressMu.Lock()
		lastProgress = p
		progressMu.Unlock()
		return nil
	}

	var (
		resultJSON string
		workErr    error
		panicked   bool
	)

	func() {
		defer func() {
			if rec := recover(); rec != nil {
				panicked = true
				workErr = fmt.Errorf("panic: %v", rec)
			}
		}()
		resultJSON, workErr = fn(ctx, run, progressFn)
	}()

	finalStatus, errMsg, finalErr := classifyOutcome(panicked, workErr, ctx.Err())

	progressMu.Lock()
	finalProgress := lastProgress
	progressMu.Unlock()

	completeCtx, completeCancel := context.WithTimeout(context.WithoutCancel(ctx), completeRunTimeout)
	defer completeCancel()

	completedRun, completeErr := r.store.CompleteRun(completeCtx, CompleteRunParams{
		PublicID:     run.ID,
		Status:       finalStatus,
		Progress:     finalProgress,
		ResultJSON:   resultJSON,
		ErrorMessage: errMsg,
	})
	if completeErr != nil {
		r.logger.ErrorContext(completeCtx, "failed to persist job completion",
			slog.String("job_type", run.Type),
			slog.String("status", string(finalStatus)),
			slog.Any("error", completeErr),
		)
		if finalErr != nil {
			return run, fmt.Errorf("complete job run: %w (job error: %w)", completeErr, finalErr)
		}
		return run, fmt.Errorf("complete job run: %w", completeErr)
	}

	r.logCompletion(completeCtx, completedRun, errMsg)
	return completedRun, finalErr
}

func classifyOutcome(panicked bool, workErr, ctxErr error) (Status, string, error) {
	if panicked {
		return StatusFailed, workErr.Error(), workErr
	}
	if errors.Is(workErr, context.Canceled) || errors.Is(ctxErr, context.Canceled) {
		if workErr != nil {
			return StatusCanceled, workErr.Error(), workErr
		}
		return StatusCanceled, ctxErr.Error(), ctxErr
	}
	if workErr != nil {
		return StatusFailed, workErr.Error(), workErr
	}
	if ctxErr != nil {
		return StatusFailed, ctxErr.Error(), ctxErr
	}
	return StatusSucceeded, "", nil
}

func (r *Runner) logCompletion(ctx context.Context, run Run, errMsg string) {
	switch run.Status {
	case StatusSucceeded:
		r.logger.InfoContext(ctx, "job completed",
			slog.String("job_type", run.Type),
			slog.String("trigger", string(run.Trigger)),
		)
	case StatusCanceled:
		r.logger.WarnContext(ctx, "job canceled",
			slog.String("job_type", run.Type),
			slog.String("trigger", string(run.Trigger)),
			slog.String("error", errMsg),
		)
	case StatusFailed:
		r.logger.ErrorContext(ctx, "job failed",
			slog.String("job_type", run.Type),
			slog.String("trigger", string(run.Trigger)),
			slog.String("error", errMsg),
		)
	case StatusRunning:
	}
}

func validatePublicID(id string) error {
	if id == "" || len(id) > maxPublicIDLength || strings.TrimSpace(id) != id {
		return ErrInvalidID
	}
	for i := range len(id) {
		c := id[i]
		if c <= 0x20 || c == 0x7f || c == '/' || c == '\\' {
			return ErrInvalidID
		}
	}
	return nil
}
