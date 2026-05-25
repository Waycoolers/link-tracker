package usecases

import (
	"context"
	"strings"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/agent/config"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/agent/domain"
)

type Processor struct {
	cfg        *config.Config
	summarizer domain.Summarizer
}

func NewProcessor(cfg *config.Config, aiSummarizer domain.Summarizer) *Processor {
	return &Processor{
		cfg:        cfg,
		summarizer: aiSummarizer,
	}
}

func (p *Processor) Process(ctx context.Context, update *domain.RawUpdate) (*domain.ProcessedUpdate, bool) {
	ok := p.lengthCheck(update.Description)
	if !ok {
		return nil, false
	}

	ok = p.authorCheck(update.Author)
	if !ok {
		return nil, false
	}

	ok = p.stopWordsCheck(update.Description)
	if !ok {
		return nil, false
	}

	finalDesc := p.summarize(ctx, update.Description)

	priority := GetPriority(finalDesc, p.cfg.HighKeywords, p.cfg.LowKeywords)

	return &domain.ProcessedUpdate{
		ID:          update.ID,
		URL:         update.URL,
		Description: finalDesc,
		TgChatIds:   update.TgChatIds,
		Priority:    priority,
	}, true
}

func (p *Processor) lengthCheck(description string) bool {
	if len(description) < p.cfg.MinLength {
		return false
	}
	return true
}

func (p *Processor) authorCheck(author string) bool {
	for _, excAuthor := range p.cfg.ExcludedAuthors {
		if author == excAuthor {
			return false
		}
	}
	return true
}

func (p *Processor) stopWordsCheck(description string) bool {
	descLower := strings.ToLower(description)
	for _, word := range p.cfg.StopWords {
		if strings.Contains(descLower, strings.ToLower(word)) {
			return false
		}
	}
	return true
}

func (p *Processor) summarize(ctx context.Context, description string) string {
	if len(description) > p.cfg.SummarizationThreshold {
		summary, err := p.summarizer.Summarize(ctx, description)
		if err == nil {
			return summary
		}
	}
	return description
}
