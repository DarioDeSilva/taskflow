# TaskFlow

TaskFlow is an asynchronous job processing platform built in Go
that supports multiple file-processing workloads through a REST API.

The project explores concurrent programming, distributed systems,
message queues, database optimization and cloud infrastructure.

TaskFlow currently supports image resizing, streaming CSV filtering
and PDF page extraction, with PostgreSQL-backed job tracking and
a tested Redis Streams queue implementation.

## Current Features

- Asynchronous job submission through a REST API
- JPEG resizing with aspect ratio preservation
- Streaming CSV filtering
- PDF page extraction using QPDF
- Extensible processor interface and registry
- PostgreSQL job persistence and event history
- Bounded concurrency using goroutines and semaphores
- Job status polling and result downloads
- Redis Streams queue package with consumer groups
- Message acknowledgment and recovery integration tests
- Docker Compose infrastructure
- Automated unit tests and performance benchmarks

## Technology Stack

| Technology | Purpose |
|---|---|
| Go | Backend and workload execution |
| PostgreSQL | Job persistence and lifecycle tracking |
| Redis Streams | Message queue infrastructure |
| Docker Compose | Local infrastructure |
| QPDF | PDF manipulation |
| pgx | PostgreSQL connectivity |
| go-redis | Redis connectivity |

## Performance Benchmarks

### Streaming CSV Processing

Measured across three benchmark runs processing 1,000,000
records on an Apple M4 Pro.

| Metric | Baseline | Optimized | Improvement |
|---|---:|---:|---:|
| Execution time | 149.47 ms | 137.45 ms | 8.0% |
| Throughput | 189.21 MB/s | 205.79 MB/s | 8.8% |
| Allocated memory | 87.37 MiB | 26.33 MiB | 69.9% |
| Heap allocations | 2,000,023 | 1,000,022 | 50.0% |

Reusing CSV record buffers reduced allocation overhead and
achieved approximately 7.28 million records per second.

### Horizontal Worker Scaling

End-to-end load testing with batches of 12 concurrent JPEG
resizing submissions on an Apple M4 Pro with 24 GB RAM.

| Workers | Batch time | Throughput | Speedup |
|---|---:|---:|---:|
| 1 | 5.696s | 2.11 jobs/s | 1.00x |
| 2 | 3.012s | 3.98 jobs/s | 1.89x |
| 4 | 1.804s | 6.65 jobs/s | 3.16x |

Scaling from one to four worker processes increased measured
throughput by 215.7% and reduced batch completion time by 68.3%.

All 36 submitted jobs completed successfully across the three
benchmark runs.

### Architecture

- Go HTTP API for workload submission and status retrieval
- Redis Streams for asynchronous job distribution
- PostgreSQL for persistent job metadata and event history
- Independently scalable worker processes
- Atomic job claiming and message acknowledgments
- Shared local filesystem for input and output storage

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
- [x] Redis message queue
- [ ] Docker containerization
- [ ] Kubernetes orchestration
- [ ] AWS deployment
- [ ] Event-driven autoscaling
- [ ] Monitoring and performance benchmarking

## Engineering Journal

Development decisions, technical concepts, experiments and
performance observations are documented in the
[Engineering Journal](docs/engineering-journal.md).