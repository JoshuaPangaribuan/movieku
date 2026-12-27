package logger

import (
	"context"
	"io"
	"log/slog"
	"slices"
	"time"
)

type handler struct {
	json   slog.Handler
	scopes []func(slog.Handler) slog.Handler
}

func newHandler(output io.Writer) *handler {
	options := &slog.HandlerOptions{ReplaceAttr: dropBuiltInLevelAndMessage}
	return &handler{json: slog.NewJSONHandler(output, options)}
}

func (h *handler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.json.Enabled(ctx, level)
}

func (h *handler) Handle(ctx context.Context, record slog.Record) error {
	line := h.json.WithAttrs([]slog.Attr{
		slog.String("level", record.Level.String()),
		slog.String("source", sourceOf(record.PC)),
		slog.String("time", record.Time.Format(time.RFC3339)),
		slog.String("message", record.Message),
	})
	for _, scope := range h.scopes {
		line = scope(line)
	}

	rest := slog.NewRecord(time.Time{}, record.Level, "", 0)
	record.Attrs(func(attr slog.Attr) bool {
		rest.AddAttrs(attr)
		return true
	})
	return line.Handle(ctx, rest)
}

func (h *handler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return h.with(func(next slog.Handler) slog.Handler { return next.WithAttrs(attrs) })
}

func (h *handler) WithGroup(name string) slog.Handler {
	return h.with(func(next slog.Handler) slog.Handler { return next.WithGroup(name) })
}

func (h *handler) with(scope func(slog.Handler) slog.Handler) *handler {
	return &handler{json: h.json, scopes: append(slices.Clone(h.scopes), scope)}
}

func dropBuiltInLevelAndMessage(groups []string, attr slog.Attr) slog.Attr {
	if len(groups) > 0 {
		return attr
	}
	_, isBuiltInLevel := attr.Value.Any().(slog.Level)
	isBuiltInMessage := attr.Key == slog.MessageKey && attr.Value.String() == ""
	if isBuiltInLevel || isBuiltInMessage {
		return slog.Attr{}
	}
	return attr
}
