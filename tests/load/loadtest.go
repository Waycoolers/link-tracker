package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"sync/atomic"
	"time"

	vegeta "github.com/tsenart/vegeta/v12/lib"
)

const (
	baseURL    = "http://localhost:8080"
	totalChats = 1000

	maxRate  = 200
	duration = 5 * time.Minute

	workers = 20
)

var rng = rand.New(rand.NewSource(time.Now().UnixNano()))

var getCount uint64
var postCount uint64

func main() {
	http.DefaultTransport.(*http.Transport).MaxIdleConnsPerHost = 1000

	attacker := vegeta.NewAttacker(
		vegeta.Workers(workers),
		vegeta.Timeout(5*time.Second),
	)

	var metrics vegeta.Metrics

	rate := vegeta.Rate{
		Freq: maxRate,
		Per:  time.Second,
	}

	for res := range attacker.Attack(targeter, rate, duration, "main") {
		metrics.Add(res)
	}

	metrics.Close()

	printSummary(metrics)
}

func targeter(t *vegeta.Target) error {
	chatID := rng.Intn(totalChats) + 1

	t.Header = http.Header{
		"Tg-Chat-Id": []string{fmt.Sprintf("%d", chatID)},
	}

	if rng.Float64() < 0.99 {
		t.Method = "GET"
		t.URL = baseURL + "/links"
		t.Body = nil

		atomic.AddUint64(&getCount, 1)
	} else {
		t.Method = "POST"
		t.URL = baseURL + "/links"

		body, _ := json.Marshal(map[string]interface{}{
			"link": fmt.Sprintf("https://github.com/user%d/repo%d", chatID, rng.Intn(1000)),
			"tags": []string{"loadtest"},
		})

		t.Body = body
		t.Header.Set("Content-Type", "application/json")

		atomic.AddUint64(&postCount, 1)
	}

	return nil
}

func printSummary(m vegeta.Metrics) {
	fmt.Printf("Total requests: %d\n", m.Requests)
	fmt.Printf("RPS: %.2f\n", m.Rate)

	fmt.Printf("\nLatency:\n")
	fmt.Printf("Mean: %s\n", m.Latencies.Mean)
	fmt.Printf("P50:  %s\n", m.Latencies.P50)
	fmt.Printf("P95:  %s\n", m.Latencies.P95)
	fmt.Printf("P99:  %s\n", m.Latencies.P99)

	fmt.Printf("\nStatus codes:\n")
	for code, count := range m.StatusCodes {
		fmt.Printf("%s: %d\n", code, count)
	}

	fmt.Printf("\nRequest types:\n")
	fmt.Printf("GET:  %d\n", getCount)
	fmt.Printf("POST: %d\n", postCount)

	fmt.Printf("\nSuccess: %.2f%%\n", m.Success*100)
}
