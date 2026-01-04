package retry

import (
	"testing"
	"time"
)

func TestCalculator_CalculateDelay(t *testing.T) {
	tests := []struct {
		name    string
		config  *Config
		attempt int
		wantMin time.Duration
		wantMax time.Duration
	}{
		{
			name: "exponential backoff first attempt",
			config: &Config{
				Strategy:     StrategyExponential,
				InitialDelay: 5 * time.Second,
				MaxDelay:     5 * time.Minute,
				Multiplier:   2.0,
				Jitter:       false,
			},
			attempt: 1,
			wantMin: 5 * time.Second,
			wantMax: 5 * time.Second,
		},
		{
			name: "exponential backoff second attempt",
			config: &Config{
				Strategy:     StrategyExponential,
				InitialDelay: 5 * time.Second,
				MaxDelay:     5 * time.Minute,
				Multiplier:   2.0,
				Jitter:       false,
			},
			attempt: 2,
			wantMin: 10 * time.Second,
			wantMax: 10 * time.Second,
		},
		{
			name: "exponential backoff third attempt",
			config: &Config{
				Strategy:     StrategyExponential,
				InitialDelay: 5 * time.Second,
				MaxDelay:     5 * time.Minute,
				Multiplier:   2.0,
				Jitter:       false,
			},
			attempt: 3,
			wantMin: 20 * time.Second,
			wantMax: 20 * time.Second,
		},
		{
			name: "max delay cap",
			config: &Config{
				Strategy:     StrategyExponential,
				InitialDelay: 5 * time.Second,
				MaxDelay:     30 * time.Second,
				Multiplier:   2.0,
				Jitter:       false,
			},
			attempt: 10,
			wantMin: 30 * time.Second,
			wantMax: 30 * time.Second,
		},
		{
			name: "linear backoff",
			config: &Config{
				Strategy:     StrategyLinear,
				InitialDelay: 10 * time.Second,
				MaxDelay:     5 * time.Minute,
				Jitter:       false,
			},
			attempt: 3,
			wantMin: 30 * time.Second,
			wantMax: 30 * time.Second,
		},
		{
			name: "fixed delay",
			config: &Config{
				Strategy:     StrategyFixed,
				InitialDelay: 15 * time.Second,
				MaxDelay:     5 * time.Minute,
				Jitter:       false,
			},
			attempt: 5,
			wantMin: 15 * time.Second,
			wantMax: 15 * time.Second,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calc := NewCalculator(tt.config)
			got := calc.CalculateDelay(tt.attempt)

			if got < tt.wantMin || got > tt.wantMax {
				t.Errorf("CalculateDelay() = %v, want between %v and %v", got, tt.wantMin, tt.wantMax)
			}
		})
	}
}

func TestCalculator_CalculateDelayWithJitter(t *testing.T) {
	config := &Config{
		Strategy:     StrategyExponential,
		InitialDelay: 10 * time.Second,
		MaxDelay:     5 * time.Minute,
		Multiplier:   2.0,
		Jitter:       true,
	}

	calc := NewCalculator(config)

	// Run multiple times to test jitter variance
	delays := make([]time.Duration, 10)
	for i := 0; i < 10; i++ {
		delays[i] = calc.CalculateDelay(1)
	}

	// Check that delays are within expected range (10s ± 10%)
	minExpected := 9 * time.Second
	maxExpected := 11 * time.Second

	for i, delay := range delays {
		if delay < minExpected || delay > maxExpected {
			t.Errorf("Delay %d = %v, expected between %v and %v", i, delay, minExpected, maxExpected)
		}
	}
}

func TestCalculator_ShouldRetry(t *testing.T) {
	config := &Config{
		MaxRetries: 3,
	}

	calc := NewCalculator(config)

	tests := []struct {
		attempt int
		want    bool
	}{
		{attempt: 0, want: true},
		{attempt: 1, want: true},
		{attempt: 2, want: true},
		{attempt: 3, want: false},
		{attempt: 4, want: false},
	}

	for _, tt := range tests {
		got := calc.ShouldRetry(tt.attempt)
		if got != tt.want {
			t.Errorf("ShouldRetry(%d) = %v, want %v", tt.attempt, got, tt.want)
		}
	}
}

func TestCalculator_GetMaxRetries(t *testing.T) {
	config := &Config{
		MaxRetries: 5,
	}

	calc := NewCalculator(config)

	if got := calc.GetMaxRetries(); got != 5 {
		t.Errorf("GetMaxRetries() = %d, want 5", got)
	}
}

func TestCalculator_GetDelayMilliseconds(t *testing.T) {
	config := &Config{
		Strategy:     StrategyExponential,
		InitialDelay: 5 * time.Second,
		MaxDelay:     5 * time.Minute,
		Multiplier:   2.0,
		Jitter:       false,
	}

	calc := NewCalculator(config)

	tests := []struct {
		attempt int
		want    int64
	}{
		{attempt: 1, want: 5000},
		{attempt: 2, want: 10000},
		{attempt: 3, want: 20000},
	}

	for _, tt := range tests {
		got := calc.GetDelayMilliseconds(tt.attempt)
		if got != tt.want {
			t.Errorf("GetDelayMilliseconds(%d) = %d, want %d", tt.attempt, got, tt.want)
		}
	}
}

func TestDefaultConfig(t *testing.T) {
	config := DefaultConfig()

	if config.Strategy != StrategyExponential {
		t.Errorf("Expected strategy %v, got %v", StrategyExponential, config.Strategy)
	}

	if config.InitialDelay != 5*time.Second {
		t.Errorf("Expected initial delay 5s, got %v", config.InitialDelay)
	}

	if config.Multiplier != 2.0 {
		t.Errorf("Expected multiplier 2.0, got %f", config.Multiplier)
	}

	if config.MaxRetries != 5 {
		t.Errorf("Expected max retries 5, got %d", config.MaxRetries)
	}

	if !config.Jitter {
		t.Error("Expected jitter to be enabled")
	}
}
