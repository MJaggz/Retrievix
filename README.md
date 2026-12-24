# Retrievix

Retrievix is a concurrent, production-inspired full-text search engine. The implementation plan is in [PLAN.md](PLAN.md), and repository rules are in [AGENTS.md](AGENTS.md).

## Setup

Prerequisites: Go 1.27+, Node.js 24+, npm, SQLite, and Docker Desktop when container checks or Compose workflows are needed.

```sh
cp .env.example .env
go mod download
cd web && npm ci && cd ..
```

Run the dashboard with the Go API available on port 8080:

```sh
make run
# in another terminal
cd web && npm run dev
```

The Vite development server proxies `/api` requests to the backend. Set
`VITE_API_BASE_URL` only when the API is hosted at a different base URL.

The backend exposes versioned health and search API endpoints:

```sh
make run
curl http://localhost:8080/api/v1/health
```

Phase 3 also provides a local ingestion command for TXT and Markdown files:

```sh
RETRIEVIX_DATABASE_PATH=./data/retrievix.db \
  go run ./cmd/retrievix-ingest -workers 4 tests/fixtures/ingestion/*
```

Ingestion stores document metadata, the original body, token counts, and SHA-256 content hashes in SQLite. Duplicate content is reported without creating a second document. Search indexing is intentionally not part of this command yet.

## REST API

The server exposes document ingestion, retrieval, deletion, search, autocomplete, index statistics, metrics, readiness, and health endpoints under `/api/v1`. The complete contract is in [docs/openapi.yaml](docs/openapi.yaml).

```sh
curl -X POST http://localhost:8080/api/v1/documents \
  -H 'Content-Type: application/json' \
  -d '{"title":"Retrievix","body":"Concurrent full-text search","format":"txt"}'

curl 'http://localhost:8080/api/v1/search?q=full%20text&page=1&per_page=20'
```

## Checks

```sh
make fmt-check
make backend-check
make frontend-check
make infra-check
```

The frontend checks include Vitest and a Playwright smoke workflow. Playwright
requires Chromium; install it once with `cd web && npx playwright install chromium`.

`make infra-check` requires Docker Desktop to be running. Search API requests are bounded by configured body, query, pagination, and timeout limits.

## Deployment

Start the production-shaped backend and frontend locally with persistent SQLite
storage:

```sh
docker compose -f deploy/docker-compose.yml up --build
```

The dashboard is available at `http://localhost:3000`; the API is available at
`http://localhost:8080`. The `retrievix-data` volume retains the SQLite database
and index across container restarts. `make container-smoke` verifies health,
frontend availability, and persistence after a restart.

The backend emits JSON logs by default. Set `RETRIEVIX_LOG_FORMAT=text` for
human-readable local logs. Optional cloud deployment can use the same images in
a managed container service with a persistent volume; no paid resources are
required or provisioned by this repository. See [docs/deployment.md](docs/deployment.md)
for the deployment checklist and cloud options.

## Performance benchmarks

Run reproducible Go benchmarks for 100, 1,000, and 10,000 document workloads:

```sh
RETRIEVIX_BENCH_SIZES="100 1000 10000" make benchmark
```

Use `RETRIEVIX_BENCH_SIZES="100000"` only when the machine has enough memory.
The benchmark output, environment, methodology, and measured results are
recorded in [BENCHMARKS.md](BENCHMARKS.md). Run the k6 API load test with the
server running using `k6 run performance/k6-search.js`.

## SQLite choice

Retrievix uses `modernc.org/sqlite`, a pure-Go SQLite driver. This avoids CGO requirements and makes local Apple Silicon and Linux CI builds more consistent. The driver is isolated behind `internal/repository` so it can be replaced if measured performance or feature needs require it.
