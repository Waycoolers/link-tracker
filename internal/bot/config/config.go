package config

import (
	"errors"
	"log/slog"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
	ftconfig "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/fault_tolerance/config"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/kafka"
)

type Config struct {
	Bot             *BotConfig
	Scrapper        *ScrapperConfig
	Kafka           *kafka.ConsumerConfig
	FaultTolerance  float64
	LogLevel        string
	ShutdownTimeout time.Duration
	SenderType      string
}

type BotConfig struct {
	Token          string
	UpdatesTimeout int
	ServerPort     int
}

type ScrapperConfig struct {
	Port           int
	Url            string
	FaultTolerance *ftconfig.Config
}

func Load() (*Config, error) {
	_ = godotenv.Load()
	logLevel := os.Getenv("LOG_LEVEL")
	if logLevel == "" {
		slog.Warn("not found LOG_LEVEL")
	}
	shutdownTimeout := os.Getenv("SHUTDOWN_TIMEOUT")
	if shutdownTimeout == "" {
		shutdownTimeout = "5"
		slog.Warn("not found SHUTDOWN_TIMEOUT")
	}
	intShutdownTimeout, err := strconv.Atoi(shutdownTimeout)
	if err != nil {
		slog.Error("failed to convert SHUTDOWN_TIMEOUT to int", "error", err)
		return nil, err
	}

	sender := os.Getenv("SENDER")
	if sender == "" {
		sender = "kafka"
		slog.Warn("not found SENDER")
	}

	bot, err := loadBotConfig()
	if err != nil {
		return nil, err
	}

	scrapper, err := loadScrapperConfig()
	if err != nil {
		return nil, err
	}

	cfg := Config{
		Bot:             bot,
		Scrapper:        scrapper,
		LogLevel:        logLevel,
		ShutdownTimeout: time.Duration(intShutdownTimeout) * time.Second,
		SenderType:      sender,
	}

	if sender == "kafka" || sender == "fallback" {
		kafkaCfg, err := kafka.LoadConsumerConfig()
		if err != nil {
			return nil, err
		}
		cfg.Kafka = kafkaCfg
	}

	return &cfg, nil
}

func loadBotConfig() (*BotConfig, error) {
	token := os.Getenv("TELEGRAM_BOT_TOKEN")
	if token == "" {
		return nil, errors.New("not found TELEGRAM_BOT_TOKEN")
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

	serverPort := os.Getenv("BOT_SERVER_PORT")
	if serverPort == "" {
		serverPort = "8081"
		slog.Warn("not found BOT_SERVER_PORT")
	}
	intServerPort, err := strconv.Atoi(serverPort)
	if err != nil {
		slog.Error("failed to convert BOT_SERVER_PORT to int")
		return nil, err
	}
	return &BotConfig{Token: token, UpdatesTimeout: updatesTimeoutInt, ServerPort: intServerPort}, nil
}

func loadScrapperConfig() (*ScrapperConfig, error) {
	scrapperPort := os.Getenv("SCRAPPER_PORT")
	if scrapperPort == "" {
		scrapperPort = "8080"
		slog.Warn("not found SCRAPPER_PORT")
	}
	intScrapperPort, err := strconv.Atoi(scrapperPort)
	if err != nil {
		slog.Error("failed to convert SCRAPPER_PORT to int")
		return nil, err
	}

	scrapperURL := os.Getenv("SCRAPPER_URL")
	if scrapperURL == "" {
		scrapperURL = "http://localhost:" + scrapperPort
		slog.Warn("not found SCRAPPER_URL")
	}

	ft, err := ftconfig.Load()
	if err != nil {
		slog.Error("failed to load fault tolerance config")
		return nil, err
	}

	return &ScrapperConfig{
		Port:           intScrapperPort,
		Url:            scrapperURL,
		FaultTolerance: ft,
	}, nil
}
