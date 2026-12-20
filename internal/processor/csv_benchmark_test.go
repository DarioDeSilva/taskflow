package processor

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func BenchmarkFilterCSV(b *testing.B) {
	dir := b.TempDir()
	input := filepath.Join(dir, "input.csv")
	output := filepath.Join(dir, "output.csv")

	file, err := os.Create(input)
	if err != nil {
		b.Fatal(err)
	}

	writer := bufio.NewWriter(file)

	fmt.Fprintln(writer, "id,name,city,age")

	cities := []string{
		"Austin",
		"Dallas",
		"Houston",
		"Chicago",
	}

	for i := 0; i < 1_000_000; i++ {
		_, err := fmt.Fprintf(
			writer,
			"%d,User%d,%s,%d\n",
			i,
			i,
			cities[i%4],
			18+i%60,
		)

		if err != nil {
			b.Fatal(err)
		}
	}

	if err := writer.Flush(); err != nil {
		b.Fatal(err)
	}

	if err := file.Close(); err != nil {
		b.Fatal(err)
	}

	info, err := os.Stat(input)
	if err != nil {
		b.Fatal(err)
	}

	b.SetBytes(info.Size())
	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		err := FilterCSV(
			context.Background(),
			input,
			output,
			"city",
			"Austin",
		)

		if err != nil {
			b.Fatal(err)
		}
	}
}
