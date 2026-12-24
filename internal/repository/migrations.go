package repository

import (
	"context"
	"database/sql"
)

func Migrate(ctx context.Context, db *sql.DB) error {
	_, err := db.ExecContext(ctx, `
		PRAGMA foreign_keys = ON;
		CREATE TABLE IF NOT EXISTS documents (
			id TEXT PRIMARY KEY,
			path TEXT NOT NULL,
			filename TEXT NOT NULL,
			extension TEXT NOT NULL,
			title TEXT NOT NULL,
			mime_type TEXT NOT NULL,
			byte_size INTEGER NOT NULL,
			modified_at TEXT NOT NULL,
			content_hash TEXT NOT NULL UNIQUE,
			body TEXT NOT NULL,
			token_count INTEGER NOT NULL,
			created_at TEXT NOT NULL
		);
		CREATE INDEX IF NOT EXISTS idx_documents_filename ON documents(filename);
		CREATE INDEX IF NOT EXISTS idx_documents_content_hash ON documents(content_hash);
	`)
	return err
}
