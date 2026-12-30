# Engineering Journal

## Day 01 — December 14, 2026

### Objective
Learn Go fundamentals and implement a functional JPEG
image-processing CLI.

### What I built
- JPEG image resizing application
- Aspect ratio calculation
- Command-line argument parsing
- Input validation and error handling

### Concepts learned
- Go compilation and dependency management
- Arrays and slices
- Value and pointer receivers
- Structs and methods
- Interfaces
- Deferred execution
- File I/O
- Image encoding and decoding

### Challenges encountered
- Understanding how Go passes slices by value while sharing the
  underlying backing array.
- Differentiating between value and pointer receivers, particularly
  when modifying structs inside range loops.
- Transitioning from traditional exception handling to Go's explicit
  error handling.
- Understanding how os.Exit() affects deferred function calls and
  resource cleanup.

### Engineering decisions
- Used a Dimensions struct to encapsulate width and height, eliminating
  the need to maintain separate synchronized slices.
- Used value receivers for calculations to preserve original dimensions.
- Separated image processing from command-line argument handling to
  support future reuse by APIs and distributed workers.
- Used Catmull-Rom interpolation to prioritize image quality.
- Propagated errors to the caller to allow individual failures to be
  handled independently.

### What I would improve
- Organize image-processing functionality into a reusable package.
- Introduce automated unit and integration tests.
- Add support for additional image formats.
- Implement configurable output quality and maximum image dimensions.
- Benchmark processing time and memory consumption to determine safe
  concurrency limits.

### Key takeaways
- Go passes everything by value, including pointers and slice descriptors.
- Interfaces enable flexible implementations without explicit inheritance.
- Resource cleanup and error handling are essential for reliable systems.
- A compressed image can consume significantly more memory when decoded.
- Concurrency must be managed according to available system resources.
- Message queues can help absorb spikes in demand while limiting the
  number of jobs processed simultaneously.
- Designing reusable components early makes extending an application
  into a distributed system easier.

## Day 02 — December 15, 2026

### Objective
Refactor TaskFlow into reusable packages, introduce automated
testing, and establish a sequential performance baseline.

### What I built
- Reusable internal image-processing package
- 14 table-driven unit test cases
- 4 image-processing integration tests
- Dimension calculation and image-processing benchmarks

### Concepts learned
- Modular architecture and separation of concerns
- Package visibility and dependency management
- Table-driven testing and anonymous structs
- Integration testing using temporary files
- Statement coverage
- Performance benchmarking and memory allocation

### Challenges encountered
- Correctly distinguishing expected errors from unexpected errors.
- Ensuring tests validate distinct behaviors.
- Understanding why passing tests do not guarantee correctness.
- Differentiating interfaces from pointers to interfaces.

### Engineering decisions
- Separated CLI functionality from image-processing logic to
  support future HTTP APIs and distributed workers.
- Generated temporary test images to eliminate dependencies
  on external files.
- Used the testing.TB interface to share testing utilities
  between unit tests and benchmarks.
- Established a sequential baseline before introducing concurrency.

### Performance baseline

Hardware: Apple M4 Pro (ARM64)
Workload: Synthetic 1920x1080 JPEG resized to 800x450

| Metric | Result |
|---|---:|
| Processor statement coverage | 93.3% |
| Passing test cases | 18/18 |
| Average dimension calculation | 1.966 ns |
| Average image processing time | 38.82 ms |
| Sequential throughput | 25.76 images/sec |
| Heap memory allocated per operation | 30.99 MiB |
| Heap allocations per operation | 26 |

### Key takeaways
- Modular architecture improves maintainability and reusability.
- High statement coverage does not guarantee correctness.
- Benchmarks establish measurable baselines for optimization.
- Image processing introduces significant memory allocation.
- Increasing concurrency does not guarantee linear performance gains.

## Day 03 — Computer Networking and HTTP APIs

### Objective
Transform the standalone image processor into a network-accessible
HTTP service.

### What I built
- HTTP server using Go's net/http package
- GET /health endpoint with JSON serialization
- POST /resize endpoint supporting multipart file uploads
- Request validation and a 20 MiB request size limit
- Temporary file management and automatic cleanup

