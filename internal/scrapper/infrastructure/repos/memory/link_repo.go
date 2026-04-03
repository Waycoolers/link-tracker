package memory

import (
	"context"
	"crypto/md5"
	"encoding/binary"
	"sort"
	"strconv"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
)

type linkRepo struct {
	storage *storage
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
		LastChecked: now,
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

func (r *linkRepo) UpdateLastChecked(_ context.Context, url string, t time.Time) error {
	r.storage.mu.Lock()
	defer r.storage.mu.Unlock()

	for _, chat := range r.storage.chats {
		if link, ok := chat.Links[url]; ok {
			link.LastChecked = t
			return nil
		}
	}
	return domain.ErrLinkNotFound
}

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

func (r *linkRepo) GetSubscriptionID(_ context.Context, chatID int64, url string) (int64, error) {
	r.storage.mu.RLock()
	defer r.storage.mu.RUnlock()

	chat, ok := r.storage.chats[chatID]
	if !ok {
		return 0, domain.ErrChatNotFound
	}
	_, ok = chat.Links[url]
	if !ok {
		return 0, domain.ErrSubscriptionNotFound
	}

	hash := md5.Sum([]byte(strconv.FormatInt(chatID, 10) + url))
	id := int64(binary.BigEndian.Uint64(hash[:8]))
	return id, nil
}

func (r *linkRepo) GetLinksBatch(_ context.Context, limit int, offset int) ([]*domain.TrackedLink, error) {
	r.storage.mu.RLock()
	defer r.storage.mu.RUnlock()

	var all []*domain.TrackedLink
	for _, chat := range r.storage.chats {
		for _, link := range chat.Links {
			all = append(all, link)
		}
	}
	sort.Slice(all, func(i, j int) bool {
		return all[i].URL < all[j].URL
	})
	start := offset
	end := offset + limit
	if start > len(all) {
		return []*domain.TrackedLink{}, nil
	}
	if end > len(all) {
		end = len(all)
	}
	return all[start:end], nil
}

func (r *linkRepo) UpdateLastEvent(_ context.Context, url string, t time.Time) error {
	r.storage.mu.Lock()
	defer r.storage.mu.Unlock()

	for _, chat := range r.storage.chats {
		if link, ok := chat.Links[url]; ok {
			link.LastEventAt = t
			return nil
		}
	}
	return domain.ErrLinkNotFound
}
