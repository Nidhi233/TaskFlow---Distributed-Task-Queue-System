package database

import (
	"fmt"
	"log"
	"time"

	"github.com/Nidhi233/taskflow/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Connect establishes a connection to PostgreSQL
func Connect(databaseURL string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(databaseURL), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	log.Println("✅ Connected to PostgreSQL")
	return db, nil
}

// Migrate runs database migrations
func Migrate(db *gorm.DB) error {
	log.Println("🔄 Running database migrations...")

	err := db.AutoMigrate(
		&models.Task{},
		&models.MetricEntry{},
		&models.WorkerStatus{},
	)
	if err != nil {
		return fmt.Errorf("migration failed: %w", err)
	}

	log.Println("✅ Database migrations completed")
	return nil
}

// TaskRepository handles database operations for tasks
type TaskRepository struct {
	db *gorm.DB
}

// NewTaskRepository creates a new task repository
func NewTaskRepository(db *gorm.DB) *TaskRepository {
	return &TaskRepository{db: db}
}

// Create creates a new task
func (r *TaskRepository) Create(task *models.Task) error {
	return r.db.Create(task).Error
}

// FindByID finds a task by ID
func (r *TaskRepository) FindByID(id uint) (*models.Task, error) {
	var task models.Task
	err := r.db.First(&task, id).Error
	if err != nil {
		return nil, err
	}
	return &task, nil
}

// Update updates a task
func (r *TaskRepository) Update(task *models.Task) error {
	return r.db.Save(task).Error
}

// FindPending finds pending tasks
func (r *TaskRepository) FindPending(limit int) ([]models.Task, error) {
	var tasks []models.Task
	err := r.db.Where("status = ?", models.StatusPending).
		Limit(limit).
		Find(&tasks).Error
	return tasks, err
}

// FindByStatus finds tasks by status
func (r *TaskRepository) FindByStatus(status string, limit int) ([]models.Task, error) {
	var tasks []models.Task
	err := r.db.Where("status = ?", status).
		Order("created_at DESC").
		Limit(limit).
		Find(&tasks).Error
	return tasks, err
}

// GetStats returns task statistics
func (r *TaskRepository) GetStats() (map[string]int64, error) {
	stats := make(map[string]int64)

	statuses := []string{
		models.StatusPending,
		models.StatusProcessing,
		models.StatusSuccess,
		models.StatusFailed,
		models.StatusRetrying,
		models.StatusDLQ,
	}

	for _, status := range statuses {
		var count int64
		err := r.db.Model(&models.Task{}).
			Where("status = ?", status).
			Count(&count).Error
		if err != nil {
			return nil, err
		}
		stats[status] = count
	}

	return stats, nil
}

// FindByIdempotencyKey finds a task by idempotency key
func (r *TaskRepository) FindByIdempotencyKey(key string) (*models.Task, error) {
	if key == "" {
		return nil, fmt.Errorf("idempotency key is empty")
	}

	var task models.Task
	err := r.db.Where("idempotency_key = ?", key).First(&task).Error
	if err != nil {
		return nil, err
	}
	return &task, nil
}

// FindScheduledTasksDue finds tasks scheduled to run now or in the past
func (r *TaskRepository) FindScheduledTasksDue() ([]models.Task, error) {
	var tasks []models.Task
	now := time.Now()

	err := r.db.Where("status = ? AND scheduled_for <= ?", models.StatusScheduled, now).
		Order("scheduled_for ASC").
		Find(&tasks).Error

	return tasks, err
}

// FindRecurringTasks finds all recurring tasks (cron tasks)
func (r *TaskRepository) FindRecurringTasks() ([]models.Task, error) {
	var tasks []models.Task

	err := r.db.Where("cron_expression != ? AND cron_expression IS NOT NULL", "").
		Where("status != ?", models.StatusDLQ).
		Find(&tasks).Error

	return tasks, err
}
