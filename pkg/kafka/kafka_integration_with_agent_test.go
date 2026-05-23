package kafka_test

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/segmentio/kafka-go"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/agent/application/usecases"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/agent/config"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/agent/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/agent/infrastructure/consumer"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/agent/infrastructure/sender"
	k "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/kafka"
)

type mockSummarizer struct {
	threshold int
}

func (s *mockSummarizer) Summarize(_ context.Context, text string) (string, error) {
	if len(text) > s.threshold {
		return text[:s.threshold] + "...", nil
	}
	return text, nil
}

type agentFixture struct {
	ctx           context.Context
	producer      *kafka.Writer
	reader        *kafka.Reader
	agentConsumer *consumer.KafkaConsumer
	cleanup       func()
}

func prepareAgent(t *testing.T) *agentFixture {
	t.Helper()

	ctx, cancel := context.WithCancel(context.Background())
	f := &agentFixture{ctx: ctx}

	if len(globalKafkaBrokers) == 0 {
		t.Fatal("kafka brokers list is empty")
	}

	uniqueSuffix := time.Now().UnixNano()
	rawTopic := fmt.Sprintf("raw-%d", uniqueSuffix)
	processedTopic := fmt.Sprintf("processed-%d", uniqueSuffix)

	err := k.EnsureTopic(globalKafkaBrokers, rawTopic, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	err = k.EnsureTopic(globalKafkaBrokers, processedTopic, 1, 1)
	if err != nil {
		t.Fatal(err)
	}

	f.producer = &kafka.Writer{
		Addr:         kafka.TCP(globalKafkaBrokers...),
		Topic:        rawTopic,
		Balancer:     &kafka.LeastBytes{},
		RequiredAcks: kafka.RequireOne,
	}

	f.reader = kafka.NewReader(kafka.ReaderConfig{
		Brokers: globalKafkaBrokers,
		Topic:   processedTopic,
		GroupID: fmt.Sprintf("test-bot-group-%d", uniqueSuffix),
	})

	cfg := &config.Config{
		Brokers:                globalKafkaBrokers,
		RawTopic:               rawTopic,
		ProcessedTopic:         processedTopic,
		ConsumerGroup:          fmt.Sprintf("agent-group-%d", uniqueSuffix),
		StopWords:              []string{"spam"},
		ExcludedAuthors:        []string{"bad-author"},
		MinLength:              10,
		SummarizationThreshold: 50,
	}

	summarizer := &mockSummarizer{threshold: cfg.SummarizationThreshold}
	proc := usecases.New(cfg, summarizer)
	snd := sender.NewKafkaSender(cfg.Brokers, cfg.ProcessedTopic)

	f.agentConsumer = consumer.NewKafkaConsumer(cfg, proc, snd)

	go f.agentConsumer.Run(f.ctx)

	time.Sleep(2 * time.Second)

	f.cleanup = func() {
		f.agentConsumer.Stop()
		snd.Close()
		_ = f.producer.Close()
		_ = f.reader.Close()
		cancel()
	}

	return f
}

func TestAgentKafka_ValidMessage(t *testing.T) {
	f := prepareAgent(t)
	defer f.cleanup()

	rawUpdate := domain.RawUpdate{
		ID:          0,
		URL:         "https://github.com/Repo/Test",
		Description: "test test Test test wow super top success test.",
		Author:      "good-author",
		TgChatIds:   []int64{123, 321},
	}
	value, err := json.Marshal(rawUpdate)
	if err != nil {
		t.Fatal(err)
	}

	err = f.producer.WriteMessages(f.ctx, kafka.Message{
		Key:   []byte(rawUpdate.URL),
		Value: value,
	})
	if err != nil {
		t.Fatal(err)
	}

	ctxTimeout, cancel := context.WithTimeout(f.ctx, 10*time.Second)
	defer cancel()

	msg, err := f.reader.ReadMessage(ctxTimeout)
	if err != nil {
		t.Fatal(err)
	}

	var processedUpdate domain.ProcessedUpdate
	err = json.Unmarshal(msg.Value, &processedUpdate)
	if err != nil {
		t.Fatal(err)
	}

	if processedUpdate.ID != rawUpdate.ID {
		t.Errorf("Expected ID %d, got %d", rawUpdate.ID, processedUpdate.ID)
	}
	if processedUpdate.URL != rawUpdate.URL {
		t.Errorf("Expected URL %s, got %s", rawUpdate.URL, processedUpdate.URL)
	}
	if processedUpdate.Description != rawUpdate.Description {
		t.Errorf("Expected Description %s, got %s", rawUpdate.Description, processedUpdate.Description)
	}
}

func TestAgentKafka_InvalidMessage(t *testing.T) {
	f := prepareAgent(t)
	defer f.cleanup()

	invalidJSON := []byte(`{"id": 0, "description": "brokenlsdjhkbljkfb`)

	err := f.producer.WriteMessages(f.ctx, kafka.Message{
		Key:   []byte("broken-key"),
		Value: invalidJSON,
	})
	if err != nil {
		t.Fatal(err)
	}

	time.Sleep(2 * time.Second)

	validUpdate := domain.RawUpdate{
		ID:          0,
		URL:         "https://github.com/Repo/Test",
		Description: "test test Test test wow super top success test.",
		Author:      "good-author",
		TgChatIds:   []int64{123},
	}
	validValue, err := json.Marshal(validUpdate)
	if err != nil {
		t.Fatal(err)
	}

	err = f.producer.WriteMessages(f.ctx, kafka.Message{
		Key:   []byte(validUpdate.URL),
		Value: validValue,
	})
	if err != nil {
		t.Fatal(err)
	}

	ctxTimeout, cancel := context.WithTimeout(f.ctx, 10*time.Second)
	defer cancel()

	msg, err := f.reader.ReadMessage(ctxTimeout)
	if err != nil {
		t.Fatal(err)
	}

	var processedUpdate domain.ProcessedUpdate
	err = json.Unmarshal(msg.Value, &processedUpdate)
	if err != nil {
		t.Fatal(err)
	}

	if processedUpdate.ID != validUpdate.ID {
		t.Errorf("Expected recovery message ID %d, got %d", validUpdate.ID, processedUpdate.ID)
	}
	if processedUpdate.URL != validUpdate.URL {
		t.Errorf("Expected recovery message URL %s, got %s", validUpdate.URL, processedUpdate.URL)
	}
	if processedUpdate.Description != validUpdate.Description {
		t.Errorf("Expected recovery message Description %s, got %s", validUpdate.Description, processedUpdate.Description)
	}
}
