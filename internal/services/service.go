package services

import (
	"starter-kit-restapi-gonethttp-sqlc/internal/config"
	"starter-kit-restapi-gonethttp-sqlc/internal/database"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Service struct {
	Auth  AuthService
	User  UserService
	Email EmailService
}

// ServiceDeps now holds the sqlc Queries interface/struct
type ServiceDeps struct {
	Queries *database.Queries
}

func NewService(db *pgxpool.Pool, cfg *config.Config) *Service {
	queries := database.New(db)
	
	emailService := NewEmailService(cfg)
	userService := NewUserService(queries)
	authService := NewAuthService(queries, cfg, emailService)

	return &Service{
		Auth:  authService,
		User:  userService,
		Email: emailService,
	}
}