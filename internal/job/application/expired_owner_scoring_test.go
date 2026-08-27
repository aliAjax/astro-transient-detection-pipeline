package application

import (
	"context"
	"os"
	"testing"
	"time"

	ja "github.com/enterprise-labs/fits-transient-pipeline/internal/job/adapter"
	jd "github.com/enterprise-labs/fits-transient-pipeline/internal/job/domain"
	ji "github.com/enterprise-labs/fits-transient-pipeline/internal/job/infrastructure"
)

func TestExpiredJobOwnerCannotAdvanceTerminalState(t *testing.T) {
	ctx := context.Background()
	f, err := os.CreateTemp(t.TempDir(), "jobs-*.json")
	if err != nil {
		t.Fatal(err)
	}
	f.Close()

	store, err := ji.Open(f.Name())
	if err != nil {
		t.Fatal(err)
	}
	m := New(store)
	fixed := time.Now().Add(-2 * time.Hour)
	m.clock = func() time.Time { return fixed }

	job, err := m.Create(ctx, "job-004", "science", "", 5)
	if err != nil {
		t.Fatal(err)
	}
	leased, err := m.Lease(ctx, "old-worker", -time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if leased.ID != job.ID {
		t.Fatal("leased wrong job")
	}
	if got := ja.Progress(leased); got != 0 {
		t.Fatalf("expired running job progress = %d, want 0", got)
	}
	if err := m.Checkpoint(ctx, job.ID, "old-worker", "detected"); err == nil {
		t.Fatal("expired owner was allowed to checkpoint")
	}
	if err := m.Complete(ctx, job.ID, "old-worker"); err == nil {
		t.Fatal("expired owner was allowed to complete")
	}

	terminal := jd.Job{ID: "terminal", Status: jd.Succeeded}
	if err := store.Put(terminal); err != nil {
		t.Fatal(err)
	}
	terminal.Status = jd.Failed
	if err := store.Put(terminal); err == nil {
		t.Fatal("terminal job was overwritten")
	}
}
