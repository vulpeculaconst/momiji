// Package jobs provides an application-agnostic, SQL/HTTP-free job runner
// for synchronous and single-flight asynchronous background work.
package jobs

import (
	"context"
	"errors"
	"time"
)

// Trigger identifies how a job run was initiated.
type Trigger string

const (
	TriggerCLI      Trigger = "cli"
	TriggerAPI      Trigger = "api"
	TriggerStartup  Trigger = "startup"
	TriggerSchedule Trigger = "schedule"
)

// IsValid reports whether t is a supported job trigger.
func (t Trigger) IsValid() bool {
	switch t {
	case TriggerCLI, TriggerAPI, TriggerStartup, TriggerSchedule:
		return true
	default:
		return false
	}
}

// Status represents the lifecycle state of a job run.
type Status string

const (
	StatusRunning   Status = "running"
	StatusSucceeded Status = "succeeded"
	StatusFailed    Status = "failed"
	StatusCanceled  Status = "canceled"
)

// IsValid reports whether s is a supported job status.
func (s Status) IsValid() bool {
	switch s {
	case StatusRunning, StatusSucceeded, StatusFailed, StatusCanceled:
		return true
	default:
		return false
	}
}

// Progress captures the latest execution stage and item counts of a job run.
type Progress struct {
	Stage   string
	Current int
	Total   int
}

// Run describes a single persisted execution of a background or synchronous job.
type Run struct {
	ID           string
	OwnerUserID  *int64
	Type         string
	Trigger      Trigger
	Status       Status
	Progress     Progress
	ParamsJSON   string
	ResultJSON   string
	ErrorMessage string
	StartedAt    time.Time
	FinishedAt   *time.Time
}

// ListFilter filters and bounds job run queries.
type ListFilter struct {
	OwnerUserID *int64
	Type        string
	Status      Status
	Limit       int
}

// ProgressFunc reports incremental progress while a job is running.
type ProgressFunc func(ctx context.Context, stage string, current, total int) error

// WorkFunc executes the unit of work for a job run and optionally returns a
// serialized JSON result payload.
type WorkFunc func(ctx context.Context, run Run, progress ProgressFunc) (resultJSON string, err error)

// CreateRunParams carries the fields required to create a new running job record.
type CreateRunParams struct {
	PublicID    string
	OwnerUserID *int64
	Type        string
	Trigger     Trigger
	ParamsJSON  string
}

// CompleteRunParams carries the fields required to finalize a running job record.
type CompleteRunParams struct {
	PublicID     string
	Status       Status
	Progress     Progress
	ResultJSON   string
	ErrorMessage string
}

// Store persists and queries job runs without exposing storage-specific types.
type Store interface {
	CreateRun(ctx context.Context, params CreateRunParams) (Run, error)
	UpdateProgress(ctx context.Context, publicID string, progress Progress) error
	CompleteRun(ctx context.Context, params CompleteRunParams) (Run, error)
	FailStaleRunning(ctx context.Context, reason string) (int64, error)
	GetRun(ctx context.Context, publicID string) (Run, error)
	ListRuns(ctx context.Context, filter ListFilter) ([]Run, int, error)
}

// RunOption configures optional properties on a created job run.
type RunOption func(*runConfig)

type runConfig struct {
	ownerUserID *int64
}

// WithOwnerUserID associates a job run with a user's internal ID (> 0).
func WithOwnerUserID(ownerUserID int64) RunOption {
	return func(cfg *runConfig) {
		v := ownerUserID
		cfg.ownerUserID = &v
	}
}

// JobRunner executes synchronous and asynchronous jobs and manages their lifecycle.
type JobRunner interface {
	RunSync(ctx context.Context, jobType string, trigger Trigger, paramsJSON string, fn WorkFunc, opts ...RunOption) (Run, error)
	StartAsync(ctx context.Context, jobType string, trigger Trigger, paramsJSON string, fn WorkFunc, opts ...RunOption) (Run, error)
	Cancel(ctx context.Context, publicID string) (Run, error)
	Get(ctx context.Context, publicID string) (Run, error)
	List(ctx context.Context, filter ListFilter) ([]Run, int, error)
	RecoverStale(ctx context.Context) (int64, error)
	Shutdown(ctx context.Context) error
}

var (
	// ErrAlreadyRunning indicates an active running job already exists for the job type.
	ErrAlreadyRunning = errors.New("job already running")
	// ErrNotFound indicates the requested job run does not exist.
	ErrNotFound = errors.New("job run not found")
	// ErrNotRunning indicates the job run is not actively running on this runner.
	ErrNotRunning = errors.New("job run is not running")
	// ErrInvalidID indicates a malformed or empty job run public identifier.
	ErrInvalidID = errors.New("invalid job run id")
	// ErrRunnerClosed indicates the runner has been shut down and rejects new jobs.
	ErrRunnerClosed = errors.New("job runner is closed")
	// ErrInvalidFilter indicates an invalid query filter was supplied to List.
	ErrInvalidFilter = errors.New("invalid job list filter")
	// ErrInvalidInput indicates invalid job execution arguments were supplied.
	ErrInvalidInput = errors.New("invalid job input")
)
