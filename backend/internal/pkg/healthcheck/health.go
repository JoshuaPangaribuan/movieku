package healthcheck

import (
	"context"
	"sync/atomic"
	"time"
)

type Check func(ctx context.Context) error

type Health struct {
	timeout  time.Duration
	checks   map[string]Check
	draining atomic.Bool
}

func New(timeout time.Duration, checks map[string]Check) *Health {
	return &Health{timeout: timeout, checks: checks}
}

func (h *Health) StartDraining() { h.draining.Store(true) }
