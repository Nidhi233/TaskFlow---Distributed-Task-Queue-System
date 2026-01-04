package worker

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"time"

	"github.com/Nidhi233/taskflow/internal/database"
	//"github.com/Nidhi233/taskflow/internal/metrics"
	"github.com/Nidhi233/taskflow/internal/models"
	"github.com/Nidhi233/taskflow/internal/queue"
	"github.com/Nidhi233/taskflow/pkg/retry"
)

type Processor struct {
	repo            *database.TaskRepository
	metricsRepo     *database.MetricsRepository
	queue           *queue.RabbitMQ
	handlers        map[string]TaskHandler
	retryCalculator *retry.Calculator
	workerID        string
}

// TaskHandler defines the interface for task handlers
type TaskHandler interface {
	Handle(task *models.Task) error
}

func NewProcessor(repo *database.TaskRepository, metricsRepo *database.MetricsRepository, q *queue.RabbitMQ, workerID string) *Processor {
	// Configure exponential backoff: 5s, 10s, 20s, 40s, 80s
	retryConfig := &retry.Config{
		Strategy:     retry.StrategyExponential,
		InitialDelay: 5 * time.Second,
		MaxDelay:     5 * time.Minute,
		Multiplier:   2.0,
		MaxRetries:   5,
		Jitter:       true,
	}

	p := &Processor{
		repo:            repo,
		metricsRepo:     metricsRepo,
		queue:           q,
		handlers:        make(map[string]TaskHandler),
		retryCalculator: retry.NewCalculator(retryConfig),
		workerID:        workerID,
	}

	// Register task handlers
	p.RegisterHandler(models.TaskTypeEmail, &EmailHandler{})
	p.RegisterHandler(models.TaskTypeImage, &ImageHandler{})
	p.RegisterHandler(models.TaskTypeWebhook, &WebhookHandler{})
	p.RegisterHandler(models.TaskTypeReport, &ReportHandler{})

	return p
}

// RegisterHandler registers a handler for a task type
func (p *Processor) RegisterHandler(taskType string, handler TaskHandler) {
	p.handlers[taskType] = handler
}

// Process processes a task
func (p *Processor) Process(taskID uint) error {
	startTime := time.Now()

	// Fetch task from database
	task, err := p.repo.FindByID(taskID)
	if err != nil {
		return fmt.Errorf("failed to fetch task: %w", err)
	}

	// Check if task is already processed
	if task.Status != models.StatusPending && task.Status != models.StatusRetrying {
		log.Printf("⚠️  Task %d already processed (status: %s)", taskID, task.Status)
		return nil
	}

	// Mark as processing
	task.MarkAsProcessing()
	if err := p.repo.Update(task); err != nil {
		return fmt.Errorf("failed to update task status: %w", err)
	}

	log.Printf("⚙️  Processing task %d (type: %s, priority: %d, attempt: %d)",
		task.ID, task.Type, task.Priority, task.RetryCount+1)

	// Record PROCESSED event
	p.metricsRepo.RecordEvent(&models.MetricEntry{
		EventType: models.EventProcessed,
		TaskID:    task.ID,
		WorkerID:  p.workerID,
	})

	// Get handler for task type
	handler, exists := p.handlers[task.Type]
	if !exists {
		err := fmt.Errorf("no handler for task type: %s", task.Type)
		p.handleFailure(task, err)
		p.metricsRepo.RecordEvent(&models.MetricEntry{
			EventType: models.EventFailed,
			TaskID:    task.ID,
			WorkerID:  p.workerID,
		})
		return err
	}

	// Execute task
	if err := handler.Handle(task); err != nil {
		log.Printf("❌ Task %d failed: %v", task.ID, err)
		p.handleFailure(task, err)

		// Record appropriate event
		if task.Status == models.StatusRetrying {
			p.metricsRepo.RecordEvent(&models.MetricEntry{
				EventType: models.EventRetry,
				TaskID:    task.ID,
				WorkerID:  p.workerID,
			})
		} else if task.Status == models.StatusDLQ {
			p.metricsRepo.RecordEvent(&models.MetricEntry{
				EventType: models.EventDLQ,
				TaskID:    task.ID,
				WorkerID:  p.workerID,
			})
		}

		p.metricsRepo.RecordEvent(&models.MetricEntry{
			EventType: models.EventFailed,
			TaskID:    task.ID,
			WorkerID:  p.workerID,
		})
		return err
	}

	// Mark as success
	task.MarkAsSuccess()
	if err := p.repo.Update(task); err != nil {
		return fmt.Errorf("failed to update task status: %w", err)
	}

	// Record metrics
	processingTime := time.Since(startTime)
	p.metricsRepo.RecordEvent(&models.MetricEntry{
		EventType:        models.EventSuccess,
		TaskID:           task.ID,
		ProcessingTimeMs: processingTime.Milliseconds(),
		WorkerID:         p.workerID,
	})

	log.Printf("✅ Task %d completed successfully in %v", task.ID, processingTime.Round(time.Millisecond))
	return nil
}

