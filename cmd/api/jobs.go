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

func (s *Server) getJobHandler(w http.ResponseWriter, r *http.Request) {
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

		log.Printf("Get job: %v", err)

		http.Error(w, "Failed to retrieve job",
			http.StatusInternalServerError)
		return
	}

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
