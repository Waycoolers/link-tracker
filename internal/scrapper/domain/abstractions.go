package domain

import (
	"context"
	"time"
)

type Repo interface {
	CreateChat(ctx context.Context, id int64) error
	DeleteChat(ctx context.Context, id int64) error
	AddLink(ctx context.Context, chatID int64, url string, tags, filters []string) (*TrackedLink, error)
	RemoveLink(ctx context.Context, chatID int64, url string) error
	GetLinks(ctx context.Context, chatID int64) ([]*TrackedLink, error)
	GetAllLinks(ctx context.Context) []*TrackedLink
	UpdateLastUpdated(ctx context.Context, url string, t time.Time) error
	GetChatsByLink(ctx context.Context, url string) []int64
}

type ServiceClient interface {
	FetchLastUpdated(ctx context.Context, repoURL string) (time.Time, error)
}
