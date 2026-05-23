# Architecture

## System Diagram

```
PHP Platform
    |
    v
API Gateway (Go :9000)
    |-- auth middleware (SQLite)
    |-- rate limiter (1000 req/min/key)
    |-- /reverse, /search -> proxy to Nominatim
    |-- /admin/keys -> CRUD API keys
    |-- /health
    |
    v
Nominatim (Docker :8080)
    |
    v
PostgreSQL 15 + PostGIS (Docker)
```

## Components

### Nominatim (`nominatim/`)
- Docker-based, image `mediagis/nominatim:5.3`
- PostgreSQL 15 with PostGIS 3.3
- OSM data mounted from `nominatim/osm/`
- Import runs on first start, then data persists in `pgdata/`
- Currently: Malawi only

### API Gateway (`api-gateway/`)
- Go 1.21 binary, runs on port 9000
- **No framework bloat** - just gorilla/mux
- SQLite for API key storage (file: `api_keys.db`)
- Token bucket rate limiting per API key
- Proxies requests to Nominatim, returns raw JSON
- Admin endpoints protected by separate admin key

### PHP Integration (`php-integration/`)
- Drop-in replacement for existing `gc/nominatim.php`
- Auto-fallback to public Nominatim if local is down
- Compatible with `$_GET['cmd']` pattern from existing platform

## Data Flow

1. PHP platform calls `GET /reverse?lat=X&lon=Y&key=Z`
2. API gateway validates key against SQLite
3. Rate limit check (1000/min per key)
4. Proxy to `http://nominatim:8080/reverse?...` (or localhost:8080 outside Docker)
5. Return Nominatim JSON response

## Scaling Path
- Add more `.osm.pbf` files -> reimport
- Multiple Nominatim replicas behind load balancer
- Replace SQLite with PostgreSQL for API keys
- Add Redis for distributed rate limiting
- Planet import needs 100GB+ RAM, 1TB+ disk
