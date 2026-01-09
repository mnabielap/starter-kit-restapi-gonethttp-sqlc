package server

import (
	"net/http"

	"starter-kit-restapi-gonethttp-sqlc/internal/config"
	"starter-kit-restapi-gonethttp-sqlc/internal/handlers"
	"starter-kit-restapi-gonethttp-sqlc/internal/middleware"
	"starter-kit-restapi-gonethttp-sqlc/internal/services"
)

func NewRouter(cfg *config.Config, s *services.Service, deps *services.ServiceDeps) http.Handler {
	mux := http.NewServeMux()

	// Handlers
	healthHandler := handlers.NewHealthHandler()
	authHandler := handlers.NewAuthHandler(s.Auth)
	userHandler := handlers.NewUserHandler(s.User)

	// Middleware
	logger := middleware.Logger
	auth := middleware.Auth(cfg)
	limit := middleware.RateLimit
	
	// Pass the Queries interface to RequireAdmin
	requireAdmin := middleware.RequireAdmin(deps.Queries)

	// --- Routes ---

	// Public
	mux.Handle("GET /v1/health", logger(http.HandlerFunc(healthHandler.Check)))
	
	// Auth
	mux.Handle("POST /v1/auth/register", limit(logger(http.HandlerFunc(authHandler.Register))))
	mux.Handle("POST /v1/auth/login", limit(logger(http.HandlerFunc(authHandler.Login))))

	// User
	mux.Handle("POST /v1/users", auth(requireAdmin(logger(http.HandlerFunc(userHandler.CreateUser)))))
	mux.Handle("GET /v1/users", auth(requireAdmin(logger(http.HandlerFunc(userHandler.GetUsers)))))
	mux.Handle("GET /v1/users/{id}", auth(requireAdmin(logger(http.HandlerFunc(userHandler.GetUserByID)))))
	mux.Handle("PATCH /v1/users/{id}", auth(requireAdmin(logger(http.HandlerFunc(userHandler.UpdateUser)))))
	mux.Handle("DELETE /v1/users/{id}", auth(requireAdmin(logger(http.HandlerFunc(userHandler.DeleteUser)))))

	return mux
}