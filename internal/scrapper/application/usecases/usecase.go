package usecases

import (
	"context"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/metrics"
)

type UseCase struct {
	chatRepo domain.ChatRepo
	linkRepo domain.LinkRepo
	gh       domain.ServiceClient
	so       domain.ServiceClient
}

func New(chatRepo domain.ChatRepo, linkRepo domain.LinkRepo, gh domain.ServiceClient, so domain.ServiceClient) *UseCase {
	return &UseCase{chatRepo: chatRepo, linkRepo: linkRepo, gh: gh, so: so}
}

func (uc *UseCase) RegisterChat(ctx context.Context, chatID int64) error {
	start := time.Now()
	err := uc.chatRepo.CreateChat(ctx, chatID)
	duration := time.Since(start).Milliseconds()
	metrics.ScrapperRequestDuration.WithLabelValues("database", "chats").Observe(float64(duration))
	return err
}

func (uc *UseCase) DeleteChat(ctx context.Context, chatID int64) error {
	start := time.Now()
	err := uc.chatRepo.DeleteChat(ctx, chatID)
	duration := time.Since(start).Milliseconds()
	metrics.ScrapperRequestDuration.WithLabelValues("database", "chats").Observe(float64(duration))
	return err
}

func (uc *UseCase) AddLink(ctx context.Context, chatID int64, req domain.AddLinkRequest) (*domain.LinkResponse, error) {
	start := time.Now()
	link, err := uc.linkRepo.AddLink(ctx, chatID, req.Link, req.Tags, req.Filters)
	duration := time.Since(start).Milliseconds()
	metrics.ScrapperRequestDuration.WithLabelValues("database", "links").Observe(float64(duration))
	if err != nil {
		return nil, err
	}
	return &domain.LinkResponse{
		ID:      0,
		URL:     link.URL,
		Tags:    link.Tags,
		Filters: link.Filters,
	}, nil
}

func (uc *UseCase) RemoveLink(ctx context.Context, chatID int64, req domain.RemoveLinkRequest) (*domain.LinkResponse, error) {
	start := time.Now()
	links, err := uc.linkRepo.GetLinks(ctx, chatID)
	duration := time.Since(start).Milliseconds()
	metrics.ScrapperRequestDuration.WithLabelValues("database", "links").Observe(float64(duration))
	if err != nil {
		return nil, err
	}
	var found *domain.TrackedLink
	for _, l := range links {
		if l.URL == req.Link {
			found = l
			break
		}
	}
	if found == nil {
		return nil, domain.ErrLinkNotFound
	}
	start = time.Now()
	err = uc.linkRepo.RemoveLink(ctx, chatID, req.Link)
	duration = time.Since(start).Milliseconds()
	metrics.ScrapperRequestDuration.WithLabelValues("database", "links").Observe(float64(duration))
	if err != nil {
		return nil, err
	}
	return &domain.LinkResponse{
		ID:      0,
		URL:     found.URL,
		Tags:    found.Tags,
		Filters: found.Filters,
	}, nil
}

func (uc *UseCase) GetLinks(ctx context.Context, chatID int64) (*domain.ListLinksResponse, error) {
	start := time.Now()
	links, err := uc.linkRepo.GetLinks(ctx, chatID)
	duration := time.Since(start).Milliseconds()
	metrics.ScrapperRequestDuration.WithLabelValues("database", "links").Observe(float64(duration))
	if err != nil {
		return nil, err
	}
	resp := &domain.ListLinksResponse{
		Links: make([]domain.LinkResponse, 0, len(links)),
		Size:  int32(len(links)),
	}
	for _, l := range links {
		resp.Links = append(resp.Links, domain.LinkResponse{
			ID:      0,
			URL:     l.URL,
			Tags:    l.Tags,
			Filters: l.Filters,
		})
	}
	return resp, nil
}

func (uc *UseCase) GetLinkUsers(ctx context.Context, link *domain.TrackedLink) ([]int64, error) {
	url := link.URL
	start := time.Now()
	chats, err := uc.linkRepo.GetChatsByLink(ctx, url)
	duration := time.Since(start).Milliseconds()
	metrics.ScrapperRequestDuration.WithLabelValues("database", "subscriptions").Observe(float64(duration))
	if err != nil {
		return nil, err
	}
	if len(chats) == 0 {
		return nil, domain.ErrChatNotFound
	}
	return chats, nil
}
