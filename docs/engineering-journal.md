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