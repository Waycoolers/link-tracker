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

const updatesTimeout = 60

type TelegramClient struct {
	api *tgbotapi.BotAPI
}

func (c *TelegramClient) GetUpdatesChan() <-chan domain.Update {
	// Удаляем все обновления, которые приходили пока бот был выключен
	if err := clearOldUpdates(c.api); err != nil {
		slog.Error("Error clearing old updates", "error", err)
	}

	u := tgbotapi.NewUpdate(0)
	u.Timeout = updatesTimeout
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
		api: api,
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
