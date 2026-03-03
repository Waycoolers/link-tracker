package handlers

import (
	"context"
	"log/slog"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
)

func (h *Handler) Help(ctx context.Context, msg *domain.Message) {
	chatID := msg.ChatID

	commands, err := h.uc.Help(ctx)
	if err != nil {
		slog.Error("Error getting help commands", "error", err)
	}

	text := "Список доступных команд:\n\n"
	for _, command := range *commands {
		text += "/" + command.Command + "\n"
	}

	h.Reply(chatID, text)
}
