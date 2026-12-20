package processor

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
)

type CSVProcessor struct{}

type CSVParameters struct {
	Column string `json:"column"`
	Value  string `json:"value"`
}

var _ Processor = CSVProcessor{}

func (p CSVProcessor) Extension() string {
	return ".csv"
}

func (p CSVProcessor) ContentType() string {
	return "text/csv"
}

func (p CSVProcessor) Process(
	ctx context.Context,
	input string,
	output string,
	parameters json.RawMessage,
) error {
	// 1. Check whether the context was cancelled
	if err := ctx.Err(); err != nil {
		return err
	}

	// 2. Unmarshal parameters into CSVParameters
	var params CSVParameters

	if err := json.Unmarshal(parameters, &params); err != nil {
		return err
	}

	// 3. Reject an empty column name
	if params.Column == "" {
		return errors.New("empty column name")
	}

	// 4. Delegate to FilterCSV
	return FilterCSV(ctx, input, output, params.Column, params.Value)
}

func FilterCSV(
	ctx context.Context,
	input string,
	output string,
	column string,
	value string,
) (err error) {
	// 1. Open input file
	file, err := os.Open(input)
	if err != nil {
		return err
	}

	// 2. Defer closing input file
	defer file.Close()

	// 3. Create CSV reader
	reader := csv.NewReader(file)

	// 4. Read header record
	header, err := reader.Read()

	// 5. Handle empty file and reading errors
	if err == io.EOF {
		return errors.New("CSV file is empty")
	}

	if err != nil {
		return fmt.Errorf("read CSV header: %w", err)
	}

	// 6. Find the index of the requested column
	columnIndex := -1

	for i, name := range header {
		if name == column {
			columnIndex = i
			break
		}
	}

	// 7. Return an error if column doesn't exist
	if columnIndex == -1 {
		return errors.New("column does not exist")
	}

	// 8. Create output file
	out, err := os.Create(output)
	if err != nil {
		return err
	}

	defer func() {
		if closeErr := out.Close(); err == nil {
			err = closeErr
		}
	}()

	// 9. Create CSV writer
	writer := csv.NewWriter(out)

	// 10. Write header to output
	if err := writer.Write(header); err != nil {
		return err
	}

	reader.ReuseRecord = true

	// 11. Loop through remaining records
	//     a. Check context cancellation
	//     b. Read one record
	//     c. Handle EOF
	//     d. Handle reading errors
	//     e. Write record if column matches value

	for {
		if err := ctx.Err(); err != nil {
			return err
		}

		record, err := reader.Read()

		if err == io.EOF {
			break
		}

		if err != nil {
			return err
		}

		if record[columnIndex] == value {
			if err := writer.Write(record); err != nil {
				return err
			}
		}
	}

	// 12. Flush writer
	writer.Flush()

	// 13. Check writer errors
	if err := writer.Error(); err != nil {
		return err
	}

	// 14. Close output file and return any close error
	return nil
}
