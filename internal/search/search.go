// Package search implements retrieval and ranking over Retrievix's custom index.
package search

import (
	"errors"
	"fmt"
	"html"
	"math"
	"regexp"
	"sort"
	"strings"
	"sync"

	"github.com/MJaggz/Retrievix/internal/analyzer"
	"github.com/MJaggz/Retrievix/internal/index"
)

var (
	ErrEmptyQuery    = errors.New("search query must not be empty")
	ErrInvalidQuery  = errors.New("invalid search query")
	ErrInvalidConfig = errors.New("invalid search configuration")
)

type Config struct {
	K1              float64
	B               float64
	TopK            int
	HighlightWindow int
}

func DefaultConfig() Config {
	return Config{K1: 1.2, B: 0.75, TopK: 10, HighlightWindow: 180}
}

type Document struct {
	ID    string
	Title string
	Body  string
}

type Result struct {
	DocumentID string  `json:"document_id"`
	Title      string  `json:"title"`
	Score      float64 `json:"score"`
	Highlight  string  `json:"highlight"`
}

type Searcher struct {
	idx         *index.Index
	documentsMu sync.RWMutex
	documents   map[string]Document
	config      Config
}

func New(idx *index.Index, documents map[string]Document, config Config) (*Searcher, error) {
	if idx == nil || config.K1 <= 0 || config.B < 0 || config.B > 1 || config.TopK < 1 || config.HighlightWindow < 1 {
		return nil, ErrInvalidConfig
	}
	copyDocuments := make(map[string]Document, len(documents))
	for id, doc := range documents {
		copyDocuments[id] = doc
	}
	return &Searcher{idx: idx, documents: copyDocuments, config: config}, nil
}

type operator uint8

const (
	operatorAnd operator = iota
	operatorOr
)

type clause struct {
	terms  []string
	phrase bool
}

type parsedQuery struct {
	clauses  []clause
	operator operator
}

func (s *Searcher) Search(query string) ([]Result, error) {
	return s.search(query, s.config.TopK)
}

func (s *Searcher) SearchTopK(query string, topK int) ([]Result, error) {
	if topK < 1 {
		return nil, ErrInvalidConfig
	}
	return s.search(query, topK)
}

func (s *Searcher) UpsertDocument(doc Document) {
	s.documentsMu.Lock()
	defer s.documentsMu.Unlock()
	s.documents[doc.ID] = doc
}

func (s *Searcher) RemoveDocument(id string) {
	s.documentsMu.Lock()
	defer s.documentsMu.Unlock()
	delete(s.documents, id)
}

func (s *Searcher) search(query string, topK int) ([]Result, error) {
	parsed, err := parseQuery(query)
	if err != nil {
		return nil, err
	}
	queryTerms := uniqueTerms(parsed.clauses)
	postings := make(map[string]map[string]index.Posting, len(queryTerms))
	documentFrequencies := make(map[string]int, len(queryTerms))
	for _, term := range queryTerms {
		byDocument := make(map[string]index.Posting)
		for _, posting := range s.idx.Lookup(term) {
			byDocument[posting.DocumentID] = posting
		}
		postings[term] = byDocument
		documentFrequencies[term] = len(byDocument)
	}

	clauseSets := make([]map[string]struct{}, len(parsed.clauses))
	for i, current := range parsed.clauses {
		clauseSets[i] = s.clauseDocuments(current, postings)
	}
	candidates := combineSets(clauseSets, parsed.operator)
	if len(candidates) == 0 {
		return []Result{}, nil
	}

	documentCount := s.idx.DocumentCount()
	averageLength := s.idx.AverageDocumentLength()
	results := make([]Result, 0, len(candidates))
	for documentID := range candidates {
		stats, ok := s.idx.Statistics(documentID)
		if !ok {
			continue
		}
		score := 0.0
		for _, term := range queryTerms {
			posting, ok := postings[term][documentID]
			if !ok {
				continue
			}
			df := documentFrequencies[term]
			score += bm25Score(posting.TermFrequency, stats.Length, averageLength, df, documentCount, s.config.K1, s.config.B)
		}
		s.documentsMu.RLock()
		doc := s.documents[documentID]
		s.documentsMu.RUnlock()
		results = append(results, Result{
			DocumentID: documentID,
			Title:      doc.Title,
			Score:      score,
			Highlight:  Highlight(doc.Body, queryTerms, s.config.HighlightWindow),
		})
	}
	sort.Slice(results, func(i, j int) bool {
		if results[i].Score == results[j].Score {
			return results[i].DocumentID < results[j].DocumentID
		}
		return results[i].Score > results[j].Score
	})
	if len(results) > topK {
		results = results[:topK]
	}
	return results, nil
}

func bm25Score(tf, documentLength int, averageLength float64, df, documentCount int, k1, b float64) float64 {
	if tf <= 0 || documentCount <= 0 || df <= 0 || averageLength <= 0 {
		return 0
	}
	idf := math.Log(1 + (float64(documentCount-df)+0.5)/(float64(df)+0.5))
	normalization := 1 - b + b*(float64(documentLength)/averageLength)
	return idf * (float64(tf) * (k1 + 1)) / (float64(tf) + k1*normalization)
}

