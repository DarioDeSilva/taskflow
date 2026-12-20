package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/dariodesilva/taskflow/internal/database"
	"github.com/dariodesilva/taskflow/internal/storage"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func (s *Server) submitJobHandler(w http.ResponseWriter, r *http.Request) {
	const maxUploadSize = 20 << 20

	if r.ContentLength > maxUploadSize {
		http.Error(w, "Request exceeds 20 MiB",
			http.StatusRequestEntityTooLarge)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize)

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

	width, err := strconv.Atoi(r.FormValue("width"))
	if err != nil || width <= 0 || width > 8192 {
		http.Error(w, "Width must be between 1 and 8192",
			http.StatusBadRequest)
		return
	}

	// Attempt to acquire a processing slot
	select {
	case s.Semaphore <- struct{}{}:
		// Successfully acquired a slot
	default:
		w.Header().Set("Retry-After", "2")
		http.Error(w, "All workers are busy",
			http.StatusServiceUnavailable)
		return
	}

	// Persist the uploaded image
	input, err := storage.SaveInput(file)
	if err != nil {
		<-s.Semaphore

		log.Printf("Save input: %v", err)
		http.Error(w, "Failed to save image",
			http.StatusInternalServerError)
		return
	}

	parameters := map[string]any{
		"width":   width,
		"quality": 90,
	}

	ctx, cancel := context.WithTimeout(
		r.Context(),
		5*time.Second,
	)
	defer cancel()

	jobID, err := database.CreateJob(
		ctx,
		s.DB,
		"image_resize",
		parameters,
	)

	if err != nil {
		<-s.Semaphore
		os.Remove(input)

		log.Printf("Create job: %v", err)
		http.Error(w, "Failed to create job",
			http.StatusInternalServerError)
		return
	}

	// Launch background worker
	go s.processJob(jobID, input, width)

	// Immediately acknowledge the accepted job
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Location", "/jobs/"+jobID)
	w.WriteHeader(http.StatusAccepted)

	response := map[string]string{
		"id":         jobID,
		"status":     "pending",
		"message":    "Job accepted for processing",
		"status_url": "/jobs/" + jobID,
		"result_url": "/jobs/" + jobID + "/result",
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Encode job response: %v", err)
	}
}

func (s *Server) getJobResultHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var uuid pgtype.UUID

	if err := uuid.Scan(id); err != nil {
		http.Error(w, "Invalid job ID",
			http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(
		r.Context(),
		5*time.Second,
	)
	defer cancel()

	job, err := database.GetJobByID(ctx, s.DB, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "Job not found",
				http.StatusNotFound)
			return
		}

		log.Printf("Get job result: %v", err)
		http.Error(w, "Failed to retrieve job",
			http.StatusInternalServerError)
		return
	}

	switch job.Status {
	case "pending", "processing":
		http.Error(w, "Job is still processing",
			http.StatusConflict)
		return

	case "failed":
		http.Error(w, "Job failed",
			http.StatusConflict)
		return

	case "completed":
		// Continue to download

	default:
		http.Error(w, "Unknown job status",
			http.StatusInternalServerError)
		return
	}

	output := storage.OutputPath(job.ID)

	if _, err := os.Stat(output); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			http.Error(w, "Result unavailable",
				http.StatusNotFound)
			return
		}

		http.Error(w, "Failed to access result",
			http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set(
		"Content-Disposition",
		`attachment; filename="resized.jpg"`,
	)

	http.ServeFile(w, r, output)
}
