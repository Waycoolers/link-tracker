package stackoverflow

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/sony/gobreaker/v2"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/fault_tolerance/circuit_breaker"
	ftconfig "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/fault_tolerance/config"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/fault_tolerance/retries"
)

type Client struct {
	cfg        *ftconfig.Config
	httpClient *http.Client
	token      string
	baseURL    string
	cb         *gobreaker.CircuitBreaker[*http.Response]
}

func NewClient(token string, cfg *ftconfig.Config) domain.ServiceClient {
	return &Client{
		cfg:        cfg,
		httpClient: &http.Client{Timeout: cfg.HTTPTimeout},
		token:      token,
		baseURL:    "https://api.stackoverflow.com",
		cb:         circuit_breaker.New(cfg.CB),
	}
}

func NewClientWithBaseUrl(baseUrl string, token string, cfg *ftconfig.Config) domain.ServiceClient {
	return &Client{
		cfg:        cfg,
		httpClient: &http.Client{Timeout: cfg.HTTPTimeout},
		token:      token,
		baseURL:    baseUrl,
		cb:         circuit_breaker.New(cfg.CB),
	}
}

func (c *Client) FetchLastUpdated(ctx context.Context, questionURL string) (time.Time, error) {
	ctx, cancel := context.WithTimeout(ctx, c.cfg.HTTPTimeout)
	defer cancel()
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

	apiURL := fmt.Sprintf("%s/2.3/questions/%d?site=stackoverflow", c.baseURL, id)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
	if err != nil {
		slog.Error("FetchLastUpdated http.NewRequestWithContext", "error", err)
		return time.Time{}, err
	}

	if c.token != "" {
		req.Header.Add("Authorization", "token "+c.token)
	}
	req.Header.Set("User-Agent", "Link-Tracker-App/1.0")

	resp, err := c.cb.Execute(func() (*http.Response, error) {
		return retries.DoWithRetry(ctx, c.httpClient, req, c.cfg.Retry)
	})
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

func (c *Client) FetchEvents(ctx context.Context, resourceURL string, since time.Time) ([]domain.Event, error) {
	id, err := parseQuestionID(resourceURL)
	if err != nil {
		return nil, err
	}

	q, err := c.getQuestion(ctx, id)
	if err != nil {
		return nil, err
	}
	title := q.Title

	answers, err := c.getAnswers(ctx, id, since)
	if err != nil {
		slog.Error("failed to fetch answers", "error", err)
		answers = nil
	}
	comments, err := c.getComments(ctx, id, since)
	if err != nil {
		slog.Error("failed to fetch comments", "error", err)
		comments = nil
	}

	var events []domain.Event

	// Обработка ответов
	for _, ans := range answers {
		createdAt := time.Unix(ans.CreationDate, 0)
		if !since.IsZero() && !createdAt.After(since) {
			continue
		}
		preview := truncate(ans.Body, 200)
		events = append(events, domain.Event{
			Title:     title,
			Author:    ans.Owner.DisplayName,
			CreatedAt: createdAt,
			Preview:   preview,
			Type:      "answer",
		})
	}

	// Обработка комментариев
	for _, cmt := range comments {
		createdAt := time.Unix(cmt.CreationDate, 0)
		if !since.IsZero() && !createdAt.After(since) {
			continue
		}
		preview := truncate(cmt.Body, 200)
		events = append(events, domain.Event{
			Title:     title,
			Author:    cmt.Owner.DisplayName,
			CreatedAt: createdAt,
			Preview:   preview,
			Type:      "comment",
		})
	}

	// Сортировка по времени создания
	sort.Slice(events, func(i, j int) bool {
		return events[i].CreatedAt.Before(events[j].CreatedAt)
	})

	return events, nil
}

type Question struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

type Answer struct {
	AnswerID     int64  `json:"answer_id"`
	Body         string `json:"body"`
	CreationDate int64  `json:"creation_date"`
	Owner        struct {
		DisplayName string `json:"display_name"`
	} `json:"owner"`
}

type Comment struct {
	CommentID    int64  `json:"comment_id"`
	Body         string `json:"body"`
	CreationDate int64  `json:"creation_date"`
	Owner        struct {
		DisplayName string `json:"display_name"`
	} `json:"owner"`
}

func (c *Client) fetch(ctx context.Context, url string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, c.cfg.HTTPTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	req.Header.Set("User-Agent", "Link-Tracker/1.0")

	resp, err := c.cb.Execute(func() (*http.Response, error) {
		return retries.DoWithRetry(ctx, c.httpClient, req, c.cfg.Retry)
	})
	if err != nil {
		return nil, err
	}
	defer func(Body io.ReadCloser) {
		_ = Body.Close()
	}(resp.Body)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("stackexchange API returned %s", resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	return body, nil
}

func parseQuestionID(questionURL string) (int64, error) {
	parts := strings.Split(strings.TrimPrefix(questionURL, "https://stackoverflow.com/questions/"), "/")
	if len(parts) < 1 {
		return 0, fmt.Errorf("invalid stackoverflow url: %s", questionURL)
	}
	idStr := parts[0]
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid question id: %s", idStr)
	}
	return id, nil
}

func (c *Client) getQuestion(ctx context.Context, id int64) (*Question, error) {
	url := fmt.Sprintf("%s/2.3/questions/%d?site=stackoverflow&filter=withbody", c.baseURL, id)
	body, err := c.fetch(ctx, url)
	if err != nil {
		return nil, err
	}
	var wrapper struct {
		Items []Question `json:"items"`
	}
	err = json.Unmarshal(body, &wrapper)
	if err != nil {
		return nil, err
	}
	if len(wrapper.Items) == 0 {
		return nil, fmt.Errorf("question not found")
	}
	return &wrapper.Items[0], nil
}

func (c *Client) getAnswers(ctx context.Context, id int64, since time.Time) ([]Answer, error) {
	url := fmt.Sprintf("%s/2.3/questions/%d/answers?site=stackoverflow&order=desc&sort=creation&filter=withbody", c.baseURL, id)
	if !since.IsZero() {
		url += fmt.Sprintf("&fromdate=%d", since.Unix())
	}
	body, err := c.fetch(ctx, url)
	if err != nil {
		return nil, err
	}
	var wrapper struct {
		Items []Answer `json:"items"`
	}
	err = json.Unmarshal(body, &wrapper)
	if err != nil {
		return nil, err
	}
	return wrapper.Items, nil
}

func (c *Client) getComments(ctx context.Context, id int64, since time.Time) ([]Comment, error) {
	url := fmt.Sprintf("%s/2.3/questions/%d/comments?site=stackoverflow&order=desc&sort=creation&filter=withbody", c.baseURL, id)
	if !since.IsZero() {
		url += fmt.Sprintf("&fromdate=%d", since.Unix())
	}
	body, err := c.fetch(ctx, url)
	if err != nil {
		return nil, err
	}
	var wrapper struct {
		Items []Comment `json:"items"`
	}
	err = json.Unmarshal(body, &wrapper)
	if err != nil {
		return nil, err
	}
	return wrapper.Items, nil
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
