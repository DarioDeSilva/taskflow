package main

import (
	"context"
	"log"
	"time"

	"github.com/dariodesilva/taskflow/internal/database"
	"github.com/dariodesilva/taskflow/internal/processor"
	"github.com/dariodesilva/taskflow/internal/storage"
)

func (s *Server) processJob(
	jobID string,
	input string,
	width int,
) {
	defer func() {
		<-s.Semaphore
	}()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		2*time.Minute,
	)
	defer cancel()

	log.Printf("Starting job %s", jobID)

	err := database.MarkJobProcessing(ctx, s.DB, jobID)
	if err != nil {
		log.Printf("Start job %s: %v", jobID, err)
		return
	}

	output := storage.OutputPath(jobID)

	processErr := processor.ProcessImage(input, output, width)

	updateCtx, updateCancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer updateCancel()

	if processErr != nil {
		err = database.MarkJobFailed(
			updateCtx,
			s.DB,
			jobID,
			processErr.Error(),
		)

		if err != nil {
			log.Printf("Record failure %s: %v", jobID, err)
		}

		return
	}

	err = database.MarkJobCompleted(
		updateCtx,
		s.DB,
		jobID,
	)

	if err != nil {
		log.Printf("Complete job %s: %v", jobID, err)
		return
	}

	log.Printf("Completed job %s", jobID)
}
