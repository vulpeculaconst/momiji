package lexiconsync

import (
	"slices"
	"time"
)

// StartSyncBody is the JSON request payload for POST /api/v1/lexicon/sync.
type StartSyncBody struct {
	Scope      string `json:"scope,omitempty" enum:"joyo,standard,all" doc:"Subset of kanji to import (defaults to standard)"`
	VocabScope string `json:"vocabScope,omitempty" enum:"none,common,all" doc:"Subset of JMdict vocabulary to import (defaults to common)"`
	Mode       string `json:"mode,omitempty" enum:"merge,overwrite" doc:"How synced data interacts with existing entries (defaults to merge)"`
	Force      bool   `json:"force,omitempty" doc:"Bypass conditional HTTP caching and force re-sync"`
}

// StartSyncInput is the Huma request wrapper for POST /api/v1/lexicon/sync.
type StartSyncInput struct {
	Body *StartSyncBody
}

// SyncParamsDTO describes the normalized parameters recorded on a lexicon sync job.
type SyncParamsDTO struct {
	SourceMode string `json:"sourceMode" enum:"remote,local" doc:"Source loading mode (remote or local)"`
	Scope      string `json:"scope" enum:"joyo,standard,all" doc:"Subset of kanji targeted by this sync"`
	VocabScope string `json:"vocabScope" enum:"none,common,all" doc:"Subset of JMdict vocabulary targeted by this sync"`
	MergeMode  string `json:"mergeMode" enum:"merge,overwrite" doc:"Merge strategy applied to existing entries"`
	Force      bool   `json:"force" doc:"Whether conditional caching was bypassed"`
}

// SyncJobDTO is the public HTTP JSON representation of a started lexicon sync job.
type SyncJobDTO struct {
	ID        string        `json:"id" doc:"Job run public identifier"`
	Type      string        `json:"type" doc:"Job type identifier"`
	Trigger   string        `json:"trigger" enum:"cli,api,startup,schedule" doc:"Initiating trigger"`
	Status    string        `json:"status" enum:"running,succeeded,failed,canceled" doc:"Current job execution status"`
	Params    SyncParamsDTO `json:"params" doc:"Normalized sync parameters"`
	StartedAt time.Time     `json:"startedAt" doc:"Job start timestamp in UTC ISO-8601 format"`
}

// StartSyncOutput is the Huma 202 Accepted response for POST /api/v1/lexicon/sync.
type StartSyncOutput struct {
	Location string `header:"Location" doc:"Canonical URI of the started job run"`
	Body     SyncJobDTO
}

// AttributionDTO is the public HTTP JSON representation of a lexicon source attribution.
type AttributionDTO struct {
	Key         string     `json:"key" doc:"Unique source identifier"`
	Name        string     `json:"name" doc:"Dataset or catalog display name"`
	Holder      string     `json:"holder" doc:"Copyright holder or authoring project"`
	License     string     `json:"license" doc:"SPDX or short license name"`
	LicenseURL  string     `json:"licenseUrl" doc:"Canonical license URL"`
	SourceURL   string     `json:"sourceUrl" doc:"Upstream source or licence documentation URL"`
	Notice      string     `json:"notice" doc:"Required attribution and copyright notice"`
	Adaptations []string   `json:"adaptations" nullable:"false" doc:"Adaptations performed by Momiji on the source dataset"`
	Active      bool       `json:"active" doc:"Whether this source is active in the database"`
	SyncedAt    *time.Time `json:"syncedAt,omitempty" nullable:"true" doc:"Last successful sync timestamp in UTC ISO-8601 format"`
}

// AttributionListDTO wraps attribution records in a collection envelope.
type AttributionListDTO struct {
	Items []AttributionDTO `json:"items" nullable:"false" doc:"Lexicon source attributions"`
	Total int              `json:"total" doc:"Total number of attribution entries"`
}

// ListAttributionsOutput is the Huma 200 OK response for GET /api/v1/lexicon/attributions.
type ListAttributionsOutput struct {
	Body AttributionListDTO
}

func toSyncOptions(in *StartSyncInput) SyncOptions {
	if in == nil || in.Body == nil {
		return SyncOptions{}
	}
	return SyncOptions{
		Scope:      Scope(in.Body.Scope),
		VocabScope: VocabScope(in.Body.VocabScope),
		MergeMode:  MergeMode(in.Body.Mode),
		Force:      in.Body.Force,
	}
}

func toSyncJobDTO(run SyncRun) SyncJobDTO {
	params := decodeSyncParams(run.ParamsJSON)
	return SyncJobDTO{
		ID:      run.ID,
		Type:    run.Type,
		Trigger: string(run.Trigger),
		Status:  string(run.Status),
		Params: SyncParamsDTO{
			SourceMode: string(params.SourceMode),
			Scope:      string(params.Scope),
			VocabScope: string(params.VocabScope),
			MergeMode:  string(params.MergeMode),
			Force:      params.Force,
		},
		StartedAt: run.StartedAt.UTC(),
	}
}

func toAttributionDTO(a Attribution) AttributionDTO {
	adaptations := make([]string, 0, len(a.Adaptations))
	adaptations = append(adaptations, slices.Clone(a.Adaptations)...)

	var syncedAt *time.Time
	if a.SyncedAt != nil {
		ts := a.SyncedAt.UTC()
		syncedAt = &ts
	}

	return AttributionDTO{
		Key:         a.Key,
		Name:        a.Name,
		Holder:      a.Holder,
		License:     a.License,
		LicenseURL:  a.LicenseURL,
		SourceURL:   a.SourceURL,
		Notice:      a.Notice,
		Adaptations: adaptations,
		Active:      a.Active,
		SyncedAt:    syncedAt,
	}
}

func toAttributionListDTO(items []Attribution) AttributionListDTO {
	dtos := make([]AttributionDTO, 0, len(items))
	for _, item := range items {
		dtos = append(dtos, toAttributionDTO(item))
	}
	return AttributionListDTO{
		Items: dtos,
		Total: len(dtos),
	}
}
