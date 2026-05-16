package circuit_breaker

import (
	"log/slog"
	"net/http"

	"github.com/sony/gobreaker/v2"
	ftconfig "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/fault_tolerance/config"
)

func New(cfg *ftconfig.CBConfig) *gobreaker.CircuitBreaker[*http.Response] {
	settings := gobreaker.Settings{
		Name:        cfg.Name,
		MaxRequests: uint32(cfg.MaxRequests),
		Interval:    cfg.Interval,
		Timeout:     cfg.Timeout,
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			if counts.Requests < uint32(cfg.MinimumRequiredCalls) {
				return false
			}
			failureRatio := float64(counts.TotalFailures) / float64(counts.Requests)
			return failureRatio >= cfg.FailureRateThreshold
		},
		OnStateChange: func(name string, from gobreaker.State, to gobreaker.State) {
			if to == gobreaker.StateOpen {
				slog.Warn("Circuit Breaker opened, stopping requests", "name", name)
			} else if to == gobreaker.StateClosed {
				slog.Info("Circuit Breaker closed, resuming normal operation", "name", name)
			}
		},
	}

	return gobreaker.NewCircuitBreaker[*http.Response](settings)
}
