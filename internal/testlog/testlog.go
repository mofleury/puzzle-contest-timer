// Package testlog gives tests a logger that writes to the test output and fails the test on any error record.
package testlog

import (
	"context"
	"log/slog"
	"testing"
)

func New(t testing.TB) *slog.Logger {
	return slog.New(failOnError{t: t, inner: slog.NewTextHandler(t.Output(), &slog.HandlerOptions{Level: slog.LevelDebug})})
}

type failOnError struct {
	t     testing.TB
	inner slog.Handler
}

func (h failOnError) Enabled(ctx context.Context, level slog.Level) bool {
	return h.inner.Enabled(ctx, level)
}

func (h failOnError) Handle(ctx context.Context, record slog.Record) error {
	if record.Level >= slog.LevelError {
		h.t.Errorf("logged an error: %s", record.Message)
	}
	return h.inner.Handle(ctx, record)
}

func (h failOnError) WithAttrs(attrs []slog.Attr) slog.Handler {
	return failOnError{t: h.t, inner: h.inner.WithAttrs(attrs)}
}

func (h failOnError) WithGroup(name string) slog.Handler {
	return failOnError{t: h.t, inner: h.inner.WithGroup(name)}
}
