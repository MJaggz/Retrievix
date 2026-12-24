package index

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const snapshotVersion = 1

type snapshot struct {
	Version    int                           `json:"version"`
	Generation uint64                        `json:"generation"`
	Documents  map[string]DocumentStats      `json:"documents"`
	Postings   map[string]map[string]Posting `json:"postings"`
}

// Save writes a consistent snapshot and atomically replaces path.
func (idx *Index) Save(path string) error {
	data, err := json.MarshalIndent(idx.snapshot(), "", "  ")
	if err != nil {
		return fmt.Errorf("encode index snapshot: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create index directory: %w", err)
	}
	temporary, err := os.CreateTemp(filepath.Dir(path), ".index-*.tmp")
	if err != nil {
		return fmt.Errorf("create index temporary file: %w", err)
	}
	temporaryPath := temporary.Name()
	defer os.Remove(temporaryPath)
	if _, err := temporary.Write(data); err != nil {
		temporary.Close()
		return fmt.Errorf("write index snapshot: %w", err)
	}
	if err := temporary.Sync(); err != nil {
		temporary.Close()
		return fmt.Errorf("sync index snapshot: %w", err)
	}
	if err := temporary.Close(); err != nil {
		return fmt.Errorf("close index snapshot: %w", err)
	}
	if err := os.Rename(temporaryPath, path); err != nil {
		return fmt.Errorf("replace index snapshot: %w", err)
	}
	return nil
}

func (idx *Index) snapshot() snapshot {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	result := snapshot{
		Version:    snapshotVersion,
		Generation: idx.generation,
		Documents:  make(map[string]DocumentStats, len(idx.documents)),
		Postings:   make(map[string]map[string]Posting, len(idx.postings)),
	}
	for id, entry := range idx.documents {
		result.Documents[id] = entry.DocumentStats
	}
	for term, byDocument := range idx.postings {
		result.Postings[term] = make(map[string]Posting, len(byDocument))
		for id, posting := range byDocument {
			result.Postings[term][id] = copyPosting(posting)
		}
	}
	return result
}

// Load recovers an index snapshot and validates its invariants before making
// it available to callers.
func Load(path string) (*Index, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read index snapshot: %w", err)
	}
	var saved snapshot
	if err := json.Unmarshal(data, &saved); err != nil {
		return nil, fmt.Errorf("decode index snapshot: %w", err)
	}
	if saved.Version != snapshotVersion {
		return nil, fmt.Errorf("unsupported index snapshot version %d", saved.Version)
	}
	if saved.Documents == nil || saved.Postings == nil {
		return nil, errors.New("index snapshot is missing required collections")
	}
	idx := New()
	idx.generation = saved.Generation
	for id, stats := range saved.Documents {
		if id == "" || stats.DocumentID != id || stats.Length < 0 {
			return nil, fmt.Errorf("invalid statistics for document %q", id)
		}
		idx.documents[id] = documentEntry{DocumentStats: stats, Terms: make(map[string]struct{})}
	}
	for term, byDocument := range saved.Postings {
		if term == "" {
			return nil, errors.New("index snapshot contains an empty term")
		}
		idx.postings[term] = make(map[string]Posting, len(byDocument))
		for id, posting := range byDocument {
			if id == "" || posting.DocumentID != id || posting.TermFrequency <= 0 || len(posting.Positions) != posting.TermFrequency {
				return nil, fmt.Errorf("invalid posting for term %q and document %q", term, id)
			}
			if _, ok := idx.documents[id]; !ok {
				return nil, fmt.Errorf("posting references unknown document %q", id)
			}
			for i, position := range posting.Positions {
				if position < 0 || (i > 0 && position <= posting.Positions[i-1]) {
					return nil, fmt.Errorf("invalid positions for term %q and document %q", term, id)
				}
			}
			idx.postings[term][id] = copyPosting(posting)
			idx.documents[id].Terms[term] = struct{}{}
		}
	}
	return idx, nil
}
