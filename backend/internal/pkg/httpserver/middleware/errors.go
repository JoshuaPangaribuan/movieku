package middleware

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/logger"
)

func Errors(next httpserver.Handler) httpserver.Handler {
	return func(ctx context.Context, request httpserver.Request) (httpserver.Response, error) {
		response, err := next(ctx, request)
		if err == nil {
			return response, nil
		}

		response = httpserver.ErrorResponse(err)
		logger.LogError(ctx, errorLevel(response.Status), err, slog.String("request_id", RequestIDFrom(ctx)))
		return response, nil
	}
}

func errorLevel(status int) slog.Level {
	if status >= http.StatusInternalServerError {
		return slog.LevelError
	}
	return slog.LevelWarn
}
