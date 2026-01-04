package metrics

import (
	"sync"
	"time"
)

// Metrics tracks system performance metrics
type Metrics struct {
	mu sync.RWMutex

	// Counters
	TasksProcessed int64
	TasksSucceeded int64
	TasksFailed    int64
	TasksRetried   int64
	TasksDLQ       int64

	// Gauges
	ActiveWorkers int
	QueueDepth    int

	// Timing
	ProcessingTimes []time.Duration
	StartTime       time.Time
}

// Global metrics instance
var global = &Metrics{
	StartTime: time.Now(),
}

// GetGlobal returns global metrics instance
func GetGlobal() *Metrics {
	return global
}

// IncrementProcessed increments tasks processed counter
func (m *Metrics) IncrementProcessed() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.TasksProcessed++
}

// IncrementSucceeded increments succeeded tasks counter
func (m *Metrics) IncrementSucceeded() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.TasksSucceeded++
}

// IncrementFailed increments failed tasks counter
func (m *Metrics) IncrementFailed() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.TasksFailed++
}

// IncrementRetried increments retried tasks counter
func (m *Metrics) IncrementRetried() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.TasksRetried++
}

// IncrementDLQ increments DLQ counter
func (m *Metrics) IncrementDLQ() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.TasksDLQ++
}

// RecordProcessingTime records task processing duration
func (m *Metrics) RecordProcessingTime(duration time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ProcessingTimes = append(m.ProcessingTimes, duration)

	// Keep only last 1000 measurements
	if len(m.ProcessingTimes) > 1000 {
		m.ProcessingTimes = m.ProcessingTimes[len(m.ProcessingTimes)-1000:]
	}
}

// SetActiveWorkers sets active workers gauge
func (m *Metrics) SetActiveWorkers(count int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ActiveWorkers = count
}

// SetQueueDepth sets queue depth gauge
func (m *Metrics) SetQueueDepth(depth int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.QueueDepth = depth
}

// Summary represents metrics summary
type Summary struct {
	// Counters
	TasksProcessed int64 `json:"tasks_processed"`
	TasksSucceeded int64 `json:"tasks_succeeded"`
	TasksFailed    int64 `json:"tasks_failed"`
	TasksRetried   int64 `json:"tasks_retried"`
	TasksDLQ       int64 `json:"tasks_dlq"`

	// Rates
	SuccessRate    float64 `json:"success_rate"`
	FailureRate    float64 `json:"failure_rate"`
	TasksPerMinute float64 `json:"tasks_per_minute"`

	// Timing
	AvgProcessingTimeMs float64 `json:"avg_processing_time_ms"`
	P50ProcessingTimeMs float64 `json:"p50_processing_time_ms"`
	P95ProcessingTimeMs float64 `json:"p95_processing_time_ms"`
	P99ProcessingTimeMs float64 `json:"p99_processing_time_ms"`

	// System
	ActiveWorkers int   `json:"active_workers"`
	QueueDepth    int   `json:"queue_depth"`
	UptimeSeconds int64 `json:"uptime_seconds"`
}

// GetSummary returns metrics summary
func (m *Metrics) GetSummary() Summary {
	m.mu.RLock()
	defer m.mu.RUnlock()

	summary := Summary{
		TasksProcessed: m.TasksProcessed,
		TasksSucceeded: m.TasksSucceeded,
		TasksFailed:    m.TasksFailed,
		TasksRetried:   m.TasksRetried,
		TasksDLQ:       m.TasksDLQ,
		ActiveWorkers:  m.ActiveWorkers,
		QueueDepth:     m.QueueDepth,
		UptimeSeconds:  int64(time.Since(m.StartTime).Seconds()),
	}

	// Calculate rates
	if m.TasksProcessed > 0 {
		summary.SuccessRate = float64(m.TasksSucceeded) / float64(m.TasksProcessed) * 100
		summary.FailureRate = float64(m.TasksFailed) / float64(m.TasksProcessed) * 100
	}

	// Calculate tasks per minute
	uptimeMinutes := time.Since(m.StartTime).Minutes()
	if uptimeMinutes > 0 {
		summary.TasksPerMinute = float64(m.TasksProcessed) / uptimeMinutes
	}

	// Calculate processing time percentiles
	if len(m.ProcessingTimes) > 0 {
		summary.AvgProcessingTimeMs = calculateAverage(m.ProcessingTimes)
		summary.P50ProcessingTimeMs = calculatePercentile(m.ProcessingTimes, 0.50)
		summary.P95ProcessingTimeMs = calculatePercentile(m.ProcessingTimes, 0.95)
		summary.P99ProcessingTimeMs = calculatePercentile(m.ProcessingTimes, 0.99)
	}

	return summary
}

// Reset resets all metrics
func (m *Metrics) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.TasksProcessed = 0
	m.TasksSucceeded = 0
	m.TasksFailed = 0
	m.TasksRetried = 0
	m.TasksDLQ = 0
	m.ProcessingTimes = nil
	m.StartTime = time.Now()
}

// Helper functions

func calculateAverage(times []time.Duration) float64 {
	if len(times) == 0 {
		return 0
	}
	var sum time.Duration
	for _, t := range times {
		sum += t
	}
	return float64(sum/time.Duration(len(times))) / float64(time.Millisecond)
}

func calculatePercentile(times []time.Duration, percentile float64) float64 {
	if len(times) == 0 {
		return 0
	}

	// Copy and sort
	sorted := make([]time.Duration, len(times))
	copy(sorted, times)

	// Simple bubble sort (good enough for 1000 items)
	for i := 0; i < len(sorted); i++ {
		for j := i + 1; j < len(sorted); j++ {
			if sorted[i] > sorted[j] {
				sorted[i], sorted[j] = sorted[j], sorted[i]
			}
		}
	}

	index := int(float64(len(sorted)) * percentile)
	if index >= len(sorted) {
		index = len(sorted) - 1
	}

	return float64(sorted[index]) / float64(time.Millisecond)
}
