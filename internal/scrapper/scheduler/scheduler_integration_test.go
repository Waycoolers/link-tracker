package scheduler_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/doug-martin/goqu/v9"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecases"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/config"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/clients/github"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/clients/stackoverflow"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/repos/orm"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/repos/sql"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/sender"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/scheduler"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/testhelpers"
	ftconfig "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/fault_tolerance/config"
)

func prepareIntegration(t *testing.T, accessType string, ghHandler http.HandlerFunc, soHandler http.HandlerFunc) *testFixture {
	t.Helper()

	fixture := &testFixture{mu: sync.Mutex{}, ctx: context.Background()}

	dsn, cleanup := testhelpers.StartPostgresContainer(fixture.ctx, t)

	pool, err := pgxpool.New(fixture.ctx, dsn)
	if err != nil {
		t.Fatalf("failed to connect to database: %v", err)
	}

	var repo *domain.Repo
	switch accessType {
	case "SQL":
		repo = sql.New(pool)
	case "ORM":
		sqlDB := stdlib.OpenDBFromPool(pool)
		goquDB := goqu.New("postgres", sqlDB)
		repo = orm.New(goquDB)
	default:
		t.Fatalf("invalid access type: %s", accessType)
	}
	fixture.repo = repo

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

	fixture.ghServer = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if ghHandler != nil {
			ghHandler(w, r)
		} else {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte("[]"))
		}
	}))
	fixture.soServer = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if soHandler != nil {
			soHandler(w, r)
		} else {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"items":[]}`))
		}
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

	ghClient := github.NewClientWithBaseUrl(fixture.ghServer.URL, "", ftCfg)
	soClient := stackoverflow.NewClientWithBaseUrl(fixture.soServer.URL, "", ftCfg)

	cfg := &config.ScrapperConfig{
		BotURL:         fixture.botServer.URL,
		CheckInterval:  1,
		BatchSize:      3,
		WorkersCount:   2,
		FaultTolerance: ftCfg,
	}

	httpSender := sender.NewHTTPSender(fixture.botServer.URL, cfg.FaultTolerance)
	uc := usecases.New(repo.ChatRepo, repo.LinkRepo, ghClient, soClient)
	fixture.scheduler = scheduler.New(cfg, uc, httpSender)

	fixture.cleanup = func() {
		fixture.scheduler.Stop()
		fixture.botServer.Close()
		fixture.soServer.Close()
		fixture.ghServer.Close()
		pool.Close()
		cleanup()
	}
	return fixture
}

func prepareLink(t *testing.T, url string, chatID int64, fixture *testFixture) error {
	t.Helper()

	err := fixture.repo.ChatRepo.CreateChat(fixture.ctx, chatID)
	if err != nil {
		return err
	}
	_, err = fixture.repo.LinkRepo.AddLink(fixture.ctx, chatID, url, nil, nil)
	if err != nil {
		return err
	}

	pastTime := time.Date(2007, time.January, 1, 12, 0, 0, 0, time.UTC)
	err = fixture.repo.LinkRepo.UpdateLastEvent(fixture.ctx, url, pastTime)
	if err != nil {
		return err
	}
	return nil
}

func TestIntegration_GithubIssue(t *testing.T) {
	ghHandler := func(w http.ResponseWriter, r *http.Request) {
		issue := []map[string]any{
			{
				"title":        "Integration Test Issue",
				"user":         map[string]string{"login": "test"},
				"created_at":   time.Now().UTC().Format(time.RFC3339),
				"body":         "Test body",
				"pull_request": nil,
			},
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(issue)
	}

	accessTypes := []string{"SQL", "ORM"}

	for _, accessType := range accessTypes {
		// Arrange
		fixture := prepareIntegration(t, accessType, ghHandler, nil)

		link := "https://github.com/Repo/Test"
		chatID := int64(123)
		err := prepareLink(t, link, chatID, fixture)
		if err != nil {
			t.Fatal(err)
		}

		//Act
		fixture.scheduler.Start(fixture.ctx)
		err = fixture.waitForNotifications(1, 5*time.Second)
		if err != nil {
			t.Fatal(err)
		}

		//Assert
		notifications := fixture.getNotifications()
		if len(notifications) != 1 {
			t.Errorf("got %d notifications, want %d", len(fixture.notifications), 1)
		}
		description := notifications[0].Description
		if !strings.Contains(description, "Integration Test Issue") {
			t.Error("missing title")
		}
		if !strings.Contains(description, "Test body") {
			t.Error("missing body")
		}
		if !strings.Contains(description, "test") {
			t.Error("missing author")
		}

		fixture.cleanup()
	}
}

func TestIntegration_GithubIssue_WithLongBody(t *testing.T) {
	ghHandler := func(w http.ResponseWriter, r *http.Request) {
		longBody := strings.Repeat("Very very very long body", 100)
		issue := []map[string]any{
			{
				"title":        "Integration Test Issue",
				"user":         map[string]string{"login": "test"},
				"created_at":   time.Now().UTC().Format(time.RFC3339),
				"body":         longBody,
				"pull_request": nil,
			},
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(issue)
	}

	accessTypes := []string{"SQL", "ORM"}

	for _, accessType := range accessTypes {
		// Arrange
		fixture := prepareIntegration(t, accessType, ghHandler, nil)

		link := "https://github.com/Repo/Test"
		chatID := int64(123)
		err := prepareLink(t, link, chatID, fixture)
		if err != nil {
			t.Fatal(err)
		}

		//Act
		fixture.scheduler.Start(fixture.ctx)
		err = fixture.waitForNotifications(1, 5*time.Second)
		if err != nil {
			t.Fatal(err)
		}

		//Assert
		notifications := fixture.getNotifications()
		if len(notifications) != 1 {
			t.Errorf("got %d notifications, want %d", len(fixture.notifications), 1)
		}
		description := notifications[0].Description
		if !strings.Contains(description, "Integration Test Issue") {
			t.Error("missing title")
		}
		if !strings.Contains(description, "test") {
			t.Error("missing author")
		}
		if !strings.Contains(description, "...") {
			t.Error("preview not truncated")
		}

		fixture.cleanup()
	}
}

func TestIntegration_StackoverflowAnswer(t *testing.T) {
	soHandler := func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/answers") {
			answer := map[string]any{
				"items": []map[string]any{
					{
						"answer_id":     42,
						"body":          "Test body",
						"creation_date": time.Now().Unix(),
						"owner":         map[string]string{"display_name": "so_user"},
					},
				},
			}
			_ = json.NewEncoder(w).Encode(answer)
			return
		}
		if strings.Contains(r.URL.Path, "/questions/123") {
			question := map[string]any{
				"items": []map[string]any{
					{"title": "Test SO Question", "body": "Question body"},
				},
			}
			_ = json.NewEncoder(w).Encode(question)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}

	accessTypes := []string{"SQL", "ORM"}
	for _, accessType := range accessTypes {
		// Arrange
		fixture := prepareIntegration(t, accessType, nil, soHandler)

		link := "https://stackoverflow.com/questions/123"
		chatID := int64(123)
		err := prepareLink(t, link, chatID, fixture)
		if err != nil {
			t.Fatal(err)
		}

		// Act
		fixture.scheduler.Start(fixture.ctx)
		err = fixture.waitForNotifications(1, 5*time.Second)
		if err != nil {
			t.Fatal(err)
		}

		// Assert
		notifications := fixture.getNotifications()
		if len(notifications) != 1 {
			t.Errorf("got %d notifications, want %d", len(fixture.notifications), 1)
		}
		description := notifications[0].Description
		if !strings.Contains(description, "Test SO Question") {
			t.Error("missing question title")
		}
		if !strings.Contains(description, "Test body") {
			t.Error("missing body")
		}
		if !strings.Contains(description, "so_user") {
			t.Error("missing author")
		}

		fixture.cleanup()
	}
}

func TestIntegration_StackoverflowAnswer_WithLongBody(t *testing.T) {
	soHandler := func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/answers") {
			longBody := strings.Repeat("Very very very long body", 100)
			answer := map[string]any{
				"items": []map[string]any{
					{
						"answer_id":     42,
						"body":          longBody,
						"creation_date": time.Now().Unix(),
						"owner":         map[string]string{"display_name": "so_user"},
					},
				},
			}
			_ = json.NewEncoder(w).Encode(answer)
			return
		}
		if strings.Contains(r.URL.Path, "/questions/123") {
			question := map[string]any{
				"items": []map[string]any{
					{"title": "Test SO Question", "body": "Question body"},
				},
			}
			_ = json.NewEncoder(w).Encode(question)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}

	accessTypes := []string{"SQL", "ORM"}
	for _, accessType := range accessTypes {
		// Arrange
		fixture := prepareIntegration(t, accessType, nil, soHandler)

		link := "https://stackoverflow.com/questions/123"
		chatID := int64(123)
		err := prepareLink(t, link, chatID, fixture)
		if err != nil {
			t.Fatal(err)
		}

		// Act
		fixture.scheduler.Start(fixture.ctx)
		err = fixture.waitForNotifications(1, 5*time.Second)
		if err != nil {
			t.Fatal(err)
		}

		// Assert
		notifications := fixture.getNotifications()
		if len(notifications) != 1 {
			t.Errorf("got %d notifications, want %d", len(fixture.notifications), 1)
		}
		description := notifications[0].Description
		if !strings.Contains(description, "Test SO Question") {
			t.Error("missing question title")
		}
		if !strings.Contains(description, "Very very very long body") {
			t.Error("missing body")
		}
		if !strings.Contains(description, "so_user") {
			t.Error("missing author")
		}
		if !strings.Contains(description, "...") {
			t.Error("preview not truncated")
		}

		fixture.cleanup()
	}
}

func TestIntegration_Github_BadServer(t *testing.T) {
	ghHandler := func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}

	accessTypes := []string{"SQL", "ORM"}
	for _, accessType := range accessTypes {
		// Arrange
		fixture := prepareIntegration(t, accessType, ghHandler, nil)

		link := "https://github.com/Repo/Test"
		chatID := int64(123)
		err := prepareLink(t, link, chatID, fixture)
		if err != nil {
			t.Fatal(err)
		}

		// Act
		fixture.scheduler.Start(fixture.ctx)
		err = fixture.waitForNotifications(1, 5*time.Second)
		if err != nil {
			t.Fatal(err)
		}

		// Assert
		notifications := fixture.getNotifications()
		if len(notifications) != 1 {
			t.Errorf("got %d notifications, want %d", len(fixture.notifications), 1)
		}
		description := notifications[0].Description
		excepted := "Не удалось проверить ссылку. Повторная попытка будет выполнена позже."
		if !strings.Contains(description, excepted) {
			t.Errorf("got %s, want %s", description, excepted)
		}

		fixture.cleanup()
	}
}

func TestIntegration_BatchProcessing(t *testing.T) {
	ghHandler := func(w http.ResponseWriter, r *http.Request) {
		issue := []map[string]any{
			{
				"title":        "Integration Test Issue",
				"user":         map[string]string{"login": "test"},
				"created_at":   time.Now().UTC().Format(time.RFC3339),
				"body":         "Test body",
				"pull_request": nil,
			},
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(issue)
	}

	accessTypes := []string{"SQL", "ORM"}
	for _, accessType := range accessTypes {
		// Arrange
		fixture := prepareIntegration(t, accessType, ghHandler, nil)

		const numLinks = 10
		for i := 0; i < numLinks; i++ {
			link := fmt.Sprintf("https://github.com/Repo/Test%d", i)
			chatID := int64(100 + i)
			err := prepareLink(t, link, chatID, fixture)
			if err != nil {
				t.Fatal(err)
			}
		}

		// Act
		fixture.scheduler.Start(fixture.ctx)
		err := fixture.waitForNotifications(10, 5*time.Second)
		if err != nil {
			t.Fatal(err)
		}

		// Assert
		notifications := fixture.getNotifications()
		got := len(notifications)
		expected := 10
		if got != expected {
			t.Errorf("got %d notifications, want %d", got, expected)
		}

		fixture.cleanup()
	}
}

func TestIntegration_BatchProcessingWithErrors(t *testing.T) {
	ghHandler := func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "Test4") || strings.Contains(r.URL.Path, "Test7") {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		issue := []map[string]any{
			{
				"title":        "Integration Test Issue",
				"user":         map[string]string{"login": "test"},
				"created_at":   time.Now().UTC().Format(time.RFC3339),
				"body":         "Test body",
				"pull_request": nil,
			},
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(issue)
	}

	accessTypes := []string{"SQL", "ORM"}
	for _, accessType := range accessTypes {
		// Arrange
		fixture := prepareIntegration(t, accessType, ghHandler, nil)

		const numLinks = 10
		for i := 0; i < numLinks; i++ {
			link := fmt.Sprintf("https://github.com/Repo/Test%d", i)
			chatID := int64(100 + i)
			err := prepareLink(t, link, chatID, fixture)
			if err != nil {
				t.Fatal(err)
			}
		}

		// Act
		fixture.scheduler.Start(fixture.ctx)
		err := fixture.waitForNotifications(10, 5*time.Second)
		if err != nil {
			t.Fatal(err)
		}

		// Assert
		notifications := fixture.getNotifications()
		got := len(notifications)
		expected := 10
		if got != expected {
			t.Errorf("got %d notifications, want %d", got, expected)
		}

		countCorrect := 0
		countIncorrect := 0
		for _, notification := range notifications {
			if strings.Contains(notification.Description, "Не удалось проверить ссылку."+
				" Повторная попытка будет выполнена позже.") {
				countIncorrect++
			}
			if strings.Contains(notification.Description, "Integration Test Issue") {
				countCorrect++
			}
		}
		if countCorrect != 8 {
			t.Errorf("got %d correct notifications, want %d", countCorrect, 8)
		}
		if countIncorrect != 2 {
			t.Errorf("got %d incorrect notifications, want %d", countIncorrect, 2)
		}

		fixture.cleanup()
	}
}

func (f *testFixture) getNotifications() []domain.LinkUpdate {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := make([]domain.LinkUpdate, len(f.notifications))
	copy(n, f.notifications)
	return n
}
