package fault_tolerance_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/sender"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/fault_tolerance/circuit_breaker"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/fault_tolerance/config"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/fault_tolerance/rate_limiter"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/fault_tolerance/retries"
)

func TestTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(500 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	cfg := &config.Config{HTTPTimeout: 100 * time.Millisecond}
	client := &http.Client{Timeout: cfg.HTTPTimeout}
	ctx, cancel := context.WithTimeout(context.Background(), cfg.HTTPTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.Do(req)
	if err == nil {
		t.Error("Expected timeout error")
	} else if !strings.Contains(err.Error(), "context deadline exceeded") {
		t.Error("Expected context deadline exceeded")
	}
}

func TestRetryWithSuccess(t *testing.T) {
	count := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count++
		if count <= 2 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		} else {
			w.WriteHeader(http.StatusOK)
		}
	}))
	defer server.Close()

	cfg := &config.RetryConfig{
		RetriesCount: 3,
		RetriesDelay: 100 * time.Millisecond,
		Retryable:    []int{500},
	}
	client := &http.Client{}
	req, err := http.NewRequest(http.MethodGet, server.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := retries.DoWithRetry(context.Background(), client, req, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Errorf("Unexpected status code: %d", resp.StatusCode)
	}
	if count != 3 {
		t.Errorf("Unexpected number of retries: %d", count)
	}
}

