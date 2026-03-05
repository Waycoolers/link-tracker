package bot_usecases

import (
	"context"
	"fmt"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
)

func (uc *UseCase) Start(ctx context.Context, userID int64, chatID int64, name string, username string) (string, error) {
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
