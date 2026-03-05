package memory

import (
	"sync"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
)

type Chat struct {
	ID    int64
	Links map[string]*domain.TrackedLink // key = URL
}

type Repo struct {
	mu    sync.RWMutex
	chats map[int64]*Chat
}

func NewRepo() domain.Repo {
	return &Repo{
		chats: make(map[int64]*Chat),
	}
}

func (r *Repo) CreateChat(id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	_, ok := r.chats[id]
	if ok {
		return domain.ErrChatAlreadyExists
	}
	r.chats[id] = &Chat{ID: id, Links: make(map[string]*domain.TrackedLink)}
	return nil
}

func (r *Repo) DeleteChat(id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.chats[id]; !ok {
		return domain.ErrChatNotFound
	}
	delete(r.chats, id)
	return nil
}

func (r *Repo) AddLink(chatID int64, url string, tags, filters []string) (*domain.TrackedLink, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	chat, ok := r.chats[chatID]
	if !ok {
		return nil, domain.ErrChatNotFound
	}
	if _, ok := chat.Links[url]; ok {
		return nil, domain.ErrLinkAlreadyExists
	}
	link := &domain.TrackedLink{
		URL:         url,
		Tags:        tags,
		Filters:     filters,
		LastUpdated: time.Now(), // начальное значение
	}
	chat.Links[url] = link
	return link, nil
}

func (r *Repo) RemoveLink(chatID int64, url string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	chat, ok := r.chats[chatID]
	if !ok {
		return domain.ErrChatNotFound
	}
	if _, ok := chat.Links[url]; !ok {
		return domain.ErrLinkNotFound
	}
	delete(chat.Links, url)
	return nil
}

func (r *Repo) GetLinks(chatID int64) ([]*domain.TrackedLink, error) {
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

// GetAllLinks возвращает все ссылки из всех чатов (для планировщика)
func (r *Repo) GetAllLinks() []*domain.TrackedLink {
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

// UpdateLastUpdated обновляет дату последнего изменения ссылки
func (r *Repo) UpdateLastUpdated(url string, t time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	// нужно найти ссылку по URL во всех чатах
	for _, chat := range r.chats {
		if link, ok := chat.Links[url]; ok {
			link.LastUpdated = t
			return nil
		}
	}
	return domain.ErrLinkNotFound
}
