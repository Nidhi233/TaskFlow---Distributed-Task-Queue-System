package models

import (
	"encoding/json"
	"time"

	"gorm.io/gorm"
)

// Task status constants
const (
	StatusPending    = "PENDING"
	StatusScheduled  = "SCHEDULED"
	StatusProcessing = "PROCESSING"
	StatusSuccess    = "SUCCESS"
	StatusFailed     = "FAILED"
	StatusRetrying   = "RETRYING"
	StatusDLQ        = "DEAD_LETTER"
)

// Task types
const (
	TaskTypeEmail   = "send-email"
	TaskTypeImage   = "process-image"
	TaskTypeWebhook = "webhook-call"
	TaskTypeReport  = "generate-report"
)

// Task represents a job to be processed
type Task struct {
	ID             uint            `gorm:"primaryKey" json:"id"`
	IdempotencyKey *string         `gorm:"uniqueIndex;size:255" json:"idempotency_key,omitempty"`
	Type           string          `gorm:"not null;index" json:"type"`
	Payload        json.RawMessage `gorm:"type:jsonb" json:"payload"`
	Status         string          `gorm:"not null;index;default:'PENDING'" json:"status"`
	Priority       int             `gorm:"default:5;index" json:"priority"`
	RetryCount     int             `gorm:"default:0" json:"retry_count"`
	MaxRetries     int             `gorm:"default:5" json:"max_retries"`
	Error          string          `gorm:"type:text" json:"error,omitempty"`
	LastError      string          `gorm:"type:text" json:"last_error,omitempty"`
	NextRetryAt    *time.Time      `json:"next_retry_at,omitempty"`
	ScheduledFor   *time.Time      `gorm:"index" json:"scheduled_for,omitempty"`
	CronExpression string          `gorm:"size:100" json:"cron_expression,omitempty"`
	ParentTaskID   *uint           `gorm:"index" json:"parent_task_id,omitempty"`
	ProcessedAt    *time.Time      `json:"processed_at,omitempty"`
	StartedAt      *time.Time      `json:"started_at,omitempty"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
	DeletedAt      gorm.DeletedAt  `gorm:"index" json:"-"`
}

// CreateTaskRequest represents the API request to create a task
type CreateTaskRequest struct {
	Type           string          `json:"type" binding:"required"`
	Payload        json.RawMessage `json:"payload" binding:"required"`
	Priority       *int            `json:"priority"`
	IdempotencyKey string          `json:"idempotency_key"`
	ScheduledFor   *time.Time      `json:"scheduled_for,omitempty"`
	CronExpression string          `json:"cron_expression,omitempty"`
}

// TaskResponse represents the API response
type TaskResponse struct {
	ID             uint            `json:"id"`
	IdempotencyKey string          `json:"idempotency_key"`
	Type           string          `json:"type"`
	Payload        json.RawMessage `json:"payload"`
	Status         string          `json:"status"`
	Priority       int             `json:"priority"`
	RetryCount     int             `json:"retry_count"`
	MaxRetries     int             `json:"max_retries"`
	Error          string          `json:"error,omitempty"`
	LastError      string          `json:"last_error,omitempty"`
	NextRetryAt    *time.Time      `json:"next_retry_at,omitempty"`
	ScheduledFor   *time.Time      `json:"scheduled_for,omitempty"`
	CronExpression string          `json:"cron_expression,omitempty"`
	ProcessedAt    *time.Time      `json:"processed_at,omitempty"`
	StartedAt      *time.Time      `json:"started_at,omitempty"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
}

// ToResponse converts Task to TaskResponse
func (t *Task) ToResponse() TaskResponse {
	var idempotencyKey string
	if t.IdempotencyKey != nil {
		idempotencyKey = *t.IdempotencyKey
	}
	
	return TaskResponse{
		ID:             t.ID,
		IdempotencyKey: idempotencyKey,
		Type:           t.Type,
		Payload:        t.Payload,
		Status:         t.Status,
		Priority:       t.Priority,
		RetryCount:     t.RetryCount,
		MaxRetries:     t.MaxRetries,
		Error:          t.Error,
		LastError:      t.LastError,
		NextRetryAt:    t.NextRetryAt,
		ScheduledFor:   t.ScheduledFor,
		CronExpression: t.CronExpression,
		ProcessedAt:    t.ProcessedAt,
		StartedAt:      t.StartedAt,
		CreatedAt:      t.CreatedAt,
		UpdatedAt:      t.UpdatedAt,
	}
}

// IncrementRetry increments the retry count
func (t *Task) IncrementRetry() {
	t.RetryCount++
}

// ShouldRetry checks if task should be retried
func (t *Task) ShouldRetry() bool {
	return t.RetryCount < t.MaxRetries
}

// MarkAsProcessing updates task status to processing
func (t *Task) MarkAsProcessing() {
	t.Status = StatusProcessing
	now := time.Now()
	t.StartedAt = &now
}

// MarkAsSuccess updates task status to success
func (t *Task) MarkAsSuccess() {
	t.Status = StatusSuccess
	now := time.Now()
	t.ProcessedAt = &now
}

// MarkAsFailed updates task status to failed
func (t *Task) MarkAsFailed(err string, nextRetryAt *time.Time) {
	t.LastError = err
	if t.Error == "" {
		t.Error = err
	}

	if t.ShouldRetry() {
		t.Status = StatusRetrying
		t.NextRetryAt = nextRetryAt
	} else {
		t.Status = StatusDLQ
	}
	t.IncrementRetry()
}

// IsScheduled checks if task is scheduled for future
func (t *Task) IsScheduled() bool {
	return t.ScheduledFor != nil && t.ScheduledFor.After(time.Now())
}

// IsRecurring checks if task is a recurring task
func (t *Task) IsRecurring() bool {
	return t.CronExpression != ""
}

// EmailPayload represents email task payload
type EmailPayload struct {
	To      string `json:"to"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

// ImagePayload represents image processing task payload
type ImagePayload struct {
	URL    string `json:"url"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

// WebhookPayload represents webhook task payload
type WebhookPayload struct {
	URL     string            `json:"url"`
	Method  string            `json:"method"`
	Headers map[string]string `json:"headers"`
	Body    interface{}       `json:"body"`
}

// ReportPayload represents report generation task payload
type ReportPayload struct {
	Type   string                 `json:"type"`
	Data   map[string]interface{} `json:"data"`
	Format string                 `json:"format"`
}
