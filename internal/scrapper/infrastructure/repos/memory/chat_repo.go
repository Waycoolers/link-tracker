package memory

import (
	"context"
	"sync"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
)

type chatData struct {
	ID    int64
	Links map[string]*domain.TrackedLink
}

type storage struct {
	mu    sync.RWMutex
	chats map[int64]*chatData
}

type chatRepo struct {
	storage *storage
}

func New() *domain.Repo {
	store := &storage{
		chats: make(map[int64]*chatData),
	}
	return &domain.Repo{
		ChatRepo: &chatRepo{storage: store},
		LinkRepo: &linkRepo{storage: store},
	}
}

func (r *chatRepo) CreateChat(_ context.Context, id int64) error {
	r.storage.mu.Lock()
	defer r.storage.mu.Unlock()

	_, ok := r.storage.chats[id]
	if ok {
		return domain.ErrChatAlreadyExists
	}
	r.storage.chats[id] = &chatData{ID: id, Links: make(map[string]*domain.TrackedLink)}
	return nil
}

func (r *chatRepo) DeleteChat(_ context.Context, id int64) error {
	r.storage.mu.Lock()
	defer r.storage.mu.Unlock()

	if _, ok := r.storage.chats[id]; !ok {
		return domain.ErrChatNotFound
	}
	delete(r.storage.chats, id)
	return nil
}

func (r *chatRepo) GetChatID(_ context.Context, chatID int64) (int64, error) {
	r.storage.mu.RLock()
	defer r.storage.mu.RUnlock()
	data, ok := r.storage.chats[chatID]
	if !ok {
		return 0, domain.ErrChatNotFound
	}
	return data.ID, nil
}

// UpdateChat Навряд ли будет использоваться
func (r *chatRepo) UpdateChat(_ context.Context, newID int64, chatID int64, _ time.Time) error {
	r.storage.mu.Lock()
	defer r.storage.mu.Unlock()
	data, ok := r.storage.chats[chatID]
	if !ok {
		return domain.ErrChatNotFound
	}
	r.storage.chats[newID] = &chatData{ID: newID, Links: data.Links}
	return nil
}
