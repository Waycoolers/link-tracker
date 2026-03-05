package stackoverflow

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type Client struct {
	httpClient *http.Client
}

func NewClient(timeout time.Duration) *Client {
	return &Client{
		httpClient: &http.Client{Timeout: timeout},
	}
}

// FetchLastUpdated принимает URL вопроса вида https://stackoverflow.com/questions/12345/title
func (c *Client) FetchLastUpdated(ctx context.Context, questionURL string) (time.Time, error) {
	// Извлекаем ID вопроса
	parts := strings.Split(strings.TrimPrefix(questionURL, "https://stackoverflow.com/questions/"), "/")
	if len(parts) < 1 {
		return time.Time{}, fmt.Errorf("invalid stackoverflow url: %s", questionURL)
	}
	idStr := parts[0]
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid question id: %s", idStr)
	}

	apiURL := fmt.Sprintf("https://api.stackexchange.com/2.3/questions/%d?site=stackoverflow", id)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
	if err != nil {
		return time.Time{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return time.Time{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return time.Time{}, fmt.Errorf("stackexchange API returned %s", resp.Status)
	}

	var wrapper struct {
		Items []struct {
			LastActivityDate int64 `json:"last_activity_date"`
		} `json:"items"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&wrapper); err != nil {
		return time.Time{}, err
	}
	if len(wrapper.Items) == 0 {
		return time.Time{}, fmt.Errorf("question not found")
	}
	// last_activity_date — Unix timestamp (seconds)
	return time.Unix(wrapper.Items[0].LastActivityDate, 0), nil
}
