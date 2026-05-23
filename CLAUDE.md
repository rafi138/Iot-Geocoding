# CLAUDE.md - Geocoding System

## Project Overview
Self-hosted geocoding system: Nominatim (OpenStreetMap) + Golang API gateway with API key authentication, integrated with a PHP tracking platform.

## Tech Stack
- **Geocoding**: Nominatim 5.3 (Docker), PostgreSQL 15 + PostGIS
- **API Gateway**: Go 1.21, gorilla/mux, SQLite (API keys)
- **Integration**: PHP client for existing tracking platform
- **Infra**: Docker Compose, Ubuntu Linux

## Quick Commands
```bash
# Start everything
bash scripts/start.sh

# Run setup (first time)
bash scripts/setup.sh

# Build API gateway
cd api-gateway && go build -o api-gateway .

# Run API gateway manually
NOMINATIM_URL=http://localhost:8080 SQLITE_PATH=api_keys.db ADMIN_API_KEY=<key> ./api-gateway

# Run tests
cd tests && bash test_api.sh
```

## Current Data
- **Malawi** only (`malawi-latest.osm.pbf`, ~60MB)
- Plan to expand later

## Ports
- 8080: Nominatim (Docker)
- 9000: API Gateway (Go)

## Key Files
- `api-gateway/main.go` - Entry point
- `api-gateway/internal/middleware/auth.go` - SQLite API key validation
- `api-gateway/internal/middleware/ratelimit.go` - Token bucket rate limiter (1000 req/min)
- `api-gateway/internal/nominatim/client.go` - Nominatim HTTP client
- `nominatim/docker-compose.yml` - Nominatim + PostgreSQL
- `php-integration/geocoder.php` - PHP drop-in replacement

## Environment Variables
See `api-gateway/.env` for configuration.
