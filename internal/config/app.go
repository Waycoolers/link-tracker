package config

import (
	"log/slog"
	"os"
)

func Prepare() (*Config, error) {
	cfg, err := load()
	if err != nil {
		return nil, err
	}

	setupLogger(cfg.LogLevel)

	return cfg, nil
}

func setupLogger(level string) {
	var lvl slog.Level
	switch level {
	case "debug":
		lvl = slog.LevelDebug
	case "info":
		lvl = slog.LevelInfo
	case "warn":
		lvl = slog.LevelWarn
	case "error":
		lvl = slog.LevelError
	default:
		lvl = slog.LevelInfo
	}
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: lvl})
	slog.SetDefault(slog.New(handler))
}
