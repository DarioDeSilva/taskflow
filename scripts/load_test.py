import concurrent.futures
import json
import subprocess
import sys
import time
import urllib.request

BASE_URL = "http://127.0.0.1:8080"
NUM_JOBS = int(sys.argv[1]) if len(sys.argv) > 1 else 12


def submit_job(i):
    result = subprocess.run(
        [
            "curl", "-fsS",
            "--max-time", "30",
            f"{BASE_URL}/jobs",
            "-F", "type=image_resize",
            "-F", "file=@input.jpg",
            "-F", "width=800",
        ],
        capture_output=True,
        text=True,
        check=True,
    )

    response = json.loads(result.stdout)

    print(f"Submitted job {i}: {response['id']}")

    return response["id"]


def get_status(job_id):
    with urllib.request.urlopen(
        f"{BASE_URL}/jobs/{job_id}",
        timeout=10,
    ) as response:
        return json.load(response)["status"]


start = time.perf_counter()

with concurrent.futures.ThreadPoolExecutor(
    max_workers=12
) as executor:
    jobs = list(executor.map(submit_job, range(1, NUM_JOBS + 1)))

submission_time = time.perf_counter() - start

print(f"\nSubmission time: {submission_time:.3f}s")

remaining = set(jobs)
completed = 0
failed = 0

while remaining:
    if time.perf_counter() - start > 120:
        raise TimeoutError(f"Unfinished jobs: {remaining}")

    for job_id in list(remaining):
        status = get_status(job_id)

        if status == "completed":
            completed += 1
            remaining.remove(job_id)

        elif status == "failed":
            failed += 1
            remaining.remove(job_id)

    if remaining:
        time.sleep(0.1)

elapsed = time.perf_counter() - start

print("\n----- RESULTS -----")
print(f"Submitted:       {NUM_JOBS}")
print(f"Completed:       {completed}")
print(f"Failed:          {failed}")
print(f"Total time:      {elapsed:.3f}s")
print(f"Throughput:      {completed / elapsed:.2f} jobs/sec")
print(f"Success rate:    {completed / NUM_JOBS * 100:.1f}%")