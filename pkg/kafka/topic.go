package kafka

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/segmentio/kafka-go"
)

const timeoutContext = 60 * time.Second

func EnsureTopic(brokers []string, topic string, numPartitions, replicationFactor int) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeoutContext)
	defer cancel()

	client := &kafka.Client{
		Addr: kafka.TCP(brokers...),
	}

	metadata, err := client.Metadata(ctx, &kafka.MetadataRequest{
		Topics: []string{topic},
	})
	if err == nil {
		for _, t := range metadata.Topics {
			if t.Name == topic && t.Error == nil {
				slog.Info("Topic already exists", "topic", topic)
				return nil
			}
		}
	}

	resp, err := client.CreateTopics(ctx, &kafka.CreateTopicsRequest{
		Topics: []kafka.TopicConfig{
			{
				Topic:             topic,
				NumPartitions:     numPartitions,
				ReplicationFactor: replicationFactor,
			},
		},
	})
	if err != nil {
		return err
	}
	err = resp.Errors[topic]
	if err != nil && !errors.Is(err, kafka.TopicAlreadyExists) {
		return err
	}

	slog.Info("Topic created", "topic", topic)
	return nil
}
