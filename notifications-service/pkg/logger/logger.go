package logger

import (
	"gopkg.in/natefinch/lumberjack.v2"
	"log/slog"
	"notifications-service/internal/config"
	"os"
	"path/filepath"
)

type appLogger struct {
	*slog.Logger
}

func NewLogger(cfg config.LoggerConfig, serviceName string) (Logger, error) {
	var level slog.Level
	switch cfg.Level {
	case "debug":
		level = slog.LevelDebug
	case "info":
		level = slog.LevelInfo
	case "error":
		level = slog.LevelError
	case "warn":
		level = slog.LevelWarn
	default:
		level = slog.LevelInfo
	}

	if cfg.FilePath != "" {
		logDir := filepath.Dir(cfg.FilePath)
		if err := os.MkdirAll(logDir, 0755); err != nil {
			return nil, err
		}
	}

	lumberjackLogger := &lumberjack.Logger{
		Filename: cfg.FilePath,
		MaxSize:  cfg.MaxSize,
	}

	opts := &slog.HandlerOptions{
		Level:     level,
		AddSource: true,
	}

	handler := slog.NewTextHandler(lumberjackLogger, opts)

	logger := slog.New(handler).With("service", serviceName)

	return &appLogger{
		Logger: logger,
	}, nil
}
