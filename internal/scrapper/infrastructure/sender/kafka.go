package sender

import (
	"context"
	"encoding/json"

	"github.com/segmentio/kafka-go"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	k "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/kafka"
)

type KafkaSender struct {
	writer *kafka.Writer
}

func NewKafkaSender(cfg *k.ProducerConfig) *KafkaSender {
	w := &kafka.Writer{
		Addr:         kafka.TCP(cfg.Brokers...),
		Topic:        cfg.Topic,
		Balancer:     &kafka.LeastBytes{},
		BatchSize:    cfg.ProducerBatchSize,
		BatchTimeout: cfg.ProducerBatchTimeout,
		Async:        false,
		RequiredAcks: kafka.RequireOne,
	}
	return &KafkaSender{writer: w}
}

func (s *KafkaSender) SendUpdate(ctx context.Context, update domain.LinkUpdate) error {
	data, err := json.Marshal(update)
	if err != nil {
		return err
	}

	key := []byte(update.URL)

	err = s.writer.WriteMessages(ctx, kafka.Message{
		Key:   key,
		Value: data,
	})
	if err != nil {
		return err
	}
	return nil
}

func (s *KafkaSender) Close() {
	if s.writer != nil {
		_ = s.writer.Close()
	}
}
