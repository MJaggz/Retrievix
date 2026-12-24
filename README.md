# Retrievix

Retrievix is a production-inspired concurrent full-text search engine written
in Go, with a React and TypeScript dashboard. It ingests text documents, builds a
custom inverted index, ranks results with BM25, provides autocomplete, persists
metadata in SQLite, and exposes search analytics through a REST API.

The project deliberately implements retrieval algorithms directly. Elasticsearch,
OpenSearch, SQLite FTS, and external search APIs are not used for core search.

## Features

- TXT and Markdown document ingestion with metadata extraction and SHA-256 duplicate detection
- Deterministic tokenization and text normalization
- Concurrent ingestion pipeline with goroutines, channels, worker pools, cancellation, and structured errors
- Thread-safe custom inverted index with posting lists, frequencies, positions, and document lengths
- Persistent SQLite document metadata and atomic JSON index snapshots
- BM25 ranking, Boolean AND/OR queries, phrase matching, top-K results, and highlighting
- Trie-based autocomplete with deterministic ordering
- Go REST API for documents, search, autocomplete, statistics, metrics, health, and readiness
- Responsive React/TypeScript/Vite/Tailwind dashboard
- Vitest, Playwright, Go tests, race detection, k6, Docker Compose, and GitHub Actions

## Technology stack

| Layer | Technology |
| --- | --- |
| Backend | Go 1.27+, standard library HTTP, `modernc.org/sqlite` |
| Retrieval | Custom inverted index, BM25, trie autocomplete |
| Frontend | React, TypeScript, Vite, Tailwind CSS |
| Persistence | SQLite metadata plus atomic JSON index snapshots |
| Testing | Go test/vet/race, Vitest, Playwright, k6 |
| Delivery | Docker, Docker Compose, GitHub Actions, govulncheck |

## Architecture

```mermaid
flowchart LR
    User[Browser user] --> UI[React TypeScript dashboard]
    UI -->|REST JSON| API[Go HTTP API]
    API --> Service[Application service]
    Service --> Analyzer[Normalizer and tokenizer]
    Service --> Search[BM25 searcher and trie]
    Search --> Index[Custom inverted index]
    Service --> SQLite[(SQLite document metadata)]
    Index --> Snapshot[(Atomic index snapshot)]
```

The API layer validates requests, applies timeouts, emits structured request
logs, and maps domain errors to JSON responses. The application service
coordinates persistence, analysis, indexing, ranking, metrics, and snapshots.
The algorithm packages do not depend on HTTP or SQLite.

```mermaid
sequenceDiagram
    participant C as Client
    participant H as HTTP handler
    participant S as Service
    participant D as SQLite
    participant I as Inverted index

    C->>H: POST /api/v1/documents
    H->>S: validated ingest request
    S->>S: normalize, tokenize, hash
    S->>D: persist metadata and body
    S->>I: atomically upsert postings
    S->>I: persist index snapshot
    H-->>C: 201 document response
```

## Inverted index and ranking

The index stores a map from each normalized term to a posting list. Each posting
contains a document ID, term frequency, and token positions. A separate document
map tracks document length and the terms owned by each document, making updates
and deletions possible without scanning the entire corpus. Access is protected
by an `RWMutex`; lookup returns copied postings so callers cannot mutate index
state.

For a term `t` in document `d`, Retrievix calculates BM25 directly:

```text
IDF(t) = ln(1 + (N - df(t) + 0.5) / (df(t) + 0.5))

score(t,d) = IDF(t) * ( tf(t,d) * (k1 + 1) ) /
            ( tf(t,d) + k1 * (1 - b + b * |d| / avgdl) )
```

`tf` rewards repeated terms, `IDF` gives more weight to uncommon terms, and the
document-length factor prevents long documents from winning solely because they
contain more words. Scores are sorted descending with document ID as the
deterministic tie-breaker. Token positions enable adjacent phrase matching.

## Concurrency model

The ingestion pipeline sends bounded path work through a channel to a fixed
worker pool. Workers honor `context.Context` cancellation and report each result
without leaking goroutines. The index uses a read/write lock for concurrent
lookups and serialized mutations. SQLite uses WAL mode and a busy timeout.
The HTTP server has bounded request sizes, timeouts, structured logging, and
graceful SIGINT/SIGTERM shutdown.

## Local installation and use

Prerequisites: Go 1.27+, Node.js 24+, npm, and Docker Desktop for container
checks.

```sh
git clone https://github.com/MJaggz/Retrievix.git
cd Retrievix
cp .env.example .env
go mod download
cd web && npm ci && cd ..
```

Run the development backend and dashboard in separate terminals:

```sh
make run
cd web && npm run dev
```

The dashboard is served by Vite at `http://localhost:5173` and proxies `/api`
to the Go service at `http://localhost:8080`.

For the production-shaped local deployment:

```sh
docker compose -f deploy/docker-compose.yml up --build
```

The dashboard is then at `http://localhost:3000`. SQLite and the index snapshot
are stored in the persistent `retrievix-data` volume.

## API documentation

