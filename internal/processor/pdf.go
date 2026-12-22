package processor

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os/exec"
	"time"
)

type PDFProcessor struct{}

type PDFParameters struct {
	StartPage int `json:"start_page"`
	EndPage   int `json:"end_page"`
}

var _ Processor = PDFProcessor{}

func (p PDFProcessor) Extension() string {
	return ".pdf"
}

func (p PDFProcessor) ContentType() string {
	return "application/pdf"
}

func (p PDFProcessor) Process(
	ctx context.Context,
	input string,
	output string,
	parameters json.RawMessage,
) error {
	// 1. Check context cancellation
	if err := ctx.Err(); err != nil {
		return err
	}

	// 2. Unmarshal JSON into PDFParameters
	var params PDFParameters

	if err := json.Unmarshal(parameters, &params); err != nil {
		return err
	}

	// 3. Validate StartPage >= 1
	if params.StartPage < 1 {
		return errors.New("invalid start page")
	}

	// 4. Validate EndPage >= StartPage
	if params.EndPage < params.StartPage {
		return errors.New("end page must be greater than or equal to start page")
	}

	// 5. Delegate to ExtractPDF
	return ExtractPDF(ctx, input, output, params.StartPage, params.EndPage)
}

func ExtractPDF(
	ctx context.Context,
	input string,
	output string,
	startPage int,
	endPage int,
) error {
	if startPage < 1 || endPage < startPage {
		return errors.New("invalid page range")
	}

	ctx, cancel := context.WithTimeout(
		ctx,
		30*time.Second,
	)
	defer cancel()

	pageRange := fmt.Sprintf("%d-%d", startPage, endPage)

	cmd := exec.CommandContext(
		ctx,
		"qpdf",
		"--warning-exit-0",
		input,
		"--pages",
		".",
		pageRange,
		"--",
		output,
	)

	result, err := cmd.CombinedOutput()

	if ctx.Err() != nil {
		return fmt.Errorf("PDF processing: %w", ctx.Err())
	}

	if err != nil {
		log.Printf("QPDF extraction: %s", result)
		return fmt.Errorf("PDF extraction failed: %w", err)
	}

	if len(result) > 0 {
		log.Printf("QPDF warnings: %s", result)
	}

	check := exec.CommandContext(
		ctx,
		"qpdf",
		"--check",
		output,
	)

	if err := check.Run(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		return fmt.Errorf("PDF validation failed: %w", err)
	}

	return nil
}
