package domain

import (
	"context"
)

type BotClient interface {
	SendMessage(chatID int64, text string) error
	StopReceivingUpdates()
	GetUpdatesChan() <-chan Update
	SetCommands(commands []Command) error
}

type UserRepo interface {
	Save(ctx context.Context, user *User) error
	FindByID(ctx context.Context, id int64) (*User, error)
}
