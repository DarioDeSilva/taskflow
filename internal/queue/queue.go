package queue

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type Queue struct {
	Client *redis.Client
	Stream string
	Group  string
}

func New(client *redis.Client) *Queue {
	return &Queue{
		Client: client,
		Stream: "taskflow:jobs",
		Group:  "taskflow-workers",
	}
}

func (q *Queue) CreateGroup(ctx context.Context) error {
	err := q.Client.XGroupCreateMkStream(
		ctx,
		q.Stream,
		q.Group,
		"0",
	).Err()

	if err != nil && !redis.HasErrorPrefix(err, "BUSYGROUP") {
		return fmt.Errorf("create consumer group: %w", err)
	}

	return nil
}

func (q *Queue) Enqueue(
	ctx context.Context,
	jobID string,
) (string, error) {
	messageID, err := q.Client.XAdd(
		ctx,
		&redis.XAddArgs{
			Stream: q.Stream,
			Values: map[string]any{
				"job_id": jobID,
			},
		},
	).Result()

	if err != nil {
		return "", fmt.Errorf("enqueue job: %w", err)
	}

	return messageID, nil
}

func (q *Queue) Dequeue(
	ctx context.Context,
	consumer string,
) (*redis.XMessage, error) {
	streams, err := q.Client.XReadGroup(
		ctx,
		&redis.XReadGroupArgs{
			Group:    q.Group,
			Consumer: consumer,
			Streams:  []string{q.Stream, ">"},
			Count:    1,
			Block:    2 * time.Second,
		},
	).Result()

	if errors.Is(err, redis.Nil) {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("dequeue job: %w", err)
	}

	if len(streams) == 0 || len(streams[0].Messages) == 0 {
		return nil, nil
	}

	return &streams[0].Messages[0], nil
}

func (q *Queue) Acknowledge(
	ctx context.Context,
	messageID string,
) error {
	err := q.Client.XAck(
		ctx,
		q.Stream,
		q.Group,
		messageID,
	).Err()

	if err != nil {
		return fmt.Errorf("acknowledge job: %w", err)
	}

	return nil
}

func (q *Queue) Recover(
	ctx context.Context,
	consumer string,
	minIdle time.Duration,
	start string,
) ([]redis.XMessage, string, error) {
	messages, next, err := q.Client.XAutoClaim(
		ctx,
		&redis.XAutoClaimArgs{
			Stream:   q.Stream,
			Group:    q.Group,
			Consumer: consumer,
			MinIdle:  minIdle,
			Start:    start,
			Count:    10,
		},
	).Result()

	if err != nil {
		return nil, "", fmt.Errorf("recover jobs: %w", err)
	}

	return messages, next, nil
}
