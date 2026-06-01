package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/bot"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/config"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/fault_tolerance/rate_limiter"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/metrics"
)

type HTTPServer struct {
	bot    *bot.Bot
	config *config.Config
	server *http.Server
}

func New(bot *bot.Bot, cfg *config.Config) (*HTTPServer, error) {
	return &HTTPServer{
		bot:    bot,
		config: cfg,
	}, nil
}

func (s *HTTPServer) newServer() *http.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/updates", s.handleUpdates)
	mux.Handle("/metrics", promhttp.Handler())

	addr := fmt.Sprintf(":%d", s.config.Bot.ServerPort)
	return &http.Server{
		Addr:    addr,
		Handler: rate_limiter.Middleware(s.config.Scrapper.FaultTolerance.RL)(mux),
	}
}

func (s *HTTPServer) Run() {
	s.server = s.newServer()
	go func() {
		slog.Info("Starting bot update server", "port", s.config.Bot.ServerPort)
		if err := s.server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("Update server failed", "error", err)
		}
	}()
}

func (s *HTTPServer) Shutdown(ctx context.Context) error {
	if s.server != nil {
		err := s.server.Shutdown(ctx)
		slog.Info("HTTP server stopped")
		return err
	}
	return nil
}

func (s *HTTPServer) handleUpdates(w http.ResponseWriter, r *http.Request) {
	slog.Info("Handling update", "method", r.Method, "path", r.URL.Path)
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			slog.Error("Failed to close response body", "error", err)
		}
	}(r.Body)

	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var update domain.LinkUpdate
	if err := json.NewDecoder(r.Body).Decode(&update); err != nil {
		slog.Warn("Invalid JSON in update request", "error", err)
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	if len(update.TgChatIds) == 0 {
		slog.Warn("Update request with no chat IDs", "url", update.URL)
		http.Error(w, "no chat ids provided", http.StatusBadRequest)
		return
	}

	var failures int
	for _, chatID := range update.TgChatIds {
		text := fmt.Sprintf("Обновление по ссылке %s:\n%s", update.URL, update.Description)
		if err := s.bot.BotClient.SendMessage(chatID, text); err != nil {
			slog.Error("Failed to send update", "chat", chatID, "error", err)
			failures++
		}
		metrics.SentNotifications.Inc()
	}

	if failures == len(update.TgChatIds) {
		slog.Error("All sends failed for update", "url", update.URL)
		http.Error(w, "failed to deliver updates", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}
