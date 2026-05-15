package config

import (
	"os"
	"time"
)

type Config struct {
	HTTPAddr           string
	DatabaseURL        string
	LogPath            string
	LogRewriteInterval time.Duration
	StaticDir          string
	OpenAPIPath        string
	MigrationsDir      string
}

func Load() Config {
	return Config{
		HTTPAddr:           env("HTTP_ADDR", ":8080"),
		DatabaseURL:        env("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/classrooms?sslmode=disable"),
		LogPath:            env("LOG_PATH", "logs/app.log"),
		LogRewriteInterval: durationEnv("LOG_REWRITE_INTERVAL", 24*time.Hour),
		StaticDir:          env("STATIC_DIR", "web"),
		OpenAPIPath:        env("OPENAPI_PATH", "docs/openapi.yml"),
		MigrationsDir:      env("MIGRATIONS_DIR", "migrations"),
	}
}

func env(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func durationEnv(key string, fallback time.Duration) time.Duration {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return fallback
	}
	return parsed
}
