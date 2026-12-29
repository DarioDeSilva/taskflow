package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5"
)

func (w *Worker) DispatchRetry(
	ctx context.Context,
) (bool, error) {

	tx, err := w.DB.Begin(ctx)
	if err != nil {
		return false, fmt.Errorf("begin retry transaction: %w", err)
	}

	defer tx.Rollback(ctx)

	query := `
		SELECT id::text
		FROM jobs
		WHERE status = 'pending'
		  AND next_retry_at IS NOT NULL
		  AND next_retry_at <= NOW()
		  AND attempts < max_attempts
		  AND input_path IS NOT NULL
		ORDER BY next_retry_at, id
		LIMIT 1
		FOR UPDATE SKIP LOCKED
	`

	var jobID string

	err = tx.QueryRow(ctx, query).Scan(&jobID)

	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}

	if err != nil {
		return false, fmt.Errorf("find scheduled retry: %w", err)
	}

	messageID, err := w.Queue.Enqueue(ctx, jobID)

	if err != nil {
		return false, fmt.Errorf("enqueue retry: %w", err)
	}

	_, err = tx.Exec(
		ctx,
		`UPDATE jobs
		 SET next_retry_at = NULL
		 WHERE id = $1::uuid`,
		jobID,
	)

	if err != nil {
		return false, fmt.Errorf("clear retry schedule: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return false, fmt.Errorf("commit retry: %w", err)
	}

	log.Printf(
		"Dispatched retry for job %s, message %s",
		jobID,
		messageID,
	)

	return true, nil
}

func (w *Worker) RunRetryDispatcher(ctx context.Context) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	log.Printf("Retry dispatcher started for %s", w.Name)

	for {
		select {
		case <-ctx.Done():
			return

		case <-ticker.C:
			for i := 0; i < 10; i++ {
				dispatchCtx, cancel := context.WithTimeout(
					ctx,
					5*time.Second,
				)

				dispatched, err := w.DispatchRetry(dispatchCtx)

				cancel()

				if err != nil {
					if ctx.Err() != nil {
						return
					}

					log.Printf("Retry dispatcher error: %v", err)
					break
				}

				if !dispatched {
					break
				}
			}
		}
	}
}
