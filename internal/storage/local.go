package storage

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func Init() error {
	if err := os.MkdirAll("data/inputs", 0755); err != nil {
		return err
	}

	return os.MkdirAll("data/outputs", 0755)
}

func SaveInput(file io.Reader) (string, error) {
	dst, err := os.CreateTemp("data/inputs", "job-*")
	if err != nil {
		return "", fmt.Errorf("create input: %w", err)
	}

	path := dst.Name()

	_, copyErr := io.Copy(dst, file)
	closeErr := dst.Close()

	if copyErr != nil {
		os.Remove(path)
		return "", fmt.Errorf("save input: %w", copyErr)
	}

	if closeErr != nil {
		os.Remove(path)
		return "", fmt.Errorf("close input: %w", closeErr)
	}

	return path, nil
}

func OutputPath(jobID string, extension string) string {
	return filepath.Join("data", "outputs", jobID+extension)
}

func AttemptOutputPath(
	jobID string,
	attempt int,
	extension string,
) string {
	if attempt == 1 {
		return OutputPath(jobID, extension)
	}

	filename := fmt.Sprintf(
		"%s-%d%s",
		jobID,
		attempt,
		extension,
	)

	return filepath.Join("data", "outputs", filename)
}
