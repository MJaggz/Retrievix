package config

import (
	"os"
	"strconv"
)

type Config struct {
	HTTPAddr         string
	DatabasePath     string
	IngestWorkers    int
	MaxDocumentBytes int64
	IndexPath        string
	MaxRequestBytes  int64
	LogFormat        string
}

func Load() Config {
	return Config{
		HTTPAddr:         envOr("RETRIEVIX_HTTP_ADDR", ":8080"),
		DatabasePath:     envOr("RETRIEVIX_DATABASE_PATH", "./data/retrievix.db"),
		IngestWorkers:    envInt("RETRIEVIX_INGEST_WORKERS", 4),
		MaxDocumentBytes: envInt64("RETRIEVIX_MAX_DOCUMENT_BYTES", 8*1024*1024),
		IndexPath:        envOr("RETRIEVIX_INDEX_PATH", "./data/retrievix-index.json"),
		MaxRequestBytes:  envInt64("RETRIEVIX_MAX_REQUEST_BYTES", 1*1024*1024),
		LogFormat:        envOr("RETRIEVIX_LOG_FORMAT", "json"),
	}
}

func envInt(key string, fallback int) int {
	value, err := strconv.Atoi(os.Getenv(key))
	if err != nil || value < 1 {
		return fallback
	}
	return value
}

func envInt64(key string, fallback int64) int64 {
	value, err := strconv.ParseInt(os.Getenv(key), 10, 64)
	if err != nil || value < 1 {
		return fallback
	}
	return value
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
