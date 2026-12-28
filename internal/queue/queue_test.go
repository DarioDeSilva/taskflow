package queue

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"
)

func TestQueueLifecycle(t *testing.T) {
	if os.Getenv("REDIS_ADDR") == "" {
		t.Skip("REDIS_ADDR not configured")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		15*time.Second,
	)
	defer cancel()

	client, err := Connect(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	q := New(client)

	q.Stream = fmt.Sprintf(
		"taskflow:test:%d",
		time.Now().UnixNano(),
	)

	defer client.Del(context.Background(), q.Stream)

	// Create consumer group
	if err := q.CreateGroup(ctx); err != nil {
		t.Fatal(err)
	}

	// Verify idempotency
	if err := q.CreateGroup(ctx); err != nil {
		t.Fatal(err)
	}

	// Publish job
	messageID, err := q.Enqueue(ctx, "job-123")
	if err != nil {
		t.Fatal(err)
	}

	t.Log("Enqueued:", messageID)

	// Worker 1 receives job
	message, err := q.Dequeue(ctx, "worker-1")
	if err != nil {
		t.Fatal(err)
	}

	if message == nil {
		t.Fatal("expected a message")
	}

	if message.ID != messageID {
		t.Fatal("unexpected message ID")
	}

	if message.Values["job_id"] != "job-123" {
		t.Fatal("unexpected job ID")
	}

	t.Log("Worker 1 received:", message.Values)

	// Simulate worker failure
	time.Sleep(200 * time.Millisecond)

	// Worker 2 recovers abandoned job
	recovered, _, err := q.Recover(
		ctx,
		"worker-2",
		100*time.Millisecond,
		"0-0",
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(recovered) != 1 {
		t.Fatalf("expected 1 recovered job, got %d",
			len(recovered))
	}

	if recovered[0].ID != messageID {
		t.Fatal("recovered wrong message")
	}

	t.Log("Worker 2 recovered:", recovered[0].ID)

	// Acknowledge recovered job
	if err := q.Acknowledge(ctx, messageID); err != nil {
		t.Fatal(err)
	}

	// Verify no pending messages remain
	pending, err := client.XPending(
		ctx,
		q.Stream,
		q.Group,
	).Result()

	if err != nil {
		t.Fatal(err)
	}

	if pending.Count != 0 {
		t.Fatalf("expected 0 pending, got %d",
			pending.Count)
	}

	t.Log("All messages acknowledged successfully")
}
