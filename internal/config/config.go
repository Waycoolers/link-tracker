package config

import (
	"errors"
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

func Load() (*Config, error) {
	_ = godotenv.Load()
	token := os.Getenv("TELEGRAM_BOT_TOKEN")
	logLevel := os.Getenv("LOG_LEVEL")

	if token == "" {
		return nil, errors.New("not found TELEGRAM_BOT_TOKEN")
	}

	bot := BotConfig{Token: token}

	return &Config{Bot: bot, LogLevel: logLevel}, nil
}
