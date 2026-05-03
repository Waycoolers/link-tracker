package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
)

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
	key := fmt.Sprintf("list:%d", chatID)
	cachedLinks, err := h.cache.Get(r.Context(), key)
	slog.Info("DEBUG", "value", cachedLinks, "err", err)
	if err == nil && cachedLinks != "" {
		w.Header().Set("Content-Type", "application/json")
		_, err = w.Write([]byte(cachedLinks))
		if err != nil {
			slog.Error("Failed to write response", "err", err)
		}
		return
	}

	slog.Info("DEBUG", "value", "Обратились к бд")
	links, err := h.uc.GetLinks(r.Context(), chatID)
	if err != nil {
		if errors.Is(err, domain.ErrChatNotFound) {
			SendError(w, http.StatusNotFound, "Chat not found")
		} else {
			SendError(w, http.StatusInternalServerError, "Internal error")
		}
		return
	}

	marshalledLinks, err := json.Marshal(links)
	_ = h.cache.Put(r.Context(), key, string(marshalledLinks))

	sendJSON(w, http.StatusOK, links)
}

func (h *Handler) addLink(w http.ResponseWriter, r *http.Request, chatID int64) {
	var req domain.AddLinkRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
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

	key := fmt.Sprintf("list:%d", chatID)
	_ = h.cache.Delete(r.Context(), key)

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

	key := fmt.Sprintf("list:%d", chatID)
	_ = h.cache.Delete(r.Context(), key)

	sendJSON(w, http.StatusOK, link)
}
