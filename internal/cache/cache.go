package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/dariodesilva/taskflow/internal/database"
	"github.com/redis/go-redis/v9"
)

type Cache struct {
	client *redis.Client
	ttl    time.Duration
}

func New(client *redis.Client, ttl time.Duration) *Cache {
	return &Cache{
		client: client,
		ttl:    ttl,
	}
}

func jobKey(id string) string {
	return "taskflow:cache:job:" + id
}

func (c *Cache) GetJob(
	ctx context.Context,
	id string,
) (database.Job, bool, error) {

	data, err := c.client.Get(
		ctx,
		jobKey(id),
	).Bytes()

	if errors.Is(err, redis.Nil) {
		return database.Job{}, false, nil
	}

	if err != nil {
		return database.Job{}, false,
			fmt.Errorf("retrieve cached job: %w", err)
	}

	var job database.Job

	if err := json.Unmarshal(data, &job); err != nil {
		return database.Job{}, false,
			fmt.Errorf("decode cached job: %w", err)
	}

	return job, true, nil
}

func (c *Cache) SetJob(
	ctx context.Context,
	job database.Job,
) error {

	if job.Status != "completed" && job.Status != "failed" {
		return nil
	}

	data, err := json.Marshal(job)
	if err != nil {
		return fmt.Errorf("encode cached job: %w", err)
	}

	err = c.client.Set(
		ctx,
		jobKey(job.ID),
		data,
		c.ttl,
	).Err()

	if err != nil {
		return fmt.Errorf("store cached job: %w", err)
	}

	return nil
}

func (c *Cache) InvalidateJob(
	ctx context.Context,
	id string,
) error {

	err := c.client.Del(
		ctx,
		jobKey(id),
	).Err()

	if err != nil {
		return fmt.Errorf("invalidate cached job: %w", err)
	}

	return nil
}
