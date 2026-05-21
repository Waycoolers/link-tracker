package kafka

import (
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"
)

type ProducerConfig struct {
	Brokers              []string
	Topic                string
	ProducerBatchSize    int
	ProducerBatchTimeout time.Duration
}

type ConsumerConfig struct {
	Brokers       []string
	Topic         string
	ConsumerGroup string
	MaxRetries    int
	RetryInterval time.Duration
	DLQTopic      string
	StartOffset   int64
}

func LoadProducerConfig() (*ProducerConfig, error) {
	brokersEnv := os.Getenv("KAFKA_BROKERS")
	if brokersEnv == "" {
		brokersEnv = "localhost:9092"
		slog.Warn("not found KAFKA_BROKERS")
	}
	brokers := strings.Split(brokersEnv, ",")
	for i, b := range brokers {
		brokers[i] = strings.TrimSpace(b)
	}

	topic := os.Getenv("KAFKA_TOPIC")
	if topic == "" {
		topic = "link-updates"
		slog.Warn("not found KAFKA_TOPIC")
	}

	producerBatchSize := os.Getenv("PRODUCER_BATCH_SIZE")
	if producerBatchSize == "" {
		producerBatchSize = "100"
		slog.Warn("not found PRODUCER_BATCH_SIZE")
	}

	producerBatchTimeout := os.Getenv("PRODUCER_BATCH_TIMEOUT")
	if producerBatchTimeout == "" {
		producerBatchTimeout = "10"
		slog.Warn("not found PRODUCER_BATCH_TIMEOUT")
	}

	intProducerBatchSize, err := strconv.Atoi(producerBatchSize)
	if err != nil {
		return nil, err
	}
	intProducerBatchTimeout, err := strconv.Atoi(producerBatchTimeout)
	if err != nil {
		return nil, err
	}

	return &ProducerConfig{
		Brokers:              brokers,
		Topic:                topic,
		ProducerBatchSize:    intProducerBatchSize,
		ProducerBatchTimeout: time.Duration(intProducerBatchTimeout) * time.Second,
	}, nil
}

func LoadConsumerConfig() (*ConsumerConfig, error) {
	brokersEnv := os.Getenv("KAFKA_BROKERS")
	if brokersEnv == "" {
		brokersEnv = "localhost:9092"
		slog.Warn("not found KAFKA_BROKERS")
	}
	brokers := strings.Split(brokersEnv, ",")
	for i, b := range brokers {
		brokers[i] = strings.TrimSpace(b)
	}

	topic := os.Getenv("KAFKA_TOPIC")
	if topic == "" {
		topic = "link.raw-updates"
		slog.Warn("not found KAFKA_TOPIC")
	}

	consumerGroup := os.Getenv("CONSUMER_GROUP")
	if consumerGroup == "" {
		consumerGroup = "bot-consumer-group"
		slog.Warn("not found CONSUMER_GROUP")
	}

	retries := os.Getenv("CONSUMER_MAX_RETRIES")
	if retries == "" {
		retries = "5"
		slog.Warn("not found CONSUMER_MAX_RETRIES")
	}
	retryInterval := os.Getenv("CONSUMER_RETRY_INTERVAL")
	if retryInterval == "" {
		retryInterval = "5"
		slog.Warn("not found CONSUMER_RETRY_INTERVAL")
	}

	intRetryInterval, err := strconv.Atoi(retryInterval)
	if err != nil {
		return nil, err
	}
	intRetries, err := strconv.Atoi(retries)
	if err != nil {
		return nil, err
	}

	dlqTopic := os.Getenv("KAFKA_DLQ_TOPIC")
	if dlqTopic == "" {
		dlqTopic = "link-updates-dlq"
		slog.Warn("not found KAFKA_DLQ_TOPIC")
	}

	return &ConsumerConfig{
		Brokers:       brokers,
		Topic:         topic,
		ConsumerGroup: consumerGroup,
		MaxRetries:    intRetries,
		RetryInterval: time.Duration(intRetryInterval) * time.Second,
		DLQTopic:      dlqTopic,
	}, nil
}
