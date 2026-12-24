# Retrievix technical interview notes

## Why an inverted index?

A naive search scans every document and token for every query. Retrievix instead
maps a normalized term to a posting list. A posting stores the document ID, term
frequency, and token positions. Candidate retrieval is proportional to the
relevant posting lists rather than the full corpus, while positions support
phrase matching. The implementation copies postings on lookup to preserve
encapsulation.

## BM25

BM25 combines term frequency, inverse document frequency, and document-length
normalization. Term frequency has diminishing returns through `k1`; uncommon
terms receive higher IDF; `b` controls how strongly long documents are
normalized. Results are sorted by score and then document ID for deterministic
output. The implementation uses the formula documented in the README and tests
known ranking cases directly.

## Go concurrency model

Ingestion creates a bounded jobs channel and a fixed number of workers. Each
worker loads and stores one document, reports a result, and exits when the jobs
channel closes or the context is canceled. A `WaitGroup` closes the result
channel after all workers finish. The index uses a read/write mutex: lookups can
run concurrently, while upserts, updates, and deletes are exclusive.

Important tradeoff: concurrent workers do not automatically improve throughput.
The measured fixture was faster with four workers at 100 documents but slower at
1,000 and 10,000, so worker count remains configurable and no unsupported claim
is made.

## Database design

SQLite stores document identity, paths, metadata, body text, token count, hash,
and timestamps. Migrations create the schema and enable foreign keys. A unique
content hash rejects duplicate documents even when workers race. WAL mode and a
busy timeout improve concurrent read/write behavior. The custom index is kept in
memory and persisted as an atomic JSON snapshot; SQLite remains the source from
which the index can be rebuilt on restart.

## API and error handling

Handlers validate input, impose request timeouts and size limits, call injected
services, and return structured JSON errors. The service layer owns indexing and
ranking decisions, keeping HTTP code thin. Request IDs and durations are logged
through `slog`; document bodies and credentials are not logged.

## Profiling discussion

The captured CPU profile showed map iteration and average document length
calculation as leading costs. The allocation profile showed regular-expression
compilation in highlighting and index setup as significant contributors. These
observations support caching aggregates and reusing highlighter machinery as
future experiments, with correctness and benchmark comparisons required before
adoption.

## Design limitations to explain honestly

This is not a multi-tenant internet service: authentication, authorization,
rate limiting, and cloud provisioning are intentionally outside the MVP. The
initial file-ingestion command persists documents but does not index them; the
REST ingestion path does. API updates, crawling, filters, snippets, and broader
file formats are future work.
