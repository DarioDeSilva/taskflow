# TaskFlow

A distributed job processing platform built in Go, designed to
execute asynchronous image-processing workloads with scalable
workers and fault-tolerant execution.

Optimized streaming CSV processing by reusing record buffers, reducing cumulative heap allocations by 69.9% and allocation count by 50%, while achieving 7.28 million records per second on a one-million-record benchmark using an Apple M4 Pro.

## Current Features

- Command-line JPEG resizing
- Aspect ratio preservation
- Catmull-Rom image interpolation
- Input validation and error handling

## Getting Started

Install dependencies:

```bash
go mod download
```

Resize an image:

```bash
go run ./cmd/resize input.jpg output.jpg 800
```

## API Reference

| Method | Endpoint | Description |
|---|---|---|
| GET | /health | Check service health |
| POST | /resize | Synchronous image resizing |
| POST | /jobs | Submit an asynchronous job |
| GET | /jobs | Retrieve recent jobs |
| GET | /jobs/{id} | Retrieve job status |
| GET | /jobs/{id}/events | Retrieve execution history |
| GET | /jobs/{id}/result | Download completed result |

## Roadmap

- [x] CLI image processor
- [x] Reusable image processing package
- [x] Automated unit and integration tests
- [x] Sequential performance benchmarking
- [x] HTTP server and health endpoint
- [x] Synchronous image-processing API
- [x] Multipart file uploads and request validation
- [x] PostgreSQL job persistence
- [x] Docker Compose database environment
- [x] SQL migrations
- [x] Database connection pooling
- [x] Automatic job event history
- [x] Persistent job lifecycle tracking
- [x] Asynchronous job submission
- [x] Background job execution
- [x] Bounded concurrency
- [x] Job status polling
- [x] Persistent local file storage
- [x] Result downloads
- [ ] Redis message queue
- [ ] Docker containerization
- [ ] Kubernetes orchestration
- [ ] AWS deployment
- [ ] Event-driven autoscaling
- [ ] Monitoring and performance benchmarking