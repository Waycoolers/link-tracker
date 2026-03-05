package bot

import (
	"context"
	"log/slog"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/bot/commands"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/domain"
)

type Bot struct {
	BotClient domain.BotClient
	router    *Router
}

func New(client domain.BotClient, router *Router) (*Bot, error) {
	return &Bot{BotClient: client, router: router}, nil
}

func (b *Bot) Run(ctx context.Context) {
	err := b.BotClient.SetCommands(commands.Commands)
	if err != nil {
		slog.Warn("Error setting commands", "error", err)
	}

	slog.Info("Bot is running")

	updates := b.BotClient.GetUpdatesChan()

	for {
		select {
		case <-ctx.Done():
			slog.Info("Context complete, stop the bot...")
			b.BotClient.StopReceivingUpdates()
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
