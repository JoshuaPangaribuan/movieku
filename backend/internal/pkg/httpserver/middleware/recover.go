package middleware

import (
	"context"
	"fmt"
	"log/slog"
	"runtime"
	"runtime/debug"
	"strings"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/httpserver"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/logger"
)

func Recover(next httpserver.Handler) httpserver.Handler {
	return func(ctx context.Context, request httpserver.Request) (response httpserver.Response, err error) {
		defer func() {
			if reason := recover(); reason != nil {
				logPanic(ctx, request, reason)
				response, err = httpserver.ErrorResponse(fmt.Errorf("panic: %v", reason)), nil
			}
		}()
		return next(ctx, request)
	}
}

func logPanic(ctx context.Context, request httpserver.Request, reason any) {
	logger.LogAt(ctx, slog.LevelError, panicOrigin(), fmt.Sprintf("panic: %v", reason),
		slog.String("request_id", RequestIDFrom(ctx)),
		slog.String("method", request.Method()),
		slog.String("path", request.Path()),
		slog.String("stack", string(debug.Stack())),
	)
}

func panicOrigin() uintptr {
	var callers [64]uintptr
	frames := runtime.CallersFrames(callers[:runtime.Callers(0, callers[:])])
	panicking := false
	for {
		frame, more := frames.Next()
		if panicking && !strings.HasPrefix(frame.Function, "runtime.") {
			return returnAddress(frame)
		}
		panicking = panicking || frame.Function == "runtime.gopanic"
		if !more {
			return 0
		}
	}
}

func returnAddress(frame runtime.Frame) uintptr { return frame.PC + 1 }
