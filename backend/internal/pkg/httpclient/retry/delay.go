package retry

import (
	"math/rand/v2"
	"net/http"
	"time"

	"github.com/failsafe-go/failsafe-go"
)

func (c Config) delayBeforeRetry(exec failsafe.ExecutionAttempt[*http.Response]) time.Duration {
	if requestedWait, ok := retryAfter(exec.LastResult()); ok {
		return requestedWait
	}
	return withJitter(c.exponentialBackoff(exec.Retries()))
}

func (c Config) exponentialBackoff(previousRetries int) time.Duration {
	delay := c.BaseDelay
	for range previousRetries {
		if delay >= c.MaxDelay/2 {
			return c.MaxDelay
		}
		delay *= 2
	}
	return delay
}

func withJitter(delay time.Duration) time.Duration {
	return delay - rand.N(delay/2+1)
}
