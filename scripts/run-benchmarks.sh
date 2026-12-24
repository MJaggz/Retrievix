#!/usr/bin/env sh
set -eu

sizes="${RETRIEVIX_BENCH_SIZES:-100 1000 10000}"
workers="${RETRIEVIX_BENCH_WORKERS:-4}"
for size in $sizes; do
  echo "=== RETRIEVIX_BENCH_DOCS=$size ==="
  RETRIEVIX_BENCH_DOCS="$size" RETRIEVIX_BENCH_WORKERS="$workers" \
    go test ./internal/index ./internal/search ./internal/ingest \
      -run '^$' -bench 'Benchmark(InvertedIndexLookup|NaiveDocumentScan|IndexSnapshotSize|BM25Search|SequentialIngestion|ConcurrentIngestion)$' \
      -benchmem -benchtime="${RETRIEVIX_BENCH_TIME:-1s}"
done

echo "Profile example:"
echo "RETRIEVIX_BENCH_DOCS=10000 go test ./internal/search -run '^$' -bench BenchmarkBM25Search -cpuprofile cpu.out -memprofile mem.out"
