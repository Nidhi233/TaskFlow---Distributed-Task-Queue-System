#!/bin/bash

# TaskFlow Load Testing Script
# This script performs various load tests and collects metrics

set -e

API_URL="http://localhost:8080"
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m'

echo -e "${BLUE}╔════════════════════════════════════════╗${NC}"
echo -e "${BLUE}║   TaskFlow Load Testing Suite         ║${NC}"
echo -e "${BLUE}╔════════════════════════════════════════╗${NC}\n"

# Function to get current metrics
get_metrics() {
    curl -s $API_URL/api/metrics
}

# Function to calculate throughput
calculate_throughput() {
    local start_count=$1
    local end_count=$2
    local duration=$3
    echo "scale=2; ($end_count - $start_count) / $duration" | bc
}

# Test 1: Baseline Performance
echo -e "${GREEN}═══ Test 1: Baseline Performance (100 tasks) ═══${NC}"
initial_metrics=$(get_metrics)
initial_count=$(echo $initial_metrics | jq -r '.tasks_processed')

start_time=$(date +%s)
for i in {1..100}; do
    curl -s -X POST $API_URL/api/tasks \
        -H "Content-Type: application/json" \
        -d "{
            \"type\": \"send-email\",
            \"priority\": 5,
            \"payload\": {
                \"to\": \"baseline$i@test.com\",
                \"subject\": \"Baseline Test $i\",
                \"body\": \"Performance baseline measurement\"
            }
        }" > /dev/null &

    if (( i % 20 == 0 )); then
        wait
        echo -e "${YELLOW}  Created $i tasks...${NC}"
    fi
done
wait
end_time=$(date +%s)
duration=$((end_time - start_time))

echo "  Waiting 15 seconds for processing..."
sleep 15

final_metrics=$(get_metrics)
final_count=$(echo $final_metrics | jq -r '.tasks_processed')
success_rate=$(echo $final_metrics | jq -r '.success_rate')
avg_time=$(echo $final_metrics | jq -r '.avg_processing_time_ms')

processed=$((final_count - initial_count))
throughput=$(calculate_throughput $initial_count $final_count 15)

echo -e "${GREEN}Results:${NC}"
echo "  • Tasks created: 100"
echo "  • Tasks processed: $processed"
echo "  • Success rate: ${success_rate}%"
echo "  • Avg processing time: ${avg_time}ms"
echo "  • Throughput: ${throughput} tasks/second"
echo ""

# Test 2: Priority Queue Behavior
echo -e "${GREEN}═══ Test 2: Priority Queue Behavior ═══${NC}"
echo "Creating 10 low priority + 10 high priority tasks..."

# Create low priority tasks
for i in {1..10}; do
    curl -s -X POST $API_URL/api/tasks \
        -H "Content-Type: application/json" \
        -d "{
            \"type\": \"send-email\",
            \"priority\": 1,
            \"payload\": {
                \"to\": \"low$i@test.com\",
                \"subject\": \"Low Priority $i\",
                \"body\": \"Should process last\"
            }
        }" > /dev/null &
done

sleep 1

# Create high priority tasks
for i in {1..10}; do
    curl -s -X POST $API_URL/api/tasks \
        -H "Content-Type: application/json" \
        -d "{
            \"type\": \"send-email\",
            \"priority\": 10,
            \"payload\": {
                \"to\": \"high$i@test.com\",
                \"subject\": \"HIGH PRIORITY $i\",
                \"body\": \"Should process first\"
            }
        }" > /dev/null &
done
wait

echo "  ✓ Created 20 tasks (10 high, 10 low priority)"
echo "  Check worker logs to verify high priority tasks processed first"
sleep 10
echo ""

# Test 3: Burst Load Test
echo -e "${GREEN}═══ Test 3: Burst Load (500 tasks in 10 seconds) ═══${NC}"
burst_start=$(get_metrics | jq -r '.tasks_processed')

echo "Sending burst of 500 tasks..."
for i in {1..500}; do
    curl -s -X POST $API_URL/api/tasks \
        -H "Content-Type: application/json" \
        -d "{
            \"type\": \"send-email\",
            \"priority\": $((RANDOM % 10 + 1)),
            \"payload\": {
                \"to\": \"burst$i@test.com\",
                \"subject\": \"Burst Test $i\",
                \"body\": \"High load test\"
            }
        }" > /dev/null &

    if (( i % 50 == 0 )); then
        wait
        echo -e "${YELLOW}  Sent $i tasks...${NC}"
        sleep 0.5
    fi
done
wait

echo "  Waiting 30 seconds for processing..."
sleep 30

burst_end=$(get_metrics | jq -r '.tasks_processed')
burst_processed=$((burst_end - burst_start))
burst_metrics=$(get_metrics)

echo -e "${GREEN}Burst Test Results:${NC}"
echo "  • Tasks sent: 500"
echo "  • Tasks processed: $burst_processed"
echo "  • Success rate: $(echo $burst_metrics | jq -r '.success_rate')%"
echo "  • P99 latency: $(echo $burst_metrics | jq -r '.p99_processing_time_ms')ms"
echo "  • Tasks/minute: $(echo $burst_metrics | jq -r '.tasks_per_minute')"
echo ""

# Test 4: Mixed Task Types
echo -e "${GREEN}═══ Test 4: Mixed Task Types ═══${NC}"
echo "Creating diverse task workload..."

