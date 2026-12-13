package main

import (
	"context"
	"log"
	"net"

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
	cache := infra.NewRedisCache(cfg.RedisAddr)

	txSvc := app.NewTransactionService(txRepo, bRepo)
	bSvc := app.NewBudgetService(bRepo)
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
