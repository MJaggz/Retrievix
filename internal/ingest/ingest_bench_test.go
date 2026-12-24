package ingest

import (
	"context"
	"os"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/MJaggz/Retrievix/internal/document"
)

type benchmarkLoader struct {
	documents map[string]document.Document
}

func (l benchmarkLoader) Load(_ context.Context, path string) (document.Document, error) {
	return l.documents[path], nil
}

type benchmarkStore struct {
	mu        sync.Mutex
	documents map[string]document.Document
}

func (s *benchmarkStore) Save(_ context.Context, doc document.Document) error {
	s.mu.Lock()
	s.documents[doc.ID] = doc
	s.mu.Unlock()
	return nil
}

func benchmarkIngestionFixture() ([]string, benchmarkLoader) {
	count := 1000
	if value, err := strconv.Atoi(os.Getenv("RETRIEVIX_BENCH_DOCS")); err == nil && value > 0 {
		count = value
	}
	paths := make([]string, count)
	documents := make(map[string]document.Document, count)
	now := time.Unix(0, 0).UTC()
	for i := range paths {
		path := "fixture-" + strconv.Itoa(i) + ".txt"
		paths[i] = path
		documents[path] = document.Document{ID: strconv.Itoa(i), Path: path, Body: "retrievix concurrent search benchmark document", CreatedAt: now, ModifiedAt: now}
	}
	return paths, benchmarkLoader{documents: documents}
}

func BenchmarkSequentialIngestion(b *testing.B) {
	paths, loader := benchmarkIngestionFixture()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		pipeline := Pipeline{Workers: 1, Store: &benchmarkStore{documents: make(map[string]document.Document)}, Loader: loader}
		results := pipeline.Run(context.Background(), paths)
		if Successful(results) != len(paths) {
			b.Fatalf("successful documents = %d, want %d", Successful(results), len(paths))
		}
	}
	b.ReportMetric(float64(len(paths)*b.N)/b.Elapsed().Seconds(), "docs/sec")
}

func BenchmarkConcurrentIngestion(b *testing.B) {
	paths, loader := benchmarkIngestionFixture()
	workers := 4
	if value, err := strconv.Atoi(os.Getenv("RETRIEVIX_BENCH_WORKERS")); err == nil && value > 0 {
		workers = value
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		pipeline := Pipeline{Workers: workers, Store: &benchmarkStore{documents: make(map[string]document.Document)}, Loader: loader}
		results := pipeline.Run(context.Background(), paths)
		if Successful(results) != len(paths) {
			b.Fatalf("successful documents = %d, want %d", Successful(results), len(paths))
		}
	}
	b.ReportMetric(float64(len(paths)*b.N)/b.Elapsed().Seconds(), "docs/sec")
}
