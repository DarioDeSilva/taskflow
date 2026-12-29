package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/dariodesilva/taskflow/internal/database"
	"github.com/dariodesilva/taskflow/internal/queue"
	"github.com/dariodesilva/taskflow/internal/storage"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

type Worker struct {
	DB    *pgxpool.Pool
	Queue *queue.Queue
	Name  string
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env loaded, using system environment")
	}

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	startupCtx, cancel := context.WithTimeout(
		ctx,
		10*time.Second,
	)
	defer cancel()

	pool, err := database.Connect(startupCtx)
	if err != nil {
		return fmt.Errorf("connect to PostgreSQL: %w", err)
	}
	defer pool.Close()

	log.Println("Connected to PostgreSQL")

	redisClient, err := queue.Connect(startupCtx)
	if err != nil {
		return fmt.Errorf("connect to Redis: %w", err)
	}
	defer redisClient.Close()

	log.Println("Connected to Redis")

	jobQueue := queue.New(redisClient)

	if err := jobQueue.CreateGroup(startupCtx); err != nil {
		return err
	}

	if err := storage.Init(); err != nil {
		return fmt.Errorf("initialize storage: %w", err)
	}

	hostname, err := os.Hostname()
	if err != nil {
		return err
	}

	worker := &Worker{
		DB:    pool,
		Queue: jobQueue,
		Name:  fmt.Sprintf("%s-%d", hostname, os.Getpid()),
	}

	log.Printf("Worker %s started", worker.Name)

	worker.Listen(ctx)

	log.Printf("Worker %s stopped", worker.Name)

	return nil
}

func (w *Worker) Listen(ctx context.Context) {
	for {
		if ctx.Err() != nil {
			return
		}

		message, err := w.Queue.Dequeue(ctx, w.Name)

		if err != nil {
			if ctx.Err() != nil {
				return
			}

			log.Printf("Dequeue error: %v", err)
			time.Sleep(time.Second)
			continue
		}

		if message == nil {
			continue
		}

		jobID, ok := message.Values["job_id"].(string)

		if !ok || jobID == "" {
			log.Printf("Invalid message: %s", message.ID)
			continue
		}

		log.Printf(
			"Worker %s received job %s",
			w.Name,
			jobID,
		)

		err = w.ProcessJob(jobID)

		if err != nil {
			log.Printf("Job %s handling error: %v", jobID, err)
			continue
		}

		ackCtx, cancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)

		err = w.Queue.Acknowledge(
			ackCtx,
			message.ID,
		)
		cancel()

		if err != nil {
			log.Printf("Acknowledge error: %v", err)
			continue
		}

		log.Printf("Acknowledged message %s", message.ID)
	}
}
