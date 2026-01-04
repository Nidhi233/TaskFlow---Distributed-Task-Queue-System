#!/bin/bash

# Test script for task scheduling functionality
# This script tests both one-time scheduled tasks and recurring (cron) tasks

API_URL="${API_URL:-http://localhost:8080}"
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Check if jq is available
if command -v jq &> /dev/null; then
    USE_JQ=true
else
    USE_JQ=false
    echo -e "${YELLOW}⚠️  jq not found. Using basic JSON parsing. Install jq for better results.${NC}"
    echo ""
fi

echo -e "${GREEN}🧪 Task Scheduling Test Suite${NC}"
echo "=================================="
echo ""

# Function to print test result
print_result() {
    if [ $1 -eq 0 ]; then
        echo -e "${GREEN}✅ $2${NC}"
    else
        echo -e "${RED}❌ $2${NC}"
    fi
}

# Function to extract JSON value
extract_json() {
    local json="$1"
    local key="$2"
    
    if [ "$USE_JQ" = true ]; then
        echo "$json" | jq -r ".$key // empty"
    else
        # Fallback to grep - more robust pattern
        echo "$json" | grep -o "\"$key\":[^,}]*" | sed "s/\"$key\"://" | sed 's/"//g' | sed 's/^[[:space:]]*//' | sed 's/[[:space:]]*$//'
    fi
}

# Function to check API health
check_api() {
    local health=$(curl -s "${API_URL}/health" 2>/dev/null)
    if [ -z "$health" ]; then
        echo -e "${RED}❌ API is not responding at ${API_URL}${NC}"
        echo "   Please ensure the API service is running: go run ./cmd/api/main.go"
        exit 1
    fi
    echo -e "${GREEN}✓ API is responding${NC}"
}

# Check API health first
echo -e "${BLUE}Checking API health...${NC}"
check_api
echo ""

# Test 1: Create a task scheduled for 30 seconds from now
echo -e "${YELLOW}Test 1: One-time scheduled task (30 seconds from now)${NC}"
SCHEDULED_TIME=$(date -u -v+30S +"%Y-%m-%dT%H:%M:%SZ" 2>/dev/null || date -u -d "+30 seconds" +"%Y-%m-%dT%H:%M:%SZ" 2>/dev/null || python3 -c "from datetime import datetime, timedelta; print((datetime.utcnow() + timedelta(seconds=30)).strftime('%Y-%m-%dT%H:%M:%SZ'))")

RESPONSE=$(curl -s -w "\nHTTP_CODE:%{http_code}" -X POST "${API_URL}/api/tasks" \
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

HTTP_CODE=$(echo "$RESPONSE" | grep "HTTP_CODE:" | cut -d: -f2)
RESPONSE_BODY=$(echo "$RESPONSE" | sed '/HTTP_CODE:/d')

if [ "$HTTP_CODE" != "201" ] && [ "$HTTP_CODE" != "200" ]; then
    echo -e "${RED}❌ API returned HTTP $HTTP_CODE${NC}"
    echo "Response: $RESPONSE_BODY"
    TASK_ID=""
    STATUS=""
else
    TASK_ID=$(extract_json "$RESPONSE_BODY" "id")
    STATUS=$(extract_json "$RESPONSE_BODY" "status")
    
    if [ -z "$TASK_ID" ]; then
        echo -e "${RED}❌ Failed to extract task ID from response${NC}"
        echo "Response: $RESPONSE_BODY"
    fi
    
    if [ "$STATUS" = "SCHEDULED" ]; then
        print_result 0 "Task created with SCHEDULED status (ID: $TASK_ID)"
        echo "  Scheduled for: $SCHEDULED_TIME"
    else
        print_result 1 "Task status should be SCHEDULED, got: '$STATUS'"
        echo "  Full response: $RESPONSE_BODY"
    fi
fi

echo ""

# Test 2: Verify task is not in queue immediately
if [ -n "$TASK_ID" ] && [ -n "$STATUS" ]; then
    echo -e "${YELLOW}Test 2: Verify scheduled task is not queued immediately${NC}"
    TASK_DETAILS=$(curl -s "${API_URL}/api/tasks/${TASK_ID}")
    CURRENT_STATUS=$(extract_json "$TASK_DETAILS" "status")
    
    if [ "$CURRENT_STATUS" = "SCHEDULED" ]; then
        print_result 0 "Task remains in SCHEDULED status (not queued yet)"
    else
        print_result 1 "Task should be SCHEDULED, got: '$CURRENT_STATUS'"
        if [ -z "$CURRENT_STATUS" ]; then
            echo "  Response: $TASK_DETAILS"
        fi
    fi
else
    echo -e "${YELLOW}Test 2: Skipped (no valid task ID from Test 1)${NC}"
fi

echo ""

# Test 3: Create a recurring task with cron expression
echo -e "${YELLOW}Test 3: Recurring task with cron expression (every minute)${NC}"
RESPONSE2=$(curl -s -w "\nHTTP_CODE:%{http_code}" -X POST "${API_URL}/api/tasks" \
  -H "Content-Type: application/json" \
  -d "{
    \"type\": \"webhook-call\",
    \"payload\": {
      \"url\": \"https://example.com/webhook\",
      \"method\": \"POST\",
      \"body\": {\"message\": \"Recurring task\"}
    },
    \"cron_expression\": \"* * * * *\"
  }")

