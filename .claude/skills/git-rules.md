# Git Rules

## Commit Convention
- Use conventional commits: `feat:`, `fix:`, `chore:`, `docs:`, `refactor:`
- Keep commit messages under 72 characters
- Always include a short body explaining WHY, not WHAT
- Do NOT add co-author lines (no `Co-Authored-By`)

## Branch Strategy
- `main` - production-ready code
- `dev` - active development
- `feat/<name>` - new features
- `fix/<name>` - bug fixes

## Before Committing
- Run `bash tests/test_api.sh` to verify nothing is broken
- Check `go vet ./...` in api-gateway/
- Ensure no secrets in committed files (API keys, .env, key.txt are gitignored)

## Never Commit
- API keys, secrets, .env files
- Binary files (api-gateway binary)
- OSM data files (*.osm.pbf)
- Database files (api_keys.db)
- PostgreSQL data (pgdata/)
