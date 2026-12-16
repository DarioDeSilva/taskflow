package processor

import (
	"image"
	"image/jpeg"
	"os"
	"path/filepath"
	"testing"
)

func createTestImage(t testing.TB, path string, width, height int) {
	t.Helper()

	img := image.NewRGBA(image.Rect(0, 0, width, height))

	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}

	err = jpeg.Encode(file, img, nil)
	closeErr := file.Close()

	if err != nil {
		t.Fatal(err)
	}

	if closeErr != nil {
		t.Fatal(closeErr)
	}
}

func TestProcessImage(t *testing.T) {
	// Arrange
	dir := t.TempDir()
	input := filepath.Join(dir, "input.jpg")
	output := filepath.Join(dir, "output.jpg")

	createTestImage(t, input, 1920, 1080)

	// Act
	err := ProcessImage(input, output, 800)

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Open the output file
	file, err := os.Open(output)
	if err != nil {
		t.Fatal(err)
	}

	defer file.Close()

	// Decode the JPEG
	img, err := jpeg.Decode(file)
	if err != nil {
		t.Fatal(err)
	}

	// Verify its dimensions
	if img.Bounds().Dx() != 800 {
		t.Errorf("expected width 800, got %d", img.Bounds().Dx())
	}

	if img.Bounds().Dy() != 450 {
		t.Errorf("expected height 450, got %d", img.Bounds().Dy())
	}
}

func TestProcessImageMissingFile(t *testing.T) {
	// Arrange
	dir := t.TempDir()
	input := filepath.Join(dir, "input.jpg")
	output := filepath.Join(dir, "output.jpg")

	// Act
	err := ProcessImage(input, output, 800)

	// Assert
	if err == nil {
		t.Fatalf("expected error for missing file")
	}
}

func TestProcessImageInvalidWidth(t *testing.T) {
	// Arrange
	dir := t.TempDir()
	input := filepath.Join(dir, "input.jpg")
	output := filepath.Join(dir, "output.jpg")

	createTestImage(t, input, 1920, 1080)

	// Act
	err := ProcessImage(input, output, -100)

	// Assert
	if err == nil {
		t.Fatalf("expected error for negative target width")
	}
}

func TestProcessImageCorruptedFile(t *testing.T) {
	// Arrange
	dir := t.TempDir()
	input := filepath.Join(dir, "input.jpg")
	output := filepath.Join(dir, "output.jpg")

	err := os.WriteFile(input, []byte("not a valid JPEG"), 0644)
	if err != nil {
		t.Fatal(err)
	}

	// Act
	err = ProcessImage(input, output, 800)

	// Assert
	if err == nil {
		t.Fatalf("expected error for corrupted JPEG")
	}
}

func BenchmarkProcessImage(b *testing.B) {
	dir := b.TempDir()
	input := filepath.Join(dir, "input.jpg")
	output := filepath.Join(dir, "output.jpg")

	createTestImage(b, input, 1920, 1080)

	for b.Loop() {
		err := ProcessImage(input, output, 800)
		if err != nil {
			b.Fatal(err)
		}
	}
}
