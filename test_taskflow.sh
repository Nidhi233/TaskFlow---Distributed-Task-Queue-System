#!/bin/bash

# TaskFlow Testing Script
# This script tests all features of the task queue system

set -e

API_URL="http://localhost:8080"
GREEN='\033[0;32m'
BLUE='\033[0;34m'
RED='\033[0;31m'
NC='\033[0m' # No Color

echo -e "${BLUE}=== TaskFlow Testing Script ===${NC}\n"

# Test 1: Health Check
echo -e "${GREEN}Test 1: Health Check${NC}"
curl -s $API_URL/health | jq
echo -e "\n"

# Test 2: Create Low Priority Tasks
echo -e "${GREEN}Test 2: Creating 5 Low Priority Tasks${NC}"
for i in {1..5}; do
  response=$(curl -s -X POST $API_URL/api/tasks \
    -H "Content-Type: application/json" \
    -d "{
      \"type\": \"send-email\",
      \"priority\": 2,
      \"payload\": {
        \"to\": \"low$i@example.com\",
        \"subject\": \"Low Priority Task $i\",
        \"body\": \"This is a low priority task\"
      }
    }")
  task_id=$(echo $response | jq -r '.id')
  echo "Created task $task_id (low priority)"
done
echo -e "\n"

# Test 3: Create High Priority Tasks
echo -e "${GREEN}Test 3: Creating 5 High Priority Tasks${NC}"
for i in {1..5}; do
  response=$(curl -s -X POST $API_URL/api/tasks \
    -H "Content-Type: application/json" \
    -d "{
      \"type\": \"send-email\",
      \"priority\": 10,
      \"payload\": {
        \"to\": \"high$i@example.com\",
        \"subject\": \"URGENT: High Priority Task $i\",
        \"body\": \"This is a high priority task\"
      }
    }")
  task_id=$(echo $response | jq -r '.id')
  echo "Created task $task_id (high priority)"
done
echo -e "\n"

# Test 4: Create Different Task Types
echo -e "${GREEN}Test 4: Creating Different Task Types${NC}"

# Image processing task
curl -s -X POST $API_URL/api/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "type": "process-image",
    "priority": 7,
    "payload": {
      "url": "https://example.com/photo.jpg",
      "width": 1920,
      "height": 1080
    }
  }' | jq '.id'
echo "Created image processing task"

# Webhook task
curl -s -X POST $API_URL/api/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "type": "webhook-call",
    "priority": 5,
    "payload": {
      "url": "https://webhook.site/unique-url",
      "method": "POST",
      "headers": {"Content-Type": "application/json"},
      "body": {"event": "test", "timestamp": "2025-12-07"}
    }
  }' | jq '.id'
echo "Created webhook task"

# Report generation task
curl -s -X POST $API_URL/api/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "type": "generate-report",
    "priority": 8,
    "payload": {
      "type": "sales",
      "format": "pdf",
      "data": {
        "month": "December",
        "year": 2025,
        "region": "North America"
      }
    }
  }' | jq '.id'
echo "Created report generation task"
echo -e "\n"

# Wait for processing
echo -e "${BLUE}Waiting 5 seconds for tasks to process...${NC}"
sleep 5

# Test 5: Check Task Statistics
echo -e "\n${GREEN}Test 5: Task Statistics${NC}"
curl -s $API_URL/api/stats | jq
echo -e "\n"

# Test 6: Check Performance Metrics
echo -e "${GREEN}Test 6: Performance Metrics${NC}"
curl -s $API_URL/api/metrics | jq
echo -e "\n"

# Test 7: List Pending Tasks
echo -e "${GREEN}Test 7: List Pending Tasks${NC}"
curl -s "$API_URL/api/tasks?status=PENDING&limit=5" | jq '.tasks[] | {id, type, priority, status}'
echo -e "\n"