func (s *Searcher) clauseDocuments(current clause, postings map[string]map[string]index.Posting) map[string]struct{} {
	if len(current.terms) == 0 {
		return map[string]struct{}{}
	}
	if current.phrase && len(current.terms) > 1 {
		return phraseDocuments(current.terms, postings)
	}
	result := make(map[string]struct{}, len(postings[current.terms[0]]))
	for id := range postings[current.terms[0]] {
		result[id] = struct{}{}
	}
	return result
}

func phraseDocuments(terms []string, postings map[string]map[string]index.Posting) map[string]struct{} {
	result := make(map[string]struct{})
	for id := range postings[terms[0]] {
		positions := make(map[int]struct{}, len(postings[terms[0]][id].Positions))
		for _, position := range postings[terms[0]][id].Positions {
			positions[position] = struct{}{}
		}
		for offset, term := range terms[1:] {
			posting, ok := postings[term][id]
			if !ok {
				positions = nil
				break
			}
			next := make(map[int]struct{})
			for _, position := range posting.Positions {
				if _, ok := positions[position-offset-1]; ok {
					next[position] = struct{}{}
				}
			}
			positions = next
		}
		if len(positions) > 0 {
			result[id] = struct{}{}
		}
	}
	return result
}

func combineSets(sets []map[string]struct{}, op operator) map[string]struct{} {
	result := make(map[string]struct{})
	if len(sets) == 0 {
		return result
	}
	if op == operatorOr {
		for _, set := range sets {
			for id := range set {
				result[id] = struct{}{}
			}
		}
		return result
	}
	for id := range sets[0] {
		result[id] = struct{}{}
	}
	for _, set := range sets[1:] {
		for id := range result {
			if _, ok := set[id]; !ok {
				delete(result, id)
			}
		}
	}
	return result
}

func parseQuery(query string) (parsedQuery, error) {
	if strings.TrimSpace(query) == "" {
		return parsedQuery{}, ErrEmptyQuery
	}
	raw := regexp.MustCompile(`"[^"]+"|[^\s]+`).FindAllString(query, -1)
	if len(raw) == 0 {
		return parsedQuery{}, ErrEmptyQuery
	}
	parsed := parsedQuery{operator: operatorAnd}
	var explicitOperator string
	for _, token := range raw {
		if strings.EqualFold(token, "AND") || strings.EqualFold(token, "OR") {
			if len(parsed.clauses) == 0 || len(parsed.clauses) == len(raw) {
				return parsedQuery{}, fmt.Errorf("%w: operator placement", ErrInvalidQuery)
			}
			if explicitOperator != "" && !strings.EqualFold(explicitOperator, token) {
				return parsedQuery{}, fmt.Errorf("%w: mixed boolean operators", ErrInvalidQuery)
			}
			explicitOperator = token
			continue
		}
		phrase := strings.HasPrefix(token, `"`) || strings.HasSuffix(token, `"`)
		if phrase && !(strings.HasPrefix(token, `"`) && strings.HasSuffix(token, `"`)) {
			return parsedQuery{}, fmt.Errorf("%w: unmatched quote", ErrInvalidQuery)
		}
		text := strings.Trim(token, `"`)
		_, terms := analyzer.Analyze(text)
		if len(terms) == 0 {
			return parsedQuery{}, fmt.Errorf("%w: empty clause", ErrInvalidQuery)
		}
		parsed.clauses = append(parsed.clauses, clause{terms: terms, phrase: phrase})
	}
	if explicitOperator != "" {
		if strings.EqualFold(explicitOperator, "OR") {
			parsed.operator = operatorOr
		}
		if len(parsed.clauses) < 2 {
			return parsedQuery{}, fmt.Errorf("%w: operator requires two clauses", ErrInvalidQuery)
		}
	}
	return parsed, nil
}

func uniqueTerms(clauses []clause) []string {
	seen := make(map[string]struct{})
	terms := make([]string, 0)
	for _, current := range clauses {
		for _, term := range current.terms {
			if _, ok := seen[term]; !ok {
				seen[term] = struct{}{}
				terms = append(terms, term)
			}
		}
	}
	return terms
}

func Highlight(body string, terms []string, window int) string {
	if body == "" || len(terms) == 0 {
		return ""
	}
	pattern := make([]string, 0, len(terms))
	for _, term := range terms {
		pattern = append(pattern, regexp.QuoteMeta(term))
	}
	matcher := regexp.MustCompile(`(?i)\b(` + strings.Join(pattern, "|") + `)\b`)
	match := matcher.FindStringIndex(body)
	start, end := 0, len(body)
	if match != nil {
		start = match[0] - window/2
		if start < 0 {
			start = 0
		}
		end = start + window
		if end > len(body) {
			end = len(body)
		}
	}
	snippet := body[start:end]
	escaped := html.EscapeString(snippet)
	return matcher.ReplaceAllStringFunc(escaped, func(value string) string {
		return "<mark>" + value + "</mark>"
	})
}
