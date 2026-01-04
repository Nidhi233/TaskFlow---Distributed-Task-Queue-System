#!/bin/bash

# Quick manual test for scheduling - shows raw API responses

API_URL="${API_URL:-http://localhost:8080}"

echo "🧪 Quick Scheduling Test"
echo "======================"
echo ""

# Check API health
echo "1. Checking API health..."
HEALTH=$(curl -s "${API_URL}/health")
echo "Response: $HEALTH"
echo ""

# Create scheduled task
echo "2. Creating scheduled task (30 seconds from now)..."
SCHEDULED_TIME=$(date -u -v+30S +"%Y-%m-%dT%H:%M:%SZ" 2>/dev/null || date -u -d "+30 seconds" +"%Y-%m-%dT%H:%M:%SZ" 2>/dev/null || python3 -c "from datetime import datetime, timedelta; print((datetime.utcnow() + timedelta(seconds=30)).strftime('%Y-%m-%dT%H:%M:%SZ'))")

echo "Scheduled time: $SCHEDULED_TIME"
echo ""

RESPONSE=$(curl -s -X POST "${API_URL}/api/tasks" \
  -H "Content-Type: application/json" \
  -d "{
    \"type\": \"send-email\",
    \"payload\": {
      \"to\": \"test@example.com\",
      \"subject\": \"Scheduled Email\",
      \"body\": \"This email was scheduled\"
    },
    \"scheduled_for\": \"${SCHEDULED_TIME}\"
  }")

echo "API Response:"
echo "$RESPONSE" | python3 -m json.tool 2>/dev/null || echo "$RESPONSE"
echo ""

# Extract task ID if possible
if command -v jq &> /dev/null; then
    TASK_ID=$(echo "$RESPONSE" | jq -r '.id // empty')
    STATUS=$(echo "$RESPONSE" | jq -r '.status // empty')
    
    if [ -n "$TASK_ID" ] && [ "$TASK_ID" != "null" ]; then
        echo "Task ID: $TASK_ID"
        echo "Status: $STATUS"
        echo ""
        echo "3. Fetching task details..."
        TASK_DETAILS=$(curl -s "${API_URL}/api/tasks/${TASK_ID}")
        echo "$TASK_DETAILS" | python3 -m json.tool 2>/dev/null || echo "$TASK_DETAILS"
    fi
else
    echo "Install 'jq' for better JSON parsing: brew install jq"
fi

echo ""
echo "Expected: status should be 'SCHEDULED'"

