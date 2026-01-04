package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/Nidhi233/taskflow/internal/config"
	"github.com/Nidhi233/taskflow/internal/database"
	//"github.com/Nidhi233/taskflow/internal/metrics"
	"github.com/Nidhi233/taskflow/internal/queue"
	"github.com/Nidhi233/taskflow/internal/worker"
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

	// Initialize processor
	taskRepo := database.NewTaskRepository(db)
	metricsRepo := database.NewMetricsRepository(db)

	// Generate unique worker ID
	hostname, _ := os.Hostname()
	workerID := fmt.Sprintf("%s-%d", hostname, time.Now().Unix())

	processor := worker.NewProcessor(taskRepo, metricsRepo, rmq, workerID)

	// Register worker
	if err := metricsRepo.RegisterWorker(workerID); err != nil {
		log.Printf("⚠️  Failed to register worker: %v", err)
	}
	log.Printf("📝 Worker registered with ID: %s", workerID)

	// Start consuming messages
	msgs, err := rmq.Consume()
	if err != nil {
		log.Fatalf("❌ Failed to start consuming: %v", err)
	}

	// Setup graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	var wg sync.WaitGroup
	var activeWorkers int32

	// Start heartbeat goroutine
	heartbeatCtx, heartbeatCancel := context.WithCancel(ctx)
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-heartbeatCtx.Done():
				return
			case <-ticker.C:
				if err := metricsRepo.UpdateHeartbeat(workerID); err != nil {
					log.Printf("⚠️  Failed to update heartbeat: %v", err)
				}
			}
		}
	}()

	// Start worker goroutines
	for i := 0; i < cfg.WorkerCount; i++ {
		wg.Add(1)
		go func(workerNum int) {
			defer wg.Done()
			log.Printf("👷 Worker %d started", workerNum)

			for {
				select {
				case <-ctx.Done():
					log.Printf("👷 Worker %d shutting down", workerNum)
					return
				case msg, ok := <-msgs:
					if !ok {
						log.Printf("👷 Worker %d: channel closed", workerNum)
						return
					}

					// Track active workers
					atomic.AddInt32(&activeWorkers, 1)

					// Parse task message
					var taskMsg queue.TaskMessage
					if err := json.Unmarshal(msg.Body, &taskMsg); err != nil {
						log.Printf("❌ Worker %d: failed to parse message: %v", workerNum, err)
						msg.Nack(false, false)
						atomic.AddInt32(&activeWorkers, -1)
						continue
					}

					log.Printf("👷 Worker %d: received task ID %d", workerNum, taskMsg.TaskID)

					// Process task
					if err := processor.Process(taskMsg.TaskID); err != nil {
						log.Printf("❌ Worker %d: processing failed: %v", workerNum, err)
						msg.Ack(false)
					} else {
						msg.Ack(false)
						log.Printf("✅ Worker %d: task %d acknowledged", workerNum, taskMsg.TaskID)
					}

					atomic.AddInt32(&activeWorkers, -1)
				}
			}
		}(i + 1)
	}

	log.Printf("🚀 TaskFlow Worker started with %d workers", cfg.WorkerCount)
	log.Println("⏳ Waiting for messages... (Press Ctrl+C to exit)")

	// Wait for shutdown signal
	<-sigChan
	log.Println("🛑 Shutdown signal received, gracefully stopping workers...")

	// Stop heartbeat
	heartbeatCancel()

	// Mark worker as stopped
	if err := metricsRepo.StopWorker(workerID); err != nil {
		log.Printf("⚠️  Failed to mark worker as stopped: %v", err)
	}

	// Cancel context to stop all workers
	cancel()

	// Wait for all workers to finish current tasks
	wg.Wait()

	log.Println("✅ All workers stopped. Goodbye!")
}
