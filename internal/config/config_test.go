package config

import (
	"testing"
	"time"
)

func TestLoadRedisDefaultsAndEnvironment(t *testing.T) {
	t.Setenv("REDIS_ADDR", "")
	t.Setenv("REDIS_DB", "")
	t.Setenv("REDIS_PASSWORD", "")
	t.Setenv("REPORT_CACHE_TTL", "")
	t.Setenv("JWT_TTL", "")

	cfg := Load()
	if cfg.RedisAddr != "localhost:6379" || cfg.RedisDB != "0" || cfg.RedisPassword != "" {
		t.Fatalf("unexpected Redis defaults: addr=%q db=%q password=%q",
			cfg.RedisAddr, cfg.RedisDB, cfg.RedisPassword)
	}
	if cfg.ReportCacheTTL != 30*time.Second {
		t.Fatalf("report cache TTL = %s, want 30s", cfg.ReportCacheTTL)
	}

	t.Setenv("REDIS_ADDR", "redis.example:6380")
	t.Setenv("REDIS_DB", "3")
	t.Setenv("REDIS_PASSWORD", "secret")
	cfg = Load()
	if cfg.RedisAddr != "redis.example:6380" || cfg.RedisDB != "3" || cfg.RedisPassword != "secret" {
		t.Fatalf("Redis environment not loaded: addr=%q db=%q password=%q",
			cfg.RedisAddr, cfg.RedisDB, cfg.RedisPassword)
	}
}
