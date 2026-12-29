BEGIN;

CREATE TABLE dead_letters (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    job_id UUID UNIQUE REFERENCES jobs(id),

    message_id TEXT UNIQUE,

    reason TEXT NOT NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CHECK (job_id IS NOT NULL OR message_id IS NOT NULL)
);

CREATE INDEX idx_dead_letters_created_at
ON dead_letters(created_at DESC);

CREATE FUNCTION record_dead_letter()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.status = 'failed'
       AND OLD.status IS DISTINCT FROM NEW.status
       AND NEW.attempts >= NEW.max_attempts
       AND NEW.input_path IS NOT NULL
    THEN
        INSERT INTO dead_letters (
            job_id,
            reason
        )
        VALUES (
            NEW.id,
            COALESCE(NEW.error_message, 'Maximum attempts exhausted')
        )
        ON CONFLICT (job_id) DO NOTHING;
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER job_dead_letter_trigger
AFTER UPDATE OF status ON jobs
FOR EACH ROW
EXECUTE FUNCTION record_dead_letter();

COMMIT;