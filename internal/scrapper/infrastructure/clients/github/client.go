package github

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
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

func (c *Client) FetchLastUpdated(ctx context.Context, repoURL string) (time.Time, error) {
	parts := strings.Split(strings.TrimPrefix(repoURL, "https://github.com/"), "/")
	if len(parts) < 2 || parts[0] == "" || parts[1] == "" {
		slog.Error("FetchLastUpdated: Repo URL format is invalid", "url", repoURL)
		return time.Time{}, fmt.Errorf("invalid github url: %s", repoURL)
	}
	owner, repo := parts[0], parts[1]
	apiURL := fmt.Sprintf("https://api.github.com/repos/%s/%s", owner, repo)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
	if err != nil {
		slog.Error("FetchLastUpdated: Request creation error", "error", err)
		return time.Time{}, err
	}

	if c.token != "" {
		req.Header.Add("Authorization", "token "+c.token)
	}
	req.Header.Set("Accept", "application/vnd.github.v3+json")
	req.Header.Set("User-Agent", "Link-Tracker-App/1.0")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		slog.Error("FetchLastUpdated: Request execution error", "error", err)
		return time.Time{}, err
	}
	defer func(Body io.ReadCloser) {
		err = Body.Close()
		if err != nil {
			slog.Error("FetchLastUpdated: Request execution error", "error", err)
		}
	}(resp.Body)

	if resp.StatusCode != http.StatusOK {
		slog.Error("FetchLastUpdated: Request failed", "error", resp.Status)
		return time.Time{}, fmt.Errorf("github API returned %s", resp.Status)
	}

	var data struct {
		UpdatedAt time.Time `json:"updated_at"`
	}
	err = json.NewDecoder(resp.Body).Decode(&data)
	if err != nil {
		slog.Error("FetchLastUpdated: Request execution error", "error", err)
		return time.Time{}, err
	}
	return data.UpdatedAt, nil
}
