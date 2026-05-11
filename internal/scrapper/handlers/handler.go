package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecases"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
)

type Handler struct {
	uc    *usecases.UseCase
	cache domain.CacheDB
}

func New(uc *usecases.UseCase, cache domain.CacheDB) *Handler {
	return &Handler{uc: uc, cache: cache}
}

func sendJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	err := json.NewEncoder(w).Encode(v)
	if err != nil {
		slog.Error("Error sending JSON", "error", err)
		http.Error(w, `{"description":"Internal error"}`, http.StatusInternalServerError)
	}
}

func SendError(w http.ResponseWriter, status int, description string) {
	resp := domain.ApiErrorResponse{
		Description: description,
		Code:        http.StatusText(status),
	}
	slog.Warn("Sending error response", "status", status, "description", description)
	sendJSON(w, status, resp)
}
