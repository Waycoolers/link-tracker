package bot

import (
	"context"
	"log/slog"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/bot/handlers"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/domain"
)

type Router struct {
	h *handlers.Handler
}

func NewRouter(handler *handlers.Handler) (*Router, error) {
	return &Router{h: handler}, nil
}

func (r Router) HandleUpdate(ctx context.Context, update domain.Update) {
	if update.CallbackQuery != nil {
		return
	} else if update.Message != nil {
		text := update.Message.Text

		slog.Info("User wrote", "text", text)

		r.h.HandleMessage(ctx, update.Message)
		return
	}
}
