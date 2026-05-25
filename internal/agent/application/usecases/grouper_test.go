package usecases

import (
	"context"
	"sync"
	"testing"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/agent/config"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/agent/domain"
)

type fixture2 struct {
	ctx     context.Context
	snd     domain.Sender
	grouper *Grouper
}

type mockSender struct {
	mu      *sync.Mutex
	updates []*domain.ProcessedUpdate
}

func (s *mockSender) SendProcessedUpdate(_ context.Context, update *domain.ProcessedUpdate) error {
	s.mu.Lock()
	s.updates = append(s.updates, update)
	s.mu.Unlock()
	return nil
}

func prepare2(t *testing.T, cfg *config.Config) fixture2 {
	t.Helper()

	ctx := context.Background()

	s := &mockSender{mu: &sync.Mutex{}, updates: make([]*domain.ProcessedUpdate, 0)}

	grouper := NewGrouper(cfg, s)

	return fixture2{ctx: ctx, snd: s, grouper: grouper}
}

func TestGrouper_ManyUpdates(t *testing.T) {
	cfg := &config.Config{
		LogLevel:               "",
		Brokers:                nil,
		RawTopic:               "",
		ProcessedTopic:         "",
		ConsumerGroup:          "",
		AIToken:                "",
		StopWords:              nil,
		ExcludedAuthors:        nil,
		MinLength:              0,
		SummarizationThreshold: 999999,
		HighKeywords:           []string{"high"},
		LowKeywords:            []string{"low"},
		WindowMs:               500,
		FaultTolerance:         nil,
	}
	f := prepare2(t, cfg)
	updates := []*domain.ProcessedUpdate{
		{
			ID:          0,
			URL:         "https://github.com/Repo/Test1",
			Description: "First update",
			TgChatIds:   []int64{123},
			Priority:    LowPriority,
		},
		{
			ID:          1,
			URL:         "https://github.com/Repo/Test2",
			Description: "Second update",
			TgChatIds:   []int64{123},
			Priority:    HighPriority,
		},
		{
			ID:          2,
			URL:         "https://github.com/Repo/Test3",
			Description: "Third update",
			TgChatIds:   []int64{123},
			Priority:    MediumPriority,
		},
	}

	for _, update := range updates {
		f.grouper.Add(f.ctx, update)
	}
	time.Sleep(1 * time.Second)

	receivedUpdates := f.snd.(*mockSender).updates
	if len(receivedUpdates) != 1 {
		t.Fatal("Expected one update")
	}
	if receivedUpdates[0].Priority != HighPriority {
		t.Error("Expected high priority")
	}
	expected := "1. First update\n2. Second update\n3. Third update\n"
	if receivedUpdates[0].Description != expected {
		t.Errorf("Expected:\n%s\nGot:\n%s", expected, receivedUpdates[0].Description)
	}
}

func TestGrouper_OneUpdate(t *testing.T) {
	cfg := &config.Config{
		LogLevel:               "",
		Brokers:                nil,
		RawTopic:               "",
		ProcessedTopic:         "",
		ConsumerGroup:          "",
		AIToken:                "",
		StopWords:              nil,
		ExcludedAuthors:        nil,
		MinLength:              0,
		SummarizationThreshold: 999999,
		HighKeywords:           []string{"high"},
		LowKeywords:            []string{"low"},
		WindowMs:               100,
		FaultTolerance:         nil,
	}
	f := prepare2(t, cfg)
	updates := []*domain.ProcessedUpdate{
		{
			ID:          0,
			URL:         "https://github.com/Repo/Test1",
			Description: "First update",
			TgChatIds:   []int64{123},
			Priority:    LowPriority,
		},
		{
			ID:          1,
			URL:         "https://github.com/Repo/Test2",
			Description: "Second update",
			TgChatIds:   []int64{123},
			Priority:    HighPriority,
		},
		{
			ID:          2,
			URL:         "https://github.com/Repo/Test3",
			Description: "Third update",
			TgChatIds:   []int64{123},
			Priority:    MediumPriority,
		},
	}

	for _, update := range updates {
		f.grouper.Add(f.ctx, update)
		time.Sleep(150 * time.Millisecond)
	}

	receivedUpdates := f.snd.(*mockSender).updates
	if len(receivedUpdates) != 3 {
		t.Fatal("Expected three updates")
	}
	if receivedUpdates[0].Priority != LowPriority {
		t.Error("Expected low priority in first update")
	}
	if receivedUpdates[1].Priority != HighPriority {
		t.Error("Expected high priority in second update")
	}
	if receivedUpdates[2].Priority != MediumPriority {
		t.Error("Expected medium priority in third update")
	}
	if receivedUpdates[0].Description != updates[0].Description {
		t.Errorf("Expected:\n%s\nGot:\n%s", updates[0].Description, receivedUpdates[0].Description)
	}
	if receivedUpdates[1].Description != updates[1].Description {
		t.Errorf("Expected:\n%s\nGot:\n%s", updates[1].Description, receivedUpdates[1].Description)
	}
	if receivedUpdates[2].Description != updates[2].Description {
		t.Errorf("Expected:\n%s\nGot:\n%s", updates[2].Description, receivedUpdates[2].Description)
	}
}
