package kafka_test

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/segmentio/kafka-go"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/bot"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/domain"
	d2 "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/infrastructure/consumer"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecases"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/config"
	d1 "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/repos/memory"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/sender"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/scheduler"
	k "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/kafka"
)

var globalKafkaBrokers []string

type fixture struct {
	mu            *sync.Mutex
	ctx           context.Context
	repo          *d1.Repo
	botClient     *mockBotClient
	producer      *kafka.Writer
	kafkaConsumer *consumer.KafkaConsumer
	scheduler     *scheduler.Scheduler
	cleanup       func()
}

type mockServiceClient struct {
	events map[string][]d1.Event
}

func (s *mockServiceClient) FetchEvents(_ context.Context, resourceURL string, _ time.Time) ([]d1.Event, error) {
	events, ok := s.events[resourceURL]
	if ok {
		return events, nil
	}
	return []d1.Event{}, nil
}

func (s *mockServiceClient) FetchLastUpdated(_ context.Context, repoURL string) (time.Time, error) {
	if repoURL == "https://github.com/Repo/Test2" {
		t := time.Date(2007, time.January, 1, 12, 0, 0, 0, time.UTC)
		return t, nil
	}
	t := time.Date(2007, time.January, 2, 12, 0, 0, 0, time.UTC)
	return t, nil
}

type mockBotClient struct {
	messages []string
}

func (c *mockBotClient) GetUpdatesChan() <-chan d2.Update {
	ch := make(chan domain.Update)
	close(ch)
	return ch
}

func (c *mockBotClient) StopReceivingUpdates() {}

func (c *mockBotClient) SendMessage(_ int64, text string) error {
	c.messages = append(c.messages, text)
	return nil
}

func (c *mockBotClient) SetCommands(_ []d2.Command) error {
	return nil
}

func prepare(t *testing.T) *fixture {
	t.Helper()

	ctx, cancel := context.WithCancel(context.Background())
	f := &fixture{ctx: ctx}

	f.repo = memory.New()

	events := map[string][]d1.Event{
		"https://github.com/Repo/Test1": {
			{
				Title:     "Test Issue 1",
				Author:    "user1",
				CreatedAt: time.Date(2007, time.January, 2, 12, 0, 0, 0, time.UTC),
				Preview:   "Preview of test issue",
				Type:      "issue",
			},
		},
		"https://github.com/Repo/Test2": {
			{
				Title:     "Test Issue 2",
				Author:    "user2",
				CreatedAt: time.Date(2007, time.January, 2, 12, 0, 0, 0, time.UTC),
				Preview:   "Another preview",
				Type:      "pull_request",
			},
		},
	}

	ghClient := &mockServiceClient{events: events}
	soClient := &mockServiceClient{events: make(map[string][]d1.Event)}

	uc := usecases.New(f.repo.ChatRepo, f.repo.LinkRepo, ghClient, soClient)

	f.botClient = &mockBotClient{messages: make([]string, 0)}

	b, err := bot.New(f.botClient, nil)
	if err != nil {
		t.Fatal(err)
	}
	b.Run(f.ctx)

	if len(globalKafkaBrokers) == 0 {
		t.Fatal("kafka brokers list is empty")
	}
	topic := fmt.Sprintf("test-%d", time.Now().UnixNano())
	dlqTopic := "dql" + topic
	producerCfg := &k.ProducerConfig{
		Brokers:              globalKafkaBrokers,
		Topic:                topic,
		ProducerBatchSize:    1,
		ProducerBatchTimeout: time.Second,
	}
	err = k.EnsureTopic(globalKafkaBrokers, topic, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	err = k.EnsureTopic(globalKafkaBrokers, dlqTopic, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	f.producer = &kafka.Writer{
		Addr:         kafka.TCP(producerCfg.Brokers...),
		Topic:        producerCfg.Topic,
		Balancer:     &kafka.LeastBytes{},
		BatchSize:    producerCfg.ProducerBatchSize,
		BatchTimeout: producerCfg.ProducerBatchTimeout,
		Async:        false,
		RequiredAcks: kafka.RequireOne,
	}
	snd := sender.NewKafkaSender(producerCfg)

	consumerCfg := &k.ConsumerConfig{
		Brokers:       globalKafkaBrokers,
		Topic:         topic,
		ConsumerGroup: "test-group",
		MaxRetries:    2,
		RetryInterval: time.Second,
		DLQTopic:      dlqTopic,
		StartOffset:   kafka.FirstOffset,
	}
	f.kafkaConsumer = consumer.NewKafkaConsumer(consumerCfg, b)
	go f.kafkaConsumer.Run(f.ctx)
	time.Sleep(2 * time.Second)

	cfg := &config.ScrapperConfig{
		CheckInterval: 1,
		BatchSize:     50,
		WorkersCount:  5,
	}
	f.scheduler = scheduler.New(cfg, uc, snd)

	f.cleanup = func() {
		f.kafkaConsumer.Stop()
		snd.Close()
		f.scheduler.Stop()
		cancel()
	}

	return f
}

func TestKafkaBase(t *testing.T) {
	f := prepare(t)
	defer f.cleanup()

	testUpdate := domain.LinkUpdate{
		ID:          123,
		URL:         "https://github.com/Repo/Test",
		Description: "New issue",
		TgChatIds:   []int64{123, 321},
	}
	value, err := json.Marshal(testUpdate)
	if err != nil {
		t.Fatal(err)
	}

	err = f.producer.WriteMessages(f.ctx, kafka.Message{
		Key:   []byte(testUpdate.URL),
		Value: value,
	})
	if err != nil {
		t.Fatal(err)
	}

	var received string
	for i := 0; i < 100; i++ {
		if len(f.botClient.messages) > 0 {
			received = f.botClient.messages[0]
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if received == "" {
		t.Fatal("The message was not received by the bot within the allotted time.")
	}

	if len(f.botClient.messages) != 2 {
		t.Errorf("got %d messages, expected 2", len(f.botClient.messages))
	}
	expected := "Обновление по ссылке"
	if !strings.Contains(received, expected) {
		t.Errorf("got %q, expected %q", received, expected)
	}
	if !strings.Contains(received, testUpdate.URL) {
		t.Errorf("expected URL %s in %s", received, testUpdate.URL)
	}
	if !strings.Contains(received, testUpdate.Description) {
		t.Errorf("expected description %s in %s", received, testUpdate.Description)
	}
}

func TestKafkaFull(t *testing.T) {
	f := prepare(t)
	defer f.cleanup()

	link1 := "https://github.com/Repo/Test1"
	err := f.repo.ChatRepo.CreateChat(f.ctx, 0)
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.repo.LinkRepo.AddLink(f.ctx, 0, link1, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	pastTime := time.Date(2007, time.January, 1, 12, 0, 0, 0, time.UTC)
	err = f.repo.LinkRepo.UpdateLastEvent(f.ctx, link1, pastTime)
	if err != nil {
		t.Fatal(err)
	}

	f.scheduler.Start(f.ctx)
	var received string
	for i := 0; i < 100; i++ {
		if len(f.botClient.messages) > 0 {
			received = f.botClient.messages[0]
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if received == "" {
		t.Fatal("The message was not received by the bot within the allotted time.")
	}

	if len(f.botClient.messages) != 1 {
		t.Errorf("got %d messages, expected 1", len(f.botClient.messages))
	}
	expected := "Обновление по ссылке"
	if !strings.Contains(received, expected) {
		t.Errorf("got %q, expected %q", received, expected)
	}
	if !strings.Contains(received, link1) {
		t.Errorf("expected URL %s in %s", received, link1)
	}
}
