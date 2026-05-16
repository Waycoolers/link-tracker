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

type ScrapperClient interface {
	RegisterChat(ctx context.Context, chatID int64) error
	DeleteChat(ctx context.Context, chatID int64) error
	AddLink(ctx context.Context, chatID int64, url string, tags, filters []string) error
	RemoveLink(ctx context.Context, chatID int64, url string) error
	GetLinks(ctx context.Context, chatID int64) ([]LinkResponse, error)
}

type UserRepo interface {
	Save(ctx context.Context, user *User) error
	FindByID(ctx context.Context, id int64) (*User, error)
}
