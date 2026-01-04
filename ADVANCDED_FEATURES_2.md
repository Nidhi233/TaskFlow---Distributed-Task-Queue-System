# TaskFlow - Advanced Features Guide

## 🚀 New Features Added

### 1. **Exponential Backoff Retry Strategy**
Tasks now retry with increasing delays: 5s → 10s → 20s → 40s → 80s

### 2. **Task Priority System**
Tasks can have priority 1-10 (higher = more important)

### 3. **Performance Metrics**
Real-time tracking of success rates, processing times, and throughput

### 4. **Enhanced Task Tracking**
Track start time, retry times, and detailed error history

---

## 📋 Testing New Features

### 1. Priority Tasks

#### Create High Priority Task (Priority 10)
```bash
curl -X POST http://localhost:8080/api/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "type": "send-email",
    "priority": 10,
    "payload": {
      "to": "urgent@example.com",
      "subject": "URGENT: High Priority",
      "body": "This task will be processed first"
    }
  }'
```

#### Create Low Priority Task (Priority 1)
```bash
curl -X POST http://localhost:8080/api/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "type": "send-email",
    "priority": 1,
    "payload": {
      "to": "low@example.com",
      "subject": "Low Priority",
      "body": "This task will be processed last"
    }
  }'
```

#### Test Priority Queue Behavior
```bash
# Create 5 low priority tasks
for i in {1..5}; do
  curl -s -X POST http://localhost:8080/api/tasks \
    -H "Content-Type: application/json" \
    -d "{\"type\":\"send-email\",\"priority\":1,\"payload\":{\"to\":\"low$i@example.com\",\"subject\":\"Low\",\"body\":\"Low priority $i\"}}" &
done

# Create 5 high priority tasks
for i in {1..5}; do
  curl -s -X POST http://localhost:8080/api/tasks \
    -H "Content-Type: application/json" \
    -d "{\"type\":\"send-email\",\"priority\":10,\"payload\":{\"to\":\"high$i@example.com\",\"subject\":\"High\",\"body\":\"High priority $i\"}}" &
done

wait

# Watch worker logs - high priority tasks should process first!
```

---

### 2. Exponential Backoff

The retry delays follow this pattern:
- **Attempt 1**: Fail → Wait 5 seconds
- **Attempt 2**: Fail → Wait 10 seconds
- **Attempt 3**: Fail → Wait 20 seconds
- **Attempt 4**: Fail → Wait 40 seconds
- **Attempt 5**: Fail → Wait 80 seconds
- **After 5 attempts**: Move to DLQ

#### Watch Retry Behavior
```bash
# Create multiple tasks (20% will fail)
for i in {1..20}; do
  curl -s -X POST http://localhost:8080/api/tasks \
    -H "Content-Type: application/json" \
    -d "{\"type\":\"send-email\",\"payload\":{\"to\":\"test$i@example.com\",\"subject\":\"Test\",\"body\":\"Message $i\"}}" &
done
wait

# Watch worker logs to see retry delays
# You'll see messages like:
# 🔄 Task 5 will retry in 5s (attempt 1/5)
# 🔄 Task 5 will retry in 10s (attempt 2/5)
# 🔄 Task 5 will retry in 20s (attempt 3/5)
```

#### Check Task with Retry Info
```bash
# Get task details to see next_retry_at
curl http://localhost:8080/api/tasks/1 | jq

# Response includes:
# {
#   "next_retry_at": "2025-12-07T10:15:30Z",
#   "retry_count": 2,
#   "last_error": "SMTP connection failed"
# }
```

---

### 3. Performance Metrics

#### View Real-Time Metrics
```bash
curl http://localhost:8080/api/metrics | jq
```

