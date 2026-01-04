package retry

import (
	"math"
	"time"
)

// Strategy defines retry backoff strategy
type Strategy string

const (
	StrategyFixed       Strategy = "fixed"
	StrategyLinear      Strategy = "linear"
	StrategyExponential Strategy = "exponential"
)

// Config holds retry configuration
type Config struct {
	Strategy     Strategy
	InitialDelay time.Duration
	MaxDelay     time.Duration
	Multiplier   float64
	MaxRetries   int
	Jitter       bool
}

// DefaultConfig returns default retry configuration
func DefaultConfig() *Config {
	return &Config{
		Strategy:     StrategyExponential,
		InitialDelay: 5 * time.Second,
		MaxDelay:     5 * time.Minute,
		Multiplier:   2.0,
		MaxRetries:   5,
		Jitter:       true,
	}
}

// Calculator calculates retry delays
type Calculator struct {
	config *Config
}

// NewCalculator creates a new retry calculator
func NewCalculator(config *Config) *Calculator {
	if config == nil {
		config = DefaultConfig()
	}
	return &Calculator{config: config}
}

// CalculateDelay calculates delay for a given retry attempt
func (c *Calculator) CalculateDelay(attempt int) time.Duration {
	if attempt <= 0 {
		return 0
	}

	var delay time.Duration

	switch c.config.Strategy {
	case StrategyFixed:
		delay = c.config.InitialDelay

	case StrategyLinear:
		delay = c.config.InitialDelay * time.Duration(attempt)

	case StrategyExponential:
		// Formula: InitialDelay * (Multiplier ^ (attempt - 1))
		multiplier := math.Pow(c.config.Multiplier, float64(attempt-1))
		delay = time.Duration(float64(c.config.InitialDelay) * multiplier)

	default:
		delay = c.config.InitialDelay
	}

	// Apply maximum delay cap
	if delay > c.config.MaxDelay {
		delay = c.config.MaxDelay
	}

	// Add jitter to prevent thundering herd
	if c.config.Jitter {
		delay = addJitter(delay)
	}

	return delay
}

// ShouldRetry checks if task should be retried
func (c *Calculator) ShouldRetry(attempt int) bool {
	return attempt < c.config.MaxRetries
}

// GetMaxRetries returns maximum retry attempts
func (c *Calculator) GetMaxRetries() int {
	return c.config.MaxRetries
}

// addJitter adds random jitter (±10%) to delay
func addJitter(delay time.Duration) time.Duration {
	jitter := float64(delay) * 0.1 // 10% jitter
	randomJitter := (2*float64(time.Now().UnixNano()%100)/100.0 - 1.0) * jitter
	return time.Duration(float64(delay) + randomJitter)
}

// GetDelayMilliseconds returns delay in milliseconds for RabbitMQ TTL
func (c *Calculator) GetDelayMilliseconds(attempt int) int64 {
	delay := c.CalculateDelay(attempt)
	return int64(delay / time.Millisecond)
}

// Example delays for different strategies:
//
// Fixed (5s base):
//   Attempt 1: 5s
//   Attempt 2: 5s
//   Attempt 3: 5s
//
// Linear (5s base):
//   Attempt 1: 5s
//   Attempt 2: 10s
//   Attempt 3: 15s
//
// Exponential (5s base, 2x multiplier):
//   Attempt 1: 5s
//   Attempt 2: 10s
//   Attempt 3: 20s
//   Attempt 4: 40s
//   Attempt 5: 80s (capped at MaxDelay)
