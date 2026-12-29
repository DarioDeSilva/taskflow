package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/dariodesilva/taskflow/internal/database"
	"github.com/dariodesilva/taskflow/internal/processor"
	"github.com/dariodesilva/taskflow/internal/storage"
	"github.com/jackc/pgx/v5"
)

func (w *Worker) ProcessJob(jobID string) error {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		2*time.Minute,
	)
	defer cancel()

	job, err := database.ClaimJob(ctx, w.DB, jobID)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			existing, lookupErr := database.GetJobByID(
				ctx,
				w.DB,
				jobID,
			)

			if lookupErr != nil {
				return fmt.Errorf(
					"retrieve existing job: %w",
					lookupErr,
				)
			}

			if existing.Status == "completed" ||
				existing.Status == "failed" {

				log.Printf(
					"Job %s already finalized",
					jobID,
				)

				return nil
			}

			return fmt.Errorf(
				"job %s unavailable for processing",
				jobID,
			)
		}

		return fmt.Errorf("claim job: %w", err)
	}

	log.Printf(
		"Processing job %s of type %s",
		job.ID,
		job.Type,
	)

	start := time.Now()

	p, err := processor.GetProcessor(job.Type)
	if err != nil {
		return w.recordFailure(job.ID, err)
	}

	output := storage.OutputPath(
		job.ID,
		p.Extension(),
	)

	processErr := p.Process(
		ctx,
		job.InputPath,
		output,
		job.Parameters,
	)

	if processErr != nil {
		os.Remove(output)

		return w.recordFailure(job.ID, processErr)
	}

	updateCtx, updateCancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer updateCancel()

	err = database.MarkJobCompleted(
		updateCtx,
		w.DB,
		job.ID,
	)

	if err != nil {
		return fmt.Errorf("complete job: %w", err)
	}

	log.Printf(
		"Completed job %s in %s",
		job.ID,
		time.Since(start),
	)

	return nil
}

func (w *Worker) recordFailure(
	jobID string,
	processErr error,
) error {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	err := database.MarkJobFailed(
		ctx,
		w.DB,
		jobID,
		processErr.Error(),
	)

	if err != nil {
		return fmt.Errorf("record failure: %w", err)
	}

	log.Printf(
		"Job %s failed: %v",
		jobID,
		processErr,
	)

	return nil
}
