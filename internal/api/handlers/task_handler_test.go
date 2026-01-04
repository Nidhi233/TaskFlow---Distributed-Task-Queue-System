package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Nidhi233/taskflow/internal/models"
	"github.com/gin-gonic/gin"
)

// MockTaskRepository is a mock implementation of TaskRepository
type MockTaskRepository struct {
	tasks          map[uint]*models.Task
	nextID         uint
	idempotencyMap map[string]*models.Task
}

func NewMockTaskRepository() *MockTaskRepository {
	return &MockTaskRepository{
		tasks:          make(map[uint]*models.Task),
		nextID:         1,
		idempotencyMap: make(map[string]*models.Task),
	}
}

func (m *MockTaskRepository) Create(task *models.Task) error {
	// Check idempotency
	if task.IdempotencyKey != "" {
		if existing, exists := m.idempotencyMap[task.IdempotencyKey]; exists {
			return &DuplicateKeyError{Task: existing}
		}
	}

	task.ID = m.nextID
	m.nextID++
	m.tasks[task.ID] = task

	if task.IdempotencyKey != "" {
		m.idempotencyMap[task.IdempotencyKey] = task
	}

	return nil
}

func (m *MockTaskRepository) FindByID(id uint) (*models.Task, error) {
	if task, exists := m.tasks[id]; exists {
		return task, nil
	}
	return nil, &NotFoundError{}
}

func (m *MockTaskRepository) FindByIdempotencyKey(key string) (*models.Task, error) {
	if task, exists := m.idempotencyMap[key]; exists {
		return task, nil
	}
	return nil, &NotFoundError{}
}

func (m *MockTaskRepository) Update(task *models.Task) error {
	m.tasks[task.ID] = task
	return nil
}

func (m *MockTaskRepository) FindPending(limit int) ([]models.Task, error) {
	return []models.Task{}, nil
}

func (m *MockTaskRepository) FindByStatus(status string, limit int) ([]models.Task, error) {
	return []models.Task{}, nil
}

func (m *MockTaskRepository) GetStats() (map[string]int64, error) {
	return map[string]int64{}, nil
}

// Mock errors
type NotFoundError struct{}

func (e *NotFoundError) Error() string { return "not found" }

type DuplicateKeyError struct {
	Task *models.Task
}

func (e *DuplicateKeyError) Error() string { return "duplicate key" }

// MockQueue is a mock implementation of RabbitMQ
type MockQueue struct {
	published []*models.Task
}

func NewMockQueue() *MockQueue {
	return &MockQueue{
		published: make([]*models.Task, 0),
	}
}

func (m *MockQueue) Publish(task *models.Task) error {
	m.published = append(m.published, task)
	return nil
}

// MockMetricsRepository
type MockMetricsRepository struct{}

func NewMockMetricsRepository() *MockMetricsRepository {
	return &MockMetricsRepository{}
}

func (m *MockMetricsRepository) GetMetricsSummary(since interface{}) (map[string]interface{}, error) {
	return map[string]interface{}{
		"tasks_processed": int64(0),
		"tasks_succeeded": int64(0),
	}, nil
}

func (m *MockMetricsRepository) RecordEvent(event interface{}) error {
	return nil
}

// Tests

func TestCreateTask_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockRepo := NewMockTaskRepository()
	mockMetrics := NewMockMetricsRepository()
	mockQueue := NewMockQueue()
	handler := NewTaskHandler(mockRepo, mockMetrics, mockQueue)

	router := gin.New()
	router.POST("/api/tasks", handler.CreateTask)

	reqBody := models.CreateTaskRequest{
		Type:    models.TaskTypeEmail,
		Payload: json.RawMessage(`{"to":"test@example.com","subject":"Test","body":"Hello"}`),
	}
	bodyBytes, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest("POST", "/api/tasks", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("Expected status 201, got %d", w.Code)
	}

	var response models.TaskResponse
	json.Unmarshal(w.Body.Bytes(), &response)

	if response.Type != models.TaskTypeEmail {
		t.Errorf("Expected type %s, got %s", models.TaskTypeEmail, response.Type)
	}

	if response.Status != models.StatusPending {
		t.Errorf("Expected status PENDING, got %s", response.Status)
	}

	if len(mockQueue.published) != 1 {
		t.Errorf("Expected 1 published task, got %d", len(mockQueue.published))
	}
}

