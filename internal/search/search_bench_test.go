package search

import (
	"os"
	"strconv"
	"testing"

	"github.com/MJaggz/Retrievix/internal/index"
)

func benchmarkSearcher() *Searcher {
	idx := index.New()
	documents := make(map[string]Document, benchmarkSearchDocumentCount())
	for i := 0; i < benchmarkSearchDocumentCount(); i++ {
		id := "doc-" + strconv.Itoa(i)
		documents[id] = Document{ID: id, Body: "document search term group" + strconv.Itoa(i%2000)}
		_ = idx.Upsert(id, []string{"document", "search", "term", "group" + strconv.Itoa(i%2000)})
	}
	searcher, _ := New(idx, documents, Config{K1: 1.2, B: 0.75, TopK: 10, HighlightWindow: 80})
	return searcher
}

func benchmarkSearchDocumentCount() int {
	count, err := strconv.Atoi(os.Getenv("RETRIEVIX_BENCH_DOCS"))
	if err != nil || count < 1 {
		return 2000
	}
	return count
}

func BenchmarkBM25Search(b *testing.B) {
	searcher := benchmarkSearcher()
	target := "group" + strconv.Itoa((benchmarkSearchDocumentCount()-1)%2000)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		results, err := searcher.Search(target)
		if err != nil || len(results) == 0 {
			b.Fatal(err)
		}
	}
}
