# TaskFlow - Distributed Task Queue System

## Project Overview
A production-grade distributed task queue system with retry logic, dead-letter queues, and worker auto-scaling capabilities.

## Architecture

```
┌─────────────┐      ┌──────────────┐      ┌─────────────┐
│   REST API  │─────▶│  RabbitMQ    │◀─────│   Workers   │
│  (Producer) │      │  (Queue)     │      │ (Consumers) │
└─────────────┘      └──────────────┘      └─────────────┘
      │                     │                      │
      └─────────────────────┼──────────────────────┘
                            ▼
                    ┌──────────────┐
                    │  PostgreSQL  │
                    │ (Task Meta)  │
                    └──────────────┘
```

## Tech Stack
- **Go 1.21+** - Backend language
- **Gin** - HTTP framework
- **RabbitMQ** - Message broker
- **GORM** - ORM for PostgreSQL
- **PostgreSQL** - Database
- **Docker & Docker Compose** - Containerization

## Project Structure

```
taskflow/
├── cmd/
│   ├── api/
│   │   └── main.go           # API server entry point
│   └── worker/
│       └── main.go           # Worker process entry point
├── internal/
│   ├── api/
│   │   ├── handlers/         # HTTP handlers
│   │   └── router.go         # Route definitions
│   ├── queue/
│   │   ├── rabbitmq.go       # RabbitMQ connection & operations
│   │   └── publisher.go      # Message publishing
│   ├── worker/
│   │   ├── consumer.go       # Message consumption
│   │   ├── processor.go      # Task processing logic
│   │   └── handlers/         # Task type handlers
│   ├── models/
│   │   └── task.go           # Task data model
│   ├── database/
│   │   └── postgres.go       # DB connection & setup
│   └── config/
│       └── config.go         # Configuration management
├── pkg/
│   └── retry/
│       └── backoff.go        # Exponential backoff logic
├── docker-compose.yml        # Docker services
├── Dockerfile.api            # API container
├── Dockerfile.worker         # Worker container
├── go.mod
├── go.sum
└── README.md
```

## Phase 1: Setup & Basic Producer-Consumer (Week 1)

### Step 1: Initialize Project
```bash
mkdir taskflow && cd taskflow
go mod init github.com/yourusername/taskflow
```

### Step 2: Install Dependencies
```bash
go get -u github.com/gin-gonic/gin
go get -u gorm.io/gorm
go get -u gorm.io/driver/postgres
go get -u github.com/rabbitmq/amqp091-go
go get -u github.com/joho/godotenv
```

### Step 3: Docker Compose Setup
Create services for RabbitMQ and PostgreSQL

### Step 4: Build Basic Components
1. **Task Model** - Define task structure
2. **Database Setup** - Connect to PostgreSQL
3. **RabbitMQ Connection** - Setup message broker
4. **API Handler** - POST /api/tasks endpoint
5. **Basic Worker** - Consume and process tasks

## Phase 2: Reliability Features (Week 2)

### Features to Implement:
- ✅ Manual acknowledgment (no auto-ack)
- ✅ Retry queue with exponential backoff
- ✅ Dead-letter queue after N retries
- ✅ Task status tracking (PENDING → PROCESSING → SUCCESS/FAILED)
- ✅ Graceful shutdown for workers

## Phase 3: Observability Dashboard (Week 3)

### Features:
- Task statistics (success/failure rates)
- Queue depth monitoring
- Dead-letter queue viewer
- Manual retry trigger
- Worker health status

## Phase 4: Scaling & Production (Week 4)

### Features:
- Docker containerization
- Multiple worker instances
- Health check endpoints
- Logging & monitoring
- Load testing

## Task Types to Implement

1. **send-email** - Simulate email sending (random failures)
2. **process-image** - Image processing simulation
3. **webhook-call** - Call external API
4. **generate-report** - Report generation

## Running the Project

```bash
# Start infrastructure
docker-compose up -d

# Run API server
go run cmd/api/main.go

# Run worker (in another terminal)
go run cmd/worker/main.go

# Run multiple workers
go run cmd/worker/main.go &
go run cmd/worker/main.go &
go run cmd/worker/main.go &
```

## API Endpoints

### Create Task
```http
POST /api/tasks
Content-Type: application/json

{
  "type": "send-email",
  "payload": {
    "to": "user@example.com",
    "subject": "Welcome!"
  }
}
```

### Get Task Status
```http
GET /api/tasks/:id
```

### List Tasks
```http
GET /api/tasks?status=PENDING&limit=10
```

### Retry Failed Task
```http
POST /api/tasks/:id/retry
```

## Resume Metrics to Track

- Tasks processed per minute
- Success/failure rates
- Average processing time
- Retry effectiveness
- Worker count and scaling

## Learning Resources

1. **Go Basics**: https://go.dev/tour/
2. **RabbitMQ Tutorial**: https://www.rabbitmq.com/tutorials/tutorial-one-go.html
3. **GORM Docs**: https://gorm.io/docs/
4. **Gin Framework**: https://gin-gonic.com/docs/

## Next Steps

1. Complete Go Tour (4-6 hours)
2. Set up the project structure
3. Implement Phase 1 (basic queue)
4. Add retry logic (Phase 2)
5. Build dashboard (Phase 3)
6. Deploy with Docker (Phase 4)

Ready to start coding? Let's build each component step by step!