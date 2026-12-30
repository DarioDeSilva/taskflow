package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/dariodesilva/taskflow/internal/cache"
	"github.com/dariodesilva/taskflow/internal/database"
	"github.com/dariodesilva/taskflow/internal/processor"
	"github.com/dariodesilva/taskflow/internal/queue"
	"github.com/dariodesilva/taskflow/internal/storage"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

type Server struct {
	DB    *pgxpool.Pool
	Queue *queue.Queue
	Cache *cache.Cache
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

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	pool, err := database.Connect(ctx)
	if err != nil {
		return err
	}
	defer pool.Close()

	log.Println("Successfully connected to PostgreSQL")

	redisClient, err := queue.Connect(ctx)
	if err != nil {
		return fmt.Errorf("connect to Redis: %w", err)
	}
	defer redisClient.Close()

	log.Println("Successfully connected to Redis")

	jobQueue := queue.New(redisClient)

	if err := jobQueue.CreateGroup(ctx); err != nil {
		return fmt.Errorf("initialize consumer group: %w", err)
	}

	log.Println("Redis consumer group initialized")

	if err := storage.Init(); err != nil {
		return fmt.Errorf("initialize storage: %w", err)
	}

	jobCache := cache.New(
		redisClient,
		5*time.Minute,
	)

	server := &Server{
		DB:    pool,
		Queue: jobQueue,
		Cache: jobCache,
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", healthHandler)
	mux.HandleFunc("POST /resize", server.resizeHandler)

	mux.HandleFunc("POST /jobs", server.submitJobHandler)
	mux.HandleFunc("GET /jobs", server.getJobsHandler)
	mux.HandleFunc("GET /jobs/{id}", server.getJobHandler)
	mux.HandleFunc("GET /jobs/{id}/events", server.getJobEventsHandler)
	mux.HandleFunc("GET /jobs/{id}/result", server.getJobResultHandler)

	fmt.Println("Taskflow API running on http://127.0.0.1:8080")

	return http.ListenAndServe("127.0.0.1:8080", mux)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	response := map[string]string{
		"status":  "healthy",
		"service": "taskflow",
	}

	json.NewEncoder(w).Encode(response)
}

func (s *Server) resizeHandler(w http.ResponseWriter, r *http.Request) {
	const maxUploadSize = 20 << 20

	if r.ContentLength > maxUploadSize {
		http.Error(w, "Request exceeds 20 MiB",
			http.StatusRequestEntityTooLarge)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize)

	// Retrieve uploaded image
	file, _, err := r.FormFile("image")
	if err != nil {
		var maxBytesErr *http.MaxBytesError

		if errors.As(err, &maxBytesErr) {
			http.Error(w, "Request exceeds 20 MiB",
				http.StatusRequestEntityTooLarge)
			return
		}

		http.Error(w, "Missing or invalid image",
			http.StatusBadRequest)
		return
	}

	defer file.Close()

	// 3. Validate target width
	widthStr := r.FormValue("width")

	width, err := strconv.Atoi(widthStr)
	if err != nil || width <= 0 {
		http.Error(w, "Invalid width", http.StatusBadRequest)
		return
	}

	// 4. Create temporary directory
	dir, err := os.MkdirTemp("", "taskflow-*")
	if err != nil {
		http.Error(w, "Internal server error",
			http.StatusInternalServerError)
		return
	}

	defer os.RemoveAll(dir)

	// 5. Construct input and output paths
	input := filepath.Join(dir, "input.jpg")
	output := filepath.Join(dir, "output.jpg")

	// 6. Save uploaded image
	dst, err := os.Create(input)
	if err != nil {
		http.Error(w, "Failed to create file",
			http.StatusInternalServerError)
		return
	}

	_, err = io.Copy(dst, file)
	closeErr := dst.Close()

	if err != nil || closeErr != nil {
		http.Error(w, "Failed to save image",
			http.StatusInternalServerError)
		return
	}

	ctx := r.Context()

	parameters := map[string]any{
		"width":   width,
		"quality": 90,
	}

	jobID, err := database.CreateJob(ctx, s.DB, "image_resize", parameters, nil)
	if err != nil {
		log.Printf("Create job: %v", err)
		http.Error(w, "Failed to create job", http.StatusInternalServerError)
		return
	}

	w.Header().Set("X-Job-ID", jobID)

	err = database.MarkJobProcessing(ctx, s.DB, jobID)
	if err != nil {
		log.Printf("Start job: %v", err)
		http.Error(w, "Failed to start job",
			http.StatusInternalServerError)
		return
	}

	processErr := processor.ProcessImage(input, output, width)

	updateCtx, cancel := context.WithTimeout(
		context.WithoutCancel(ctx),
		5*time.Second,
	)
	defer cancel()

	if processErr != nil {
		dbErr := database.MarkJobFailed(
			updateCtx,
			s.DB,
			jobID,
			processErr.Error(),
		)

		if dbErr != nil {
			log.Printf("Record failed job: %v", dbErr)
			http.Error(w, "Failed to record job status",
				http.StatusInternalServerError)
			return
		}

		if errors.Is(processErr, processor.ErrInvalidJPEG) {
			http.Error(w, "Invalid JPEG", http.StatusBadRequest)
			return
		}

		http.Error(w, "Failed to process image",
			http.StatusInternalServerError)
		return
	}

	err = database.MarkJobCompleted(updateCtx, s.DB, jobID)
	if err != nil {
		log.Printf("Complete job: %v", err)
		http.Error(w, "Failed to complete job",
			http.StatusInternalServerError)
		return
	}

	// 9. Return processed JPEG
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Content-Disposition", `attachment; filename="resized.jpg"`)

	http.ServeFile(w, r, output)
}
