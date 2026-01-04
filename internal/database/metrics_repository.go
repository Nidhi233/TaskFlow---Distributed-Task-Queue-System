package database

import (
	"time"

	"github.com/Nidhi233/taskflow/internal/models"
	"gorm.io/gorm"
)

// MetricsRepository handles database operations for metrics
type MetricsRepository struct {
	db *gorm.DB
}

// NewMetricsRepository creates a new metrics repository
func NewMetricsRepository(db *gorm.DB) *MetricsRepository {
	return &MetricsRepository{db: db}
}

// RecordEvent records a metric event
func (r *MetricsRepository) RecordEvent(event *models.MetricEntry) error {
	return r.db.Create(event).Error
}

// GetMetricsSummary calculates metrics from database
func (r *MetricsRepository) GetMetricsSummary(since time.Time) (map[string]interface{}, error) {
	summary := make(map[string]interface{})

	// Count events by type
	var counts []struct {
		EventType string
		Count     int64
	}

	err := r.db.Model(&models.MetricEntry{}).
		Where("created_at >= ?", since).
		Select("event_type, COUNT(*) as count").
		Group("event_type").
		Scan(&counts).Error

	if err != nil {
		return nil, err
	}

	// Initialize counts
	var processed, succeeded, failed, retried, dlq int64

	for _, c := range counts {
		switch c.EventType {
		case models.EventProcessed:
			processed = c.Count
		case models.EventSuccess:
			succeeded = c.Count
		case models.EventFailed:
			failed = c.Count
		case models.EventRetry:
			retried = c.Count
		case models.EventDLQ:
			dlq = c.Count
		}
	}

	// Calculate rates
	var successRate, failureRate float64
	if processed > 0 {
		successRate = float64(succeeded) / float64(processed) * 100
		failureRate = float64(failed) / float64(processed) * 100
	}

	// Calculate throughput
	duration := time.Since(since).Minutes()
	var tasksPerMinute float64
	if duration > 0 {
		tasksPerMinute = float64(processed) / duration
	}

	// Get processing times
	var processingTimes []int64
	err = r.db.Model(&models.MetricEntry{}).
		Where("created_at >= ? AND processing_time_ms > 0", since).
		Pluck("processing_time_ms", &processingTimes).Error

	if err != nil {
		return nil, err
	}

	// Calculate percentiles
	avgTime, p50, p95, p99 := calculatePercentiles(processingTimes)

	// Count active workers
	activeWorkers, _ := r.CountActiveWorkers()

	summary["tasks_processed"] = processed
	summary["tasks_succeeded"] = succeeded
	summary["tasks_failed"] = failed
	summary["tasks_retried"] = retried
	summary["tasks_dlq"] = dlq
	summary["success_rate"] = successRate
	summary["failure_rate"] = failureRate
	summary["tasks_per_minute"] = tasksPerMinute
	summary["avg_processing_time_ms"] = avgTime
	summary["p50_processing_time_ms"] = p50
	summary["p95_processing_time_ms"] = p95
	summary["p99_processing_time_ms"] = p99
	summary["active_workers"] = activeWorkers
	summary["uptime_seconds"] = int64(duration * 60)

	return summary, nil
}

// RegisterWorker registers a worker as active
func (r *MetricsRepository) RegisterWorker(workerID string) error {
	now := time.Now()

	// Try to update existing worker first
	result := r.db.Model(&models.WorkerStatus{}).
		Where("worker_id = ?", workerID).
		Updates(map[string]interface{}{
			"status":         models.WorkerStatusActive,
			"last_heartbeat": now,
			"started_at":     now,
			"stopped_at":     nil,
		})

	// If no rows updated, create new worker
	if result.RowsAffected == 0 {
		worker := &models.WorkerStatus{
			WorkerID:      workerID,
			Status:        models.WorkerStatusActive,
			LastHeartbeat: now,
			StartedAt:     now,
		}
		return r.db.Create(worker).Error
	}

	return result.Error
}

// UpdateHeartbeat updates worker heartbeat
func (r *MetricsRepository) UpdateHeartbeat(workerID string) error {
	return r.db.Model(&models.WorkerStatus{}).
		Where("worker_id = ?", workerID).
		Update("last_heartbeat", time.Now()).Error
}

// StopWorker marks a worker as stopped
func (r *MetricsRepository) StopWorker(workerID string) error {
	now := time.Now()
	return r.db.Model(&models.WorkerStatus{}).
		Where("worker_id = ?", workerID).
		Updates(map[string]interface{}{
			"status":     models.WorkerStatusStopped,
			"stopped_at": &now,
		}).Error
}

// CountActiveWorkers counts workers active in last 60 seconds
func (r *MetricsRepository) CountActiveWorkers() (int64, error) {
	var count int64
	cutoff := time.Now().Add(-60 * time.Second)

	err := r.db.Model(&models.WorkerStatus{}).
		Where("status = ? AND last_heartbeat >= ?", models.WorkerStatusActive, cutoff).
		Count(&count).Error

	return count, err
}

// CleanupOldMetrics deletes metrics older than retention period
func (r *MetricsRepository) CleanupOldMetrics(retention time.Duration) error {
	cutoff := time.Now().Add(-retention)
	return r.db.Where("created_at < ?", cutoff).Delete(&models.MetricEntry{}).Error
}

func calculatePercentiles(times []int64) (avg, p50, p95, p99 float64) {
	if len(times) == 0 {
		return 0, 0, 0, 0
	}

	// Calculate average
	var sum int64
	for _, t := range times {
		sum += t
	}
	avg = float64(sum) / float64(len(times))

	// Sort for percentiles
	sorted := make([]int64, len(times))
	copy(sorted, times)

	// Simple bubble sort (good enough for this use case)
	for i := 0; i < len(sorted); i++ {
		for j := i + 1; j < len(sorted); j++ {
			if sorted[i] > sorted[j] {
				sorted[i], sorted[j] = sorted[j], sorted[i]
			}
		}
	}

	// Calculate percentiles
	p50 = float64(sorted[int(float64(len(sorted))*0.50)])
	p95Index := int(float64(len(sorted)) * 0.95)
	if p95Index >= len(sorted) {
		p95Index = len(sorted) - 1
	}
	p95 = float64(sorted[p95Index])

	p99Index := int(float64(len(sorted)) * 0.99)
	if p99Index >= len(sorted) {
		p99Index = len(sorted) - 1
	}
	p99 = float64(sorted[p99Index])

	return
}
