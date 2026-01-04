#!/bin/bash

# TaskFlow Test Runner
# Runs all unit tests with coverage reporting

set -e

GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m'

echo -e "${BLUE}╔════════════════════════════════════════╗${NC}"
echo -e "${BLUE}║     TaskFlow Test Suite Runner        ║${NC}"
echo -e "${BLUE}╚════════════════════════════════════════╝${NC}\n"

# Run tests with coverage
echo -e "${GREEN}Running unit tests with coverage...${NC}\n"

go test ./... -v -cover -coverprofile=coverage.out

# Generate coverage report
echo -e "\n${GREEN}Generating coverage report...${NC}\n"

go tool cover -func=coverage.out

# Calculate total coverage
COVERAGE=$(go tool cover -func=coverage.out | grep total | awk '{print $3}')

echo -e "\n${BLUE}╔════════════════════════════════════════╗${NC}"
echo -e "${BLUE}║         Test Coverage Summary          ║${NC}"
echo -e "${BLUE}╚════════════════════════════════════════╝${NC}\n"

echo -e "${GREEN}Total Coverage: ${COVERAGE}${NC}"

# Convert coverage percentage to number for comparison
COVERAGE_NUM=$(echo $COVERAGE | sed 's/%//')

if (( $(echo "$COVERAGE_NUM >= 80" | bc -l) )); then
    echo -e "${GREEN}✅ Excellent coverage (≥80%)${NC}"
elif (( $(echo "$COVERAGE_NUM >= 60" | bc -l) )); then
    echo -e "${YELLOW}⚠️  Good coverage (60-80%)${NC}"
else
    echo -e "${RED}❌ Low coverage (<60%)${NC}"
fi

echo -e "\n${BLUE}To view detailed HTML coverage report:${NC}"
echo -e "  go tool cover -html=coverage.out\n"

echo -e "${GREEN}✅ All tests completed!${NC}\n"