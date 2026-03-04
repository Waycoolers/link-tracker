package config

import (
	"errors"
	"log/slog"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Bot      BotConfig
	LogLevel string
}

type BotConfig struct {
	Token          string
	UpdatesTimeout int
}

func Load() (*Config, error) {
	_ = godotenv.Load()
	token := os.Getenv("TELEGRAM_BOT_TOKEN")
	if token == "" {
		return nil, errors.New("not found TELEGRAM_BOT_TOKEN")
	}

	logLevel := os.Getenv("LOG_LEVEL")
	if logLevel == "" {
		slog.Warn("not found LOG_LEVEL")
	}

	updatesTimeout := os.Getenv("BOT_UPDATES_TIMEOUT")
	if updatesTimeout == "" {
		slog.Warn("not found BOT_UPDATES_TIMEOUT")
		updatesTimeout = "60"
	}
	updatesTimeoutInt, err := strconv.Atoi(updatesTimeout)
	if err != nil {
		slog.Error("failed to convert UPDATES_TIMEOUT to int")
		return nil, err
	}

	bot := BotConfig{Token: token, UpdatesTimeout: updatesTimeoutInt}

	return &Config{Bot: bot, LogLevel: logLevel}, nil
}
