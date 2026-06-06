package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecases"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/config"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/handlers"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/cache"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/clients/github"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/clients/stackoverflow"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/db"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/sender"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/scheduler"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/server"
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

	metrics.StartPusher("scrapper", metricsURL)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	database, err := db.New(ctx, cfg.DB)
	if err != nil {
		slog.Error("Failed to create database", "error", err)
		os.Exit(1)
	}
	err = db.Migrate(cfg.DB)
	if err != nil {
		slog.Error("Failed to migrate database", "error", err)
		os.Exit(1)
	}

	cacheDB, err := cache.New(cfg.Cache)
	if err != nil {
		slog.Error("Failed to create cache db", "error", err)
		os.Exit(1)
	}

	ghClient := github.NewClient(cfg.Tokens.GHToken, cfg.Scrapper.FaultTolerance)
	soClient := stackoverflow.NewClient(cfg.Tokens.SOToken, cfg.Scrapper.FaultTolerance)
	uc := usecases.New(database.Repos.ChatRepo, database.Repos.LinkRepo, ghClient, soClient)
	handler := handlers.New(uc, cacheDB)

	srv := server.New(cfg, handler)
	srv.Run()

	var snd domain.UpdateSender
	switch cfg.SenderType {
	case "http":
		snd = sender.NewHTTPSender(cfg.Scrapper.BotURL, cfg.Scrapper.FaultTolerance)
	case "kafka":
		err = kafka.EnsureTopic(cfg.Kafka.Brokers, cfg.Kafka.Topic, 3, 3)
		if err != nil {
			slog.Error("Failed to ensure topic", "error", err)
		}
		snd = sender.NewKafkaSender(cfg.Kafka)
	case "fallback":
		err = kafka.EnsureTopic(cfg.Kafka.Brokers, cfg.Kafka.Topic, 3, 3)
		if err != nil {
			slog.Error("Failed to ensure topic", "error", err)
		}
		kafkaSnd := sender.NewKafkaSender(cfg.Kafka)
		HTTPSnd := sender.NewHTTPSender(cfg.Scrapper.BotURL, cfg.Scrapper.FaultTolerance)
		snd = sender.NewFallbackSender(HTTPSnd, kafkaSnd)
	default:
		slog.Error("Unknown sender type", "type", cfg.SenderType)
		os.Exit(1)
	}
	slog.Info("Sender type", "type", cfg.SenderType)

	sch := scheduler.New(cfg.Scrapper, uc, snd)
	sch.Start(ctx)

	<-ctx.Done()
	db.Close(database.Pool)
	sch.Stop()
	slog.Info("Shutting down scrapper...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	err = srv.Shutdown(shutdownCtx)
	if err != nil {
		slog.Error("Scrapper shutdown error", "error", err)
	}
}
