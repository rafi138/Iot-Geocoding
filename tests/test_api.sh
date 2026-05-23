#!/bin/bash

# API Gateway Integration Tests
# Run with: bash tests/test_api.sh (from project root)

API_URL="http://localhost:9000"
API_KEY="${GEOCODING_API_KEY:-98014f166281ee9497b1ce808e5bc2a6}"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_DIR="$(dirname "$SCRIPT_DIR")"

# Resolve admin key from .env
ADMIN_KEY="${ADMIN_API_KEY}"
if [ -z "$ADMIN_KEY" ] && [ -f "$PROJECT_DIR/api-gateway/.env" ]; then
    ADMIN_KEY=$(grep '^ADMIN_API_KEY=' "$PROJECT_DIR/api-gateway/.env" | cut -d= -f2)
fi
ADMIN_KEY="${ADMIN_KEY:-admin-secret-key-change-me}"

PASS=0
FAIL=0

check() {
    local name=$1 expected=$2 actual=$3
    if [ "$expected" = "$actual" ]; then
        echo "  ✓ $name"
        PASS=$((PASS + 1))
    else
        echo "  ✗ $name (expected $expected, got $actual)"
        FAIL=$((FAIL + 1))
    fi
}

echo "======================================"
echo "  API Gateway Tests"
echo "======================================"
echo "  API Key:   ${API_KEY:0:8}..."
echo "  Admin Key: ${ADMIN_KEY:0:8}..."
echo ""

# 1. Health check
echo "[1/7] Health check..."
STATUS=$(curl -s -o /dev/null -w "%{http_code}" "$API_URL/health")
check "returns 200" "200" "$STATUS"

# 2. No API key
echo "[2/7] Missing API key..."
STATUS=$(curl -s -o /dev/null -w "%{http_code}" "$API_URL/reverse?lat=-13.96&lon=33.77")
check "returns 401" "401" "$STATUS"

# 3. Invalid API key
echo "[3/7] Invalid API key..."
STATUS=$(curl -s -o /dev/null -w "%{http_code}" "$API_URL/reverse?lat=-13.96&lon=33.77&key=invalid")
check "returns 401" "401" "$STATUS"

# 4. Reverse geocode
echo "[4/7] Reverse geocode..."
RESPONSE=$(curl -s "$API_URL/reverse?lat=-13.9626&lon=33.7741&key=$API_KEY")
STATUS=$(curl -s -o /dev/null -w "%{http_code}" "$API_URL/reverse?lat=-13.9626&lon=33.7741&key=$API_KEY")
check "returns 200" "200" "$STATUS"
if echo "$RESPONSE" | grep -q "Malawi"; then
    echo "  ✓ Response contains Malawi"
    PASS=$((PASS + 1))
else
    echo "  ✗ Response missing Malawi"
    echo "    Got: $(echo "$RESPONSE" | head -c 200)"
    FAIL=$((FAIL + 1))
fi

# 5. Search
echo "[5/7] Search..."
STATUS=$(curl -s -o /dev/null -w "%{http_code}" "$API_URL/search?q=Lilongwe&key=$API_KEY")
check "returns 200" "200" "$STATUS"

# 6. Missing params (lon missing, but valid key)
echo "[6/7] Missing parameters..."
STATUS=$(curl -s -o /dev/null -w "%{http_code}" "$API_URL/reverse?lat=-13.96&key=$API_KEY")
check "returns 400" "400" "$STATUS"

# 7. Admin list keys
echo "[7/7] Admin endpoints..."
STATUS=$(curl -s -o /dev/null -w "%{http_code}" "$API_URL/admin/keys?admin_key=$ADMIN_KEY")
check "returns 200" "200" "$STATUS"

# Summary
echo ""
echo "======================================"
echo "  Results: $PASS passed, $FAIL failed"
echo "======================================"

if [ $FAIL -gt 0 ]; then
    exit 1
fi
