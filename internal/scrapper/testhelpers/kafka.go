package testhelpers

import (
	"context"
	"sync"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/kafka"
	"github.com/testcontainers/testcontainers-go/wait"
)

var (
	kafkaOnce      sync.Once
	kafkaBrokers   []string
	kafkaContainer *kafka.KafkaContainer
	kafkaCleanup   func()
)

func StartKafkaOnce(ctx context.Context) (brokers []string, cleanup func(), err error) {
	kafkaOnce.Do(func() {
		container, err := kafka.Run(ctx, "confluentinc/cp-kafka:7.6.1",
			kafka.WithClusterID("test-cluster"),
			testcontainers.WithWaitStrategy(
				wait.ForLog("Kafka Server started").WithStartupTimeout(2*time.Minute),
			),
		)
		if err != nil {
			panic(err)
		}
		kafkaContainer = container

		br, err := container.Brokers(ctx)
		if err != nil {
			panic(err)
		}
		kafkaBrokers = br
		kafkaCleanup = func() { _ = container.Terminate(ctx) }
	})
	return kafkaBrokers, kafkaCleanup, nil
}
