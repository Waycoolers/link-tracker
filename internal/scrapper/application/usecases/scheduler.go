package usecases

import (
	"context"
	"strings"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
)

func (uc *UseCase) GetAllLinks(ctx context.Context) ([]*domain.TrackedLink, error) {
	links, err := uc.linkRepo.GetAllLinks(ctx)
	if err != nil {
		return nil, err
	}
	return links, nil
}

func (uc *UseCase) UpdateLastUpdated(ctx context.Context, url string, t time.Time) error {
	return uc.linkRepo.UpdateLastUpdated(ctx, url, t)
}

func (uc *UseCase) CheckLink(ctx context.Context, link *domain.TrackedLink) (bool, time.Time, error) {
	var last time.Time
	var err error
	if isGithub(link.URL) {
		last, err = uc.gh.FetchLastUpdated(ctx, link.URL)
	} else if isStackOverflow(link.URL) {
		last, err = uc.so.FetchLastUpdated(ctx, link.URL)
	} else {
		return false, time.Time{}, nil
	}
	if err != nil {
		return false, time.Time{}, err
	}
	if last.After(link.LastUpdated) {
		return true, last, nil
	}
	return false, last, nil
}

func isGithub(url string) bool {
	return strings.Contains(url, "github.com")
}

func isStackOverflow(url string) bool {
	return strings.Contains(url, "stackoverflow.com")
}
