package search

import (
	"strconv"
	"testing"

	"github.com/MJaggz/Retrievix/internal/index"
)

func benchmarkSearcher() *Searcher {
	idx := index.New()
	documents := make(map[string]Document, 2000)
	for i := 0; i < 2000; i++ {
		id := "doc-" + strconv.Itoa(i)
		documents[id] = Document{ID: id, Body: "document search term group" + strconv.Itoa(i%2000)}
		_ = idx.Upsert(id, []string{"document", "search", "term", "group" + strconv.Itoa(i%2000)})
	}
	searcher, _ := New(idx, documents, Config{K1: 1.2, B: 0.75, TopK: 10, HighlightWindow: 80})
	return searcher
}

func BenchmarkBM25Search(b *testing.B) {
	searcher := benchmarkSearcher()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		results, err := searcher.Search("group1999")
		if err != nil || len(results) != 1 {
			b.Fatal(err)
		}
	}
}
