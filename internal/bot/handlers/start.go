package handlers

import (
	"context"
	"log/slog"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
)

func (h *Handler) Start(ctx context.Context, msg *domain.Message) {
	chatID := msg.ChatID
	userID := msg.UserID
	name := msg.FirstName
	username := msg.UserName

	text, err := h.uc.Start(ctx, userID, chatID, name, username)
	if err != nil {
		slog.Error("Error while starting user", "error", err)
	}

	h.Reply(chatID, text)
}
