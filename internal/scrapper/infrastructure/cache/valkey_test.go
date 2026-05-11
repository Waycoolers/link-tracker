package cache_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/config"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/cache"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/testhelpers"
)

type fixture struct {
	ctx     context.Context
	cfg     *config.CacheConfig
	cache   domain.CacheDB
	cleanup func()
}

func prepare(t *testing.T) *fixture {
	t.Helper()

	ctx := context.Background()
	addr, cleanup := testhelpers.StartValkeyContainer(ctx, t)
	cacheCfg := &config.CacheConfig{
		Addr:     addr,
		CacheTTL: time.Second,
		UseCSC:   true,
		CSCTTL:   time.Second,
	}
	cacheDB, err := cache.New(cacheCfg)
	if err != nil {
		t.Fatal(err)
	}
	return &fixture{
		ctx:     ctx,
		cfg:     cacheCfg,
		cache:   cacheDB,
		cleanup: cleanup,
	}
}

func TestValkeyPutAndGet(t *testing.T) {
	f := prepare(t)
	defer f.cleanup()

	key := "test:123"
	value := "test value"

	err := f.cache.Put(f.ctx, key, value)
	if err != nil {
		t.Fatal(err)
	}
	newValue, err := f.cache.Get(f.ctx, key)
	if err != nil {
		t.Fatal(err)
	}

	if newValue != value {
		t.Errorf("got %q, want %q", newValue, value)
	}
}

func TestValkeyPutAndDelete(t *testing.T) {
	f := prepare(t)
	defer f.cleanup()

	key := "test:123"
	value := "test value"

	err := f.cache.Put(f.ctx, key, value)
	if err != nil {
		t.Fatal(err)
	}
	err = f.cache.Delete(f.ctx, key)
	if err != nil {
		t.Fatal(err)
	}
	newValue, err := f.cache.Get(f.ctx, key)
	if err != nil {
		t.Fatal(err)
	}

	if newValue != "" {
		t.Errorf("got %q, want empty", newValue)
	}
}

func TestValkeyGetWithoutKey(t *testing.T) {
	f := prepare(t)
	defer f.cleanup()

	key := "test:123"

	value, err := f.cache.Get(f.ctx, key)
	if err != nil {
		t.Fatal(err)
	}

	if value != "" {
		t.Errorf("got %q, want empty", value)
	}
}

func TestValkeyGetAfterTTL(t *testing.T) {
	f := prepare(t)
	defer f.cleanup()

	key := "test:123"
	value := "test value"

	err := f.cache.Put(f.ctx, key, value)
	if err != nil {
		t.Fatal(err)
	}

	newValue, err := f.cache.Get(f.ctx, key)
	if err != nil {
		t.Fatal(err)
	}
	if newValue != value {
		t.Errorf("got %q, want %q", newValue, value)
	}

	time.Sleep(f.cfg.CacheTTL)
	newValue, err = f.cache.Get(f.ctx, key)
	if err != nil {
		t.Fatal(err)
	}

	if newValue != "" {
		t.Errorf("got %q, want empty", newValue)
	}
}

func TestValkeyDataFormat(t *testing.T) {
	f := prepare(t)
	defer f.cleanup()

	key := "test:123"
	resp := struct {
		Links []domain.LinkResponse `json:"links"`
		Size  int                   `json:"size"`
	}{
		Links: []domain.LinkResponse{
			{
				ID:      0,
				URL:     "https://github.com/Repo/Test",
				Tags:    []string{"test", "1"},
				Filters: nil,
			},
		},
		Size: 1,
	}
	expectedJson, err := json.Marshal(resp)
	if err != nil {
		t.Fatal(err)
	}

	err = f.cache.Put(f.ctx, key, string(expectedJson))
	if err != nil {
		t.Fatal(err)
	}
	newValue, err := f.cache.Get(f.ctx, key)
	if err != nil {
		t.Fatal(err)
	}
	var parsed struct {
		Links []domain.LinkResponse `json:"links"`
		Size  int                   `json:"size"`
	}
	err = json.Unmarshal([]byte(newValue), &parsed)
	if err != nil {
		t.Fatal(err)
	}

	if resp.Size != parsed.Size {
		t.Errorf("got %d, want %d", resp.Size, parsed.Size)
	}
	if resp.Links[0].ID != parsed.Links[0].ID {
		t.Errorf("got %d, want %d", resp.Links[0].ID, parsed.Links[0].ID)
	}
	if resp.Links[0].URL != parsed.Links[0].URL {
		t.Errorf("got %s, want %s", resp.Links[0].URL, parsed.Links[0].URL)
	}
	if resp.Links[0].Tags[0] != parsed.Links[0].Tags[0] {
		t.Errorf("got %s, want %s", resp.Links[0].Tags[0], parsed.Links[0].Tags[0])
	}
}
