# Self-Hosted Geocoding System

Nominatim + Golang API gateway with API key authentication.

## Quick Start

```bash
cd geocoding-system
bash scripts/setup.sh
bash scripts/start.sh
```

## Test

```bash
# Health check
curl http://localhost:9000/health

# Reverse geocode (Lilongwe, Malawi)
curl 'http://localhost:9000/reverse?lat=-13.9626&lon=33.7741&key=YOUR_API_KEY'

# Search
curl 'http://localhost:9000/search?q=Lilongwe&key=YOUR_API_KEY'
```

## API Endpoints

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/reverse?lat=&lon=&key=` | GET | Reverse geocode |
| `/search?q=&key=` | GET | Forward geocode |
| `/health` | GET | Health check |
| `/admin/keys` | POST | Create API key |
| `/admin/keys` | GET | List API keys |
| `/admin/keys/toggle?id=&admin_key=` | PUT | Enable/disable key |
| `/admin/keys?id=&admin_key=` | DELETE | Delete key |

API key can be passed as `?key=` query param or `X-API-Key` header.

## Admin Key Management

```bash
# Create a new key
curl -X POST "http://localhost:9000/admin/keys?admin_key=YOUR_ADMIN_KEY" \
  -H "Content-Type: application/json" -d '{"name":"Production"}'

# List keys
curl "http://localhost:9000/admin/keys?admin_key=YOUR_ADMIN_KEY"

# Toggle key
curl -X PUT "http://localhost:9000/admin/keys/toggle?id=1&admin_key=YOUR_ADMIN_KEY"
```

## PHP Integration

```php
require_once 'php-integration/geocoder.php';
$geocoder = new Geocoder('your-api-key');
$address = $geocoder->reverse(-13.9626, 33.7741);
```

## Configuration

Edit `api-gateway/.env`:

```bash
NOMINATIM_URL=http://localhost:8080
SERVER_PORT=9000
RATE_LIMIT_RPM=1000
ADMIN_API_KEY=your-admin-key
```

## Architecture

```
PHP Platform -> API Gateway (Go:9000) -> Nominatim (Docker:8080) -> PostgreSQL+PostGIS
                   |
              SQLite (API keys)
```

## Adding Countries

Add .osm.pbf to `nominatim/osm/` and update `PBF_PATH` in `nominatim/docker-compose.yml`.
For multiple countries, merge PBF files with `osmium merge`.

## Stop Services

```bash
# API gateway
kill $(cat /tmp/geocoding-api-gateway.pid)

# Nominatim
cd nominatim && docker compose down
```
