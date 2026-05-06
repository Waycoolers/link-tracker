package scheduler_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecases"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/config"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/repos/memory"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/sender"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/scheduler"
	ftconfig "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/fault_tolerance/config"
)

type mockServiceClient struct {
	events map[string][]domain.Event
}

func (s *mockServiceClient) FetchEvents(_ context.Context, resourceURL string, _ time.Time) ([]domain.Event, error) {
	events, ok := s.events[resourceURL]
	if ok {
		return events, nil
	}
	return []domain.Event{}, nil
}

func (s *mockServiceClient) FetchLastUpdated(_ context.Context, repoURL string) (time.Time, error) {
	if repoURL == "https://github.com/Repo/Test2" {
		t := time.Date(2007, time.January, 1, 12, 0, 0, 0, time.UTC)
		return t, nil
	}
	t := time.Date(2007, time.January, 2, 12, 0, 0, 0, time.UTC)
	return t, nil
}

type testFixture struct {
	mu            sync.Mutex
	ctx           context.Context
	repo          *domain.Repo
	botServer     *httptest.Server
	ghServer      *httptest.Server
	soServer      *httptest.Server
	notifications []domain.LinkUpdate
	scheduler     *scheduler.Scheduler
	cleanup       func()
}

func prepareBase(t *testing.T) *testFixture {
	t.Helper()

	events := map[string][]domain.Event{
		"https://github.com/Repo/Test1": {
			{
				Title:     "Test Issue 1",
				Author:    "user1",
				CreatedAt: time.Date(2007, time.January, 2, 12, 0, 0, 0, time.UTC),
				Preview:   "Preview of test issue",
				Type:      "issue",
			},
		},
		"https://github.com/Repo/Test2": {
			{
				Title:     "Test Issue 2",
				Author:    "user2",
				CreatedAt: time.Date(2007, time.January, 2, 12, 0, 0, 0, time.UTC),
				Preview:   "Another preview",
				Type:      "pull_request",
			},
		},
	}

	ghClient := &mockServiceClient{events: events}
	soClient := &mockServiceClient{events: make(map[string][]domain.Event)}

	allRepos := memory.New()

	uc := usecases.New(allRepos.ChatRepo, allRepos.LinkRepo, ghClient, soClient)

	ctx := context.Background()

	fixture := &testFixture{
		mu:   sync.Mutex{},
		ctx:  ctx,
		repo: allRepos,
	}

	fixture.botServer = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/updates" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		defer func(Body io.ReadCloser) {
			err = Body.Close()
			if err != nil {
				return
			}
		}(r.Body)

		var update domain.LinkUpdate
		err = json.Unmarshal(body, &update)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		fixture.mu.Lock()
		fixture.notifications = append(fixture.notifications, update)
		fixture.mu.Unlock()

		w.WriteHeader(http.StatusOK)
	}))
	ftCfg := &ftconfig.Config{
		HTTPTimeout: 5 * time.Second,
		Retry: &ftconfig.RetryConfig{
			RetriesCount: 5,
			RetriesDelay: 10 * time.Millisecond,
			Retryable:    []int{500},
		},
		CB: &ftconfig.CBConfig{
			Name:                 "test",
			MaxRequests:          10,
			Interval:             5 * time.Second,
			Timeout:              5 * time.Second,
			MinimumRequiredCalls: 5,
			FailureRateThreshold: 0.5,
		},
		RL: &ftconfig.RLConfig{
			Frequency: 10,
			BurstSize: 20,
		},
	}
	cfg := &config.ScrapperConfig{
		BotURL:         fixture.botServer.URL,
		CheckInterval:  1,
		BatchSize:      50,
		WorkersCount:   5,
		FaultTolerance: ftCfg,
	}

	httpSender := sender.NewHTTPSender(fixture.botServer.URL, cfg.FaultTolerance)

	fixture.scheduler = scheduler.New(cfg, uc, httpSender)

	fixture.cleanup = func() {
		fixture.botServer.Close()
		fixture.scheduler.Stop()
	}

	return fixture
}

func TestCheckAllLinks_SendsUpdateOnlyToSubscribers(t *testing.T) {
	// Arrange
	fixture := prepareBase(t)
	defer fixture.cleanup()

	link1 := "https://github.com/Repo/Test1"
	link2 := "https://github.com/Repo/Test2"
	ctx := fixture.ctx

	err := fixture.repo.ChatRepo.CreateChat(ctx, 0)
	if err != nil {
		t.Fatal(err)
	}
	err = fixture.repo.ChatRepo.CreateChat(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	err = fixture.repo.ChatRepo.CreateChat(ctx, 2)
	if err != nil {
		t.Fatal(err)
	}

	_, err = fixture.repo.LinkRepo.AddLink(ctx, 0, link1, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	_, err = fixture.repo.LinkRepo.AddLink(ctx, 1, link1, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	_, err = fixture.repo.LinkRepo.AddLink(ctx, 2, link2, nil, nil)
	if err != nil {
		t.Fatal(err)
	}

	pastTime := time.Date(2007, time.January, 1, 12, 0, 0, 0, time.UTC)

	err = fixture.repo.LinkRepo.UpdateLastEvent(ctx, link1, pastTime)
	if err != nil {
		t.Fatal(err)
	}
	err = fixture.repo.LinkRepo.UpdateLastEvent(ctx, link2, pastTime)
	if err != nil {
		t.Fatal(err)
	}

	//Act
	fixture.scheduler.Start(ctx)
	err = fixture.waitForNotifications(3, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}

	//Assert
	expectedCount := 3
	if len(fixture.notifications) != expectedCount {
		t.Errorf("got %d notifications, want %d", len(fixture.notifications), expectedCount)
	}
}

func (f *testFixture) waitForNotifications(expected int, timeout time.Duration) error {
	deadline := time.After(timeout)
	for {
		select {
		case <-deadline:
			f.mu.Lock()
			n := len(f.notifications)
			f.mu.Unlock()
			return fmt.Errorf("timeout waiting for %d notifications, got %d", expected, n)
		default:
			f.mu.Lock()
			n := len(f.notifications)
			f.mu.Unlock()
			if n >= expected {
				return nil
			}
			time.Sleep(100 * time.Millisecond)
		}
	}
}
