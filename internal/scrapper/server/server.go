package server

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/config"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/handlers"
)

type Server struct {
	httpServer *http.Server
	handler    *handlers.Handler
}

func New(cfg *config.Config, handler *handlers.Handler) *Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/tg-chat/", func(w http.ResponseWriter, r *http.Request) {
		handleChat(w, r, handler)
	})
	mux.HandleFunc("/links", handler.LinksHandler)

	return &Server{
		httpServer: &http.Server{
			Addr:    fmt.Sprintf(":%d", cfg.Scrapper.ServerPort),
			Handler: mux,
		},
		handler: handler,
	}
}

func handleChat(w http.ResponseWriter, r *http.Request, h *handlers.Handler) {
	path := strings.TrimPrefix(r.URL.Path, "/tg-chat/")
	if path == "" {
		handlers.SendError(w, http.StatusBadRequest, "Missing chat ID")
		return
	}

	switch r.Method {
	case http.MethodPost:
		h.RegisterChat(w, r)
	case http.MethodDelete:
		h.DeleteChat(w, r)
	default:
		handlers.SendError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

func (s *Server) Start() error {
	return s.httpServer.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}
