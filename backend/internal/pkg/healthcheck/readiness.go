package healthcheck

import (
	"context"
	"fmt"
	"log/slog"
	"sync"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/logger"
)

type Report struct {
	Ready  bool
	Checks map[string]bool
}

func (h *Health) Readiness(ctx context.Context) Report {
	if h.draining.Load() {
		return Report{Ready: false}
	}
	ctx, cancel := context.WithTimeout(ctx, h.timeout)
	defer cancel()

	report := Report{Ready: true, Checks: make(map[string]bool, len(h.checks))}
	var lock sync.Mutex
	var running sync.WaitGroup
	for name, check := range h.checks {
		running.Go(func() {
			err := runUntilDone(ctx, check)
			if err != nil {
				logger.LogError(ctx, slog.LevelWarn, fmt.Errorf("health check %s: %w", name, err))
			}

			lock.Lock()
			defer lock.Unlock()
			report.Checks[name] = err == nil
			report.Ready = report.Ready && err == nil
		})
	}
	running.Wait()
	return report
}

func runUntilDone(ctx context.Context, check Check) error {
	finished := make(chan error, 1)
	go func() { finished <- check(ctx) }()

	select {
	case err := <-finished:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}
