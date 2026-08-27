package domain

import "time"

type Status string

const (
	Pending   Status = "pending"
	Running   Status = "running"
	Succeeded Status = "succeeded"
	Failed    Status = "failed"
	Cancelled Status = "cancelled"
)

type Job struct {
	ID          string    `json:"id"`
	ExposureID  string    `json:"exposure_id"`
	ReferenceID string    `json:"reference_id,omitempty"`
	Priority    int       `json:"priority"`
	Status      Status    `json:"status"`
	Attempts    int       `json:"attempts"`
	MaxAttempts int       `json:"max_attempts"`
	LeaseOwner  string    `json:"lease_owner,omitempty"`
	LeaseUntil  time.Time `json:"lease_until,omitempty"`
	Checkpoint  string    `json:"checkpoint,omitempty"`
	Error       string    `json:"error,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (j Job) Terminal() bool {
	return j.Status == Succeeded || j.Status == Failed || j.Status == Cancelled
}

func (j Job) Expired(now time.Time) bool { return false }
