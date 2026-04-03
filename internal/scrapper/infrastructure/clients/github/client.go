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
	baseURL    string
}

func NewClient(token string, timeout time.Duration) domain.ServiceClient {
	return &Client{
		httpClient: &http.Client{Timeout: timeout},
		token:      token,
		baseURL:    "https://api.github.com",
	}
}

func NewClientWithBaseUrl(baseUrl string, token string, timeout time.Duration) domain.ServiceClient {
	return &Client{
		httpClient: &http.Client{Timeout: timeout},
		token:      token,
		baseURL:    baseUrl,
	}
}

func (c *Client) FetchLastUpdated(ctx context.Context, repoURL string) (time.Time, error) {
	parts := strings.Split(strings.TrimPrefix(repoURL, "https://github.com/"), "/")
	if len(parts) < 2 || parts[0] == "" || parts[1] == "" {
		slog.Error("FetchLastUpdated: Repo URL format is invalid", "url", repoURL)
		return time.Time{}, fmt.Errorf("invalid github url: %s", repoURL)
	}
	owner, repo := parts[0], parts[1]
	apiURL := fmt.Sprintf("%s/repos/%s/%s", c.baseURL, owner, repo)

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

func (c *Client) FetchEvents(ctx context.Context, repoURL string, since time.Time) ([]domain.Event, error) {
	owner, repo, err := parseGitHubRepo(repoURL)
	if err != nil {
		return nil, err
	}
	apiURL := fmt.Sprintf("%s/repos/%s/%s/issues", c.baseURL, owner, repo)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "token "+c.token)
	req.Header.Set("Accept", "application/vnd.github.v3+json")
	req.Header.Set("User-Agent", "Link-Tracker/1.0")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func(Body io.ReadCloser) {
		_ = Body.Close()
	}(resp.Body)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("github API returned %s", resp.Status)
	}

	var items []struct {
		Title       string                 `json:"title"`
		User        struct{ Login string } `json:"user"`
		CreatedAt   time.Time              `json:"created_at"`
		Body        string                 `json:"body"`
		PullRequest *struct{}              `json:"pull_request"`
	}
	err = json.NewDecoder(resp.Body).Decode(&items)
	if err != nil {
		return nil, err
	}

	events := make([]domain.Event, 0, len(items))
	for _, item := range items {
		if !item.CreatedAt.After(since) {
			continue
		}
		eventType := "issue"
		if item.PullRequest != nil {
			eventType = "pull_request"
		}
		preview := truncate(item.Body, 200)
		events = append(events, domain.Event{
			Title:     item.Title,
			Author:    item.User.Login,
			CreatedAt: item.CreatedAt,
			Preview:   preview,
			Type:      eventType,
		})
	}
	return events, nil
}

func truncate(s string, maxLen int) string {
	if maxLen <= 0 {
		return ""
	}
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	return string(runes[:maxLen]) + " ..."
}

func parseGitHubRepo(url string) (owner, repo string, err error) {
	parts := strings.Split(strings.TrimPrefix(url, "https://github.com/"), "/")
	if len(parts) < 2 {
		return "", "", fmt.Errorf("invalid github url: %s", url)
	}
	return parts[0], parts[1], nil
}
