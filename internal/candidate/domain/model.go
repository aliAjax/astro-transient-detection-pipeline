package domain

import (
	sd "github.com/enterprise-labs/fits-transient-pipeline/internal/source/domain"
	"time"
)

type Candidate struct {
	ID         string    `json:"id"`
	ExposureID string    `json:"exposure_id"`
	X          float64   `json:"x"`
	Y          float64   `json:"y"`
	RA         float64   `json:"ra,omitempty"`
	Dec        float64   `json:"dec,omitempty"`
	DeltaFlux  float64   `json:"delta_flux"`
	SNR        float64   `json:"snr"`
	Quality    []string  `json:"quality,omitempty"`
	Evidence   []string  `json:"evidence"`
	CreatedAt  time.Time `json:"created_at"`
	Source     sd.Source `json:"source"`
}
type Cluster struct {
	ID        string      `json:"id"`
	Members   []Candidate `json:"members"`
	CentroidX float64     `json:"centroid_x"`
	CentroidY float64     `json:"centroid_y"`
}

func (c Candidate) Clone() Candidate {
	return c
}