### Concepts learned
- IP addresses, ports, sockets, and TCP connections
- TCP vs. UDP and the three-way handshake
- DNS and HTTP request lifecycles
- HTTP methods and status codes
- JSON serialization and multipart form data
- Sentinel errors, errors.Is(), and errors.As()

### Challenges encountered
- Accidentally discarding returned errors from ProcessImage().
- Distinguishing client errors from internal server errors.
- Enforcing request size limits before image processing.
- Understanding how multiple TCP connections share a server port.

### Engineering decisions
- Reused the processor package across the CLI and HTTP API.
- Created isolated temporary directories for each request to
  prevent concurrent requests from interfering with one another.
- Implemented request size limits to control resource consumption.
- Separated HTTP error handling from image-processing logic.

### Testing
Successfully completed seven manual API test cases covering
valid requests, malformed inputs, and oversized uploads.

### Key takeaways
- TCP connections are distinguished using a four-tuple.
- Network services must handle individual request failures
  without terminating the application.
- Modular architecture simplifies integration across interfaces.
- Synchronous processing introduces potential scalability
  limitations as request volume increases.

## Day 04 — PostgreSQL and Database Engineering

### Objective
Introduce persistent job tracking, relational database design,
transaction management, and database integration into TaskFlow.

### What I built
- PostgreSQL 17 database running through Docker Compose
- Persistent storage using Docker volumes
- Version-controlled SQL migrations
- Jobs and job events tables
- Automatic status history through database triggers
- PostgreSQL connection pooling using pgx
- Persistent tracking of successful and failed API jobs
- UUID-based job identification

### Concepts learned
- Relational database architecture
- Primary and foreign keys
- Database constraints and referential integrity
- B-tree indexes and composite indexes
- Query planning and execution analysis
- ACID transactions and rollback
- Multi-Version Concurrency Control (MVCC)
- Row-level locking and SKIP LOCKED
- Database triggers
- Dependency injection
- Connection pooling
- Context cancellation and timeouts
- Parameterized SQL queries

### Challenges encountered
- Resolving Docker port conflicts with existing PostgreSQL services.
- Understanding when the query planner prefers sequential scans.
- Distinguishing database transaction recovery from application
  failure recovery.
- Managing database operations independently of HTTP request
  cancellation.

### Performance experiment
Generated 100,000 synthetic job records and evaluated the query
performance of retrieving the ten oldest pending jobs.

| Metric | Before indexing | After indexing |
|---|---:|---:|
| Median execution time | 8.110 ms | 0.066 ms |
| Warm buffer accesses | 726 | 10 |
| Index storage | 2,208 KiB | 6,104 KiB |

- Achieved a 122.88x median query speedup across three runs.
- Reduced median query execution time by 99.19%.
- Reduced warm buffer accesses by 98.62%.
- Observed approximately 3.8 MiB of additional index storage.

### Engineering decisions
- Used UUIDs for externally visible job identifiers.
- Used JSONB parameters to support multiple workload types.
- Implemented database constraints to enforce data integrity.
- Used conditional status updates to prevent duplicate job claims.
- Maintained short database transactions to avoid holding
  connections during expensive image-processing operations.
- Used a connection pool to reuse database connections.
- Automatically recorded status transitions using triggers.

### Key takeaways
- Database indexes introduce tradeoffs between read performance,
  write performance, and storage consumption.
- Query selectivity influences execution plan selection.
- MVCC enables concurrent readers and writers.
- Database transactions alone cannot recover abandoned jobs.
- Persistent job history enables future monitoring, analytics,
  retries, and performance optimization.

## Day 05 — Asynchronous APIs and Bounded Concurrency

### Objective
Transform TaskFlow into an asynchronous job processing application
supporting concurrent execution, persistent results, and job monitoring.

### What I built
- RESTful job submission and retrieval endpoints
- Job listing with configurable result limits
- Job event history
- Persistent local file storage
- Background execution using goroutines
- Bounded concurrency using buffered channels
- HTTP 503 backpressure when processing capacity is exhausted
- Independent result downloads

### Concepts learned
- Synchronous vs. asynchronous execution
- Goroutines and the Go runtime scheduler
- WaitGroups and buffered channels
- Blocking vs. nonblocking semaphore acquisition
- HTTP request context lifetimes
- Resource ownership and cleanup
- Throughput vs. latency
- Process-local vs. distributed synchronization

