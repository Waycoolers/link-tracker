package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/config"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/handlers"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/fault_tolerance/rate_limiter"
)

type HTTPServer struct {
	config *config.Config
	server *http.Server
	h      *handlers.Handler
}

func New(cfg *config.Config, h *handlers.Handler) *HTTPServer {
	return &HTTPServer{
		config: cfg,
		h:      h,
	}
}

func (s *HTTPServer) newServer() *http.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/tg-chat/", s.h.ChatHandler)
	mux.HandleFunc("/links", s.h.LinksHandler)

	addr := fmt.Sprintf(":%d", s.config.Scrapper.ServerPort)
	return &http.Server{
		Addr:    addr,
		Handler: rate_limiter.Middleware(s.config.Scrapper.FaultTolerance.RL)(mux),
	}
}

func (s *HTTPServer) Run() {
	s.server = s.newServer()
	go func() {
		slog.Info("Starting scrapper server", "port", s.config.Scrapper.ServerPort)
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
