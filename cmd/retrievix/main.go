package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/MJaggz/Retrievix/internal/api"
	"github.com/MJaggz/Retrievix/internal/config"
	"github.com/MJaggz/Retrievix/internal/index"
	"github.com/MJaggz/Retrievix/internal/repository"
	"github.com/MJaggz/Retrievix/internal/search"
	"github.com/MJaggz/Retrievix/internal/service"
)

func main() {
	cfg := config.Load()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	if err := os.MkdirAll(filepath.Dir(cfg.DatabasePath), 0o755); err != nil {
		logger.Error("create database directory", "error", err)
		os.Exit(1)
	}
	db, err := repository.OpenSQLite(cfg.DatabasePath)
	if err != nil {
		logger.Error("open database", "error", err)
		os.Exit(1)
	}
	defer db.Close()
	if err := repository.Configure(context.Background(), db); err != nil {
		logger.Error("configure database", "error", err)
		os.Exit(1)
	}
	if err := repository.Migrate(context.Background(), db); err != nil {
		logger.Error("migrate database", "error", err)
		os.Exit(1)
	}
	documentStore := repository.NewDocumentStore(db)
	application, err := service.New(documentStore, index.New(), search.DefaultConfig(), cfg.IndexPath)
	if err != nil {
		logger.Error("create application service", "error", err)
		os.Exit(1)
	}
	if err := application.Initialize(context.Background()); err != nil {
		logger.Error("initialize application service", "error", err)
		os.Exit(1)
	}
	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           api.NewRouter(api.Dependencies{Service: application, Logger: logger, RequestTimeout: 5 * time.Second, MaxRequestBytes: cfg.MaxRequestBytes}),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			logger.Error("server shutdown failed", "error", err)
		}
	}()

	logger.Info("Retrievix server listening", "addr", cfg.HTTPAddr, "database", cfg.DatabasePath)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Error("server stopped", "error", err)
		os.Exit(1)
	}
}
