package search

import (
	"errors"
	"strconv"
	"testing"

	"github.com/MJaggz/Retrievix/internal/analyzer"
	"github.com/MJaggz/Retrievix/internal/index"
)

func testSearcher(t *testing.T, config Config) *Searcher {
	t.Helper()
	idx := index.New()
	documents := map[string]Document{
		"doc-a": {ID: "doc-a", Title: "Go Search", Body: "go search engine"},
		"doc-b": {ID: "doc-b", Title: "Repeated Go", Body: "go go search engine noise noise"},
		"doc-c": {ID: "doc-c", Title: "Concurrent Search", Body: "concurrent search engine"},
		"doc-d": {ID: "doc-d", Title: "Database", Body: "database engine"},
	}
	for id, doc := range documents {
		_, tokens := analyzer.Analyze(doc.Body)
		if err := idx.Upsert(id, tokens); err != nil {
			t.Fatal(err)
		}
	}
	searcher, err := New(idx, documents, config)
	if err != nil {
		t.Fatal(err)
	}
	return searcher
}

func TestBM25RankingAndKnownScore(t *testing.T) {
	searcher := testSearcher(t, DefaultConfig())
	results, err := searcher.Search("database")
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || results[0].DocumentID != "doc-d" {
		t.Fatalf("results = %+v", results)
	}
	expected := bm25Score(1, 2, 3.5, 1, 4, 1.2, 0.75)
	if results[0].Score != expected {
		t.Fatalf("score = %.12f, want %.12f", results[0].Score, expected)
	}
}

func TestBooleanAndOrAndMissingTerms(t *testing.T) {
	searcher := testSearcher(t, DefaultConfig())
	andResults, err := searcher.Search("go AND search")
	if err != nil {
		t.Fatal(err)
	}
	if ids := resultIDs(andResults); ids != "doc-a,doc-b" {
		t.Fatalf("AND IDs = %s", ids)
	}
	orResults, err := searcher.Search("go OR database")
	if err != nil {
		t.Fatal(err)
	}
	if ids := resultIDs(orResults); ids != "doc-d,doc-b,doc-a" {
		t.Fatalf("OR IDs = %s", ids)
	}
	missing, err := searcher.Search("missing")
	if err != nil || len(missing) != 0 {
		t.Fatalf("missing results = %+v, err = %v", missing, err)
	}
	if _, err := searcher.Search(" "); !errors.Is(err, ErrEmptyQuery) {
		t.Fatalf("empty query error = %v", err)
	}
}

func TestPhraseMatchingRepeatedTermsAndHighlighting(t *testing.T) {
	searcher := testSearcher(t, DefaultConfig())
	phrase, err := searcher.Search(`"go search"`)
	if err != nil {
		t.Fatal(err)
	}
	if ids := resultIDs(phrase); ids != "doc-a,doc-b" {
		t.Fatalf("phrase IDs = %s", ids)
	}
	repeated, err := searcher.Search("go go")
	if err != nil {
		t.Fatal(err)
	}
	if ids := resultIDs(repeated); ids != "doc-b,doc-a" {
		t.Fatalf("repeated-term IDs = %s", ids)
	}
	if repeated[0].Score <= 0 || !containsMark(repeated[0].Highlight) {
		t.Fatalf("highlight or score missing: %+v", repeated[0])
	}
}

func TestTopKAndDeterministicTieBreaking(t *testing.T) {
	idx := index.New()
	documents := make(map[string]Document)
	for i := 0; i < 100; i++ {
		id := "doc-" + strconv.Itoa(i)
		documents[id] = Document{ID: id, Title: id, Body: "common"}
		if err := idx.Upsert(id, []string{"common"}); err != nil {
			t.Fatal(err)
		}
	}
	searcher, err := New(idx, documents, Config{K1: 1.2, B: 0.75, TopK: 7, HighlightWindow: 40})
	if err != nil {
		t.Fatal(err)
	}
	results, err := searcher.Search("common")
	if err != nil || len(results) != 7 {
		t.Fatalf("top-k results = %d, err = %v", len(results), err)
	}
	if ids := resultIDs(results); ids != "doc-0,doc-1,doc-10,doc-11,doc-12,doc-13,doc-14" {
		t.Fatalf("tie order = %s", ids)
	}
}

func TestInvalidBooleanQuery(t *testing.T) {
	searcher := testSearcher(t, DefaultConfig())
	if _, err := searcher.Search("go AND database OR search"); !errors.Is(err, ErrInvalidQuery) {
		t.Fatalf("mixed operator error = %v", err)
	}
	if _, err := searcher.Search(`"unclosed`); !errors.Is(err, ErrInvalidQuery) {
		t.Fatalf("unmatched quote error = %v", err)
	}
}

func resultIDs(results []Result) string {
	ids := make([]byte, 0)
	for i, result := range results {
		if i > 0 {
			ids = append(ids, ',')
		}
		ids = append(ids, result.DocumentID...)
	}
	return string(ids)
}

func containsMark(value string) bool {
	return len(value) > 11 && value[0:6] == "<mark>"
}
