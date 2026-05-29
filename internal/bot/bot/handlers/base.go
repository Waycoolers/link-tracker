package handlers

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/application/bot_usecases"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/metrics"
)

type baseHandler struct {
	uc        *bot_usecases.UseCase
	botClient domain.BotClient
}

func newBaseHandler(uc *bot_usecases.UseCase, botClient domain.BotClient) (*baseHandler, error) {
	return &baseHandler{uc: uc, botClient: botClient}, nil
}

func (h *baseHandler) reply(chatID int64, text string) {
	err := h.botClient.SendMessage(chatID, text)
	if err != nil {
		slog.Error("Error sending message", "error", err)
	}
}

func (h *baseHandler) Start(ctx context.Context, msg *domain.Message) {
	metrics.BotCommandRequests.WithLabelValues("/start").Inc()
	start := time.Now()
	defer func() {
		duration := time.Since(start).Milliseconds()
		metrics.BotCommandDuration.WithLabelValues("command", "/start").Observe(float64(duration))
	}()

	chatID := msg.ChatID
	userID := msg.UserID
	name := msg.FirstName
	username := msg.UserName
	text := "Добро пожаловать в бота! Используй /help для списка команд."

	err := h.uc.Scrapper.RegisterChatID(ctx, userID, chatID, name, username)
	if err != nil {
		if errors.Is(err, domain.ErrChatAlreadyExists) {
			text = fmt.Sprintf("С возвращением, %s!", name)
		} else {
			slog.Error("Error registering chat", "chatID", chatID, "error", err)
			h.reply(chatID, "Ошибка при регистрации.")
			return
		}
	}

	h.reply(chatID, text)
}

func (h *baseHandler) Help(ctx context.Context, msg *domain.Message) {
	metrics.BotCommandRequests.WithLabelValues("/help").Inc()
	start := time.Now()
	defer func() {
		duration := time.Since(start).Milliseconds()
		metrics.BotCommandDuration.WithLabelValues("command", "/help").Observe(float64(duration))
	}()

	chatID := msg.ChatID

	commands, err := h.uc.Base.Help(ctx)
	if err != nil {
		slog.Error("Error getting help commands", "error", err)
	}

	text := "Список доступных команд:\n\n"
	for _, command := range *commands {
		text += "/" + command.Command + "\n"
	}

	h.reply(chatID, text)
}

func (h *baseHandler) ReplyUnknownMessage(ctx context.Context, msg *domain.Message) {
	chatID := msg.ChatID
	text, err := h.uc.Base.UnknownCommand(ctx)
	if err != nil {
		slog.Error("Error getting message", "error", err)
	}

	h.reply(chatID, text)
}
