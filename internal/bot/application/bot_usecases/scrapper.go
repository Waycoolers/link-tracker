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

func (uc *scrapperUseCase) AddLink(ctx context.Context, chatID int64, link string, tags []string, filters []string) error {
	return uc.scrapperClient.AddLink(ctx, chatID, link, tags, filters)
}

func (uc *scrapperUseCase) UntrackLink(ctx context.Context, chatID int64, link string) error {
	return uc.scrapperClient.RemoveLink(ctx, chatID, link)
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
		return uc.scrapperClient.RegisterChat(ctx, chatID)
	}
	return domain.ErrChatAlreadyExists
}

func (uc *scrapperUseCase) GetLinks(ctx context.Context, chatID int64) ([]domain.LinkResponse, error) {
	links, err := uc.scrapperClient.GetLinks(ctx, chatID)
	if err != nil {
		return nil, err
	}
	return links, nil
}
