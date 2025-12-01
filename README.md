# Go Job Worker Service

A lightweight, concurrent job processing service written in Go. This service provides an HTTP API to enqueue jobs that are processed asynchronously by an in-memory worker pool.

## Features

- **HTTP API**: Simple RESTful endpoints to create and monitor jobs.
- **Concurrent Processing**: Configurable worker pool to process multiple jobs simultaneously.
- **In-Memory Storage**: Thread-safe job storage using `sync.RWMutex`.
- **Graceful Shutdown**: Handles system signals (SIGINT, SIGTERM) to ensure active jobs complete before shutting down.
- **Clean Architecture**: Modular design separating HTTP handlers, domain logic, storage, and worker queues.

## Prerequisites

- Go 1.22 or higher

## Getting Started

### 1. Clone the repository

```bash
git clone https://github.com/sudosantos27/go-job-worker.git
cd go-job-worker
```

### 2. Run the service

You can run the service directly using `go run`:

```bash
go run cmd/job-worker/main.go
```

The server will start on port `8080`.

## API Reference

### Health Check

Check if the service is running.

- **URL**: `/health`
- **Method**: `GET`
- **Response**:
  ```json
  {
    "status": "ok"
  }
  ```

### Create a Job

Enqueue a new job for processing.

- **URL**: `/jobs`
- **Method**: `POST`
- **Body**:
  ```json
  {
    "type": "demo",
    "payload": {
      "duration_ms": 2000
    }
  }
  ```
  - `type`: String identifier for the job type.
  - `payload`: JSON object containing job parameters. `duration_ms` simulates processing time.

- **Success Response (201 Created)**:
  ```json
  {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "status": "queued",
    "enqueued_at": "2023-10-27T10:00:00Z",
    "payload": {
      "duration_ms": 2000
    }
  }
  ```

### Get Job Status

Retrieve the current status and details of a job.

- **URL**: `/jobs/{id}`
- **Method**: `GET`
- **Success Response (200 OK)**:
  ```json
  {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "status": "done",
    "enqueued_at": "2023-10-27T10:00:00Z",
    "started_at": "2023-10-27T10:00:01Z",
    "finished_at": "2023-10-27T10:00:03Z",
    "payload": {
      "duration_ms": 2000
    }
  }
  ```
- **Error Response (404 Not Found)**:
  ```json
  {
    "error": "job not found"
  }
  ```

## Project Structure

```
.
├── cmd
│   └── job-worker
│       └── main.go        # Application entry point and wiring
├── internal
│   ├── httpapi            # HTTP handlers and routing
│   ├── jobs               # Domain models and interfaces
│   ├── queue              # Worker pool and job dispatcher logic
│   └── storage            # In-memory repository implementation
└── go.mod
```

## Testing

Run the unit and integration tests:

```bash
go test ./...
```