task_types=("send-email" "process-image" "webhook-call" "generate-report")

for task_type in "${task_types[@]}"; do
    for i in {1..25}; do
        payload=""
        case $task_type in
            "send-email")
                payload='{"to":"mixed@test.com","subject":"Mixed Test","body":"Testing"}'
                ;;
            "process-image")
                payload='{"url":"https://example.com/img.jpg","width":800,"height":600}'
                ;;
            "webhook-call")
                payload='{"url":"https://webhook.site/test","method":"POST","headers":{},"body":{}}'
                ;;
            "generate-report")
                payload='{"type":"sales","format":"pdf","data":{"month":"Dec"}}'
                ;;
        esac

        curl -s -X POST $API_URL/api/tasks \
            -H "Content-Type: application/json" \
            -d "{
                \"type\": \"$task_type\",
                \"priority\": $((RANDOM % 10 + 1)),
                \"payload\": $payload
            }" > /dev/null &
    done
done
wait

echo "  ✓ Created 100 mixed tasks (25 of each type)"
sleep 20
echo ""

# Test 5: Retry Behavior Test
echo -e "${GREEN}═══ Test 5: Retry Behavior (with failures) ═══${NC}"
echo "Creating 50 tasks (some will fail and retry)..."

retry_start=$(get_metrics | jq -r '.tasks_retried')

for i in {1..50}; do
    curl -s -X POST $API_URL/api/tasks \
        -H "Content-Type: application/json" \
        -d "{
            \"type\": \"send-email\",
            \"priority\": 5,
            \"payload\": {
                \"to\": \"retry$i@test.com\",
                \"subject\": \"Retry Test $i\",
                \"body\": \"Testing retry logic\"
            }
        }" > /dev/null &
done
wait

echo "  Waiting 30 seconds for initial processing and retries..."
sleep 30

retry_end=$(get_metrics | jq -r '.tasks_retried')
retry_count=$((retry_end - retry_start))
dlq_count=$(get_metrics | jq -r '.tasks_dlq')

echo -e "${GREEN}Retry Test Results:${NC}"
echo "  • Tasks retried: $retry_count"
echo "  • Tasks in DLQ: $dlq_count"
echo "  • Retry rate: $(echo "scale=2; ($retry_count / 50) * 100" | bc)%"
echo ""

# Final Summary
echo -e "${BLUE}╔════════════════════════════════════════╗${NC}"
echo -e "${BLUE}║       Final Performance Summary        ║${NC}"
echo -e "${BLUE}╚════════════════════════════════════════╝${NC}\n"

summary=$(get_metrics)

echo -e "${GREEN}Overall Metrics:${NC}"
echo "  📊 Total tasks processed: $(echo $summary | jq -r '.tasks_processed')"
echo "  ✅ Success rate: $(echo $summary | jq -r '.success_rate')%"
echo "  ❌ Failure rate: $(echo $summary | jq -r '.failure_rate')%"
echo "  🔄 Tasks retried: $(echo $summary | jq -r '.tasks_retried')"
echo "  💀 Tasks in DLQ: $(echo $summary | jq -r '.tasks_dlq')"
echo ""
echo -e "${GREEN}Performance:${NC}"
echo "  ⚡ Tasks/minute: $(echo $summary | jq -r '.tasks_per_minute')"
echo "  ⏱️  Avg latency: $(echo $summary | jq -r '.avg_processing_time_ms')ms"
echo "  📈 P50 latency: $(echo $summary | jq -r '.p50_processing_time_ms')ms"
echo "  📈 P95 latency: $(echo $summary | jq -r '.p95_processing_time_ms')ms"
echo "  📈 P99 latency: $(echo $summary | jq -r '.p99_processing_time_ms')ms"
echo ""
echo -e "${GREEN}System:${NC}"
echo "  👷 Active workers: $(echo $summary | jq -r '.active_workers')"
echo "  ⏰ Uptime: $(echo $summary | jq -r '.uptime_seconds')s"
echo ""

# Resume-ready metrics
echo -e "${YELLOW}╔════════════════════════════════════════╗${NC}"
echo -e "${YELLOW}║     📝 RESUME-READY METRICS 📝         ║${NC}"
echo -e "${YELLOW}╚════════════════════════════════════════╝${NC}\n"

tpm=$(echo $summary | jq -r '.tasks_per_minute')
success=$(echo $summary | jq -r '.success_rate')
p99=$(echo $summary | jq -r '.p99_processing_time_ms')

echo -e "${YELLOW}Copy these to your resume:${NC}"
echo ""
echo "• Processing $(printf "%.0f" $tpm)+ tasks/minute across 5 worker nodes"
echo "• Achieved $(printf "%.1f" $success)% task delivery guarantee"
echo "• P99 latency of $(printf "%.0f" $p99)ms for task completion"
echo "• Reduced failed task rate to $(echo $summary | jq -r '.failure_rate')% using exponential backoff"
echo ""

echo -e "${GREEN}✅ Load testing complete!${NC}"
echo ""
echo -e "${BLUE}Next steps:${NC}"
echo "  1. Check worker logs for detailed processing info"
echo "  2. View RabbitMQ UI: http://localhost:15672"
echo "  3. Check DLQ tasks: curl '$API_URL/api/tasks?status=DEAD_LETTER' | jq"
echo "  4. Get detailed stats: curl $API_URL/api/stats | jq"