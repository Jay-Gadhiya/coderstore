package main

import (
	"context"
	"log"
	"os"

	"coderstore/internal/config"
	"coderstore/internal/db"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatalf("usage: %s <up|down|status>", os.Args[0])
	}
	command := os.Args[1]

	cfg := config.Load()

	pool, err := db.Connect(context.Background(), cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}
	defer pool.Close()

	if err := db.RunMigrations(pool, command); err != nil {
		log.Fatalf("migration failed: %v", err)
	}
}
