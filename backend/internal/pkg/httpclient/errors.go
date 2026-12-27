package httpclient

import (
	"errors"

	"github.com/failsafe-go/failsafe-go/circuitbreaker"
	"github.com/failsafe-go/failsafe-go/timeout"
)

var (
	ErrCircuitOpen = errors.New("circuit breaker is open")

	ErrAttemptTimeout error = attemptTimeoutError{}
)

type attemptTimeoutError struct{}

func (attemptTimeoutError) Error() string { return "attempt timed out" }

func (attemptTimeoutError) Timeout() bool { return true }

func (attemptTimeoutError) Temporary() bool { return true }

func translateError(err error) error {
	switch {
	case errors.Is(err, circuitbreaker.ErrOpen):
		return ErrCircuitOpen
	case errors.Is(err, timeout.ErrExceeded):
		return ErrAttemptTimeout
	default:
		return err
	}
}