The complete OpenAPI contract is in [docs/openapi.yaml](docs/openapi.yaml).
Public endpoints are:

| Method | Endpoint | Purpose |
| --- | --- | --- |
| `POST` | `/api/v1/documents` | Ingest a TXT/Markdown document |
| `GET` | `/api/v1/documents` | Paginated document listing |
| `GET` | `/api/v1/documents/{id}` | Retrieve one document |
| `DELETE` | `/api/v1/documents/{id}` | Delete a document and its postings |
| `GET` | `/api/v1/search?q=...` | BM25 search with pagination |
| `GET` | `/api/v1/autocomplete?q=...` | Trie-based suggestions |
| `GET` | `/api/v1/index/stats` | Index size and generation |
| `GET` | `/api/v1/metrics` | Query and ingestion counters |
| `GET` | `/api/v1/health` | Liveness check |
| `GET` | `/api/v1/ready` | Readiness check |

Successful responses use a `data` envelope. Errors use an `error` object with a
stable code and message. Request bodies, query strings, pagination, and upload
sizes are bounded and validated.

## Testing and CI

Run the local CI equivalents:

```sh
make fmt-check
make backend-check
make frontend-check
make infra-check
make container-smoke
```

The checks cover Go formatting, vet, unit tests, race detection, builds,
govulncheck, ESLint, TypeScript, Vitest, Playwright, npm audit, Docker image
builds, Compose validation, and SQLite persistence across container restart.

Regenerate the README screenshots with the actual application and live backend:

```sh
cd web
RETRIEVIX_PLAYWRIGHT_DB=/tmp/retrievix-screenshot.db \
RETRIEVIX_PLAYWRIGHT_INDEX=/tmp/retrievix-screenshot-index.json \
npm run screenshots
```

## Verified benchmark results

The full methodology and measured results are in [BENCHMARKS.md](BENCHMARKS.md).
The recorded local run used an Apple M1 and synthetic, repository-generated
documents:

| Documents | Indexed lookup | Naive scan | BM25 search | Index size |
| ---: | ---: | ---: | ---: | ---: |
| 100 | 117.0 ns/op | 470.2 ns/op | 14,116 ns/op | 59,136 bytes |
| 1,000 | 254.1 ns/op | 28,053 ns/op | 20,048 ns/op | 600,937 bytes |
| 10,000 | 350.6 ns/op | 35,555 ns/op | 92,039 ns/op | 5,917,938 bytes |

A separate four-VU, five-second k6 run against the live API recorded 1,676
successful requests: p50 0.722 ms, p95 1.40 ms, and p99 2.79 ms. These are
small local baseline measurements, not production capacity claims.

## Visual showcase

The following screenshots were captured from the implemented application at a
1440×900 desktop viewport using fictional demonstration documents and live local
metrics.

### Search interface

![Retrievix main search interface](docs/screenshots/01-search-interface.png)

The main view exposes the live index summary, search input, upload form, and
performance panel before a query is submitted.

### Ranked search results

![Retrievix ranked search results with highlighting](docs/screenshots/02-ranked-search-results.png)

The result card shows BM25 relevance, a highlighted matching term, and preview
access.

### Document upload interface

![Retrievix document upload interface](docs/screenshots/03-document-upload-interface.png)

The Documents view combines the upload form with the current persisted corpus.

### Document management

![Retrievix document management page](docs/screenshots/04-document-management.png)

Documents can be previewed or deleted, and the dashboard reflects the updated
index statistics.

### Performance analytics

![Retrievix performance analytics dashboard](docs/screenshots/05-performance-analytics.png)

The live performance panel reports completed queries, results served, ingestion
errors, and average query latency.

## Architectural tradeoffs

- A custom in-memory index makes the algorithms explicit and fast for the
  educational MVP, but uses more memory than a compressed production index.
- SQLite keeps the deployment simple and durable; a single-writer database can
  become a bottleneck at much higher ingestion volumes.
- Pure-Go SQLite avoids CGO and improves CI portability, with a possible runtime
  tradeoff against a tuned CGO driver.
- JSON snapshots are straightforward and atomic, but are not a compact or
  incremental storage format.
- The frontend uses a small single-page dashboard to keep the solo-developer
  scope achievable rather than introducing a larger routing/state framework.

## Known limitations and future improvements

- There is no authentication, authorization, rate limiting, or multi-tenant
  isolation; the deployment is intended for local/demo use.
- The initial ingestion command persists documents but does not build search
  postings; API ingestion does index immediately.
- API document updates, bulk ingestion, format extraction beyond TXT/Markdown,
  crawling, filters, and snippets remain future work.
- Search currently calculates average document length by scanning document
  statistics; profiling identifies this as a candidate for cached aggregates.
- Concurrent ingestion did not outperform sequential ingestion at every tested
  corpus size, so no unsupported optimization was added.
- Frontend component structure and service-level test coverage can be expanded
  as more product workflows are introduced.

See [docs/FINAL_REVIEW.md](docs/FINAL_REVIEW.md) for the final engineering
review and [docs/INTERVIEW_NOTES.md](docs/INTERVIEW_NOTES.md) for technical
discussion notes.
