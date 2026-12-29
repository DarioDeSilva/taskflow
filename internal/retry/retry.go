package retry

import (
	"context"
	"errors"
	"math/rand/v2"
	"net"
	"syscall"
)

const (
	BaseDelay = 2
	MaxDelay  = 60
)

func Delay(attempt int) int {
	if attempt < 1 {
		attempt = 1
	}

	delay := BaseDelay

	for i := 1; i < attempt; i++ {
		delay *= 2

		if delay >= MaxDelay {
			delay = MaxDelay
			break
		}
	}

	jitter := rand.IntN(delay/2 + 1)

	return min(delay+jitter, MaxDelay)
}

func IsRetryable(err error) bool {
	if err == nil {
		return false
	}

	if errors.Is(err, context.Canceled) {
		return false
	}

	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}

	var netErr net.Error

	if errors.As(err, &netErr) && netErr.Timeout() {
		return true
	}

	return errors.Is(err, syscall.ECONNRESET) ||
		errors.Is(err, syscall.ECONNREFUSED) ||
		errors.Is(err, syscall.ETIMEDOUT) ||
		errors.Is(err, syscall.EAGAIN)
}
