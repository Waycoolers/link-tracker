package retries

import (
	"context"
	"fmt"
	"net/http"

	"github.com/avast/retry-go"
	ftconfig "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/fault_tolerance/config"
)

func DoWithRetry(ctx context.Context, client *http.Client, req *http.Request, cfg *ftconfig.RetryConfig) (*http.Response, error) {
	var resp *http.Response
	var err2 error
	err := retry.Do(
		func() error {
			r := req.Clone(ctx)
			resp, err2 = client.Do(r)
			if err2 != nil {
				return retry.Unrecoverable(err2)
			}
			for _, code := range cfg.Retryable {
				if resp.StatusCode == code {
					return fmt.Errorf("error with status code %d", code)
				}
			}
			return nil
		},
		retry.Attempts(uint(cfg.RetriesCount)),
		retry.Delay(cfg.RetriesDelay),
		retry.DelayType(retry.BackOffDelay),
		retry.Context(ctx),
		retry.LastErrorOnly(true),
	)
	return resp, err
}
