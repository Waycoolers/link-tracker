package handlers

import (
	"context"
	"log/slog"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func (h *Handler) Help(ctx context.Context, msg *tgbotapi.Message) {
	chatID := msg.Chat.ID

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
