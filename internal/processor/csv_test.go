package processor

import (
	"context"
	"encoding/csv"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func createTestCSV(t testing.TB, path string, data string) {
	t.Helper()

	if err := os.WriteFile(path, []byte(data), 0644); err != nil {
		t.Fatal(err)
	}
}

func readTestCSV(t testing.TB, path string) [][]string {
	t.Helper()

	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	records, err := csv.NewReader(file).ReadAll()
	if err != nil {
		t.Fatal(err)
	}

	return records
}

func TestFilterCSV(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "input.csv")
	output := filepath.Join(dir, "output.csv")

	data := `name,city,age
Dario,Austin,20
John,Dallas,22
Sarah,Austin,21
Alex,Houston,23
`

	createTestCSV(t, input, data)

	err := FilterCSV(context.Background(), input, output, "city", "Austin")
	if err != nil {
		t.Fatal(err)
	}

	records := readTestCSV(t, output)

	expected := [][]string{
		{"name", "city", "age"},
		{"Dario", "Austin", "20"},
		{"Sarah", "Austin", "21"},
	}

	if !reflect.DeepEqual(records, expected) {
		t.Errorf("expected %v, got %v", expected, records)
	}
}

func TestFilterCSVMissingColumn(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "input.csv")
	output := filepath.Join(dir, "output.csv")

	data := `name,city,age
Dario,Austin,20
`

	createTestCSV(t, input, data)

	err := FilterCSV(context.Background(), input, output, "salary", "100000")
	if err == nil {
		t.Fatal("expected error for missing column")
	}
}

func TestFilterCSVEmptyFile(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "input.csv")
	output := filepath.Join(dir, "output.csv")

	createTestCSV(t, input, "")

	err := FilterCSV(context.Background(), input, output, "city", "Austin")
	if err == nil {
		t.Fatal("expected error for empty CSV")
	}
}

func TestFilterCSVMalformed(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "input.csv")
	output := filepath.Join(dir, "output.csv")

	data := `name,city,age
Dario,Austin,20
John,Dallas
`

	createTestCSV(t, input, data)

	err := FilterCSV(context.Background(), input, output, "city", "Austin")
	if !errors.Is(err, csv.ErrFieldCount) {
		t.Fatalf("expected field count error, got %v", err)
	}
}

func TestFilterCSVNoMatches(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "input.csv")
	output := filepath.Join(dir, "output.csv")

	data := `name,city,age
Dario,Austin,20
John,Dallas,22
`

	createTestCSV(t, input, data)

	err := FilterCSV(context.Background(), input, output, "city", "Chicago")
	if err != nil {
		t.Fatal(err)
	}

	records := readTestCSV(t, output)

	expected := [][]string{
		{"name", "city", "age"},
	}

	if !reflect.DeepEqual(records, expected) {
		t.Errorf("expected %v, got %v", expected, records)
	}
}

func TestFilterCSVCancelled(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "input.csv")
	output := filepath.Join(dir, "output.csv")

	data := `name,city,age
Dario,Austin,20
`

	createTestCSV(t, input, data)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := FilterCSV(ctx, input, output, "city", "Austin")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
}
