package bot_usecases

import (
	"context"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/commands"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
)

func (uc *UseCase) Help(_ context.Context) (*[]domain.Command, error) {
	return &commands.Commands, nil
}
