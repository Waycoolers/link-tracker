package config

import (
	"errors"
	"log/slog"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Bot      BotConfig
	LogLevel string
}

type BotConfig struct {
	Token string
}

func load() (*Config, error) {
	_ = godotenv.Load()
	token := os.Getenv("TELEGRAM_BOT_TOKEN")
	if token == "" {
		return nil, errors.New("not found TELEGRAM_BOT_TOKEN")
	}

	logLevel := os.Getenv("LOG_LEVEL")
	if logLevel == "" {
		slog.Warn("not found LOG_LEVEL")
	}

	bot := BotConfig{Token: token}

	return &Config{Bot: bot, LogLevel: logLevel}, nil
}
