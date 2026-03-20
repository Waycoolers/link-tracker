package stackoverflow

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
)

type Client struct {
	httpClient *http.Client
	token      string
}

func NewClient(token string, timeout time.Duration) domain.ServiceClient {
	return &Client{
		httpClient: &http.Client{Timeout: timeout},
		token:      token,
	}
}

func (c *Client) FetchLastUpdated(ctx context.Context, questionURL string) (time.Time, error) {
	parts := strings.Split(strings.TrimPrefix(questionURL, "https://stackoverflow.com/questions/"), "/")
	if len(parts) < 1 {
		slog.Error("FetchLastUpdated: Question URL is empty")
		return time.Time{}, fmt.Errorf("invalid stackoverflow url: %s", questionURL)
	}
	idStr := parts[0]
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		slog.Error("FetchLastUpdated error", "error", err)
		return time.Time{}, fmt.Errorf("invalid question id: %s", idStr)
	}

	apiURL := fmt.Sprintf("https://api.stackexchange.com/2.3/questions/%d?site=stackoverflow", id)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
	if err != nil {
		slog.Error("FetchLastUpdated http.NewRequestWithContext", "error", err)
		return time.Time{}, err
	}

	if c.token != "" {
		req.Header.Add("Authorization", "token "+c.token)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		slog.Error("Scrapper shutdown error", "error", err)
		return time.Time{}, err
	}
	defer func(Body io.ReadCloser) {
		err = Body.Close()
		if err != nil {
			slog.Error("Failed to close response body", "error", err)
		}
	}(resp.Body)

	if resp.StatusCode != http.StatusOK {
		slog.Error("Failed to fetch last updated question", "status", resp.StatusCode)
		return time.Time{}, fmt.Errorf("stackexchange API returned %s", resp.Status)
	}

	var wrapper struct {
		Items []struct {
			LastActivityDate int64 `json:"last_activity_date"`
		} `json:"items"`
	}
	err = json.NewDecoder(resp.Body).Decode(&wrapper)
	if err != nil {
		slog.Error("Failed to decode response body", "error", err)
		return time.Time{}, err
	}
	if len(wrapper.Items) == 0 {
		slog.Error("Failed to fetch last updated question", "status", resp.StatusCode)
		return time.Time{}, fmt.Errorf("question not found")
	}
	return time.Unix(wrapper.Items[0].LastActivityDate, 0), nil
}
