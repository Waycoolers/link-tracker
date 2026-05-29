package scheduler

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/robfig/cron/v3"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecases"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/config"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/metrics"
)

type Scheduler struct {
	cron   *cron.Cron
	cfg    *config.ScrapperConfig
	uc     *usecases.UseCase
	sender domain.UpdateSender
}

func New(cfg *config.ScrapperConfig, uc *usecases.UseCase, sender domain.UpdateSender) *Scheduler {
	return &Scheduler{
		cfg:    cfg,
		uc:     uc,
		sender: sender,
	}
}

func (s *Scheduler) Start(ctx context.Context) {
	s.cron = cron.New()
	checkInterval := s.cfg.CheckInterval
	_, err := s.cron.AddFunc(fmt.Sprintf("@every %ds", checkInterval), func() {
		s.processAllLinks(ctx)
	})
	if err != nil {
		slog.Error("Failed to schedule cron job", "error", err)
		return
	}
	s.cron.Start()
	slog.Info("Cron scheduler started", "schedule", fmt.Sprintf("every %d seconds", checkInterval))
}

func (s *Scheduler) Stop() {
	if s.cron != nil {
		slog.Info("Shutting down scheduler...")
		s.cron.Stop()
	}
}

func (s *Scheduler) processAllLinks(ctx context.Context) {
	batchSize := s.cfg.BatchSize
	workers := s.cfg.WorkersCount
	offset := 0

	countGHLinks := 0
	countSOLinks := 0

	for {
		links, err := s.uc.GetLinksBatch(ctx, batchSize, offset)
		if err != nil {
			slog.Error("Failed to get links batch", "error", err, "offset", offset)
			break
		}
		if len(links) == 0 {
			break
		}
		for _, link := range links {
			if strings.Contains(link.URL, "github.com") {
				countGHLinks++
			}
			if strings.Contains(link.URL, "stackoverflow.com") {
				countSOLinks++
			}
		}
		s.processBatch(ctx, links, workers)
		offset += len(links)
	}

	metrics.LinksOnTrack.WithLabelValues("github.com").Set(float64(countGHLinks))
	metrics.LinksOnTrack.WithLabelValues("stackoverflow.com").Set(float64(countSOLinks))
}

func (s *Scheduler) processBatch(ctx context.Context, links []*domain.TrackedLink, workers int) {
	var wg sync.WaitGroup
	linkCh := make(chan *domain.TrackedLink, len(links))
	errCh := make(chan string, len(links))

	for i := 0; i < workers; i++ {
		wg.Go(func() {
			for link := range linkCh {
				err := s.processLink(ctx, link)
				if err != nil {
					errCh <- link.URL
				}
			}
		})
	}

	for _, link := range links {
		linkCh <- link
	}
	close(linkCh)
	wg.Wait()
	close(errCh)

	var errUrls []string
	for e := range errCh {
		errUrls = append(errUrls, e)
	}

	for _, url := range errUrls {
		chatIDs, getErr := s.uc.GetChatsByLink(ctx, url)
		if getErr != nil {
			slog.Error("Failed to get chats for error report", "url", url, "error", getErr)
			continue
		}
		if len(chatIDs) == 0 {
			continue
		}
		reportUpdate := domain.LinkUpdate{
			URL:         url,
			Description: "Не удалось проверить ссылку. Повторная попытка будет выполнена позже.",
			TgChatIds:   chatIDs,
		}
		sendErr := s.sender.SendUpdate(ctx, reportUpdate)
		if sendErr != nil {
			slog.Error("Failed to send error report", "url", url, "error", sendErr)
		}
	}
}

func (s *Scheduler) processLink(ctx context.Context, link *domain.TrackedLink) error {
	events, err := s.uc.GetNewEvents(ctx, link)
	if err != nil {
		slog.Error("Failed to get new events", "url", link.URL, "error", err)
		err2 := s.uc.UpdateLastChecked(ctx, link.URL, time.Now())
		if err2 != nil {
			slog.Error("Failed to update last_checked_at after error", "url", link.URL, "error", err2)
		}
		return err
	}
	slog.Info("processLink: events found", "url", link.URL, "count", len(events))
	if len(events) == 0 {
		err = s.uc.UpdateLastChecked(ctx, link.URL, time.Now())
		if err != nil {
			slog.Error("Failed to update last_checked_at", "url", link.URL, "error", err)
		}
		return err
	}

	maxTime := maxEventTime(events)
	err = s.uc.UpdateLastEvent(ctx, link.URL, maxTime)
	if err != nil {
		slog.Error("Failed to update last_event_at", "url", link.URL, "error", err)
	}

	for _, ev := range events {
		update, err := s.uc.GetEventUpdate(ctx, link, ev)
		if err != nil {
			slog.Error("Failed to create event update", "url", link.URL, "error", err)
			continue
		}
		err = s.sender.SendUpdate(ctx, *update)
		if err != nil {
			slog.Error("Failed to send update", "url", link.URL, "error", err)
			return err
		}
	}

	err = s.uc.UpdateLastChecked(ctx, link.URL, time.Now())
	if err != nil {
		slog.Error("Failed to update last_checked_at", "url", link.URL, "error", err)
	}
	return nil
}

func maxEventTime(events []domain.Event) time.Time {
	if len(events) == 0 {
		return time.Time{}
	}
	maxTime := events[0].CreatedAt
	for _, e := range events[1:] {
		if e.CreatedAt.After(maxTime) {
			maxTime = e.CreatedAt
		}
	}
	return maxTime
}
