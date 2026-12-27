package httpserver

import (
	"context"
	"time"
)

type Server interface {
	Router
	Start() error
	Stop(ctx context.Context) error
}

type Config struct {
	Address           string
	ReadHeaderTimeout time.Duration
	ReadTimeout       time.Duration
	WriteTimeout      time.Duration
	IdleTimeout       time.Duration
}
