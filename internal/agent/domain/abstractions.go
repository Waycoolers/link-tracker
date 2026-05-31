package domain

import "context"

type Summarizer interface {
	Summarize(ctx context.Context, text string) (string, error)
}

type Sender interface {
	SendProcessedUpdate(ctx context.Context, update *ProcessedUpdate) error
}
