package document

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"mime"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/MJaggz/Retrievix/internal/analyzer"
)

var (
	ErrUnsupportedFormat = errors.New("unsupported document format")
	ErrEmptyDocument     = errors.New("document is empty")
	ErrMalformedDocument = errors.New("document is not valid UTF-8")
)

type Loader struct {
	MaxBytes int64
}

func NewLoader(maxBytes int64) Loader {
	if maxBytes <= 0 {
		maxBytes = 8 * 1024 * 1024
	}
	return Loader{MaxBytes: maxBytes}
}

// NewTextDocument creates a document from API-provided text while applying the
// same validation and analysis rules as file ingestion.
func NewTextDocument(title, body, sourceURI, format string) (Document, error) {
	format = strings.ToLower(strings.TrimSpace(format))
	if format == "" {
		format = "txt"
	}
	if format == ".txt" {
		format = "txt"
	}
	if format == ".md" || format == ".markdown" {
		format = "md"
	}
	if format != "txt" && format != "md" {
		return Document{}, fmt.Errorf("%w: %s", ErrUnsupportedFormat, format)
	}
	if body == "" || strings.TrimSpace(body) == "" {
		return Document{}, ErrEmptyDocument
	}
	if !utf8.ValidString(body) {
		return Document{}, ErrMalformedDocument
	}
	normalized, tokens := analyzer.Analyze(body)
	if normalized == "" {
		return Document{}, ErrEmptyDocument
	}
	if strings.TrimSpace(title) == "" {
		title = "Untitled document"
	}
	if format == "md" && title == "Untitled document" {
		title = titleFor(".md", body, title)
	}
	now := time.Now().UTC()
	data := []byte(body)
	id, err := newID()
	if err != nil {
		return Document{}, fmt.Errorf("generate document ID: %w", err)
	}
	return Document{
		ID:          id,
		Path:        sourceURI,
		Filename:    filepath.Base(sourceURI),
		Extension:   "." + format,
		Title:       title,
		MIMEType:    map[string]string{"txt": "text/plain; charset=utf-8", "md": "text/markdown; charset=utf-8"}[format],
		ByteSize:    int64(len(data)),
		ModifiedAt:  now,
		ContentHash: hash(data),
		Body:        body,
		TokenCount:  len(tokens),
		CreatedAt:   now,
	}, nil
}

func (l Loader) Load(ctx context.Context, path string) (Document, error) {
	if err := ctx.Err(); err != nil {
		return Document{}, err
	}

	info, err := os.Stat(path)
	if err != nil {
		return Document{}, fmt.Errorf("stat document %q: %w", path, err)
	}
	if !info.Mode().IsRegular() {
		return Document{}, fmt.Errorf("document %q is not a regular file", path)
	}
	if info.Size() > l.MaxBytes {
		return Document{}, fmt.Errorf("document %q exceeds maximum size of %d bytes", path, l.MaxBytes)
	}

	extension := strings.ToLower(filepath.Ext(path))
	if extension != ".txt" && extension != ".md" && extension != ".markdown" {
		return Document{}, fmt.Errorf("%w: %s", ErrUnsupportedFormat, extension)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return Document{}, fmt.Errorf("read document %q: %w", path, err)
	}
	if err := ctx.Err(); err != nil {
		return Document{}, err
	}
	if len(data) == 0 || strings.TrimSpace(string(data)) == "" {
		return Document{}, fmt.Errorf("%w: %s", ErrEmptyDocument, path)
	}
	if !utf8.Valid(data) {
		return Document{}, fmt.Errorf("%w: %s", ErrMalformedDocument, path)
	}

	body := string(data)
	normalized, tokens := analyzer.Analyze(body)
	if normalized == "" {
		return Document{}, fmt.Errorf("%w: %s", ErrEmptyDocument, path)
	}
	id, err := newID()
	if err != nil {
		return Document{}, fmt.Errorf("generate document ID: %w", err)
	}
	mimeType := mime.TypeByExtension(extension)
	if mimeType == "" {
		switch extension {
		case ".md", ".markdown":
			mimeType = "text/markdown; charset=utf-8"
		case ".txt":
			mimeType = "text/plain; charset=utf-8"
		}
	}
	return Document{
		ID:          id,
		Path:        path,
		Filename:    filepath.Base(path),
		Extension:   extension,
		Title:       titleFor(extension, body, filepath.Base(path)),
		MIMEType:    mimeType,
		ByteSize:    info.Size(),
		ModifiedAt:  info.ModTime().UTC(),
		ContentHash: hash(data),
		Body:        body,
		TokenCount:  len(tokens),
		CreatedAt:   time.Now().UTC(),
	}, nil
}

func titleFor(extension, body, fallback string) string {
	if extension == ".md" || extension == ".markdown" {
		for _, line := range strings.Split(body, "\n") {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "# ") {
				if title := strings.TrimSpace(strings.TrimPrefix(line, "# ")); title != "" {
					return title
				}
			}
		}
	}
	return strings.TrimSuffix(fallback, filepath.Ext(fallback))
}

func hash(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func newID() (string, error) {
	var bytes [16]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		return "", err
	}
	bytes[6] = (bytes[6] & 0x0f) | 0x40
	bytes[8] = (bytes[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", bytes[0:4], bytes[4:6], bytes[6:8], bytes[8:10], bytes[10:16]), nil
}
