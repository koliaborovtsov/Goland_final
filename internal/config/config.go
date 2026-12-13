package config

import (
	"os"
	"time"
)

type Config struct {
	HTTPAddr       string
	GRPCAddr       string
	DatabaseURL    string
	RedisAddr      string
	RedisDB        string
	RedisPassword  string
	JWTSecret      string
	JWTTTL         time.Duration
	ReportCacheTTL time.Duration
	AuthURL        string // gateway → auth
	LedgerGRPCAddr string // gateway → ledger
}

func get(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func Load() Config {
	jwtTTL, _ := time.ParseDuration(get("JWT_TTL", "24h"))
	cacheTTL, _ := time.ParseDuration(get("REPORT_CACHE_TTL", "30s"))
	return Config{
		HTTPAddr:       get("HTTP_ADDR", ":8080"),
		GRPCAddr:       get("GRPC_ADDR", ":9090"),
		DatabaseURL:    get("DATABASE_URL", "postgres://finapp:finapp@localhost:5432/finapp?sslmode=disable"),
		RedisAddr:      get("REDIS_ADDR", "localhost:6379"),
		RedisDB:        get("REDIS_DB", "0"),
		RedisPassword:  os.Getenv("REDIS_PASSWORD"),
		JWTSecret:      get("JWT_SECRET", "dev-secret-change-me"),
		JWTTTL:         jwtTTL,
		ReportCacheTTL: cacheTTL,
		AuthURL:        get("AUTH_URL", "http://localhost:8081"),
		LedgerGRPCAddr: get("LEDGER_GRPC_ADDR", "localhost:9090"),
	}
}
