package bot_usecases

import (
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/domain"
)

type UseCase struct {
	Base     *baseUseCase
	Scrapper *scrapperUseCase
}

func New(userRepo domain.UserRepo, scrapperClient domain.ScrapperClient) (*UseCase, error) {
	base, err := newBaseUseCase(userRepo)
	if err != nil {
		return nil, err
	}
	track, err := newScrapperUseCase(userRepo, scrapperClient)
	if err != nil {
		return nil, err
	}
	return &UseCase{Base: base, Scrapper: track}, nil
}
