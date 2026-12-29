BEGIN;

ALTER TABLE jobs
ADD COLUMN worker_id TEXT,
ADD COLUMN lease_expires_at TIMESTAMPTZ,
ADD COLUMN max_attempts INTEGER NOT NULL DEFAULT 3,
ADD COLUMN next_retry_at TIMESTAMPTZ;

ALTER TABLE jobs
ADD CONSTRAINT jobs_max_attempts_check
CHECK (max_attempts > 0);

ALTER TABLE jobs
ADD CONSTRAINT jobs_lease_pair_check
CHECK (
    (worker_id IS NULL) =
    (lease_expires_at IS NULL)
);

CREATE INDEX idx_jobs_expired_leases
ON jobs (lease_expires_at)
WHERE status = 'processing'
AND lease_expires_at IS NOT NULL;

CREATE INDEX idx_jobs_pending_retries
ON jobs (next_retry_at)
WHERE status = 'pending'
AND next_retry_at IS NOT NULL;

COMMIT;