### Performance experiments

Hardware: Apple M4 Pro
Workload: 5184x3456 JPEG resized to 800x533

| Metric | Result |
|---|---:|
| Average synchronous response latency | 705.06 ms |
| Average asynchronous acknowledgment latency | 11.57 ms |
| Client-facing response latency reduction | 98.36% |
| Sequential processing throughput | 1.46 jobs/sec |
| Concurrent batch throughput | 4.33 jobs/sec |
| Estimated processing speedup | 2.96x |

Measurements represent preliminary local experiments with
three individual timing samples per endpoint and one concurrent
batch. Asynchronous acknowledgment excludes background completion.

### Concurrent request experiment
- Submitted ten concurrent HTTP requests.
- Accepted four requests and rejected six with HTTP 503.
- Verified overlapping execution through PostgreSQL timestamps.
- Verified processing capacity became available after completion.

### Engineering decisions
- Limited concurrent background processing to four jobs per instance.
- Acquired semaphore slots before launching processing goroutines.
- Separated background execution from HTTP request cancellation.
- Returned HTTP 202 with independently accessible status and result URLs.
- Stored processing results using job UUIDs.
- Preserved synchronous processing for performance comparisons.

### Current limitations
- Background workers share the API process.
- Excess jobs are rejected when processing capacity is exhausted.
- Local files require retention and cleanup policies.
- Input storage paths are not yet persisted in PostgreSQL.
- Abandoned jobs require recovery mechanisms.
- Processing concurrency limits apply independently to each instance.

### Key takeaways
- Asynchronous execution reduces client waiting time.
- Concurrent processing can improve throughput while increasing
  individual operation latency.
- Bounded concurrency prevents uncontrolled processing workloads.
- Distributed synchronization requires coordination across processes.
- Durable message queues will enable deferred processing during
  periods of high demand.

## Day 6 — Multi-Workload Processing

### What I learned

- Go interfaces use implicit implementation.
- Polymorphism allows workers to execute different workloads
  through a common interface.
- The Strategy pattern separates processing algorithms from
  worker orchestration.
- Streaming allows large datasets to be processed incrementally.
- Buffered I/O reduces system call overhead.
- Context cancellation allows long-running operations to stop.
- Reusing memory reduces allocation and garbage collection overhead.
- JSONB supports different workload parameters within one schema.

### Performance results

Benchmark filtering 1,000,000 CSV records on Apple M4 Pro.

| Metric | Before | After |
|---|---:|---:|
| Processing time | 149.47 ms | 137.45 ms |
| Throughput | 189.21 MB/s | 205.79 MB/s |
| Allocated memory | 87.37 MiB | 26.33 MiB |
| Allocations | 2,000,023 | 1,000,022 |

Enabling csv.Reader.ReuseRecord reduced cumulative allocated
memory by 69.9% and allocation count by 50%.

### Architectural limitations

- Workers currently run inside the API process.
- Jobs can become stranded if the server crashes.
- Local storage limits horizontal scalability.
- Workload-specific request validation remains in the API.
- API and database packages still need automated tests.

## Day 7 — PDF Processing and External Processes

### What I learned

- Goroutines share an address space within a Go process,
  while external processes have separate address spaces.
- Go's os/exec package enables external process management.
- CommandContext supports process cancellation and timeouts.
- Exit codes communicate execution outcomes.
- Nested contexts propagate cancellation and deadlines.
- errors.Is checks error values while errors.As checks error types.
- Integration tests verify interactions between components.
- Generated test fixtures improve reproducibility.
- Shared worker pools can create resource contention.
- Separating APIs and workers enables independent scaling.

### Implementation

- Added PDF page extraction through QPDF.
- Implemented a 30-second processing timeout.
- Added output validation and warning handling.
- Implemented six automated PDF tests.
- Extended the asynchronous API to support three workloads.
- Verified overlapping image and PDF execution.
- Verified asynchronous failure handling and persistence.

### Performance observations

- Image resizing: 501.77 ms.
- PDF extraction: 38.91 ms.
- Processor statement coverage: 72.7%.

### Current limitations

- Workers share the API process.
- No durable job queue.
- No automatic retries or crash recovery.
- Local filesystem storage limits horizontal scaling.
- All workloads compete for four processing slots.

