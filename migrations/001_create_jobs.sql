BEGIN;

CREATE TABLE jobs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    type TEXT NOT NULL,

    status TEXT NOT NULL DEFAULT 'pending'
        CHECK (status IN (
            'pending',
            'processing',
            'completed',
            'failed'
        )),

    parameters JSONB NOT NULL DEFAULT '{}',

    attempts INTEGER NOT NULL DEFAULT 0
        CHECK (attempts >= 0),

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    started_at TIMESTAMPTZ,

    completed_at TIMESTAMPTZ,

    error_message TEXT
);

CREATE TABLE job_events (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    job_id UUID NOT NULL REFERENCES jobs(id)
        ON DELETE CASCADE,

    status TEXT NOT NULL
        CHECK (status IN (
            'pending',
            'processing',
            'completed',
            'failed'
        )),

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_jobs_status_created_at
    ON jobs(status, created_at);

CREATE INDEX idx_job_events_job_id
    ON job_events(job_id);

COMMIT;