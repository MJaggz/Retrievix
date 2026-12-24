package ingest

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sort"
	"sync"

	"github.com/MJaggz/Retrievix/internal/document"
)

type Store interface {
	Save(context.Context, document.Document) error
}

type Processor interface {
	Load(context.Context, string) (document.Document, error)
}

type Result struct {
	Path     string
	Document *document.Document
	Err      error
}

type Pipeline struct {
	Workers int
	Store   Store
	Loader  Processor
	Logger  *slog.Logger
}

func (p Pipeline) Run(ctx context.Context, paths []string) []Result {
	workers := p.Workers
	if workers < 1 {
		workers = 1
	}
	logger := p.Logger
	if logger == nil {
		logger = slog.Default()
	}

	jobs := make(chan string)
	results := make(chan Result, len(paths))
	var wg sync.WaitGroup
	worker := func() {
		defer wg.Done()
		for {
			select {
			case <-ctx.Done():
				return
			case path, ok := <-jobs:
				if !ok {
					return
				}
				doc, err := p.Loader.Load(ctx, path)
				if err == nil {
					err = p.Store.Save(ctx, doc)
				}
				if err != nil {
					logger.Error("document ingestion failed", "path", path, "error", err)
					results <- Result{Path: path, Err: err}
					continue
				}
				results <- Result{Path: path, Document: &doc}
			}
		}
	}

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go worker()
	}
	go func() {
		defer close(jobs)
		for _, path := range paths {
			select {
			case <-ctx.Done():
				return
			case jobs <- path:
			}
		}
	}()
	go func() {
		wg.Wait()
		close(results)
	}()

	collected := make([]Result, 0, len(paths))
	for result := range results {
		collected = append(collected, result)
	}
	if err := ctx.Err(); err != nil {
		for _, path := range paths {
			found := false
			for _, result := range collected {
				if result.Path == path {
					found = true
					break
				}
			}
			if !found {
				collected = append(collected, Result{Path: path, Err: fmt.Errorf("%w while ingesting %s", err, path)})
			}
		}
	}
	sort.Slice(collected, func(i, j int) bool { return collected[i].Path < collected[j].Path })
	return collected
}

func Successful(results []Result) int {
	count := 0
	for _, result := range results {
		if result.Err == nil && result.Document != nil {
			count++
		}
	}
	return count
}

func Failed(results []Result) int {
	count := 0
	for _, result := range results {
		if result.Err != nil && !errors.Is(result.Err, context.Canceled) {
			count++
		}
	}
	return count
}
