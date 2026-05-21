package sender

import (
	"context"
	"encoding/json"
	"strconv"

	"github.com/segmentio/kafka-go"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/agent/domain"
)

type KafkaSender struct {
	writer *kafka.Writer
}

func NewKafkaSender(brokers []string, topic string) *KafkaSender {
	w := &kafka.Writer{
		Addr:     kafka.TCP(brokers...),
		Topic:    topic,
		Balancer: &kafka.LeastBytes{},
	}
	return &KafkaSender{writer: w}
}

func (s *KafkaSender) SendProcessedUpdate(ctx context.Context, update *domain.ProcessedUpdate) error {
	data, err := json.Marshal(update)
	if err != nil {
		return err
	}

	key := []byte(strconv.FormatInt(update.ID, 10))

	return s.writer.WriteMessages(ctx, kafka.Message{
		Key:   key,
		Value: data,
	})
}

func (s *KafkaSender) Close() {
	if s.writer != nil {
		_ = s.writer.Close()
	}
}
