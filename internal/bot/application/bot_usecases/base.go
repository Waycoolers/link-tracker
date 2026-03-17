package bot_usecases

import (
	"context"
	"fmt"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/bot/commands"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/domain"
)

type baseUseCase struct {
	userRepo domain.UserRepo
}

func newBaseUseCase(userRepo domain.UserRepo) (*baseUseCase, error) {
	return &baseUseCase{userRepo: userRepo}, nil
}

func (uc *baseUseCase) Start(ctx context.Context, userID int64, chatID int64, name string, username string) (string, error) {
	user, _ := uc.userRepo.FindByID(ctx, userID)
	if user != nil {
		return fmt.Sprintf("С возвращением, %s!", user.Name), nil
	}

	newUser := &domain.User{
		UserID:   userID,
		Name:     name,
		Username: username,
		ChatID:   chatID,
	}

	if er := uc.userRepo.Save(ctx, newUser); er != nil {
		return "", er
	}
	return "Добро пожаловать в бота! Используй /help для списка команд.", nil
}

func (uc *baseUseCase) Help(_ context.Context) (*[]domain.Command, error) {
	return &commands.Commands, nil
}

func (uc *baseUseCase) UnknownCommand(_ context.Context) (string, error) {
	text := "Я тебя не понимаю. Воспользуйся /help, чтобы посмотреть список доступных команд."
	return text, nil
}
