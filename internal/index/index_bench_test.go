package index

import (
	"os"
	"strconv"
	"testing"
)

func benchmarkCorpus() ([][]string, *Index) {
	corpus := make([][]string, benchmarkDocumentCount())
	idx := New()
	for i := range corpus {
		corpus[i] = []string{"document", "search", "term", "group" + strconv.Itoa(i%2000)}
		_ = idx.Upsert(strconv.Itoa(i), corpus[i])
	}
	return corpus, idx
}

func benchmarkDocumentCount() int {
	count, err := strconv.Atoi(os.Getenv("RETRIEVIX_BENCH_DOCS"))
	if err != nil || count < 1 {
		return 2000
	}
	return count
}

func BenchmarkInvertedIndexLookup(b *testing.B) {
	corpus, idx := benchmarkCorpus()
	target := "group" + strconv.Itoa((len(corpus)-1)%2000)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if len(idx.Lookup(target)) == 0 {
			b.Fatal("expected postings")
		}
	}
}

func BenchmarkNaiveDocumentScan(b *testing.B) {
	corpus, _ := benchmarkCorpus()
	target := "group" + strconv.Itoa((len(corpus)-1)%2000)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		matches := 0
		for _, tokens := range corpus {
			for _, token := range tokens {
				if token == target {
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

func BenchmarkIndexSnapshotSize(b *testing.B) {
	_, idx := benchmarkCorpus()
	path := b.TempDir() + "/index.json"
	if err := idx.Save(path); err != nil {
		b.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		b.Fatal(err)
	}
	b.ReportMetric(float64(info.Size()), "index_bytes")
}
