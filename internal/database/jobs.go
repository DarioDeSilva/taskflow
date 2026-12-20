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
) (string, error) {

	data, err := json.Marshal(parameters)
	if err != nil {
		return "", fmt.Errorf("marshal parameters: %w", err)
	}

	query := `
		INSERT INTO jobs (type, parameters)
		VALUES ($1, $2::jsonb)
		RETURNING id::text
	`

	var id string

	err = pool.QueryRow(ctx, query, jobType, data).Scan(&id)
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
