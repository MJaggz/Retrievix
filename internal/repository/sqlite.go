package repository

import (
	"context"
	"database/sql"

	_ "modernc.org/sqlite"
)

// OpenSQLite opens the pure-Go SQLite driver used by Retrievix.
func OpenSQLite(path string) (*sql.DB, error) {
	return sql.Open("sqlite", path)
}

func Configure(ctx context.Context, db *sql.DB) error {
	_, err := db.ExecContext(ctx, `PRAGMA journal_mode = WAL; PRAGMA busy_timeout = 5000; PRAGMA foreign_keys = ON;`)
	return err
}
