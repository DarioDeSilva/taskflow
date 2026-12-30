package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/dariodesilva/taskflow/internal/database"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func (s *Server) getJobHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	// Validate the job ID
	id := r.PathValue("id")

	var uuid pgtype.UUID

	if err := uuid.Scan(id); err != nil {
		http.Error(w, "Invalid job ID",
			http.StatusBadRequest)
		return
	}

	id = uuid.String()

	// Overall request timeout
	ctx, cancel := context.WithTimeout(
		r.Context(),
		5*time.Second,
	)
	defer cancel()

	// Attempt cache lookup
	cacheCtx, cacheCancel := context.WithTimeout(
		ctx,
		50*time.Millisecond,
	)

	cachedJob, found, cacheErr := s.Cache.GetJob(
		cacheCtx,
		id,
	)

	cacheCancel()

	if cacheErr != nil {
		log.Printf("Cache lookup error: %v", cacheErr)
	}

	// Cache hit
	if cacheErr == nil && found &&
		cachedJob.ID == id &&
		(cachedJob.Status == "completed" ||
			cachedJob.Status == "failed") {

		w.Header().Set("X-Cache", "HIT")
		w.Header().Set("Content-Type", "application/json")

		if err := json.NewEncoder(w).Encode(cachedJob); err != nil {
			log.Printf("Encode cached job: %v", err)
		}

		return
	}

	// Fall back to PostgreSQL
	job, err := database.GetJobByID(ctx, s.DB, id)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "Job not found",
				http.StatusNotFound)
			return
		}

		log.Printf("Get job: %v", err)

		http.Error(w, "Failed to retrieve job",
			http.StatusInternalServerError)
		return
	}

	if cacheErr != nil {
		w.Header().Set("X-Cache", "BYPASS")
	} else {
		w.Header().Set("X-Cache", "MISS")
	}

	// Populate cache when appropriate
	if cacheErr == nil &&
		(job.Status == "completed" || job.Status == "failed") {

		setCtx, setCancel := context.WithTimeout(
			ctx,
			50*time.Millisecond,
		)

		err := s.Cache.SetJob(setCtx, job)

		setCancel()

		if err != nil {
			log.Printf("Cache write error: %v", err)
		}
	}

	// Return database result
	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(job); err != nil {
		log.Printf("Encode job: %v", err)
	}
}

func (s *Server) getJobsHandler(w http.ResponseWriter, r *http.Request) {
	limit := 20

	if value := r.URL.Query().Get("limit"); value != "" {
		parsed, err := strconv.Atoi(value)

		if err != nil || parsed < 1 || parsed > 100 {
			http.Error(w, "Limit must be between 1 and 100",
				http.StatusBadRequest)
			return
		}

		limit = parsed
	}

	ctx, cancel := context.WithTimeout(
		r.Context(),
		5*time.Second,
	)
	defer cancel()

	jobs, err := database.GetJobs(ctx, s.DB, limit)
	if err != nil {
		log.Printf("Get jobs: %v", err)
		http.Error(w, "Failed to retrieve jobs",
			http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(jobs); err != nil {
		log.Printf("Encode jobs: %v", err)
	}
}

func (s *Server) getJobEventsHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var uuid pgtype.UUID

	if err := uuid.Scan(id); err != nil {
		http.Error(w, "Invalid job ID", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(
		r.Context(),
		5*time.Second,
	)
	defer cancel()

	// Verify the job exists
	_, err := database.GetJobByID(ctx, s.DB, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "Job not found", http.StatusNotFound)
			return
		}

		log.Printf("Get job: %v", err)
		http.Error(w, "Failed to retrieve job",
			http.StatusInternalServerError)
		return
	}

	// Retrieve job events
	events, err := database.GetJobEvents(ctx, s.DB, id)
	if err != nil {
		log.Printf("Get job events: %v", err)
		http.Error(w, "Failed to retrieve job events",
			http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(events); err != nil {
		log.Printf("Encode job events: %v", err)
	}
}
