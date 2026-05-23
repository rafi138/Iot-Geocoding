# API Design

## Authentication
All public endpoints require an API key via:
- Query param: `?key=<api_key>`
- Header: `X-API-Key: <api_key>`

Admin endpoints require admin key via:
- Query param: `?admin_key=<admin_key>`
- Header: `X-Admin-Key: <admin_key>`

## Endpoints

### Public

#### GET /reverse
Reverse geocode coordinates to address.
```
GET /reverse?lat=-13.9626&lon=33.7741&key=ABC123
```
Returns Nominatim JSON with address, display_name, boundingbox, etc.

#### GET /search
Forward geocode address to coordinates.
```
GET /search?q=Lilongwe&key=ABC123
```
Returns array of matching places.

#### GET /health
Returns `OK` with status 200. No auth required.

### Admin

#### POST /admin/keys
Create a new API key.
```bash
curl -X POST "http://localhost:9000/admin/keys?admin_key=X" \
  -H "Content-Type: application/json" \
  -d '{"name":"Production Key"}'
```
Returns: `{"key": "...", "name": "Production Key"}`

#### GET /admin/keys
List all API keys.
```bash
curl "http://localhost:9000/admin/keys?admin_key=X"
```
Returns: array of `{id, key, name, enabled, created_at}`

#### PUT /admin/keys/toggle?id=N
Toggle a key enabled/disabled.
```bash
curl -X PUT "http://localhost:9000/admin/keys/toggle?id=1&admin_key=X"
```

#### DELETE /admin/keys?id=N
Delete an API key.
```bash
curl -X DELETE "http://localhost:9000/admin/keys?id=1&admin_key=X"
```

## Error Responses
All errors return:
```json
{"error": "description", "message": "optional details"}
```

| Status | Meaning |
|--------|---------|
| 400 | Missing/invalid parameters |
| 401 | Missing or invalid API key |
| 429 | Rate limit exceeded |
| 502 | Nominatim backend error |

## Rate Limiting
- 1000 requests per minute per API key
- Token bucket algorithm with 1-second refill granularity
- Configurable via `RATE_LIMIT_RPM` env var
