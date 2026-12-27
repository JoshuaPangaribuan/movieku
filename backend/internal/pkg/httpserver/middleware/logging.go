package middleware

import (
	"context"
	"log/slog"
	"net/http"
	"slices"
	"time"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver"
)

func Logging(quietPaths ...string) httpserver.Middleware {
	return func(next httpserver.Handler) httpserver.Handler {
		return func(ctx context.Context, request httpserver.Request) (httpserver.Response, error) {
			start := time.Now()
			response, err := next(ctx, request)

			quiet := slices.Contains(quietPaths, request.Path())
			slog.LogAttrs(ctx, logLevel(response.Status, quiet), "http request",
				slog.String("request_id", RequestIDFrom(ctx)),
				slog.String("method", request.Method()),
				slog.String("path", request.Path()),
				slog.Int("status", response.Status),
				slog.Duration("duration", time.Since(start)),
			)
			return response, err
		}
	}
}

func logLevel(status int, quiet bool) slog.Level {
	switch {
	case status >= http.StatusInternalServerError:
		return slog.LevelError
	case quiet:
		return slog.LevelDebug
	default:
		return slog.LevelInfo
	}
}
