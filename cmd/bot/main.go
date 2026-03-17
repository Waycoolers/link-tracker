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
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/infrastructure/memory"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/infrastructure/scrapper_client"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/infrastructure/telegram_bot"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/logger"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/server"
)

func main() {
	jsonHandler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError})
	slog.SetDefault(slog.New(jsonHandler))
	cfg, err := config.Load()
	if err != nil {
		slog.Error("Failed to load config", "error", err)
		os.Exit(1)
	}

	logger.Init(cfg.LogLevel)

	botClient, err := telegram_bot.NewTelegramClient(cfg)
	if err != nil {
		slog.Error("Failed to create telegram client", "error", err)
		os.Exit(1)
	}

	scrapperClient, err := scrapper_client.NewScrapperClient(cfg)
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

	s, err := server.New(b, cfg)
	if err != nil {
		slog.Error("Error creating HTTP server", "error", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		<-ctx.Done()
		slog.Info("Stopping server...")

	}()

	slog.Info("Starting HTTP server")
	s.Run()

	slog.Info("Starting bot")
	b.Run(ctx)

	slog.Info("Stopping HTTP server...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	err = s.Shutdown(shutdownCtx)
	if err != nil {
		slog.Error("HTTP server shutdown error", "error", err)
	}
}
