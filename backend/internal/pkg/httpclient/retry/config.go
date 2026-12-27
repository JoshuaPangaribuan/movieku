package retry

import (
	"errors"
	"fmt"
	"time"
)

const (
	defaultMaxRetries = 2
	defaultBaseDelay  = 100 * time.Millisecond
	defaultMaxDelay   = 2 * time.Second
)

type Config struct {
	MaxRetries int
	BaseDelay  time.Duration
	MaxDelay   time.Duration
}

func (c Config) withDefaults() Config {
	if c.MaxRetries == 0 {
		c.MaxRetries = defaultMaxRetries
	}
	if c.BaseDelay == 0 {
		c.BaseDelay = defaultBaseDelay
	}
	if c.MaxDelay == 0 {
		c.MaxDelay = max(defaultMaxDelay, c.BaseDelay)
	}
	return c
}

func (c Config) validate() error {
	if c.MaxRetries < 0 || c.BaseDelay < 0 || c.MaxDelay < 0 {
		return errors.New("retry settings must not be negative")
	}
	if c.MaxDelay < c.BaseDelay {
		return fmt.Errorf("retry max delay %s is less than base delay %s", c.MaxDelay, c.BaseDelay)
	}
	return nil
}
