package database

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrLeaseLost = errors.New("job lease lost")

type WorkerJob struct {
	ID          string
	Type        string
	InputPath   string
	Parameters  json.RawMessage
	WorkerID    string
	Attempts    int
	MaxAttempts int
}

func ClaimJob(
	ctx context.Context,
	pool *pgxpool.Pool,
	id string,
	workerID string,
) (WorkerJob, error) {

	query := `
		UPDATE jobs
		SET
			status = 'processing',
			worker_id = $2,
			lease_expires_at = clock_timestamp()
				+ INTERVAL '3 minutes',
			started_at = clock_timestamp(),
			attempts = attempts + 1,
			next_retry_at = NULL,
			error_message = NULL
		WHERE id = $1::uuid
		  AND input_path IS NOT NULL
		  AND input_path <> ''
		  AND attempts < max_attempts
		  AND (
			(
				status = 'pending'
				AND (
					next_retry_at IS NULL
					OR next_retry_at <= clock_timestamp()
				)
			)
			OR (
				status = 'processing'
				AND lease_expires_at <= clock_timestamp()
			)
		  )
		RETURNING
			id::text,
			type,
			input_path,
			parameters,
			worker_id,
			attempts,
			max_attempts
	`

	var job WorkerJob

	err := pool.QueryRow(ctx, query, id, workerID).Scan(
		&job.ID,
		&job.Type,
		&job.InputPath,
		&job.Parameters,
		&job.WorkerID,
		&job.Attempts,
		&job.MaxAttempts,
	)

	if err != nil {
		return WorkerJob{}, fmt.Errorf("claim job: %w", err)
	}

	return job, nil
}

func CompleteJob(
	ctx context.Context,
	pool *pgxpool.Pool,
	job WorkerJob,
) error {

	query := `
		UPDATE jobs
		SET
			status = 'completed',
			completed_at = clock_timestamp(),
			worker_id = NULL,
			lease_expires_at = NULL,
			next_retry_at = NULL,
			error_message = NULL
		WHERE id = $1::uuid
		  AND status = 'processing'
		  AND worker_id = $2
		  AND attempts = $3
		  AND lease_expires_at > clock_timestamp()
	`

	result, err := pool.Exec(
		ctx,
		query,
		job.ID,
		job.WorkerID,
		job.Attempts,
	)

	if err != nil {
		return fmt.Errorf("complete job: %w", err)
	}

	if result.RowsAffected() != 1 {
		return ErrLeaseLost
	}

	return nil
}

func FailJob(
	ctx context.Context,
	pool *pgxpool.Pool,
	job WorkerJob,
	message string,
) error {

	query := `
		UPDATE jobs
		SET
			status = 'failed',
			completed_at = clock_timestamp(),
			error_message = $4,
			worker_id = NULL,
			lease_expires_at = NULL,
			next_retry_at = NULL
		WHERE id = $1::uuid
		  AND status = 'processing'
		  AND worker_id = $2
		  AND attempts = $3
		  AND lease_expires_at > clock_timestamp()
	`

	result, err := pool.Exec(
		ctx,
		query,
		job.ID,
		job.WorkerID,
		job.Attempts,
		message,
	)

	if err != nil {
		return fmt.Errorf("fail job: %w", err)
	}

	if result.RowsAffected() != 1 {
		return ErrLeaseLost
	}

	return nil
}

func ScheduleRetry(
	ctx context.Context,
	pool *pgxpool.Pool,
	job WorkerJob,
	message string,
	delaySeconds int,
) error {

	if delaySeconds < 0 {
		return errors.New("retry delay cannot be negative")
	}

	query := `
		UPDATE jobs
		SET
			status = 'pending',
			worker_id = NULL,
			lease_expires_at = NULL,
			next_retry_at = clock_timestamp()
				+ ($5::int * INTERVAL '1 second'),
			error_message = $4
		WHERE id = $1::uuid
		  AND status = 'processing'
		  AND worker_id = $2
		  AND attempts = $3
		  AND attempts < max_attempts
		  AND lease_expires_at > clock_timestamp()
	`

	result, err := pool.Exec(
		ctx,
		query,
		job.ID,
		job.WorkerID,
		job.Attempts,
		message,
		delaySeconds,
	)

	if err != nil {
		return fmt.Errorf("schedule retry: %w", err)
	}

	if result.RowsAffected() != 1 {
		return ErrLeaseLost
	}

	return nil
}

func FinalizeExhaustedJob(
	ctx context.Context,
	pool *pgxpool.Pool,
	jobID string,
) (bool, error) {

	query := `
		UPDATE jobs
		SET
			status = 'failed',
			completed_at = clock_timestamp(),
			error_message = 'Maximum attempts exhausted after worker failure',
			worker_id = NULL,
			lease_expires_at = NULL,
			next_retry_at = NULL
		WHERE id = $1::uuid
		  AND status = 'processing'
		  AND attempts >= max_attempts
		  AND lease_expires_at <= clock_timestamp()
	`

	result, err := pool.Exec(ctx, query, jobID)

	if err != nil {
		return false, fmt.Errorf(
			"finalize exhausted job: %w",
			err,
		)
	}

	return result.RowsAffected() == 1, nil
}
