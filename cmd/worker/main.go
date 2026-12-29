package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/dariodesilva/taskflow/internal/database"
	"github.com/dariodesilva/taskflow/internal/queue"
	"github.com/dariodesilva/taskflow/internal/storage"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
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

	var wg sync.WaitGroup

	wg.Add(1)

	go func() {
		defer wg.Done()
		worker.RunRetryDispatcher(ctx)
	}()

	worker.Listen(ctx)

	stop()
	wg.Wait()

	log.Printf("Worker %s stopped", worker.Name)

	return nil
}

func (w *Worker) Listen(ctx context.Context) {
	recoveryTicker := time.NewTicker(10 * time.Second)
	defer recoveryTicker.Stop()

	cursor := "0-0"

	for {
		if ctx.Err() != nil {
			return
		}

		select {
		case <-recoveryTicker.C:
			messages, next, err := w.Queue.Recover(
				ctx,
				w.Name,
				4*time.Minute,
				cursor,
			)

			if err != nil {
				if ctx.Err() != nil {
					return
				}

				log.Printf("Recovery error: %v", err)
			} else {
				cursor = next

				if len(messages) > 0 {
					message := messages[0]

					log.Printf(
						"Worker %s recovered message %s",
						w.Name,
						message.ID,
					)

					w.HandleMessage(&message)
					continue
				}
			}

		default:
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

		w.HandleMessage(message)
	}
}

func (w *Worker) HandleMessage(message *redis.XMessage) {
	jobID, ok := message.Values["job_id"].(string)

	var uuid pgtype.UUID

	if !ok || jobID == "" || uuid.Scan(jobID) != nil {
		log.Printf("Invalid message: %s", message.ID)

		ctx, cancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)

		err := database.RecordDeadLetter(
			ctx,
			w.DB,
			message.ID,
			"Missing or invalid job ID",
		)

		cancel()

		if err != nil {
			log.Printf("Dead letter error: %v", err)
			return
		}

		w.acknowledgeMessage(message.ID)
		return
	}

	log.Printf(
		"Worker %s received job %s",
		w.Name,
		jobID,
	)

	err := w.ProcessJob(jobID)

	if err != nil {
		log.Printf(
			"Job %s handling error: %v",
			jobID,
			err,
		)
		return
	}

	w.acknowledgeMessage(message.ID)
}

func (w *Worker) acknowledgeMessage(messageID string) {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	err := w.Queue.Acknowledge(ctx, messageID)

	if err != nil {
		log.Printf("Acknowledge error: %v", err)
		return
	}

	log.Printf("Acknowledged message %s", messageID)
}
