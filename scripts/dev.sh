#!/bin/bash
set -e

# Colors
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Check if air is installed
if ! command -v air &> /dev/null; then
    echo -e "${YELLOW}Air is not installed. Installing air for hot-reload...${NC}"
    go install github.com/air-verse/air@latest
fi

# Check if wire is needed
if ! command -v wire &> /dev/null; then
    echo -e "${YELLOW}Wire is not installed. Installing for dependency injection...${NC}"
    go install github.com/google/wire/cmd/wire@latest
fi

# Variables
PROJECT_ROOT=$(pwd)
API_DIR="$PROJECT_ROOT/cmd/http"
CLI_DIR="$PROJECT_ROOT/cmd/cli"

# Create necessary directories
mkdir -p tmp

# Function to generate wire code
generate_wire() {
    echo -e "${YELLOW}Generating dependency injection code with Wire...${NC}"
    (cd "$PROJECT_ROOT/internal/core" && go run github.com/google/wire/cmd/wire)
    if [ $? -eq 0 ]; then
        echo -e "${GREEN}✓ Wire code generation successful${NC}"
    else
        echo -e "${RED}✗ Wire code generation failed${NC}"
        return 1
    fi
    return 0
}

# Function to start HTTP server
start_http_server() {
    echo -e "${YELLOW}Starting API server in development mode...${NC}"
    echo -e "${BLUE}Press Ctrl+C to stop${NC}"
    cd "$API_DIR" && air
}

# Function to build CLI
build_cli() {
    echo -e "${YELLOW}Building CLI in development mode...${NC}"
    echo -e "${YELLOW}Running: go build -race -o $PROJECT_ROOT/bin/cli${NC}"
    (cd "$CLI_DIR" && go build -race -o "$PROJECT_ROOT/bin/cli")
    echo -e "${GREEN}✓ CLI built. Run with ./bin/cli${NC}"
}

# Check for command line arguments
if [ $# -eq 0 ]; then
    # Default to API server if no arguments provided
    generate_wire || exit 1
    start_http_server
else
    case "$1" in
        "http")
            generate_wire || exit 1
            start_http_server
            ;;
        "cli")
            generate_wire || exit 1
            build_cli
            ;;
        "all")
            generate_wire || exit 1
            build_cli
            echo -e ""
            start_http_server
            ;;
        *)
            echo -e "${RED}Invalid argument: $1${NC}"
            echo -e "Usage: ./scripts/dev.sh [http|cli|all]"
            exit 1
            ;;
    esac
fi
