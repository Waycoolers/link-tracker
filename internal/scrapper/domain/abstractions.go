package domain

import (
	"context"
	"time"
)

type ChatRepo interface {
	CreateChat(ctx context.Context, chatID int64) error
	DeleteChat(ctx context.Context, chatID int64) error
	GetChatID(ctx context.Context, chatID int64) (int64, error)
	UpdateChat(ctx context.Context, newID int64, chatID int64, createdAt time.Time) error
}

type LinkRepo interface {
	AddLink(ctx context.Context, chatID int64, url string, tags, filters []string) (*TrackedLink, error)
	RemoveLink(ctx context.Context, chatID int64, url string) error
	GetLinks(ctx context.Context, chatID int64) ([]*TrackedLink, error)
	UpdateLastChecked(ctx context.Context, url string, t time.Time) error
	GetChatsByLink(ctx context.Context, url string) ([]int64, error)
	GetSubscriptionID(ctx context.Context, chatID int64, url string) (int64, error)
	GetLinksBatch(ctx context.Context, limit int, offset int) ([]*TrackedLink, error)
	UpdateLastEvent(ctx context.Context, url string, t time.Time) error
}

type TagRepo interface {
	AddTag(ctx context.Context, subscriptionID int64, tag string) error
	RemoveTag(ctx context.Context, subscriptionID int64, tag string) error
	GetTags(ctx context.Context, subscriptionID int64) ([]string, error)
	ReplaceTags(ctx context.Context, subscriptionID int64, tags []string) error
}

type ServiceClient interface {
	FetchLastUpdated(ctx context.Context, repoURL string) (time.Time, error)
	FetchEvents(ctx context.Context, resourceURL string, since time.Time) ([]Event, error)
}

type UpdateSender interface {
	SendUpdate(ctx context.Context, update LinkUpdate) error
}

type CacheDB interface {
	Get(ctx context.Context, key string) (string, error)
	Put(ctx context.Context, key string, val string) error
	Delete(ctx context.Context, key string) error
}
