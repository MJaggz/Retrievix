// Package index implements Retrievix's custom inverted index.
package index

import (
	"errors"
	"sort"
	"sync"
)

var (
	ErrEmptyDocumentID = errors.New("document ID must not be empty")
	ErrDocumentExists  = errors.New("document already exists")
)

// Posting records one document's occurrences for a term. Positions are zero-
// based token offsets and are retained for future phrase matching.
type Posting struct {
	DocumentID    string `json:"document_id"`
	TermFrequency int    `json:"term_frequency"`
	Positions     []int  `json:"positions"`
}

// DocumentStats stores the statistics needed by later ranking algorithms.
type DocumentStats struct {
	DocumentID string `json:"document_id"`
	Length     int    `json:"length"`
}

type TermInfo struct {
	Term              string
	DocumentFrequency int
}

type documentEntry struct {
	DocumentStats
	Terms map[string]struct{}
}

type Index struct {
	mu         sync.RWMutex
	postings   map[string]map[string]Posting
	documents  map[string]documentEntry
	generation uint64
}

func New() *Index {
	return &Index{
		postings:  make(map[string]map[string]Posting),
		documents: make(map[string]documentEntry),
	}
}

// Upsert atomically replaces a document's existing postings. The input token
// slice is treated as immutable by this method and is copied into postings.
func (idx *Index) Upsert(documentID string, tokens []string) error {
	if documentID == "" {
		return ErrEmptyDocumentID
	}

	idx.mu.Lock()
	defer idx.mu.Unlock()
	idx.removeLocked(documentID)

	terms := make(map[string]struct{})
	for position, term := range tokens {
		if term == "" {
			continue
		}
		terms[term] = struct{}{}
		byDocument := idx.postings[term]
		if byDocument == nil {
			byDocument = make(map[string]Posting)
			idx.postings[term] = byDocument
		}
		posting := byDocument[documentID]
		posting.DocumentID = documentID
		posting.TermFrequency++
		posting.Positions = append(posting.Positions, position)
		byDocument[documentID] = posting
	}
	idx.documents[documentID] = documentEntry{
		DocumentStats: DocumentStats{DocumentID: documentID, Length: len(tokens)},
		Terms:         terms,
	}
	idx.generation++
	return nil
}

// Delete removes every posting owned by documentID. It returns whether the
// document was present.
func (idx *Index) Delete(documentID string) bool {
	idx.mu.Lock()
	defer idx.mu.Unlock()
	if _, ok := idx.documents[documentID]; !ok {
		return false
	}
	idx.removeLocked(documentID)
	idx.generation++
	return true
}

func (idx *Index) removeLocked(documentID string) {
	entry, ok := idx.documents[documentID]
	if !ok {
		return
	}
	for term := range entry.Terms {
		byDocument := idx.postings[term]
		delete(byDocument, documentID)
		if len(byDocument) == 0 {
			delete(idx.postings, term)
		}
	}
	delete(idx.documents, documentID)
}

// Lookup returns a copy of the posting list sorted by document ID.
func (idx *Index) Lookup(term string) []Posting {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	byDocument := idx.postings[term]
	result := make([]Posting, 0, len(byDocument))
	for _, posting := range byDocument {
		result = append(result, copyPosting(posting))
	}
	sort.Slice(result, func(i, j int) bool { return result[i].DocumentID < result[j].DocumentID })
	return result
}

func (idx *Index) DocumentFrequency(term string) int {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	return len(idx.postings[term])
}

func (idx *Index) DocumentCount() int {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	return len(idx.documents)
}

func (idx *Index) Statistics(documentID string) (DocumentStats, bool) {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	entry, ok := idx.documents[documentID]
	return entry.DocumentStats, ok
}

func (idx *Index) Generation() uint64 {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	return idx.generation
}

func (idx *Index) AverageDocumentLength() float64 {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	if len(idx.documents) == 0 {
		return 0
	}
	var total int
	for _, entry := range idx.documents {
		total += entry.Length
	}
	return float64(total) / float64(len(idx.documents))
}

func (idx *Index) Vocabulary() []TermInfo {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	terms := make([]TermInfo, 0, len(idx.postings))
	for term, byDocument := range idx.postings {
		terms = append(terms, TermInfo{Term: term, DocumentFrequency: len(byDocument)})
	}
	sort.Slice(terms, func(i, j int) bool { return terms[i].Term < terms[j].Term })
	return terms
}

func copyPosting(posting Posting) Posting {
	posting.Positions = append([]int(nil), posting.Positions...)
	return posting
}
