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

## Fault Tolerance and Recovery

Taskflow implements fault-tolerant asynchronous processing
using PostgreSQL and Redis Streams.

### Reliability mechanisms

- Atomic job claiming through PostgreSQL
- Worker ownership with expiring leases
- Redis Streams abandoned message recovery
- Exponential backoff with randomized jitter
- Transient and permanent error classification
- Maximum execution attempts
- Scheduled retry dispatching
- PostgreSQL-backed dead-letter queue
- Attempt-specific output storage
- Duplicate delivery handling

### Recovery configuration

| Setting | Value |
|---|---|
| Processing context timeout | 2 minutes |
| Worker lease | 3 minutes |
| Redis recovery threshold | 4 minutes |
| Recovery polling interval | 10 seconds |
| Retry dispatcher interval | 1 second |
| Default maximum attempts | 3 |

### Reliability testing

Local integration experiments verified successful recovery
of abandoned jobs, rejection of stale worker updates,
retry exhaustion, malformed message handling, and
duplicate delivery handling.

A simulated worker failure was successfully recovered
on the second attempt, producing a valid resized image
without client resubmission.

Taskflow uses at-least-once message delivery with
database-backed ownership checks to protect job state.

## Redis Caching

Taskflow implements a cache-aside architecture for individual
job lookups using Redis.

Completed and failed jobs are cached for five minutes.
Pending and processing jobs are retrieved directly from
PostgreSQL to avoid returning outdated execution states.

PostgreSQL remains the authoritative data source.

### Cache configuration

| Setting | Value |
|---|---|
| Strategy | Cache-aside |
| TTL | 5 minutes |
| Cache read timeout | 50 ms |
| Cache write timeout | 50 ms |
| Eligible statuses | Completed, failed |
| Cache key | taskflow:cache:job:{id} |

### Cache observability

The GET /jobs/{id} endpoint exposes cache behavior
through the X-Cache response header.

| Header | Meaning |
|---|---|
| HIT | Job retrieved from Redis |
| MISS | Job retrieved from PostgreSQL after a cache miss |
| BYPASS | Cache lookup failed and PostgreSQL served the request |

### Local performance benchmarks

Benchmarks were conducted on an Apple M4 Pro using a
single client, persistent HTTP connections, 50 warm-up
requests, and three runs of 2,000 measured requests.

| Metric | PostgreSQL | Redis cache |
|---|---:|---:|
| Average latency | 0.443 ms | 0.440 ms |
| Average run P95 | 0.679 ms | 0.617 ms |
| Average run P99 | 1.320 ms | 1.307 ms |
| Average throughput | 2,281 req/s | 2,271 req/s |

A separate experiment served 5,000 repeated lookups
of a completed job with a 100% cache hit ratio and
zero additional observed PostgreSQL jobs table scans.

Local latency remained comparable between implementations.
The primary demonstrated benefit was reduced database load.

### Failure handling

Job lookups automatically fall back to PostgreSQL when
Redis becomes unavailable during runtime.

Successful cache reconnection was verified after restarting
Redis without restarting the API.

### Running the benchmark

python3 scripts/cache_benchmark.py <job_id> 2000

### Database migrations

Apply migrations in numerical order.

- 001_create_jobs.sql
- 002_create_job_events_trigger.sql
- 003_add_input_path.sql
- 004_add_job_leases.sql
- 005_create_dead_letters.sql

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