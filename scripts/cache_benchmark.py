import http.client
import math
import statistics
import sys
import time
from collections import Counter

HOST = "127.0.0.1"
PORT = 8080
WARMUP = 50


def percentile(values, p):
    ordered = sorted(values)
    index = math.ceil(len(ordered) * p) - 1
    return ordered[index]


def benchmark(job_id, requests):
    connection = http.client.HTTPConnection(
        HOST,
        PORT,
        timeout=5,
    )

    path = f"/jobs/{job_id}"

    latencies = []
    cache_statuses = Counter()
    failures = 0

    try:
        print("Warming up...")

        for _ in range(WARMUP):
            connection.request("GET", path)
            response = connection.getresponse()
            response.read()

            if response.status != 200:
                raise RuntimeError(
                    f"Warmup failed: HTTP {response.status}"
                )

        print(f"Running {requests} requests...")

        start = time.perf_counter()

        for _ in range(requests):
            request_start = time.perf_counter()

            connection.request("GET", path)
            response = connection.getresponse()
            response.read()

            elapsed = (
                time.perf_counter() - request_start
            ) * 1000

            if response.status != 200:
                failures += 1
                continue

            latencies.append(elapsed)

            cache_status = response.getheader(
                "X-Cache",
                "NONE",
            )

            cache_statuses[cache_status] += 1

        total_time = time.perf_counter() - start

    finally:
        connection.close()

    if not latencies:
        print("No successful requests")
        return

    print("\n----- BENCHMARK RESULTS -----")
    print(f"Requests:      {requests}")
    print(f"Successful:    {len(latencies)}")
    print(f"Failed:        {failures}")
    print(f"Total time:    {total_time:.3f} s")
    print(f"Throughput:    {len(latencies) / total_time:.2f} req/s")

    print("\n----- LATENCY -----")
    print(f"Average:       {statistics.mean(latencies):.3f} ms")
    print(f"Minimum:       {min(latencies):.3f} ms")
    print(f"P50:           {percentile(latencies, 0.50):.3f} ms")
    print(f"P95:           {percentile(latencies, 0.95):.3f} ms")
    print(f"P99:           {percentile(latencies, 0.99):.3f} ms")
    print(f"Maximum:       {max(latencies):.3f} ms")

    print("\n----- CACHE -----")

    for status, count in cache_statuses.items():
        print(f"{status}: {count}")

    hit_ratio = (
        cache_statuses["HIT"] / len(latencies)
    ) * 100

    print(f"Cache hit ratio: {hit_ratio:.2f}%")


if __name__ == "__main__":
    if len(sys.argv) != 3:
        print(
            "Usage: python3 scripts/cache_benchmark.py "
            "<job_id> <requests>"
        )
        sys.exit(1)

    benchmark(sys.argv[1], int(sys.argv[2]))