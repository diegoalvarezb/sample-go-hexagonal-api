#!/bin/bash
set -e

# Colors
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Variables
PROJECT_ROOT=$(pwd)
COVERAGE_DIR="$PROJECT_ROOT/coverage"
COVERAGE_FILE="$COVERAGE_DIR/coverage.out"
COVERAGE_HTML="$COVERAGE_DIR/coverage.html"

# Create coverage directory if it doesn't exist
mkdir -p "$COVERAGE_DIR"

# Check for command line arguments
if [ $# -eq 0 ]; then
    # Default behavior: run all tests
    TEST_PATH="./..."
else
    TEST_PATH="$1"
fi

# Run tests with race detection
echo -e "${YELLOW}Running tests with race detection...${NC}"
go test -race -v "$TEST_PATH"
TEST_RESULT=$?

# Run tests with coverage
echo -e "\n${YELLOW}Running tests with coverage...${NC}"
go test -coverprofile="$COVERAGE_FILE" -covermode=atomic "$TEST_PATH"
COVERAGE_RESULT=$?

# Generate HTML coverage report
if [ $COVERAGE_RESULT -eq 0 ]; then
    echo -e "\n${YELLOW}Generating coverage report...${NC}"
    go tool cover -html="$COVERAGE_FILE" -o "$COVERAGE_HTML"

    # Extract coverage percentage
    COVERAGE_PCT=$(go tool cover -func="$COVERAGE_FILE" | grep total | awk '{print $3}')

    echo -e "\n${GREEN}Test coverage: ${COVERAGE_PCT}${NC}"
    echo -e "Coverage report generated at: ${BLUE}$COVERAGE_HTML${NC}"

    # Open coverage report in browser (macOS)
    if [[ "$OSTYPE" == "darwin"* ]]; then
        open "$COVERAGE_HTML"
    # Linux
    elif [[ "$OSTYPE" == "linux-gnu"* ]]; then
        if command -v xdg-open > /dev/null; then
            xdg-open "$COVERAGE_HTML"
        fi
    fi
else
    echo -e "\n${RED}Coverage generation failed!${NC}"
fi

# Check if tests passed
if [ $TEST_RESULT -ne 0 ] || [ $COVERAGE_RESULT -ne 0 ]; then
    echo -e "\n${RED}✗ Tests failed!${NC}"
    exit 1
else
    echo -e "\n${GREEN}✓ All tests passed!${NC}"
fi

# Run code quality tools
echo -e "\n${YELLOW}Running golangci-lint...${NC}"
if ! command -v golangci-lint &> /dev/null; then
    echo -e "${YELLOW}Installing golangci-lint...${NC}"
    go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
fi

golangci-lint run ./...
LINT_RESULT=$?

if [ $LINT_RESULT -ne 0 ]; then
    echo -e "\n${RED}✗ Linting failed!${NC}"
    exit 1
else
    echo -e "\n${GREEN}✓ Linting passed!${NC}"
fi
