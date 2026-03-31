package bot_usecases

import (
	"context"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/bot/commands"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/domain"
)

type baseUseCase struct {
	userRepo domain.UserRepo
}

func newBaseUseCase(userRepo domain.UserRepo) (*baseUseCase, error) {
	return &baseUseCase{userRepo: userRepo}, nil
}

func (uc *baseUseCase) Help(_ context.Context) (*[]domain.Command, error) {
	return &commands.Commands, nil
}

func (uc *baseUseCase) UnknownCommand(_ context.Context) (string, error) {
	text := "Я тебя не понимаю. Воспользуйся /help, чтобы посмотреть список доступных команд."
	return text, nil
}
