package bot_usecases

import (
	"context"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/domain"
)

type scrapperUseCase struct {
	userRepo       domain.UserRepo
	scrapperClient domain.ScrapperClient
}

func newScrapperUseCase(userRepo domain.UserRepo, scrapperClient domain.ScrapperClient) (*scrapperUseCase, error) {
	return &scrapperUseCase{userRepo: userRepo, scrapperClient: scrapperClient}, nil
}

func (uc *scrapperUseCase) AddLink(_ context.Context, chatID int64, link string, tags []string, filters []string) error {
	return uc.scrapperClient.AddLink(chatID, link, tags, filters)
}

func (uc *scrapperUseCase) UntrackLink(_ context.Context, chatID int64, link string) error {
	return uc.scrapperClient.RemoveLink(chatID, link)
}

func (uc *scrapperUseCase) RegisterChatID(ctx context.Context, userID int64, chatID int64) error {
	user, err := uc.userRepo.FindByID(ctx, userID)
	if err != nil {
		return err
	}
	if user == nil {
		return uc.scrapperClient.RegisterChat(chatID)
	}
	return nil
}

func (uc *scrapperUseCase) GetLinks(_ context.Context, chatID int64) ([]domain.LinkResponse, error) {
	links, err := uc.scrapperClient.GetLinks(chatID)
	if err != nil {
		return nil, err
	}
	return links, nil
}