# Day 8 — Redis and Distributed Message Queues

## Objective

Learn how message queues decouple job submission from
execution and implement reusable Redis Streams infrastructure.

## What I built

- Added Redis to Docker Compose with persistent storage.
- Configured append-only file persistence.
- Established Redis connectivity using go-redis.
- Implemented connection pooling and environment configuration.
- Created a reusable queue package.
- Implemented consumer group initialization.
- Implemented message publishing, consumption,
  acknowledgment and recovery.
- Created an automated Redis integration test.

## What I learned

### Redis

Redis is an in-memory data store supporting caching,
message queues and other data structures.

TTL controls how long stored data remains available.
Timeouts control how long an operation is permitted to run.

Connection pooling reduces unnecessary TCP connection
establishment overhead.

### Producer-consumer architecture

The API acts as a producer by submitting jobs.
Workers act as consumers by retrieving and executing jobs.

A queue allows incoming work to wait when workers are busy
and enables independent scaling of producers and consumers.

### Redis Streams

- XADD publishes messages.
- XREADGROUP distributes messages among consumers.
- XACK acknowledges handled messages.
- XPENDING inspects unacknowledged messages.
- XAUTOCLAIM transfers ownership of idle pending messages.

Redis retains stream entries after acknowledgment until
they are deleted or trimmed.

### Fault tolerance

Delivery and acknowledgment are separate operations.

If a worker crashes before acknowledgment, another worker
can reclaim its message.

Reclaiming a message does not terminate the original worker,
which introduces the possibility of duplicate execution.

At-least-once delivery requires careful handling of duplicate
messages and idempotent processing.

### Operating systems connections

Blocking reads reduce busy waiting and unnecessary CPU usage.

Atomic Redis operations prevent lost updates when multiple
clients modify shared values.

Docker port mapping allows applications running on the host
to communicate with containerized services.

## Testing results

- Successfully published and consumed Redis messages.
- Simulated worker failure by withholding acknowledgment.
- Successfully reassigned abandoned messages.
- Verified zero remaining pending messages.
- Queue statement coverage reached 69.7%.
- Processor statement coverage remained at 72.7%.
- Existing tests passed with the Go race detector enabled.

## Current limitations

- The API still launches background goroutines directly.
- The Redis queue has not yet been integrated into the API.
- Workers are not independent processes.
- PostgreSQL does not yet persist input file locations.
- Automatic retry and recovery policies remain unimplemented.
- Redis caching has been explored but not integrated.

## Next steps

Separate the API and workers into independent executables,
connect them through Redis Streams and verify that queued
jobs can be processed independently of the API lifecycle.

# Day 9 — Independent Workers and Horizontal Scaling

## Objective

Decouple the HTTP API from workload execution using Redis
Streams and independent Go worker processes.

## What I built

- Added a PostgreSQL migration to persist input file locations.
- Implemented atomic job claiming using UPDATE ... RETURNING.
- Refactored the asynchronous API into a Redis producer.
- Removed asynchronous processing from the API process.
- Created an independent worker executable.
- Implemented unique consumer identities.
- Implemented graceful shutdown using operating system signals.
- Integrated Redis acknowledgments with PostgreSQL job updates.
- Created a reusable Python load-testing script.
- Benchmarked horizontal scaling across multiple worker processes.

## Architecture

The API validates requests, saves input files, creates PostgreSQL
job records and publishes job IDs to Redis Streams.

Independent workers consume messages, atomically claim jobs,
retrieve workload parameters, execute processors and persist
the final outcome before acknowledging Redis messages.

## What I learned

### Process isolation

Independent processes have separate virtual address spaces.
They communicate through external services and serialized data.

### Atomic job claiming

Combining conditional UPDATE and RETURNING operations prevents
multiple workers from successfully claiming the same pending job.

### Producer-consumer architecture

Separating submission from execution allows jobs to remain
queued while workers are unavailable.

Workers can continue processing independently of the API.

### Horizontal and vertical scaling

Horizontal scaling increases the number of processing instances.

Vertical scaling increases resources available to individual
instances.

### Latency and throughput

Latency measures how long individual operations take.
Throughput measures how much work a system completes per
unit of time.

