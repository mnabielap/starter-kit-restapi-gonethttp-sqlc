package middleware

import (
	"net/http"

	"starter-kit-restapi-gonethttp-sqlc/pkg/response"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// RequireAdmin ensures the authenticated user has the 'admin' role.
func RequireAdmin(db *pgxpool.Pool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// 1. Get UserID from context (set by Auth middleware)
			userIDStr, ok := r.Context().Value(UserIDKey).(string)
			if !ok {
				response.Error(w, http.StatusUnauthorized, "Unauthorized")
				return
			}

			userID, err := uuid.Parse(userIDStr)
			if err != nil {
				response.Error(w, http.StatusUnauthorized, "Invalid User ID")
				return
			}

			// 2. Check Role in DB
			var role string
			err = db.QueryRow(r.Context(), "SELECT role FROM users WHERE id = $1", userID).Scan(&role)
			
			if err != nil {
				response.Error(w, http.StatusUnauthorized, "User not found")
				return
			}

			if role != "admin" {
				response.Error(w, http.StatusForbidden, "Forbidden: Admins only")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}