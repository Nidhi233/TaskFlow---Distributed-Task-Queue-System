#!/bin/bash

# Script to stop recurring tasks
# This will set recurring tasks to DEAD_LETTER status to prevent new instances

API_URL="${API_URL:-http://localhost:8080}"
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
BLUE='\033[0;34m'
NC='\033[0m'

echo -e "${BLUE}🛑 Stop Recurring Tasks${NC}"
echo "================================"
echo ""

# Check if jq is available
if ! command -v jq &> /dev/null; then
    echo -e "${YELLOW}⚠️  jq not found. Install it for better output: brew install jq${NC}"
    USE_JQ=false
else
    USE_JQ=true
fi

# List all recurring tasks
echo -e "${YELLOW}Finding recurring tasks...${NC}"
RECURRING_TASKS=$(curl -s "${API_URL}/api/tasks?status=SCHEDULED")

if [ "$USE_JQ" = true ]; then
    TASK_COUNT=$(echo "$RECURRING_TASKS" | jq '.tasks | map(select(.cron_expression != "" and .cron_expression != null)) | length')
    echo "Found $TASK_COUNT recurring tasks"
    echo ""
    echo "Recurring tasks:"
    echo "$RECURRING_TASKS" | jq -r '.tasks[] | select(.cron_expression != "" and .cron_expression != null) | "  ID: \(.id) | Cron: \(.cron_expression) | Status: \(.status)"'
else
    echo "Recurring tasks (with cron_expression):"
    echo "$RECURRING_TASKS" | grep -A 5 -B 5 "cron_expression"
fi

echo ""
echo -e "${YELLOW}Options to stop recurring tasks:${NC}"
echo "1. Delete recurring tasks via API (if DELETE endpoint exists)"
echo "2. Set status to DEAD_LETTER via database"
echo "3. Clear cron_expression via database"
echo ""
echo -e "${BLUE}Database SQL commands:${NC}"
echo ""
echo "# Option 1: Set recurring tasks to DEAD_LETTER (stops scheduler from finding them)"
echo "UPDATE tasks SET status = 'DEAD_LETTER' WHERE cron_expression != '' AND cron_expression IS NOT NULL;"
echo ""
echo "# Option 2: Clear cron_expression (stops them from being recurring)"
echo "UPDATE tasks SET cron_expression = '' WHERE cron_expression != '' AND cron_expression IS NOT NULL;"
echo ""
echo "# Option 3: Delete recurring tasks (soft delete)"
echo "UPDATE tasks SET deleted_at = NOW() WHERE cron_expression != '' AND cron_expression IS NOT NULL;"
echo ""
echo -e "${YELLOW}To run SQL commands:${NC}"
echo "  psql YOUR_DATABASE_URL -c \"UPDATE tasks SET status = 'DEAD_LETTER' WHERE cron_expression != '' AND cron_expression IS NOT NULL;\""
echo ""