HTTP_CODE2=$(echo "$RESPONSE2" | grep "HTTP_CODE:" | cut -d: -f2)
RESPONSE_BODY2=$(echo "$RESPONSE2" | sed '/HTTP_CODE:/d')

if [ "$HTTP_CODE2" != "201" ] && [ "$HTTP_CODE2" != "200" ]; then
    echo -e "${RED}❌ API returned HTTP $HTTP_CODE2${NC}"
    echo "Response: $RESPONSE_BODY2"
    TASK_ID2=""
    STATUS2=""
    CRON=""
else
    TASK_ID2=$(extract_json "$RESPONSE_BODY2" "id")
    STATUS2=$(extract_json "$RESPONSE_BODY2" "status")
    CRON=$(extract_json "$RESPONSE_BODY2" "cron_expression")
    
    if [ "$STATUS2" = "SCHEDULED" ] && [ "$CRON" = "* * * * *" ]; then
        print_result 0 "Recurring task created with SCHEDULED status (ID: $TASK_ID2)"
        echo "  Cron expression: $CRON"
    else
        print_result 1 "Recurring task creation failed. Status: '$STATUS2', Cron: '$CRON'"
        echo "  Full response: $RESPONSE_BODY2"
    fi
fi

echo ""

# Test 4: Create immediate task (should be PENDING and queued)
echo -e "${YELLOW}Test 4: Immediate task (should be PENDING and queued)${NC}"
RESPONSE3=$(curl -s -w "\nHTTP_CODE:%{http_code}" -X POST "${API_URL}/api/tasks" \
  -H "Content-Type: application/json" \
  -d "{
    \"type\": \"process-image\",
    \"payload\": {
      \"url\": \"https://example.com/image.jpg\",
      \"width\": 800,
      \"height\": 600
    }
  }")

HTTP_CODE3=$(echo "$RESPONSE3" | grep "HTTP_CODE:" | cut -d: -f2)
RESPONSE_BODY3=$(echo "$RESPONSE3" | sed '/HTTP_CODE:/d')

if [ "$HTTP_CODE3" != "201" ] && [ "$HTTP_CODE3" != "200" ]; then
    echo -e "${RED}❌ API returned HTTP $HTTP_CODE3${NC}"
    echo "Response: $RESPONSE_BODY3"
    TASK_ID3=""
    STATUS3=""
else
    TASK_ID3=$(extract_json "$RESPONSE_BODY3" "id")
    STATUS3=$(extract_json "$RESPONSE_BODY3" "status")
    
    if [ "$STATUS3" = "PENDING" ]; then
        print_result 0 "Immediate task created with PENDING status (ID: $TASK_ID3)"
    else
        print_result 1 "Immediate task should be PENDING, got: '$STATUS3'"
        echo "  Full response: $RESPONSE_BODY3"
    fi
fi

