package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/application/bot_usecases"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/bot"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/bot/handlers"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/config"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/infrastructure/consumer"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/infrastructure/memory"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/infrastructure/scrapper_client"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/infrastructure/telegram_bot"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/server"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/kafka"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/logger"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/metrics"
)

const metricsURL = "http://pushgateway:9091"

func main() {
	jsonHandler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})
	slog.SetDefault(slog.New(jsonHandler))
	cfg, err := config.Load()
	if err != nil {
		slog.Error("Failed to load config", "error", err)
		os.Exit(1)
	}

	logger.Init(cfg.LogLevel)

	metrics.StartPusher("bot", metricsURL)

	botClient, err := telegram_bot.NewTelegramClient(cfg)
	if err != nil {
		slog.Error("Failed to create telegram client", "error", err)
		os.Exit(1)
	}

	scrapperClient, err := scrapper_client.NewScrapperClient(cfg.Scrapper)
	if err != nil {
		slog.Error("Failed to create scrapper client", "error", err)
		os.Exit(1)
	}

	userRepo := memory.NewUserRepository()

	uc, err := bot_usecases.New(userRepo, scrapperClient)
	if err != nil {
		slog.Error("Failed to create usecases", "error", err)
		os.Exit(1)
	}

	handler, err := handlers.New(uc, botClient)
	if err != nil {
		slog.Error("Failed to create handler", "error", err)
		os.Exit(1)
	}

	router, err := bot.NewRouter(handler)
	if err != nil {
		slog.Error("Failed to create router", "error", err)
		os.Exit(1)
	}

	b, err := bot.New(botClient, router)
	if err != nil {
		slog.Error("Error creating bot", "error", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	switch cfg.SenderType {
	case "http":
		s, err := server.New(b, cfg)
		if err != nil {
			slog.Error("Error creating HTTP server", "error", err)
			os.Exit(1)
		}
		slog.Info("Starting HTTP server")
		s.Run()
		defer func(s *server.HTTPServer, ctx context.Context) {
			slog.Info("Stopping HTTP server...")
			shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
			defer cancel()
			err = s.Shutdown(shutdownCtx)
			if err != nil {
				slog.Error("HTTP server shutdown error", "error", err)
			}
		}(s, ctx)
	case "kafka":
		err = kafka.EnsureTopic(cfg.Kafka.Brokers, cfg.Kafka.DLQTopic, 3, 3)
		if err != nil {
			slog.Error("Error creating Kafka DLQTopic", "error", err)
		}

		cons := consumer.NewKafkaConsumer(cfg.Kafka, b)
		slog.Info("Starting Kafka consumer")
		go cons.Run(ctx)
	case "fallback":
		// Starting http
		s, err := server.New(b, cfg)
		if err != nil {
			slog.Error("Error creating HTTP server", "error", err)
			os.Exit(1)
		}
		slog.Info("Starting HTTP server")
		s.Run()
		defer func(s *server.HTTPServer, ctx context.Context) {
			slog.Info("Stopping HTTP server...")
			shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
			defer cancel()
			err = s.Shutdown(shutdownCtx)
			if err != nil {
				slog.Error("HTTP server shutdown error", "error", err)
			}
		}(s, ctx)

		// Starting kafka
		err = kafka.EnsureTopic(cfg.Kafka.Brokers, cfg.Kafka.DLQTopic, 3, 3)
		if err != nil {
			slog.Error("Error creating Kafka DLQTopic", "error", err)
		}

		cons := consumer.NewKafkaConsumer(cfg.Kafka, b)
		slog.Info("Starting Kafka consumer")
		go cons.Run(ctx)
	default:
		slog.Error("Unknown sender type", "type", cfg.SenderType)
		os.Exit(1)
	}
	slog.Info("Sender type", "type", cfg.SenderType)

	slog.Info("Starting bot")
	b.Run(ctx)
}
