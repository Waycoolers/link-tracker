package usecases

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/agent/config"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/agent/domain"
)

type Grouper struct {
	cfg     *config.Config
	sender  domain.Sender
	mu      sync.Mutex
	batches map[int64][]*domain.ProcessedUpdate
	timers  map[int64]*time.Timer
}

func NewGrouper(cfg *config.Config, sender domain.Sender) *Grouper {
	return &Grouper{
		cfg:     cfg,
		sender:  sender,
		batches: make(map[int64][]*domain.ProcessedUpdate),
		timers:  make(map[int64]*time.Timer),
	}
}

func (g *Grouper) Add(ctx context.Context, update *domain.ProcessedUpdate) {
	windowDuration := time.Duration(g.cfg.WindowMs) * time.Millisecond

	for _, chatID := range update.TgChatIds {
		g.mu.Lock()
		g.batches[chatID] = append(g.batches[chatID], update)

		_, exists := g.timers[chatID]
		if !exists {
			g.timers[chatID] = time.AfterFunc(windowDuration, func() {
				g.compare(ctx, chatID)
			})
		}
		g.mu.Unlock()
	}
}

func (g *Grouper) compare(ctx context.Context, chatID int64) {
	g.mu.Lock()
	updates := g.batches[chatID]
	delete(g.batches, chatID)
	delete(g.timers, chatID)
	g.mu.Unlock()

	if len(updates) == 0 {
		return
	}

	if len(updates) == 1 {
		singleUpdate := *updates[0]
		singleUpdate.TgChatIds = []int64{chatID}
		err := g.sender.SendProcessedUpdate(ctx, &singleUpdate)
		if err != nil {
			slog.Error("Failed to send processed update", "error", err)
		}
		return
	}

	desc := ""
	maxPriority := LowPriority

	for i, u := range updates {
		desc += fmt.Sprintf("%d. %s\n", i+1, u.Description)

		if priorityWeights[u.Priority] > priorityWeights[maxPriority] {
			maxPriority = u.Priority
		}
	}

	groupedUpdate := &domain.ProcessedUpdate{
		ID:          updates[0].ID,
		URL:         updates[0].URL,
		Description: desc,
		TgChatIds:   []int64{chatID},
		Priority:    maxPriority,
	}

	err := g.sender.SendProcessedUpdate(ctx, groupedUpdate)
	if err != nil {
		slog.Error("Failed to send processed update", "error", err)
	}
}
