package database

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

func CreateJob(
	ctx context.Context,
	pool *pgxpool.Pool,
	jobType string,
	parameters map[string]any,
	inputPath *string,
) (string, error) {

	data, err := json.Marshal(parameters)
	if err != nil {
		return "", fmt.Errorf("marshal parameters: %w", err)
	}

	query := `
        INSERT INTO jobs (
            type,
            parameters,
            input_path
        )
        VALUES ($1, $2::jsonb, $3)
        RETURNING id::text
    `

	var id string

	err = pool.QueryRow(
		ctx,
		query,
		jobType,
		data,
		inputPath,
	).Scan(&id)

	if err != nil {
		return "", fmt.Errorf("create job: %w", err)
	}

	return id, nil
}

func MarkJobProcessing(
	ctx context.Context,
	pool *pgxpool.Pool,
	id string,
) error {

	query := `
        UPDATE jobs
        SET status = 'processing',
            started_at = NOW(),
            attempts = attempts + 1
        WHERE id = $1::uuid
          AND status = 'pending'
    `

	result, err := pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("start job: %w", err)
	}

	if result.RowsAffected() != 1 {
		return fmt.Errorf("job unavailable for processing")
	}

	return nil
}

func MarkJobCompleted(
	ctx context.Context,
	pool *pgxpool.Pool,
	id string,
) error {

	query := `
        UPDATE jobs
        SET status = 'completed',
            completed_at = NOW()
        WHERE id = $1::uuid
          AND status = 'processing'
    `

	result, err := pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("complete job: %w", err)
	}

	if result.RowsAffected() != 1 {
		return fmt.Errorf("job unavailable for completion")
	}

	return nil
}

func MarkJobFailed(
	ctx context.Context,
	pool *pgxpool.Pool,
	id string,
	message string,
) error {

	query := `
        UPDATE jobs
        SET status = 'failed',
            completed_at = NOW(),
            error_message = $2
        WHERE id = $1::uuid
          AND status = 'processing'
    `

	result, err := pool.Exec(ctx, query, id, message)
	if err != nil {
		return fmt.Errorf("fail job: %w", err)
	}

	if result.RowsAffected() != 1 {
		return fmt.Errorf("job unavailable for failure update")
	}

	return nil
}

func GetJobByID(
	ctx context.Context,
	pool *pgxpool.Pool,
	id string,
) (Job, error) {

	query := `
        SELECT
            id::text,
            type,
            status,
            parameters,
            attempts,
            created_at,
            started_at,
            completed_at,
            error_message
        FROM jobs
        WHERE id = $1::uuid
    `

	var job Job

	err := pool.QueryRow(ctx, query, id).Scan(
		&job.ID,
		&job.Type,
		&job.Status,
		&job.Parameters,
		&job.Attempts,
		&job.CreatedAt,
		&job.StartedAt,
		&job.CompletedAt,
		&job.ErrorMessage,
	)

	if err != nil {
		return Job{}, fmt.Errorf("get job: %w", err)
	}

	return job, nil
}

func GetJobs(
	ctx context.Context,
	pool *pgxpool.Pool,
	limit int,
) ([]Job, error) {

	query := `
        SELECT
            id::text,
            type,
            status,
            parameters,
            attempts,
            created_at,
            started_at,
            completed_at,
            error_message
        FROM jobs
        ORDER BY created_at DESC, id DESC
        LIMIT $1
    `

	rows, err := pool.Query(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("query jobs: %w", err)
	}

	defer rows.Close()

	jobs := make([]Job, 0)

	for rows.Next() {
		var job Job

		err := rows.Scan(
			&job.ID,
			&job.Type,
			&job.Status,
			&job.Parameters,
			&job.Attempts,
			&job.CreatedAt,
			&job.StartedAt,
			&job.CompletedAt,
			&job.ErrorMessage,
		)

		if err != nil {
			return nil, fmt.Errorf("scan job: %w", err)
		}

		jobs = append(jobs, job)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate jobs: %w", err)
	}

	return jobs, nil
}

func GetJobEvents(
	ctx context.Context,
	pool *pgxpool.Pool,
	jobID string,
) ([]JobEvent, error) {

	query := `
		SELECT
			id,
			job_id::text,
			status,
			created_at
		FROM job_events
		WHERE job_id = $1::uuid
		ORDER BY id ASC
	`

	rows, err := pool.Query(ctx, query, jobID)
	if err != nil {
		return nil, fmt.Errorf("query jobs: %w", err)
	}

	defer rows.Close()

	jobEvents := make([]JobEvent, 0)

	for rows.Next() {
		var jobEvent JobEvent

		err := rows.Scan(
			&jobEvent.ID,
			&jobEvent.JobID,
			&jobEvent.Status,
			&jobEvent.CreatedAt,
		)

		if err != nil {
			return nil, fmt.Errorf("scan job: %w", err)
		}

		jobEvents = append(jobEvents, jobEvent)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate jobs: %w", err)
	}

	return jobEvents, nil
}
