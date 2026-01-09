package middleware

import (
	"context"
	"net/http"
	"strings"

	"starter-kit-restapi-gonethttp-sqlc/internal/config"
	"starter-kit-restapi-gonethttp-sqlc/pkg/auth"
	"starter-kit-restapi-gonethttp-sqlc/pkg/response"
)

type contextKey string

const (
	UserIDKey contextKey = "userID"
	RoleKey   contextKey = "role"
)

func Auth(cfg *config.Config) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				response.Error(w, http.StatusUnauthorized, "Missing Authorization header")
				return
			}

			// Format: "Bearer <token>"
			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				response.Error(w, http.StatusUnauthorized, "Invalid Authorization header format")
				return
			}

			tokenString := parts[1]
			claims, err := auth.ValidateJWT(tokenString, cfg.JWT.Secret)
			if err != nil {
				response.Error(w, http.StatusUnauthorized, "Invalid or expired token")
				return
			}

			if claims.Type != "access" {
				response.Error(w, http.StatusUnauthorized, "Invalid token type")
				return
			}

			// Store UserID in context for Handlers to use
			ctx := context.WithValue(r.Context(), UserIDKey, claims.UserID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}