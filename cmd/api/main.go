package main

import (
	"context"
	"log"
	"os"

	"starter-kit-restapi-gonethttp-sqlc/internal/config"
	"starter-kit-restapi-gonethttp-sqlc/internal/database"
	"starter-kit-restapi-gonethttp-sqlc/internal/server"
	"starter-kit-restapi-gonethttp-sqlc/internal/services"
	"starter-kit-restapi-gonethttp-sqlc/pkg/logger"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	cfg := config.LoadConfig()

	logger.InitLogger(cfg.Env)
	logger.Log.Info("Starting server...", "env", cfg.Env)

	// 1. Connect to DB
	dbPool, err := pgxpool.New(context.Background(), cfg.Database.DSN)
	if err != nil {
		logger.Log.Error("Unable to connect to database", "error", err)
		os.Exit(1)
	}
	defer dbPool.Close()

	if err := dbPool.Ping(context.Background()); err != nil {
		logger.Log.Error("Database ping failed", "error", err)
		os.Exit(1)
	}
	logger.Log.Info("Connected to PostgreSQL")

	migrationFile := "sql/schema/001_init_schema.sql"
	sqlBytes, err := os.ReadFile(migrationFile)
	if err != nil {
		logger.Log.Warn("Migration file not found, skipping auto-migration", "file", migrationFile)
	} else {
		logger.Log.Info("Running auto-migration...")
		_, err = dbPool.Exec(context.Background(), string(sqlBytes))
		if err != nil {
			logger.Log.Error("Failed to run migration", "error", err)
			os.Exit(1)
		}
		logger.Log.Info("Migration completed successfully")
	}

	// 2. Setup Services
	queries := database.New(dbPool)
	svc := services.NewService(dbPool, cfg)

	// 3. Setup Dependencies for Router
	deps := &services.ServiceDeps{
		Queries: queries,
	}

	router := server.NewRouter(cfg, svc, deps)
	srv := server.NewServer(cfg, router)
	
	logger.Log.Info("Server listening", "port", cfg.Port)

	if err := srv.Start(); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}