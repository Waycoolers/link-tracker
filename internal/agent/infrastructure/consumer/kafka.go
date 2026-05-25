package consumer

import (
	"context"
	"encoding/json"
	"log/slog"

	"github.com/segmentio/kafka-go"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/agent/application/usecases"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/agent/config"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/agent/domain"
)

type KafkaConsumer struct {
	cfg       *config.Config
	reader    *kafka.Reader
	processor *usecases.Processor
	grouper   *usecases.Grouper
}

func NewKafkaConsumer(cfg *config.Config, proc *usecases.Processor, grouper *usecases.Grouper) *KafkaConsumer {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers: cfg.Brokers,
		Topic:   cfg.RawTopic,
		GroupID: cfg.ConsumerGroup,
	})
	slog.Info("Agent Kafka consumer created", "brokers", cfg.Brokers, "topic", cfg.RawTopic, "group", cfg.ConsumerGroup)
	return &KafkaConsumer{cfg: cfg, reader: reader, processor: proc, grouper: grouper}
}

func (c *KafkaConsumer) Run(ctx context.Context) {
	slog.Info("Agent Kafka consumer started")
	for {
		select {
		case <-ctx.Done():
			c.Stop()
			return
		default:
		}

		msg, err := c.reader.FetchMessage(ctx)
		if err != nil {
			slog.Error("Fetch message error", "error", err)
			continue
		}

		var rawUpdate domain.RawUpdate
		err = json.Unmarshal(msg.Value, &rawUpdate)
		if err != nil {
			slog.Error("Unmarshal failed, skipping message", "error", err)
			_ = c.reader.CommitMessages(ctx, msg)
			continue
		}

		processedUpdate, ok := c.processor.Process(ctx, &rawUpdate)
		if ok && processedUpdate != nil {
			c.grouper.Add(ctx, processedUpdate)
		} else {
			slog.Info("Update filtered out", "id", rawUpdate.ID)
		}

		err = c.reader.CommitMessages(ctx, msg)
		if err != nil {
			slog.Error("Commit failed", "error", err)
		}
	}
}

func (c *KafkaConsumer) Stop() {
	if c.reader != nil {
		_ = c.reader.Close()
	}
}