Increasing concurrency can improve aggregate throughput while
increasing individual processing latency.

### Resource saturation

Horizontal scaling experiences diminishing returns because
workers compete for CPU cores, memory bandwidth, storage
and other shared resources.

### Dual-write problem

PostgreSQL job creation and Redis publication are independent
operations. A failure between them can leave a job stranded.

## Performance benchmarks

Hardware: Apple M4 Pro, 24 GB RAM
Workload: 12 JPEG resizing jobs per configuration
Input dimensions: 5184 x 3456
Output dimensions: 800 x 533

| Workers | Time | Jobs/sec | Speedup | Efficiency |
|---|---:|---:|---:|---:|
| 1 | 5.696s | 2.11 | 1.00x | 100% |
| 2 | 3.012s | 3.98 | 1.89x | 94.56% |
| 4 | 1.804s | 6.65 | 3.16x | 78.94% |

Results:

- 36 of 36 jobs completed successfully.
- 215.7% throughput improvement from one to four workers.
- 68.3% reduction in batch completion time.
- Zero remaining unacknowledged messages.
- Zero consumer group lag.

Measurements represent one local batch per configuration
and include submission and status polling overhead.

## Failure isolation experiment

Successfully submitted an image processing job, terminated
the API and launched an independent worker approximately
16 minutes later.

The worker retrieved the preserved Redis message, processed
the image in approximately 494 ms and acknowledged the message
while the API remained offline.

## Current limitations

- No automatic processing retries.
- No application-level recovery of stranded processing jobs.
- PostgreSQL and Redis dual-write consistency risks.
- Local filesystem storage limits multi-machine deployment.
- No automatic worker scaling.
- No dedicated monitoring infrastructure.

## Next steps

Implement retries, worker failure recovery, processing leases,
idempotency protections and dead-letter handling.

## Day 10 — December 29, 2026

### Objective

Improve the reliability of Taskflow by introducing worker
failure recovery, retry scheduling, and dead-letter handling.

### Implementation

- Introduced PostgreSQL worker leases and ownership tracking.
- Implemented atomic reclamation of expired jobs.
- Added attempt-based fencing to prevent stale workers
  from modifying job state.
- Introduced attempt-specific output file paths.
- Implemented exponential backoff with randomized jitter.
- Classified transient and permanent processing errors.
- Built a concurrent retry dispatcher using PostgreSQL
  transactions and FOR UPDATE SKIP LOCKED.
- Integrated Redis XAUTOCLAIM for abandoned messages.
- Implemented a PostgreSQL-backed dead-letter queue.
- Added graceful coordination of worker and dispatcher shutdown.

### Concepts learned

#### Worker leases

A lease grants a worker temporary ownership of a job.
If the worker crashes, another worker can reclaim the job
after the lease expires.

#### Fencing

Worker identifiers and attempt numbers prevent outdated
workers from completing jobs after ownership has changed.

#### Exponential backoff and jitter

Increasing delays between retry attempts reduces pressure
on unavailable dependencies. Randomized jitter prevents
multiple workers from retrying simultaneously.

#### At-least-once delivery

Redis messages may be delivered multiple times.
Workers must account for duplicate deliveries and avoid
repeating finalized jobs.

#### Dead-letter queues

Unrecoverable messages and exhausted jobs are preserved
for investigation without consuming additional processing
resources indefinitely.

### Experiments

#### Worker crash recovery

Simulated an abandoned image processing job by manually
assigning a Redis message and PostgreSQL lease to an
unavailable worker.

A replacement worker automatically recovered the message
and successfully completed the job.

| Metric | Result |
|---|---|
| Execution attempts | 2 |
| Recovery processing time | 826 ms |
| Output dimensions | 800 × 533 |
| Remaining pending messages | 0 |

#### Retry exhaustion

Simulated a worker failure after three execution attempts.

The job transitioned to failed, generated one dead-letter
entry, and was acknowledged without another execution.

#### Duplicate delivery

Republished an exhausted job to Redis.

The job remained failed with three attempts and exactly
one dead-letter entry.

#### Malformed messages

Submitted three malformed Redis messages containing
missing, invalid, and empty job identifiers.

All three were recorded in the dead-letter queue and
acknowledged successfully.

### Automated testing

