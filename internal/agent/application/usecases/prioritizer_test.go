package usecases

import (
	"testing"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/agent/config"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/agent/domain"
)

func TestPrioritizer_High(t *testing.T) {
	cfg := &config.Config{
		LogLevel:               "",
		Brokers:                nil,
		RawTopic:               "",
		ProcessedTopic:         "",
		ConsumerGroup:          "",
		AIToken:                "",
		StopWords:              nil,
		ExcludedAuthors:        nil,
		MinLength:              0,
		SummarizationThreshold: 999999,
		HighKeywords:           []string{"high"},
		LowKeywords:            nil,
		WindowMs:               0,
		FaultTolerance:         nil,
	}

	f := prepare(t, cfg)
	update := &domain.RawUpdate{
		ID:          0,
		URL:         "https://github.com/Repo/Test",
		Description: "test test test big test high",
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
	if res.Priority != HighPriority {
		t.Fatalf("The processing resulted in a result that did not have a high priority: %s", res.Priority)
	}
}

func TestPrioritizer_Medium(t *testing.T) {
	cfg := &config.Config{
		LogLevel:               "",
		Brokers:                nil,
		RawTopic:               "",
		ProcessedTopic:         "",
		ConsumerGroup:          "",
		AIToken:                "",
		StopWords:              nil,
		ExcludedAuthors:        nil,
		MinLength:              0,
		SummarizationThreshold: 999999,
		HighKeywords:           []string{"high"},
		LowKeywords:            []string{"small"},
		WindowMs:               0,
		FaultTolerance:         nil,
	}

	f := prepare(t, cfg)
	update := &domain.RawUpdate{
		ID:          0,
		URL:         "https://github.com/Repo/Test",
		Description: "test test test big test higher than the highest and smaller than smallest",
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
	if res.Priority != MediumPriority {
		t.Fatalf("The processing resulted in a result that did not have a meduim priority: %s", res.Priority)
	}
}

func TestPrioritizer_Low(t *testing.T) {
	cfg := &config.Config{
		LogLevel:               "",
		Brokers:                nil,
		RawTopic:               "",
		ProcessedTopic:         "",
		ConsumerGroup:          "",
		AIToken:                "",
		StopWords:              nil,
		ExcludedAuthors:        nil,
		MinLength:              0,
		SummarizationThreshold: 999999,
		HighKeywords:           []string{"high"},
		LowKeywords:            []string{"low"},
		WindowMs:               0,
		FaultTolerance:         nil,
	}

	f := prepare(t, cfg)
	update := &domain.RawUpdate{
		ID:          0,
		URL:         "https://github.com/Repo/Test",
		Description: "test test test big test low very low",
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
	if res.Priority != LowPriority {
		t.Fatalf("The processing resulted in a result that did not have a low priority: %s", res.Priority)
	}
}
