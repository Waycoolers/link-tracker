package usecases

import (
	"context"
	"fmt"
	"strings"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
)

func (uc *UseCase) UpdateLastChecked(ctx context.Context, url string, t time.Time) error {
	return uc.linkRepo.UpdateLastChecked(ctx, url, t)
}

func (uc *UseCase) GetNewEvents(ctx context.Context, link *domain.TrackedLink) ([]domain.Event, error) {
	since := link.LastEventAt.UTC()
	var fetcher domain.ServiceClient
	if isGithub(link.URL) {
		fetcher = uc.gh
	} else if isStackOverflow(link.URL) {
		fetcher = uc.so
	} else {
		return nil, nil
	}

	events, err := fetcher.FetchEvents(ctx, link.URL, since)
	if err != nil {
		return nil, err
	}
	return events, nil
}

func (uc *UseCase) GetEventUpdate(ctx context.Context, link *domain.TrackedLink, event domain.Event) (*domain.LinkUpdate, error) {
	desc := formatEvent(event)

	chatIDs, err := uc.linkRepo.GetChatsByLink(ctx, link.URL)
	if err != nil {
		return nil, err
	}

	return &domain.LinkUpdate{
		ID:          0,
		URL:         link.URL,
		Description: desc,
		Author:      event.Author,
		TgChatIds:   chatIDs,
	}, nil
}

func (uc *UseCase) GetLinksBatch(ctx context.Context, limit, offset int) ([]*domain.TrackedLink, error) {
	return uc.linkRepo.GetLinksBatch(ctx, limit, offset)
}

func (uc *UseCase) UpdateLastEvent(ctx context.Context, url string, t time.Time) error {
	return uc.linkRepo.UpdateLastEvent(ctx, url, t)
}

func (uc *UseCase) GetChatsByLink(ctx context.Context, url string) ([]int64, error) {
	return uc.linkRepo.GetChatsByLink(ctx, url)
}

func isGithub(url string) bool {
	return strings.Contains(url, "github.com")
}

func isStackOverflow(url string) bool {
	return strings.Contains(url, "stackoverflow.com")
}

func formatEvent(e domain.Event) string {
	return fmt.Sprintf("🔔 %s: %s\nАвтор: %s\nВремя: %s\nПревью: %s",
		e.Type, e.Title, e.Author, e.CreatedAt.Format("2006-01-02 15:04"), e.Preview)
}
