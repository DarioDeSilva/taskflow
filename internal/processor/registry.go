package processor

import "fmt"

var registry = map[string]Processor{
	"image_resize": ImageProcessor{},
	"csv_filter":   CSVProcessor{},
	"pdf_extract":  PDFProcessor{},
}

func GetProcessor(jobType string) (Processor, error) {
	p, exists := registry[jobType]

	if !exists {
		return nil, fmt.Errorf(
			"unsupported job type: %s",
			jobType,
		)
	}

	return p, nil
}
