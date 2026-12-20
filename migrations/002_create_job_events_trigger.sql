BEGIN;

CREATE FUNCTION record_job_event()
RETURNS TRIGGER AS $$
BEGIN
    IF TG_OP = 'INSERT' OR OLD.status IS DISTINCT FROM NEW.status THEN
        INSERT INTO job_events (job_id, status)
        VALUES (NEW.id, NEW.status);

    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER job_status_trigger
AFTER INSERT OR UPDATE OF status ON jobs
FOR EACH ROW
EXECUTE FUNCTION record_job_event();

COMMIT;
