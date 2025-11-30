package httpapi

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/sudosantos27/go-job-worker/internal/jobs"
	"github.com/sudosantos27/go-job-worker/internal/queue"
)

type Server struct {
	repo       jobs.Repository
	dispatcher *queue.Dispatcher
}

func NewServer(repo jobs.Repository, dispatcher *queue.Dispatcher) *Server {
	return &Server{
		repo:       repo,
		dispatcher: dispatcher,
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", s.handleHealth)
	mux.HandleFunc("POST /jobs", s.handleCreateJob)
	mux.HandleFunc("GET /jobs/{id}", s.handleGetJob)
	return mux
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status": "ok"}`))
}

type createJobRequest struct {
	Type    string         `json:"type"`
	Payload map[string]any `json:"payload"`
}

func (s *Server) handleCreateJob(w http.ResponseWriter, r *http.Request) {
	var req createJobRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error": "invalid request body"}`, http.StatusBadRequest)
		return
	}

	job := &jobs.Job{
		ID:         uuid.NewString(),
		Status:     jobs.StatusQueued,
		EnqueuedAt: time.Now(),
		Payload:    req.Payload,
	}

	if err := s.repo.Save(job); err != nil {
		http.Error(w, `{"error": "failed to save job"}`, http.StatusInternalServerError)
		return
	}

	s.dispatcher.Enqueue(job)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(job)
}

func (s *Server) handleGetJob(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, `{"error": "missing job id"}`, http.StatusBadRequest)
		return
	}

	job, err := s.repo.Get(id)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error": "job not found"}`))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(job)
}
