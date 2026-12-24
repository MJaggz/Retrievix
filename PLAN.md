# Retrievix Implementation Plan

Retrievix is a production-inspired concurrent full-text search engine built to demonstrate computer science fundamentals and entry-level software engineering practices. The canonical project name is **Retrievix**. “QueryForge” is treated as the former working name and is not used for new project artifacts.

This plan intentionally targets a solo undergraduate developer: the system should have clear boundaries, explainable algorithms, measurable performance, and a small operational footprint.

## 1. Goals and scope

Retrievix will ingest text documents, construct a custom searchable index, retrieve ranked results, expose a REST API, and present search and indexing performance through a React dashboard.

The core search engine will be implemented directly in Go. Elasticsearch, OpenSearch, SQLite FTS, and external search APIs will not be used as the core retrieval mechanism. SQLite will provide metadata and persistent index storage; its full-text-search extension will not be used for search execution.

### MVP requirements

- Create, replace, list, retrieve, and delete text documents.
- Normalize and tokenize document text deterministically.
- Detect duplicate content with a cryptographic content hash.
- Build a custom inverted index containing terms, postings, and document statistics.
- Support concurrent ingestion through a bounded worker pool using goroutines and channels.
- Persist document metadata and index state in SQLite.
- Support incremental indexing of new, changed, and deleted documents.
- Rank results using BM25.
- Expose a versioned REST API for ingestion, search, indexing status, and analytics.
- Provide a React, TypeScript, Vite, and Tailwind CSS dashboard.
- Add unit, integration, API, browser, and load tests using Vitest, Playwright, and k6.
- Add GitHub Actions for formatting, linting, testing, building, and security-oriented checks.

### Stretch goals

- Trie-based autocomplete with prefix search and popularity-aware suggestions.
- Highlight matching terms in result snippets.
- Phrase queries and optional field weighting.
- Search filters, pagination cursors, and configurable ranking parameters.
- Index snapshots and restore.
- Background compaction and index-generation management.
- Streaming or bulk ingestion from JSON Lines or a directory.
- Query-result caching with explicit invalidation.
- Prometheus-compatible metrics and a richer observability view.
- Multi-process indexing or a remote indexing service.
- Pluggable analyzers and language-specific normalization.
- Fuzzing, benchmark regression gates, and a distributed deployment profile.

## 2. Functional requirements

### Documents and ingestion

1. A document has a stable identifier, title, body, optional source URI, metadata, content hash, timestamps, and indexing status.
2. A document submission with an unchanged content hash must be idempotent.
3. A changed document must replace its previous postings without requiring a full reindex.
4. A deleted document must no longer appear in search results after the deletion is committed.
5. Bulk ingestion must apply backpressure rather than creating an unbounded number of goroutines or queued documents.
6. Failed documents must have an observable failure state and error message without stopping unrelated work.

### Search

1. A query is normalized with the same analyzer used for documents.
2. Search retrieves candidate documents from the custom inverted index.
3. Candidates are scored with BM25 and returned in descending score order.
4. Results include document identity, title, score, and a short matching snippet when available.
5. Empty, overlong, malformed, and unsupported queries receive clear validation errors.
6. Pagination must be deterministic for equal scores, using a stable secondary key such as document ID.

### Analytics

The system will record query count, latency distributions, result counts, ingestion throughput, queue depth, indexing failures, and index sizes. The dashboard will display recent values and basic trends without becoming a general-purpose monitoring system.

## 3. Non-functional requirements

- **Correctness:** index and query behavior must be deterministic for identical inputs and configuration.
- **Concurrency safety:** race-free behavior is required under concurrent ingestion, reads, and status requests.
- **Performance:** benchmark results must state dataset size, hardware, query mix, and configuration. No arbitrary performance claim will be accepted without a reproducible benchmark.
- **Availability:** a failed document or malformed request must not crash the server or corrupt existing index data.
- **Durability:** metadata and committed index changes must survive process restart.
- **Operability:** health, readiness, indexing status, and useful structured logs must be available.
- **Security:** validate payload sizes, avoid SQL injection through parameters, do not log secrets or full sensitive document contents, and configure CORS narrowly.
- **Maintainability:** keep packages cohesive, document important invariants, and prefer standard-library Go components unless a dependency has a clear purpose.
- **Portability:** development and CI must work on macOS Apple Silicon and Linux CI runners through documented commands and Docker Compose where needed.

