package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/JoshuaPangaribuan/movieku/internal/app"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/logger"
)

func main() {
	slog.SetDefault(logger.New(os.Stdout))
	if err := run(); err != nil {
		logger.LogError(context.Background(), slog.LevelError, err)
		os.Exit(1)
	}
}

func run() error {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	application, err := app.New(ctx, "config.yaml")
	if err != nil {
		return err
	}

	runErr := application.Run(ctx)
	stopErr := application.Stop()
	return errors.Join(runErr, stopErr)
}
