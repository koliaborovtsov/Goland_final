package main

import (
	"log"

	"finapp/internal/config"
	"finapp/internal/migrations"
)

func main() {
	cfg := config.Load()
	if err := migrations.Up(cfg.DatabaseURL); err != nil {
		log.Fatalf("migrate: %v", err)
	}
	log.Println("migrations applied")
}
