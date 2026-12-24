package repository

import (
	"database/sql"

	_ "modernc.org/sqlite"
)

// OpenSQLite opens the pure-Go SQLite driver used by Retrievix.
func OpenSQLite(path string) (*sql.DB, error) {
	return sql.Open("sqlite", path)
}
