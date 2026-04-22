package kafka_test

import (
	"context"
	"log/slog"
	"os"
	"testing"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/testhelpers"
)

func TestMain(m *testing.M) {
	ctx := context.Background()
	brokers, cleanup, err := testhelpers.StartKafkaOnce(ctx)
	if err != nil {
		slog.Error("Error starting kafka brokers", "error", err)
		os.Exit(1)
	}

	globalKafkaBrokers = brokers
	code := m.Run()
	cleanup()
	os.Exit(code)
}