// handleFailure handles task failure with exponential backoff retry logic
func (p *Processor) handleFailure(task *models.Task, err error) {
	// Calculate next retry delay
	delayMs := p.retryCalculator.GetDelayMilliseconds(task.RetryCount + 1)
	nextRetryAt := time.Now().Add(time.Duration(delayMs) * time.Millisecond)

	task.MarkAsFailed(err.Error(), &nextRetryAt)

	if updateErr := p.repo.Update(task); updateErr != nil {
		log.Printf("⚠️  Failed to update task after error: %v", updateErr)
		return
	}

	// Determine what to do based on retry count
	if task.Status == models.StatusRetrying {
		// Send to retry queue with calculated delay
		if retryErr := p.queue.PublishToRetryWithDelay(task, delayMs); retryErr != nil {
			log.Printf("⚠️  Failed to publish to retry queue: %v", retryErr)
		} else {
			log.Printf("🔄 Task %d will retry in %s (attempt %d/%d)",
				task.ID,
				time.Duration(delayMs)*time.Millisecond,
				task.RetryCount,
				task.MaxRetries)
		}
	} else if task.Status == models.StatusDLQ {
		// Send to dead-letter queue
		if dlqErr := p.queue.PublishToDLQ(task); dlqErr != nil {
			log.Printf("⚠️  Failed to publish to DLQ: %v", dlqErr)
		} else {
			log.Printf("💀 Task %d moved to DLQ after %d failed attempts", task.ID, task.RetryCount)
		}
	}
}

// --- Task Handlers ---

// EmailHandler handles email tasks
type EmailHandler struct{}

func (h *EmailHandler) Handle(task *models.Task) error {
	var payload models.EmailPayload
	if err := json.Unmarshal(task.Payload, &payload); err != nil {
		return fmt.Errorf("invalid email payload: %w", err)
	}

	log.Printf("📧 Sending email to: %s, subject: %s", payload.To, payload.Subject)

	// Simulate email sending with random failures
	time.Sleep(time.Duration(rand.Intn(1000)) * time.Millisecond)

	// 20% failure rate for testing retry logic
	if rand.Float32() < 0.2 {
		return fmt.Errorf("SMTP connection failed")
	}

	log.Printf("📧 Email sent successfully to: %s", payload.To)
	return nil
}

// ImageHandler handles image processing tasks
type ImageHandler struct{}

func (h *ImageHandler) Handle(task *models.Task) error {
	var payload models.ImagePayload
	if err := json.Unmarshal(task.Payload, &payload); err != nil {
		return fmt.Errorf("invalid image payload: %w", err)
	}

	log.Printf("🖼️  Processing image: %s (size: %dx%d)", payload.URL, payload.Width, payload.Height)

	// Simulate image processing
	time.Sleep(time.Duration(rand.Intn(2000)) * time.Millisecond)

	// 15% failure rate
	if rand.Float32() < 0.15 {
		return fmt.Errorf("image processing failed: corrupted file")
	}

	log.Printf("🖼️  Image processed successfully: %s", payload.URL)
	return nil
}

// WebhookHandler handles webhook tasks
type WebhookHandler struct{}

func (h *WebhookHandler) Handle(task *models.Task) error {
	var payload models.WebhookPayload
	if err := json.Unmarshal(task.Payload, &payload); err != nil {
		return fmt.Errorf("invalid webhook payload: %w", err)
	}

	log.Printf("🌐 Calling webhook: %s %s", payload.Method, payload.URL)

	// Simulate webhook call
	time.Sleep(time.Duration(rand.Intn(1500)) * time.Millisecond)

	// 25% failure rate (network issues are common)
	if rand.Float32() < 0.25 {
		return fmt.Errorf("webhook timeout: %s", payload.URL)
	}

	log.Printf("🌐 Webhook call successful: %s", payload.URL)
	return nil
}

// ReportHandler handles report generation tasks
type ReportHandler struct{}

func (h *ReportHandler) Handle(task *models.Task) error {
	var payload models.ReportPayload
	if err := json.Unmarshal(task.Payload, &payload); err != nil {
		return fmt.Errorf("invalid report payload: %w", err)
	}

	log.Printf("📊 Generating report: %s (format: %s)", payload.Type, payload.Format)

	// Simulate report generation
	time.Sleep(time.Duration(rand.Intn(3000)) * time.Millisecond)

	// 10% failure rate
	if rand.Float32() < 0.1 {
		return fmt.Errorf("report generation failed: insufficient data")
	}

	log.Printf("📊 Report generated successfully: %s", payload.Type)
	return nil
}
