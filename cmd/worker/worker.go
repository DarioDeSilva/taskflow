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
	"github.com/dariodesilva/taskflow/internal/retry"
	"github.com/dariodesilva/taskflow/internal/storage"
	"github.com/jackc/pgx/v5"
)

func (w *Worker) ProcessJob(jobID string) error {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		2*time.Minute,
	)
	defer cancel()

	job, err := database.ClaimJob(
		ctx,
		w.DB,
		jobID,
		w.Name,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			exhausted, finalizeErr := database.FinalizeExhaustedJob(
				ctx,
				w.DB,
				jobID,
			)

			if finalizeErr != nil {
				return finalizeErr
			}

			if exhausted {
				log.Printf(
					"Job %s exhausted all attempts",
					jobID,
				)

				return nil
			}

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
		return w.recordFailure(job, err)
	}

	output := storage.AttemptOutputPath(
		job.ID,
		job.Attempts,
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

		return w.recordFailure(job, processErr)
	}

	updateCtx, updateCancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer updateCancel()

	err = database.CompleteJob(
		updateCtx,
		w.DB,
		job,
	)

	if err != nil {
		if errors.Is(err, database.ErrLeaseLost) {
			log.Printf(
				"Lease lost for job %s attempt %d",
				job.ID,
				job.Attempts,
			)
		}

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
	job database.WorkerJob,
	processErr error,
) error {

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	if retry.IsRetryable(processErr) &&
		job.Attempts < job.MaxAttempts {

		delay := retry.Delay(job.Attempts)

		err := database.ScheduleRetry(
			ctx,
			w.DB,
			job,
			processErr.Error(),
			delay,
		)

		if err != nil {
			return fmt.Errorf("schedule retry: %w", err)
		}

		log.Printf(
			"Job %s failed on attempt %d/%d. Retrying in %d seconds: %v",
			job.ID,
			job.Attempts,
			job.MaxAttempts,
			delay,
			processErr,
		)

		return nil
	}

	err := database.FailJob(
		ctx,
		w.DB,
		job,
		processErr.Error(),
	)

	if err != nil {
		return fmt.Errorf("record failure: %w", err)
	}

	log.Printf(
		"Job %s permanently failed after %d attempt(s): %v",
		job.ID,
		job.Attempts,
		processErr,
	)

	return nil
}
