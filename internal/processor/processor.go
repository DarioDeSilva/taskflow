package processor

import (
	"context"
	"encoding/json"
)

type Processor interface {
	Process(
		ctx context.Context,
		input string,
		output string,
		parameters json.RawMessage,
	) error

	Extension() string

	ContentType() string
}
