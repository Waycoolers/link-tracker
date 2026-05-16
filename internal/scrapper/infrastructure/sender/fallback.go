package sender

import (
	"context"
	"log/slog"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
)

type FallbackSender struct {
	first  domain.UpdateSender
	second domain.UpdateSender
}

func NewFallbackSender(first domain.UpdateSender, second domain.UpdateSender) *FallbackSender {
	return &FallbackSender{
		first:  first,
		second: second,
	}
}

func (s *FallbackSender) SendUpdate(ctx context.Context, update domain.LinkUpdate) error {
	err := s.first.SendUpdate(ctx, update)
	if err != nil {
		slog.Error("Error first sending update", "error", err)
		err = s.second.SendUpdate(ctx, update)
		if err != nil {
			slog.Error("Error second sending update", "error", err)
			return err
		}
	}
	return nil
}
