# Final engineering review

Review basis: `PLAN.md`, `AGENTS.md`, the Go backend, React frontend, OpenAPI
contract, CI workflows, benchmark report, and the captured Playwright showcase.

## Findings

### Strengths verified

- **Algorithm correctness:** inverted-index tests verify postings, term
  frequencies, positions, updates, deletions, persistence recovery, and
  concurrent access. Search tests verify BM25 ranking, AND/OR queries, phrases,
  deterministic ties, autocomplete, highlighting, and edge cases.
- **Concurrency:** the index protects shared maps with an `RWMutex`; ingestion
  uses a fixed worker pool, channels, cancellation, and race-detector coverage.
  The container smoke test also exercises service restart behavior.
- **Database reliability:** SQLite uses the pure-Go driver, WAL mode, busy
  timeout, foreign keys, migrations, parameterized queries, and a uniqueness
  constraint for content hashes. Container data survived a restart test.
- **API security baseline:** request bodies, metadata, search strings, limits,
  and timeouts are bounded; SQL is parameterized; logs do not include document
  bodies or credentials; containers run without root privileges.
- **Maintainability:** HTTP handlers, service coordination, algorithms,
  persistence, and frontend API types are separated. OpenAPI and deployment
  instructions are committed with the project.
- **Measured performance:** benchmark and k6 values in `BENCHMARKS.md` are
  actual local runs, with methodology and limitations stated.

### Known concerns and follow-up work

- **Index snapshot ordering:** concurrent API ingests can each save a snapshot.
  Atomic rename prevents a partial file, but a slower older save could replace a
  newer snapshot. The SQLite corpus remains authoritative on restart, but a
  future write coordinator should serialize snapshot publication.
- **Query-time aggregation:** `AverageDocumentLength` scans all indexed
  documents for each query. Profiling identified this as a real CPU cost; a
  maintained aggregate can be evaluated after correctness tests and benchmarks.
- **Allocation pressure:** highlighting compiles regular expressions per query.
  Profiling identified this as an allocation hotspot. A cached or token-aware
  highlighter is a future optimization, not an unverified change in this phase.
- **Persistence transaction boundary:** metadata is written before the in-memory
  index and snapshot. If indexing fails after the database write, recovery will
  rebuild from SQLite, but request-level rollback is not yet transactional.
- **Security scope:** there is no authentication, authorization, rate limiting,
  CORS policy, or tenant isolation. The application is suitable for local/demo
  use, not direct exposure to untrusted internet traffic.
- **Test breadth:** core algorithms and primary API/frontend flows are tested,
  but service-level failure injection, snapshot publication races, and broader
  browser accessibility coverage should be expanded.
- **Scope intentionally deferred:** crawling, additional formats, bulk ingest,
  API updates, filters, snippets, and cloud provisioning are not implemented.

## Final assessment

The current MVP is coherent and reviewable for a solo undergraduate project.
Its custom retrieval path, concurrency model, persistence strategy, and
deployment packaging are demonstrated and tested. The concerns above are
documented engineering tradeoffs and follow-up items, not claims of completed
production hardening.
