package metrics

import (
	"log/slog"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/push"
)

func StartPusher(jobName string, url string) {
	go func() {
		for {
			err := push.New(url, jobName).
				Gatherer(prometheus.DefaultGatherer).
				Push()

			if err != nil {
				slog.Error("Could not push metrics", "error", err)
			}
			time.Sleep(5 * time.Second)
		}
	}()
}
