package queue

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/sudosantos27/go-job-worker/internal/jobs"
)

// Dispatcher manages the worker pool and the job queue.
type Dispatcher struct {
	jobQueue   chan *jobs.Job
	maxWorkers int
	repo       jobs.Repository
	wg         sync.WaitGroup
}

// NewDispatcher creates a new Dispatcher.
func NewDispatcher(repo jobs.Repository, maxWorkers int) *Dispatcher {
	return &Dispatcher{
		jobQueue:   make(chan *jobs.Job, 100), // Buffered channel
		maxWorkers: maxWorkers,
		repo:       repo,
	}
}

// Start initializes the workers and starts processing jobs.
func (d *Dispatcher) Start(ctx context.Context) {
	for i := 0; i < d.maxWorkers; i++ {
		d.wg.Add(1)
		go d.worker(ctx, i+1)
	}
}

// Enqueue adds a job to the processing queue.
func (d *Dispatcher) Enqueue(job *jobs.Job) {
	d.jobQueue <- job
}

// Stop waits for all workers to finish.
func (d *Dispatcher) Stop() {
	d.wg.Wait()
}

func (d *Dispatcher) worker(ctx context.Context, id int) {
	defer d.wg.Done()
	log.Printf("Worker %d started", id)

	for {
		select {
		case <-ctx.Done():
			log.Printf("Worker %d stopping", id)
			return
		case job := <-d.jobQueue:
			d.processJob(ctx, job)
		}
	}
}

func (d *Dispatcher) processJob(ctx context.Context, job *jobs.Job) {
	// Update status to processing
	now := time.Now()
	job.StartedAt = &now
	job.Status = jobs.StatusProcessing
	_ = d.repo.Save(job)

	log.Printf("Processing job %s", job.ID)

	// Simulate work
	duration := 2 * time.Second
	if d, ok := job.Payload["duration_ms"].(float64); ok {
		duration = time.Duration(d) * time.Millisecond
	}

	select {
	case <-time.After(duration):
		// Work done
		finishedAt := time.Now()
		job.FinishedAt = &finishedAt
		job.Status = jobs.StatusDone
	case <-ctx.Done():
		// Context cancelled during processing
		job.Error = "context cancelled"
		job.Status = jobs.StatusFailed
	}

	_ = d.repo.Save(job)
	log.Printf("Job %s finished with status %s", job.ID, job.Status)
}
