package breaker

import (
	"errors"
	"fmt"
	"time"
)

const (
	defaultFailureRate   = 0.5
	defaultMinAttempts   = 10
	defaultWindow        = 30 * time.Second
	defaultOpenDuration  = 30 * time.Second
	defaultTrialAttempts = 1
)

type Config struct {
	FailureRate   float64
	MinAttempts   uint
	Window        time.Duration
	OpenDuration  time.Duration
	TrialAttempts uint
}

func (c Config) withDefaults() Config {
	if c.FailureRate == 0 {
		c.FailureRate = defaultFailureRate
	}
	if c.MinAttempts == 0 {
		c.MinAttempts = defaultMinAttempts
	}
	if c.Window == 0 {
		c.Window = defaultWindow
	}
	if c.OpenDuration == 0 {
		c.OpenDuration = defaultOpenDuration
	}
	if c.TrialAttempts == 0 {
		c.TrialAttempts = defaultTrialAttempts
	}
	return c
}

func (c Config) validate() error {
	isValidRate := c.FailureRate >= 0 && c.FailureRate <= 1
	if !isValidRate {
		return fmt.Errorf("breaker failure rate must be between 0 and 1, got %v", c.FailureRate)
	}
	if c.Window < 0 || c.OpenDuration < 0 {
		return errors.New("breaker durations must not be negative")
	}
	return nil
}
