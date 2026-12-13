package jobs

import (
	"encoding/json"
	"strings"
	"time"

	pkgjobs "github.com/vulpeculaconst/momiji/pkg/jobs"
)

// JobProgressDTO is the public HTTP JSON representation of a job's execution progress.
type JobProgressDTO struct {
	Stage   string `json:"stage" doc:"Current execution stage"`
	Current int    `json:"current" doc:"Processed item count"`
	Total   int    `json:"total" doc:"Total item count (0 when indeterminate)"`
}

// JobRunDTO is the public HTTP JSON representation of a job run.
type JobRunDTO struct {
	ID           string         `json:"id" doc:"Public job run identifier"`
	Type         string         `json:"type" doc:"Job type identifier"`
	Trigger      string         `json:"trigger" enum:"cli,api,startup,schedule" doc:"How the job run was initiated"`
	Status       string         `json:"status" enum:"running,succeeded,failed,canceled" doc:"Current lifecycle status"`
	Progress     JobProgressDTO `json:"progress" doc:"Latest progress snapshot"`
	Params       map[string]any `json:"params" nullable:"false" doc:"Job parameters"`
	Result       map[string]any `json:"result" nullable:"false" doc:"Job result payload"`
	ErrorMessage string         `json:"errorMessage,omitempty" doc:"Failure or cancellation message, if any"`
	StartedAt    time.Time      `json:"startedAt" doc:"Start timestamp in UTC ISO-8601 format"`
	FinishedAt   *time.Time     `json:"finishedAt,omitempty" nullable:"true" doc:"Completion timestamp in UTC ISO-8601 format"`
}

// JobListDTO wraps a collection of job runs in a stable envelope.
type JobListDTO struct {
	Items []JobRunDTO `json:"items" nullable:"false" doc:"Job runs ordered newest-first"`
	Total int         `json:"total" doc:"Total number of matching job runs"`
}

// ListJobsInput is the Huma request wrapper for GET /api/v1/jobs.
type ListJobsInput struct {
	Type   string `query:"type" doc:"Filter by exact job type"`
	Status string `query:"status" enum:"running,succeeded,failed,canceled" doc:"Filter by job run status"`
	Limit  int    `query:"limit" default:"20" minimum:"1" maximum:"100" doc:"Maximum number of job runs to return (1-100)"`
}

// ListJobsOutput is the Huma 200 OK response for GET /api/v1/jobs.
type ListJobsOutput struct {
	Body JobListDTO
}

// GetJobInput is the Huma request wrapper for GET /api/v1/jobs/{jobId}.
type GetJobInput struct {
	JobID string `path:"jobId" doc:"Public job run identifier"`
}

// GetJobOutput is the Huma 200 OK response for GET /api/v1/jobs/{jobId}.
type GetJobOutput struct {
	Body JobRunDTO
}

// CancelJobInput is the Huma request wrapper for POST /api/v1/jobs/{jobId}/cancel.
type CancelJobInput struct {
	JobID string `path:"jobId" doc:"Public job run identifier"`
}

// CancelJobOutput is the Huma 200 OK response for POST /api/v1/jobs/{jobId}/cancel.
type CancelJobOutput struct {
	Body JobRunDTO
}

func toJobRunDTO(run pkgjobs.Run) JobRunDTO {
	var finishedAt *time.Time
	if run.FinishedAt != nil {
		ts := run.FinishedAt.UTC()
		finishedAt = &ts
	}

	return JobRunDTO{
		ID:      run.ID,
		Type:    run.Type,
		Trigger: string(run.Trigger),
		Status:  string(run.Status),
		Progress: JobProgressDTO{
			Stage:   run.Progress.Stage,
			Current: run.Progress.Current,
			Total:   run.Progress.Total,
		},
		Params:       decodeJSONObject(run.ParamsJSON),
		Result:       decodeJSONObject(run.ResultJSON),
		ErrorMessage: run.ErrorMessage,
		StartedAt:    run.StartedAt.UTC(),
		FinishedAt:   finishedAt,
	}
}

func toJobListDTO(runs []pkgjobs.Run, total int) JobListDTO {
	items := make([]JobRunDTO, 0, len(runs))
	for _, r := range runs {
		items = append(items, toJobRunDTO(r))
	}
	return JobListDTO{
		Items: items,
		Total: total,
	}
}

func decodeJSONObject(raw string) map[string]any {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || trimmed == "null" {
		return map[string]any{}
	}

	var decoded map[string]any
	if err := json.Unmarshal([]byte(trimmed), &decoded); err != nil || decoded == nil {
		return map[string]any{}
	}
	return decoded
}
