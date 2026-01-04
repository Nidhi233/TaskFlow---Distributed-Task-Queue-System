#!/bin/bash

# Stop a specific recurring task by ID
# Usage: ./scripts/stop_recurring_task.sh TASK_ID

API_URL="${API_URL:-http://localhost:8080}"
TASK_ID="$1"

if [ -z "$TASK_ID" ]; then
    echo "Usage: $0 TASK_ID"
    echo "Example: $0 1958"
    exit 1
fi

GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m'

echo -e "${YELLOW}Stopping recurring task $TASK_ID...${NC}"

# Get task details
TASK=$(curl -s "${API_URL}/api/tasks/${TASK_ID}")

if command -v jq &> /dev/null; then
    CRON=$(echo "$TASK" | jq -r '.cron_expression // ""')
    STATUS=$(echo "$TASK" | jq -r '.status // ""')
    
    if [ -z "$CRON" ] || [ "$CRON" = "null" ]; then
        echo -e "${RED}❌ Task $TASK_ID is not a recurring task (no cron_expression)${NC}"
        exit 1
    fi
    
    echo "  Cron expression: $CRON"
    echo "  Current status: $STATUS"
else
    echo "$TASK"
fi

echo ""
echo -e "${YELLOW}To stop this recurring task, run one of these SQL commands:${NC}"
echo ""
echo "# Option 1: Set to DEAD_LETTER (recommended)"
echo "UPDATE tasks SET status = 'DEAD_LETTER' WHERE id = $TASK_ID;"
echo ""
echo "# Option 2: Clear cron_expression"
echo "UPDATE tasks SET cron_expression = '' WHERE id = $TASK_ID;"
echo ""
echo "# Option 3: Also stop all child instances"
echo "UPDATE tasks SET status = 'DEAD_LETTER' WHERE parent_task_id = $TASK_ID OR id = $TASK_ID;"
echo ""
