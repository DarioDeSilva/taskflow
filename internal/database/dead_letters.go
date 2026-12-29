package database

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

func RecordDeadLetter(
	ctx context.Context,
	pool *pgxpool.Pool,
	messageID string,
	reason string,
) error {

	query := `
        INSERT INTO dead_letters (
            message_id,
            reason
        )
        VALUES ($1, $2)
        ON CONFLICT (message_id) DO NOTHING
    `

	_, err := pool.Exec(
		ctx,
		query,
		messageID,
		reason,
	)

	if err != nil {
		return fmt.Errorf("record dead letter: %w", err)
	}

	return nil
}
