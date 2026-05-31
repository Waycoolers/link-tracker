package usecases

import (
	"context"
	"testing"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/agent/config"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/agent/domain"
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

type fixture struct {
	ctx       context.Context
	processor *Processor
}

func prepare(t *testing.T, cfg *config.Config) *fixture {
	t.Helper()

	ctx := context.Background()

	summarizer := &mockSummarizer{threshold: cfg.SummarizationThreshold}

	processor := NewProcessor(cfg, summarizer)

	return &fixture{
		ctx:       ctx,
		processor: processor,
	}
}

func TestProcessor_StopWords(t *testing.T) {
	cfg := &config.Config{
		LogLevel:               "",
		Brokers:                nil,
		RawTopic:               "",
		ProcessedTopic:         "",
		ConsumerGroup:          "",
		AIToken:                "",
		StopWords:              []string{"stop"},
		ExcludedAuthors:        nil,
		MinLength:              0,
		SummarizationThreshold: 0,
		FaultTolerance:         nil,
	}

	f := prepare(t, cfg)
	text := "test test. Test stop test wow super top"

	ok := f.processor.stopWordsCheck(text)

	if ok {
		t.Error("Process returned true result when false was expected")
	}
}

func TestProcessor_Authors(t *testing.T) {
	cfg := &config.Config{
		LogLevel:               "",
		Brokers:                nil,
		RawTopic:               "",
		ProcessedTopic:         "",
		ConsumerGroup:          "",
		AIToken:                "",
		StopWords:              nil,
		ExcludedAuthors:        []string{"bad-author"},
		MinLength:              0,
		SummarizationThreshold: 0,
		FaultTolerance:         nil,
	}

	f := prepare(t, cfg)
	author := "bad-author"

	ok := f.processor.authorCheck(author)

	if ok {
		t.Error("Process returned true result when false was expected")
	}
}

func TestProcessor_MinLength(t *testing.T) {
	cfg := &config.Config{
		LogLevel:               "",
		Brokers:                nil,
		RawTopic:               "",
		ProcessedTopic:         "",
		ConsumerGroup:          "",
		AIToken:                "",
		StopWords:              nil,
		ExcludedAuthors:        nil,
		MinLength:              20,
		SummarizationThreshold: 0,
		FaultTolerance:         nil,
	}

	f := prepare(t, cfg)
	text := "short message"

	ok := f.processor.lengthCheck(text)

	if ok {
		t.Error("Process returned true result when false was expected")
	}
}

func TestProcessor_Success(t *testing.T) {
	cfg := &config.Config{
		LogLevel:               "",
		Brokers:                nil,
		RawTopic:               "",
		ProcessedTopic:         "",
		ConsumerGroup:          "",
		AIToken:                "",
		StopWords:              []string{"stop"},
		ExcludedAuthors:        []string{"bad-author"},
		MinLength:              20,
		SummarizationThreshold: 0,
		FaultTolerance:         nil,
	}

	f := prepare(t, cfg)
	update := &domain.RawUpdate{
		ID:          0,
		URL:         "https://github.com/Repo/Test",
		Description: "test test Test test wow super top success test.",
		Author:      "good-author",
		TgChatIds:   []int64{123},
	}

	ok1 := f.processor.stopWordsCheck(update.Description)
	ok2 := f.processor.authorCheck(update.Author)
	ok3 := f.processor.lengthCheck(update.Description)

	if !ok1 {
		t.Error("stopWordsCheck returned false result when true was expected")
	}
	if !ok2 {
		t.Error("authorCheck returned false result when true was expected")
	}
	if !ok3 {
		t.Error("lengthCheck returned false result when true was expected")
	}
}

func TestProcessor_SummarizationLong(t *testing.T) {
	cfg := &config.Config{
		LogLevel:               "",
		Brokers:                nil,
		RawTopic:               "",
		ProcessedTopic:         "",
		ConsumerGroup:          "",
		AIToken:                "",
		StopWords:              []string{"stop"},
		ExcludedAuthors:        []string{"bad-author"},
		MinLength:              20,
		SummarizationThreshold: 9,
		FaultTolerance:         nil,
	}

	f := prepare(t, cfg)
	update := &domain.RawUpdate{
		ID:          0,
		URL:         "https://github.com/Repo/Test",
		Description: "test test Test test wow super top success test.",
		Author:      "good-author",
		TgChatIds:   []int64{123},
	}

	res, ok := f.processor.Process(f.ctx, update)

	if res == nil {
		t.Fatal("Process returned a nil result")
	}
	if !ok {
		t.Fatal("Process returned false result when true was expected")
	}
	expectedDesc := "test test..."
	if res.Description != expectedDesc {
		t.Errorf("got: %s, want: %s", res.Description, expectedDesc)
	}
}

func TestProcessor_SummarizationShort(t *testing.T) {
	cfg := &config.Config{
		LogLevel:               "",
		Brokers:                nil,
		RawTopic:               "",
		ProcessedTopic:         "",
		ConsumerGroup:          "",
		AIToken:                "",
		StopWords:              []string{"stop"},
		ExcludedAuthors:        []string{"bad-author"},
		MinLength:              20,
		SummarizationThreshold: 100,
		FaultTolerance:         nil,
	}

	f := prepare(t, cfg)
	update := &domain.RawUpdate{
		ID:          0,
		URL:         "https://github.com/Repo/Test",
		Description: "test test Test test wow super top success test.",
		Author:      "good-author",
		TgChatIds:   []int64{123},
	}

	res, ok := f.processor.Process(f.ctx, update)

	if res == nil {
		t.Fatal("Process returned a nil result")
	}
	if !ok {
		t.Fatal("Process returned false result when true was expected")
	}
	expectedDesc := "test test Test test wow super top success test."
	if res.Description != expectedDesc {
		t.Errorf("got: %s, want: %s", res.Description, expectedDesc)
	}
}
