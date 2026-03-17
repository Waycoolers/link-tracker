package config

import (
	"log/slog"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Scrapper        ScrapperConfig
	LogLevel        string
	ShutdownTimeout time.Duration
}

type ScrapperConfig struct {
	ServerPort    int
	BotURL        string
	CheckInterval int
	HTTPTimeout   time.Duration
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	serverPort := os.Getenv("SCRAPPER_PORT")
	if serverPort == "" {
		serverPort = "8080"
		slog.Warn("not found SCRAPPER_PORT")
	}

	botURL := os.Getenv("BOT_URL")
	if botURL == "" {
		botURL = "http://localhost:8081"
		slog.Warn("not found BOT_URL")
	}

	checkInterval := os.Getenv("CHECK_INTERVAL")
	if checkInterval == "" {
		checkInterval = "30"
		slog.Warn("not found CHECK_INTERVAL")
	}

	httpTimeout := os.Getenv("HTTP_TIMEOUT")
	if httpTimeout == "" {
		httpTimeout = "10"
		slog.Warn("not found HTTP_TIMEOUT")
	}

	logLevel := os.Getenv("LOG_LEVEL")
	if logLevel == "" {
		slog.Warn("not found LOG_LEVEL")
	}

	shutdownTimeout := os.Getenv("SHUTDOWN_TIMEOUT")
	if shutdownTimeout == "" {
		shutdownTimeout = "5"
		slog.Warn("not found SHUTDOWN_TIMEOUT")
	}

	intServerPort, err := strconv.Atoi(serverPort)
	if err != nil {
		slog.Error("failed to convert SCRAPPER_PORT to int")
		return nil, err
	}
	intCheckInterval, err := strconv.Atoi(checkInterval)
	if err != nil {
		slog.Error("failed to convert CHECK_INTERVAL to int")
		return nil, err
	}
	intHTTPTimeout, err := strconv.Atoi(httpTimeout)
	if err != nil {
		slog.Error("failed to convert HTTP_TIMEOUT to int")
		return nil, err
	}
	intShutdownTimeout, err := strconv.Atoi(shutdownTimeout)
	if err != nil {
		slog.Error("failed to convert SHUTDOWN_TIMEOUT to int")
		return nil, err
	}

	scrapper := ScrapperConfig{
		ServerPort:    intServerPort,
		BotURL:        botURL,
		CheckInterval: intCheckInterval,
		HTTPTimeout:   time.Duration(intHTTPTimeout) * time.Second,
	}

	return &Config{
		Scrapper:        scrapper,
		LogLevel:        logLevel,
		ShutdownTimeout: time.Duration(intShutdownTimeout) * time.Second,
	}, nil
}
