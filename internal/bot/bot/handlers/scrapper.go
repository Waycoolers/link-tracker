package handlers

import (
	"context"
	"log/slog"
	"strings"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/application/bot_usecases"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/bot/state"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/domain"
)

type scrapperHandler struct {
	uc        *bot_usecases.UseCase
	botClient domain.BotClient
	sm        *state.Machine
}

func newScrapperHandler(uc *bot_usecases.UseCase, botClient domain.BotClient, sm *state.Machine) (*scrapperHandler, error) {
	return &scrapperHandler{
		uc:        uc,
		botClient: botClient,
		sm:        sm,
	}, nil
}

func (h *scrapperHandler) reply(chatID int64, text string) {
	err := h.botClient.SendMessage(chatID, text)
	if err != nil {
		slog.Error("Error sending message", "error", err)
	}
}

func (h *scrapperHandler) Track(_ context.Context, msg *domain.Message) {
	chatID := msg.ChatID
	h.sm.ScrapperSM.SetStep(state.AwaitingTrackLink)
	h.reply(chatID, "Отправьте ссылку для отслеживания (или /cancel для отмены).")
}

func (h *scrapperHandler) HandleTrackLink(ctx context.Context, msg *domain.Message) {
	chatID := msg.ChatID
	link := msg.Text

	if !strings.HasPrefix(link, "http") {
		h.reply(chatID, "Некорректная ссылка. Попробуйте ещё раз или /cancel")
		return
	}

	links, err := h.uc.Scrapper.GetLinks(ctx, chatID)
	if err != nil {
		slog.Error("Error getting links", "chatID", chatID, "error", err)
		h.reply(chatID, "Произошла ошибка.")
		return
	}
	isExist := false
	for _, l := range links {
		if link == l.URL {
			isExist = true
		}
	}
	if isExist {
		h.reply(chatID, "Эта ссылка уже добавлена.")
		h.sm.ScrapperSM.SetStep(state.Empty)
		return
	}

	h.sm.ScrapperSM.SetLink(link)
	h.sm.ScrapperSM.SetStep(state.AwaitingTags)

	h.reply(chatID, "Введи теги через запятую (или отправь «-» для пропуска).\nМожешь отправить /cancel")
}

func (h *scrapperHandler) HandleAwaitingTags(ctx context.Context, msg *domain.Message) {
	chatID := msg.ChatID
	text := msg.Text

	var tags []string
	if text != "-" {
		parts := strings.Split(text, ",")
		for _, p := range parts {
			if tag := strings.TrimSpace(p); tag != "" {
				tags = append(tags, tag)
			}
		}
	}
	h.sm.ScrapperSM.SetTags(tags)

	err := h.uc.Scrapper.AddLink(ctx, chatID, h.sm.ScrapperSM.GetLink(), h.sm.ScrapperSM.GetTags(), nil)
	if err != nil {
		slog.Error("Error scrapping link", "error", err)
		h.reply(chatID, "Ошибка при добавлении ссылки. Попробуй еще раз")
	} else {
		h.reply(chatID, "Ссылка добавлена для отслеживания!")
	}
	h.sm.ScrapperSM.SetStep(state.Empty)
}

func (h *scrapperHandler) Untrack(_ context.Context, msg *domain.Message) {
	chatID := msg.ChatID
	h.sm.ScrapperSM.SetStep(state.AwaitingUntrackLink)
	h.reply(chatID, "Отправьте ссылку для удаления (или /cancel для отмены).")
}

func (h *scrapperHandler) HandleUntrackLink(ctx context.Context, msg *domain.Message) {
	chatID := msg.ChatID
	link := msg.Text

	if !strings.HasPrefix(link, "http") {
		h.reply(chatID, "Некорректная ссылка. Попробуйте ещё раз или /cancel")
		return
	}

	err := h.uc.Scrapper.UntrackLink(ctx, chatID, link)
	if err != nil {
		return
	}
	h.sm.ScrapperSM.SetStep(state.Empty)
}

// List Добавить теги
func (h *scrapperHandler) List(ctx context.Context, msg *domain.Message) {
	chatID := msg.ChatID

	links, err := h.uc.Scrapper.GetLinks(ctx, chatID)
	if err != nil {
		slog.Error("Error scrapping links", "error", err)
		h.reply(chatID, "Произошла ошибка")
		return
	}

	if len(links) == 0 {
		h.reply(chatID, "У тебя нет отслеживаемых ссылок")
		return
	}

	text := "Твои отслеживаемые ссылки:\n"
	for _, link := range links {
		text += link.URL + "\n\n"
	}
	h.reply(chatID, text)
}
