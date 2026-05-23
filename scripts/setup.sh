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
echo "  Geocoding System - Setup (Malawi)"
echo "======================================"
echo ""

# # Step 1: System check
# echo -e "${BLUE}[1/6] Running system check...${NC}"
# if ! bash "$SCRIPT_DIR/check_system.sh"; then
#     echo -e "${RED}System check failed. Fix errors before continuing.${NC}"
#     exit 1
# fi
# echo ""

# Step 2: Dependencies
echo -e "${BLUE}[2/6] Checking dependencies...${NC}"

if ! command -v docker &> /dev/null; then
    echo "Installing Docker..."
    curl -fsSL https://get.docker.com -o /tmp/get-docker.sh
    sudo sh /tmp/get-docker.sh
    sudo usermod -aG docker $USER
    echo -e "${GREEN}Docker installed.${NC}"
fi

if ! docker compose version &> /dev/null 2>&1; then
    echo "Installing Docker Compose plugin..."
    sudo apt-get update
    sudo apt-get install -y docker-compose-plugin
    echo -e "${GREEN}Docker Compose plugin installed.${NC}"
fi

if ! command -v go &> /dev/null; then
    echo "Installing Go 1.21..."
    wget -q https://go.dev/dl/go1.21.6.linux-amd64.tar.gz -O /tmp/go1.21.6.linux-amd64.tar.gz
    sudo rm -rf /usr/local/go
    sudo tar -C /usr/local -xzf /tmp/go1.21.6.linux-amd64.tar.gz
    rm /tmp/go1.21.6.linux-amd64.tar.gz
    if ! grep -q '/usr/local/go/bin' ~/.bashrc; then
        echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
    fi
    export PATH=$PATH:/usr/local/go/bin
    echo -e "${GREEN}Go installed.${NC}"
fi
echo ""

# Step 3: Directories
echo -e "${BLUE}[3/6] Creating directory structure...${NC}"
mkdir -p "$PROJECT_DIR/nominatim/osm"
mkdir -p "$PROJECT_DIR/nominatim/pgdata"
echo -e "${GREEN}Directories ready.${NC}"
echo ""

# Step 4: Download Malawi OSM data
echo -e "${BLUE}[4/6] Downloading Malawi OSM data...${NC}"

OSM_FILE="$PROJECT_DIR/nominatim/osm/malawi-latest.osm.pbf"

if [ -f "$OSM_FILE" ]; then
    SIZE=$(du -h "$OSM_FILE" | cut -f1)
    echo -e "${YELLOW}Malawi data already exists ($SIZE). Skipping download.${NC}"
else
    echo "Downloading Malawi (~60MB)..."
    wget --progress=bar:force -O "$OSM_FILE" \
        "https://download.geofabrik.de/africa/malawi-latest.osm.pbf"
    echo -e "${GREEN}Malawi downloaded.${NC}"
fi
echo ""

# Step 5: Build Go API gateway
echo -e "${BLUE}[5/6] Building Go API gateway...${NC}"
cd "$PROJECT_DIR/api-gateway"
go mod tidy
go build -o api-gateway .
echo -e "${GREEN}API gateway built.${NC}"
echo ""

# Step 6: Initialize API keys database
echo -e "${BLUE}[6/6] Initializing API keys database...${NC}"

if [ -f "$PROJECT_DIR/api-gateway/api_keys.db" ]; then
    echo -e "${YELLOW}API keys database already exists. Keeping it.${NC}"
else
    # Use Go to initialize - build a tiny helper
    cat > /tmp/init_keys.go << 'GOEOF'
package main

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"os"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	dbPath := os.Args[1]
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
	defer db.Close()

	db.Exec(`CREATE TABLE IF NOT EXISTS api_keys (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		key TEXT UNIQUE NOT NULL,
		name TEXT NOT NULL,
		enabled BOOLEAN DEFAULT 1,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)`)
	db.Exec(`CREATE INDEX IF NOT EXISTS idx_api_key ON api_keys(key)`)

	b := make([]byte, 16)
	rand.Read(b)
	key := hex.EncodeToString(b)

	db.Exec("INSERT INTO api_keys (key, name) VALUES (?, ?)", key, "Default API Key")
	fmt.Println(key)
}
GOEOF

	cd /home/cprotocol/Workspace/geocoding-system/api-gateway
	go run /tmp/init_keys.go "$PROJECT_DIR/api-gateway/api_keys.db"
	rm -f /tmp/init_keys.go
fi

# Create .env if not exists
if [ ! -f "$PROJECT_DIR/api-gateway/.env" ]; then
    cat > "$PROJECT_DIR/api-gateway/.env" << EOF
NOMINATIM_URL=http://nominatim:8080
SERVER_PORT=9000
SQLITE_PATH=/app/api_keys.db
RATE_LIMIT_RPM=1000
ADMIN_API_KEY=admin-secret-key-change-me-$(head /dev/urandom | tr -dc A-Za-z0-9 | head -c 16)
EOF
fi

echo ""
echo -e "${GREEN}======================================"
echo "  Setup Complete!"
echo "======================================${NC}"
echo ""
echo "Next: bash $SCRIPT_DIR/start.sh"
echo ""
