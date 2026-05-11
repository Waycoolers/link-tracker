package config

import (
	"log/slog"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/kafka"
)

type Config struct {
	Scrapper        *ScrapperConfig
	DB              *DatabaseConfig
	Kafka           *kafka.ProducerConfig
	Cache           *CacheConfig
	LogLevel        string
	ShutdownTimeout time.Duration
	Tokens          *Tokens
	SenderType      string
}

type ScrapperConfig struct {
	ServerPort    int
	BotURL        string
	CheckInterval int
	HTTPTimeout   time.Duration
	BatchSize     int
	WorkersCount  int
}

type DatabaseConfig struct {
	Host       string
	Port       string
	User       string
	Password   string
	Name       string
	AccessType string
}

type CacheConfig struct {
	Addr     string
	CacheTTL time.Duration
	UseCSC   bool
	CSCTTL   time.Duration
}

type Tokens struct {
	GHToken string
	SOToken string
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	logLevel := os.Getenv("LOG_LEVEL")
	if logLevel == "" {
		slog.Warn("not found LOG_LEVEL")
	}

	shutdownTimeout := os.Getenv("SHUTDOWN_TIMEOUT")
	if shutdownTimeout == "" {
		shutdownTimeout = "5"
		slog.Warn("not found SHUTDOWN_TIMEOUT")
	}

	intShutdownTimeout, err := strconv.Atoi(shutdownTimeout)
	if err != nil {
		slog.Error("failed to convert SHUTDOWN_TIMEOUT to int")
		return nil, err
	}

	sender := os.Getenv("SENDER")
	if sender == "" {
		sender = "kafka"
		slog.Warn("not found SENDER")
	}

	scrapper, err := loadScrapperConfig()
	if err != nil {
		return nil, err
	}

	dbConfig, err := loadDatabaseConfig()
	if err != nil {
		return nil, err
	}

	tokens, err := loadTokens()
	if err != nil {
		return nil, err
	}

	cache, err := loadCacheConfig()
	if err != nil {
		return nil, err
	}

	cfg := Config{
		Scrapper:        scrapper,
		DB:              dbConfig,
		Cache:           cache,
		LogLevel:        logLevel,
		ShutdownTimeout: time.Duration(intShutdownTimeout) * time.Second,
		Tokens:          tokens,
		SenderType:      sender,
	}

	if sender == "kafka" {
		kafkaCfg, err := kafka.LoadProducerConfig()
		if err != nil {
			return nil, err
		}
		cfg.Kafka = kafkaCfg
	}

	return &cfg, nil
}

func loadScrapperConfig() (*ScrapperConfig, error) {
	serverPort := os.Getenv("SCRAPPER_PORT")
	if serverPort == "" {
		serverPort = "8080"
		slog.Warn("not found SCRAPPER_PORT")
	}

	botURL := os.Getenv("BOT_URL")
	if botURL == "" {
		botURL = "http://localhost:8081"
		slog.Warn("not found BOT_URL")
	}

	checkInterval := os.Getenv("CHECK_INTERVAL")
	if checkInterval == "" {
		checkInterval = "30"
		slog.Warn("not found CHECK_INTERVAL")
	}

	httpTimeout := os.Getenv("HTTP_TIMEOUT")
	if httpTimeout == "" {
		httpTimeout = "10"
		slog.Warn("not found HTTP_TIMEOUT")
	}

	batchSize := os.Getenv("BATCH_SIZE")
	if batchSize == "" {
		batchSize = "100"
		slog.Warn("not found BATCH_SIZE")
	}

	workersCount := os.Getenv("WORKERS_COUNT")
	if workersCount == "" {
		workersCount = "10"
	}

	intServerPort, err := strconv.Atoi(serverPort)
	if err != nil {
		slog.Error("failed to convert SCRAPPER_PORT to int")
		return nil, err
	}
	intCheckInterval, err := strconv.Atoi(checkInterval)
	if err != nil {
		slog.Error("failed to convert CHECK_INTERVAL to int")
		return nil, err
	}
	intHTTPTimeout, err := strconv.Atoi(httpTimeout)
	if err != nil {
		slog.Error("failed to convert HTTP_TIMEOUT to int")
		return nil, err
	}
	intBatchSize, err := strconv.Atoi(batchSize)
	if err != nil {
		slog.Error("failed to convert BATCH_SIZE to int")
		return nil, err
	}
	intWorkersCount, err := strconv.Atoi(workersCount)
	if err != nil {
		slog.Error("failed to convert WORKERS_COUNT to int")
		return nil, err
	}

	return &ScrapperConfig{
		ServerPort:    intServerPort,
		BotURL:        botURL,
		CheckInterval: intCheckInterval,
		HTTPTimeout:   time.Duration(intHTTPTimeout) * time.Second,
		BatchSize:     intBatchSize,
		WorkersCount:  intWorkersCount,
	}, nil
}

