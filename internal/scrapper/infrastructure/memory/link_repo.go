package memory

import (
	"context"
	"sync"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
)

type Chat struct {
	ID    int64
	Links map[string]*domain.TrackedLink
}

type Repo struct {
	mu    sync.RWMutex
	chats map[int64]*Chat
}

func New() domain.Repo {
	return &Repo{
		chats: make(map[int64]*Chat),
	}
}

func (r *Repo) CreateChat(_ context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	_, ok := r.chats[id]
	if ok {
		return domain.ErrChatAlreadyExists
	}
	r.chats[id] = &Chat{ID: id, Links: make(map[string]*domain.TrackedLink)}
	return nil
}

func (r *Repo) DeleteChat(_ context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.chats[id]; !ok {
		return domain.ErrChatNotFound
	}
	delete(r.chats, id)
	return nil
}

func (r *Repo) AddLink(_ context.Context, chatID int64, url string, tags, filters []string) (*domain.TrackedLink, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	chat, ok := r.chats[chatID]
	if !ok {
		return nil, domain.ErrChatNotFound
	}
	_, ok = chat.Links[url]
	if ok {
		return nil, domain.ErrLinkAlreadyExists
	}
	link := &domain.TrackedLink{
		URL:         url,
		Tags:        tags,
		Filters:     filters,
		LastUpdated: time.Now(),
	}
	chat.Links[url] = link
	return link, nil
}

func (r *Repo) RemoveLink(_ context.Context, chatID int64, url string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	chat, ok := r.chats[chatID]
	if !ok {
		return domain.ErrChatNotFound
	}
	_, ok = chat.Links[url]
	if !ok {
		return domain.ErrLinkNotFound
	}
	delete(chat.Links, url)
	return nil
}

func (r *Repo) GetLinks(_ context.Context, chatID int64) ([]*domain.TrackedLink, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	chat, ok := r.chats[chatID]
	if !ok {
		return nil, domain.ErrChatNotFound
	}
	links := make([]*domain.TrackedLink, 0, len(chat.Links))
	for _, link := range chat.Links {
		links = append(links, link)
	}
	return links, nil
}

func (r *Repo) GetAllLinks(_ context.Context) []*domain.TrackedLink {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var all []*domain.TrackedLink
	for _, chat := range r.chats {
		for _, link := range chat.Links {
			all = append(all, link)
		}
	}
	return all
}

func (r *Repo) UpdateLastUpdated(_ context.Context, url string, t time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, chat := range r.chats {
		if link, ok := chat.Links[url]; ok {
			link.LastUpdated = t
			return nil
		}
	}
	return domain.ErrLinkNotFound
}

//func (r *Repo) UpdateLastUpdated(_ context.Context, url string, t time.Time) error {
//	r.mu.Lock()
//	defer r.mu.Unlock()
//
//	updated := false
//	for _, chat := range r.chats {
//		if link, ok := chat.Links[url]; ok {
//			link.LastUpdated = t
//			updated = true
//		}
//	}
//
//	if !updated {
//		return domain.ErrLinkNotFound
//	}
//	return nil
//}

func (r *Repo) GetChatsByLink(_ context.Context, url string) []int64 {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var chatIDs []int64
	for chatID, chat := range r.chats {
		_, ok := chat.Links[url]
		if ok {
			chatIDs = append(chatIDs, chatID)
		}
	}
	return chatIDs
}
