package summarizer

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/agent/config"
)

type AISummarizer struct {
	token  string
	client *http.Client
}

func New(cfg *config.Config) *AISummarizer {
	return &AISummarizer{token: cfg.AIToken,
		client: &http.Client{
			Timeout: cfg.FaultTolerance.HTTPTimeout,
		},
	}
}

type chatRequest struct {
	Model    string    `json:"model"`
	Messages []message `json:"messages"`
}

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatResponse struct {
	Choices []struct {
		Message message `json:"message"`
	} `json:"choices"`
}

const DefaultModel = "Qwen/Qwen3-0.6B"

func (s *AISummarizer) Summarize(ctx context.Context, text string) (string, error) {
	url := "https://api.featherless.ai/v1/chat/completions"
	reqData := chatRequest{
		Model: DefaultModel,
		Messages: []message{
			{
				Role:    "system",
				Content: "Summarize the following text in 2–3 sentences",
			},
			{
				Role:    "user",
				Content: text,
			},
		},
	}

	reqBody, err := json.Marshal(reqData)
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(reqBody))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+s.token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return "", err
	}
	defer func(Body io.ReadCloser) {
		_ = Body.Close()
	}(resp.Body)

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var res chatResponse
	err = json.NewDecoder(resp.Body).Decode(&res)
	if err != nil {
		return "", err
	}
	if len(res.Choices) == 0 {
		return "", fmt.Errorf("AI response contains no choices")
	}

	return res.Choices[0].Message.Content, nil
}
