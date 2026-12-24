# Retrievix

Retrievix is a concurrent, production-inspired full-text search engine. The implementation plan is in [PLAN.md](PLAN.md), and repository rules are in [AGENTS.md](AGENTS.md).

## Setup

Prerequisites: Go 1.27+, Node.js 24+, npm, SQLite, and Docker Desktop when container checks or Compose workflows are needed.

```sh
cp .env.example .env
go mod download
cd web && npm ci && cd ..
```

The backend currently exposes only setup smoke endpoints:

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

## Checks

```sh
make fmt-check
make backend-check
make frontend-check
make infra-check
```

`make infra-check` requires Docker Desktop to be running. The application does not yet implement document ingestion or search; those begin only after the project-setup milestone is reviewed.

## SQLite choice

Retrievix uses `modernc.org/sqlite`, a pure-Go SQLite driver. This avoids CGO requirements and makes local Apple Silicon and Linux CI builds more consistent. The driver is isolated behind `internal/repository` so it can be replaced if measured performance or feature needs require it.
