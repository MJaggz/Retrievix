package document

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoaderSupportsTextAndMarkdownMetadata(t *testing.T) {
	directory := t.TempDir()
	txtPath := filepath.Join(directory, "notes.txt")
	mdPath := filepath.Join(directory, "guide.md")
	if err := os.WriteFile(txtPath, []byte("Go channels make concurrency clear."), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(mdPath, []byte("# Search Guide\n\nBM25 ranks relevant documents."), 0o600); err != nil {
		t.Fatal(err)
	}

	loader := NewLoader(1024)
	txt, err := loader.Load(context.Background(), txtPath)
	if err != nil {
		t.Fatal(err)
	}
	if txt.Title != "notes" || txt.Extension != ".txt" || txt.TokenCount != 5 || len(txt.ContentHash) != 64 {
		t.Fatalf("unexpected TXT metadata: %+v", txt)
	}
	if txt.ID == "" || txt.MIMEType == "" {
		t.Fatalf("missing generated metadata: %+v", txt)
	}

	markdown, err := loader.Load(context.Background(), mdPath)
	if err != nil {
		t.Fatal(err)
	}
	if markdown.Title != "Search Guide" || markdown.Extension != ".md" {
		t.Fatalf("unexpected Markdown metadata: %+v", markdown)
	}
}

func TestLoaderRejectsMalformedAndEmptyDocuments(t *testing.T) {
	directory := t.TempDir()
	malformed := filepath.Join(directory, "bad.txt")
	empty := filepath.Join(directory, "empty.md")
	if err := os.WriteFile(malformed, []byte{0xff, 0xfe}, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(empty, []byte(" \n\t"), 0o600); err != nil {
		t.Fatal(err)
	}

	loader := NewLoader(1024)
	if _, err := loader.Load(context.Background(), malformed); !errors.Is(err, ErrMalformedDocument) {
		t.Fatalf("malformed error = %v, want ErrMalformedDocument", err)
	}
	if _, err := loader.Load(context.Background(), empty); !errors.Is(err, ErrEmptyDocument) {
		t.Fatalf("empty error = %v, want ErrEmptyDocument", err)
	}
	unsupported := filepath.Join(directory, "image.csv")
	if err := os.WriteFile(unsupported, []byte("a,b"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := loader.Load(context.Background(), unsupported); !errors.Is(err, ErrUnsupportedFormat) {
		t.Fatalf("unsupported error = %v, want ErrUnsupportedFormat", err)
	}
}

func TestLoaderHonorsSizeLimit(t *testing.T) {
	path := filepath.Join(t.TempDir(), "large.txt")
	if err := os.WriteFile(path, []byte(strings.Repeat("x", 20)), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := NewLoader(10).Load(context.Background(), path); err == nil {
		t.Fatal("expected size limit error")
	}
}
