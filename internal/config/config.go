package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	// Database
	DatabaseURL string

	// RabbitMQ
	RabbitMQURL  string
	QueueName    string
	RetryQueue   string
	DLQName      string
	ExchangeName string

	// Server
	ServerPort string

	// Worker
	WorkerCount   int
	PrefetchCount int
	MaxRetries    int
}

// Load loads configuration from environment variables
func Load() (*Config, error) {
	// Load .env file if it exists (optional in production)
	_ = godotenv.Load()

	cfg := &Config{
		DatabaseURL:   getEnv("DATABASE_URL", "postgres://taskflow:taskflow123@localhost:5432/taskflow?sslmode=disable"),
		RabbitMQURL:   getEnv("RABBITMQ_URL", "amqp://taskflow:taskflow123@localhost:5672/"),
		QueueName:     getEnv("QUEUE_NAME", "taskflow.tasks"),
		RetryQueue:    getEnv("RETRY_QUEUE", "taskflow.retry"),
		DLQName:       getEnv("DLQ_NAME", "taskflow.dlq"),
		ExchangeName:  getEnv("EXCHANGE_NAME", "taskflow"),
		ServerPort:    getEnv("SERVER_PORT", "8080"),
		WorkerCount:   getEnvAsInt("WORKER_COUNT", 5),
		PrefetchCount: getEnvAsInt("PREFETCH_COUNT", 1),
		MaxRetries:    getEnvAsInt("MAX_RETRIES", 3),
	}

	return cfg, cfg.Validate()
}

// Validate validates the configuration
func (c *Config) Validate() error {
	if c.DatabaseURL == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}
	if c.RabbitMQURL == "" {
		return fmt.Errorf("RABBITMQ_URL is required")
	}
	return nil
}

// getEnv gets environment variable with default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvAsInt gets environment variable as int with default value
func getEnvAsInt(key string, defaultValue int) int {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}
	var value int
	if _, err := fmt.Sscanf(valueStr, "%d", &value); err != nil {
		return defaultValue
	}
	return value
}
