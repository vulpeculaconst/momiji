// Package jobs provides the SQLite persistence adapter and HTTP JSON transport
// for Momiji background and synchronous job runs.
package jobs

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/vulpeculaconst/momiji/internal/db"
	"github.com/vulpeculaconst/momiji/internal/db/sqlcgen"
	pkgjobs "github.com/vulpeculaconst/momiji/pkg/jobs"
	"github.com/vulpeculaconst/momiji/pkg/publicid"
)

const defaultListLimit = 20

// Compile-time check that *SQLiteStore implements pkgjobs.Store.
var _ pkgjobs.Store = (*SQLiteStore)(nil)

// SQLiteStore persists and queries job runs in SQLite using split writer/reader pools.
type SQLiteStore struct {
	db *db.DB
}

// NewSQLiteStore constructs a SQLiteStore backed by database.
func NewSQLiteStore(database *db.DB) *SQLiteStore {
	return &SQLiteStore{db: database}
}

// CreateRun inserts a new running job record, mapping active single-flight or ID
// uniqueness conflicts to pkgjobs.ErrAlreadyRunning.
func (s *SQLiteStore) CreateRun(ctx context.Context, params pkgjobs.CreateRunParams) (pkgjobs.Run, error) {
	paramsJSON := params.ParamsJSON
	if strings.TrimSpace(paramsJSON) == "" {
		paramsJSON = "{}"
	}

	var ownerUserID sql.NullInt64
	if params.OwnerUserID != nil {
		ownerUserID = sql.NullInt64{Int64: *params.OwnerUserID, Valid: true}
	}

	row, err := s.db.WriteQueries().CreateJobRun(ctx, sqlcgen.CreateJobRunParams{
		PublicID:        params.PublicID,
		JobType:         params.Type,
		Trigger:         string(params.Trigger),
		Status:          string(pkgjobs.StatusRunning),
		ProgressStage:   "",
		ProgressCurrent: 0,
		ProgressTotal:   0,
		ParamsJson:      paramsJSON,
		OwnerUserID:     ownerUserID,
	})
	if err != nil {
		if db.IsUniqueViolation(err) {
			return pkgjobs.Run{}, pkgjobs.ErrAlreadyRunning
		}
		return pkgjobs.Run{}, fmt.Errorf("create job run: %w", err)
	}
	return runFromRow(row), nil
}

// UpdateProgress updates progress fields for an actively running job by public ID.
func (s *SQLiteStore) UpdateProgress(ctx context.Context, publicID string, progress pkgjobs.Progress) error {
	rows, err := s.db.WriteQueries().UpdateJobProgressByPublicID(ctx, sqlcgen.UpdateJobProgressByPublicIDParams{
		ProgressStage:   progress.Stage,
		ProgressCurrent: int64(progress.Current),
		ProgressTotal:   int64(progress.Total),
		PublicID:        publicID,
	})
	if err != nil {
		return fmt.Errorf("update job progress: %w", err)
	}
	if rows == 0 {
		return pkgjobs.ErrNotFound
	}
	return nil
}

// CompleteRun transitions an actively running job to its terminal state and returns
// the updated Run snapshot.
func (s *SQLiteStore) CompleteRun(ctx context.Context, params pkgjobs.CompleteRunParams) (pkgjobs.Run, error) {
	resultJSON := params.ResultJSON
	if strings.TrimSpace(resultJSON) == "" {
		resultJSON = "{}"
	}

	var row sqlcgen.JobRun
	err := s.db.WriteTx(ctx, func(q *sqlcgen.Queries) error {
		rows, err := q.CompleteJobRunByPublicID(ctx, sqlcgen.CompleteJobRunByPublicIDParams{
			Status:          string(params.Status),
			ResultJson:      resultJSON,
			ErrorMessage:    params.ErrorMessage,
			ProgressStage:   params.Progress.Stage,
			ProgressCurrent: int64(params.Progress.Current),
			ProgressTotal:   int64(params.Progress.Total),
			PublicID:        params.PublicID,
		})
		if err != nil {
			return fmt.Errorf("complete job run: %w", err)
		}
		if rows == 0 {
			return pkgjobs.ErrNotFound
		}

		row, err = q.GetJobRunByPublicID(ctx, params.PublicID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return pkgjobs.ErrNotFound
			}
			return fmt.Errorf("get completed job run: %w", err)
		}
		return nil
	})
	if err != nil {
		return pkgjobs.Run{}, err
	}
	return runFromRow(row), nil
}

