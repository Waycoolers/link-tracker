package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// Scrapper
var (
	LinksOnTrack = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "links_on_track_total",
			Help: "Количество ссылок в БД, поставленных на мониторинг",
		},
		[]string{"tracked_source"},
	)

	ScrapperRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "request_duration_ms_total",
			Help:    "Длительность одной операции в миллисекундах",
			Buckets: []float64{10, 50, 100, 500, 1000, 2000, 5000},
		},
		[]string{"scope", "scope_type"},
	)

	ScrapperAPIRequests = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "api_requests_total",
			Help: "Счетчик пришедших к API запросов",
		},
		[]string{"source", "status"},
	)
)

// Bot
var (
	BotCommandRequests = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "command_requests_total",
			Help: "Счетчик обработанных команд в боте",
		},
		[]string{"command"},
	)

	BotCommandDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "command_duration_ms_total",
			Help:    "Длительность одной операции в миллисекундах",
			Buckets: []float64{10, 50, 100, 500, 1000, 2000, 5000},
		},
		[]string{"scope", "scope_type"},
	)

	SentNotifications = promauto.NewCounter(
		prometheus.CounterOpts{
			Name: "sent_notification_total",
			Help: "Счетчик отправленных нотификаций",
		},
	)
)
