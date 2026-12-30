package cache

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/dariodesilva/taskflow/internal/database"
	"github.com/redis/go-redis/v9"
)

func setupTestCache(
	t *testing.T,
	ttl time.Duration,
) (*Cache, string) {
	t.Helper()

	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		t.Skip("REDIS_ADDR not configured")
	}

	client := redis.NewClient(&redis.Options{
		Addr:                  addr,
		ContextTimeoutEnabled: true,
	})

	t.Cleanup(func() {
		client.Close()
	})

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		t.Fatalf("connect to Redis: %v", err)
	}

	c := New(client, ttl)

	id := fmt.Sprintf(
		"test-%s-%d",
		t.Name(),
		time.Now().UnixNano(),
	)

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(
			context.Background(),
			2*time.Second,
		)
		defer cancel()

		if err := client.Del(ctx, jobKey(id)).Err(); err != nil {
			t.Errorf("clean up cache key: %v", err)
		}
	})

	return c, id
}

func TestCacheMiss(t *testing.T) {
	c, id := setupTestCache(t, time.Minute)

	_, found, err := c.GetJob(context.Background(), id)

	if err != nil {
		t.Fatal(err)
	}

	if found {
		t.Fatal("expected cache miss")
	}
}

func TestCacheHit(t *testing.T) {
	c, id := setupTestCache(t, time.Minute)
	ctx := context.Background()

	job := database.Job{
		ID:       id,
		Type:     "image_resize",
		Status:   "completed",
		Attempts: 2,
	}

	if err := c.SetJob(ctx, job); err != nil {
		t.Fatal(err)
	}

	got, found, err := c.GetJob(ctx, id)

	if err != nil {
		t.Fatal(err)
	}

	if !found {
		t.Fatal("expected cache hit")
	}

	if got.ID != job.ID ||
		got.Type != job.Type ||
		got.Status != job.Status ||
		got.Attempts != job.Attempts {

		t.Errorf("expected %+v, got %+v", job, got)
	}
}

func TestCacheStatusPolicy(t *testing.T) {
	tests := []struct {
		status string
		cached bool
	}{
		{"completed", true},
		{"failed", true},
		{"pending", false},
		{"processing", false},
	}

	for _, tt := range tests {
		t.Run(tt.status, func(t *testing.T) {
			c, id := setupTestCache(t, time.Minute)
			ctx := context.Background()

			job := database.Job{
				ID:     id,
				Status: tt.status,
			}

			if err := c.SetJob(ctx, job); err != nil {
				t.Fatal(err)
			}

			_, found, err := c.GetJob(ctx, id)

			if err != nil {
				t.Fatal(err)
			}

			if found != tt.cached {
				t.Errorf(
					"status %s: expected cached=%v, got %v",
					tt.status,
					tt.cached,
					found,
				)
			}
		})
	}
}

func TestCacheInvalidation(t *testing.T) {
	c, id := setupTestCache(t, time.Minute)
	ctx := context.Background()

	job := database.Job{
		ID:     id,
		Status: "completed",
	}

	if err := c.SetJob(ctx, job); err != nil {
		t.Fatal(err)
	}

	_, found, err := c.GetJob(ctx, id)
	if err != nil || !found {
		t.Fatalf("expected cached job before invalidation: %v", err)
	}

	if err := c.InvalidateJob(ctx, id); err != nil {
		t.Fatal(err)
	}

	_, found, err = c.GetJob(ctx, id)

	if err != nil {
		t.Fatal(err)
	}

	if found {
		t.Fatal("job remained cached after invalidation")
	}
}

func TestCacheExpiration(t *testing.T) {
	c, id := setupTestCache(t, 500*time.Millisecond)
	ctx := context.Background()

	job := database.Job{
		ID:     id,
		Status: "completed",
	}

	if err := c.SetJob(ctx, job); err != nil {
		t.Fatal(err)
	}

	_, found, err := c.GetJob(ctx, id)

	if err != nil || !found {
		t.Fatalf("expected initial cache hit: %v", err)
	}

	time.Sleep(750 * time.Millisecond)

	_, found, err = c.GetJob(ctx, id)

	if err != nil {
		t.Fatal(err)
	}

	if found {
		t.Fatal("expected expired cache entry")
	}
}

func TestCacheCorruptedJSON(t *testing.T) {
	c, id := setupTestCache(t, time.Minute)
	ctx := context.Background()

	err := c.client.Set(
		ctx,
		jobKey(id),
		"invalid JSON",
		time.Minute,
	).Err()

	if err != nil {
		t.Fatal(err)
	}

	_, found, err := c.GetJob(ctx, id)

	if err == nil {
		t.Fatal("expected JSON decoding error")
	}

	if found {
		t.Fatal("corrupted entry should not be a cache hit")
	}
}

func TestCacheCancelledContext(t *testing.T) {
	c, id := setupTestCache(t, time.Minute)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, found, err := c.GetJob(ctx, id)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context cancellation, got %v", err)
	}

	if found {
		t.Fatal("cancelled request should not return a hit")
	}
}
