package memory

import (
	"context"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
)

type linkRepo struct {
	storage *storage
}

func (r *linkRepo) GetSubscriptionID(ctx context.Context, chatID int64, url string) (int64, error) {
	//TODO implement me
	panic("implement me")
}

func (r *linkRepo) AddLink(_ context.Context, chatID int64, url string, tags, filters []string) (*domain.TrackedLink, error) {
	r.storage.mu.Lock()
	defer r.storage.mu.Unlock()

	chat, ok := r.storage.chats[chatID]
	if !ok {
		return nil, domain.ErrChatNotFound
	}
	_, ok = chat.Links[url]
	if ok {
		return nil, domain.ErrLinkAlreadyExists
	}
	now := time.Now()
	link := &domain.TrackedLink{
		URL:         url,
		Tags:        tags,
		Filters:     filters,
		LastUpdated: now,
	}
	chat.Links[url] = link
	return link, nil
}

func (r *linkRepo) RemoveLink(_ context.Context, chatID int64, url string) error {
	r.storage.mu.Lock()
	defer r.storage.mu.Unlock()

	chat, ok := r.storage.chats[chatID]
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

func (r *linkRepo) GetLinks(_ context.Context, chatID int64) ([]*domain.TrackedLink, error) {
	r.storage.mu.RLock()
	defer r.storage.mu.RUnlock()

	chat, ok := r.storage.chats[chatID]
	if !ok {
		return nil, domain.ErrChatNotFound
	}
	links := make([]*domain.TrackedLink, 0, len(chat.Links))
	for _, link := range chat.Links {
		links = append(links, link)
	}
	return links, nil
}

func (r *linkRepo) GetAllLinks(_ context.Context) ([]*domain.TrackedLink, error) {
	r.storage.mu.RLock()
	defer r.storage.mu.RUnlock()

	var all []*domain.TrackedLink
	for _, chat := range r.storage.chats {
		for _, link := range chat.Links {
			all = append(all, link)
		}
	}
	return all, nil
}

func (r *linkRepo) UpdateLastUpdated(_ context.Context, url string, t time.Time) error {
	r.storage.mu.Lock()
	defer r.storage.mu.Unlock()

	for _, chat := range r.storage.chats {
		if link, ok := chat.Links[url]; ok {
			link.LastUpdated = t
			return nil
		}
	}
	return domain.ErrLinkNotFound
}

//func (r *repo) UpdateLastUpdated(_ context.Context, url string, t time.Time) error {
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

func (r *linkRepo) GetChatsByLink(_ context.Context, url string) ([]int64, error) {
	r.storage.mu.RLock()
	defer r.storage.mu.RUnlock()

	var chatIDs []int64
	for chatID, chat := range r.storage.chats {
		_, ok := chat.Links[url]
		if ok {
			chatIDs = append(chatIDs, chatID)
		}
	}
	return chatIDs, nil
}
