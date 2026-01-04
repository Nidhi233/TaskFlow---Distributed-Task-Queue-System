# Testing Task Scheduling

This guide explains how to test and verify that task scheduling is working correctly.

## Prerequisites

1. **API service** must be running (`./cmd/api`)
2. **Scheduler service** must be running (`./cmd/scheduler`) - **This is critical!**
3. **Worker service** must be running (`./cmd/worker`)
4. **Database and RabbitMQ** must be running

## Quick Test Steps

### 1. Start All Services

```bash
# Terminal 1: Start API
go run ./cmd/api/main.go

# Terminal 2: Start Worker
go run ./cmd/worker/main.go

# Terminal 3: Start Scheduler (IMPORTANT!)
go run ./cmd/scheduler/main.go
```

### 2. Create a Scheduled Task

Create a task scheduled for 30 seconds from now:

```bash
# Calculate time 30 seconds from now (macOS)
SCHEDULED_TIME=$(date -u -v+30S +"%Y-%m-%dT%H:%M:%SZ")

# Or on Linux
SCHEDULED_TIME=$(date -u -d "+30 seconds" +"%Y-%m-%dT%H:%M:%SZ")

# Create the task
curl -X POST http://localhost:8080/api/tasks \
  -H "Content-Type: application/json" \
  -d "{
    \"type\": \"send-email\",
    \"payload\": {
      \"to\": \"test@example.com\",
      \"subject\": \"Scheduled Email\",
      \"body\": \"This is a scheduled task\"
    },
    \"scheduled_for\": \"${SCHEDULED_TIME}\"
  }"
```

**Expected Response:**
- Status should be `"SCHEDULED"` (not `"PENDING"`)
- `scheduled_for` field should contain the future timestamp
- Task should NOT be queued immediately

### 3. Verify Task Status

Check the task status immediately:

```bash
# Replace TASK_ID with the ID from step 2
curl http://localhost:8080/api/tasks/TASK_ID
```

**Expected:** Status should be `"SCHEDULED"`

### 4. Wait and Check Again

Wait 35 seconds, then check the task again:

```bash
sleep 35
curl http://localhost:8080/api/tasks/TASK_ID
```

**Expected:** 
- Status should change to `"PENDING"`, `"PROCESSING"`, or `"SUCCESS"`
- Check scheduler logs - you should see: `"📅 Found 1 scheduled tasks due for execution"`
- Check worker logs - you should see the task being processed

### 5. Test Recurring Tasks (Cron)

Create a recurring task that runs every minute:

```bash
curl -X POST http://localhost:8080/api/tasks \
  -H "Content-Type: application/json" \
  -d "{
    \"type\": \"webhook-call\",
    \"payload\": {
      \"url\": \"https://example.com/webhook\",
      \"method\": \"POST\",
      \"body\": {\"message\": \"Recurring task\"}
    },
    \"cron_expression\": \"* * * * *\"
  }"
```

**Supported Cron Formats:**
- `* * * * *` - Every minute
- `*/5 * * * *` - Every 5 minutes
- `* */2 * * *` - Every 2 hours
- `0 * * * *` - Every hour at minute 0
- `0 0 * * *` - Every day at midnight
- `@daily` - Every day at midnight
- `@hourly` - Every hour
- `@weekly` - Every week
- `@monthly` - Every month
- `*/10` - Every 10 minutes (short form)
- `every 5 minutes` - Every 5 minutes (natural language)

**Expected:**
- Status should be `"SCHEDULED"`
- `cron_expression` should be `"* * * * *"`
- Scheduler should create new task instances every minute

## Automated Test Script

Run the automated test script:

```bash
./scripts/test_scheduling.sh
```

This script will:
1. Create a scheduled task
2. Verify it's not queued immediately
3. Create a recurring task
4. Create an immediate task
5. List scheduled tasks
6. Wait and verify the scheduled task was processed

