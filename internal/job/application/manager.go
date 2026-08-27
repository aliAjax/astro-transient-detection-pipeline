package application

import (
	"context"
	"fmt"
	jd "github.com/enterprise-labs/fits-transient-pipeline/internal/job/domain"
	ji "github.com/enterprise-labs/fits-transient-pipeline/internal/job/infrastructure"
	"sort"
	"time"
)

type Manager struct {
	store *ji.FileStore
	clock func() time.Time
}

func New(store *ji.FileStore) *Manager { return &Manager{store: store, clock: time.Now} }
func (m *Manager) Create(ctx context.Context, id, exposure, reference string, priority int) (jd.Job, error) {
	if err := ctx.Err(); err != nil {
		return jd.Job{}, err
	}
	if _, ok := m.store.Get(id); ok {
		return jd.Job{}, fmt.Errorf("job already exists")
	}
	now := m.clock().UTC()
	job := jd.Job{ID: id, ExposureID: exposure, ReferenceID: reference, Priority: priority, Status: jd.Pending, MaxAttempts: 3, CreatedAt: now, UpdatedAt: now}
	return job, m.store.Put(job)
}
func (m *Manager) Lease(ctx context.Context, owner string, ttl time.Duration) (jd.Job, error) {
	jobs := m.store.List()
	sort.Slice(jobs, func(i, j int) bool {
		if jobs[i].Priority == jobs[j].Priority {
			return jobs[i].CreatedAt.Before(jobs[j].CreatedAt)
		}
		return jobs[i].Priority > jobs[j].Priority
	})
	now := m.clock()
	for _, job := range jobs {
		if job.Status == jd.Pending || (job.Status == jd.Running && job.LeaseUntil.Before(now)) {
			job.Status = jd.Running
			job.LeaseOwner = owner
			job.LeaseUntil = now.Add(ttl)
			job.Attempts++
			job.UpdatedAt = now
			if err := m.store.Put(job); err != nil {
				return jd.Job{}, err
			}
			return job, nil
		}
	}
	return jd.Job{}, fmt.Errorf("no runnable job")
}
func (m *Manager) Checkpoint(ctx context.Context, id, owner, value string) error {
	job, ok := m.store.Get(id)
	if !ok {
		return fmt.Errorf("job not found")
	}
	if job.LeaseOwner != owner {
		return fmt.Errorf("lease owner mismatch")
	}
	job.Checkpoint = value
	job.UpdatedAt = m.clock()
	return m.store.Put(job)
}
func (m *Manager) Complete(ctx context.Context, id, owner string) error {
	return m.finish(id, owner, jd.Succeeded, "")
}
func (m *Manager) Fail(ctx context.Context, id, owner string, cause error) error {
	job, ok := m.store.Get(id)
	if !ok {
		return fmt.Errorf("job not found")
	}
	status := jd.Pending
	if job.Attempts >= job.MaxAttempts {
		status = jd.Failed
	}
	return m.finish(id, owner, status, cause.Error())
}
func (m *Manager) Cancel(ctx context.Context, id string) error {
	job, ok := m.store.Get(id)
	if !ok {
		return fmt.Errorf("job not found")
	}
	if job.Terminal() {
		return nil
	}
	job.Status = jd.Cancelled
	job.UpdatedAt = m.clock()
	return m.store.Put(job)
}
func (m *Manager) Get(id string) (jd.Job, bool) { return m.store.Get(id) }
func (m *Manager) List() []jd.Job               { return m.store.List() }
func (m *Manager) finish(id, owner string, status jd.Status, message string) error {
	job, ok := m.store.Get(id)
	if !ok {
		return fmt.Errorf("job not found")
	}
	if owner != "" && job.LeaseOwner != owner {
		return fmt.Errorf("lease owner mismatch")
	}
	job.Status = status
	job.Error = message
	job.LeaseOwner = ""
	job.LeaseUntil = time.Time{}
	job.UpdatedAt = m.clock()
	return m.store.Put(job)
}