func TestRetryWith400(t *testing.T) {
	count := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count++
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer server.Close()

	cfg := &config.RetryConfig{
		RetriesCount: 3,
		RetriesDelay: 100 * time.Millisecond,
		Retryable:    []int{500},
	}
	client := &http.Client{}
	req, err := http.NewRequest(http.MethodGet, server.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := retries.DoWithRetry(context.Background(), client, req, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("Unexpected status code: %d", resp.StatusCode)
	}
	if count != 1 {
		t.Errorf("Unexpected number of retries: %d", count)
	}
}

func TestRetryInterval(t *testing.T) {
	var times []time.Time
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		times = append(times, time.Now())
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	cfg := &config.RetryConfig{
		RetriesCount: 4,
		RetriesDelay: 100 * time.Millisecond,
		Retryable:    []int{500},
	}
	client := &http.Client{}
	req, err := http.NewRequest(http.MethodGet, server.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	_, err = retries.DoWithRetry(context.Background(), client, req, cfg)
	if err == nil {
		t.Error("Expected error")
	}
	if len(times) != 4 {
		t.Errorf("Unexpected number of retries: %d", len(times))
	}

	intervals := make([]time.Duration, len(times)-1)
	for i := 0; i < len(times)-1; i++ {
		intervals[i] = times[i+1].Sub(times[i])
	}
	first := intervals[0]
	last := intervals[len(intervals)-1]
	if last <= first {
		t.Errorf("Last retry interval must be greater than first retry interval. First:%v, last:%v", first, last)
	}
}

func TestRateLimiting(t *testing.T) {
	cfg := &config.RLConfig{
		Frequency: 1,
		BurstSize: 5,
	}
	server := httptest.NewServer(rate_limiter.Middleware(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})))
	defer server.Close()

	client := &http.Client{}
	req, err := http.NewRequest(http.MethodGet, server.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	var codes []int
	for i := 0; i < 10; i++ {
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		codes = append(codes, resp.StatusCode)
	}
	time.Sleep(time.Second)
	for i := 0; i < 3; i++ {
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		codes = append(codes, resp.StatusCode)
	}

	expected := []int{200, 200, 200, 200, 200, 429, 429, 429, 429, 429, 200, 429, 429}
	if !reflect.DeepEqual(codes, expected) {
		t.Errorf("Expected codes: %v, got: %v", expected, codes)
	}
}

func TestCircuitBreakerOpen(t *testing.T) {
	var count int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&count, 1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	cfg := &config.CBConfig{
		Name:                 "test",
		MaxRequests:          1,
		Interval:             time.Second,
		Timeout:              time.Second,
		MinimumRequiredCalls: 2,
		FailureRateThreshold: 0.5,
	}
	cb := circuit_breaker.New(cfg)
	client := &http.Client{}
	req, err := http.NewRequest(http.MethodGet, server.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	var errs []error
	for i := 0; i < 10; i++ {
		_, err = cb.Execute(func() (*http.Response, error) {
			resp, err := client.Do(req)
			if err != nil {
				return nil, err
			}
			if resp.StatusCode == http.StatusInternalServerError {
				return nil, fmt.Errorf("internal server error")
			}
			return resp, nil
		})
		errs = append(errs, err)
	}

	if count != 2 {
		t.Errorf("Expected: %d, got: %d", 2, count)
	}
	c := 0
	for _, e := range errs {
		if c < 2 {
			if e == nil {
				t.Errorf("Expected error, got nil")
			} else if e.Error() != "internal server error" {
				t.Errorf("Expected internal server error, got: %s", e.Error())
			}
		} else {
			if e == nil {
				t.Errorf("Expected error, got nil")
			} else if e.Error() != "circuit breaker is open" {
				t.Errorf("Expected circuit breaker is open, got: %s", e.Error())
			}
		}
		c++
	}
}

func TestCircuitBreakerHalfOpenToClosed(t *testing.T) {
	var count int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c := atomic.AddInt32(&count, 1)
		if c <= 2 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	cfg := &config.CBConfig{
		Name:                 "test",
		MaxRequests:          1,
		Interval:             time.Second,
		Timeout:              time.Second,
		MinimumRequiredCalls: 2,
		FailureRateThreshold: 0.5,
	}
	cb := circuit_breaker.New(cfg)
	client := &http.Client{}
	req, err := http.NewRequest(http.MethodGet, server.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	var errs []error
	for i := 0; i < 4; i++ {
		_, err = cb.Execute(func() (*http.Response, error) {
			resp, err := client.Do(req)
			if err != nil {
				return nil, err
			}
			if resp.StatusCode == http.StatusInternalServerError {
				return nil, fmt.Errorf("internal server error")
			}
			return resp, nil
		})
		errs = append(errs, err)
	}
	time.Sleep(1 * time.Second)
	for i := 0; i < 4; i++ {
		_, err = cb.Execute(func() (*http.Response, error) {
			resp, err := client.Do(req)
			if err != nil {
				return nil, err
			}
			if resp.StatusCode == http.StatusInternalServerError {
				return nil, fmt.Errorf("internal server error")
			}
			return resp, nil
		})
		errs = append(errs, err)
	}

	if len(errs) != 8 {
		t.Errorf("Expected 8 errors, got: %d", len(errs))
	}
	c := 0
	for _, e := range errs {
		if c < 2 {
			if e == nil {
				t.Errorf("Expected error, got nil")
			} else if e.Error() != "internal server error" {
				t.Errorf("Expected internal server error, got: %s", e.Error())
			}
		}
		if c >= 2 && c < 4 {
			if e == nil {
				t.Errorf("Expected error, got nil")
			} else if e.Error() != "circuit breaker is open" {
				t.Errorf("Expected circuit breaker is open, got: %s", e.Error())
			}
		}
		if c >= 4 {
			if e != nil {
				t.Errorf("Expected nil, got: %s", e.Error())
			}
		}
		c++
	}
}

func TestCircuitBreakerHalfOpenToOpen(t *testing.T) {
	var count int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&count, 1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	cfg := &config.CBConfig{
		Name:                 "test",
		MaxRequests:          2,
		Interval:             time.Second,
		Timeout:              time.Second,
		MinimumRequiredCalls: 2,
		FailureRateThreshold: 0.5,
	}
	cb := circuit_breaker.New(cfg)
	client := &http.Client{}
	req, err := http.NewRequest(http.MethodGet, server.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	var errs []error
	for i := 0; i < 4; i++ {
		_, err = cb.Execute(func() (*http.Response, error) {
			resp, err := client.Do(req)
			if err != nil {
				return nil, err
			}
			if resp.StatusCode == http.StatusInternalServerError {
				return nil, fmt.Errorf("internal server error")
			}
			return resp, nil
		})
		errs = append(errs, err)
	}
	time.Sleep(1 * time.Second)
	for i := 0; i < 4; i++ {
		_, err = cb.Execute(func() (*http.Response, error) {
			resp, err := client.Do(req)
			if err != nil {
				return nil, err
			}
			if resp.StatusCode == http.StatusInternalServerError {
				return nil, fmt.Errorf("internal server error")
			}
			return resp, nil
		})
		errs = append(errs, err)
	}

	if len(errs) != 8 {
		t.Errorf("Expected 8 errors, got: %d", len(errs))
	}
	c := 0
	for _, e := range errs {
		if c < 2 || c == 4 {
			if e == nil {
				t.Errorf("Expected error, got nil")
			} else if e.Error() != "internal server error" {
				t.Errorf("Expected internal server error, got: %s", e.Error())
			}
		}
		if c >= 2 && c < 4 || c >= 5 {
			if e == nil {
				t.Errorf("Expected error, got nil")
			} else if e.Error() != "circuit breaker is open" {
				t.Errorf("Expected circuit breaker is open, got: %s", e.Error())
			}
		}
		c++
	}
}

type mockSender1 struct {
	isUsed bool
}

func (s *mockSender1) SendUpdate(ctx context.Context, update domain.LinkUpdate) error {
	s.isUsed = true
	return fmt.Errorf("error")
}

type mockSender2 struct {
	isUsed bool
}

func (s *mockSender2) SendUpdate(ctx context.Context, update domain.LinkUpdate) error {
	s.isUsed = true
	return nil
}

func TestFallback(t *testing.T) {
	snd1 := &mockSender1{}
	snd2 := &mockSender2{}
	snd := sender.NewFallbackSender(snd1, snd2)

	err := snd.SendUpdate(context.Background(), domain.LinkUpdate{})
	if err != nil {
		t.Fatal(err)
	}
	if !snd1.isUsed {
		t.Error("first sender should have been used")
	}
	if !snd2.isUsed {
		t.Error("second sender should have been used")
	}
}
