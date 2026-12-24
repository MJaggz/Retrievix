package main

import (
	"context"
	"encoding/json"
	"flag"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/MJaggz/Retrievix/internal/config"
	"github.com/MJaggz/Retrievix/internal/document"
	"github.com/MJaggz/Retrievix/internal/ingest"
	"github.com/MJaggz/Retrievix/internal/repository"
)

func main() {
	workers := flag.Int("workers", 0, "number of ingestion workers; defaults to RETRIEVIX_INGEST_WORKERS")
	flag.Parse()
	paths := flag.Args()
	if len(paths) == 0 {
		slog.Error("at least one TXT or Markdown path is required")
		os.Exit(2)
	}

	cfg := config.Load()
	if *workers > 0 {
		cfg.IngestWorkers = *workers
	}
	if err := os.MkdirAll(filepath.Dir(cfg.DatabasePath), 0o755); err != nil {
		slog.Error("create database directory", "error", err)
		os.Exit(1)
	}
	db, err := repository.OpenSQLite(cfg.DatabasePath)
	if err != nil {
		slog.Error("open database", "error", err)
		os.Exit(1)
	}
	defer db.Close()
	ctx := context.Background()
	if err := repository.Configure(ctx, db); err != nil {
		slog.Error("configure database", "error", err)
		os.Exit(1)
	}
	if err := repository.Migrate(ctx, db); err != nil {
		slog.Error("migrate database", "error", err)
		os.Exit(1)
	}

	results := (ingest.Pipeline{
		Workers: cfg.IngestWorkers,
		Store:   repository.NewDocumentStore(db),
		Loader:  document.NewLoader(cfg.MaxDocumentBytes),
	}).Run(ctx, paths)
	if err := json.NewEncoder(os.Stdout).Encode(results); err != nil {
		slog.Error("write ingestion results", "error", err)
		os.Exit(1)
	}
}
