package models

import (
	"time"

	"gorm.io/gorm"
)

// MetricEntry represents a single metric event
type MetricEntry struct {
	ID               uint           `gorm:"primaryKey" json:"id"`
	EventType        string         `gorm:"not null;index" json:"event_type"` // PROCESSED, SUCCESS, FAILED, RETRY, DLQ
	TaskID           uint           `gorm:"index" json:"task_id"`
	ProcessingTimeMs int64          `json:"processing_time_ms"`
	WorkerID         string         `gorm:"index" json:"worker_id"`
	CreatedAt        time.Time      `json:"created_at"`
	DeletedAt        gorm.DeletedAt `gorm:"index" json:"-"`
}

// MetricEvent types
const (
	EventProcessed = "PROCESSED"
	EventSuccess   = "SUCCESS"
	EventFailed    = "FAILED"
	EventRetry     = "RETRY"
	EventDLQ       = "DLQ"
)

// WorkerStatus tracks active workers
type WorkerStatus struct {
	ID            uint       `gorm:"primaryKey" json:"id"`
	WorkerID      string     `gorm:"uniqueIndex;not null" json:"worker_id"`
	Status        string     `gorm:"not null" json:"status"` // ACTIVE, STOPPED
	LastHeartbeat time.Time  `gorm:"index" json:"last_heartbeat"`
	StartedAt     time.Time  `json:"started_at"`
	StoppedAt     *time.Time `json:"stopped_at,omitempty"`
}

// Worker status constants
const (
	WorkerStatusActive  = "ACTIVE"
	WorkerStatusStopped = "STOPPED"
)
