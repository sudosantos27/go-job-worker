package queue

import (
	"context"
	"testing"
	"time"

	"github.com/sudosantos27/go-job-worker/internal/jobs"
	"github.com/sudosantos27/go-job-worker/internal/storage"
)

func TestDispatcher_ProcessJob(t *testing.T) {
	repo := storage.NewInMemoryRepository()
	dispatcher := NewDispatcher(repo, 2)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	dispatcher.Start(ctx)
	defer dispatcher.Stop()

	job := &jobs.Job{
		ID:     "job-test",
		Status: jobs.StatusQueued,
		Payload: map[string]any{
			"duration_ms": 100.0, // Short duration for test
		},
	}
	repo.Save(job)

	dispatcher.Enqueue(job)

	// Wait for job to finish
	timeout := time.After(2 * time.Second)
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-timeout:
			t.Fatal("timeout waiting for job to finish")
		case <-ticker.C:
			updatedJob, _ := repo.Get("job-test")
			if updatedJob.Status == jobs.StatusDone {
				return // Success
			}
		}
	}
}
