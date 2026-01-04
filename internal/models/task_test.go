package models

import (
	"testing"
	"time"
)

func TestTask_IncrementRetry(t *testing.T) {
	task := &Task{
		RetryCount: 0,
	}

	task.IncrementRetry()

	if task.RetryCount != 1 {
		t.Errorf("Expected retry count 1, got %d", task.RetryCount)
	}
}

func TestTask_ShouldRetry(t *testing.T) {
	tests := []struct {
		name       string
		retryCount int
		maxRetries int
		want       bool
	}{
		{
			name:       "should retry when under limit",
			retryCount: 2,
			maxRetries: 5,
			want:       true,
		},
		{
			name:       "should not retry when at limit",
			retryCount: 5,
			maxRetries: 5,
			want:       false,
		},
		{
			name:       "should not retry when over limit",
			retryCount: 6,
			maxRetries: 5,
			want:       false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			task := &Task{
				RetryCount: tt.retryCount,
				MaxRetries: tt.maxRetries,
			}

			if got := task.ShouldRetry(); got != tt.want {
				t.Errorf("ShouldRetry() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestTask_MarkAsProcessing(t *testing.T) {
	task := &Task{
		Status: StatusPending,
	}

	task.MarkAsProcessing()

	if task.Status != StatusProcessing {
		t.Errorf("Expected status PROCESSING, got %s", task.Status)
	}

	if task.StartedAt == nil {
		t.Error("Expected StartedAt to be set")
	}
}

func TestTask_MarkAsSuccess(t *testing.T) {
	task := &Task{
		Status: StatusProcessing,
	}

	task.MarkAsSuccess()

	if task.Status != StatusSuccess {
		t.Errorf("Expected status SUCCESS, got %s", task.Status)
	}

	if task.ProcessedAt == nil {
		t.Error("Expected ProcessedAt to be set")
	}
}

func TestTask_MarkAsFailed(t *testing.T) {
	tests := []struct {
		name           string
		retryCount     int
		maxRetries     int
		expectedStatus string
	}{
		{
			name:           "should mark as retrying when retries available",
			retryCount:     2,
			maxRetries:     5,
			expectedStatus: StatusRetrying,
		},
		{
			name:           "should mark as DLQ when max retries reached",
			retryCount:     5,
			maxRetries:     5,
			expectedStatus: StatusDLQ,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			task := &Task{
				RetryCount: tt.retryCount,
				MaxRetries: tt.maxRetries,
			}

			nextRetry := time.Now().Add(5 * time.Second)
			task.MarkAsFailed("test error", &nextRetry)

			if task.Status != tt.expectedStatus {
				t.Errorf("Expected status %s, got %s", tt.expectedStatus, task.Status)
			}

			if task.LastError != "test error" {
				t.Errorf("Expected LastError 'test error', got %s", task.LastError)
			}

			if task.RetryCount != tt.retryCount+1 {
				t.Errorf("Expected retry count %d, got %d", tt.retryCount+1, task.RetryCount)
			}
		})
	}
}

func TestTask_ToResponse(t *testing.T) {
	now := time.Now()
	task := &Task{
		ID:             1,
		IdempotencyKey: "test-key",
		Type:           TaskTypeEmail,
		Status:         StatusSuccess,
		Priority:       8,
		RetryCount:     2,
		MaxRetries:     5,
		Error:          "some error",
		ProcessedAt:    &now,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	response := task.ToResponse()

	if response.ID != task.ID {
		t.Errorf("Expected ID %d, got %d", task.ID, response.ID)
	}

	if response.IdempotencyKey != task.IdempotencyKey {
		t.Errorf("Expected IdempotencyKey %s, got %s", task.IdempotencyKey, response.IdempotencyKey)
	}

	if response.Status != task.Status {
		t.Errorf("Expected Status %s, got %s", task.Status, response.Status)
	}

	if response.Priority != task.Priority {
		t.Errorf("Expected Priority %d, got %d", task.Priority, response.Priority)
	}
}
