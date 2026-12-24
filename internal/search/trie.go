package search

import (
	"sort"
	"strings"
	"unicode"

	"github.com/MJaggz/Retrievix/internal/analyzer"
	"github.com/MJaggz/Retrievix/internal/index"
)

type trieNode struct {
	children map[rune]*trieNode
	term     string
	freq     int
}

type Suggestion struct {
	Term              string `json:"term"`
	DocumentFrequency int    `json:"document_frequency"`
}

type Trie struct {
	root *trieNode
}

func NewTrie(vocabulary []index.TermInfo) *Trie {
	trie := &Trie{root: &trieNode{children: make(map[rune]*trieNode)}}
	for _, item := range vocabulary {
		trie.Insert(item.Term, item.DocumentFrequency)
	}
	return trie
}

func (trie *Trie) Insert(term string, documentFrequency int) {
	term = normalizePrefix(term)
	if term == "" {
		return
	}
	node := trie.root
	for _, r := range term {
		if node.children[r] == nil {
			node.children[r] = &trieNode{children: make(map[rune]*trieNode)}
		}
		node = node.children[r]
	}
	node.term = term
	node.freq = documentFrequency
}

func (trie *Trie) Suggest(prefix string, limit int) []Suggestion {
	if limit <= 0 {
		return []Suggestion{}
	}
	node := trie.root
	for _, r := range normalizePrefix(prefix) {
		if node.children[r] == nil {
			return []Suggestion{}
		}
		node = node.children[r]
	}
	result := make([]Suggestion, 0, limit)
	var visit func(*trieNode)
	visit = func(current *trieNode) {
		if current.term != "" {
			result = append(result, Suggestion{Term: current.term, DocumentFrequency: current.freq})
		}
		for _, child := range current.children {
			visit(child)
		}
	}
	visit(node)
	sort.Slice(result, func(i, j int) bool {
		if result[i].DocumentFrequency == result[j].DocumentFrequency {
			return result[i].Term < result[j].Term
		}
		return result[i].DocumentFrequency > result[j].DocumentFrequency
	})
	if len(result) > limit {
		result = result[:limit]
	}
	return result
}

func normalizePrefix(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	var builder strings.Builder
	for _, r := range value {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			builder.WriteRune(r)
		}
	}
	_, terms := analyzer.Analyze(builder.String())
	if len(terms) == 0 {
		return ""
	}
	return terms[0]
}
