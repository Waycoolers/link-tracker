package bot

import (
	"context"
	"log/slog"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/bot_usecases"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/commands"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/handlers"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/config"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/memory"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/telegram_bot"
)

type Bot struct {
	Client domain.BotClient
	router *Router
}

func New(cfg *config.Config) (*Bot, error) {
	client, err := telegram_bot.NewTelegramClient(cfg)
	if err != nil {
		return nil, err
	}
	userRepo := memory.NewUserRepository()
	uc, err := bot_usecases.New(userRepo)
	if err != nil {
		return nil, err
	}
	handler, err := handlers.New(uc, client)
	if err != nil {
		return nil, err
	}
	router, err := NewRouter(handler)
	if err != nil {
		return nil, err
	}

	err = client.SetCommands(commands.Commands)
	if err != nil {
		slog.Warn("Error setting commands", "error", err)
	}

	return &Bot{Client: client, router: router}, nil
}

func (b *Bot) Run(ctx context.Context) {
	slog.Info("Bot is running")

	updates := b.Client.GetUpdatesChan()

	for {
		select {
		case <-ctx.Done():
			slog.Info("Context complete, stop the bot...")
			return

		case update, ok := <-updates:
			if !ok {
				slog.Info("The updates channel is closed, the bot has been stopped.")
				return
			}

			b.router.HandleUpdate(ctx, update)
		}
	}
}
