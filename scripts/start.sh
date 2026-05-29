#!/bin/bash

set -e

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_DIR="$(dirname "$SCRIPT_DIR")"

echo "======================================"
echo "  Geocoding System - Start"
echo "======================================"
echo ""

# Check setup was run
if [ ! -f "$PROJECT_DIR/api-gateway/api_keys.db" ]; then
    echo -e "${RED}API keys database not found. Run setup.sh first.${NC}"
    exit 1
fi

# Check OSM data exists
if [ ! -f "$PROJECT_DIR/nominatim/osm/belgium-tanzania.osm.pbf" ]; then
    echo -e "${RED}No OSM data found. Run setup.sh first.${NC}"
    echo "  Expected: $PROJECT_DIR/nominatim/osm/belgium-tanzania.osm.pbf"
    exit 1
fi

# Load env
if [ -f "$PROJECT_DIR/api-gateway/.env" ]; then
    export $(cat "$PROJECT_DIR/api-gateway/.env" | grep -v '^#' | xargs)
fi

# -----------------------------------------------
# Nominatim
# -----------------------------------------------
cd "$PROJECT_DIR/nominatim"

NOMINATIM_UP=false
if docker compose ps --status running -q 2>/dev/null | grep -q .; then
    NOMINATIM_UP=true
fi

if $NOMINATIM_UP; then
    echo -e "${YELLOW}Nominatim containers already running — skipping.${NC}"

    # Check import status
    if docker compose logs --tail 20 nominatim 2>/dev/null | grep -qi "import\|setup\|indexing"; then
        echo -e "${YELLOW}Nominatim is still importing. Monitor: docker compose logs -f nominatim${NC}"
    else
        echo -e "${GREEN}Nominatim appears ready.${NC}"
    fi
else
    echo -e "${BLUE}Starting Nominatim...${NC}"
    docker compose up -d

    echo ""
    echo -e "${BLUE}Waiting for Nominatim import...${NC}"
    echo "Combined Belgium + Tanzania (~1.4GB)"
    echo "Expected time: 30-45 minutes"
    echo ""

    MAX_WAIT=3600
    WAIT_TIME=0
    while [ $WAIT_TIME -lt $MAX_WAIT ]; do
        if docker compose logs nominatim 2>/dev/null | grep -q "Nominatim is ready"; then
            echo -e "${GREEN}Nominatim is ready!${NC}"
            break
        fi

        if [ $((WAIT_TIME % 30)) -eq 0 ] && [ $WAIT_TIME -gt 0 ]; then
            echo "Still waiting... ($(($WAIT_TIME / 60)) min elapsed)"
            docker compose logs --tail 3 nominatim 2>/dev/null || true
        fi

        sleep 5
        WAIT_TIME=$(($WAIT_TIME + 5))
    done

    if [ $WAIT_TIME -ge $MAX_WAIT ]; then
        echo -e "${YELLOW}Import taking long. Check: docker compose logs -f nominatim${NC}"
    fi
fi

echo ""

# -----------------------------------------------
# API Gateway
# -----------------------------------------------
echo -e "${BLUE}Starting API Gateway...${NC}"
cd "$PROJECT_DIR/api-gateway"

# Kill old process if running
if [ -f /tmp/geocoding-api-gateway.pid ]; then
    OLD_PID=$(cat /tmp/geocoding-api-gateway.pid)
    if kill -0 "$OLD_PID" 2>/dev/null; then
        echo -e "${YELLOW}Stopping old API gateway (PID: $OLD_PID)${NC}"
        kill "$OLD_PID" 2>/dev/null || true
        sleep 1
    fi
    rm -f /tmp/geocoding-api-gateway.pid
fi

# Build if needed
if [ ! -f "api-gateway" ]; then
    echo "Building API gateway..."
    export PATH=$PATH:/usr/local/go/bin
    go build -o api-gateway .
fi

# Start
NOMINATIM_URL=http://localhost:8080 SERVER_PORT=9000 SQLITE_PATH=api_keys.db \
    RATE_LIMIT_RPM=1000 ADMIN_API_KEY="$ADMIN_API_KEY" ./api-gateway &
API_PID=$!
echo $API_PID > /tmp/geocoding-api-gateway.pid
echo -e "${GREEN}API gateway started (PID: $API_PID)${NC}"

echo ""
echo "======================================"
echo "  Services Running"
echo "======================================"
echo ""
echo "  Nominatim:   http://localhost:8080"
echo "  API Gateway: http://localhost:9000"
echo ""
echo "Test reverse geocode (Brussels):"
echo '  curl "http://localhost:9000/reverse?lat=50.8503&lon=4.3517&key=$API_KEY"'
echo ""