| Package | Statement coverage |
|---|---|
| Processor | 72.7% |
| Queue | 69.7% |
| Retry | 95.0% |

Formatting, static analysis, race detection, and compilation
completed successfully.

### Remaining limitations

- PostgreSQL and Redis writes are not atomic across systems.
- Local file storage limits deployment across multiple machines.
- Long-running workloads may require lease renewal.
- Worker and database integration tests need automation.

### Reflection

Today I learned how distributed systems recover from
partial failures and why reliable execution requires
coordination between multiple components.

One of the most important lessons was that a worker can
crash at any point during execution, including after
successfully processing a job but before acknowledging
its message.

I also learned how database transactions, idempotency,
leases, and retry policies work together to maintain
consistent application state.

## Day 11 — December 30, 2026

### Objective

Reduce unnecessary PostgreSQL queries by implementing
application-level caching and evaluating its effect on
performance and reliability.

### Implementation

- Created a dedicated internal/cache package.
- Reused the existing Redis connection pool.
- Implemented cache-aside retrieval.
- Added configurable cache expiration.
- Implemented cache invalidation.
- Restricted caching to terminal job states.
- Added independent cache operation timeouts.
- Integrated PostgreSQL fallback on cache failures.
- Added X-Cache response headers.
- Developed a reusable HTTP benchmarking script.

### Concepts learned

#### Temporal locality

Recently accessed information is likely to be accessed
again in the near future. Caching takes advantage of
this behavior to avoid repeated work.

#### Cache-aside architecture

The application checks Redis before querying PostgreSQL.
On a cache miss, it retrieves the authoritative data and
populates the cache when appropriate.

#### Cache invalidation

Cached information can become stale when the underlying
database changes. Taskflow reduces this risk by caching
terminal states and enforcing expiration.

#### Graceful degradation

Optional infrastructure failures should have a limited
impact on application availability. Taskflow continues
serving job lookups through PostgreSQL during Redis outages.

#### Tail latency

P95 and P99 measurements reveal performance characteristics
that average response times can conceal.

### Integration testing

Implemented tests for:

- Cache hits and misses
- Terminal status caching
- Active status exclusion
- Explicit invalidation
- Automatic expiration
- Corrupted JSON
- Context cancellation
- Test data cleanup

Cache package statement coverage reached 87.5%.

### Performance experiments

Conducted three sequential benchmarks of 2,000 measured
requests per implementation using persistent HTTP connections.

| Metric | PostgreSQL | Redis |
|---|---:|---:|
| Average latency | 0.443 ms | 0.440 ms |
| Average run P50 | 0.407 ms | 0.401 ms |
| Average run P95 | 0.679 ms | 0.617 ms |
| Average run P99 | 1.320 ms | 1.307 ms |
| Average throughput | 2,281 req/s | 2,271 req/s |

### Database workload experiment

Executed 5,000 repeated requests against a cached job.

All 5,000 requests succeeded and were served from Redis.

PostgreSQL table statistics remained unchanged.

- Additional sequential scans: 0
- Additional index scans: 0
- Cache hit ratio: 100%
- Throughput: 2,353 requests per second

The measured Redis memory usage for the sample cached
job was 404 bytes.

### Failure simulation

Stopped the Redis container while the API remained running.

The API successfully retrieved job information from
PostgreSQL and returned HTTP 200 with X-Cache: BYPASS.

After restarting Redis, the API automatically resumed
serving cached responses without requiring a restart.

### Findings

Redis produced minimal overall latency improvement in
the local benchmark because the database contained only
71 jobs and PostgreSQL already held the relevant pages
in shared memory.

The most significant benefit was eliminating repeated
database lookups for cached information.

### Remaining limitations

- Active job polling still requires PostgreSQL queries.
- Benchmarks focused on a single frequently accessed job.
- Redis currently handles both queuing and caching.
- API startup still requires Redis availability.
- Concurrent production workloads remain untested.

### Reflection

Today I learned that an optimization can improve system
scalability without significantly improving individual
request latency.

I also learned the importance of benchmarking before
and after architectural changes instead of assuming
that introducing a faster data store will automatically
improve application performance.

The most valuable result was demonstrating that Taskflow
could serve thousands of repeated requests without
additional observed database scans while maintaining
job lookup availability during a Redis outage.