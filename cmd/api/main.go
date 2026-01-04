package main

import (
	"log"

	"github.com/Nidhi233/taskflow/internal/api/handlers"
	"github.com/Nidhi233/taskflow/internal/config"
	"github.com/Nidhi233/taskflow/internal/database"
	"github.com/Nidhi233/taskflow/internal/queue"
	"github.com/gin-gonic/gin"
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

	// Run migrations
	if err := database.Migrate(db); err != nil {
		log.Fatalf("❌ Failed to run migrations: %v", err)
	}

	// Connect to RabbitMQ
	rmq, err := queue.Connect(cfg)
	if err != nil {
		log.Fatalf("❌ Failed to connect to RabbitMQ: %v", err)
	}
	defer rmq.Close()

	// Initialize repository
	taskRepo := database.NewTaskRepository(db)
	metricsRepo := database.NewMetricsRepository(db)

	// Initialize handlers
	taskHandler := handlers.NewTaskHandler(taskRepo, metricsRepo, rmq)

	// Setup Gin router
	router := gin.Default()

	// Enable CORS for frontend
	router.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// Health check
	router.GET("/health", taskHandler.HealthCheck)

	// API routes
	api := router.Group("/api")
	{
		api.POST("/tasks", taskHandler.CreateTask)
		api.GET("/tasks", taskHandler.ListTasks)
		api.GET("/tasks/:id", taskHandler.GetTask)
		api.POST("/tasks/:id/retry", taskHandler.RetryTask)
		api.GET("/stats", taskHandler.GetStats)
		api.GET("/metrics", taskHandler.GetMetrics)
	}

	// Start server
	log.Printf("🚀 TaskFlow API starting on port %s", cfg.ServerPort)
	if err := router.Run(":" + cfg.ServerPort); err != nil {
		log.Fatalf("❌ Failed to start server: %v", err)
	}
}
