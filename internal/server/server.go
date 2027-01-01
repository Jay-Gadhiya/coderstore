package server

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"coderstore/internal/config"
	"coderstore/internal/httpx"
	"coderstore/internal/middleware"
	"coderstore/internal/product"
)

func New(cfg config.Config, pool *pgxpool.Pool, log *slog.Logger) *http.Server {
	mux := http.NewServeMux()

	// 1. Creates the repository object that will Query products and stock data from database.
	productRepo := product.NewPostgresRepository(pool)

	// 2. Create and solve buisness logic and executes when it calls.
	productService := product.NewService(productRepo)

	// 3. Handlers are the “entry gates” that accept HTTP requests and call service methods.
	productHandler := product.NewHandler(productService)

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		if err := pool.Ping(ctx); err != nil {
			httpx.Error(w, http.StatusServiceUnavailable, httpx.CodeDBUnavailable, "database is unavailable")
			return
		}

		httpx.JSON(w, http.StatusOK, map[string]string{
			"status": "ok",
			"db":     "connected",
		})
	})

	mux.HandleFunc("GET /api/v1/products", productHandler.List)
	mux.HandleFunc("POST /api/v1/products", productHandler.Create)
	mux.HandleFunc("DELETE /api/v1/products/{id}", productHandler.Delete)

	return &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           middleware.RequestID(middleware.RequestLogger(log, mux)),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
}
