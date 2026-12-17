package main

import (
	"context"
	"log"
	"net"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"

	pb "finapp/gen/ledger/v1"
	"finapp/internal/config"
	"finapp/internal/ledger/app"
	"finapp/internal/ledger/infra"
	transport "finapp/internal/ledger/transport"
)

func main() {
	cfg := config.Load()
	pool, err := pgxpool.New(context.Background(), cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	txRepo := infra.NewPgTransactionRepo(pool)
	bRepo := infra.NewPgBudgetRepo(pool)
	redisCache, err := infra.NewRedisCache(context.Background(), cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)
	var cache app.Cache
	if err != nil {
		log.Printf("Redis cache disabled: %v", err)
	} else {
		cache = redisCache
		defer redisCache.Close()
		pingCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		if err := redisCache.Ping(pingCtx); err != nil {
			log.Printf("Redis unavailable at %s; cache is disabled for this process: %v", cfg.RedisAddr, err)
			cache = nil
		} else {
			log.Printf("connected to Redis at %s (db %s)", cfg.RedisAddr, cfg.RedisDB)
		}
		cancel()
	}

	txSvc := app.NewTransactionService(txRepo, bRepo)
	bSvc := app.NewBudgetService(bRepo, cache)
	rSvc := app.NewReportService(txRepo, bRepo, cache, cfg.ReportCacheTTL)

	lis, err := net.Listen("tcp", cfg.GRPCAddr)
	if err != nil {
		log.Fatal(err)
	}
	s := grpc.NewServer()
	pb.RegisterLedgerServiceServer(s, transport.NewLedgerServer(txSvc, bSvc, rSvc))
	log.Printf("ledger gRPC on %s", cfg.GRPCAddr)
	log.Fatal(s.Serve(lis))
}