## 4. Proposed system architecture

```text
React dashboard
       |
       v
HTTP REST API (Go)
       |
       +--> Document service --> ingestion queue --> worker pool
       |                                  |
       |                                  v
       |                         analyzer + index writer
       |
       +--> Search service --> analyzer --> index reader --> BM25 scorer
       |
       +--> Analytics service --> metrics repository
       |
       v
SQLite metadata and persistence layer
       ^
       |
Custom in-memory index with durable index segments/snapshots
```

The API layer should not contain indexing or ranking logic. Services coordinate use cases, repositories isolate SQLite, the analyzer owns text normalization, and the index package owns postings and lookup invariants.

The first implementation should use one Go process and one logical index. This keeps deployment and debugging achievable while leaving room for future index generations or a separate indexing process.

## 5. Suggested repository structure

```text
Retrievix/
├── cmd/
│   └── retrievix/              # server and CLI entry point
├── internal/
│   ├── analyzer/               # normalization and tokenization
│   ├── api/                    # HTTP handlers, routing, DTOs, errors
│   ├── analytics/              # counters, timers, summaries
│   ├── config/                 # environment and configuration parsing
│   ├── document/               # document domain and service
│   ├── index/                  # inverted index, postings, persistence
│   ├── ingest/                 # queues, jobs, worker pool
│   ├── repository/             # SQLite repositories and transactions
│   └── search/                 # query execution, BM25, pagination
├── web/
│   ├── src/
│   │   ├── api/
│   │   ├── components/
│   │   ├── pages/
│   │   ├── hooks/
│   │   └── types/
│   └── tests/
├── migrations/                 # numbered SQLite migrations
├── tests/
│   ├── integration/
│   └── fixtures/
├── benchmarks/                 # reproducible Go benchmarks and datasets
├── deploy/                     # Dockerfile and Compose files
├── .github/workflows/
├── go.mod
├── Makefile
├── PLAN.md
└── README.md
```

The exact package layout can change during implementation if package ownership becomes clearer, but HTTP, domain, persistence, and algorithm code should remain separated.

## 6. Data structures and algorithms

### Analyzer

The MVP analyzer will:

1. Validate UTF-8 input.
2. Convert text to a consistent case.
3. Split on non-letter and non-number boundaries.
4. Normalize or remove punctuation according to documented rules.
5. Drop empty tokens and optionally apply a small, explicit stop-word list only if benchmarks show it is beneficial.

The analyzer must be versioned or configuration-tagged. Changing normalization rules changes index semantics and should require a rebuild or an explicit compatibility decision.

### Inverted index

The logical structure is:

```text
term -> postings list
postings list -> (document ID, term frequency, optional positions)
document ID -> document length and field statistics
```

MVP postings need document ID and term frequency. Positions are reserved for phrase search. The index must maintain document frequency per term and total document count for BM25.

Reads should be safe while indexing occurs. The initial design should use immutable index snapshots or copy-on-write publication: workers build local changes, a single index writer applies a committed batch, then publishes a new read view. A simpler `sync.RWMutex` implementation is acceptable for the first milestone if benchmarks demonstrate that it meets the target.

#### Phase 4 implementation and complexity

The first implementation uses:

- `map[string]map[string]Posting` for term-to-document postings. Each posting stores document ID, term frequency, and sorted token positions.
- `map[string]documentEntry` for document lengths and the set of terms owned by each document. The term set makes replacement and deletion incremental rather than requiring a full index scan.
- `sync.RWMutex` for thread-safe readers and exclusive updates. Lookup returns copied postings so callers cannot mutate index state.
- Versioned JSON snapshots written to a temporary file, synced, and atomically renamed for recovery.

For a document of length `L` with `U` distinct terms, upsert is `O(L + U)` expected time: token positions are processed once and old postings are removed through the document's term set. Delete is `O(U)` expected time. Term lookup is `O(1)` expected map lookup plus `O(df log df)` to copy and sort the `df` returned postings by document ID. Space is `O(T + D + P)`, where `T` is distinct terms, `D` is indexed documents, and `P` is total stored token occurrences/positions. Snapshot save and load are linear in the serialized index size.

Alternatives considered:

