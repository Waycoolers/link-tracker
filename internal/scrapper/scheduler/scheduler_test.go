package scheduler

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecases"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/memory"
)

type mockServiceClient struct {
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
	ctx           context.Context
	uc            *usecases.UseCase
	httpServer    *httptest.Server
	notifications []domain.LinkUpdate
	chatRepo      domain.ChatRepo
	linkRepo      domain.LinkRepo
}

func prepare(t *testing.T) *testFixture {
	t.Helper()
	ghClient := &mockServiceClient{}
	soClient := &mockServiceClient{}

	allRepos := memory.New()

	uc := usecases.New(allRepos.ChatRepo, allRepos.LinkRepo, ghClient, soClient)

	ctx := context.Background()

	fixture := &testFixture{
		ctx:      ctx,
		uc:       uc,
		chatRepo: allRepos.ChatRepo,
		linkRepo: allRepos.LinkRepo,
	}

	var mu sync.Mutex
	fixture.httpServer = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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

		mu.Lock()
		fixture.notifications = append(fixture.notifications, update)
		mu.Unlock()

		w.WriteHeader(http.StatusOK)
	}))

	return fixture
}

func TestCheckAllLinks_SendsUpdateOnlyToSubscribers(t *testing.T) {
	// Arrange
	fixture := prepare(t)
	defer fixture.httpServer.Close()
	link1 := "https://github.com/Repo/Test1"
	link2 := "https://github.com/Repo/Test2"
	ctx := fixture.ctx

	err := fixture.chatRepo.CreateChat(ctx, 0)
	if err != nil {
		t.Fatal(err)
	}
	err = fixture.chatRepo.CreateChat(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	err = fixture.chatRepo.CreateChat(ctx, 2)
	if err != nil {
		t.Fatal(err)
	}

	_, err = fixture.linkRepo.AddLink(ctx, 0, link1, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	_, err = fixture.linkRepo.AddLink(ctx, 1, link1, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	_, err = fixture.linkRepo.AddLink(ctx, 2, link2, nil, nil)
	if err != nil {
		t.Fatal(err)
	}

	pastTime := time.Date(2007, time.January, 1, 12, 0, 0, 0, time.UTC)
	err = fixture.linkRepo.UpdateLastUpdated(ctx, link1, pastTime)
	if err != nil {
		t.Fatal(err)
	}
	err = fixture.linkRepo.UpdateLastUpdated(ctx, link2, pastTime)
	if err != nil {
		t.Fatal(err)
	}

	//Act
	checkAllLinks(ctx, fixture.uc, fixture.httpServer.URL)

	//Assert
	if len(fixture.notifications) != 1 {
		t.Errorf("got %d notifications, want 2", len(fixture.notifications))
	}
}