## How to Verify It's Working

### ✅ Signs It's Working:

1. **Task Creation:**
   - Tasks with `scheduled_for` in the future get status `"SCHEDULED"`
   - Tasks with `cron_expression` get status `"SCHEDULED"`
   - Immediate tasks get status `"PENDING"` and are queued immediately

2. **Scheduler Logs:**
   ```
   📅 Found 1 scheduled tasks due for execution
   ✅ Queued scheduled task 123 (type: send-email)
   ```

3. **Task Status Changes:**
   - `SCHEDULED` → `PENDING` → `PROCESSING` → `SUCCESS`
   - This happens automatically when `scheduled_for` time arrives

4. **Database Query:**
   ```sql
   -- Check scheduled tasks
   SELECT id, status, scheduled_for, cron_expression, created_at 
   FROM tasks 
   WHERE status = 'SCHEDULED';
   
   -- Check if tasks are being processed
   SELECT id, status, scheduled_for, processed_at 
   FROM tasks 
   WHERE scheduled_for IS NOT NULL 
   ORDER BY scheduled_for DESC;
   ```

### ❌ Common Issues:

1. **Task stays in SCHEDULED status:**
   - **Problem:** Scheduler service is not running
   - **Solution:** Start `./cmd/scheduler/main.go`

2. **Task is created as PENDING instead of SCHEDULED:**
   - **Problem:** `scheduled_for` time is in the past or handler logic issue
   - **Solution:** Ensure `scheduled_for` is in the future

3. **Scheduler not finding tasks:**
   - **Problem:** Database query issue or timezone mismatch
   - **Solution:** Check `FindScheduledTasksDue()` in `postgres.go`

4. **Recurring tasks not creating new instances:**
   - **Problem:** Cron parser issue or scheduler logic
   - **Solution:** Check scheduler logs and cron expression format

## Monitoring

### Check Scheduler Activity:
```bash
# Watch scheduler logs for activity every 30 seconds
# Scheduler checks every 30 seconds by default
```

### Check Task Status via API:
```bash
# List all scheduled tasks
curl http://localhost:8080/api/tasks?status=SCHEDULED

# Get specific task
curl http://localhost:8080/api/tasks/TASK_ID
```

### Database Monitoring:
```sql
-- Count tasks by status
SELECT status, COUNT(*) 
FROM tasks 
GROUP BY status;

-- Find tasks scheduled in next hour
SELECT id, status, scheduled_for 
FROM tasks 
WHERE scheduled_for BETWEEN NOW() AND NOW() + INTERVAL '1 hour'
ORDER BY scheduled_for;
```

## Expected Behavior Summary

| Scenario | Initial Status | After Scheduler Runs | Notes |
|----------|---------------|---------------------|-------|
| Task with `scheduled_for` in future | `SCHEDULED` | `PENDING` (when due) | Not queued until scheduled time |
| Task with `cron_expression` | `SCHEDULED` | Creates new instances | Parent stays `SCHEDULED` |
| Task without scheduling | `PENDING` | `PENDING` → `PROCESSING` | Queued immediately |
| Task with past `scheduled_for` | `PENDING` | `PENDING` | Treated as immediate |

## Troubleshooting

If scheduling isn't working:

1. **Verify scheduler is running:**
   ```bash
   ps aux | grep scheduler
   ```

2. **Check scheduler logs for errors:**
   - Look for database connection errors
   - Look for queue publishing errors

3. **Verify database has correct data:**
   ```sql
   SELECT id, status, scheduled_for, cron_expression 
   FROM tasks 
   WHERE id = YOUR_TASK_ID;
   ```

4. **Check timezone issues:**
   - Ensure `scheduled_for` times are in UTC
   - Database should store times in UTC

5. **Test scheduler manually:**
   - Check if `FindScheduledTasksDue()` returns correct tasks
   - Verify tasks have `scheduled_for <= NOW()`