// FailStaleRunning marks all jobs left in running status as failed with reason.
func (s *SQLiteStore) FailStaleRunning(ctx context.Context, reason string) (int64, error) {
	count, err := s.db.WriteQueries().FailStaleRunningJobRuns(ctx, reason)
	if err != nil {
		return 0, fmt.Errorf("fail stale running job runs: %w", err)
	}
	return count, nil
}

// GetRun returns a single job run by its validated public identifier.
func (s *SQLiteStore) GetRun(ctx context.Context, publicID string) (pkgjobs.Run, error) {
	if !publicid.IsValid(publicID) {
		return pkgjobs.Run{}, pkgjobs.ErrInvalidID
	}

	row, err := s.db.ReadQueries().GetJobRunByPublicID(ctx, publicID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return pkgjobs.Run{}, pkgjobs.ErrNotFound
		}
		return pkgjobs.Run{}, fmt.Errorf("get job run: %w", err)
	}
	return runFromRow(row), nil
}

// ListRuns returns job runs matching filter ordered newest-first, along with total count.
func (s *SQLiteStore) ListRuns(ctx context.Context, filter pkgjobs.ListFilter) ([]pkgjobs.Run, int, error) {
	q := s.db.ReadQueries()

	var jobType sql.NullString
	if trimmedType := strings.TrimSpace(filter.Type); trimmedType != "" {
		jobType = sql.NullString{String: trimmedType, Valid: true}
	}

	var status sql.NullString
	if filter.Status != "" {
		status = sql.NullString{String: string(filter.Status), Valid: true}
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = defaultListLimit
	}

	var total int64
	var rows []sqlcgen.JobRun
	var err error

	if filter.OwnerUserID != nil {
		owner := sql.NullInt64{Int64: *filter.OwnerUserID, Valid: true}
		total, err = q.CountJobRunsByOwner(ctx, sqlcgen.CountJobRunsByOwnerParams{
			OwnerUserID: owner,
			JobType:     jobType,
			Status:      status,
		})
		if err != nil {
			return nil, 0, fmt.Errorf("count job runs: %w", err)
		}
		rows, err = q.ListJobRunsByOwner(ctx, sqlcgen.ListJobRunsByOwnerParams{
			OwnerUserID: owner,
			JobType:     jobType,
			Status:      status,
			Limit:       int64(limit),
		})
	} else {
		total, err = q.CountAllJobRuns(ctx, sqlcgen.CountAllJobRunsParams{
			JobType: jobType,
			Status:  status,
		})
		if err != nil {
			return nil, 0, fmt.Errorf("count job runs: %w", err)
		}
		rows, err = q.ListAllJobRuns(ctx, sqlcgen.ListAllJobRunsParams{
			JobType: jobType,
			Status:  status,
			Limit:   int64(limit),
		})
	}
	if err != nil {
		return nil, 0, fmt.Errorf("list job runs: %w", err)
	}

	runs := make([]pkgjobs.Run, 0, len(rows))
	for _, row := range rows {
		runs = append(runs, runFromRow(row))
	}
	return runs, int(total), nil
}

func runFromRow(row sqlcgen.JobRun) pkgjobs.Run {
	var finishedAt *time.Time
	if row.FinishedAt.Valid {
		ts := time.Unix(row.FinishedAt.Int64, 0).UTC()
		finishedAt = &ts
	}
	var ownerUserID *int64
	if row.OwnerUserID.Valid {
		id := row.OwnerUserID.Int64
		ownerUserID = &id
	}

	return pkgjobs.Run{
		ID:          row.PublicID,
		OwnerUserID: ownerUserID,
		Type:        row.JobType,
		Trigger:     pkgjobs.Trigger(row.Trigger),
		Status:      pkgjobs.Status(row.Status),
		Progress: pkgjobs.Progress{
			Stage:   row.ProgressStage,
			Current: int(row.ProgressCurrent),
			Total:   int(row.ProgressTotal),
		},
		ParamsJSON:   row.ParamsJson,
		ResultJSON:   row.ResultJson,
		ErrorMessage: row.ErrorMessage,
		StartedAt:    time.Unix(row.StartedAt, 0).UTC(),
		FinishedAt:   finishedAt,
	}
}
