package main

import (
	"context"
	"log"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"finapp/internal/auth/app"
	"finapp/internal/auth/infra"
	authhttp "finapp/internal/auth/transport"
	"finapp/internal/config"
)

func main() {
	cfg := config.Load()
	pool, err := pgxpool.New(context.Background(), cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	svc := app.New(infra.NewPgUserRepo(pool), cfg.JWTSecret, cfg.JWTTTL)
	h := authhttp.NewAuthHTTP(svc)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /register", h.Register)
	mux.HandleFunc("POST /login", h.Login)
	log.Printf("auth on %s", cfg.HTTPAddr)
	log.Fatal(http.ListenAndServe(cfg.HTTPAddr, mux))
}
