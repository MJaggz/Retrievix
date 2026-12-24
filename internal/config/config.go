package config

import "os"

type Config struct {
	HTTPAddr     string
	DatabasePath string
}

func Load() Config {
	return Config{
		HTTPAddr:     envOr("RETRIEVIX_HTTP_ADDR", ":8080"),
		DatabasePath: envOr("RETRIEVIX_DATABASE_PATH", "./data/retrievix.db"),
	}
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
