package telegram_bot

import (
	"log/slog"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/config"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/domain"
)

type TelegramClient struct {
	api            *tgbotapi.BotAPI
	updatesTimeout int
}

const updateOffset = 0

func (c *TelegramClient) GetUpdatesChan() <-chan domain.Update {
	u := tgbotapi.NewUpdate(updateOffset)
	u.Timeout = c.updatesTimeout
	tgChan := c.api.GetUpdatesChan(u)
	domainChan := make(chan domain.Update)

	go func() {
		defer close(domainChan)
		for upd := range tgChan {
			domainChan <- convertUpdate(upd)
		}
	}()

	return domainChan
}

func convertUpdate(upd tgbotapi.Update) domain.Update {
	if upd.Message != nil {
		return domain.Update{
			Message: &domain.Message{
				ChatID:    upd.Message.Chat.ID,
				UserID:    upd.Message.From.ID,
				UserName:  upd.Message.From.UserName,
				FirstName: upd.Message.From.FirstName,
				Text:      upd.Message.Text,
			},
			CallbackQuery: nil,
		}
	} else if upd.CallbackQuery != nil {
		return domain.Update{
			Message:       nil,
			CallbackQuery: &domain.CallbackQuery{},
		}
	}
	return domain.Update{}
}

func NewTelegramClient(cfg *config.Config) (domain.BotClient, error) {
	api, err := tgbotapi.NewBotAPI(cfg.Bot.Token)
	if err != nil {
		return nil, err
	}
	return &TelegramClient{
		api:            api,
		updatesTimeout: cfg.Bot.UpdatesTimeout,
	}, nil
}

func (c *TelegramClient) SendMessage(chatID int64, text string) error {
	msg := tgbotapi.NewMessage(chatID, text)
	msg.ParseMode = "HTML"
	_, err := c.api.Send(msg)
	if err != nil {
		slog.Error("Error sending response", "error", err)
	}
	slog.Info("Bot replied", "text", text)
	return err
}

func (c *TelegramClient) StopReceivingUpdates() {
	c.api.StopReceivingUpdates()
	slog.Info("Bot stopped")
}

func (c *TelegramClient) SetCommands(commands []domain.Command) error {
	tgCommands := make([]tgbotapi.BotCommand, len(commands))
	for i, command := range commands {
		tgCommands[i] = tgbotapi.BotCommand(command)
	}
	cfg := tgbotapi.NewSetMyCommands(tgCommands...)
	_, err := c.api.Request(cfg)
	if err != nil {
		slog.Error("Failed to set bot commands", "error", err)
	}
	return err
}
