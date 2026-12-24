package search

import (
	"testing"

	"github.com/MJaggz/Retrievix/internal/index"
)

func TestTrieAutocomplete(t *testing.T) {
	trie := NewTrie([]index.TermInfo{
		{Term: "search", DocumentFrequency: 4},
		{Term: "server", DocumentFrequency: 2},
		{Term: "session", DocumentFrequency: 3},
		{Term: "go", DocumentFrequency: 5},
	})
	results := trie.Suggest("se", 2)
	if len(results) != 2 || results[0].Term != "search" || results[1].Term != "session" {
		t.Fatalf("suggestions = %+v", results)
	}
	if got := trie.Suggest("unknown", 5); len(got) != 0 {
		t.Fatalf("unknown suggestions = %+v", got)
	}
}
