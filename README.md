# TaskFlow

A distributed job processing platform built in Go, designed to
execute asynchronous image-processing workloads with scalable
workers and fault-tolerant execution.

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
- [ ] Redis message queue
- [ ] Concurrent workers
- [ ] Docker containerization
- [ ] Kubernetes orchestration
- [ ] AWS deployment
- [ ] Event-driven autoscaling
- [ ] Monitoring and performance benchmarking