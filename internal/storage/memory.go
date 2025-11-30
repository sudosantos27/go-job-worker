package storage

import (
	"errors"
	"sync"

	"github.com/sudosantos27/go-job-worker/internal/jobs"
)

var ErrJobNotFound = errors.New("job not found")

// InMemoryRepository implements jobs.Repository using a map.
type InMemoryRepository struct {
	mu   sync.RWMutex
	jobs map[string]*jobs.Job
}

// NewInMemoryRepository creates a new instance of InMemoryRepository.
func NewInMemoryRepository() *InMemoryRepository {
	return &InMemoryRepository{
		jobs: make(map[string]*jobs.Job),
	}
}

// Save stores or updates a job in the repository.
func (r *InMemoryRepository) Save(job *jobs.Job) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.jobs[job.ID] = job
	return nil
}

// Get retrieves a job by ID.
func (r *InMemoryRepository) Get(id string) (*jobs.Job, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	job, ok := r.jobs[id]
	if !ok {
		return nil, ErrJobNotFound
	}
	return job, nil
}
