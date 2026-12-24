// Package service coordinates API use cases without putting domain logic in
// HTTP handlers.
package service

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/MJaggz/Retrievix/internal/analyzer"
	"github.com/MJaggz/Retrievix/internal/document"
	"github.com/MJaggz/Retrievix/internal/index"
	"github.com/MJaggz/Retrievix/internal/search"
)

var ErrInvalidPagination = fmt.Errorf("invalid pagination")

type DocumentStore interface {
	Save(context.Context, document.Document) error
	Get(context.Context, string) (document.Document, error)
	List(context.Context) ([]document.Document, error)
	Delete(context.Context, string) (bool, error)
}

type IngestRequest struct {
	Title     string `json:"title"`
	Body      string `json:"body"`
	SourceURI string `json:"source_uri"`
	Format    string `json:"format"`
}

type SearchPage struct {
	Results []search.Result `json:"results"`
	Page    int             `json:"page"`
	PerPage int             `json:"per_page"`
	HasMore bool            `json:"has_more"`
}

type DocumentPage struct {
	Documents []document.Document `json:"documents"`
	Page      int                 `json:"page"`
	PerPage   int                 `json:"per_page"`
	HasMore   bool                `json:"has_more"`
}

type IndexStats struct {
	Documents     int     `json:"documents"`
	Terms         int     `json:"terms"`
	Generation    uint64  `json:"generation"`
	AverageLength float64 `json:"average_document_length"`
}

type MetricsSnapshot struct {
	DocumentsIngested int64 `json:"documents_ingested"`
	IngestionErrors   int64 `json:"ingestion_errors"`
	Queries           int64 `json:"queries"`
	QueryErrors       int64 `json:"query_errors"`
	TotalResults      int64 `json:"total_results"`
	TotalQueryNanos   int64 `json:"total_query_nanos"`
}

type Metrics struct {
	documentsIngested atomic.Int64
	ingestionErrors   atomic.Int64
	queries           atomic.Int64
	queryErrors       atomic.Int64
	totalResults      atomic.Int64
	totalQueryNanos   atomic.Int64
}

func (m *Metrics) RecordIngestion(err error) {
	if err != nil {
		m.ingestionErrors.Add(1)
		return
	}
	m.documentsIngested.Add(1)
}

func (m *Metrics) RecordQuery(duration time.Duration, results int, err error) {
	m.queries.Add(1)
	m.totalQueryNanos.Add(duration.Nanoseconds())
	m.totalResults.Add(int64(results))
	if err != nil {
		m.queryErrors.Add(1)
	}
}

func (m *Metrics) Snapshot() MetricsSnapshot {
	return MetricsSnapshot{
		DocumentsIngested: m.documentsIngested.Load(),
		IngestionErrors:   m.ingestionErrors.Load(),
		Queries:           m.queries.Load(),
		QueryErrors:       m.queryErrors.Load(),
		TotalResults:      m.totalResults.Load(),
		TotalQueryNanos:   m.totalQueryNanos.Load(),
	}
}

type Service struct {
	store     DocumentStore
	idx       *index.Index
	searcher  *search.Searcher
	indexPath string
	trieMu    sync.RWMutex
	trie      *search.Trie
	metrics   Metrics
}

func New(store DocumentStore, idx *index.Index, config search.Config, indexPath string) (*Service, error) {
	searcher, err := search.New(idx, nil, config)
	if err != nil {
		return nil, err
	}
	return &Service{store: store, idx: idx, searcher: searcher, indexPath: indexPath, trie: search.NewTrie(nil)}, nil
}

func (s *Service) Initialize(ctx context.Context) error {
	documents, err := s.store.List(ctx)
	if err != nil {
		return err
	}
	for _, doc := range documents {
		_, tokens := analyzer.Analyze(doc.Body)
		if err := s.idx.Upsert(doc.ID, tokens); err != nil {
			return fmt.Errorf("index persisted document %q: %w", doc.ID, err)
		}
		s.searcher.UpsertDocument(search.Document{ID: doc.ID, Title: doc.Title, Body: doc.Body})
	}
	s.rebuildTrie()
	return nil
}

