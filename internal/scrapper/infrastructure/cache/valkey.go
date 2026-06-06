package cache

import (
	"context"
	"log/slog"
	"strings"
	"time"

	"github.com/valkey-io/valkey-go"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/config"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/metrics"
)

type Valkey struct {
	c      valkey.Client
	ttl    time.Duration
	useCSC bool
	cscTTL time.Duration
}

func New(cfg *config.CacheConfig) (domain.CacheDB, error) {
	addr := strings.Split(cfg.Addr, ",")

	client, err := valkey.NewClient(valkey.ClientOption{InitAddress: addr})
	if err != nil {
		return nil, err
	}

	v := &Valkey{
		c:   client,
		ttl: cfg.CacheTTL,
	}
	if cfg.UseCSC {
		v.useCSC = true
		v.cscTTL = cfg.CSCTTL
	}
	return v, nil
}

func (v *Valkey) Get(ctx context.Context, key string) (string, error) {
	start := time.Now()
	defer func() {
		duration := time.Since(start).Milliseconds()
		metrics.ScrapperRequestDuration.WithLabelValues("valkey", "get").Observe(float64(duration))
	}()
	var resp valkey.ValkeyResult
	if v.useCSC {
		slog.Info("Using CSC")
		resp = v.c.DoCache(ctx, v.c.B().Get().Key(key).Cache(), v.cscTTL)
	} else {
		slog.Info("Using default")
		resp = v.c.Do(ctx, v.c.B().Get().Key(key).Build())
	}
	if resp.Error() != nil {
		if valkey.IsValkeyNil(resp.Error()) {
			return "", nil
		}
		return "", resp.Error()
	}
	respString, err := resp.ToString()
	if err != nil {
		return "", err
	}
	return respString, nil
}

func (v *Valkey) Put(ctx context.Context, key string, val string) error {
	start := time.Now()
	defer func() {
		duration := time.Since(start).Milliseconds()
		metrics.ScrapperRequestDuration.WithLabelValues("valkey", "put").Observe(float64(duration))
	}()
	cmd := v.c.B().Set().Key(key).Value(val).Ex(v.ttl).Build()
	return v.c.Do(ctx, cmd).Error()
}

func (v *Valkey) Delete(ctx context.Context, key string) error {
	start := time.Now()
	defer func() {
		duration := time.Since(start).Milliseconds()
		metrics.ScrapperRequestDuration.WithLabelValues("valkey", "delete").Observe(float64(duration))
	}()
	cmd := v.c.B().Del().Key(key).Build()
	return v.c.Do(ctx, cmd).Error()
}
