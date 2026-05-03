package cache_test

import (
	"context"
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
