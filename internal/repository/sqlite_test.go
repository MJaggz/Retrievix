package repository

import (
	"context"
	"testing"
)

func TestOpenSQLite(t *testing.T) {
	db, err := OpenSQLite("file::memory:?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	if err := db.PingContext(context.Background()); err != nil {
		t.Fatal(err)
	}
}
