package database

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type WorkerJob struct {
	ID         string
	Type       string
	InputPath  string
	Parameters json.RawMessage
}

func ClaimJob(
	ctx context.Context,
	pool *pgxpool.Pool,
	id string,
) (WorkerJob, error) {
	query := `
        UPDATE jobs
        SET
            status = 'processing',
            started_at = NOW(),
            attempts = attempts + 1
        WHERE id = $1::uuid
          AND status = 'pending'
          AND input_path IS NOT NULL
        RETURNING
            id::text,
            type,
            input_path,
            parameters
    `

	var job WorkerJob

	err := pool.QueryRow(ctx, query, id).Scan(
		&job.ID,
		&job.Type,
		&job.InputPath,
		&job.Parameters,
	)

	if err != nil {
		return WorkerJob{}, fmt.Errorf("claim job: %w", err)
	}

	return job, nil
}
