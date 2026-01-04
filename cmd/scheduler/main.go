package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Nidhi233/taskflow/internal/config"
	"github.com/Nidhi233/taskflow/internal/database"
	"github.com/Nidhi233/taskflow/internal/models"
	"github.com/Nidhi233/taskflow/internal/queue"
	"github.com/Nidhi233/taskflow/pkg/cron"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("❌ Failed to load config: %v", err)
	}

	// Connect to PostgreSQL
	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("❌ Failed to connect to database: %v", err)
	}

	// Connect to RabbitMQ
	rmq, err := queue.Connect(cfg)
	if err != nil {
		log.Fatalf("❌ Failed to connect to RabbitMQ: %v", err)
	}
	defer rmq.Close()

	// Initialize repository
	taskRepo := database.NewTaskRepository(db)

	log.Println("🕐 TaskFlow Scheduler started")
	log.Println("⏰ Checking for scheduled tasks every 30 seconds...")

	// Setup graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Create ticker for checking scheduled tasks
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	// Check immediately on startup
	checkScheduledTasks(taskRepo, rmq)
	checkRecurringTasks(taskRepo, rmq)

	for {
		select {
		case <-ticker.C:
			// Check for due scheduled tasks
			checkScheduledTasks(taskRepo, rmq)

			// Check for recurring tasks that need new instances
			checkRecurringTasks(taskRepo, rmq)

		case <-sigChan:
			log.Println("🛑 Shutdown signal received, stopping scheduler...")
			return
		}
	}
}

// checkScheduledTasks finds and queues tasks that are due
func checkScheduledTasks(repo *database.TaskRepository, rmq *queue.RabbitMQ) {
	tasks, err := repo.FindScheduledTasksDue()
	if err != nil {
		log.Printf("⚠️  Error finding scheduled tasks: %v", err)
		return
	}

	if len(tasks) == 0 {
		return
	}

	log.Printf("📅 Found %d scheduled tasks due for execution", len(tasks))

	for _, task := range tasks {
		// Update status to pending
		task.Status = models.StatusPending
		if err := repo.Update(&task); err != nil {
			log.Printf("⚠️  Failed to update task %d: %v", task.ID, err)
			continue
		}

		// Publish to queue
		if err := rmq.Publish(&task); err != nil {
			log.Printf("⚠️  Failed to queue task %d: %v", task.ID, err)
			continue
		}

		log.Printf("✅ Queued scheduled task %d (type: %s)", task.ID, task.Type)
	}
}

// checkRecurringTasks creates new instances of recurring tasks
func checkRecurringTasks(repo *database.TaskRepository, rmq *queue.RabbitMQ) {
	tasks, err := repo.FindRecurringTasks()
	if err != nil {
		log.Printf("⚠️  Error finding recurring tasks: %v", err)
		return
	}

	if len(tasks) == 0 {
		return
	}

	now := time.Now()

	for _, task := range tasks {
		// Skip if task was just created (within last minute)
		if now.Sub(task.CreatedAt) < time.Minute {
			continue
		}

		// Check if we need to create a new instance
		shouldCreateNew := false

		// If task is completed, create new instance
		if task.Status == models.StatusSuccess {
			shouldCreateNew = true
		}

		// If task is still pending/scheduled but past its scheduled time significantly
		if task.ScheduledFor != nil && now.Sub(*task.ScheduledFor) > 5*time.Minute {
			shouldCreateNew = true
		}

		// If no scheduled time set (first run), create instance
		if task.ScheduledFor == nil {
			shouldCreateNew = true
		}

		if !shouldCreateNew {
			continue
		}

		// Parse cron expression
		parser := cron.NewParser(task.CronExpression)
		nextRun, err := parser.NextRun(now)
		if err != nil {
			log.Printf("⚠️  Invalid cron expression for task %d: %v", task.ID, err)
			continue
		}

		// Create new task instance
		newTask := models.Task{
			Type:           task.Type,
			Payload:        task.Payload,
			Status:         models.StatusScheduled,
			Priority:       task.Priority,
			MaxRetries:     task.MaxRetries,
			ScheduledFor:   &nextRun,
			CronExpression: task.CronExpression,
			ParentTaskID:   &task.ID,
		}

		if err := repo.Create(&newTask); err != nil {
			log.Printf("⚠️  Failed to create recurring task instance: %v", err)
			continue
		}

		log.Printf("🔄 Created new instance of recurring task %d, scheduled for %s",
			task.ID, nextRun.Format("2006-01-02 15:04:05"))

		// Update parent task's scheduled time
		task.ScheduledFor = &nextRun
		repo.Update(&task)
	}
}