- Sorted posting slices would reduce per-posting map overhead and improve sequential reads, but updates and deletions would require binary search plus slice movement or tombstones.
- A B-tree or skip list could support ordered iteration and range operations, but adds implementation complexity that the MVP does not need.
- Immutable segments with a merge policy would improve read concurrency and reduce writer lock duration at larger scale, but require manifest management and compaction.
- SQLite FTS and external search engines are intentionally excluded because the custom index is the learning and evaluation target.

The initial benchmark uses 2,000 four-token documents on an Apple M1. For a selective term appearing in one document, indexed lookup measured approximately `103 ns/op` versus `7.97 µs/op` for a naive full-corpus scan. These are development baselines, not production targets; future benchmarks must state corpus shape and query selectivity because match-all queries have different costs.

Phase 5's BM25 benchmark uses the same 2,000-document corpus and a selective query, measuring approximately `20.7 µs/op` on an Apple M1, including candidate retrieval, scoring, sorting, and result highlighting.

### BM25

Use the standard BM25 family with documented `k1` and `b` defaults, for example `k1 = 1.2` and `b = 0.75`. Scores must account for term frequency, document frequency, document length, and average document length. The implementation should include unit tests against hand-calculated examples.

### Trie autocomplete

Autocomplete is a stretch goal. Store normalized terms in a trie, with terminal markers and optional frequency counters. A prefix query walks the prefix path and traverses at most a configured number of nodes/results. The trie should be built from the vocabulary and published with the same index generation as the inverted index.

### Hashing and duplicates

Hash the canonical document content with SHA-256. Store the hash with the document and enforce an index on it. Duplicate policy should be explicit: the MVP rejects or links an identical content submission while preserving stable document IDs.

## 7. Database schema

SQLite is the persistence layer, not the search engine. Use parameterized statements, explicit migrations, foreign keys, and transactions.

### Core tables

- `documents`: `id`, `title`, `body` or content reference, `source_uri`, `content_hash`, `status`, `created_at`, `updated_at`, `indexed_at`, and `error_message`.
- `document_metadata`: document ID, key, value; optional for MVP if a JSON metadata column is sufficient.
- `index_documents`: document ID, document length, index generation, and indexed timestamp.
- `index_terms`: term ID, normalized term, document frequency, and index generation.
- `index_postings`: term ID, document ID, term frequency, and optional serialized positions.
- `index_generations`: generation ID, analyzer version, state, document count, created time, and activation time.
- `ingestion_jobs`: job ID, document ID, status, attempts, error message, and timestamps.
- `query_metrics`: timestamp bucket, query count, total latency, error count, and result count; exact aggregation may remain in memory for MVP.

The initial schema should favor clarity over premature compression. If posting-table performance is insufficient, index snapshots or a compact binary posting representation can be introduced as a measured optimization.

## 8. API endpoints

Use `/api/v1` from the beginning. JSON responses should have consistent error shapes and request IDs.

### MVP endpoints

| Method | Endpoint | Purpose |
|---|---|---|
| `GET` | `/api/v1/health` | Process health check |
| `GET` | `/api/v1/ready` | Dependency and index readiness |
| `POST` | `/api/v1/documents` | Create or submit a document |
| `POST` | `/api/v1/documents/bulk` | Submit a bounded bulk-ingestion request |
| `GET` | `/api/v1/documents/{id}` | Retrieve document metadata/content |
| `DELETE` | `/api/v1/documents/{id}` | Delete a document and its postings |
| `GET` | `/api/v1/search?q=...` | Execute ranked search |
| `GET` | `/api/v1/index/status` | Report queue, generation, and failure status |
| `POST` | `/api/v1/index/rebuild` | Explicitly request a rebuild; protect with configuration/authentication if exposed |
| `GET` | `/api/v1/analytics/summary` | Return indexing and search metrics |

### Stretch endpoints

- `GET /api/v1/autocomplete?q=prefix`
- `GET /api/v1/search/explain?q=...`
- `GET /api/v1/documents?cursor=...`
- `POST /api/v1/index/snapshot`
- `POST /api/v1/index/restore`

## 9. Concurrency strategy

The ingestion pipeline will use bounded channels and a worker pool:

