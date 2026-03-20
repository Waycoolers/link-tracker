package scheduler

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/robfig/cron/v3"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecases"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/config"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
)

func Start(ctx context.Context, cfg *config.Config, uc *usecases.UseCase) {
	c := cron.New()

	checkInterval := cfg.Scrapper.CheckInterval
	_, err := c.AddFunc(fmt.Sprintf("@every %ds", checkInterval), func() {
		checkAllLinks(ctx, uc, cfg.Scrapper.BotURL)
	})
	if err != nil {
		slog.Error("Failed to schedule cron job", "error", err)
		return
	}

	c.Start()
	slog.Info("Cron scheduler started", "schedule", fmt.Sprintf("every %d seconds", checkInterval))
}

func checkAllLinks(ctx context.Context, uc *usecases.UseCase, botURL string) {
	select {
	case <-ctx.Done():
		slog.Info("Scheduler stopped", "reason", ctx.Err())
		return
	default:
		links, err := uc.GetAllLinks(ctx)
		if err != nil {
			slog.Error("Failed to get all links", "error", err)
			return
		}
		for _, link := range links {
			updated, newTime, err := uc.CheckLink(ctx, link)
			if err != nil {
				slog.Error("Failed to check link", "url", link.URL, "error", err)
				continue
			}
			if updated {
				err = uc.UpdateLastUpdated(ctx, link.URL, newTime)
				if err != nil {
					slog.Error("Failed to update last updated", "url", link.URL, "error", err)
					continue
				}

				sendUpdate(ctx, botURL, uc, link)
			}
		}
	}
}

func sendUpdate(ctx context.Context, botURL string, uc *usecases.UseCase, link *domain.TrackedLink) {
	slog.Info("link updated", "url", link.URL)

	chatIds, err := uc.GetLinkUsers(ctx, link)
	if err != nil {
		slog.Error("Failed to get link users", "url", link.URL, "error", err)
		return
	}

	update := domain.LinkUpdate{
		ID:          0,
		URL:         link.URL,
		Description: "Ссылка обновлена!",
		TgChatIds:   chatIds,
	}
	data, _ := json.Marshal(update)

	_, err = http.Post(botURL+"/updates", "application/json", bytes.NewReader(data))
	if err != nil {
		slog.Error("Failed to send update", "url", link.URL, "error", err)
		return
	}
}