# Test 8: List Successful Tasks
echo -e "${GREEN}Test 8: List Successful Tasks${NC}"
curl -s "$API_URL/api/tasks?status=SUCCESS&limit=5" | jq '.tasks[] | {id, type, priority, status, processed_at}'
echo -e "\n"

# Test 9: Check for Failed Tasks
echo -e "${GREEN}Test 9: Check Failed/Retrying Tasks${NC}"
retrying=$(curl -s "$API_URL/api/tasks?status=RETRYING")
dlq=$(curl -s "$API_URL/api/tasks?status=DEAD_LETTER")

retrying_count=$(echo $retrying | jq '.count')
dlq_count=$(echo $dlq | jq '.count')

echo "Retrying tasks: $retrying_count"
echo "DLQ tasks: $dlq_count"

if [ "$retrying_count" -gt 0 ]; then
  echo -e "\nRetrying tasks details:"
  echo $retrying | jq '.tasks[] | {id, type, retry_count, next_retry_at, last_error}'
fi

if [ "$dlq_count" -gt 0 ]; then
  echo -e "\nDLQ tasks details:"
  echo $dlq | jq '.tasks[] | {id, type, retry_count, error}'
fi
echo -e "\n"

# Test 10: Get Specific Task Details
echo -e "${GREEN}Test 10: Get Task Details (Task ID 1)${NC}"
curl -s $API_URL/api/tasks/1 | jq
echo -e "\n"

# Test 11: Load Test (Optional)
echo -e "${GREEN}Test 11: Mini Load Test (50 tasks)${NC}"
echo "Creating 50 tasks rapidly..."
for i in {1..50}; do
  curl -s -X POST $API_URL/api/tasks \
    -H "Content-Type: application/json" \
    -d "{
      \"type\": \"send-email\",
      \"priority\": $((RANDOM % 10 + 1)),
      \"payload\": {
        \"to\": \"load$i@test.com\",
        \"subject\": \"Load Test $i\",
        \"body\": \"Testing throughput\"
      }
    }" > /dev/null &

  # Rate limit: batch every 10 requests
  if (( i % 10 == 0 )); then
    wait
    sleep 0.5
  fi
done
wait

echo "Load test complete! Waiting 10 seconds for processing..."
sleep 10

# Check metrics after load test
echo -e "\n${GREEN}Metrics After Load Test:${NC}"
curl -s $API_URL/api/metrics | jq '{
  tasks_processed,
  tasks_succeeded,
  tasks_failed,
  success_rate,
  tasks_per_minute,
  avg_processing_time_ms,
  p99_processing_time_ms,
  active_workers
}'
echo -e "\n"

# Test 12: Retry Failed Task
echo -e "${GREEN}Test 12: Retry Failed Task (if any)${NC}"
failed_task_id=$(curl -s "$API_URL/api/tasks?status=DEAD_LETTER&limit=1" | jq -r '.tasks[0].id')

if [ "$failed_task_id" != "null" ] && [ -n "$failed_task_id" ]; then
  echo "Retrying task $failed_task_id"
  curl -s -X POST "$API_URL/api/tasks/$failed_task_id/retry" | jq '{id, status, retry_count}'
else
  echo "No failed tasks to retry"
fi
echo -e "\n"

# Final Summary
echo -e "${BLUE}=== Test Summary ===${NC}"
curl -s $API_URL/api/stats | jq
echo -e "\n${GREEN}All tests completed!${NC}"

# Print useful commands
echo -e "\n${BLUE}=== Useful Commands ===${NC}"
echo "Monitor metrics:  watch -n 2 'curl -s $API_URL/api/metrics | jq'"
echo "View RabbitMQ UI: open http://localhost:15672 (login: taskflow/taskflow123)"
echo "List all tasks:   curl -s $API_URL/api/tasks | jq"
echo "Check DLQ:        curl -s '$API_URL/api/tasks?status=DEAD_LETTER' | jq"