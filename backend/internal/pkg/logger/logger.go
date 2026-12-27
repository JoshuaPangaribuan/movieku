package logger

import (
	"context"
	"io"
	"log/slog"
	"runtime"
	"time"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/apperror"
)

func New(output io.Writer) *slog.Logger {
	return slog.New(newHandler(output))
}

func LogError(ctx context.Context, level slog.Level, err error, attrs ...slog.Attr) {
	origin, ok := apperror.Origin(err)
	if !ok {
		const skipCallersAndLogError = 2
		var caller [1]uintptr
		runtime.Callers(skipCallersAndLogError, caller[:])
		origin = caller[0]
	}
	LogAt(ctx, level, origin, err.Error(), attrs...)
}

func LogAt(ctx context.Context, level slog.Level, origin uintptr, message string, attrs ...slog.Attr) {
	handler := slog.Default().Handler()
	if !handler.Enabled(ctx, level) {
		return
	}
	record := slog.NewRecord(time.Now(), level, message, origin)
	record.AddAttrs(attrs...)
	_ = handler.Handle(ctx, record)
}