1. The API validates and persists an ingestion job.
2. A dispatcher places the job on a bounded channel.
3. A fixed number of workers load the document, analyze text, compute statistics, and prepare an index update.
4. Workers send update messages to a single index writer or batch coordinator.
5. The writer applies a transactionally consistent batch and publishes the resulting index generation.
6. Job status is committed as succeeded or failed.

Important invariants:

- The queue has a configured maximum size.
- Shutdown closes intake, drains or cancels work according to policy, and waits for workers.
- A document update removes or supersedes old postings atomically with the new postings.
- Search readers never observe a partially applied update.
- SQLite writes are serialized through a repository strategy appropriate to SQLite’s locking model.
- Context cancellation propagates from HTTP requests to work that is safe to cancel.
- Race detector runs in CI.

Initial concurrency knobs should be configuration values: worker count, queue capacity, batch size, and flush interval. Defaults should be conservative and benchmarked rather than tuned by guesswork.

## 10. Testing strategy

### Go tests

- Analyzer table tests for punctuation, Unicode, casing, empty input, and deterministic output.
- Inverted-index tests for add, update, delete, lookup, persistence, and duplicate handling.
- BM25 tests with hand-calculated expected scores and tie-breaking.
- Worker-pool tests for bounded queues, cancellation, failures, shutdown, and no lost jobs.
- Repository tests against temporary SQLite databases and migrations.
- HTTP handler tests for validation, status codes, error bodies, and request IDs.
- Race tests using `go test -race ./...`.
- Benchmarks for tokenization, indexing, and search at defined dataset sizes.

### Frontend tests

- Vitest component and hook tests for API states, loading, errors, empty results, and analytics formatting.
- Playwright smoke flows for document ingestion, searching, result display, and analytics navigation.

### Integration and load tests

- Start the Go service and SQLite environment, ingest fixtures, and verify search results through HTTP.
- Use k6 for ingestion throughput, concurrent search, mixed read/write traffic, and error-rate checks.
- Record hardware, dataset, worker count, and query mix with every benchmark result.

## 11. CI/CD strategy

GitHub Actions should initially run on pull requests and pushes to the default branch:

1. Go formatting and static checks.
2. Go unit and integration tests with the race detector where practical.
3. Go build and benchmark smoke checks.
4. Frontend install, type check, lint, build, and Vitest tests.
5. Playwright tests in a supported browser environment.
6. Docker image build and Compose smoke test when Docker configuration exists.
7. Dependency and vulnerability checks.

CI should cache Go modules and npm package data, pin major tool versions, publish test reports, and avoid requiring secrets for ordinary pull requests. Deployment is out of MVP scope; the first pipeline should establish build confidence rather than automatically deploy production.

## 12. Git branch and commit strategy

Use a small, reviewable workflow:

- `main`: stable, buildable branch.
- `feature/<short-name>`: focused feature work.
- `fix/<short-name>`: defect fixes.
- `docs/<short-name>`: documentation-only changes.

Keep commits small and single-purpose. Prefer imperative messages such as:

- `docs: add implementation plan`
- `feat(index): add term postings lookup`
- `test(search): cover BM25 tie breaking`
- `fix(ingest): drain workers on shutdown`

Each pull request should explain behavior, tests run, performance impact, and any migration implications. Do not mix broad formatting changes with functional changes.

## 13. Implementation phases

### Phase 0: decisions and project skeleton

- Confirm this plan and the MVP boundary.
- Decide document format, duplicate policy, analyzer rules, BM25 defaults, and initial performance targets.
- Establish Go and frontend workspace conventions without implementing search behavior.
- Define configuration and migration conventions.

### Phase 1: domain, analyzer, and persistence foundation

- Define document and search domain types.
- Implement SQLite migrations and document repository.
- Implement deterministic analyzer and content hashing.
- Add unit and repository tests.

### Phase 2: custom index and basic search

- Implement postings, document statistics, term lookup, and index updates.
- Implement BM25 and deterministic ranking.
- Add index persistence/reload behavior.
- Expose a minimal search service and API.

### Phase 3: concurrent ingestion

- **Implemented:** TXT and Markdown loading with file metadata extraction, UTF-8 validation, normalization, token counts, SHA-256 hashing, and generated document IDs.
- **Implemented:** SQLite document persistence, migrations, unique content-hash detection, configurable worker pool, context cancellation, structured errors, and graceful process shutdown.
- **Implemented:** local `cmd/retrievix-ingest` command and reproducible ingestion tests.
- Incremental update/delete behavior, ingestion status endpoints, and indexing remain later work; this phase does not build search postings.

