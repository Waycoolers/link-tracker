package bot_usecases

import (
	"context"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/commands"
)

func (uc *UseCase) Help(_ context.Context) (*[]tgbotapi.BotCommand, error) {
	return &commands.Commands, nil
}
