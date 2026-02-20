package telegram_bot

import (
	"log/slog"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/config"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
)

func clearOldUpdates(api *tgbotapi.BotAPI) error {
	var lastID int

	for {
		updates, err := api.GetUpdates(tgbotapi.UpdateConfig{
			Offset:  0,
			Limit:   100,
			Timeout: 0,
		})
		if err != nil {
			return err
		}

		if len(updates) == 0 {
			break
		}

		lastID = updates[len(updates)-1].UpdateID
		_, _ = api.GetUpdates(tgbotapi.UpdateConfig{
			Offset: lastID + 1,
			Limit:  1,
		})
	}

	return nil
}

type TelegramClient struct {
	api *tgbotapi.BotAPI
}

func (c *TelegramClient) GetUpdatesChan() <-chan tgbotapi.Update {
	if err := clearOldUpdates(c.api); err != nil {
		slog.Info("Error clearing old updates", "error", err)
	}

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60
	return c.api.GetUpdatesChan(u)
}

func NewTelegramClient(cfg *config.Config) domain.BotClient {
	api, err := tgbotapi.NewBotAPI(cfg.Bot.Token)
	if err != nil {
		slog.Error("Error creating telegram client", "error", err)
	}
	return &TelegramClient{
		api: api,
	}
}

func (c *TelegramClient) SendMessage(chatID int64, text string) error {
	msg := tgbotapi.NewMessage(chatID, text)
	msg.ParseMode = "HTML"
	_, err := c.api.Send(msg)
	if err != nil {
		slog.Info("Error sending response", "error", err)
	}
	slog.Info("Bot replied", "text", text)
	return err
}

func (c *TelegramClient) StopReceivingUpdates() {
	c.api.StopReceivingUpdates()
}

func (c *TelegramClient) SetCommands(commands []tgbotapi.BotCommand) error {
	cfg := tgbotapi.NewSetMyCommands(commands...)
	_, err := c.api.Request(cfg)
	if err != nil {
		slog.Error("Failed to set bot commands", "error", err)
	}
	return err
}
