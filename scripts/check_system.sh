#!/bin/bash

set -e

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

ERRORS=0
WARNINGS=0

echo "======================================"
echo "  Geocoding System - System Check"
echo "======================================"
echo ""

check_result() {
    local name=$1 result=$2 message=$3
    if [ "$result" == "PASS" ]; then
        echo -e "${GREEN}✓${NC} $name"
    elif [ "$result" == "WARN" ]; then
        echo -e "${YELLOW}⚠${NC} $name - $message"
        WARNINGS=$((WARNINGS + 1))
    else
        echo -e "${RED}✗${NC} $name - $message"
        ERRORS=$((ERRORS + 1))
    fi
}

echo "Checking Operating System..."
if [ -f /etc/os-release ]; then
    . /etc/os-release
    if [[ "$ID" == "ubuntu" ]]; then
        check_result "Operating System" "PASS" "Ubuntu $VERSION_ID"
    else
        check_result "Operating System" "WARN" "Not Ubuntu (detected: $ID)"
    fi
else
    check_result "Operating System" "WARN" "Cannot detect OS"
fi
echo ""

echo "Checking Memory..."
TOTAL_RAM=$(free -m | awk '/^Mem:/{print $2}')
if [ "$TOTAL_RAM" -ge 16384 ]; then
    check_result "RAM" "PASS" "$TOTAL_RAM MB"
elif [ "$TOTAL_RAM" -ge 8192 ]; then
    check_result "RAM" "WARN" "$TOTAL_RAM MB (16GB recommended)"
else
    check_result "RAM" "FAIL" "$TOTAL_RAM MB (8GB minimum)"
fi
echo ""

echo "Checking Disk Space..."
AVAILABLE_DISK=$(df -BG . | awk 'NR==2 {print $4}' | sed 's/G//')
if [ "$AVAILABLE_DISK" -ge 100 ]; then
    check_result "Disk Space" "PASS" "$AVAILABLE_DISK GB available"
elif [ "$AVAILABLE_DISK" -ge 25 ]; then
    check_result "Disk Space" "WARN" "$AVAILABLE_DISK GB available (100GB+ recommended)"
else
    check_result "Disk Space" "FAIL" "$AVAILABLE_DISK GB available (25GB minimum)"
fi
echo ""

echo "Checking Docker..."
if command -v docker &> /dev/null; then
    DOCKER_VERSION=$(docker --version | awk '{print $3}' | sed 's/,//')
    check_result "Docker" "PASS" "$DOCKER_VERSION"
else
    check_result "Docker" "FAIL" "Not installed"
fi
echo ""

echo "Checking Docker Compose..."
if docker compose version &> /dev/null 2>&1; then
    COMPOSE_VERSION=$(docker compose version --short)
    check_result "Docker Compose" "PASS" "$COMPOSE_VERSION"
elif command -v docker-compose &> /dev/null; then
    check_result "Docker Compose" "WARN" "Old standalone version"
else
    check_result "Docker Compose" "FAIL" "Not installed"
fi
echo ""

echo "Checking Go..."
if command -v go &> /dev/null; then
    GO_VERSION=$(go version | awk '{print $3}')
    check_result "Go" "PASS" "$GO_VERSION"
else
    check_result "Go" "WARN" "Not installed (setup.sh will install)"
fi
echo ""

echo "Checking PHP (optional)..."
if command -v php &> /dev/null; then
    PHP_VERSION=$(php --version | head -n1 | awk '{print $2}')
    check_result "PHP" "PASS" "$PHP_VERSION"
else
    check_result "PHP" "WARN" "Not installed (optional)"
fi
echo ""

echo "======================================"
echo "  Summary"
echo "======================================"
if [ $ERRORS -eq 0 ] && [ $WARNINGS -eq 0 ]; then
    echo -e "${GREEN}All checks passed!${NC}"
    exit 0
elif [ $ERRORS -eq 0 ]; then
    echo -e "${YELLOW}Warnings: $WARNINGS${NC}"
    exit 0
else
    echo -e "${RED}Errors: $ERRORS${NC}"
    echo -e "${YELLOW}Warnings: $WARNINGS${NC}"
    echo "Fix errors before running setup.sh"
    exit 1
fi
