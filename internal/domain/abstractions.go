package domain

import (
	"context"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type BotClient interface {
	SendMessage(chatID int64, text string) error
	StopReceivingUpdates()
	GetUpdatesChan() <-chan tgbotapi.Update
	SetCommands(commands []tgbotapi.BotCommand) error
}

type UserRepo interface {
	Save(ctx context.Context, user *User) error
	FindByID(ctx context.Context, id int64) (*User, error)
}
