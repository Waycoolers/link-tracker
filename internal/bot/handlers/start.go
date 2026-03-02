package handlers

import (
	"context"
	"log/slog"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func (h *Handler) Start(ctx context.Context, msg *tgbotapi.Message) {
	chatID := msg.Chat.ID
	userID := msg.From.ID
	name := msg.From.FirstName
	username := msg.From.UserName

	text, err := h.uc.Start(ctx, userID, chatID, name, username)
	if err != nil {
		slog.Error("Error while starting user", "error", err)
	}

	h.Reply(chatID, text)
}
