package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/segmentio/kafka-go"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/bot"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/domain"
	k "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/kafka"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/metrics"
)

type KafkaConsumer struct {
	cfg       *k.ConsumerConfig
	reader    *kafka.Reader
	bot       *bot.Bot
	dlqWriter *kafka.Writer
}

func NewKafkaConsumer(cfg *k.ConsumerConfig, bot *bot.Bot) *KafkaConsumer {
	offset := cfg.StartOffset
	if offset == 0 {
		offset = kafka.LastOffset
	}
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:     cfg.Brokers,
		Topic:       cfg.Topic,
		GroupID:     cfg.ConsumerGroup,
		StartOffset: offset,
	})
	dlqWriter := &kafka.Writer{
		Addr:     kafka.TCP(cfg.Brokers...),
		Topic:    cfg.DLQTopic,
		Balancer: &kafka.LeastBytes{},
		Async:    false,
	}
	slog.Info("Kafka consumer created", "brokers", cfg.Brokers, "topic", cfg.Topic, "group", cfg.ConsumerGroup)
	return &KafkaConsumer{cfg: cfg, reader: reader, bot: bot, dlqWriter: dlqWriter}
}

func (c *KafkaConsumer) Run(ctx context.Context) {
	slog.Info("Kafka consumer started")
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

		var update domain.LinkUpdate
		err = json.Unmarshal(msg.Value, &update)
		if err != nil {
			slog.Error("Unmarshal failed, sending to DLQ immediately", "error", err)
			c.sendToDLQ(ctx, msg)
			_ = c.reader.CommitMessages(ctx, msg)
			continue
		}

		err = c.validateUpdate(&update)
		if err != nil {
			slog.Error("Validation failed, sending to DLQ immediately", "error", err)
			c.sendToDLQ(ctx, msg)
			_ = c.reader.CommitMessages(ctx, msg)
			continue
		}

		success := false
		var lastErr error
		for attempt := 1; attempt <= c.cfg.MaxRetries; attempt++ {
			lastErr = c.processUpdate(&update)
			if lastErr == nil {
				success = true
				break
			}
			slog.Error("Send message failed", "error", lastErr, "attempt", attempt)
			if attempt < c.cfg.MaxRetries {
				time.Sleep(c.cfg.RetryInterval)
			}
		}

		if success {
			err = c.reader.CommitMessages(ctx, msg)
			if err != nil {
				slog.Error("Commit failed", "error", err)
			}
		} else {
			slog.Error("All retries exhausted, sending to DLQ", "url", update.URL, "error", lastErr)
			c.sendToDLQ(ctx, msg)
			_ = c.reader.CommitMessages(ctx, msg)
		}
	}
}

func (c *KafkaConsumer) Stop() {
	if c.reader != nil {
		_ = c.reader.Close()
	}
	if c.dlqWriter != nil {
		_ = c.dlqWriter.Close()
	}
}

func (c *KafkaConsumer) sendToDLQ(ctx context.Context, originalMsg kafka.Message) {
	msg := kafka.Message{
		Key:   originalMsg.Key,
		Value: originalMsg.Value,
		Headers: []kafka.Header{
			{Key: "original-topic", Value: []byte(c.cfg.Topic)},
			{Key: "error", Value: []byte("processing failed")},
		},
	}
	err := c.dlqWriter.WriteMessages(ctx, msg)
	if err != nil {
		slog.Error("Failed to write to DLQ", "error", err)
	}
}

func (c *KafkaConsumer) validateUpdate(update *domain.LinkUpdate) error {
	if update.URL == "" {
		return fmt.Errorf("validation error: empty URL")
	}
	if len(update.TgChatIds) == 0 {
		return fmt.Errorf("validation error: no TgChatIds")
	}
	return nil
}

func (c *KafkaConsumer) processUpdate(update *domain.LinkUpdate) error {
	for _, chatID := range update.TgChatIds {
		text := fmt.Sprintf("Обновление по ссылке %s:\n%s", update.URL, update.Description)
		if err := c.bot.BotClient.SendMessage(chatID, text); err != nil {
			return err
		}
		metrics.SentNotifications.Inc()
	}
	return nil
}
