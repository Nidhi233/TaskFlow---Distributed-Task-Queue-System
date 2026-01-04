package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/Nidhi233/taskflow/internal/database"
	//"github.com/Nidhi233/taskflow/internal/metrics"
	"github.com/Nidhi233/taskflow/internal/models"
	"github.com/Nidhi233/taskflow/internal/queue"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type TaskHandler struct {
	repo         *database.TaskRepository
	metricsRepo  *database.MetricsRepository
	queue        *queue.RabbitMQ
	metricsStart time.Time
}

func NewTaskHandler(repo *database.TaskRepository, metricsRepo *database.MetricsRepository, q *queue.RabbitMQ) *TaskHandler {
	return &TaskHandler{
		repo:         repo,
		metricsRepo:  metricsRepo,
		queue:        q,
		metricsStart: time.Now(),
	}
}

// CreateTask handles POST /api/tasks
func (h *TaskHandler) CreateTask(c *gin.Context) {
	var req models.CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Short-circuit on idempotency key: return existing task if already created
	if req.IdempotencyKey != "" {
		existing, err := h.repo.FindByIdempotencyKey(req.IdempotencyKey)
		if err == nil {
			c.JSON(http.StatusOK, existing.ToResponse())
			return
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to check idempotency"})
			return
		}
	}

	// Validate task type
	validTypes := map[string]bool{
		models.TaskTypeEmail:   true,
		models.TaskTypeImage:   true,
		models.TaskTypeWebhook: true,
		models.TaskTypeReport:  true,
	}
	if !validTypes[req.Type] {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid task type"})
		return
	}

	// Set default priority if not provided
	priority := 5 // Default medium priority
	if req.Priority != nil {
		if *req.Priority < 1 || *req.Priority > 10 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "priority must be between 1-10"})
			return
		}
		priority = *req.Priority
	}

	// Determine task status based on scheduling
	status := models.StatusPending
	if req.ScheduledFor != nil && req.ScheduledFor.After(time.Now()) {
		status = models.StatusScheduled
	} else if req.CronExpression != "" {
		// Recurring tasks start as scheduled
		status = models.StatusScheduled
	}

	// Create task in database
	var idempotencyKey *string
	if req.IdempotencyKey != "" {
		key := req.IdempotencyKey
		idempotencyKey = &key
	}
	
	task := &models.Task{
		Type:           req.Type,
		Payload:        req.Payload,
		Status:         status,
		Priority:       priority,
		MaxRetries:     5,
		IdempotencyKey: idempotencyKey,
		ScheduledFor:   req.ScheduledFor,
		CronExpression: req.CronExpression,
	}

	if err := h.repo.Create(task); err != nil {
		// Log the actual error for debugging
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to create task",
			"details": err.Error(),
		})
		return
	}

	// Publish to queue only if not scheduled
	if task.Status == models.StatusPending {
		if err := h.queue.Publish(task); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to queue task"})
			return
		}
	}

	c.JSON(http.StatusCreated, task.ToResponse())
}

// GetTask handles GET /api/tasks/:id
func (h *TaskHandler) GetTask(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid task ID"})
		return
	}

	task, err := h.repo.FindByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
		return
	}

	c.JSON(http.StatusOK, task.ToResponse())
}

// ListTasks handles GET /api/tasks
func (h *TaskHandler) ListTasks(c *gin.Context) {
	status := c.Query("status")
	limitStr := c.DefaultQuery("limit", "50")

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 50
	}

	var tasks []models.Task
	if status != "" {
		tasks, err = h.repo.FindByStatus(status, limit)
	} else {
		tasks, err = h.repo.FindPending(limit)
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch tasks"})
		return
	}

	responses := make([]models.TaskResponse, len(tasks))
	for i, task := range tasks {
		responses[i] = task.ToResponse()
	}

	c.JSON(http.StatusOK, gin.H{
		"tasks": responses,
		"count": len(responses),
	})
}

// RetryTask handles POST /api/tasks/:id/retry
func (h *TaskHandler) RetryTask(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid task ID"})
		return
	}

	task, err := h.repo.FindByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
		return
	}

	// Reset task status
	task.Status = models.StatusPending
	task.RetryCount = 0
	task.Error = ""

	if err := h.repo.Update(task); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update task"})
		return
	}

	// Republish to queue
	if err := h.queue.Publish(task); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to queue task"})
		return
	}

	c.JSON(http.StatusOK, task.ToResponse())
}

// GetStats handles GET /api/stats
func (h *TaskHandler) GetStats(c *gin.Context) {
	stats, err := h.repo.GetStats()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch stats"})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// HealthCheck handles GET /health
func (h *TaskHandler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"service": "taskflow-api",
	})
}

// GetMetrics handles GET /api/metrics
func (h *TaskHandler) GetMetrics(c *gin.Context) {
	// Get metrics from database since API start time
	summary, err := h.metricsRepo.GetMetricsSummary(h.metricsStart)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch metrics"})
		return
	}
	c.JSON(http.StatusOK, summary)
}
