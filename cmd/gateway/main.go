package main

import (
	"log"
	"net/http"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "finapp/gen/ledger/v1"
	"finapp/internal/config"
	"finapp/internal/gateway/transport"
)

func main() {
	cfg := config.Load()
	conn, err := grpc.NewClient(cfg.LedgerGRPCAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	h := transport.NewHandlers(pb.NewLedgerServiceClient(conn))
	router := transport.NewRouter(h, cfg.JWTSecret, cfg.AuthURL)
	log.Printf("gateway on %s", cfg.HTTPAddr)
	log.Fatal(http.ListenAndServe(cfg.HTTPAddr, router))
}