**Response:**
```json
{
  "tasks_processed": 150,
  "tasks_succeeded": 142,
  "tasks_failed": 8,
  "tasks_retried": 5,
  "tasks_dlq": 3,
  "success_rate": 94.67,
  "failure_rate": 5.33,
  "tasks_per_minute": 12.5,
  "avg_processing_time_ms": 450.3,
  "p50_processing_time_ms": 380.5,
  "p95_processing_time_ms": 1200.8,
  "p99_processing_time_ms": 1850.2,
  "active_workers": 3,
  "queue_depth": 5,
  "uptime_seconds": 720
}
```

#### Monitor Metrics in Real-Time
```bash
# Watch metrics every 2 seconds
watch -n 2 'curl -s http://localhost:8080/api/metrics | jq'
```

---

### 4. Load Testing

#### Test System Performance
```bash
# Install hey (HTTP load tester)
# macOS: brew install hey
# Linux: go install github.com/rakyll/hey@latest

# Send 1000 requests with 50 concurrent connections
hey -n 1000 -c 50 -m POST \
  -H "Content-Type: application/json" \
  -d '{"type":"send-email","priority":5,"payload":{"to":"load@test.com","subject":"Load Test","body":"Testing"}}' \
  http://localhost:8080/api/tasks

# Results will show:
# - Total time
# - Requests per second
# - Average latency
# - Success rate
```

#### Monitor During Load Test
```bash
# Terminal 1: Start load test
hey -n 5000 -c 100 -m POST \
  -H "Content-Type: application/json" \
  -d '{"type":"send-email","payload":{"to":"load@test.com","subject":"Test","body":"Load"}}' \
  http://localhost:8080/api/tasks

# Terminal 2: Watch metrics
watch -n 1 'curl -s http://localhost:8080/api/metrics | jq ".tasks_per_minute, .success_rate, .active_workers"'

# Terminal 3: Watch task stats
watch -n 2 'curl -s http://localhost:8080/api/stats'
```

---

## 📊 Understanding Metrics

### Key Performance Indicators (KPIs)

#### Success Rate
- **Target**: >95%
- **Formula**: (tasks_succeeded / tasks_processed) × 100
- **What to track**: If below 90%, investigate error patterns

#### Tasks Per Minute
- **Baseline**: Establish your system's baseline (e.g., 50 tasks/min)
- **Scaling**: Add more workers if consistently below baseline
- **What to track**: Throughput degradation over time

#### Processing Time Percentiles
- **P50 (Median)**: 50% of tasks complete in this time
- **P95**: 95% of tasks complete in this time
- **P99**: 99% of tasks complete in this time
- **Target P99**: <2000ms for simple tasks

#### Retry Rate
- **Target**: <10%
- **Formula**: (tasks_retried / tasks_processed) × 100
- **What to track**: High retry rate indicates infrastructure issues

#### DLQ Rate
- **Target**: <2%
- **Formula**: (tasks_dlq / tasks_processed) × 100
- **What to track**: Tasks that permanently failed

---

## 🎯 Resume Metrics Collection

### Collect These Numbers for Your Resume:

#### 1. Throughput
```bash
# Run system for 10 minutes with steady load
# Then check:
curl http://localhost:8080/api/metrics | jq '.tasks_per_minute'

# Resume: "Processing 500+ tasks/minute across 5 worker nodes"
```

#### 2. Success Rate
```bash
curl http://localhost:8080/api/metrics | jq '.success_rate'

# Resume: "Achieved 99.2% task delivery guarantee"
```

#### 3. Retry Effectiveness
```bash
# Calculate: (tasks_succeeded - tasks_without_retry) / tasks_retried
# Resume: "Reduced failed task rate from 25% to 1.8% using exponential backoff"
```

#### 4. Latency
```bash
curl http://localhost:8080/api/metrics | jq '.p99_processing_time_ms'

# Resume: "P99 latency of 1.2s for task completion"
```

#### 5. Scale Test
```bash
# Test with 10K tasks
for i in {1..10000}; do
  curl -s -X POST http://localhost:8080/api/tasks \
    -H "Content-Type: application/json" \
    -d '{"type":"send-email","payload":{"to":"scale@test.com","subject":"Test","body":"Scale"}}' &
  
  # Rate limit to avoid overwhelming system
  if (( i % 100 == 0 )); then
    wait
    sleep 1
  fi
done

# Resume: "Load tested with 10,000 tasks, maintaining 98%+ success rate"
```

