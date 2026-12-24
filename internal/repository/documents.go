package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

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

func (s *DocumentStore) Get(ctx context.Context, id string) (document.Document, error) {
	var doc document.Document
	var modifiedAt, createdAt string
	err := s.db.QueryRowContext(ctx, `
		SELECT id, path, filename, extension, title, mime_type, byte_size,
		       modified_at, content_hash, body, token_count, created_at
		FROM documents WHERE id = ?`, id).Scan(
		&doc.ID, &doc.Path, &doc.Filename, &doc.Extension, &doc.Title, &doc.MIMEType,
		&doc.ByteSize, &modifiedAt, &doc.ContentHash, &doc.Body, &doc.TokenCount, &createdAt)
	if errors.Is(err, sql.ErrNoRows) {
		return document.Document{}, nil
	}
	if err != nil {
		return document.Document{}, fmt.Errorf("get document %q: %w", id, err)
	}
	doc.ModifiedAt, err = time.Parse(timeFormat, modifiedAt)
	if err != nil {
		return document.Document{}, fmt.Errorf("parse document modified time: %w", err)
	}
	doc.CreatedAt, err = time.Parse(timeFormat, createdAt)
	if err != nil {
		return document.Document{}, fmt.Errorf("parse document created time: %w", err)
	}
	return doc, nil
}

func (s *DocumentStore) List(ctx context.Context) ([]document.Document, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, path, filename, extension, title, mime_type, byte_size,
		       modified_at, content_hash, body, token_count, created_at
		FROM documents ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("list documents: %w", err)
	}
	defer rows.Close()
	var documents []document.Document
	for rows.Next() {
		var doc document.Document
		var modifiedAt, createdAt string
		if err := rows.Scan(&doc.ID, &doc.Path, &doc.Filename, &doc.Extension, &doc.Title, &doc.MIMEType,
			&doc.ByteSize, &modifiedAt, &doc.ContentHash, &doc.Body, &doc.TokenCount, &createdAt); err != nil {
			return nil, fmt.Errorf("scan document: %w", err)
		}
		var parseErr error
		doc.ModifiedAt, parseErr = time.Parse(timeFormat, modifiedAt)
		if parseErr != nil {
			return nil, fmt.Errorf("parse document modified time: %w", parseErr)
		}
		doc.CreatedAt, parseErr = time.Parse(timeFormat, createdAt)
		if parseErr != nil {
			return nil, fmt.Errorf("parse document created time: %w", parseErr)
		}
		documents = append(documents, doc)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate documents: %w", err)
	}
	return documents, nil
}

func (s *DocumentStore) Delete(ctx context.Context, id string) (bool, error) {
	result, err := s.db.ExecContext(ctx, "DELETE FROM documents WHERE id = ?", id)
	if err != nil {
		return false, fmt.Errorf("delete document %q: %w", id, err)
	}
	count, err := result.RowsAffected()
	return count > 0, err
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
