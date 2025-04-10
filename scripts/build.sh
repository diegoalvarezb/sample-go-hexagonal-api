#!/bin/bash
set -e

# Colors
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Variables
PROJECT_ROOT=$(pwd)
VERSION=$(git describe --tags --always --dirty 2>/dev/null || echo "0.1.0")
COMMIT=$(git rev-parse --short HEAD 2>/dev/null || echo "development")
BUILD_DATE=$(date -u +"%Y-%m-%dT%H:%M:%SZ")
GO_VERSION=$(go version | awk '{print $3}')
LDFLAGS="-X bitbucket.org/diegoalvarezb/boilerplate-api-go/internal/core/adapters/inbound/cli.BuildInfo.Version=${VERSION} -X bitbucket.org/diegoalvarezb/boilerplate-api-go/internal/core/adapters/inbound/cli.BuildInfo.GitCommit=${COMMIT} -X bitbucket.org/diegoalvarezb/boilerplate-api-go/internal/core/adapters/inbound/cli.BuildInfo.BuildDate=${BUILD_DATE} -X bitbucket.org/diegoalvarezb/boilerplate-api-go/internal/core/adapters/inbound/cli.BuildInfo.GoVersion=${GO_VERSION}"

# Create bin directory if it doesn't exist
mkdir -p bin

echo -e "${YELLOW}Building Go applications...${NC}"
echo -e "Version: ${GREEN}${VERSION}${NC}"
echo -e "Commit: ${GREEN}${COMMIT}${NC}"
echo -e "Build date: ${GREEN}${BUILD_DATE}${NC}"
echo -e "Go version: ${GREEN}${GO_VERSION}${NC}"

# Check if Wire is available
if ! go list -m github.com/google/wire &> /dev/null; then
    echo -e "${YELLOW}Wire not found in dependencies, installing...${NC}"
    go get github.com/google/wire/cmd/wire
fi

# Run Wire to generate dependency injection code
echo -e "\n${YELLOW}Generating dependency injection code with Wire...${NC}"
if ! (cd internal/core && go run github.com/google/wire/cmd/wire); then
    echo -e "${RED}✗ Wire code generation failed${NC}"
    exit 1
fi
echo -e "${GREEN}✓ Wire code generation successful${NC}"

# Build API server
echo -e "\n${YELLOW}Building API server...${NC}"
if ! CGO_ENABLED=0 go build -ldflags "${LDFLAGS}" -o bin/http cmd/http/main.go; then
    echo -e "${RED}✗ API server build failed${NC}"
    exit 1
fi
echo -e "${GREEN}✓ API server built successfully${NC}"

# Build CLI
echo -e "\n${YELLOW}Building CLI...${NC}"
CGO_ENABLED=0 go build -ldflags "${LDFLAGS}" -o bin/cli cmd/cli/main.go
if [ $? -eq 0 ]; then
    echo -e "${GREEN}✓ CLI built successfully${NC}"
else
    echo -e "${RED}✗ CLI build failed${NC}"
    exit 1
fi

echo -e "\n${GREEN}All builds completed successfully!${NC}"
echo -e "Binaries are available in: ${GREEN}./bin/${NC}"
echo -e "- API server: ${GREEN}./bin/http${NC}"
echo -e "- CLI: ${GREEN}./bin/cli${NC}"
