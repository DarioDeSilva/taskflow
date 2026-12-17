package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/dariodesilva/taskflow/internal/processor"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", healthHandler)
	mux.HandleFunc("POST /resize", resizeHandler)

	fmt.Println("Taskflow API running on http://127.0.0.1:8080")

	err := http.ListenAndServe("127.0.0.1:8080", mux)
	if err != nil {
		log.Fatal(err)
	}
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	response := map[string]string{
		"status":  "healthy",
		"service": "taskflow",
	}

	json.NewEncoder(w).Encode(response)
}

func resizeHandler(w http.ResponseWriter, r *http.Request) {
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

	err = processor.ProcessImage(input, output, width)
	if err != nil {
		if errors.Is(err, processor.ErrInvalidJPEG) {
			http.Error(w, "Invalid JPEG", http.StatusBadRequest)
			return
		}

		http.Error(w, "Failed to process image",
			http.StatusInternalServerError)
		return
	}

	// 9. Return processed JPEG
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Content-Disposition", `attachment; filename="resized.jpg"`)

	http.ServeFile(w, r, output)
}