### Phase 7: frontend dashboard

- **Implemented:** responsive React/Vite/TypeScript/Tailwind dashboard connected to
  the live Go API.
- **Implemented:** document submission, ranked search, highlighting, autocomplete,
  preview, document management, index statistics, and latency views.
- **Implemented:** typed API client, reusable components, loading/empty/error
  states, Vitest component/client tests, and a Playwright upload/search workflow.

### Phase 4: custom inverted index

- **Implemented:** thread-safe term postings with term frequency, document frequency, token positions, document lengths, update replacement, and deletion.
- **Implemented:** atomic persistent snapshots and index recovery validation.
- **Implemented:** concurrent read/write tests and a benchmark comparing posting lookup with naive document scanning.
- BM25 scoring, REST search integration, and phrase-query execution remain subsequent work.

### Phase 5: search ranking and retrieval

- **Implemented:** configurable BM25 scoring using `idf = ln(1 + (N - df + 0.5) / (df + 0.5))` and document-length normalization with `k1` and `b`.
- **Implemented:** normalized multi-term queries, explicit Boolean `AND`/`OR`, phrase matching from token positions, deterministic top-K results, and HTML-escaped match highlighting.
- **Implemented:** trie autocomplete ordered by document frequency and lexicographic tie-breaking.
- **Implemented:** known-corpus ranking tests, edge-case query tests, large-result top-K tests, and search benchmarks.
- REST API wiring and dashboard search views remain subsequent integration work.

### Phase 8: reliability, packaging, and CI

- **Implemented:** reproducible Go benchmark suite for configurable 100, 1,000,
  10,000, and hardware-permitting 100,000 document workloads, including indexed
  versus naive lookup, sequential versus concurrent ingestion, snapshot size,
  allocation reporting, and CPU/memory profiling commands.
- **Implemented:** k6 constant-arrival-rate search workload and documented
  methodology/results in `BENCHMARKS.md`.
- **Implemented:** multi-stage backend and frontend images, non-root runtime
  users, health checks, persistent Compose storage, JSON logging, graceful
  shutdown, and containerized persistence smoke tests.
- **Implemented:** CI benchmark smoke coverage, container builds, and container
  smoke/persistence verification.

### Phase 6: REST search API

- **Implemented:** dependency-injected Go REST handlers for ingestion, document retrieval/deletion, search, autocomplete, index statistics, metrics, readiness, and health.
- **Implemented:** centralized JSON errors, request IDs, structured request logging, request timeouts, upload/query limits, strict JSON decoding, pagination, and HTTP status handling.
- **Implemented:** OpenAPI 3 documentation at `docs/openapi.yaml` and API integration tests covering the primary lifecycle and validation paths.
- Dashboard integration, bulk-ingestion endpoints, and authentication remain later work.

### Phase 9: stretch capabilities

- Add autocomplete, snippets/highlighting, phrase search, filtering, snapshots, and observability only after MVP acceptance criteria pass.

## 14. Acceptance criteria

The MVP is complete when:

- A clean checkout builds the Go service and frontend using documented commands.
- Documents can be created, updated, deleted, and retrieved through the API.
- Duplicate content is detected consistently.
- Concurrent ingestion completes without data races, lost jobs, or partially visible postings.
- Restarting the service preserves committed documents and index behavior.
- Search returns correct ranked results for a documented fixture corpus using BM25.
- The implementation does not use Elasticsearch, OpenSearch, SQLite FTS, or an external search API for core retrieval.
- The dashboard supports the primary ingestion, search, status, and analytics workflows.
- Unit, integration, Vitest, Playwright, and CI checks pass.
- k6 scenarios produce documented baseline measurements.
- API errors, shutdown behavior, configuration, and migration procedures are documented.

### Phase 3 ingestion acceptance

- TXT, Markdown, and `.markdown` files are accepted; other formats are rejected explicitly.
- Empty and invalid UTF-8 files fail without being persisted.
- Each accepted document receives a stable-format unique ID and SHA-256 content hash.
- Metadata and document content survive SQLite persistence and process restart.
- Duplicate content is detected by a database uniqueness constraint even with concurrent workers.
- Worker count is configurable and work is bounded by the supplied path list and worker pool.
- Context cancellation stops intake and workers report canceled jobs without leaking goroutines.
- `go test`, `go vet`, `go test -race`, and both ingestion binaries build successfully.

