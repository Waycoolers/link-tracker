package scrapper_client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/config"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/domain"
)

type client struct {
	baseURL    string
	httpClient *http.Client
}

func NewScrapperClient(cfg *config.Config) (domain.ScrapperClient, error) {
	url := cfg.Scrapper.Url
	timeout := time.Duration(cfg.Scrapper.HTTPTimeout) * time.Second
	return &client{
		baseURL: url,
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}, nil
}

func (c *client) RegisterChat(chatID int64) error {
	url := fmt.Sprintf("%s/tg-chat/%d", c.baseURL, chatID)
	req, err := http.NewRequest(http.MethodPost, url, nil)
	if err != nil {
		slog.Error("Failed to create request", "chat", chatID, "error", err)
		return fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		slog.Error("Failed to send request", "chat", chatID, "error", err)
		return fmt.Errorf("do request: %w", err)
	}
	defer func(Body io.ReadCloser) {
		err = Body.Close()
		if err != nil {
			slog.Error("Failed to close response body", "error", err)
		}
	}(resp.Body)

	if resp.StatusCode == http.StatusConflict {
		return domain.ErrChatAlreadyExists
	}

	return c.handleResponse(resp, http.StatusOK)
}

func (c *client) DeleteChat(chatID int64) error {
	url := fmt.Sprintf("%s/tg-chat/%d", c.baseURL, chatID)
	req, err := http.NewRequest(http.MethodDelete, url, nil)
	if err != nil {
		slog.Error("Failed to create request", "chat", chatID, "error", err)
		return fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		slog.Error("Failed to send request", "chat", chatID, "error", err)
		return fmt.Errorf("do request: %w", err)
	}
	defer func(Body io.ReadCloser) {
		err = Body.Close()
		if err != nil {
			slog.Error("Failed to close response body", "error", err)
		}
	}(resp.Body)

	return c.handleResponse(resp, http.StatusOK)
}

func (c *client) AddLink(chatID int64, url string, tags, filters []string) error {
	reqBody := struct {
		Link    string
		Tags    []string
		Filters []string
	}{
		Link:    url,
		Tags:    tags,
		Filters: filters,
	}
	data, err := json.Marshal(reqBody)
	if err != nil {
		slog.Error("Failed to marshal request body", "error", err)
		return fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, c.baseURL+"/links", bytes.NewReader(data))
	if err != nil {
		slog.Error("Failed to create request", "chat", chatID, "error", err)
		return fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Tg-Chat-Id", fmt.Sprintf("%d", chatID))

	resp, err := c.httpClient.Do(req)
	if err != nil {
		slog.Error("Failed to send request", "chat", chatID, "error", err)
		return fmt.Errorf("do request: %w", err)
	}
	defer func(Body io.ReadCloser) {
		err = Body.Close()
		if err != nil {
			slog.Error("Failed to close response body", "error", err)
		}
	}(resp.Body)

	return c.handleResponse(resp, http.StatusOK)
}

func (c *client) RemoveLink(chatID int64, url string) error {
	reqBody := struct {
		Link string
	}{
		Link: url,
	}
	data, err := json.Marshal(reqBody)
	if err != nil {
		slog.Error("Failed to marshal request body", "error", err)
		return fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequest(http.MethodDelete, c.baseURL+"/links", bytes.NewReader(data))
	if err != nil {
		slog.Error("Failed to create request", "chat", chatID, "error", err)
		return fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Tg-Chat-Id", fmt.Sprintf("%d", chatID))

	resp, err := c.httpClient.Do(req)
	if err != nil {
		slog.Error("Failed to send request", "chat", chatID, "error", err)
		return fmt.Errorf("do request: %w", err)
	}
	defer func(Body io.ReadCloser) {
		err = Body.Close()
		if err != nil {
			slog.Error("Failed to close response body", "error", err)
		}
	}(resp.Body)

	if resp.StatusCode == http.StatusNotFound {
		return domain.ErrLinkNotFound
	}

	return c.handleResponse(resp, http.StatusOK)
}

func (c *client) GetLinks(chatID int64) ([]domain.LinkResponse, error) {
	req, err := http.NewRequest(http.MethodGet, c.baseURL+"/links", nil)
	if err != nil {
		slog.Error("Failed to create request", "chat", chatID, "error", err)
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Tg-Chat-Id", fmt.Sprintf("%d", chatID))

	resp, err := c.httpClient.Do(req)
	if err != nil {
		slog.Error("Failed to send request", "chat", chatID, "error", err)
		return nil, fmt.Errorf("do request: %w", err)
	}
	defer func(Body io.ReadCloser) {
		err = Body.Close()
		if err != nil {
			slog.Error("close response body", "error", err)
		}
	}(resp.Body)

	if resp.StatusCode != http.StatusOK {
		slog.Error("Failed to get links", "chat", chatID, "status", resp.Status)
		return nil, c.parseError(resp)
	}

	var listResp struct {
		Links []domain.LinkResponse
		Size  int32
	}
	if err = json.NewDecoder(resp.Body).Decode(&listResp); err != nil {
		slog.Error("Failed to decode response body", "error", err)
		return nil, fmt.Errorf("decode response: %w", err)
	}
	return listResp.Links, nil
}

func (c *client) handleResponse(resp *http.Response, expectedStatus int) error {
	if resp.StatusCode == expectedStatus {
		return nil
	}
	return c.parseError(resp)
}

func (c *client) parseError(resp *http.Response) error {
	var apiErr struct {
		Description string
		Code        string
	}
	if err := json.NewDecoder(resp.Body).Decode(&apiErr); err == nil && apiErr.Description != "" {
		slog.Error(apiErr.Description)
		return fmt.Errorf("scrapper error (status %d): %s", resp.StatusCode, apiErr.Description)
	}
	return fmt.Errorf("scrapper returned status %d", resp.StatusCode)
}
