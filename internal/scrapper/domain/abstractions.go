package domain

import "time"

type Repo interface {
	CreateChat(id int64) error
	DeleteChat(id int64) error
	AddLink(chatID int64, url string, tags, filters []string) (*TrackedLink, error)
	RemoveLink(chatID int64, url string) error
	GetLinks(chatID int64) ([]*TrackedLink, error)
	GetAllLinks() []*TrackedLink
	UpdateLastUpdated(url string, t time.Time) error
	GetChatsByLink(url string) []int64
}