### Phase 4 index acceptance

- Term lookups return the correct documents, frequencies, and token positions.
- Reindexing a document removes stale terms and publishes the replacement postings atomically under the write lock.
- Deleting a document removes its postings and document statistics without affecting other documents.
- Concurrent readers and writers pass the race detector and never expose mutable internal slices.
- A saved snapshot can be loaded into a new index with equivalent documents, postings, positions, and generation.
- The benchmark reports both custom posting lookup and naive full-corpus scan results.
- No external search engine or SQLite FTS is used.

### Phase 5 search acceptance

- BM25 scores are calculated directly from term frequency, document frequency, corpus size, and document-length normalization.
- `k1`, `b`, top-K, and highlight window are configurable and validated.
- AND queries return documents matching every clause; OR queries return the union.
- Quoted phrases require adjacent token positions and do not match separated terms.
- Results are sorted by descending score and document ID for exact score ties.
- Empty, missing-term, repeated-term, malformed, and large-result queries are covered by tests.
- Autocomplete returns prefix matches by document frequency with deterministic lexical ties.
- No external ranking engine, SQLite FTS, or search API is used.

### Phase 6 API acceptance

- REST handlers use injected application services and do not contain indexing or ranking algorithms.
- Ingest, retrieve, delete, search, autocomplete, stats, metrics, ready, and health endpoints are documented and tested.
- JSON errors use consistent codes and messages with appropriate 4xx/5xx status codes.
- Request bodies, query strings, pagination, and autocomplete limits are validated and bounded.
- Request IDs, structured request logs, and per-request timeouts are enabled.
- OpenAPI documentation matches the implemented public endpoints.

### Phase 7 frontend acceptance

- The dashboard uses the live Go API for search, ingestion, document management,
  autocomplete, statistics, and performance metrics.
- Search results expose deterministic ranking and highlighted terms, with clear
  loading, empty, error, and responsive states.
- Vitest, Playwright, TypeScript, lint, and production build checks pass.

### Phase 8 performance and deployment acceptance

- Benchmark runs are reproducible from documented commands and report actual
  local measurements without hard-coded claims.
- Indexed retrieval and concurrent ingestion are compared with baseline methods;
  correctness tests remain green.
- `docker compose -f deploy/docker-compose.yml up --build` starts the backend and
  frontend with health checks and a persistent SQLite volume.
- Container smoke tests verify health, frontend availability, and data surviving
  a backend/frontend restart.
- CI builds both images and runs the container smoke test without disabling
  security or correctness checks.

## 15. Risks and tradeoffs

| Risk or tradeoff | Mitigation |
|---|---|
| A custom index becomes too complex | Keep the MVP term/posting model simple; add positions and compression only when needed |
| SQLite write contention | Serialize index writes, batch transactions, and measure before redesigning |
| In-memory index and durable state diverge | Use explicit index generations and atomic publication/reload tests |
| Concurrent updates expose stale postings | Apply document replacement as one logical commit and test update/delete races |
| BM25 appears correct but is subtly wrong | Use hand-calculated fixtures and compare against independently calculated expected values |
| Analyzer changes invalidate old indexes | Version analyzer configuration and require rebuilds when semantics change |
| Performance goals are arbitrary | Define targets after representative fixtures and record reproducible benchmarks |
| Frontend expands beyond the project goal | Limit the dashboard to ingestion, search, status, and analytics MVP views |
| Docker adds operational overhead too early | Keep local development runnable without Docker; use Docker when integration or packaging requires it |
| Search security concerns are overlooked | Bound request sizes, validate input, parameterize SQL, and avoid sensitive logging |

## 16. Immediate next decisions before coding

1. Approve this MVP boundary and defer stretch goals.
2. Choose the initial document payload and duplicate policy.
3. Set a small benchmark corpus and initial latency/throughput targets.
4. Decide whether document bodies live directly in SQLite for MVP or in filesystem/object storage with SQLite metadata.
5. Confirm the first API response shape and frontend routes.
6. Decide whether Docker Compose is needed for the first local integration milestone; Docker Desktop can remain closed until that point.

No application code should be written until these decisions and this plan have been reviewed.
