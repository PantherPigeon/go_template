package logger

import (
	"log/slog"
	"os"
)

type Logger struct {
	*slog.Logger
}

// New creates a new production logger with JSON output
func New() *Logger {
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})

	return &Logger{
		Logger: slog.New(handler),
	}
}

// NewDevelopment creates a new development logger with text output
func NewDevelopment() *Logger {
	handler := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	})

	return &Logger{
		Logger: slog.New(handler),
	}
}