echo ""

# Test 5: List scheduled tasks
echo -e "${YELLOW}Test 5: List scheduled tasks${NC}"
SCHEDULED_TASKS=$(curl -s "${API_URL}/api/tasks?status=SCHEDULED")

if [ "$USE_JQ" = true ]; then
    TASK_COUNT=$(echo "$SCHEDULED_TASKS" | jq '.tasks | length' 2>/dev/null || echo "0")
else
    # Count task IDs in the response
    TASK_COUNT=$(echo "$SCHEDULED_TASKS" | grep -o '"id":[0-9]*' | wc -l | tr -d ' ')
fi

if [ -z "$TASK_COUNT" ] || [ "$TASK_COUNT" = "0" ]; then
    TASK_COUNT=0
fi

if [ "$TASK_COUNT" -ge 2 ]; then
    print_result 0 "Found $TASK_COUNT scheduled tasks"
else
    print_result 1 "Expected at least 2 scheduled tasks, found: $TASK_COUNT"
    if [ "$TASK_COUNT" -eq 0 ]; then
        echo "  Response: $SCHEDULED_TASKS"
    fi
fi

echo ""

# Test 6: Wait and check if scheduled task becomes PENDING (requires scheduler running)
if [ -n "$TASK_ID" ] && [ -n "$STATUS" ]; then
    echo -e "${YELLOW}Test 6: Wait and check if scheduled task is processed${NC}"
    echo "  (This test requires the scheduler service to be running)"
    echo "  Waiting 40 seconds (scheduler checks every 30s)..."
    sleep 40
    
    # Check multiple times to account for scheduler timing
    MAX_CHECKS=6
    CHECK_INTERVAL=5
    STATUS_AFTER=""
    
    for i in $(seq 1 $MAX_CHECKS); do
        TASK_DETAILS_AFTER=$(curl -s "${API_URL}/api/tasks/${TASK_ID}")
        STATUS_AFTER=$(extract_json "$TASK_DETAILS_AFTER" "status")
        
        if [ "$STATUS_AFTER" = "PENDING" ] || [ "$STATUS_AFTER" = "PROCESSING" ] || [ "$STATUS_AFTER" = "SUCCESS" ]; then
            print_result 0 "Scheduled task was processed. Status: $STATUS_AFTER"
            break
        fi
        
        if [ $i -lt $MAX_CHECKS ]; then
            echo "  Check $i/$MAX_CHECKS: Status is still '$STATUS_AFTER', waiting ${CHECK_INTERVAL}s..."
            sleep $CHECK_INTERVAL
        fi
    done
    
    if [ "$STATUS_AFTER" = "SCHEDULED" ]; then
        print_result 1 "Scheduled task was not processed. Current status: '$STATUS_AFTER'"
        echo "  Note: If status is still SCHEDULED, the scheduler service may not be running"
        echo "  Start scheduler: go run ./cmd/scheduler/main.go"
        echo "  Or check manually: curl ${API_URL}/api/tasks/${TASK_ID}"
    fi
else
    echo -e "${YELLOW}Test 6: Skipped (no valid task ID from Test 1)${NC}"
fi

echo ""
echo -e "${GREEN}=================================="
echo "Test Summary"
echo "==================================${NC}"
echo ""
echo "To verify scheduling is working:"
echo "1. Ensure the scheduler service is running: go run ./cmd/scheduler/main.go"
echo "2. Check scheduler logs for messages like:"
echo "   - '📅 Found X scheduled tasks due for execution'"
if [ -n "$TASK_ID" ]; then
    echo "3. Monitor task status via: curl ${API_URL}/api/tasks/${TASK_ID}"
fi
echo "4. Check database directly:"
echo "   SELECT id, status, scheduled_for, cron_expression FROM tasks WHERE status = 'SCHEDULED';"
echo ""
echo "Expected behavior:"
echo "- Scheduled tasks should have status 'SCHEDULED'"
echo "- Scheduler should find tasks where scheduled_for <= now"
echo "- Scheduler should change status to 'PENDING' and queue them"
echo "- Recurring tasks should create new instances based on cron expression"
echo ""

