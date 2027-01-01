package main

import (
	"context"
	"log/slog"
	"os"

	"coderstore/internal/config"
	"coderstore/internal/db"
	"coderstore/internal/logger"
	"coderstore/internal/server"
)

func main() {
	cfg := config.Load()

	log := logger.New(cfg.Env)
	slog.SetDefault(log)

	pool, err := db.Connect(context.Background(), cfg.DatabaseURL)
	if err != nil {
		log.Error("database connection failed", "err", err)
		os.Exit(1)
	}
	defer pool.Close()
	log.Info("database connected")

	srv := server.New(cfg, pool, log)

	log.Info("server starting", "addr", srv.Addr, "env", cfg.Env)
	if err := srv.ListenAndServe(); err != nil {
		log.Error("server failed", "err", err)
		pool.Close()
		os.Exit(1)
	}
}
