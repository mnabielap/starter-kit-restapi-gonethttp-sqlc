package services

import (
	"starter-kit-restapi-gonethttp-sqlc/internal/config"
	"starter-kit-restapi-gonethttp-sqlc/internal/database"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Service struct groups all individual services together
type Service struct {
	Auth  AuthService
	User  UserService
	Email EmailService
}

// ServiceDeps holds dependencies needed by the router/middleware (like DB connection)
type ServiceDeps struct {
	DB *pgxpool.Pool
}

// NewService instantiates all services with their dependencies
func NewService(db *pgxpool.Pool, cfg *config.Config) *Service {
	queries := database.New(db)
	
	emailService := NewEmailService(cfg)
	userService := NewUserService(queries, db)
	authService := NewAuthService(queries, cfg, emailService)

	return &Service{
		Auth:  authService,
		User:  userService,
		Email: emailService,
	}
}