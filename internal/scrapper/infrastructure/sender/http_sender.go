package sender

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/sony/gobreaker/v2"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/fault_tolerance/circuit_breaker"
	ftconfig "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/fault_tolerance/config"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/fault_tolerance/retries"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/metrics"
)

type HTTPSender struct {
	cfg    *ftconfig.Config
	botURL string
	client *http.Client
	cb     *gobreaker.CircuitBreaker[*http.Response]
}

func NewHTTPSender(botURL string, cfg *ftconfig.Config) domain.UpdateSender {
	return &HTTPSender{
		botURL: botURL,
		client: &http.Client{
			Timeout: cfg.HTTPTimeout,
		},
		cfg: cfg,
		cb:  circuit_breaker.New(cfg.CB),
	}
}

func (s *HTTPSender) SendUpdate(ctx context.Context, update domain.LinkUpdate) error {
	start := time.Now()
	defer func() {
		duration := time.Since(start).Milliseconds()
		metrics.ScrapperRequestDuration.WithLabelValues("http_sender", s.botURL).Observe(float64(duration))
	}()
	ctx, cancel := context.WithTimeout(ctx, s.cfg.HTTPTimeout)
	defer cancel()
	data, err := json.Marshal(update)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.botURL+"/updates", bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.cb.Execute(func() (*http.Response, error) {
		return retries.DoWithRetry(ctx, s.client, req, s.cfg.Retry)
	})
	if err != nil {
		return err
	}
	defer func(Body io.ReadCloser) {
		_ = Body.Close()
	}(resp.Body)

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}
	return nil
}
