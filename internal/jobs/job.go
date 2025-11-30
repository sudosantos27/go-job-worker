package jobs

import "time"

// JobStatus defines the possible states of a job.
type JobStatus string

const (
	StatusQueued     JobStatus = "queued"
	StatusProcessing JobStatus = "processing"
	StatusDone       JobStatus = "done"
	StatusFailed     JobStatus = "failed"
)

// Job represents a task to be processed asynchronously.
type Job struct {
	ID         string         `json:"id"`
	Status     JobStatus      `json:"status"`
	EnqueuedAt time.Time      `json:"enqueued_at"`
	StartedAt  *time.Time     `json:"started_at,omitempty"`
	FinishedAt *time.Time     `json:"finished_at,omitempty"`
	Error      string         `json:"error,omitempty"`
	Payload    map[string]any `json:"payload"`
}

// Repository defines the interface for job storage.
type Repository interface {
	Save(job *Job) error
	Get(id string) (*Job, error)
}
