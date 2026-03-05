package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/application/usecases"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
)

type Handler struct {
	uc *usecases.UseCase
}

func NewHandler(uc *usecases.UseCase) *Handler {
	return &Handler{uc: uc}
}

// sendJSON отправляет любой объект в формате JSON с указанным статусом
func sendJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		http.Error(w, `{"description":"Internal error"}`, http.StatusInternalServerError)
	}
}

// SendError отправляет ApiErrorResponse
func SendError(w http.ResponseWriter, status int, description string) {
	resp := domain.ApiErrorResponse{
		Description: description,
		Code:        http.StatusText(status),
	}
	sendJSON(w, status, resp)
}

// RegisterChat обрабатывает POST /tg-chat/{id}
func (h *Handler) RegisterChat(w http.ResponseWriter, r *http.Request) {
	// Извлекаем ID из пути после /tg-chat/
	path := strings.TrimPrefix(r.URL.Path, "/tg-chat/")
	id, err := strconv.ParseInt(path, 10, 64)
	if err != nil {
		SendError(w, http.StatusBadRequest, "Invalid chat ID")
		return
	}
	err = h.uc.RegisterChat(r.Context(), id)
	if err != nil {
		if errors.Is(err, domain.ErrChatAlreadyExists) {
			SendError(w, http.StatusConflict, "Chat already exists")
		} else {
			SendError(w, http.StatusInternalServerError, "Internal error")
		}
		return
	}
	w.WriteHeader(http.StatusOK)
}

// DeleteChat обрабатывает DELETE /tg-chat/{id}
func (h *Handler) DeleteChat(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/tg-chat/")
	id, err := strconv.ParseInt(path, 10, 64)
	if err != nil {
		SendError(w, http.StatusBadRequest, "Invalid chat ID")
		return
	}
	if err := h.uc.DeleteChat(r.Context(), id); err != nil {
		if errors.Is(err, domain.ErrChatNotFound) {
			SendError(w, http.StatusNotFound, "Chat not found")
		} else {
			SendError(w, http.StatusInternalServerError, "Internal error")
		}
		return
	}
	w.WriteHeader(http.StatusOK)
}

// LinksHandler обрабатывает GET, POST, DELETE /links
func (h *Handler) LinksHandler(w http.ResponseWriter, r *http.Request) {
	chatIDHeader := r.Header.Get("Tg-Chat-Id")
	if chatIDHeader == "" {
		SendError(w, http.StatusBadRequest, "Missing Tg-Chat-Id header")
		return
	}
	chatID, err := strconv.ParseInt(chatIDHeader, 10, 64)
	if err != nil {
		SendError(w, http.StatusBadRequest, "Invalid Tg-Chat-Id")
		return
	}

	switch r.Method {
	case http.MethodGet:
		h.getLinks(w, r, chatID)
	case http.MethodPost:
		h.addLink(w, r, chatID)
	case http.MethodDelete:
		h.removeLink(w, r, chatID)
	default:
		SendError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

func (h *Handler) getLinks(w http.ResponseWriter, r *http.Request, chatID int64) {
	links, err := h.uc.GetLinks(r.Context(), chatID)
	if err != nil {
		if errors.Is(err, domain.ErrChatNotFound) {
			SendError(w, http.StatusNotFound, "Chat not found")
		} else {
			SendError(w, http.StatusInternalServerError, "Internal error")
		}
		return
	}
	sendJSON(w, http.StatusOK, links)
}

func (h *Handler) addLink(w http.ResponseWriter, r *http.Request, chatID int64) {
	var req domain.AddLinkRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		SendError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	if req.Link == "" {
		SendError(w, http.StatusBadRequest, "link is required")
		return
	}
	link, err := h.uc.AddLink(r.Context(), chatID, req)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrChatNotFound):
			SendError(w, http.StatusNotFound, "Chat not found")
		case errors.Is(err, domain.ErrLinkAlreadyExists):
			SendError(w, http.StatusConflict, "link already tracked")
		default:
			SendError(w, http.StatusInternalServerError, "Internal error")
		}
		return
	}
	sendJSON(w, http.StatusOK, link)
}

func (h *Handler) removeLink(w http.ResponseWriter, r *http.Request, chatID int64) {
	var req domain.RemoveLinkRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		SendError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	if req.Link == "" {
		SendError(w, http.StatusBadRequest, "link is required")
		return
	}
	link, err := h.uc.RemoveLink(r.Context(), chatID, req)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrChatNotFound):
			SendError(w, http.StatusNotFound, "chat not found")
		case errors.Is(err, domain.ErrLinkNotFound):
			SendError(w, http.StatusNotFound, "link not found")
		default:
			SendError(w, http.StatusInternalServerError, "Internal error")
		}
		return
	}
	sendJSON(w, http.StatusOK, link)
}