func (s *Service) Ingest(ctx context.Context, request IngestRequest) (document.Document, error) {
	doc, err := document.NewTextDocument(request.Title, request.Body, request.SourceURI, request.Format)
	if err != nil {
		s.metrics.RecordIngestion(err)
		return document.Document{}, err
	}
	if err := s.store.Save(ctx, doc); err != nil {
		s.metrics.RecordIngestion(err)
		return document.Document{}, err
	}
	_, tokens := analyzer.Analyze(doc.Body)
	if err := s.idx.Upsert(doc.ID, tokens); err != nil {
		s.metrics.RecordIngestion(err)
		return document.Document{}, fmt.Errorf("index document: %w", err)
	}
	s.searcher.UpsertDocument(search.Document{ID: doc.ID, Title: doc.Title, Body: doc.Body})
	s.rebuildTrie()
	if err := s.saveIndex(); err != nil {
		s.metrics.RecordIngestion(err)
		return document.Document{}, err
	}
	s.metrics.RecordIngestion(nil)
	return doc, nil
}

func (s *Service) Get(ctx context.Context, id string) (document.Document, error) {
	return s.store.Get(ctx, id)
}

func (s *Service) List(ctx context.Context, page, perPage int) (DocumentPage, error) {
	if page < 1 || perPage < 1 || perPage > 100 {
		return DocumentPage{}, ErrInvalidPagination
	}
	documents, err := s.store.List(ctx)
	if err != nil {
		return DocumentPage{}, err
	}
	start := (page - 1) * perPage
	if start >= len(documents) {
		return DocumentPage{Documents: []document.Document{}, Page: page, PerPage: perPage}, nil
	}
	end := start + perPage
	if end > len(documents) {
		end = len(documents)
	}
	return DocumentPage{Documents: documents[start:end], Page: page, PerPage: perPage, HasMore: end < len(documents)}, nil
}

func (s *Service) Delete(ctx context.Context, id string) (bool, error) {
	deleted, err := s.store.Delete(ctx, id)
	if err != nil || !deleted {
		return deleted, err
	}
	s.idx.Delete(id)
	s.searcher.RemoveDocument(id)
	s.rebuildTrie()
	if err := s.saveIndex(); err != nil {
		return false, err
	}
	return true, nil
}

func (s *Service) Search(ctx context.Context, query string, page, perPage int) (SearchPage, error) {
	if page < 1 || perPage < 1 || perPage > 100 {
		return SearchPage{}, ErrInvalidPagination
	}
	started := time.Now()
	limit := page*perPage + 1
	results, err := s.searcher.SearchTopK(query, limit)
	s.metrics.RecordQuery(time.Since(started), len(results), err)
	if err != nil {
		return SearchPage{}, err
	}
	start := (page - 1) * perPage
	if start >= len(results) {
		return SearchPage{Results: []search.Result{}, Page: page, PerPage: perPage}, nil
	}
	end := start + perPage
	if end > len(results) {
		end = len(results)
	}
	return SearchPage{Results: results[start:end], Page: page, PerPage: perPage, HasMore: len(results) > end}, nil
}

func (s *Service) Autocomplete(prefix string, limit int) []search.Suggestion {
	s.trieMu.RLock()
	defer s.trieMu.RUnlock()
	return s.trie.Suggest(prefix, limit)
}

func (s *Service) Stats() IndexStats {
	return IndexStats{
		Documents:     s.idx.DocumentCount(),
		Terms:         len(s.idx.Vocabulary()),
		Generation:    s.idx.Generation(),
		AverageLength: s.idx.AverageDocumentLength(),
	}
}

func (s *Service) Metrics() MetricsSnapshot {
	return s.metrics.Snapshot()
}

func (s *Service) rebuildTrie() {
	trie := search.NewTrie(s.idx.Vocabulary())
	s.trieMu.Lock()
	s.trie = trie
	s.trieMu.Unlock()
}

func (s *Service) saveIndex() error {
	if s.indexPath == "" {
		return nil
	}
	return s.idx.Save(s.indexPath)
}
