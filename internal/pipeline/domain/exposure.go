package domain

import (
	fd "github.com/enterprise-labs/fits-transient-pipeline/internal/fits/domain"
	"time"
)

type Exposure struct {
	ID               string     `json:"id"`
	ObjectKey        string     `json:"object_key"`
	SHA256           string     `json:"sha256"`
	Size             int64      `json:"size"`
	HDU              fd.HDU     `json:"hdu"`
	DatasetVersion   string     `json:"dataset_version"`
	AlgorithmVersion string     `json:"algorithm_version"`
	ImportedAt       time.Time  `json:"imported_at"`
	ProcessedAt      *time.Time `json:"processed_at,omitempty"`
	CandidateCount   int        `json:"candidate_count"`
}
type ProcessResult struct {
	Exposure        Exposure `json:"exposure"`
	Sources         int      `json:"sources"`
	Candidates      int      `json:"candidates"`
	ReferenceID     string   `json:"reference_id,omitempty"`
	BackgroundCells int      `json:"background_cells"`
	Evidence        []string `json:"evidence"`
}
