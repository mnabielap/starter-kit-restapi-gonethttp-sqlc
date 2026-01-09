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
	// Pass the DB pool to the RequireAdmin middleware
	requireAdmin := middleware.RequireAdmin(deps.DB)

	// --- Routes ---

	// Public
	mux.Handle("GET /v1/health", logger(http.HandlerFunc(healthHandler.Check)))
	
	// Auth
	mux.Handle("POST /v1/auth/register", limit(logger(http.HandlerFunc(authHandler.Register))))
	mux.Handle("POST /v1/auth/login", limit(logger(http.HandlerFunc(authHandler.Login))))

	// User (Protected with RBAC)
	
	// Create: Admin Only
	mux.Handle("POST /v1/users", auth(requireAdmin(logger(http.HandlerFunc(userHandler.CreateUser)))))
	
	// List: Admin Only
	mux.Handle("GET /v1/users", auth(requireAdmin(logger(http.HandlerFunc(userHandler.GetUsers)))))
	
	// Get One: Admin Only
	mux.Handle("GET /v1/users/{id}", auth(requireAdmin(logger(http.HandlerFunc(userHandler.GetUserByID)))))
	
	// Update: Admin Only
	mux.Handle("PATCH /v1/users/{id}", auth(requireAdmin(logger(http.HandlerFunc(userHandler.UpdateUser)))))
	
	// Delete: Admin Only
	mux.Handle("DELETE /v1/users/{id}", auth(requireAdmin(logger(http.HandlerFunc(userHandler.DeleteUser)))))

	return mux
}