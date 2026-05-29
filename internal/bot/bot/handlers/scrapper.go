package handlers

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/application/bot_usecases"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/bot/state"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/metrics"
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
	metrics.BotCommandRequests.WithLabelValues("/track").Inc()
	start := time.Now()
	defer func() {
		duration := time.Since(start).Milliseconds()
		metrics.BotCommandDuration.WithLabelValues("command", "/track").Observe(float64(duration))
	}()

	chatID := msg.ChatID
	h.sm.ScrapperSM.SetStep(state.AwaitingTrackLink)
	h.reply(chatID, "Отправьте ссылку для отслеживания (или /cancel для отмены).")
}

func (h *scrapperHandler) HandleTrackLink(ctx context.Context, msg *domain.Message) {
	start := time.Now()
	defer func() {
		duration := time.Since(start).Milliseconds()
		metrics.BotCommandDuration.WithLabelValues("state", "awaiting_track_link").Observe(float64(duration))
	}()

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
	start := time.Now()
	defer func() {
		duration := time.Since(start).Milliseconds()
		metrics.BotCommandDuration.WithLabelValues("state", "awaiting_tags").Observe(float64(duration))
	}()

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

func (h *scrapperHandler) Untrack(ctx context.Context, msg *domain.Message) {
	metrics.BotCommandRequests.WithLabelValues("/untrack").Inc()
	start := time.Now()
	defer func() {
		duration := time.Since(start).Milliseconds()
		metrics.BotCommandDuration.WithLabelValues("command", "/untrack").Observe(float64(duration))
	}()

	chatID := msg.ChatID

	links, err := h.uc.Scrapper.GetLinks(ctx, chatID)
	if err != nil {
		slog.Error("Error getting links", "chatID", chatID, "error", err)
		h.reply(chatID, "Произошла ошибка.")
		return
	}
	if len(links) == 0 {
		h.reply(chatID, "Тебе нечего удалять. У тебя не добавлена ни одна ссылка.")
		return
	}

	h.sm.ScrapperSM.SetStep(state.AwaitingUntrackLink)
	h.reply(chatID, "Отправьте ссылку для удаления (или /cancel для отмены).")
}

func (h *scrapperHandler) HandleUntrackLink(ctx context.Context, msg *domain.Message) {
	start := time.Now()
	defer func() {
		duration := time.Since(start).Milliseconds()
		metrics.BotCommandDuration.WithLabelValues("state", "awaiting_untrack_link").Observe(float64(duration))
	}()

	chatID := msg.ChatID
	link := msg.Text

	if !strings.HasPrefix(link, "http") {
		h.reply(chatID, "Некорректная ссылка. Попробуйте ещё раз или /cancel")
		return
	}

	err := h.uc.Scrapper.UntrackLink(ctx, chatID, link)
	if err != nil {
		if errors.Is(err, domain.ErrLinkNotFound) {
			h.reply(chatID, "Ссылка не найдена.")
		} else {
			slog.Error("Error scrapping link", "error", err)
		}
		return
	}
	h.sm.ScrapperSM.SetStep(state.Empty)
	h.reply(chatID, "Ссылка больше не отслеживается.")
}

func (h *scrapperHandler) List(_ context.Context, msg *domain.Message) {
	metrics.BotCommandRequests.WithLabelValues("/list").Inc()
	start := time.Now()
	defer func() {
		duration := time.Since(start).Milliseconds()
		metrics.BotCommandDuration.WithLabelValues("command", "/list").Observe(float64(duration))
	}()

	chatID := msg.ChatID
	h.sm.ScrapperSM.SetStep(state.AwaitingTagsForGetList)
	h.reply(chatID, "Введи теги через запятую (или отправь «-» для пропуска).\nМожешь отправить /cancel")
}

func (h *scrapperHandler) HandleAwaitingTagsForGetList(ctx context.Context, msg *domain.Message) {
	start := time.Now()
	defer func() {
		duration := time.Since(start).Milliseconds()
		metrics.BotCommandDuration.WithLabelValues("state", "awaiting_tags_for_get_list").Observe(float64(duration))
	}()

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

	links, err := h.uc.Scrapper.GetLinks(ctx, chatID)
	if err != nil {
		slog.Error("Error getting links", "error", err)
		h.reply(chatID, "Произошла ошибка.")
		return
	}

	if len(links) == 0 {
		h.reply(chatID, "У тебя нет отслеживаемых ссылок")
		return
	}

	// Фильтруем ссылки
	var filtered []domain.LinkResponse
	if len(tags) == 0 {
		filtered = links
	} else {
		for _, link := range links {
			for _, tag := range tags {
				if contains(link.Tags, tag) {
					filtered = append(filtered, link)
					break
				}
			}
		}
	}

	if len(filtered) == 0 {
		h.reply(chatID, "Нет ссылок, соответствующих указанным тегам.")
		return
	}

	var builder strings.Builder
	builder.WriteString("Твои отслеживаемые ссылки:\n")
	for _, link := range filtered {
		builder.WriteString(fmt.Sprintf("URL: %s\n", link.URL))
		if len(link.Tags) > 0 {
			builder.WriteString(fmt.Sprintf("Теги: %s\n", strings.Join(link.Tags, ", ")))
		}
		builder.WriteString("\n")
	}

	h.sm.ScrapperSM.SetStep(state.Empty)
	h.reply(chatID, builder.String())
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
