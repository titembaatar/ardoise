package logger

import (
	"fmt"
	"io"
	"log/slog"
	"os"
)

func Init(level, logFile string) (*slog.Logger, func(), error) {
	var l slog.Level
	switch level {
	case "debug":
		l = slog.LevelDebug
	case "warn":
		l = slog.LevelWarn
	case "error":
		l = slog.LevelError
	default:
		l = slog.LevelInfo
	}

	opts := &slog.HandlerOptions{Level: l}

	var writers []io.Writer
	writers = append(writers, os.Stderr)

	var cleanup func()
	cleanup = func() {}

	if logFile != "" {
		f, err := os.OpenFile(logFile, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to open log file %s: %w", logFile, err)
		}
		writers = append(writers, f)
		cleanup = func() { f.Close() }
	}

	var handler slog.Handler
	if len(writers) == 1 {
		handler = slog.NewTextHandler(writers[0], opts)
	} else {
		handler = slog.NewTextHandler(io.MultiWriter(writers...), opts)
	}

	logger := slog.New(handler)
	slog.SetDefault(logger)

	return logger, cleanup, nil
}
