package repository

import (
	"context"
	"testing"
	"time"

	"github.com/MJaggz/Retrievix/internal/document"
)

func TestDocumentStorePersistsMetadataAndDetectsDuplicates(t *testing.T) {
	db, err := OpenSQLite("file:documents?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	if err := Configure(ctx, db); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	store := NewDocumentStore(db)
	doc := document.Document{
		ID: "doc-1", Path: "notes.txt", Filename: "notes.txt", Extension: ".txt",
		Title: "notes", MIMEType: "text/plain", ByteSize: 5, ModifiedAt: time.Now().UTC(),
		ContentHash: "hash-1", Body: "hello", TokenCount: 1, CreatedAt: time.Now().UTC(),
	}
	if err := store.Save(ctx, doc); err != nil {
		t.Fatal(err)
	}
	if count, err := store.Count(ctx); err != nil || count != 1 {
		t.Fatalf("count = %d, err = %v", count, err)
	}
	duplicate := doc
	duplicate.ID = "doc-2"
	err = store.Save(ctx, duplicate)
	duplicateErr, ok := err.(*DuplicateError)
	if !ok || duplicateErr.ExistingID != "doc-1" {
		t.Fatalf("duplicate error = %#v, want existing ID doc-1", err)
	}
}
