#!/bin/bash
set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Verify Docker is running
if ! docker info > /dev/null 2>&1; then
    echo -e "${RED}Error: Docker is not running.${NC}"
    echo -e "Please start Docker Desktop and try again."
    exit 1
fi

# Set the docker compose command
DOCKER_COMPOSE="docker compose"

# Set the docker compose files
COMPOSE_FILE="docker-compose.yml"

# Helper text to show usage
usage() {
  echo -e "${YELLOW}Go API Boilerplate - Development Helper${NC}"
  echo -e "Usage: $0 [COMMAND]"
  echo ""
  echo -e "Commands:"
  echo -e "  ${GREEN}start [-d]${NC}     Start services (use -d for detached mode)"
  echo -e "  ${GREEN}stop${NC}           Stop services"
  echo -e "  ${GREEN}restart${NC}        Restart services"
  echo -e "  ${GREEN}rebuild${NC}        Rebuild and start services"
  echo -e "  ${GREEN}logs [service]${NC} View logs of all or specific service"
  echo -e "  ${GREEN}cli [args...]${NC}  Run CLI commands inside the container"
  echo ""
  echo -e "Examples:"
  echo -e "  $0 start -d     ${BLUE}# Start in background${NC}"
  echo -e "  $0 logs app     ${BLUE}# View app logs${NC}"
  echo -e "  $0 cli version  ${BLUE}# Run the CLI version command${NC}"
}

# If no command is provided, display usage
if [ $# -eq 0 ]; then
  usage
  exit 1
fi

# Command handling
case "$1" in
  start)
    if [ -z "$2" ]; then
      echo -e "${YELLOW}Starting all containers...${NC}"
      $DOCKER_COMPOSE -f $COMPOSE_FILE up
    else
      echo -e "${YELLOW}Starting service: $2...${NC}"
      $DOCKER_COMPOSE -f $COMPOSE_FILE start $2
    fi
    ;;
  stop)
    if [ -z "$2" ]; then
      echo -e "${YELLOW}Stopping all containers...${NC}"
      $DOCKER_COMPOSE -f $COMPOSE_FILE down
    else
      echo -e "${YELLOW}Stopping service: $2...${NC}"
      $DOCKER_COMPOSE -f $COMPOSE_FILE stop $2
    fi
    ;;
  restart)
    echo -e "${YELLOW}Restarting containers...${NC}"
    $DOCKER_COMPOSE -f $COMPOSE_FILE restart
    ;;
  rebuild)
    echo -e "${YELLOW}Rebuilding containers...${NC}"
    $DOCKER_COMPOSE -f $COMPOSE_FILE up --build
    ;;
  logs)
    if [ -z "$2" ]; then
      echo -e "${YELLOW}Showing logs for all services...${NC}"
      $DOCKER_COMPOSE -f $COMPOSE_FILE logs -f
    else
      echo -e "${YELLOW}Showing logs for $2...${NC}"
      $DOCKER_COMPOSE -f $COMPOSE_FILE logs -f $2
    fi
    ;;
  cli)
    shift
    # Get the app container ID
    CONTAINER_ID=$($DOCKER_COMPOSE -f $COMPOSE_FILE ps -q app)

    if [ -z "$CONTAINER_ID" ]; then
      echo -e "${RED}Error: App container is not running. Start it with '$0 start' first.${NC}"
      exit 1
    fi

    echo -e "${YELLOW}Running CLI command: $@${NC}"
    docker exec -it $CONTAINER_ID /app/tmp/cli $@
    ;;
  *)
    echo -e "${RED}Unknown command: $1${NC}"
    usage
    exit 1
    ;;
esac
