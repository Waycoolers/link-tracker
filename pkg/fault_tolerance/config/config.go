package config

import (
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	HTTPTimeout time.Duration
	Retry       *RetryConfig
	CB          *CBConfig
	RL          *RLConfig
}

type RetryConfig struct {
	RetriesCount int
	RetriesDelay time.Duration
	Retryable    []int
}

type CBConfig struct {
	Name                 string
	MaxRequests          int
	Interval             time.Duration
	Timeout              time.Duration
	MinimumRequiredCalls int
	FailureRateThreshold float64
}

type RLConfig struct {
	Frequency int
	BurstSize int
}

func Load() (*Config, error) {
	httpTimeout := os.Getenv("HTTP_TIMEOUT")
	if httpTimeout == "" {
		httpTimeout = "10"
		slog.Warn("not found HTTP_TIMEOUT")
	}
	intHTTPTimeout, err := strconv.Atoi(httpTimeout)
	if err != nil {
		return nil, err
	}

	retry, err := loadRetryConfig()
	if err != nil {
		return nil, err
	}

	cb, err := loadCBConfig()
	if err != nil {
		return nil, err
	}

	rl, err := loadRLConfig()
	if err != nil {
		return nil, err
	}

	return &Config{
		HTTPTimeout: time.Duration(intHTTPTimeout) * time.Second,
		Retry:       retry,
		CB:          cb,
		RL:          rl,
	}, nil
}

func loadRetryConfig() (*RetryConfig, error) {
	retriesCount := os.Getenv("RETRIES_COUNT")
	if retriesCount == "" {
		retriesCount = "10"
		slog.Warn("not found RETRIES_COUNT")
	}
	retriesDelay := os.Getenv("RETRIES_DELAY")
	if retriesDelay == "" {
		retriesDelay = "1"
		slog.Warn("not found RETRIES_DELAY")
	}
	retriesStatuses := os.Getenv("RETRIES_STATUSES")
	if retriesStatuses == "" {
		retriesStatuses = "500"
		slog.Warn("not found RETRIES_STATUSES")
	}

	intRetriesCount, err := strconv.Atoi(retriesCount)
	if err != nil {
		return nil, err
	}
	intRetriesDelay, err := strconv.Atoi(retriesDelay)
	if err != nil {
		return nil, err
	}
	retriesStatusesList := strings.Split(retriesStatuses, ",")
	var intRetriesStatuses []int
	for _, status := range retriesStatusesList {
		intRetriesStatus, err := strconv.Atoi(status)
		if err != nil {
			slog.Error("failed to convert RETRIES_STATUSES to int")
			return nil, err
		}
		intRetriesStatuses = append(intRetriesStatuses, intRetriesStatus)
	}

	return &RetryConfig{
		RetriesCount: intRetriesCount,
		RetriesDelay: time.Duration(intRetriesDelay) * time.Second,
		Retryable:    intRetriesStatuses,
	}, nil
}

func loadCBConfig() (*CBConfig, error) {
	name := os.Getenv("CB_NAME")
	if name == "" {
		name = "default"
		slog.Warn("not found CB_NAME")
	}
	maxRequests := os.Getenv("CB_MAX_REQUESTS")
	if maxRequests == "" {
		maxRequests = "10"
		slog.Warn("not found CB_MAX_REQUESTS")
	}
	interval := os.Getenv("CB_INTERVAL")
	if interval == "" {
		interval = "1"
		slog.Warn("not found CB_INTERVAL")
	}
	timeout := os.Getenv("CB_TIMEOUT")
	if timeout == "" {
		timeout = "1"
		slog.Warn("not found CB_TIMEOUT")
	}
	minimumRequiredCalls := os.Getenv("CB_MINIMUM_REQUIRED_CALLS")
	if minimumRequiredCalls == "" {
		minimumRequiredCalls = "5"
		slog.Warn("not found CB_MINIMUM_REQUIRED_CALLS")
	}
	failureRateThreshold := os.Getenv("CB_FAILURE_RATE_THRESHOLD")
	if failureRateThreshold == "" {
		failureRateThreshold = "0.5"
		slog.Warn("not found CB_FAILURE_RATE_THRESHOLD")
	}

	intMaxRequests, err := strconv.Atoi(maxRequests)
	if err != nil {
		return nil, err
	}
	intInterval, err := strconv.Atoi(interval)
	if err != nil {
		return nil, err
	}
	intTimeout, err := strconv.Atoi(timeout)
	if err != nil {
		return nil, err
	}
	intMinimumRequiredCalls, err := strconv.Atoi(minimumRequiredCalls)
	if err != nil {
		return nil, err
	}
	floatFailureRateThreshold, err := strconv.ParseFloat(failureRateThreshold, 64)
	if err != nil {
		return nil, err
	}

	return &CBConfig{
		Name:                 name,
		MaxRequests:          intMaxRequests,
		Interval:             time.Duration(intInterval) * time.Second,
		Timeout:              time.Duration(intTimeout) * time.Second,
		MinimumRequiredCalls: intMinimumRequiredCalls,
		FailureRateThreshold: floatFailureRateThreshold,
	}, nil
}

func loadRLConfig() (*RLConfig, error) {
	frequency := os.Getenv("RL_FREQUENCY")
	if frequency == "" {
		frequency = "5"
		slog.Warn("not found RL_FREQUENCY")
	}
	burst := os.Getenv("RL_BURST")
	if burst == "" {
		burst = "10"
		slog.Warn("not found RL_BURST")
	}

	intFrequency, err := strconv.Atoi(frequency)
	if err != nil {
		return nil, err
	}
	intBurst, err := strconv.Atoi(burst)
	if err != nil {
		return nil, err
	}

	return &RLConfig{
		Frequency: intFrequency,
		BurstSize: intBurst,
	}, nil
}