func loadDatabaseConfig() (*DatabaseConfig, error) {
	host := os.Getenv("DB_HOST")
	if host == "" {
		host = "localhost"
		slog.Warn("not found DB_HOST")
	}
	port := os.Getenv("DB_PORT")
	if port == "" {
		port = "5432"
		slog.Warn("not found DB_PORT")
	}
	user := os.Getenv("DB_USER")
	if user == "" {
		user = "postgres"
		slog.Warn("not found DB_USER")
	}
	password := os.Getenv("DB_PASSWORD")
	if password == "" {
		password = "postgres"
		slog.Warn("not found DB_PASSWORD")
	}
	name := os.Getenv("DB_NAME")
	if name == "" {
		name = "link_tracker"
		slog.Warn("not found DB_NAME")
	}

	accessType := os.Getenv("ACCESS_TYPE")
	if accessType == "" {
		accessType = "SQL"
		slog.Warn("not found ACCESS_TYPE")
	}

	return &DatabaseConfig{
		Host:       host,
		Port:       port,
		User:       user,
		Password:   password,
		Name:       name,
		AccessType: accessType,
	}, nil
}

func loadTokens() (*Tokens, error) {
	gh := os.Getenv("GH_TOKEN")
	if gh == "" {
		slog.Warn("not found GH_TOKEN")
	}
	so := os.Getenv("SO_TOKEN")
	if so == "" {
		slog.Warn("not found SO_TOKEN")
	}

	return &Tokens{
		GHToken: gh,
		SOToken: so,
	}, nil
}

func loadCacheConfig() (*CacheConfig, error) {
	addr := os.Getenv("CACHE_ADDRS")
	if addr == "" {
		addr = "localhost:6379"
		slog.Warn("not found CACHE_ADDRS")
	}
	cacheTTL := os.Getenv("CACHE_TTL")
	if cacheTTL == "" {
		cacheTTL = "300"
		slog.Warn("not found CACHE_TTL")
	}
	intCacheTTL, err := strconv.Atoi(cacheTTL)
	if err != nil {
		return nil, err
	}

	csc := os.Getenv("CSC")
	var useCSC bool
	if csc == "true" {
		useCSC = true
	} else if csc == "false" {
		useCSC = false
	} else {
		slog.Warn("not found CSC")
		useCSC = false
	}

	cscTTL := os.Getenv("CSC_TTL")
	if cscTTL == "" {
		cscTTL = "60"
		slog.Warn("not found CSC_TTL")
	}
	intCSCTTL, err := strconv.Atoi(cscTTL)
	if err != nil {
		return nil, err
	}

	return &CacheConfig{
		Addr:     addr,
		CacheTTL: time.Duration(intCacheTTL) * time.Second,
		UseCSC:   useCSC,
		CSCTTL:   time.Duration(intCSCTTL) * time.Second,
	}, nil
}
