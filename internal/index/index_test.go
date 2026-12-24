package index

import (
	"path/filepath"
	"sync"
	"testing"
)

func TestIndexAccuracyAndStatistics(t *testing.T) {
	idx := New()
	if err := idx.Upsert("doc-b", []string{"go", "search", "go", "engine"}); err != nil {
		t.Fatal(err)
	}
	if err := idx.Upsert("doc-a", []string{"search", "engine"}); err != nil {
		t.Fatal(err)
	}
	postings := idx.Lookup("go")
	if len(postings) != 1 || postings[0].TermFrequency != 2 || len(postings[0].Positions) != 2 || postings[0].Positions[0] != 0 || postings[0].Positions[1] != 2 {
		t.Fatalf("unexpected go postings: %+v", postings)
	}
	if got := idx.DocumentFrequency("search"); got != 2 {
		t.Fatalf("document frequency = %d, want 2", got)
	}
	stats, ok := idx.Statistics("doc-b")
	if !ok || stats.Length != 4 {
		t.Fatalf("document stats = %+v, found = %v", stats, ok)
	}
}

func TestIndexUpdateAndDelete(t *testing.T) {
	idx := New()
	if err := idx.Upsert("doc-1", []string{"old", "term"}); err != nil {
		t.Fatal(err)
	}
	if err := idx.Upsert("doc-1", []string{"new", "new"}); err != nil {
		t.Fatal(err)
	}
	if len(idx.Lookup("old")) != 0 || idx.Lookup("new")[0].TermFrequency != 2 {
		t.Fatalf("old postings were not replaced")
	}
	if !idx.Delete("doc-1") || idx.DocumentCount() != 0 || len(idx.Lookup("new")) != 0 {
		t.Fatalf("document was not fully deleted")
	}
	if idx.Delete("missing") {
		t.Fatal("deleting a missing document should return false")
	}
}

func TestIndexConcurrentReadsAndWrites(t *testing.T) {
	idx := New()
	var writers sync.WaitGroup
	for i := 0; i < 16; i++ {
		writers.Add(1)
		go func(i int) {
			defer writers.Done()
			id := "doc-" + string(rune('a'+i))
			if err := idx.Upsert(id, []string{"shared", id}); err != nil {
				t.Errorf("upsert: %v", err)
			}
		}(i)
	}
	var readers sync.WaitGroup
	for i := 0; i < 16; i++ {
		readers.Add(1)
		go func() {
			defer readers.Done()
			for j := 0; j < 100; j++ {
				_ = idx.Lookup("shared")
				_ = idx.DocumentCount()
			}
		}()
	}
	writers.Wait()
	readers.Wait()
	if got := idx.DocumentFrequency("shared"); got != 16 {
		t.Fatalf("document frequency = %d, want 16", got)
	}
}

func TestIndexRecovery(t *testing.T) {
	path := filepath.Join(t.TempDir(), "index.json")
	original := New()
	if err := original.Upsert("doc-1", []string{"phrase", "match", "phrase"}); err != nil {
		t.Fatal(err)
	}
	if err := original.Save(path); err != nil {
		t.Fatal(err)
	}
	recovered, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if recovered.Generation() != original.Generation() || recovered.DocumentCount() != 1 {
		t.Fatalf("recovered metadata differs")
	}
	postings := recovered.Lookup("phrase")
	if len(postings) != 1 || postings[0].TermFrequency != 2 || postings[0].Positions[1] != 2 {
		t.Fatalf("recovered postings = %+v", postings)
	}
}
