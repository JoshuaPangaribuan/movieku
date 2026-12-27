package app

import (
	"errors"
	"time"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/config"
)

var errInvalidHealthSettings = errors.New("healthcheck.timeout must be positive and healthcheck.drain_delay must not be negative")

type healthSettings struct {
	timeout    time.Duration
	drainDelay time.Duration
}

func loadHealthSettings(cfg config.Config) (healthSettings, error) {
	var settings healthSettings
	var errs [2]error

	settings.timeout, errs[0] = cfg.GetDuration("healthcheck.timeout")
	settings.drainDelay, errs[1] = cfg.GetDuration("healthcheck.drain_delay")

	if err := errors.Join(errs[:]...); err != nil {
		return healthSettings{}, err
	}
	if settings.timeout <= 0 || settings.drainDelay < 0 {
		return healthSettings{}, errInvalidHealthSettings
	}
	return settings, nil
}
