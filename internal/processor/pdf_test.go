package processor

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func createTestPDF(t testing.TB, path string) {
	t.Helper()

	var buf bytes.Buffer

	buf.WriteString("%PDF-1.4\n")

	objects := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R 4 0 R 5 0 R 6 0 R 7 0 R] /Count 5 >>",
	}

	for i := 0; i < 5; i++ {
		objects = append(objects,
			"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Resources << >> >>",
		)
	}

	offsets := make([]int, len(objects))

	for i, obj := range objects {
		offsets[i] = buf.Len()

		fmt.Fprintf(&buf,
			"%d 0 obj\n%s\nendobj\n",
			i+1, obj,
		)
	}

	xref := buf.Len()

	fmt.Fprintf(&buf, "xref\n0 %d\n", len(objects)+1)
	buf.WriteString("0000000000 65535 f \n")

	for _, offset := range offsets {
		fmt.Fprintf(&buf, "%010d 00000 n \n", offset)
	}

	fmt.Fprintf(&buf,
		"trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n",
		len(objects)+1, xref,
	)

	if err := os.WriteFile(path, buf.Bytes(), 0644); err != nil {
		t.Fatal(err)
	}
}

func TestExtractPDF(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "input.pdf")
	output := filepath.Join(dir, "output.pdf")

	createTestPDF(t, input)

	err := ExtractPDF(
		context.Background(),
		input,
		output,
		2,
		4,
	)

	if err != nil {
		t.Fatal(err)
	}

	result, err := exec.Command(
		"qpdf",
		"--show-npages",
		output,
	).Output()

	if err != nil {
		t.Fatal(err)
	}

	if strings.TrimSpace(string(result)) != "3" {
		t.Errorf("expected 3 pages, got %s", result)
	}
}

func TestPDFInvalidRange(t *testing.T) {
	tests := []struct {
		name  string
		start int
		end   int
	}{
		{"zero start", 0, 3},
		{"negative start", -1, 3},
		{"reversed range", 5, 2},
		{"zero end", 1, 0},
	}

	p := PDFProcessor{}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			params, err := json.Marshal(PDFParameters{
				StartPage: tt.start,
				EndPage:   tt.end,
			})

			if err != nil {
				t.Fatal(err)
			}

			err = p.Process(
				context.Background(),
				"input.pdf",
				"output.pdf",
				params,
			)

			if err == nil {
				t.Fatal("expected invalid page range error")
			}

			if !strings.Contains(err.Error(), "page") {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestExtractPDFCorrupted(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "input.pdf")
	output := filepath.Join(dir, "output.pdf")

	err := os.WriteFile(
		input,
		[]byte("not a valid PDF"),
		0644,
	)

	if err != nil {
		t.Fatal(err)
	}

	err = ExtractPDF(
		context.Background(),
		input,
		output,
		1,
		2,
	)

	var exitErr *exec.ExitError

	if !errors.As(err, &exitErr) {
		t.Fatalf("expected QPDF execution error, got %v", err)
	}
}

func TestPDFCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	p := PDFProcessor{}

	err := p.Process(
		ctx,
		"input.pdf",
		"output.pdf",
		json.RawMessage(`{"start_page":1,"end_page":3}`),
	)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
}

func TestPDFInvalidJSON(t *testing.T) {
	p := PDFProcessor{}

	err := p.Process(
		context.Background(),
		"input.pdf",
		"output.pdf",
		json.RawMessage(`{invalid json}`),
	)

	var syntaxErr *json.SyntaxError

	if !errors.As(err, &syntaxErr) {
		t.Fatalf("expected JSON syntax error, got %v", err)
	}
}

func TestExtractPDFOutOfBounds(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "input.pdf")
	output := filepath.Join(dir, "output.pdf")

	createTestPDF(t, input)

	err := ExtractPDF(
		context.Background(),
		input,
		output,
		10,
		15,
	)

	var exitErr *exec.ExitError

	if !errors.As(err, &exitErr) {
		t.Fatalf("expected QPDF range error, got %v", err)
	}
}
