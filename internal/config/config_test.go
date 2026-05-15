package config

import (
	"testing"
	"time"
)

func TestLoad(t *testing.T) {
	t.Setenv("HTTP_ADDR", ":9090")
	t.Setenv("DATABASE_URL", "postgres://example")
	t.Setenv("LOG_PATH", "custom.log")
	t.Setenv("LOG_REWRITE_INTERVAL", "2h")
	t.Setenv("STATIC_DIR", "static")
	t.Setenv("OPENAPI_PATH", "openapi.yml")
	t.Setenv("MIGRATIONS_DIR", "sql")

	cfg := Load()
	if cfg.HTTPAddr != ":9090" || cfg.DatabaseURL != "postgres://example" || cfg.LogPath != "custom.log" {
		t.Fatalf("unexpected config: %+v", cfg)
	}
	if cfg.LogRewriteInterval != 2*time.Hour || cfg.StaticDir != "static" || cfg.OpenAPIPath != "openapi.yml" || cfg.MigrationsDir != "sql" {
		t.Fatalf("unexpected config: %+v", cfg)
	}
}

func TestEnv(t *testing.T) {
	t.Setenv("VALUE", "")
	if env("VALUE", "fallback") != "fallback" {
		t.Fatal("expected fallback")
	}
	t.Setenv("VALUE", "custom")
	if env("VALUE", "fallback") != "custom" {
		t.Fatal("expected custom value")
	}
}

func TestDurationEnv(t *testing.T) {
	t.Setenv("DURATION", "")
	if durationEnv("DURATION", time.Minute) != time.Minute {
		t.Fatal("expected fallback")
	}
	t.Setenv("DURATION", "bad")
	if durationEnv("DURATION", time.Minute) != time.Minute {
		t.Fatal("expected fallback for invalid value")
	}
	t.Setenv("DURATION", "3m")
	if durationEnv("DURATION", time.Minute) != 3*time.Minute {
		t.Fatal("expected parsed duration")
	}
}
