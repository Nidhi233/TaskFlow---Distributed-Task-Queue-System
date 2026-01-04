#!/bin/bash

# Monitor a task's status changes
# Usage: ./scripts/monitor_task.sh TASK_ID [interval_seconds]

API_URL="${API_URL:-http://localhost:8080}"
TASK_ID="$1"
INTERVAL="${2:-5}"

if [ -z "$TASK_ID" ]; then
    echo "Usage: $0 TASK_ID [interval_seconds]"
    echo "Example: $0 1589 5"
    exit 1
fi

GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

echo -e "${BLUE}Monitoring task $TASK_ID (checking every ${INTERVAL}s)${NC}"
echo "Press Ctrl+C to stop"
echo ""

PREV_STATUS=""

while true; do
    RESPONSE=$(curl -s "${API_URL}/api/tasks/${TASK_ID}")
    
    if command -v jq &> /dev/null; then
        STATUS=$(echo "$RESPONSE" | jq -r '.status // "ERROR"')
        SCHEDULED_FOR=$(echo "$RESPONSE" | jq -r '.scheduled_for // "N/A"')
        PROCESSED_AT=$(echo "$RESPONSE" | jq -r '.processed_at // "N/A"')
        ERROR=$(echo "$RESPONSE" | jq -r '.error // ""')
    else
        STATUS=$(echo "$RESPONSE" | grep -o '"status":"[^"]*"' | cut -d'"' -f4)
        SCHEDULED_FOR=$(echo "$RESPONSE" | grep -o '"scheduled_for":"[^"]*"' | cut -d'"' -f4)
        PROCESSED_AT=$(echo "$RESPONSE" | grep -o '"processed_at":"[^"]*"' | cut -d'"' -f4)
    fi
    
    TIMESTAMP=$(date '+%H:%M:%S')
    
    if [ "$STATUS" != "$PREV_STATUS" ]; then
        case "$STATUS" in
            "SCHEDULED")
                echo -e "[$TIMESTAMP] ${YELLOW}Status: SCHEDULED${NC} (scheduled for: $SCHEDULED_FOR)"
                ;;
            "PENDING")
                echo -e "[$TIMESTAMP] ${BLUE}Status: PENDING${NC} (queued, waiting for worker)"
                ;;
            "PROCESSING")
                echo -e "[$TIMESTAMP] ${BLUE}Status: PROCESSING${NC} (being processed by worker)"
                ;;
            "SUCCESS")
                echo -e "[$TIMESTAMP] ${GREEN}Status: SUCCESS${NC} (completed at: $PROCESSED_AT)"
                echo ""
                echo -e "${GREEN}✅ Task completed successfully!${NC}"
                break
                ;;
            "FAILED"|"RETRYING")
                echo -e "[$TIMESTAMP] ${YELLOW}Status: $STATUS${NC}"
                if [ -n "$ERROR" ]; then
                    echo "  Error: $ERROR"
                fi
                ;;
            "DEAD_LETTER")
                echo -e "[$TIMESTAMP] ${YELLOW}Status: DEAD_LETTER${NC} (moved to DLQ after max retries)"
                break
                ;;
            *)
                echo -e "[$TIMESTAMP] Status: $STATUS"
                ;;
        esac
        PREV_STATUS="$STATUS"
    else
        # Show a dot to indicate we're still monitoring
        echo -n "."
    fi
    
    sleep "$INTERVAL"
done