---

## 🔧 Advanced Configuration

### Customize Retry Strategy

Edit `internal/worker/processor.go`:

```go
// Change retry strategy
retryConfig := &retry.Config{
    Strategy:     retry.StrategyLinear, // or StrategyFixed
    InitialDelay: 10 * time.Second,     // Start with 10s
    MaxDelay:     10 * time.Minute,     // Cap at 10 minutes
    Multiplier:   3.0,                  // 3x growth
    MaxRetries:   7,                    // 7 attempts
    Jitter:       true,                 // Add randomness
}
```

### Adjust Worker Count

```bash
# Run with 10 workers
WORKER_COUNT=10 go run cmd/worker/main.go

# Or edit .env file
WORKER_COUNT=10
```

### Change Priority Thresholds

Edit `internal/queue/rabbitmq.go`:

```go
func (r *RabbitMQ) getQueueByPriority(priority int) string {
    if priority >= 8 {      // Change threshold
        return r.config.QueueName + ".high"
    } else if priority >= 4 {
        return r.config.QueueName + ".medium"
    }
    return r.config.QueueName + ".low"
}
```

---

## 🎓 Learning Exercises

### Exercise 1: Add a Circuit Breaker
Implement circuit breaker pattern to stop processing when failure rate exceeds threshold

### Exercise 2: Implement Rate Limiting
Add per-user rate limiting (max 100 tasks/hour per user)

### Exercise 3: Add Task Dependencies
Allow tasks to depend on other tasks (Task B runs only after Task A succeeds)

### Exercise 4: Implement Idempotency
Add idempotency keys to prevent duplicate task execution

### Exercise 5: Add Webhooks
Allow users to register webhooks for task completion notifications

---

## 📈 Performance Tuning Tips

### 1. Database Optimization
```sql
-- Add indexes for common queries
CREATE INDEX idx_tasks_status_created ON tasks(status, created_at);
CREATE INDEX idx_tasks_priority_status ON tasks(priority, status);
```

### 2. Worker Tuning
- **High throughput**: Increase `WORKER_COUNT` and `PREFETCH_COUNT`
- **Low latency**: Decrease `PREFETCH_COUNT` to 1
- **High priority tasks**: Use separate worker pools per priority

### 3. RabbitMQ Tuning
- Monitor queue depth in RabbitMQ UI
- If queues are growing, add more workers
- If queues are empty, reduce worker count

---

## 🐛 Debugging Tips

### Check Retry Queue Status
```bash
# RabbitMQ Management API
curl -u taskflow:taskflow123 \
  http://localhost:15672/api/queues/%2F/taskflow.retry.5000ms | jq '.messages'
```

### Find Stuck Tasks
```bash
# Tasks processing for >5 minutes
curl "http://localhost:8080/api/tasks?status=PROCESSING" | jq '.tasks[] | select(.started_at < (now - 300))'
```

### Analyze Failure Patterns
```bash
# Get all DLQ tasks
curl "http://localhost:8080/api/tasks?status=DEAD_LETTER&limit=50" | jq '.tasks[] | {id, type, error, retry_count}'
```

---

## 🎯 Next Steps

1. ✅ **Test all new features** - Priority, retries, metrics
2. ✅ **Collect baseline metrics** - Run for 30 minutes, gather numbers
3. ✅ **Load test** - Push to 1000 tasks/min, measure performance
4. 📝 **Document findings** - Note any issues or optimizations needed
5. 🚀 **Build dashboard** - Visualize metrics with React (Week 3)

---

**You now have a production-grade task queue with:**
- ✅ Exponential backoff retry logic
- ✅ Priority-based processing
- ✅ Real-time performance metrics
- ✅ Comprehensive error tracking
- ✅ Scalable worker architecture

**Ready for your resume!** 🎉