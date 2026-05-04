package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	baseURL      = "http://localhost:8080"
	totalChats   = 1000
	linksPerChat = 100
)

func main() {
	httpTimeout := 5 * time.Second

	for i := 1; i <= totalChats; i++ {
		_, _ = http.Post(fmt.Sprintf("%s/tg-chat/%d", baseURL, i), "application/json", nil)

		for j := 0; j < linksPerChat; j++ {
			payload := struct {
				Link    string   `json:"link"`
				Tags    []string `json:"tags"`
				Filters []string `json:"filters"`
			}{
				Link: fmt.Sprintf("https://github.com/user%d/repo%d", i, j),
				Tags: []string{"test"},
			}
			data, _ := json.Marshal(payload)
			req, _ := http.NewRequest(http.MethodPost, baseURL+"/links", bytes.NewReader(data))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Tg-Chat-Id", fmt.Sprintf("%d", i))

			client := &http.Client{Timeout: httpTimeout}
			resp, err := client.Do(req)
			if err != nil {
				fmt.Printf("Error chat %d link %d: %v\n", i, j, err)
				continue
			}
			_, _ = io.Copy(io.Discard, resp.Body)
			_ = resp.Body.Close()
		}
		fmt.Printf("Chat %d done (%d links)\n", i, linksPerChat)
	}
	fmt.Println("Preparation complete")
}