func TestCreateTask_WithPriority(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockRepo := NewMockTaskRepository()
	mockMetrics := NewMockMetricsRepository()
	mockQueue := NewMockQueue()
	handler := NewTaskHandler(mockRepo, mockMetrics, mockQueue)

	router := gin.New()
	router.POST("/api/tasks", handler.CreateTask)

	priority := 9
	reqBody := models.CreateTaskRequest{
		Type:     models.TaskTypeEmail,
		Priority: &priority,
		Payload:  json.RawMessage(`{"to":"test@example.com"}`),
	}
	bodyBytes, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest("POST", "/api/tasks", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("Expected status 201, got %d", w.Code)
	}

	var response models.TaskResponse
	json.Unmarshal(w.Body.Bytes(), &response)

	if response.Priority != 9 {
		t.Errorf("Expected priority 9, got %d", response.Priority)
	}
}

func TestCreateTask_InvalidType(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockRepo := NewMockTaskRepository()
	mockMetrics := NewMockMetricsRepository()
	mockQueue := NewMockQueue()
	handler := NewTaskHandler(mockRepo, mockMetrics, mockQueue)

	router := gin.New()
	router.POST("/api/tasks", handler.CreateTask)

	reqBody := models.CreateTaskRequest{
		Type:    "invalid-type",
		Payload: json.RawMessage(`{}`),
	}
	bodyBytes, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest("POST", "/api/tasks", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestCreateTask_InvalidPriority(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockRepo := NewMockTaskRepository()
	mockMetrics := NewMockMetricsRepository()
	mockQueue := NewMockQueue()
	handler := NewTaskHandler(mockRepo, mockMetrics, mockQueue)

	router := gin.New()
	router.POST("/api/tasks", handler.CreateTask)

	priority := 15 // Invalid: must be 1-10
	reqBody := models.CreateTaskRequest{
		Type:     models.TaskTypeEmail,
		Priority: &priority,
		Payload:  json.RawMessage(`{}`),
	}
	bodyBytes, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest("POST", "/api/tasks", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestCreateTask_Idempotency(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mockRepo := NewMockTaskRepository()
	mockMetrics := NewMockMetricsRepository()
	mockQueue := NewMockQueue()
	handler := NewTaskHandler(mockRepo, mockMetrics, mockQueue)

	router := gin.New()
	router.POST("/api/tasks", handler.CreateTask)

	reqBody := models.CreateTaskRequest{
		Type:           models.TaskTypeEmail,
		IdempotencyKey: "unique-key-123",
		Payload:        json.RawMessage(`{"to":"test@example.com"}`),
	}
	bodyBytes, _ := json.Marshal(reqBody)

	// First request - should create task
	req1, _ := http.NewRequest("POST", "/api/tasks", bytes.NewBuffer(bodyBytes))
	req1.Header.Set("Content-Type", "application/json")
	w1 := httptest.NewRecorder()
	router.ServeHTTP(w1, req1)

	if w1.Code != http.StatusCreated {
		t.Errorf("First request: Expected status 201, got %d", w1.Code)
	}

	var firstResponse models.TaskResponse
	json.Unmarshal(w1.Body.Bytes(), &firstResponse)

	// Second request with same idempotency key - should return existing task
	req2, _ := http.NewRequest("POST", "/api/tasks", bytes.NewBuffer(bodyBytes))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	router.ServeHTTP(w2, req2)

	if w2.Code != http.StatusOK {
		t.Errorf("Second request: Expected status 200, got %d", w2.Code)
	}

	var secondResponseWrapper map[string]interface{}
	json.Unmarshal(w2.Body.Bytes(), &secondResponseWrapper)

	if secondResponseWrapper["message"] != "task already exists (idempotent)" {
		t.Error("Expected idempotent message")
	}

	// Verify only one task was published
	if len(mockQueue.published) != 1 {
		t.Errorf("Expected 1 published task, got %d", len(mockQueue.published))
	}
}
