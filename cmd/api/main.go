package main

import (
	"context"
	"log"
	"os"

	"starter-kit-restapi-gonethttp-sqlc/internal/config"
	"starter-kit-restapi-gonethttp-sqlc/internal/server"
	"starter-kit-restapi-gonethttp-sqlc/internal/services"
	"starter-kit-restapi-gonethttp-sqlc/pkg/logger"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	// 1. Load Configuration
	cfg := config.LoadConfig()

	// 2. Initialize Logger
	logger.InitLogger(cfg.Env)
	logger.Log.Info("Starting server...", "env", cfg.Env)

	// 3. Connect to Database (PostgreSQL)
	dbPool, err := pgxpool.New(context.Background(), cfg.Database.DSN)
	if err != nil {
		logger.Log.Error("Unable to connect to database", "error", err)
		os.Exit(1)
	}
	defer dbPool.Close()

	// Test DB connection
	if err := dbPool.Ping(context.Background()); err != nil {
		logger.Log.Error("Database ping failed", "error", err)
		os.Exit(1)
	}
	logger.Log.Info("Connected to PostgreSQL")

	// 4. Initialize Services
	svc := services.NewService(dbPool, cfg)

	// 5. Initialize Router
	deps := &services.ServiceDeps{DB: dbPool}
	router := server.NewRouter(cfg, svc, deps)

	// 6. Start Server
	srv := server.NewServer(cfg, router)
	logger.Log.Info("Server listening", "port", cfg.Port)

	if err := srv.Start(); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}