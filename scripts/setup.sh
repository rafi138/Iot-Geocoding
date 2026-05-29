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
echo "  Geocoding System - Setup"
echo "  Belgium + Tanzania"
echo "======================================"
echo ""

# Dependencies
echo -e "${BLUE}[1/5] Checking dependencies...${NC}"

if ! command -v docker &> /dev/null; then
    echo -e "${RED}Docker not installed. Please install Docker first.${NC}"
    echo "  curl -fsSL https://get.docker.com | sh"
    exit 1
else
    echo -e "${GREEN}✓ Docker installed${NC}"
fi

if ! docker compose version &> /dev/null 2>&1; then
    echo -e "${RED}Docker Compose plugin not installed.${NC}"
    echo "  sudo apt-get install -y docker-compose-plugin"
    exit 1
else
    echo -e "${GREEN}✓ Docker Compose installed${NC}"
fi

# Check for Go in PATH or standard location
GO_FOUND=0
if command -v go &> /dev/null; then
    GO_FOUND=1
    echo -e "${GREEN}✓ Go installed${NC}"
elif [ -x /usr/local/go/bin/go ]; then
    GO_FOUND=1
    export PATH=$PATH:/usr/local/go/bin
    echo -e "${GREEN}✓ Go installed (at /usr/local/go/bin)${NC}"
fi

if [ $GO_FOUND -eq 0 ]; then
    echo -e "${RED}Go not installed. Please install Go 1.21+ first.${NC}"
    echo "  wget https://go.dev/dl/go1.21.6.linux-amd64.tar.gz"
    echo "  sudo tar -C /usr/local -xzf go1.21.6.linux-amd64.tar.gz"
    echo "  echo 'export PATH=\$PATH:/usr/local/go/bin' >> ~/.bashrc"
    echo "  source ~/.bashrc"
    exit 1
fi
echo ""

# Directories
echo -e "${BLUE}[2/5] Creating directory structure...${NC}"
mkdir -p "$PROJECT_DIR/nominatim/osm"
mkdir -p "$PROJECT_DIR/nominatim/pgdata"
echo -e "${GREEN}Directories ready.${NC}"
echo ""

# Download OSM data
echo -e "${BLUE}[3/5] Downloading OSM data...${NC}"

download_pbf() {
    local url=$1 output=$2 name=$3
    if [ -f "$output" ]; then
        local size=$(du -h "$output" | cut -f1)
        echo -e "${YELLOW}✓ $name exists ($size)${NC}"
        return 0
    fi
    echo "Downloading $name..."
    wget --progress=bar:force -O "$output" "$url"
    echo -e "${GREEN}✓ $name downloaded${NC}"
}

download_pbf \
    "https://download.geofabrik.de/europe/belgium-latest.osm.pbf" \
    "$PROJECT_DIR/nominatim/osm/belgium-latest.osm.pbf" \
    "Belgium (~684MB)"

download_pbf \
    "https://download.geofabrik.de/africa/tanzania-latest.osm.pbf" \
    "$PROJECT_DIR/nominatim/osm/tanzania-latest.osm.pbf" \
    "Tanzania (~670MB)"
echo ""

# Build Go API gateway
echo -e "${BLUE}[4/5] Building Go API gateway...${NC}"
cd "$PROJECT_DIR/api-gateway"
export PATH=$PATH:/usr/local/go/bin
go mod tidy
go build -o api-gateway .
echo -e "${GREEN}✓ API gateway built${NC}"
echo ""

# Initialize API keys database
echo -e "${BLUE}[5/5] Initializing API keys database...${NC}"

if [ -f "$PROJECT_DIR/api-gateway/api_keys.db" ]; then
    echo -e "${YELLOW}✓ API keys database exists${NC}"
else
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
	db, _ := sql.Open("sqlite3", os.Args[1])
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
    go run /tmp/init_keys.go "$PROJECT_DIR/api-gateway/api_keys.db"
    rm -f /tmp/init_keys.go
    echo -e "${GREEN}✓ Database initialized${NC}"
fi

# Create .env
if [ ! -f "$PROJECT_DIR/api-gateway/.env" ]; then
    cat > "$PROJECT_DIR/api-gateway/.env" << EOF
NOMINATIM_URL=http://nominatim:8080
SERVER_PORT=9000
SQLITE_PATH=/app/api_keys.db
RATE_LIMIT_RPM=1000
ADMIN_API_KEY=admin-secret-key-$(head /dev/urandom | tr -dc A-Za-z0-9 | head -c 16)
EOF
fi

echo ""
echo -e "${GREEN}======================================"
echo "  Setup Complete!"
echo "======================================${NC}"
echo ""
echo "Countries: Belgium + Tanzania"
echo "Total OSM data: ~1.3GB"
echo "Expected import time: 30-45 minutes"
echo ""
echo "Next: bash $SCRIPT_DIR/start.sh"
echo ""
