package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/MJaggz/Retrievix/internal/document"
)

type DuplicateError struct {
	ExistingID string
}

func (e *DuplicateError) Error() string {
	return fmt.Sprintf("duplicate document content; existing document ID: %s", e.ExistingID)
}

type DocumentStore struct {
	db *sql.DB
}

func NewDocumentStore(db *sql.DB) *DocumentStore {
	return &DocumentStore{db: db}
}

func (s *DocumentStore) Save(ctx context.Context, doc document.Document) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO documents
		(id, path, filename, extension, title, mime_type, byte_size, modified_at,
		 content_hash, body, token_count, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, doc.ID, doc.Path, doc.Filename, doc.Extension, doc.Title, doc.MIMEType,
		doc.ByteSize, doc.ModifiedAt.Format(timeFormat), doc.ContentHash, doc.Body,
		doc.TokenCount, doc.CreatedAt.Format(timeFormat))
	if err == nil {
		return nil
	}
	if strings.Contains(err.Error(), "UNIQUE constraint failed: documents.content_hash") {
		var existingID string
		lookupErr := s.db.QueryRowContext(ctx, "SELECT id FROM documents WHERE content_hash = ?", doc.ContentHash).Scan(&existingID)
		if lookupErr == nil {
			return &DuplicateError{ExistingID: existingID}
		}
		return fmt.Errorf("lookup duplicate document: %w", lookupErr)
	}
	return fmt.Errorf("save document %q: %w", doc.Path, err)
}

const timeFormat = "2006-01-02T15:04:05.999999999Z07:00"

func (s *DocumentStore) Count(ctx context.Context) (int, error) {
	var count int
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM documents").Scan(&count); err != nil {
		return 0, fmt.Errorf("count documents: %w", err)
	}
	return count, nil
}

func (s *DocumentStore) GetByHash(ctx context.Context, hash string) (string, error) {
	var id string
	err := s.db.QueryRowContext(ctx, "SELECT id FROM documents WHERE content_hash = ?", hash).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("find document by hash: %w", err)
	}
	return id, nil
}
