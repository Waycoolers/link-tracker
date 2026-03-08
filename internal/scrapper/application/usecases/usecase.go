package usecases

import (
	"context"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/clients/github"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/clients/stackoverflow"
)

type UseCase struct {
	repo domain.Repo
	gh   *github.Client
	so   *stackoverflow.Client
}

func New(repo domain.Repo, gh *github.Client, so *stackoverflow.Client) *UseCase {
	return &UseCase{repo: repo, gh: gh, so: so}
}

func (uc *UseCase) RegisterChat(_ context.Context, chatID int64) error {
	return uc.repo.CreateChat(chatID)
}

func (uc *UseCase) DeleteChat(_ context.Context, chatID int64) error {
	return uc.repo.DeleteChat(chatID)
}

func (uc *UseCase) AddLink(_ context.Context, chatID int64, req domain.AddLinkRequest) (*domain.LinkResponse, error) {
	link, err := uc.repo.AddLink(chatID, req.Link, req.Tags, req.Filters)
	if err != nil {
		return nil, err
	}
	return &domain.LinkResponse{
		ID:      0, // можно генерировать ID, но пока можно 0
		URL:     link.URL,
		Tags:    link.Tags,
		Filters: link.Filters,
	}, nil
}

func (uc *UseCase) RemoveLink(_ context.Context, chatID int64, req domain.RemoveLinkRequest) (*domain.LinkResponse, error) {
	links, err := uc.repo.GetLinks(chatID)
	if err != nil {
		return nil, err
	}
	var found *domain.TrackedLink
	for _, l := range links {
		if l.URL == req.Link {
			found = l
			break
		}
	}
	if found == nil {
		return nil, domain.ErrLinkNotFound
	}
	err = uc.repo.RemoveLink(chatID, req.Link)
	if err != nil {
		return nil, err
	}
	return &domain.LinkResponse{
		ID:      0,
		URL:     found.URL,
		Tags:    found.Tags,
		Filters: found.Filters,
	}, nil
}

func (uc *UseCase) GetLinks(_ context.Context, chatID int64) (*domain.ListLinksResponse, error) {
	links, err := uc.repo.GetLinks(chatID)
	if err != nil {
		return nil, err
	}
	resp := &domain.ListLinksResponse{
		Links: make([]domain.LinkResponse, 0, len(links)),
		Size:  int32(len(links)),
	}
	for _, l := range links {
		resp.Links = append(resp.Links, domain.LinkResponse{
			ID:      0,
			URL:     l.URL,
			Tags:    l.Tags,
			Filters: l.Filters,
		})
	}
	return resp, nil
}

func (uc *UseCase) GetLinkUsers(_ context.Context, link *domain.TrackedLink) ([]int64, error) {
	url := link.URL
	chats := uc.repo.GetChatsByLink(url)
	if len(chats) == 0 {
		return nil, domain.ErrChatNotFound
	}
	return chats, nil
}
