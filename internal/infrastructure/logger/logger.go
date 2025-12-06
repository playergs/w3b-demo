package logger

import (
	"io"
	"log/slog"
	"os"
	"strings"
)

const (
	INFO  = "info"
	WARN  = "warn"
	DEBUG = "debug"
	ERROR = "error"
)

func New(logLevel string, writer io.Writer) *slog.Logger {
	if writer == nil {
		writer = os.Stdout
	}

	var level slog.Level

	switch strings.ToLower(logLevel) {
	case WARN:
		level = slog.LevelWarn
	case DEBUG:
		level = slog.LevelDebug
	case ERROR:
		level = slog.LevelError
	case INFO:
		level = slog.LevelInfo
	default:
		level = slog.LevelInfo
	}

	handler := slog.NewTextHandler(writer, &slog.HandlerOptions{Level: level})

	return slog.New(handler)
}
