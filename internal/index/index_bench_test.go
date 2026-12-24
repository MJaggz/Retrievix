package index

import (
	"strconv"
	"testing"
)

func benchmarkCorpus() ([][]string, *Index) {
	corpus := make([][]string, 2000)
	idx := New()
	for i := range corpus {
		corpus[i] = []string{"document", "search", "term", "group" + strconv.Itoa(i%2000)}
		_ = idx.Upsert(strconv.Itoa(i), corpus[i])
	}
	return corpus, idx
}

func BenchmarkInvertedIndexLookup(b *testing.B) {
	_, idx := benchmarkCorpus()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if len(idx.Lookup("group1999")) == 0 {
			b.Fatal("expected postings")
		}
	}
}

func BenchmarkNaiveDocumentScan(b *testing.B) {
	corpus, _ := benchmarkCorpus()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		matches := 0
		for _, tokens := range corpus {
			for _, token := range tokens {
				if token == "group1999" {
					matches++
					break
				}
			}
		}
		if matches == 0 {
			b.Fatal("expected matches")
		}
	}
}
