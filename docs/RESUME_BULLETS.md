# ATS-friendly resume bullets

- Built Retrievix, a concurrent Go full-text search engine with a custom
  thread-safe inverted index, BM25 ranking, phrase matching, trie autocomplete,
  SQLite persistence, and a typed React/TypeScript dashboard; verified indexed
  lookup at 117 ns/op versus 470 ns/op for naive scanning on a 100-document
  corpus and 350.6 ns/op versus 35,555 ns/op on 10,000 documents.

- Designed a cancellable Go worker-pool ingestion pipeline and production-shaped
  REST/Docker deployment with health checks, non-root containers, atomic index
  snapshots, Playwright/Vitest/Go race tests, and k6 API measurements of 0.722 ms
  p50, 1.40 ms p95, and 2.79 ms p99 latency in a four-VU local baseline.
