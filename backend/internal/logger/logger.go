// Package logger provides the JSON slog logger and carries a request-scoped logger in context.
package logger

import (
	"context"
	"log/slog"
	"os"
)

type ctxKey struct{}

func New(service string) *slog.Logger {
	l := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})).With("service", service)
	slog.SetDefault(l)
	return l
}

func With(ctx context.Context, l *slog.Logger) context.Context {
	return context.WithValue(ctx, ctxKey{}, l)
}

func From(ctx context.Context) *slog.Logger {
	if l, ok := ctx.Value(ctxKey{}).(*slog.Logger); ok {
		return l
	}
	return slog.Default()
}
