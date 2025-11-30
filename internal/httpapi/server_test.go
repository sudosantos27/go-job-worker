package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/sudosantos27/go-job-worker/internal/jobs"
	"github.com/sudosantos27/go-job-worker/internal/queue"
	"github.com/sudosantos27/go-job-worker/internal/storage"
)

func TestServer_HandleHealth(t *testing.T) {
	repo := storage.NewInMemoryRepository()
	dispatcher := queue.NewDispatcher(repo, 1)
	server := NewServer(repo, dispatcher)

	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()

	server.Handler().ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	expected := `{"status": "ok"}`
	if w.Body.String() != expected {
		t.Errorf("expected body %s, got %s", expected, w.Body.String())
	}
}

func TestServer_CreateJob(t *testing.T) {
	repo := storage.NewInMemoryRepository()
	dispatcher := queue.NewDispatcher(repo, 1)
	server := NewServer(repo, dispatcher)

	body := `{"type": "test", "payload": {"duration_ms": 100}}`
	req := httptest.NewRequest("POST", "/jobs", strings.NewReader(body))
	w := httptest.NewRecorder()

	server.Handler().ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected status 201, got %d", w.Code)
	}

	var job jobs.Job
	if err := json.NewDecoder(w.Body).Decode(&job); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if job.ID == "" {
		t.Error("expected job ID to be set")
	}
	if job.Status != jobs.StatusQueued {
		t.Errorf("expected status queued, got %s", job.Status)
	}
}
