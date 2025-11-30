package storage

import (
	"testing"

	"github.com/sudosantos27/go-job-worker/internal/jobs"
)

func TestInMemoryRepository_SaveAndGet(t *testing.T) {
	repo := NewInMemoryRepository()

	job := &jobs.Job{
		ID:     "job-1",
		Status: jobs.StatusQueued,
	}

	// Test Save
	if err := repo.Save(job); err != nil {
		t.Fatalf("expected no error on save, got %v", err)
	}

	// Test Get
	savedJob, err := repo.Get("job-1")
	if err != nil {
		t.Fatalf("expected no error on get, got %v", err)
	}

	if savedJob.ID != job.ID {
		t.Errorf("expected job ID %s, got %s", job.ID, savedJob.ID)
	}
}

func TestInMemoryRepository_GetNotFound(t *testing.T) {
	repo := NewInMemoryRepository()

	_, err := repo.Get("non-existent")
	if err != ErrJobNotFound {
		t.Errorf("expected ErrJobNotFound, got %v", err)
	}
}
