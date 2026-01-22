package main

import (
	"context"
	"os"

	"go-rest-api/internal/config"
	"go-rest-api/internal/server"
	"go-rest-api/internal/store/postgres"
	"go-rest-api/pkg/logger"
)

func main() {
	// Initialize logger
	log := logger.New()

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	// Initialize database connection
	ctx := context.Background()
	dbPool, err := postgres.NewPool(ctx, cfg.Database.URL)
	if err != nil {
		log.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer dbPool.Close()

	log.Info("database connection established")

	// Create and start server
	srv := server.New(cfg, log, dbPool)

	if err := srv.Start(ctx); err != nil {
		log.Error("server failed", "error", err)
		os.Exit(1)
	}
}
