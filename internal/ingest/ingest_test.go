package ingest

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/MJaggz/Retrievix/internal/document"
	"github.com/MJaggz/Retrievix/internal/repository"
)

func newStore(t *testing.T) *repository.DocumentStore {
	t.Helper()
	db, err := repository.OpenSQLite("file:ingest?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	ctx := context.Background()
	if err := repository.Configure(ctx, db); err != nil {
		t.Fatal(err)
	}
	if err := repository.Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	return repository.NewDocumentStore(db)
}

func writeFixture(t *testing.T, name, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestPipelineDetectsDuplicateDocuments(t *testing.T) {
	first := writeFixture(t, "first.txt", "same content")
	second := writeFixture(t, "second.md", "same content")
	store := newStore(t)
	results := (Pipeline{Workers: 2, Store: store, Loader: document.NewLoader(1024)}).Run(context.Background(), []string{first, second})
	if Successful(results) != 1 || len(results) != 2 {
		t.Fatalf("results = %#v", results)
	}
	if _, ok := results[0].Err.(*repository.DuplicateError); !ok {
		if _, ok := results[1].Err.(*repository.DuplicateError); !ok {
			t.Fatalf("results contain no duplicate error: %#v", results)
		}
	}
}

func TestPipelineHandlesMalformedAndEmptyDocuments(t *testing.T) {
	directory := t.TempDir()
	bad := filepath.Join(directory, "bad.txt")
	empty := filepath.Join(directory, "empty.md")
	if err := os.WriteFile(bad, []byte{0xff}, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(empty, []byte("\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	results := (Pipeline{Workers: 2, Store: newStore(t), Loader: document.NewLoader(1024)}).Run(context.Background(), []string{bad, empty})
	if Successful(results) != 0 || Failed(results) != 2 {
		t.Fatalf("results = %#v", results)
	}
}

func TestPipelineProcessesDocumentsConcurrently(t *testing.T) {
	paths := make([]string, 0, 24)
	for i := 0; i < 24; i++ {
		paths = append(paths, writeFixture(t, filepath.Join("corpus", string(rune('a'+i/26))+string(rune('a'+i%26))+".txt"), "unique content "+string(rune('a'+i))))
	}
	store := newStore(t)
	results := (Pipeline{Workers: 4, Store: store, Loader: document.NewLoader(1024)}).Run(context.Background(), paths)
	if Successful(results) != len(paths) {
		t.Fatalf("successful = %d, want %d; results = %#v", Successful(results), len(paths), results)
	}
}

type blockingLoader struct {
	started chan struct{}
	once    sync.Once
}

func (l *blockingLoader) Load(ctx context.Context, _ string) (document.Document, error) {
	l.once.Do(func() { close(l.started) })
	<-ctx.Done()
	return document.Document{}, ctx.Err()
}

type discardStore struct{}

func (discardStore) Save(context.Context, document.Document) error { return nil }

func TestPipelineHonorsCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	loader := &blockingLoader{started: make(chan struct{})}
	done := make(chan []Result, 1)
	go func() {
		done <- (Pipeline{Workers: 1, Store: discardStore{}, Loader: loader}).Run(ctx, []string{"one.txt", "two.txt"})
	}()
	<-loader.started
	cancel()
	results := <-done
	if len(results) != 2 {
		t.Fatalf("results = %#v, want both canceled jobs reported", results)
	}
	for _, result := range results {
		if !errors.Is(result.Err, context.Canceled) {
			t.Fatalf("result error = %v, want context.Canceled", result.Err)
		}
	}
}
