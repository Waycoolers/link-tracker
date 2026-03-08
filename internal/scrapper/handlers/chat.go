package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
)

func (h *Handler) ChatHandler(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/tg-chat/")
	if path == "" {
		SendError(w, http.StatusBadRequest, "Missing chat ID")
		return
	}

	switch r.Method {
	case http.MethodPost:
		h.registerChat(w, r)
	case http.MethodDelete:
		h.deleteChat(w, r)
	default:
		SendError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

func (h *Handler) registerChat(w http.ResponseWriter, r *http.Request) {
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

func (h *Handler) deleteChat(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/tg-chat/")
	id, err := strconv.ParseInt(path, 10, 64)
	if err != nil {
		SendError(w, http.StatusBadRequest, "Invalid chat ID")
		return
	}
	err = h.uc.DeleteChat(r.Context(), id)
	if err != nil {
		if errors.Is(err, domain.ErrChatNotFound) {
			SendError(w, http.StatusNotFound, "Chat not found")
		} else {
			SendError(w, http.StatusInternalServerError, "Internal error")
		}
		return
	}
	w.WriteHeader(http.StatusOK)
}
