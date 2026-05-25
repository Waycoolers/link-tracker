package config

import (
	"log/slog"
	"os"
	"strings"

	"github.com/joho/godotenv"
	ftconfig "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/fault_tolerance/config"
	"gopkg.in/yaml.v3"
)

type YAMLConfig struct {
	AIAgent AIAgentConfig `yaml:"ai-agent"`
}

type AIAgentConfig struct {
	Filtering      FilteringConfig      `yaml:"filtering"`
	Summarization  SummarizationConfig  `yaml:"summarization"`
	Prioritization PrioritizationConfig `yaml:"prioritization"`
	Grouping       GroupingConfig       `yaml:"grouping"`
}

type FilteringConfig struct {
	StopWords       []string `yaml:"stop-words"`
	ExcludedAuthors []string `yaml:"excluded-authors"`
	MinLength       int      `yaml:"min-length"`
}

type SummarizationConfig struct {
	Threshold int `yaml:"threshold"`
}

type PrioritizationConfig struct {
	HighKeywords []string `yaml:"high-keywords"`
	LowKeywords  []string `yaml:"low-keywords"`
}

type GroupingConfig struct {
	WindowMs int `yaml:"window-ms"`
}

type Config struct {
	LogLevel       string
	Brokers        []string
	RawTopic       string
	ProcessedTopic string
	ConsumerGroup  string
	AIToken        string

	StopWords              []string
	ExcludedAuthors        []string
	MinLength              int
	SummarizationThreshold int
	HighKeywords           []string
	LowKeywords            []string
	WindowMs               int

	FaultTolerance *ftconfig.Config
}

const defaultYamlPath = "internal/agent/config/config.yaml"

func Load() (*Config, error) {
	_ = godotenv.Load()

	yamlPath := os.Getenv("CONFIG_PATH")
	if yamlPath == "" {
		yamlPath = defaultYamlPath
	}

	yamlFile, err := os.ReadFile(yamlPath)
	if err != nil {
		slog.Error("Failed to read yaml config file", "error", err, "path", yamlPath)
		return nil, err
	}

	var parsedYaml YAMLConfig
	err = yaml.Unmarshal(yamlFile, &parsedYaml)
	if err != nil {
		slog.Error("Failed to unmarshal yaml", "error", err)
		return nil, err
	}

	logLevel := os.Getenv("LOG_LEVEL")
	if logLevel == "" {
		slog.Warn("not found LOG_LEVEL")
	}

	brokersEnv := os.Getenv("KAFKA_BROKERS")
	if brokersEnv == "" {
		brokersEnv = "localhost:9092"
		slog.Warn("not found KAFKA_BROKERS")
	}
	brokers := strings.Split(brokersEnv, ",")
	for i, b := range brokers {
		brokers[i] = strings.TrimSpace(b)
	}

	rawTopic := os.Getenv("KAFKA_TOPIC")
	if rawTopic == "" {
		rawTopic = "link.raw-updates"
		slog.Warn("not found KAFKA_TOPIC")
	}

	processedTopic := os.Getenv("KAFKA_PROCESSED_TOPIC")
	if processedTopic == "" {
		processedTopic = "link.processed-updates"
		slog.Warn("not found KAFKA_PROCESSED_TOPIC")
	}

	consumerGroup := os.Getenv("CONSUMER_GROUP")
	if consumerGroup == "" {
		consumerGroup = "ai-consumer-group"
		slog.Warn("not found CONSUMER_GROUP")
	}

	aiToken := os.Getenv("AI_TOKEN")
	if aiToken == "" {
		aiToken = "ai-token"
		slog.Warn("not found AI_TOKEN")
	}

	ft, err := ftconfig.Load()
	if err != nil {
		slog.Error("failed to load fault tolerance config")
		return nil, err
	}

	return &Config{
		LogLevel:               logLevel,
		Brokers:                brokers,
		RawTopic:               rawTopic,
		ProcessedTopic:         processedTopic,
		ConsumerGroup:          consumerGroup,
		AIToken:                aiToken,
		StopWords:              parsedYaml.AIAgent.Filtering.StopWords,
		ExcludedAuthors:        parsedYaml.AIAgent.Filtering.ExcludedAuthors,
		MinLength:              parsedYaml.AIAgent.Filtering.MinLength,
		SummarizationThreshold: parsedYaml.AIAgent.Summarization.Threshold,
		HighKeywords:           parsedYaml.AIAgent.Prioritization.HighKeywords,
		LowKeywords:            parsedYaml.AIAgent.Prioritization.LowKeywords,
		WindowMs:               parsedYaml.AIAgent.Grouping.WindowMs,
		FaultTolerance:         ft,
	}, nil
}
