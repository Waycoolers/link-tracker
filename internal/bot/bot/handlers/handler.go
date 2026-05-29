package handlers

import (
	"context"
	"log/slog"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/application/bot_usecases"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/bot/commands"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/bot/state"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/metrics"
)

type Handler struct {
	base     *baseHandler
	scrapper *scrapperHandler
	sm       *state.Machine
}

func New(usecase *bot_usecases.UseCase, botClient domain.BotClient) (*Handler, error) {
	stateMachine := state.New()

	scrapper, err := newScrapperHandler(usecase, botClient, stateMachine)
	if err != nil {
		return nil, err
	}

	base, err := newBaseHandler(usecase, botClient)
	if err != nil {
		return nil, err
	}

	return &Handler{scrapper: scrapper, base: base, sm: stateMachine}, nil
}

func (h *Handler) HandleMessage(ctx context.Context, msg *domain.Message) {
	text := msg.Text

	// Если введена команда, то сбрасываем state
	allCommands := commands.Commands
	for _, cmd := range allCommands {
		if text == "/"+cmd.Command {
			slog.Info("Command detected, resetting state", "command", cmd.Command)
			h.sm.ScrapperSM.SetStep(state.Empty)
		}
	}

	step := h.sm.ScrapperSM.GetStep()
	if step != state.Empty {
		slog.Info("Processing step", "step", step)
		switch step {
		case state.AwaitingTrackLink:
			h.scrapper.HandleTrackLink(ctx, msg)
		case state.AwaitingUntrackLink:
			h.scrapper.HandleUntrackLink(ctx, msg)
		case state.AwaitingTags:
			h.scrapper.HandleAwaitingTags(ctx, msg)
		case state.AwaitingTagsForGetList:
			h.scrapper.HandleAwaitingTagsForGetList(ctx, msg)
		default:
			slog.Info("Unknown step", "step", step)
			h.base.ReplyUnknownMessage(ctx, msg)
		}
	} else {
		slog.Info("Processing command", "command", text)
		switch msg.Text {
		case "/start":
			h.base.Start(ctx, msg)
		case "/help":
			h.base.Help(ctx, msg)
		case "/track":
			h.scrapper.Track(ctx, msg)
		case "/untrack":
			h.scrapper.Untrack(ctx, msg)
		case "/list":
			h.scrapper.List(ctx, msg)
		case "/cancel":
			h.cancel(ctx, msg)
		default:
			slog.Info("Unknown command", "command", text)
			h.base.ReplyUnknownMessage(ctx, msg)
		}
	}
}

func (h *Handler) cancel(_ context.Context, msg *domain.Message) {
	metrics.BotCommandRequests.WithLabelValues("/cancel").Inc()
	start := time.Now()
	defer func() {
		duration := time.Since(start).Milliseconds()
		metrics.BotCommandDuration.WithLabelValues("command", "/cancel").Observe(float64(duration))
	}()

	chatID := msg.ChatID
	h.sm.ScrapperSM.SetStep(state.Empty)
	h.base.reply(chatID, "Действие отменено.")
}
