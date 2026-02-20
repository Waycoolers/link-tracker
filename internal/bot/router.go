package bot

import (
	"context"
	"log/slog"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/handlers"
)

type Router struct {
	h *handlers.Handler
}

func NewRouter(handler *handlers.Handler) (*Router, error) {
	return &Router{h: handler}, nil
}

func (r Router) HandleUpdate(ctx context.Context, update tgbotapi.Update) {
	if update.CallbackQuery != nil {
		return
	} else if update.Message != nil {
		r.handleMessage(ctx, update.Message)
		return
	}
}

func (r Router) handleMessage(ctx context.Context, msg *tgbotapi.Message) {
	text := msg.Text

	slog.Info("User wrote", "text", text)

	switch text {
	case "/start":
		r.h.Start(ctx, msg)
	case "/help":
		r.h.Help(ctx, msg)
	default:
		r.h.ReplyUnknownMessage(ctx, msg)
	}
}
