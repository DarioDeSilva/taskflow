package retry

import (
	"context"
	"errors"
	"fmt"
	"syscall"
	"testing"
)

func TestDelay(t *testing.T) {
	tests := []struct {
		attempt int
		minimum int
		maximum int
	}{
		{1, 2, 3},
		{2, 4, 6},
		{3, 8, 12},
		{4, 16, 24},
		{5, 32, 48},
		{6, 60, 60},
		{100, 60, 60},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("attempt_%d", tt.attempt),
			func(t *testing.T) {
				for i := 0; i < 1000; i++ {
					delay := Delay(tt.attempt)

					if delay < tt.minimum ||
						delay > tt.maximum {
						t.Fatalf(
							"expected %d-%d, got %d",
							tt.minimum,
							tt.maximum,
							delay,
						)
					}
				}
			})
	}
}

func TestIsRetryable(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{
			"nil error",
			nil,
			false,
		},
		{
			"invalid input",
			errors.New("invalid JPEG"),
			false,
		},
		{
			"cancelled",
			context.Canceled,
			false,
		},
		{
			"deadline exceeded",
			context.DeadlineExceeded,
			true,
		},
		{
			"connection reset",
			syscall.ECONNRESET,
			true,
		},
		{
			"connection refused",
			syscall.ECONNREFUSED,
			true,
		},
		{
			"timeout",
			syscall.ETIMEDOUT,
			true,
		},
		{
			"temporary resource error",
			syscall.EAGAIN,
			true,
		},
		{
			"wrapped transient error",
			fmt.Errorf("download failed: %w", syscall.ECONNRESET),
			true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := IsRetryable(tt.err)

			if got != tt.want {
				t.Errorf("expected %v, got %v",
					tt.want, got)
			}
		})
	}
}
