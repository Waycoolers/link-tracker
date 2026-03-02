package handlers

import (
	"context"
	"log/slog"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/bot_usecases"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
)

type Handler struct {
	uc     *bot_usecases.UseCase
	client domain.BotClient
}

func New(usecase *bot_usecases.UseCase, client domain.BotClient) (*Handler, error) {
	return &Handler{uc: usecase, client: client}, nil
}

func (h *Handler) Reply(chatID int64, text string) {
	err := h.client.SendMessage(chatID, text)
	if err != nil {
		slog.Error("Error sending message", "error", err)
	}
}

func (h *Handler) ReplyUnknownMessage(ctx context.Context, msg *tgbotapi.Message) {
	chatID := msg.Chat.ID
	text, err := h.uc.UnknownCommand(ctx)
	if err != nil {
		slog.Error("Error getting message", "error", err)
	}
	h.Reply(chatID, text)
}
