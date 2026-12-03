# URL Shortener

A small Go URL-shortening API backed by PostgreSQL and Redis.

## Run

Requires Docker with Compose.

```bash
docker compose up --build
```

Health check: `http://localhost:8080/health`

Create a short link:

```bash
curl -X POST http://localhost:8080/api/links \
  -H 'Content-Type: application/json' \
  -d '{"url":"https://go.dev"}'
```

Open `http://localhost:8080/<code>` to follow the redirect.

## Stop

```bash
docker compose down
# Remove local database data too:
docker compose down -v
```

## Current scope

This is an educational starter implementation. Before presenting it as a portfolio project, review the code and add: collision-safe code generation with retry, stricter URL parsing, request size limits, rate limiting, structured logging, integration tests, and link click analytics. The current implementation stores links in PostgreSQL and caches lookups in Redis.
