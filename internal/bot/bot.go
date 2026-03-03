package bot

import (
	"context"
	"log/slog"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/commands"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
)

type Bot struct {
	Client domain.BotClient
	router *Router
}

func New(client domain.BotClient, router *Router) (*Bot, error) {
	return &Bot{Client: client, router: router}, nil
}

func (b *Bot) Run(ctx context.Context) {
	err := b.Client.SetCommands(commands.Commands)
	if err != nil {
		slog.Warn("Error setting commands", "error", err)
	}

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
