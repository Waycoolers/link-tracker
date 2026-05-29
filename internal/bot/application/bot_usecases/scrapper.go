package bot_usecases

import (
	"context"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/metrics"
)

type scrapperUseCase struct {
	userRepo       domain.UserRepo
	scrapperClient domain.ScrapperClient
}

func newScrapperUseCase(userRepo domain.UserRepo, scrapperClient domain.ScrapperClient) (*scrapperUseCase, error) {
	return &scrapperUseCase{userRepo: userRepo, scrapperClient: scrapperClient}, nil
}

func (uc *scrapperUseCase) AddLink(ctx context.Context, chatID int64, link string, tags []string, filters []string) error {
	start := time.Now()
	err := uc.scrapperClient.AddLink(ctx, chatID, link, tags, filters)
	duration := time.Since(start).Milliseconds()
	metrics.BotCommandDuration.WithLabelValues("scrapper_sync_api", "add_link").Observe(float64(duration))
	return err
}

func (uc *scrapperUseCase) UntrackLink(ctx context.Context, chatID int64, link string) error {
	start := time.Now()
	err := uc.scrapperClient.RemoveLink(ctx, chatID, link)
	duration := time.Since(start).Milliseconds()
	metrics.BotCommandDuration.WithLabelValues("scrapper_sync_api", "remove_link").Observe(float64(duration))
	return err
}

func (uc *scrapperUseCase) RegisterChatID(ctx context.Context, userID int64, chatID int64, name string, username string) error {
	user, err := uc.userRepo.FindByID(ctx, userID)
	if err != nil {
		return err
	}
	if user == nil {
		user = &domain.User{
			ChatID:   chatID,
			Name:     name,
			UserID:   userID,
			Username: username,
		}
		err = uc.userRepo.Save(ctx, user)
		if err != nil {
			return err
		}

		start := time.Now()
		err = uc.scrapperClient.RegisterChat(ctx, chatID)
		duration := time.Since(start).Milliseconds()
		metrics.BotCommandDuration.WithLabelValues("scrapper_sync_api", "register_chat").Observe(float64(duration))
		return err
	}
	return domain.ErrChatAlreadyExists
}

func (uc *scrapperUseCase) GetLinks(ctx context.Context, chatID int64) ([]domain.LinkResponse, error) {
	start := time.Now()
	links, err := uc.scrapperClient.GetLinks(ctx, chatID)
	duration := time.Since(start).Milliseconds()
	metrics.BotCommandDuration.WithLabelValues("scrapper_sync_api", "get_links").Observe(float64(duration))
	if err != nil {
		return nil, err
	}
	return links, nil
}
